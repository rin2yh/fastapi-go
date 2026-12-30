//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p56"
	"unsafe"
)

func Fn880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gV, b, bS, gW, aK, bT, bi, bU, bj, bV, gX, gY, bk, bW, bl, bX int32
	var aL, gZ, g0, g1, g2, g3, bY, bm, bn, bZ, g4, b0, b1, bo, X, Y int32
	var g5, g6, g7, g8, b2, bp, c, b3, b4, g9, ha, at, b5, b6, b7, b8 int32
	var b9, hb, ca, hc, cb, hd, he, B, cc, cd, ce, hf, hg, cf, hh, cg int32
	var hi, hj, n, hk, ch, ci, hl, hm, hn, cj, ho, ck, aM, cl, cm, cn int32
	var hp, co, hq, cp, hr, hs, t, ht, cq, cr, C, hu, cs, ct, hv, hw int32
	var cu, cv, cw, hx, bq, hy, au, cx, cy, hz, hA, hB, cz, br, z, hC int32
	var cA, hD, cB, hE, hF, Z, cC, hG, hH, aN, aO, cD, cE, cF, cG, av int32
	var cH, aa, cI, d, cJ, cK, cL, cM, cN, cO, aw, hI, cP, hJ, cQ, hK int32
	var hL, u, hM, cR, cS, D, hN, cT, cU, hO, hP, cV, e, hQ, cW, cX int32
	var E, cY, cZ, c0, aP, hR, F, c1, hS, aQ, bs, c2, c3, c4, c5, ax int32
	var ab, c6, c7, c8, ay, c9, da, db, dc, dd, de, df, dg, dh, aR, hT int32
	var bt, G, hU, di, bu, dj, bv, dk, hV, aS, v, w, hW, dl, hX, dm int32
	var hY, hZ, o, aT, aU, dn, bw, ac, H, do, dp, dq, dr, ds, h0, dt int32
	var h1, du, h2, h3, dv, dw, dx, dy, bx, h4, dz, h5, h6, h7, dA, h8 int32
	var h9, dB, ia, dC, dD, dE, dF, I, dG, dH, dI, ib, ic, by, bz, dJ int32
	var dK, id, aV, aW, az, bA, bB, ie, ig, bC, bD, dL, dM, aX, aY, ad int32
	var dN, dO, bE, p, q, ih, bF, dP, dQ, bG, dR, dS, dT, ii, ij, aA int32
	var dU, dV, dW, dX, dY, dZ, d0, ik, d1, il, d2, im, d3, d4, J, K int32
	var L, N, d5, d6, in, io, d7, ip, iq, ir, is, O, d8, d9, ea, eb int32
	var ec, ed, k, l, A, aZ, ee, ef, a0, eg, eh, ei, ae, af, ag, ah int32
	var it, ej, iu, iv, iw, ek, ix, iy, iz, iA, r, el, em, en, eo, iB int32
	var iC, iD, iE, iF, bH, ep, eq, iG, bI, er, a1, es, et, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, a2, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, P, Q, eR, eS, eT, f, iH, eU, eV, R, eW int32
	var eX, eY, a3, iI, S, eZ, iJ, a4, bJ, e0, e1, e2, e3, aB, ai, e4 int32
	var e5, e6, aC, e7, e8, e9, fa, fb, fc, fd, fe, ff, a5, iK, bK, T int32
	var iL, fg, bL, fh, bM, fi, iM, U, g, h, iN, fj, iO, fk, iP, iQ int32
	var x, fl, fm, V, W, aj, fn, fo, fp, fq, fr, fs, ft, fu, fv, iR int32
	var fw, iS, fx, iT, iU, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, iV int32
	var fI, iW, fJ, iX, iY, iZ, fK, i0, i1, i2, i3, ak, fL, fM, fN, fO int32
	var i4, i5, bN, bO, fP, fQ, a6, fR, fS, fT, al, am, an, ao, i6, fU int32
	var i7, i8, i9, fV, ja, jb, jc, jd, s, fW, fX, fY, fZ, je, jf, jg int32
	var jh, ji, bP, f0, f1, jj, bQ, f2, f3, f4, f5, f6, f7, f8, a7, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, a8, gk, gl, gm, gn, aD int32
	var a9, gp, gq, i, j, gr, aE, aF, aG, aH, ba, gs, gt, bR, gu, gv int32
	var gw, gx, gy, gz, gA, bb, gB, gC, bc, gD, gE, gF, ap, aq, ar, as int32
	var gG, gH, gI, gJ, gK, gL, y, bd, gM, gN, be, gO, gP, aI, bf, jk int32
	var jl, jm, bg, gQ, gR, bh, gS, gT, gU, aJ int32
	var jn int64
	var jo float64
	_, _, _ = g1, h7, jm
	gV = m.G0
	b = gV - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bS = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gW
	jn = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jn
	if l3 == 0 {
		goto ag
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto i
	}
	if aK == 0 {
		goto ag
	}
	bT = l1 + l2<<2
	switch l2 {
	case 0:
		goto a9
	case 1:
		goto ah
	case 2:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 19849
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 27538
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, aL+124398, b+16)
	a = m.M
j:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh == 0 {
		goto q
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gS {
		goto q
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gT
	if gT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
q:
	gU = m.G1
	Fn761(m, gU+19806, 194, gU+3916)
	a = m.M
	aJ = 0
k:
	m.G0 = b + 112
	return aJ
i:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bg == 0 {
		goto j
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gQ {
		goto j
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gR
	if gR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf + 19849
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf + 27538
	jk = m.G15
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_Format(m, jl, bf+124398, b+48)
	a = m.M
	goto i
bc:
	aI = X + 2
	goto e
bd:
	aI = X + 3
	goto e
l:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
be:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	at = m.Env.PyObject_VectorcallMethod(m, ha, b+80, int32(-2147483647), b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto ai
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	if at != 0 {
		goto bf
	}
	i = b7
	j = 195
a:
	gr = 0
	aE = i
	aF = gr
	aG = gr
	aH = j
m:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ba == 0 {
		goto r
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gs {
		goto r
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gt
	if gt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	gx = aE
	gy = aF
	gz = aG
	gA = aH
bg:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bb == 0 {
		goto s
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gB {
		goto s
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gC
	if gC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bc == 0 {
		goto t
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gD {
		goto t
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gE
	if gE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
t:
	gF = m.G1
	Fn761(m, gF+19806, gA, gF+3916)
	a = m.M
	ap = gx
	aq = gy
	ar = 0
	as = gz
aj:
	if aq == 0 {
		goto u
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gG {
		goto u
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gH
	if gH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	gI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gI {
		goto v
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gJ
	if gJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if ap == 0 {
		y = ar
		goto f
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gK {
		y = ar
		goto f
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gL
	if gL != 0 {
		y = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	y = ar
f:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd == 0 {
		goto w
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gM {
		goto w
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gN
	if gN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
w:
	be = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if be == 0 {
		aJ = y
		goto k
	}
	gO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gO {
		aJ = y
		goto k
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gP
	if gP != 0 {
		aJ = y
		goto k
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aJ = y
	goto k
ak:
	bY = (2 - l2) & 3
	if bY == 0 {
		bo = l2
		goto bh
	}
	bm = l2
	bn = b + 72 + l2<<2
	bZ = bY
bi:
	g4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if g4 == 0 {
		aI = bm
		goto e
	}
	b0 = bm + 1
	b1 = bZ + -1
	if b1 != 0 {
		bm = b0
		bn = bn + 4
		bZ = b1
		goto bi
	}
	bo = b0
bh:
	if uint32(l2+1) < 3 {
		goto l
	}
	X = bo
	Y = b + 72 + bo<<2
bj:
	g5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if g5 == 0 {
		aI = X
		goto e
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if g6 != 0 {
		goto bk
	}
	aI = X + 1
	goto e
a9:
	g2 = m.G1
	g3 = Fn848(m, l3, bT, b+80, b+72, l2, aK, g2+19849)
	a = m.M
	if g3 < 0 {
		goto i
	}
	goto ak
ag:
	if l2 != 2 {
		goto bb
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bW {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bW + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bX {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bX + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	goto l
ah:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bV {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bV + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	gX = m.G1
	gY = Fn848(m, l3, bT, b+80, b+72, l2, aK, gX+19849)
	a = m.M
	if gY < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ak
ba:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bU {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bU + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	goto ah
bk:
	g7 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if g7 == 0 {
		goto bc
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if g8 == 0 {
		goto bd
	}
	b2 = X + 4
	if b2 != 2 {
		X = b2
		Y = Y + 16
		goto bj
	}
	goto l
al:
	gw = 0
	gx = gw
	gy = gu
	gz = gw
	gA = gv
	goto bg
x:
	gu = 0
	gv = bR
	goto al
bf:
	b8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b8 {
		goto am
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b9
	if b9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	hb = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[3])))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if cb == 0 {
		goto bp
	}
	hd = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	B = hd
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	cc = 196
	if B == 0 {
		bR = cc
		goto x
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto an
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	hf = m.G5
	if B == hf {
		goto ao
	}
	hg = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[3])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if cg == 0 {
		goto br
	}
	hi = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, c, cf)
	a = m.M
	n = hi
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n == 0 {
		bR = cc
		goto x
	}
	hk = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[4])))
	if n != ch {
		goto bt
	}
	aM = 1
y:
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto ap
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cn
	if aM == cn {
		goto ao
	}
	hp = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[5])))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if cp == 0 {
		goto bu
	}
	hr = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	t = hr
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	if t != 0 {
		goto bw
	}
	bR = 197
	goto x
bp:
	he = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	B = he
	goto bq
z:
	i = 0
	j = 197
	goto a
A:
	iH = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[6])))
	R = m.Env.X_PyType_Lookup(m, eU, eV)
	a = m.M
	if R == 0 {
		goto bx
	}
	eW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+136))
	if eX != 0 {
		goto by
	}
	eY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eY + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	S = R
	eZ = eW
bA:
	iJ = m.G12
	if eZ == iJ {
		goto bB
	}
	aB = S
	ai = 0
	e4 = b + 84
	e5 = -2147483648
bC:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aC = Fn754(m, aB, e4, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	if ai == e6 {
		goto B
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e7 {
		goto B
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e8
	if e8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e9 {
		goto aq
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fa
	if fa != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fb
	if aC == fb {
		goto C
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fc {
		goto ar
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fd
	if fd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fe {
		goto as
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ff
	if ff != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	bK = iK
bD:
	T = *(*int32)(unsafe.Add(a, uint32(bK)))
	if T == 0 {
		goto bE
	}
	iL = m.G5
	if T != iL {
		goto bF
	}
bE:
	fg = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if fg != 0 {
		bK = fg
		goto bD
	}
	bL = 0
	U = bL
	g = bL
	h = bL
bG:
	iN = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[7])))
	iO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if fk == 0 {
		goto bH
	}
	iP = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, c, fj)
	a = m.M
	x = iP
bI:
	if x == 0 {
		goto g
	}
	fl = 0
	fm = m.Env.PyObject_Size(m, bp)
	a = m.M
	if fm == -1 {
		aj = fl
		goto at
	}
	V = m.Env.PyLong_FromSsize_t(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	if V == 0 {
		aj = fl
		goto at
	}
	W = Fn881(m, x, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	if W != 0 {
		goto bJ
	}
	aj = V
at:
	fn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fn {
		goto au
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fo
	if fo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	if aj == 0 {
		goto g
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fp {
		goto g
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fq
	if fq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a6 == 0 {
		goto D
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fR {
		goto D
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fS
	if fS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	fT = m.G1
	Fn761(m, fT+19806, 198, fT+3916)
	a = m.M
	Fn867(m, a5, b+100, b+104, b+108)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if ao == 0 {
		goto E
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(i6)+64))
	if fU != 0 {
		goto bK
	}
	i7 = m.Env.PyObject_Call(m, f, ao, int32(0))
	a = m.M
	s = i7
av:
	fW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fW {
		goto aw
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fX
	if fX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	fY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fY {
		goto ax
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fZ
	if fZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ax:
	if s == 0 {
		goto E
	}
	je = m.G18
	if s == je {
		goto ay
	}
	jf = m.G17
	if s == jf {
		goto ay
	}
	jg = m.G5
	if s != jg {
		goto bL
	}
ay:
	jh = m.G18
	bP = base.B2i32(s == jh)
bM:
	f0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f0 {
		goto az
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f1
	if f1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	if bP < 0 {
		goto E
	}
	if bP != 0 {
		goto bN
	}
	jj = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn786(m, jj, al, am, an)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
E:
	gj = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = U
	if a8 == 0 {
		goto F
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gk {
		goto F
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gl
	if gl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
F:
	if h == 0 {
		goto G
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gm {
		goto G
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gn
	if gn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	aD = 0
	a9 = 197
	if g == aD {
		i = aD
		j = a9
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gp {
		i = aD
		j = a9
		goto a
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gq
	if gq != 0 {
		i = aD
		j = a9
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = aD
	j = a9
	goto a
ao:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[8])))
	bq = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[9])))
	hy = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bq, hy)
	a = m.M
	if au == cv {
		goto bO
	}
	cx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cx {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cx + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	z = au
bQ:
	hC = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[10])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if cB == 0 {
		goto bR
	}
	hE = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, cA)
	a = m.M
	Z = hE
bS:
	cC = 200
	if Z != 0 {
		goto bT
	}
	i = 0
	j = cC
	goto a
br:
	hj = m.Env.PyObject_GetAttr(m, c, cf)
	a = m.M
	n = hj
	goto bs
bt:
	ci = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hl = m.G26
	if ci == hl {
		hm = *(*int32)(unsafe.Add(a, uint32(n)+8))
		aM = hm & 1
		goto y
	}
	hn = m.G10
	if ci == hn {
		jo = *(*float64)(unsafe.Add(a, uint32(n)+8))
		aM = base.F64_eq(jo, float64(0))
		goto y
	}
	cj = 0
	ho = m.Env.PyObject_RichCompare(m, n, ch, int32(2))
	a = m.M
	ck = Fn862(m, ho)
	a = m.M
	if cj <= ck {
		aM = ck
		goto y
	}
	i = cj
	j = 196
	goto a
bu:
	hs = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	t = hs
	goto bv
bw:
	ht = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[11])))
	C = m.Env.X_PyType_Lookup(m, cq, cr)
	a = m.M
	if C == 0 {
		goto bU
	}
	hu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(hu)+136))
	if cs != 0 {
		goto bV
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		f = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ct + 1
	f = C
	goto A
bV:
	cu = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, C, t, cq)
	a = m.M
	if cu != 0 {
		f = cu
		goto A
	}
	goto z
bU:
	hv = m.G4
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	m.Env.PyErr_SetObject(m, hw, cr)
	a = m.M
	goto z
bO:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto aA
	}
	hz = m.G22
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cy, hA)
	a = m.M
	if hB != 0 {
		goto bW
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
	i = cz
	j = 200
	goto a
aA:
	br = Fn764(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	if br != 0 {
		z = br
		goto bQ
	}
	i = 0
	j = 200
	goto a
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bR:
	hF = m.Env.PyObject_GetAttr(m, c, cA)
	a = m.M
	Z = hF
	goto bS
bT:
	hG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hH = m.G12
	if hG == hH {
		goto bX
	}
	av = z
	cH = b + 84
	aa = 0
	cI = -2147483646
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	d = Fn754(m, av, cH, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if aa == 0 {
		goto H
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cJ {
		goto H
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cK
	if cK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cL {
		goto aB
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cM
	if cM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cN {
		goto aC
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cO
	if cO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aC:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	if d == aw {
		aE = aw
		aF = aw
		aG = aw
		aH = cC
		goto m
	}
	hI = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[5])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if cQ == 0 {
		goto bZ
	}
	hK = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	u = hK
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if u != 0 {
		goto b1
	}
	gu = d
	gv = 201
	goto al
bX:
	aN = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cD {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cD + 1
b2:
	cE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cE {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cE + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cF {
		goto aD
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	av = aO
	cH = b + 80
	aa = aN
	cI = 3
	goto bY
bZ:
	hL = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	u = hL
	goto b0
b1:
	hM = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[11])))
	D = m.Env.X_PyType_Lookup(m, cR, cS)
	a = m.M
	if D == 0 {
		goto b4
	}
	hN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(hN)+136))
	if cT != 0 {
		goto b5
	}
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		e = D
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cU + 1
	e = D
aE:
	hQ = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[6])))
	E = m.Env.X_PyType_Lookup(m, cW, cX)
	a = m.M
	if E == 0 {
		goto b6
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+136))
	if cZ != 0 {
		goto b7
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = c0 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = E
	c1 = cY
b9:
	hS = m.G12
	if c1 == hS {
		goto ca
	}
	ax = F
	ab = 0
	c6 = b + 84
	c7 = -2147483648
cb:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ay = Fn754(m, ax, c6, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	if ab == c8 {
		goto I
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c9 {
		goto I
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = da
	if da != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	db = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < db {
		goto aF
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dc
	if dc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	if ay == dd {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < de {
		goto aG
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = df
	if df != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dg {
		goto aH
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dh
	if dh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	bt = hT
cc:
	G = *(*int32)(unsafe.Add(a, uint32(bt)))
	if G == 0 {
		goto cd
	}
	hU = m.G5
	if G != hU {
		goto ce
	}
cd:
	di = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if di != 0 {
		bt = di
		goto cc
	}
	bu = 0
	aS = bu
	v = bu
	w = bu
cf:
	hW = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[7])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if dm == 0 {
		goto cg
	}
	hY = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, c, dl)
	a = m.M
	o = hY
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	if o != 0 {
		goto ci
	}
	ec = 202
cj:
	ed = 0
	k = ed
	l = ed
	A = ec
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto K
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ee {
		goto K
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ef
	if ef != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto L
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eg {
		goto L
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eh
	if eh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
L:
	ei = m.G1
	Fn761(m, ei+19806, A, ei+3916)
	a = m.M
	Fn867(m, aR, b+104, b+108, b+100)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if ah == 0 {
		goto M
	}
	it = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(it)+64))
	if ej != 0 {
		goto ck
	}
	iu = m.Env.PyObject_Call(m, e, ah, int32(0))
	a = m.M
	r = iu
aI:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto aJ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < en {
		goto aK
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eo
	if eo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aK:
	if r == 0 {
		goto M
	}
	iB = m.G18
	if r == iB {
		goto aL
	}
	iC = m.G17
	if r == iC {
		goto aL
	}
	iD = m.G5
	if r != iD {
		goto cl
	}
aL:
	iE = m.G18
	bH = base.B2i32(r == iE)
cm:
	ep = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ep {
		goto aM
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eq
	if eq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aM:
	if bH < 0 {
		goto M
	}
	if bH != 0 {
		goto cn
	}
	iG = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn786(m, iG, ae, af, ag)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
M:
	er = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = aS
	if a1 == 0 {
		goto N
	}
	es = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < es {
		goto N
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = et
	if et != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
N:
	if v == 0 {
		goto O
	}
	eu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eu {
		goto O
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ev
	if ev != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if w == 0 {
		goto P
	}
	ew = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ew {
		goto P
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ex
	if ex != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	aE = k
	aF = d
	aG = l
	aH = 201
	goto m
c:
	eR = m.G5
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < eS {
		ap = P
		aq = d
		ar = eR
		as = Q
		goto aj
	}
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(eT))) = eS + 1
	ap = P
	aq = d
	ar = eT
	as = Q
	goto aj
aN:
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	P = eO
	Q = eP
	goto c
n:
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d8 {
		goto aO
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d9
	if d9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	if O != 0 {
		goto co
	}
	aE = p
	aF = d
	aG = q
	aH = 201
	goto m
cp:
	in = m.G1
	io = m.Env.Py_EnterRecursiveCall(m, in+12755)
	a = m.M
	if io != 0 {
		O = d0
		goto n
	}
	d7 = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, e, d1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d7 != 0 {
		O = d7
		goto n
	}
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip != 0 {
		goto cq
	}
	iq = m.G1
	ir = m.G20
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	m.Env.PyErr_SetString(m, is, iq+51292)
	a = m.M
cq:
	O = 0
	goto n
h:
	d5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d5 {
		k = J
		l = K
		A = N
		goto b
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d6
	if d6 != 0 {
		k = J
		l = K
		A = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	k = J
	l = K
	A = N
	goto b
aP:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	p = bE
	q = bE
cr:
	ih = Fn860(m, ad, dO, b+96, b+100, b+108, dN)
	a = m.M
	switch ih + 1 {
	case 0:
		goto cs
	case 1:
		goto ct
	default:
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto Q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dP {
		goto Q
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dQ
	if dQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto R
	}
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dR {
		goto R
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	if dS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dT + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, ij, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto aQ
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if aA != 0 {
		goto cv
	}
	k = bG
	l = bF
	A = 204
	goto b
aR:
	ad = I
	dN = dF
	dO = 0
	goto aP
o:
	aE = aX
	aF = d
	aG = 0
	aH = aY
	goto m
aS:
	aX = 0
	aY = 201
	goto o
b5:
	cV = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, D, u, cR)
	a = m.M
	if cV != 0 {
		e = cV
		goto aE
	}
	goto aS
b4:
	hO = m.G4
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	m.Env.PyErr_SetObject(m, hP, cS)
	a = m.M
	goto aS
J:
	bC = 0
	bD = 201
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dL {
		aX = bC
		aY = bD
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dM
	if dM != 0 {
		aX = bC
		aY = bD
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aX = bC
	aY = bD
	goto o
b6:
	ie = m.G4
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	m.Env.PyErr_SetObject(m, ig, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto J
b7:
	aP = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, E, u, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	if aP == 0 {
		goto J
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	F = aP
	c1 = hR
	goto b9
ca:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(F)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c2 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c2 + 1
cw:
	c3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c3 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c3 + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c4 {
		goto aT
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c5
	if c5 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aT:
	ax = aQ
	ab = bs
	c6 = b + 80
	c7 = 1
	goto cb
ce:
	dj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dj {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dj + 1
cy:
	bv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dk {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dk + 1
cz:
	hV = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	aS = G
	v = bv
	w = hV
	goto cf
cg:
	hZ = m.Env.PyObject_GetAttr(m, c, dl)
	a = m.M
	o = hZ
	goto ch
ci:
	aT = 202
	aU = 0
	dn = m.Env.PyObject_Size(m, bp)
	a = m.M
	if dn == -1 {
		J = 0
		K = aU
		L = o
		N = aT
		goto h
	}
	bw = m.Env.PyObject_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	if bw == -1 {
		J = 0
		K = aU
		L = o
		N = aT
		goto h
	}
	ac = m.Env.PyLong_FromSsize_t(m, dn-bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	if ac == 0 {
		J = 0
		K = aU
		L = o
		N = aT
		goto h
	}
	H = Fn881(m, o, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	if H == 0 {
		J = 0
		K = aU
		L = o
		N = aT
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < do {
		goto aU
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dp
	if dp != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto aV
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aV:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
	h0 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[7])))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(h1)+76))
	if du == ds {
		goto cA
	}
	h2 = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, c, dt, H)
	a = m.M
	dv = h2
cB:
	dw = 0
	if dw <= dv {
		goto cC
	}
	k = 0
	l = dw
	A = 202
	goto b
cA:
	h3 = m.Env.PyObject_SetAttr(m, c, dt, H)
	a = m.M
	dv = h3
	goto cB
cC:
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		goto aW
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aW:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	h4 = m.G5
	if d != h4 {
		goto cD
	}
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dz + 20011
	h5 = m.G4
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, dz+124562, b)
	a = m.M
	dH = bx
cE:
	k = 0
	l = dH
	A = 203
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	if az != 0 {
		ad = az
		dN = bA
		dO = bB
		goto aP
	}
	ec = 203
	goto cj
p:
	az = aV
	bA = 0
	bB = aW
	goto S
cF:
	id = m.Env.PyObject_GetIter(m, d)
	a = m.M
	aV = id
	aW = 0
	goto p
cG:
	dI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ib = m.G13
	if dI == ib {
		goto aR
	}
	ic = m.G14
	if dI == ic {
		goto aR
	}
	by = m.Env.PyObject_GetIter(m, I)
	a = m.M
	bz = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dJ {
		aV = by
		aW = bz
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dK
	if dK != 0 {
		aV = by
		aW = bz
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aV = by
	aW = bz
	goto p
cD:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h8 = m.G16
	h9 = m.G1
	if dA == h8 {
		goto cH
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[13])))
	ia = m.G35
	if dA != ia {
		goto cI
	}
cH:
	dC = m.Env.PyDict_Size(m, d)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if dD <= 1073741823 {
		goto cJ
	}
	az = d
	bA = 1
	bB = dC
	goto S
cI:
	if dB == 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	dF = 0
	I = m.Env.PyObject_VectorcallMethod(m, dB, b+80, int32(-2147483647), dF)
	a = m.M
	if I != 0 {
		goto cG
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dG
	dH = dG
	goto cE
cJ:
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dD + dE
	az = d
	bA = dE
	bB = dC
	goto S
cs:
	d3 = 203
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d4 == 0 {
		k = p
		l = q
		A = d3
		goto b
	}
	J = p
	K = q
	L = d4
	N = d3
	goto h
ct:
	dY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dY {
		goto aX
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dZ
	if dZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aX:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d0
	Fn742(m, v)
	a = m.M
	Fn742(m, aS)
	a = m.M
	Fn742(m, w)
	a = m.M
	ik = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[14])))
	il = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(il)+64))
	if d2 != 0 {
		goto cp
	}
	im = m.Env.PyObject_Call(m, e, d1, int32(0))
	a = m.M
	O = im
	goto n
cv:
	dW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dW {
		goto aY
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dX
	if dX != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	p = bG
	q = bF
	goto cr
co:
	ea = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ea {
		P = p
		Q = q
		goto c
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eb
	if eb != 0 {
		P = p
		Q = q
		goto c
	}
	eO = p
	eP = q
	eQ = O
	goto aN
cn:
	if ae == 0 {
		goto T
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ey {
		goto T
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ez
	if ez != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
T:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eA
	if af == eA {
		goto U
	}
	eB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eB {
		goto U
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eC
	if eC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eD
	if ag == eD {
		goto V
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eE {
		goto V
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eF
	if eF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
V:
	eG = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = aS
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eH
	if a2 == eH {
		goto W
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eI {
		goto W
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eJ
	if eJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	if v == 0 {
		goto X
	}
	eK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eK {
		goto X
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eL
	if eL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	if w == 0 {
		P = k
		Q = l
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eM {
		P = k
		Q = l
		goto c
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eN
	if eN != 0 {
		P = k
		Q = l
		goto c
	}
	eO = k
	eP = l
	eQ = w
	goto aN
ck:
	iv = m.G1
	iw = m.Env.Py_EnterRecursiveCall(m, iv+12755)
	a = m.M
	if iw != 0 {
		goto aZ
	}
	ek = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, e, ah, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ek != 0 {
		r = ek
		goto aI
	}
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix != 0 {
		goto aZ
	}
	iy = m.G1
	iz = m.G20
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	m.Env.PyErr_SetString(m, iA, iy+51292)
	a = m.M
aZ:
	r = 0
	goto aI
cl:
	iF = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bH = iF
	goto cm
d:
	gg = m.G5
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < gh {
		y = gg
		goto f
	}
	gi = m.G5
	*(*int32)(unsafe.Add(a, uint32(gi))) = gh + 1
	y = gi
	goto f
a0:
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
	goto d
C:
	bN = 0
	bO = 197
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		i = bN
		j = bO
		goto a
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fQ
	if fQ != 0 {
		i = bN
		j = bO
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = bN
	j = bO
	goto a
bx:
	i4 = m.G4
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetObject(m, i5, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto C
by:
	a3 = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, R, t, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	if a3 == 0 {
		goto C
	}
	iI = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	S = a3
	eZ = iI
	goto bA
bB:
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e0 + 1
cK:
	e1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e1 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = e1 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	e2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e2 {
		goto a1
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e3
	if e3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a1:
	aB = a4
	ai = bJ
	e4 = b + 80
	e5 = 1
	goto bC
bF:
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fh + 1
cM:
	bM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fi {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fi + 1
cN:
	iM = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	g = iM
	h = bM
	goto bG
bH:
	iQ = m.Env.PyObject_GetAttr(m, c, fj)
	a = m.M
	x = iQ
	goto bI
bJ:
	fr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fr {
		goto a2
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fs
	if fs != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ft {
		goto a3
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fu
	if fu != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a3:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fv
	iR = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[7])))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(iS)+76))
	if fx == fv {
		goto cO
	}
	iT = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, c, fw, W)
	a = m.M
	fy = iT
cP:
	if fy < 0 {
		goto g
	}
	fz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fz {
		goto a4
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fA
	if fA != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a4:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fB
	if h == fB {
		goto Y
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fC {
		goto Y
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fD
	if fD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	if U == 0 {
		goto Z
	}
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fE {
		goto Z
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fF
	if fF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	if g == 0 {
		goto aa
	}
	fG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fG {
		goto aa
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fH
	if fH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	iV = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[14])))
	iW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(iW)+64))
	if fJ != 0 {
		goto cQ
	}
	iX = m.Env.PyObject_Call(m, f, fI, int32(0))
	a = m.M
	ak = iX
a5:
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fL {
		goto a6
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fM
	if fM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a6:
	if ak == 0 {
		goto z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fN {
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fO
	if fO != 0 {
		goto d
	}
	gf = ak
	goto a0
cO:
	iU = m.Env.PyObject_SetAttr(m, c, fw, W)
	a = m.M
	fy = iU
	goto cP
cQ:
	iY = m.G1
	iZ = m.Env.Py_EnterRecursiveCall(m, iY+12755)
	a = m.M
	if iZ != 0 {
		goto a7
	}
	fK = m.T0[fJ].(func(*base.Module, int32, int32, int32) int32)(m, f, fI, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fK != 0 {
		ak = fK
		goto a5
	}
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 != 0 {
		goto a7
	}
	i1 = m.G1
	i2 = m.G20
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	m.Env.PyErr_SetString(m, i3, i1+51292)
	a = m.M
a7:
	ak = 0
	goto a5
bK:
	i8 = m.G1
	i9 = m.Env.Py_EnterRecursiveCall(m, i8+12755)
	a = m.M
	if i9 != 0 {
		goto a8
	}
	fV = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, f, ao, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fV != 0 {
		s = fV
		goto av
	}
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja != 0 {
		goto a8
	}
	jb = m.G1
	jc = m.G20
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	m.Env.PyErr_SetString(m, jd, jb+51292)
	a = m.M
a8:
	s = 0
	goto av
bL:
	ji = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bP = ji
	goto bM
bN:
	if al == 0 {
		goto ab
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f2 {
		goto ab
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f3
	if f3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ab:
	if am == 0 {
		goto ac
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f4 {
		goto ac
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f5
	if f5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	if an == 0 {
		goto ad
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f6 {
		goto ad
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f7
	if f7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	f8 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = U
	if a7 == 0 {
		goto ae
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f9 {
		goto ae
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ga
	if ga != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ae:
	if h == 0 {
		goto af
	}
	gb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gb {
		goto af
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gc
	if gc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	if g == 0 {
		goto d
	}
	gd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gd {
		goto d
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ge
	if ge != 0 {
		goto d
	}
	gf = g
	goto a0
}
func Fn1896(m *base.Module, l0 int32) int32 {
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
	ch = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[15]))) = l0
	bc = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[16]))) = bc
	bF = 0
	if bc != 0 {
		goto aw
	}
	f = bF
	g = 1
a:
	jN = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[15])))
	if f7 == 0 {
		goto ax
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[16])))
	if f^1|base.B2i32(jP == 0) != 0 {
		bE = f7
		goto ay
	}
	cf = m.G1
	Fn1914(m, cf+59608, g, cf+3356)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[15])))
	if f8 == 0 {
		goto e
	}
	bE = f8
ay:
	jQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[15]))) = 0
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
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[15])))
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
	m.Env.PyErr_SetString(m, gg, ge+122766)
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
	cm = m.Env.PyImport_AddModuleRef(m, cl+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[17]))) = cm
	if cm == 0 {
		f = bF
		g = 1
		goto a
	}
	cn = m.G1
	co = m.Env.PyImport_AddModuleRef(m, cn+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[18]))) = co
	if co == 0 {
		f = bF
		g = 1
		goto a
	}
	cp = 0
	bG = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[15])))
	gi = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[17])))
	gj = m.Env.PyObject_SetAttrString(m, gh, bG+95542, gi)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bI + 59613
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bI + 54148
	cr = d + 48
	gl = m.Env.PyOS_snprintf(m, cr, int32(200), bI+72410, d+cq)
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
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[19]))) = cu
	if cu == 0 {
		f = ct
		g = 1
		goto a
	}
	cv = 0
	cw = m.G1
	cx = m.Env.PyBytes_FromStringAndSize(m, cw+124857, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[20]))) = cx
	if cx == 0 {
		f = cv
		g = 1
		goto a
	}
	cy = 0
	cz = m.G1
	cA = m.Env.PyUnicode_FromStringAndSize(m, cz+124857, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[21]))) = cA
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
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp+225136+bL))))
	al = cC
	bd = gq | 65280
	S = bL + 1
aE:
	if bd&1 == 0 {
		goto aF
	}
	gr = m.G1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr+225136+S))))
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
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(gw+224832+bh))))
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
	cF = gt + 225136 + S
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
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu+225136+S+2))))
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
	m.Env.PyErr_SetString(m, jM, jK+71391)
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
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[22]))) = cN
	if cN == 0 {
		goto h
	}
	gA = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, bk+44, int32(46))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[23]))) = cO
	if cO == 0 {
		goto h
	}
	gB = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, bk+90, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[24]))) = cP
	if cP == 0 {
		goto h
	}
	gC = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, bk+143, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[25]))) = cQ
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
	gE = *(*int32)(unsafe.Add(a, uint32(gD+962660+bT)))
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
	cW = Fn1897(m, 0, cV+792960, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[26]))) = cW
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
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(gy+962660+bh+116))) = bj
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
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[27])))
	if gM == 0 {
		goto aS
	}
	bU = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[15])))
	gO = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[28])))
	gP = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[29])))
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
	gS = m.Env.PyDict_GetItemString(m, bV, gR+59613)
	a = m.M
	if gS != 0 {
		goto aT
	}
	c0 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[15])))
	gU = m.Env.PyDict_SetItemString(m, bV, c0+59613, gT)
	a = m.M
	if gU < 0 {
		goto c
	}
aT:
	gV = Fn1898(m)
	a = m.M
	if gV < 0 {
		goto c
	}
	gW = Fn1899(m)
	a = m.M
	if gW < 0 {
		goto c
	}
	gX = Fn1900(m)
	a = m.M
	if gX < 0 {
		goto c
	}
	gY = Fn1901(m)
	a = m.M
	if gY < 0 {
		goto c
	}
	gZ = Fn1902(m)
	a = m.M
	if gZ < 0 {
		goto c
	}
	am = 1
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[30])))
	c1 = 0
	an = Fn1903(m, g1, c1, c1)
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
	g2 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[16])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[31])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[32])))
	ao = Fn1903(m, g6, bl, bl)
	a = m.M
	if ao == 0 {
		f = am
		g = 4
		goto a
	}
	c6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[16])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[32])))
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
	ha = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[34])))
	T = Fn1903(m, hb, d+48, 1)
	a = m.M
	if T == 0 {
		f = 1
		g = 6
		goto a
	}
	da = 6
	hc = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[33])))
	ap = Fn1904(m, T, db)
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
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[16])))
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
	hg = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[36])))
	U = Fn1903(m, hh, d+48, 1)
	a = m.M
	if U == 0 {
		f = 1
		g = 8
		goto a
	}
	di = 8
	hi = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[35])))
	aq = Fn1904(m, U, dj)
	a = m.M
	if aq == 0 {
		fI = U
		fJ = di
		goto J
	}
	dk = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[16])))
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
	hm = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[38])))
	V = Fn1903(m, hn, d+48, 1)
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
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[37])))
	ar = Fn1904(m, V, dr)
	a = m.M
	if ar == 0 {
		fI = V
		fJ = dq
		goto J
	}
	ds = 0
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[16])))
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
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[32])))
	N = Fn1905(m, ht)
	a = m.M
	if N == 0 {
		goto O
	}
	hu = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[39])))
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
	w = Fn1907(m, s)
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
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[28])))
	aI = Fn1905(m, hz)
	a = m.M
	if aI == 0 {
		fG = 11
		fH = W
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aI
	as = Fn1906(m, W, d+52, -2147483647)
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
	hA = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[16])))
	hB = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[40])))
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
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[37])))
	O = Fn1905(m, hE)
	a = m.M
	if O == 0 {
		f = 1
		g = 14
		goto a
	}
	hF = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[41])))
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
	c = Fn1907(m, r)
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
	e = Fn1908(m, c)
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
	dT = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[42])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[43])))
	hK = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[44])))
	b = Fn1909(m, e, c, dT, dT, hJ, hK)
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
	hM = m.Env.PyDict_SetItemString(m, b, hL+96495, r)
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
	hN = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[45])))
	hO = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[46])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[47])))
	hR = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[48])))
	hS = m.Env.PyDict_SetItem(m, x, hQ, hR)
	a = m.M
	if hS < b0 {
		bp = x
		bq = bZ
		br = b0
		goto j
	}
	aJ = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[49])))
	hU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[43])))
	hV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[16])))
	hW = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[50])))
	F = Fn1910(m, aJ+792896, hT, hU, hV, hW)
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
	hZ = m.G16
	h0 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[51])))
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
	h3 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[52])))
	h4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[53])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[54])))
	h7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[55])))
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
	h9 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[56])))
	ia = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[57])))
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
	ic = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[47])))
	id = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[35])))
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
	ig = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[58])))
	ih = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[43])))
	ii = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[16])))
	ij = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[59])))
	t = Fn1910(m, aL+792912, ig, ih, ii, ij)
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
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[60])))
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
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[37])))
	P = Fn1905(m, io)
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
	ee = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[61])))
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
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = iu + 923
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
	iw = m.G16
	ix = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[62])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[52])))
	iB = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[53])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[54])))
	iE = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[55])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[63])))
	iH = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[64])))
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
	iJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[47])))
	iK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[48])))
	iL = m.Env.PyDict_SetItem(m, i, iJ, iK)
	a = m.M
	if iL < b3 {
		bp = i
		bq = au
		br = b3
		goto j
	}
	aN = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[65])))
	iN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[43])))
	iO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[16])))
	iP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[66])))
	u = Fn1910(m, aN+792928, iM, iN, iO, iP)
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
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[60])))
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
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[37])))
	Q = Fn1905(m, iU)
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
	ew = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = i0 + 924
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
	i2 = m.G16
	i3 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[68])))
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
	i6 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[47])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[69])))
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
	i9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[70])))
	ja = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[43])))
	jb = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[16])))
	jc = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[71])))
	Y = Fn1910(m, aR+792944, i9, ja, jb, jc)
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
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Y
	Z = Fn1906(m, jf, d+52, -2147483647)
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
	jh = m.G16
	ji = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[73])))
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
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[42])))
	aa = Fn1913(m, e, jm, c, b)
	a = m.M
	if aa == 0 {
		b9 = eO
		goto r
	}
	jn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	eP = 0
	eQ = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[16])))
	jp = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[42])))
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
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[42])))
	av = Fn1905(m, js)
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
	y = Fn1908(m, w)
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
	fb = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[74])))
	jt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[43])))
	ju = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[75])))
	H = Fn1909(m, y, w, fb, fb, jt, ju)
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
	jw = m.Env.PyDict_SetItemString(m, H, jv+96495, s)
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
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[74])))
	R = Fn1913(m, y, jy, w, H)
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
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[33])))
	aT = Fn1905(m, jB)
	a = m.M
	if aT == 0 {
		b8 = ff
		goto w
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fg
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jD
	aU = Fn1906(m, aT, d+52, -2147483647)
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
	aw = Fn1906(m, aU, d+52, -2147483647)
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
	jE = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[16])))
	jF = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[74])))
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
	jH = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[16])))
	jI = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[77])))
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
	m.Env.PyErr_SetString(m, jU, jS+59608)
	a = m.M
	goto e
az:
	gb = 0
	goto aA
}
func Fn2353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn4307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hD, b, cR, hE, aZ, cS, bS, cT, bT, cU, hF, hG, bU, cV, bV, cW int32
	var a0, hH, hI, hJ, hK, hL, cX, bW, bX, cY, hM, cZ, c0, bY, V, W int32
	var hN, hO, hP, hQ, c1, ap, d, X, hR, c2, hS, c3, hT, hU, e, c4 int32
	var hV, c5, hW, c6, hX, hY, c, hZ, c7, h0, c8, h1, h2, F, c9, h3 int32
	var h4, da, db, dc, dd, de, bZ, a1, b0, G, h5, h6, x, df, h7, h8 int32
	var aq, dg, dh, di, dj, dk, dl, dm, dn, do, dp, b1, dq, dr, ds, dt int32
	var du, h9, b2, ia, ar, dv, dw, ib, ic, id, dx, Y, ie, ig, Z, aa int32
	var dy, dz, b3, b4, dA, dB, H, y, a2, a3, as, dC, dD, dE, dF, dG int32
	var dH, b5, dI, dJ, dK, ih, ii, dL, at, dM, dN, dO, dP, b6, dQ, ij int32
	var b7, ik, au, dR, dS, il, im, in, dT, j, io, dU, ip, dV, iq, ir int32
	var a4, is, it, a5, b8, dW, dX, dY, dZ, d0, d1, d2, av, iu, a6, d3 int32
	var d4, b9, d5, d6, d7, d8, k, d9, iv, iw, ea, eb, ec, ed, ee, a7 int32
	var ix, ef, iy, ca, a8, a9, ba, eg, f, bb, aw, cb, cc, z, A, I int32
	var iz, iA, eh, iB, cd, ei, ce, ej, ek, cf, bc, cg, el, iC, iD, iE int32
	var em, en, eo, ep, eq, er, i, es, et, eu, ev, ew, iF, ch, iG, ax int32
	var ex, ey, iH, iI, iJ, ez, ab, iK, iL, ac, ad, eA, eB, ci, cj, eC int32
	var eD, B, J, bd, be, ay, eE, eF, eG, eH, eI, eJ, eK, eL, eM, ae int32
	var iM, ck, K, iN, eN, cl, eO, cm, eP, iO, af, q, r, eQ, iP, iQ int32
	var eR, eS, eT, bf, iR, eU, cn, bg, s, L, t, iS, iT, eV, iU, co int32
	var eW, cp, eX, cq, eY, bh, cr, eZ, iV, iW, iX, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, iY, cs, iZ, az, fb, fc, i0, i1, i2, fd int32
	var ag, i3, i4, ah, ai, fe, ff, ct, cu, fg, fh, C, N, bi, bj, aA int32
	var fi, fj, fk, fl, fm, fn, fo, fp, bk, fq, fr, fs, ft, i5, i6, aj int32
	var aB, fu, fv, cv, cw, fw, fx, O, D, bl, bm, aC, fy, fz, fA, fB int32
	var fC, fD, fE, i7, cx, cy, cz, fF, bn, bo, bp, bq, fG, fH, aD, u int32
	var aE, fI, br, fJ, fK, fL, bs, fM, fN, fO, fP, i8, P, E, i9, fQ int32
	var ja, jb, jc, jd, je, cA, fR, fS, cB, jf, fT, cC, fU, jg, jh, cD int32
	var fV, g, bt, fW, ji, cE, jj, aF, fX, fY, jk, jl, jm, fZ, Q, f0 int32
	var cF, h, f1, f2, cG, jn, f3, f4, jo, jp, jq, jr, js, jt, ju, jv int32
	var jw, jx, jy, bu, jz, bv, cH, f5, l, f6, jA, jB, jC, f7, f8, aG int32
	var f9, ga, jD, jE, bw, gb, gc, gd, ge, gf, gg, gh, bx, jF, ak, jG int32
	var by, gi, gj, gk, gl, gm, gn, bz, gp, gq, gr, gs, gt, gu, al, am int32
	var cI, an, aH, bA, gv, gw, gx, gy, gz, gA, gB, v, cJ, jH, gC, gD int32
	var cK, gE, aI, gF, cL, gG, aJ, gH, aK, gI, gJ, gK, bB, gL, gM, gN int32
	var gO, gP, gQ, ao, bC, bD, jI, jJ, bE, gR, gS, gT, gU, gV, gW, cM int32
	var aL, gX, bF, gY, gZ, g0, g1, g2, g3, g4, g5, n, o, p, aM, aN int32
	var aO, aP, bG, g6, g7, g8, g9, aQ, ha, hb, hc, hd, he, hf, hg, cN int32
	var cO, cP, cQ, bH, hh, hi, bI, hj, hk, hl, bJ, bK, bL, bM, aR, aS int32
	var aT, aU, aV, hm, hn, R, S, w, T, U, ho, hp, hq, hr, hs, ht int32
	var bN, hu, hv, bO, hw, hx, aW, bP, jK, jL, jM, bQ, hy, hz, bR, hA int32
	var hB, hC, aX, aY int32
	var jN int64
	_, _, _, _ = hJ, jG, jJ, jM
	hD = m.G0
	b = hD - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cR = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hE
	jN = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jN
	if l3 == 0 {
		goto ag
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto d
	}
	if aZ == 0 {
		goto ag
	}
	cS = l1 + l2<<2
	switch l2 {
	case 0:
		goto bh
	case 1:
		goto ah
	case 2:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 11092
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0 + 27538
	hH = m.G15
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, a0+124398, b)
	a = m.M
e:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bR == 0 {
		goto m
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hA {
		goto m
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hB
	if hB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
m:
	hC = m.G1
	Fn4106(m, hC+11076, 1115, hC+3479)
	a = m.M
	aX = 0
	aY = b
f:
	m.G0 = aY + 128
	return aX
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bQ == 0 {
		goto e
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hy {
		goto e
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hz
	if hz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP + 11092
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP + 27538
	jK = m.G15
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_Format(m, jL, bP+124398, b+32)
	a = m.M
	goto d
bk:
	aW = V + 2
	goto b
bl:
	aW = V + 3
	goto b
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	hR = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[80])))
	hS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if c3 == X {
		goto bm
	}
	hT = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, d, c2)
	a = m.M
	e = hT
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	c4 = 0
	if e != 0 {
		goto bo
	}
	hf = 1116
bp:
	hg = 0
	cN = c4
	cO = hg
	cP = hg
	cQ = hf
ai:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bH == 0 {
		goto n
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hh {
		goto n
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hi
	if hi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
n:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bI == 0 {
		goto o
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hj {
		goto o
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hk
	if hk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
o:
	hl = m.G1
	Fn4106(m, hl+11076, cQ, hl+3479)
	a = m.M
	bJ = cN
	bK = 0
	bL = cO
	bM = cP
aj:
	if e == 0 {
		R = bJ
		S = bK
		w = b
		T = bL
		U = bM
		goto p
	}
	aR = bJ
	aS = bK
	aT = b
	aU = bL
	aV = bM
ak:
	hm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hm {
		R = aR
		S = aS
		w = aT
		T = aU
		U = aV
		goto p
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hn
	if hn != 0 {
		R = aR
		S = aS
		w = aT
		T = aU
		U = aV
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = aR
	S = aS
	w = aT
	T = aU
	U = aV
p:
	if U == 0 {
		goto q
	}
	ho = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ho {
		goto q
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hp
	if hp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	if T == 0 {
		goto r
	}
	hq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hq {
		goto r
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hr
	if hr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	if R == 0 {
		goto s
	}
	hs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hs {
		goto s
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ht
	if ht != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	bN = *(*int32)(unsafe.Add(a, uint32(w)+64))
	if bN == 0 {
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hu {
		goto t
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hv
	if hv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
t:
	bO = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if bO == 0 {
		aX = S
		aY = w
		goto f
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hw {
		aX = S
		aY = w
		goto f
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hx
	if hx != 0 {
		aX = S
		aY = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	aX = S
	aY = w
	goto f
al:
	cX = (2 - l2) & 3
	if cX == 0 {
		bY = l2
		goto bq
	}
	bW = l2
	bX = b + 64 + l2<<2
	cY = cX
br:
	hM = *(*int32)(unsafe.Add(a, uint32(bX)))
	if hM == 0 {
		aW = bW
		goto b
	}
	cZ = bW + 1
	c0 = cY + -1
	if c0 != 0 {
		bW = cZ
		bX = bX + 4
		cY = c0
		goto br
	}
	bY = cZ
bq:
	if uint32(l2+1) < 3 {
		goto g
	}
	V = bY
	W = b + 64 + bY<<2
bs:
	hN = *(*int32)(unsafe.Add(a, uint32(W)))
	if hN == 0 {
		aW = V
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if hO != 0 {
		goto bt
	}
	aW = V + 1
	goto b
bh:
	hK = m.G1
	hL = Fn4198(m, l3, cS, b+80, b+64, l2, aZ, hK+11092)
	a = m.M
	if hL < 0 {
		goto d
	}
	goto al
ag:
	if l2 != 2 {
		goto bj
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cV {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cV + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cW {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cW + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	goto g
ah:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cU {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cU + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	hF = m.G1
	hG = Fn4198(m, l3, cS, b+80, b+64, l2, aZ, hF+11092)
	a = m.M
	if hG < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto al
bi:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cT {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cT + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	goto ah
bt:
	hP = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if hP == 0 {
		goto bk
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if hQ == 0 {
		goto bl
	}
	c1 = V + 4
	if c1 != 2 {
		V = c1
		W = W + 16
		goto bs
	}
	goto g
bm:
	hU = m.Env.PyObject_GetAttr(m, d, c2)
	a = m.M
	e = hU
	goto bn
bo:
	hV = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[81])))
	hW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if c6 == 0 {
		goto by
	}
	hX = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	c = hX
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if c != 0 {
		goto bA
	}
	hf = 1117
	goto bp
by:
	hY = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	c = hY
	goto bz
bA:
	hZ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[82])))
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if c8 == 0 {
		goto bB
	}
	h1 = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, d, c7)
	a = m.M
	F = h1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	if F != 0 {
		goto bD
	}
	hd = c4
	he = 1119
bE:
	cN = hd
	cO = 0
	cP = c
	cQ = he
	goto ai
bB:
	h2 = m.Env.PyObject_GetAttr(m, d, c7)
	a = m.M
	F = h2
	goto bC
bD:
	c9 = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[83])))
	da = Fn4223(m, F, h4)
	a = m.M
	if c9 <= da {
		goto bF
	}
	n = 0
	o = 1119
	p = c9
a:
	aM = n
	aN = 0
	aO = o
	aP = p
h:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bG == 0 {
		goto u
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g6 {
		goto u
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g7
	if g7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
u:
	g8 = aM
	g9 = aO
	aQ = aP
	ha = aN
bG:
	if aQ == 0 {
		goto v
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hb {
		goto v
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hc
	if hc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	cN = g8
	cO = ha
	cP = c
	cQ = g9
	goto ai
bF:
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto am
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dd
	if da == dd {
		goto bH
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = de + 1
bI:
	bZ = m.Env.PySequence_List(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	a1 = 0
	b0 = 1120
	if bZ == a1 {
		goto an
	}
	G = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	if G == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	h5 = m.G55
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h6 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	if x != 0 {
		goto bJ
	}
	n = a1
	o = b0
	p = d
	goto a
an:
	n = a1
	o = b0
	p = d
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	du = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[85])))
	b2 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[86])))
	ia = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, h9, b2, ia)
	a = m.M
	if ar == 0 {
		goto bL
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dv {
		Y = ar
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dv + 1
	Y = ar
ao:
	ie = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ig = m.G12
	if ie == ig {
		goto bM
	}
	H = c
	y = 0
	a2 = b + 84
	a3 = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	as = Fn4115(m, H, a2, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	if y == 0 {
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dC {
		goto x
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dD
	if dD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dG {
		goto aq
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dH
	if dH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	if as == b5 {
		g5 = b5
		goto ar
	}
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		goto as
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dJ
	if dJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dK + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	dL = 0
	at = m.Env.PyObject_VectorcallMethod(m, ii, b+80, int32(-2147483646), dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dM {
		goto at
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dN
	if dN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if at != 0 {
		goto bO
	}
	n = 0
	o = 1124
	p = dL
	goto a
bJ:
	df = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < df {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = df + 1
bP:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[88])))
	aq = m.Env.PyObject_VectorcallMethod(m, h8, b+80, int32(-2147483645), x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto au
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto av
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto aw
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aw:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dn
	if aq == dn {
		n = a1
		o = b0
		p = dk
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < do {
		goto ax
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dp
	if dp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ax:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b1
	dq = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if !(dr <= 1073741823) {
		aR = 0
		aS = dq
		aT = b
		aU = b1
		aV = c
		goto ak
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr + 1
	aR = 0
	aS = ds
	aT = b
	aU = b1
	aV = c
	goto ak
ar:
	n = 0
	o = 1123
	p = g5
	goto a
ay:
	g5 = 0
	goto ar
bL:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bQ
	}
	ib = m.G22
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_GivenExceptionMatches(m, dw, ic)
	a = m.M
	if id == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dx = Fn4119(m, b2)
	a = m.M
	if dx == 0 {
		goto ay
	}
	Y = dx
	goto ao
bM:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dy {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dy + 1
bR:
	dz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dz {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dz + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	b3 = 2
	b4 = b + 80
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		H = aa
		y = Z
		a2 = b4
		a3 = b3
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		H = aa
		y = Z
		a2 = b4
		a3 = b3
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = aa
	y = Z
	a2 = b4
	a3 = b3
	goto w
bO:
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dO {
		goto az
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dP
	if dP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	dQ = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[85])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[89])))
	ik = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, ij, b7, ik)
	a = m.M
	if au == b6 {
		goto bT
	}
	dR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dR {
		j = au
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dR + 1
	j = au
aA:
	io = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[90])))
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if dV == 0 {
		goto bU
	}
	iq = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, d, dU)
	a = m.M
	a4 = iq
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	if a4 != 0 {
		goto bW
	}
	n = 0
	o = 1126
	p = j
	goto a
aB:
	g4 = 0
	n = g4
	o = 1126
	p = g4
	goto a
bT:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto bX
	}
	il = m.G22
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, dS, im)
	a = m.M
	if in == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dT = Fn4119(m, b7)
	a = m.M
	if dT == 0 {
		goto aB
	}
	j = dT
	goto aA
bU:
	ir = m.Env.PyObject_GetAttr(m, d, dU)
	a = m.M
	a4 = ir
	goto bV
bW:
	is = *(*int32)(unsafe.Add(a, uint32(j)+4))
	it = m.G12
	if is == it {
		goto bY
	}
	d0 = b + 84
	d1 = 0
	d2 = -2147483646
	av = j
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d1
	iu = Fn4115(m, av, d0, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iu
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == 0 {
		goto y
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d3 {
		goto y
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = d4
	if d4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < d5 {
		goto aC
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = d6
	if d6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d7 {
		goto aD
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d8
	if d8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if k != 0 {
		goto b0
	}
	hd = 0
	he = 1126
	goto bE
bY:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dW + 1
b1:
	dX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dX {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dX + 1
b2:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		goto aE
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	d0 = b + 80
	d1 = a5
	d2 = 3
	av = b8
	goto bZ
b0:
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iv = m.G14
	if d9 == iv {
		goto b3
	}
	iw = m.G13
	if d9 != iw {
		goto b4
	}
b3:
	ea = *(*int32)(unsafe.Add(a, uint32(k)))
	if ea <= 1073741823 {
		goto b5
	}
	f = k
	bb = 0
	aw = 0
z:
	cb = b + 84
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cc
	z = cc
	A = cc
	I = bb
b6:
	if aw != 0 {
		goto b7
	}
	iz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iA = m.G14
	eh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if iz != iA {
		goto b8
	}
	if eh <= I {
		goto i
	}
	iB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(iB+I<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ei < 1073741824 {
		ek = ei
		cf = cd
		goto aF
	}
	bc = cd
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	er = I + 1
	i = bc
b9:
	if A == 0 {
		goto A
	}
	es = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < es {
		goto A
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = et
	if et != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ev + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	ew = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[85])))
	ch = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[91])))
	iG = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iF, ch, iG)
	a = m.M
	if ax == 0 {
		goto cb
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ex {
		ab = ax
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ex + 1
	ab = ax
aH:
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iL = m.G12
	if iK == iL {
		goto cc
	}
	B = 0
	J = c
	bd = -2147483647
	be = cb
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	ay = Fn4115(m, J, be, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	if B == 0 {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eG {
		goto aI
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eH
	if eH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aI:
	eI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eI {
		goto aJ
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eJ
	if eJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eK
	if ay == eK {
		goto D
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eL {
		goto aK
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eM
	if eM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	ck = iM
cd:
	K = *(*int32)(unsafe.Add(a, uint32(ck)))
	if K == 0 {
		goto ce
	}
	iN = m.G5
	if K != iN {
		goto cf
	}
ce:
	eN = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if eN != 0 {
		ck = eN
		goto cd
	}
	cl = 0
	af = cl
	q = cl
	r = cl
cg:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iP = m.G14
	if eQ == iP {
		goto ch
	}
	iQ = m.G13
	if eQ != iQ {
		goto ci
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	eR = 0
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eS {
		cn = eR
		bg = eR
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eS + 1
	eT = 0
	cn = eT
	bg = eT
aL:
	s = z
	L = cn
cj:
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bg != 0 {
		goto ck
	}
	iS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iT = m.G14
	eV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if iS != iT {
		goto cl
	}
	if eV <= L {
		goto j
	}
	iU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	co = *(*int32)(unsafe.Add(a, uint32(iU+L<<2)))
	eW = *(*int32)(unsafe.Add(a, uint32(co)))
	if eW < 1073741824 {
		cq = co
		eY = eW
		goto aM
	}
	bh = co
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	bk = bh
	fq = L + 1
cm:
	if s == 0 {
		goto E
	}
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fr {
		goto E
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fs
	if fs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ft {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ft + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i6 = m.G12
	if i5 == i6 {
		goto co
	}
	O = e
	D = 0
	bl = -2147483647
	bm = cb
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aC = Fn4115(m, O, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	if D == 0 {
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fy {
		goto G
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fz
	if fz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	fA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fA {
		goto aO
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fB
	if fB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fC
	if aC == fC {
		goto cp
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fD {
		goto aP
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fE
	if fE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	s = bk
	L = fq
	goto cj
aQ:
	if 1073741823 < ca {
		f = a8
		bb = a9
		aw = ba
		goto z
	}
	eg = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eg
	if eg != 0 {
		f = a8
		bb = a9
		aw = ba
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = a8
	bb = a9
	aw = ba
	goto z
b4:
	ed = 0
	ee = 1126
	a7 = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if a7 != 0 {
		goto cq
	}
	n = ed
	o = ee
	p = 0
	goto a
b5:
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = eb
	ec = 0
	ca = eb
	a8 = k
	a9 = ec
	ba = ec
	goto aQ
cq:
	ix = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ix)+112))
	if ef == 0 {
		n = ed
		o = ee
		p = a7
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(k)))
	ca = iy
	a8 = a7
	a9 = -1
	ba = ef
	goto aQ
D:
	aM = z
	aN = i
	aO = 1127
	aP = f
	goto h
c:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fI
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if br == fI {
		goto H
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fJ {
		goto H
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fK
	if fK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
H:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fL
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs == fL {
		goto I
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fM {
		goto I
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fN
	if fN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
I:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	i8 = m.G58
	if fP == fO {
		aL = u
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	E = *(*int32)(unsafe.Add(a, uint32(i8)))
	if P == E {
		goto J
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(i9)+84))
	if fQ&67108864 == 0 {
		goto cr
	}
	ja = Fn4120(m, P, E)
	a = m.M
	cD = ja
aR:
	if cD == 0 {
		aL = u
		goto k
	}
J:
	fV = m.G1
	Fn4106(m, fV+11076, u, fV+3479)
	a = m.M
	Fn4107(m, ae, b+124, b+116, b+120)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bt + 1
	if bt == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bt + 2
aS:
	fW = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[85])))
	cE = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[92])))
	jj = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cE, jj)
	a = m.M
	if aF == 0 {
		goto cs
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fX {
		Q = aF
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fX + 1
	Q = aF
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f0
	cF = 1132
	h = Fn4115(m, Q, b+84, -2147483647)
	a = m.M
	if h == f0 {
		gs = Q
		goto aU
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f1 {
		goto aV
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f2
	if f2 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aV:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jn = m.G27
	if cG != jn {
		goto ct
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if f3 <= 1073741823 {
		goto cu
	}
	l = h
K:
	f6 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	jC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f7 = 25
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aG = Fn4245(m, b+80, 3, jC+f7, f8<<(uint(f7)%32)>>31+int32(uint32(f8)>>2)&7)
	a = m.M
	if aG == 0 {
		gs = l
		goto aU
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f9 {
		goto aW
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ga
	if ga != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bw = m.Env.PyObject_VectorcallMethod(m, jE, b+72, int32(-2147483646), int32(0))
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gb {
		goto aX
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gc
	if gc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aX:
	gd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gd {
		goto aY
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ge
	if ge != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aY:
	if bw != 0 {
		goto cv
	}
	gp = 0
	gq = cF
cw:
	gr = 0
	al = gp
	am = gr
	cI = gq
	an = gr
aZ:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if an == bA {
		goto L
	}
	gv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gv {
		goto L
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gw
	if gw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
L:
	if am == 0 {
		goto M
	}
	gx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gx {
		goto M
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gy
	if gy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
M:
	if al == 0 {
		goto N
	}
	gz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gz {
		goto N
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gA
	if gA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
N:
	gB = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	v = *(*int32)(unsafe.Add(a, uint32(gB)))
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(gB))) = cJ
	if v == cJ {
		goto cx
	}
	jH = m.G5
	if v != jH {
		goto cy
	}
cx:
	if v == 0 {
		goto O
	}
	gC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gC {
		goto O
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gD
	if gD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	gG = 0
	aJ = gG
	gH = cJ
	aK = gG
cz:
	Fn4107(m, aH, b+112, b+108, b+104)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gI {
		goto a0
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gJ
	if gJ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	gK = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	bB = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gH
	if bB == 0 {
		goto P
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gL {
		goto P
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gM
	if gM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
P:
	if aK == 0 {
		goto Q
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gN {
		goto Q
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gO
	if gO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Q:
	if aJ == 0 {
		goto R
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gP {
		goto R
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gQ
	if gQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bD == 0 {
		goto a1
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	if jI == ao {
		goto a1
	}
	jJ = m.Env.PyException_SetTraceback(m, bD, ao)
	a = m.M
a1:
	bE = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = bD
	if bE == 0 {
		goto S
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gR {
		goto S
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gS
	if gS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
S:
	if bC == 0 {
		goto T
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gT {
		goto T
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gU
	if gU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
T:
	if ao == 0 {
		goto U
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gV {
		goto U
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gW
	if gW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	aL = cI
k:
	gX = *(*int32)(unsafe.Add(a, uint32(aE)))
	bF = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = af
	if bF == 0 {
		goto V
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gY {
		goto V
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gZ
	if gZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
V:
	if q == 0 {
		goto W
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g0 {
		goto W
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g1
	if g1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	if r == 0 {
		goto X
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g2 {
		goto X
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g3
	if g3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	aM = aD
	aN = i
	aO = aL
	aP = f
	goto h
a2:
	fG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fG {
		aD = bn
		u = bp
		aE = bq
		goto c
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fH
	if fH != 0 {
		aD = bn
		u = bp
		aE = bq
		goto c
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aD = bn
	u = bp
	aE = bq
	goto c
cA:
	bn = z
	bo = bf
	bp = 1129
	bq = ae + 92
	goto a2
cB:
	aD = z
	u = 1129
	aE = ae + 92
	goto c
a3:
	fF = ae + 92
	if cy != 0 {
		bn = cx
		bo = cy
		bp = cz
		bq = fF
		goto a2
	}
	aD = cx
	u = cz
	aE = fF
	goto c
cp:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cx = bk
	cy = i7
	cz = 1130
	goto a3
i:
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < em {
		goto a4
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	if en != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a4:
	eo = m.G5
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ep {
		bJ = z
		bK = eo
		bL = A
		bM = c
		goto aj
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = ep + 1
	bJ = z
	bK = eq
	bL = A
	bM = c
	goto aj
b7:
	cg = m.T0[aw].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	if cg != 0 {
		er = I
		i = cg
		goto b9
	}
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto i
	}
	iC = m.G25
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = Fn4144(m, el, iD)
	a = m.M
	if iE != 0 {
		goto cC
	}
	aM = z
	aN = A
	aO = 1126
	aP = f
	goto h
aF:
	*(*int32)(unsafe.Add(a, uint32(cf))) = ek + 1
	bc = cf
	goto aG
b8:
	if eh <= I {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f+16+I<<2)))
	ej = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ej {
		bc = ce
		goto aG
	}
	ek = ej
	cf = ce
	goto aF
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
cb:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto cD
	}
	iH = m.G22
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_GivenExceptionMatches(m, ey, iI)
	a = m.M
	if iJ == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	ez = Fn4119(m, ch)
	a = m.M
	if ez == 0 {
		goto D
	}
	ab = ez
	goto aH
cc:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eA + 1
cE:
	eB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eB {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eB + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	ci = 2
	cj = b + 80
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		B = ac
		J = ad
		bd = ci
		be = cj
		goto B
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eD
	if eD != 0 {
		B = ac
		J = ad
		bd = ci
		be = cj
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = ac
	J = ad
	bd = ci
	be = cj
	goto B
cf:
	eO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eO {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eO + 1
cG:
	cm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eP {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eP + 1
cH:
	iO = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	af = K
	q = cm
	r = iO
	goto cg
ci:
	bf = m.Env.PyObject_GetIter(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	if bf == 0 {
		goto cB
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(iR)+112))
	if eU == 0 {
		goto cA
	}
	cn = -1
	bg = eU
	goto aL
j:
	e0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e0 {
		goto a5
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e1
	if e1 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a5:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e2
	if q == e2 {
		goto Y
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		goto Y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	if e4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	if af == 0 {
		goto Z
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e5 {
		goto Z
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e6
	if e6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Z:
	if r == 0 {
		goto aa
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e7 {
		goto aa
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e8
	if e8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e9 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	fa = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[85])))
	cs = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[96])))
	iZ = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iY, cs, iZ)
	a = m.M
	if az == 0 {
		goto cJ
	}
	fb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fb {
		ag = az
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fb + 1
	ag = az
a6:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i4 = m.G12
	if i3 == i4 {
		goto cK
	}
	C = 0
	N = c
	bi = -2147483647
	bj = cb
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aA = Fn4115(m, N, bj, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	if C == 0 {
		goto ac
	}
	fi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fi {
		goto ac
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fj
	if fj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fk {
		goto a7
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fl
	if fl != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a7:
	fm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fm {
		goto a8
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fn
	if fn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if aA != 0 {
		goto cL
	}
	g8 = s
	g9 = 1134
	aQ = f
	ha = i
	goto bG
ck:
	cr = m.T0[bg].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	if cr != 0 {
		bk = cr
		fq = L
		goto cm
	}
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto j
	}
	iV = m.G25
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = Fn4144(m, eZ, iW)
	a = m.M
	if iX != 0 {
		goto cM
	}
	cx = s
	cy = t
	cz = 1129
	goto a3
aM:
	*(*int32)(unsafe.Add(a, uint32(cq))) = eY + 1
	bh = cq
	goto aN
cl:
	if eV <= L {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(t+L<<2+16)))
	eX = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eX {
		bh = cp
		goto aN
	}
	cq = cp
	eY = eX
	goto aM
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
a9:
	aM = s
	aN = i
	aO = 1134
	aP = f
	goto h
cJ:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cN
	}
	i0 = m.G22
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, fc, i1)
	a = m.M
	if i2 == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	fd = Fn4119(m, cs)
	a = m.M
	if fd == 0 {
		goto a9
	}
	ag = fd
	goto a6
cK:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fe {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fe + 1
cO:
	ff = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ff {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ff + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	ct = 2
	cu = b + 80
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fg {
		C = ah
		N = ai
		bi = ct
		bj = cu
		goto ab
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fh
	if fh != 0 {
		C = ah
		N = ai
		bi = ct
		bj = cu
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = ah
	N = ai
	bi = ct
	bj = cu
	goto ab
cL:
	fo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fo {
		goto ba
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fp
	if fp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	z = s
	A = i
	I = er
	goto b6
co:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fu {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fu + 1
cQ:
	fv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fv {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fv + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	cv = 2
	cw = b + 80
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fw {
		O = aj
		D = aB
		bl = cv
		bm = cw
		goto F
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fx
	if fx != 0 {
		O = aj
		D = aB
		bl = cv
		bm = cw
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	O = aj
	D = aB
	bl = cv
	bm = cw
	goto F
cr:
	jb = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+84))
	if -1 < jc {
		goto l
	}
	if -1 < fQ {
		goto l
	}
	jd = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if jd&1073741824 == 0 {
		goto l
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if je&64 == 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if cA == 0 {
		goto cS
	}
	fR = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if fR < 1 {
		aL = u
		goto k
	}
	fS = fR
	cB = cA + 16
cT:
	jf = *(*int32)(unsafe.Add(a, uint32(cB)))
	if jf == E {
		goto J
	}
	fT = fS + -1
	if fT == 0 {
		aL = u
		goto k
	}
	fS = fT
	cB = cB + 4
	goto cT
l:
	jh = m.Env.PyErr_GivenExceptionMatches(m, P, E)
	a = m.M
	cD = jh
	goto aR
cS:
	cC = P
cU:
	if cC == 0 {
		goto cV
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	if fU != E {
		cC = fU
		goto cU
	}
	goto J
cV:
	jg = m.G24
	cD = base.B2i32(E == jg)
	goto aR
bb:
	al = gt
	am = 0
	cI = gu
	an = g
	goto aZ
bc:
	gt = 0
	gu = 1132
	goto bb
cs:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto cW
	}
	jk = m.G22
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, fY, jl)
	a = m.M
	if jm == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	fZ = Fn4119(m, cE)
	a = m.M
	if fZ == 0 {
		goto bc
	}
	Q = fZ
	goto aT
aU:
	al = 0
	am = gs
	cI = cF
	an = g
	goto aZ
bd:
	if 1073741823 < cH {
		l = bv
		goto K
	}
	f5 = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f5
	if f5 != 0 {
		l = bv
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = bv
	goto K
ct:
	jo = m.G26
	if cG != jo {
		goto cX
	}
	jp = m.G26
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+44))
	jr = m.T0[jq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bu = jr
be:
	if bu == 0 {
		gt = h
		gu = cF
		goto bb
	}
	jz = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = bu
	cH = jz
	goto bd
cu:
	f4 = f3 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = f4
	bv = h
	cH = f4
	goto bd
cX:
	js = m.G10
	if cG == js {
		jt = m.G10
		ju = *(*int32)(unsafe.Add(a, uint32(jt)+44))
		jv = m.T0[ju].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bu = jv
		goto be
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[97])))
	jy = m.Env.PyObject_Format(m, h, jx)
	a = m.M
	bu = jy
	goto be
cv:
	gf = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gf {
		goto bf
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gg
	if gg != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bf:
	gh = m.Env.PyThreadState_Get(m)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if jF == ak {
		goto cY
	}
	jG = m.Env.PyException_SetTraceback(m, g, ak)
	a = m.M
cY:
	by = *(*int32)(unsafe.Add(a, uint32(gh)+88))
	*(*int32)(unsafe.Add(a, uint32(gh)+88)) = g
	if by == 0 {
		goto ad
	}
	gi = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gi {
		goto ad
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gj
	if gj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ad:
	if bx == 0 {
		goto ae
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gk {
		goto ae
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gl
	if gl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ae:
	if ak == 0 {
		goto af
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gm {
		goto af
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gn
	if gn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	gp = bz
	gq = 1133
	goto cw
cy:
	cK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gE {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gE + 1
cZ:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aI != 0 {
		goto c0
	}
	cL = 0
bg:
	aJ = cL
	gH = v
	aK = cK
	goto cz
c0:
	gF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gF {
		cL = aI
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gF + 1
	cL = aI
	goto bg
}
func Fn8080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, g8, b, bP, bQ, bR, cN, bS, cO, bT, cP, bU, cQ, bV, cR, g9 int32
	var ha, cS, hb, cT, hc, cU, ag, hd, bW, he, bX, hf, bY, hg, a4, cV int32
	var bZ, b0, cW, b1, cX, b2, cY, b3, cZ, hh, c0, hi, c1, au, hj, c2 int32
	var c3, hk, hl, hm, Q, c4, hn, ho, c, f, hp, b4, hq, av, c5, c6 int32
	var hr, hs, ht, c7, b5, c8, A, hu, hv, a5, b6, c9, da, db, dc, aw int32
	var dd, ah, de, hw, hx, h, df, dg, dh, di, dj, hy, b7, hz, ax, dk int32
	var dl, hA, hB, hC, dm, r, hD, hE, b8, b9, dn, do, dp, dq, ay, ai int32
	var dr, ds, hF, hG, hH, dt, du, dv, dw, j, az, hI, dx, hJ, dy, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, dz, hW, aA, dA, hX int32
	var hY, dB, hZ, ca, cb, aB, h0, d, cc, dC, s, aC, h1, h2, dD, h3 int32
	var h4, h5, h6, cd, h7, h8, dE, h9, t, ia, ib, ic, id, ie, a6, dF int32
	var dG, ig, dH, ih, dI, ii, ij, a7, ce, dJ, dK, dL, dM, aD, a8, cf int32
	var ik, il, im, dN, in, cg, io, ip, dO, iq, u, ir, is, it, iu, iv int32
	var a9, dP, dQ, iw, dR, ix, iy, iz, iA, iB, iC, dS, iD, dT, iE, iF int32
	var iG, iH, iI, dU, iJ, dV, iK, iL, iM, iN, iO, v, iP, iQ, iR, iS int32
	var iT, ba, dW, dX, ch, ci, B, dY, iU, iV, iW, C, iX, aE, aj, ak int32
	var dZ, iY, aF, iZ, i0, cj, i1, i2, i3, d0, w, i4, i5, i6, i7, i8 int32
	var ck, d1, d2, d3, i9, aG, d4, d5, d6, ja, jb, jc, cl, bb, d7, jd int32
	var je, d8, d9, ea, jf, jg, jh, ji, jj, jk, eb, ec, ed, ee, jl, k int32
	var ef, jm, jn, eg, jo, aH, cm, eh, ei, ej, jp, jq, jr, js, jt, ju int32
	var jv, jw, al, R, ek, el, em, en, jx, aI, jy, jz, cn, jA, jB, jC int32
	var jD, eo, x, jE, jF, jG, jH, jI, co, ep, eq, er, es, et, jJ, cp int32
	var jK, aJ, eu, ev, jL, jM, jN, ew, S, am, ex, ey, ez, eA, jO, cq int32
	var jP, aK, eB, eC, jQ, jR, jS, eD, T, bc, eE, eF, eG, eH, eI, eJ int32
	var jT, jU, bd, eK, eL, cr, g, eM, jV, cs, jW, aL, eN, eO, jX, jY int32
	var jZ, ct, cu, eP, D, j0, j1, be, cv, eQ, eR, eS, eT, eU, aM, an int32
	var eV, e, eW, eX, eY, eZ, bf, aN, e0, j2, j3, e1, e2, aO, e3, j4 int32
	var cw, bg, e4, j5, e5, cx, e6, e7, aP, j6, j7, j8, j9, cy, e8, e9 int32
	var ka, kb, kc, aQ, fa, bh, fb, cz, fc, cA, fd, fe, ff, aR, aS, aT int32
	var fg, fh, i, fi, fj, kd, bi, aU, ke, fk, kf, ao, kg, aV, fl, kh int32
	var ki, fm, fn, fo, fp, fq, fr, fs, E, F, G, ft, fu, kj, cB, kk int32
	var aW, fv, fw, kl, km, kn, fx, o, fy, ko, cC, kp, aX, fz, fA, kq int32
	var kr, ks, fB, y, kt, ku, cD, cE, fC, fD, fE, fF, aY, ap, fG, fH int32
	var kv, fI, fJ, fK, fL, fM, kw, kx, cF, cG, fN, fO, fP, fQ, fR, aq int32
	var aZ, fS, fT, fU, fV, cH, fW, fX, fY, fZ, f0, f1, f2, cI, cJ, bj int32
	var f3, f4, ky, kz, kA, kB, kC, n, f5, U, V, W, cK, f6, f7, f8 int32
	var H, I, bk, ar, f9, ga, gb, gc, gd, ge, gf, gg, gh, bl, X, bm int32
	var bn, bo, as, bp, bq, br, bs, gi, gj, gk, gl, gm, gn, Y, p, J int32
	var K, z, L, N, O, P, q, Z, bt, gp, gq, gr, gs, gt, gu, gv int32
	var cL, bu, bv, bw, bx, by, bz, bA, bB, gw, gx, aa, ab, l, ac, ad int32
	var ae, af, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bC, gI, gJ, bD int32
	var gK, gL, bE, gM, gN, bF, gO, gP, bG, gQ, gR, bH, bI, kD, kE, kF int32
	var bJ, gS, gT, bK, gU, gV, bL, gW, gX, bM, gY, gZ, bN, g0, g1, g2 int32
	var a0, a1 int32
	var g3, kG, kH, kI, kJ, kK, g4, g5, g6, g7 int64
	var kL, kM, kN, kO, kP, at, cM, kQ, kR, a2, a3, kS float64
	_, _, _, _, _, _ = hj, hm, j9, kc, kC, kF
	bO = 0
	g3 = 0
	g8 = m.G0
	b = g8 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g3
	bP = m.G1
	kG = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kI
	if l3 == bO {
		goto ad
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bQ < 0 {
		goto w
	}
	if bQ == 0 {
		goto ad
	}
	switch l2 {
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
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 50981
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 27538
	hj = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto a7
	}
	c2 = au + 6718
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	if l2 < 4 {
		goto a9
	}
	c3 = 5
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	hk = m.G15
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, au+124398, b)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bK == 0 {
		goto x
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gU {
		goto x
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gV
	if gV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
x:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bL == 0 {
		goto y
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gW {
		goto y
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gX
	if gX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
y:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bM == 0 {
		goto z
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gY {
		goto z
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gZ
	if gZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
z:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bN == 0 {
		goto A
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g0 {
		goto A
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g1
	if g1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
A:
	g2 = m.G1
	Fn7895(m, g2+50938, 412, g2+2740)
	a = m.M
	a0 = 0
	a1 = b
l:
	m.G0 = a1 + 176
	return a0
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bJ == 0 {
		goto k
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gS {
		goto k
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gT
	if gT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI + 50981
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI + 27538
	kD = m.G15
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_Format(m, kE, bI+124398, b+80)
	a = m.M
	goto w
d:
	c4 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+152))
	c = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hp = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[101])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[102])))
	hq = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hp, b4, hq)
	a = m.M
	if av == 0 {
		goto bb
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c5 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = c5 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	A = av
bd:
	hu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hv = m.G12
	if hu == hv {
		goto be
	}
	aw = A
	dd = b + 116
	ah = 0
	de = -2147483646
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hx
	h = Fn7888(m, aw, dd, de)
	a = m.M
	if ah == 0 {
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < df {
		goto B
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dg
	if dg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dh {
		goto aj
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = di
	if di != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if h != 0 {
		goto bg
	}
	gm = 0
	gn = 425
bh:
	Y = 0
	p = Y
	J = Y
	K = Y
	z = b
	L = Y
	N = Y
	O = Y
	P = Y
	q = gm
	Z = gn
f:
	bt = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if bt == 0 {
		goto C
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gp {
		goto C
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gq
	if gq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
C:
	if p == 0 {
		goto D
	}
	gr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gr {
		goto D
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gs
	if gs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if q == 0 {
		goto E
	}
	gt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gt {
		goto E
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gu
	if gu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	gv = m.G1
	Fn7895(m, gv+50938, Z, gv+2740)
	a = m.M
	cL = 0
	if J == cL {
		aa = cL
		ab = K
		l = z
		ac = L
		ad = N
		ae = O
		af = P
		goto F
	}
	bu = cL
	bv = J
	bw = K
	bx = z
	by = L
	bz = N
	bA = O
	bB = P
bi:
	gw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gw {
		aa = bu
		ab = bw
		l = bx
		ac = by
		ad = bz
		ae = bA
		af = bB
		goto F
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gx
	if gx != 0 {
		aa = bu
		ab = bw
		l = bx
		ac = by
		ad = bz
		ae = bA
		af = bB
		goto F
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aa = bu
	ab = bw
	l = bx
	ac = by
	ad = bz
	ae = bA
	af = bB
F:
	if af == 0 {
		goto G
	}
	gy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gy {
		goto G
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gz
	if gz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	if ab == 0 {
		goto H
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gA {
		goto H
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gB
	if gB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	if ad == 0 {
		goto I
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gC {
		goto I
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gD
	if gD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	if ae == 0 {
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gE {
		goto J
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gF
	if gF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	if ac == 0 {
		goto K
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gG {
		goto K
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gH
	if gH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+144))
	if bC == 0 {
		goto L
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gI {
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gJ
	if gJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
L:
	bD = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if bD == 0 {
		goto M
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gK {
		goto M
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gL
	if gL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
M:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+152))
	if bE == 0 {
		goto N
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gM {
		goto N
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gN
	if gN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
N:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if bF == 0 {
		goto O
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gO {
		goto O
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gP
	if gP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
O:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if bG == 0 {
		a0 = aa
		a1 = l
		goto l
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gQ {
		a0 = aa
		a1 = l
		goto l
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gR
	if gR != 0 {
		a0 = aa
		a1 = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	a0 = aa
	a1 = l
	goto l
ad:
	switch l2 + -4 {
	case 0:
		bZ = bO
		goto ak
	case 1:
		goto bj
	default:
		goto a6
	}
ae:
	g9 = m.G1
	ha = Fn8023(m, l3, l1+l2<<2, b+112, b+144, l2, bQ, g9+50981)
	a = m.M
	if ha < 0 {
		goto w
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cS != 0 {
		ag = cS
		goto bk
	}
	hb = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < cT {
		goto bl
	}
	hc = m.G5
	*(*int32)(unsafe.Add(a, uint32(hc))) = cT + 1
bl:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cU
	ag = cU
bk:
	if 3 < uint32(l2) {
		Q = ag
		goto d
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if hd != 0 {
		goto bm
	}
	bH = l2
	goto m
af:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cR {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cR + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bV
	goto ae
ag:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cQ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cQ + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bU
	goto af
ah:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cP {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cP + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	goto ag
ai:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cO {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cO + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bS
	goto ah
a5:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cN {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cN + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bR
	goto ai
bm:
	bW = l2 + 1
	if bW == 4 {
		Q = ag
		goto d
	}
	he = *(*int32)(unsafe.Add(a, uint32(b+144+bW<<2)))
	if he == 0 {
		bH = bW
		goto m
	}
	bX = l2 + 2
	if bX == 4 {
		Q = ag
		goto d
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b+144+bX<<2)))
	if hf == 0 {
		bH = bX
		goto m
	}
	bY = l2 + 3
	if bY == 4 {
		Q = ag
		goto d
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b+144+bY<<2)))
	if hg == 0 {
		bH = bY
		goto m
	}
	Q = ag
	goto d
ak:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cW {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cW + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cX {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cX + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cY {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cY + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cZ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cZ + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b3
	if bZ != 0 {
		Q = bZ
		goto d
	}
	hh = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < c0 {
		goto bw
	}
	hi = m.G5
	*(*int32)(unsafe.Add(a, uint32(hi))) = c0 + 1
bw:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c1
	Q = c1
	goto d
bj:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cV {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cV + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a4
	bZ = a4
	goto ak
a7:
	c2 = au + 7192
	goto a8
a9:
	c3 = 4
	goto ba
bb:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto al
	}
	hr = m.G22
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, c6, hs)
	a = m.M
	if ht != 0 {
		goto by
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	c8 = c7
bz:
	gm = c8
	gn = 425
	goto bh
al:
	b5 = Fn7900(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b5
	if b5 != 0 {
		A = b5
		goto bd
	}
	c8 = 0
	goto bz
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
be:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < c9 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = c9 + 1
bA:
	da = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < da {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = da + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a5
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < db {
		goto am
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dc
	if dc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	aw = a5
	dd = b + 112
	ah = b6
	de = 3
	goto bf
bg:
	dj = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[101])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[102])))
	hz = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hy, b7, hz)
	a = m.M
	if ax == 0 {
		goto bC
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dk {
		r = ax
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dk + 1
	r = ax
an:
	hD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hE = m.G12
	if hD == hE {
		goto bD
	}
	ay = r
	ai = 0
	dr = b + 116
	ds = -2147483646
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hn
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hG
	hH = Fn7888(m, ay, dr, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hH
	if ai == 0 {
		goto P
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dt {
		goto P
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = du
	if du != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
P:
	dv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dv {
		goto ao
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dw
	if dw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ao:
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto Q
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G10
	if az != hI {
		goto bF
	}
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		d = f
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dx + 1
	d = f
R:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		s = cc
		goto bG
	}
	dC = cc + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	s = dC
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h1 = m.G10
	if aC != h1 {
		goto bH
	}
	h2 = m.G5
	dD = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	h3 = m.G10
	if dD != h3 {
		goto bI
	}
	h4 = m.G5
	kQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	kR = *(*float64)(unsafe.Add(a, uint32(h4)+8))
	if base.F64_ne(kQ, kR) != 0 {
		goto a
	}
	aE = s
n:
	aj = aE
	ak = c
o:
	if 1073741823 < aj {
		goto ap
	}
	dZ = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
bJ:
	ja = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jb = m.G26
	jc = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[104])))
	if ja != jb {
		goto bK
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bb&1 == 0 {
		goto bL
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d7 {
		d8 = cl
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d7 + 1
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[104])))
	d8 = je
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	aH = d
	cm = bb
	eh = d8
bN:
	if cm&-8 != 8 {
		goto bO
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if cm&3 != 0 {
		goto bP
	}
	ej = ei
bQ:
	jp = m.Env.PyFloat_FromDouble(m, base.F64_div(base.F64_convert_i32_s(ej), float64(360)))
	a = m.M
	al = aH
	R = jp
S:
	if R == 0 {
		goto aq
	}
	ek = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ek {
		goto ar
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = el
	if el != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		g = R
		goto g
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	if en == 0 {
		cr = R
		goto T
	}
	g = R
g:
	eM = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[101])))
	cs = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[105])))
	jW = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jV, cs, jW)
	a = m.M
	if aL == 0 {
		goto bR
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eN {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eN + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	D = aL
bT:
	j0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j1 = m.G12
	if j0 == j1 {
		goto bU
	}
	eU = b + 112 | 4
	aM = D
	an = 0
	eV = -2147483645
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	e = Fn7888(m, aM, eU, eV)
	a = m.M
	if an == 0 {
		goto U
	}
	eW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eW {
		goto U
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eX
	if eX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
U:
	eY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eY {
		goto as
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eZ
	if eZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
as:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bf
	aN = 436
	if e != 0 {
		goto bW
	}
	U = 0
	V = bf
	W = aN
h:
	cK = 0
	p = U
	J = h
	K = g
	z = b
	L = cK
	N = cK
	O = cK
	P = j
	q = V
	Z = W
	goto f
p:
	gi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gi {
		goto at
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gj
	if gj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
at:
	if X == 0 {
		goto V
	}
	gk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gk {
		goto V
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gl
	if gl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	p = 0
	J = br
	K = bl
	z = b
	L = bs
	N = bm
	O = bp
	P = bn
	q = bq
	Z = bo
	goto f
au:
	gh = 0
	bl = f9
	X = gh
	bm = ga
	bn = gb
	bo = gc
	as = gd
	bp = ge
	bq = gh
	br = gf
	bs = gg
	goto p
Q:
	ar = 0
	f9 = ar
	ga = ar
	gb = ar
	gc = 425
	gd = h
	ge = ar
	gf = ar
	gg = ar
	goto au
bC:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bX
	}
	hA = m.G22
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, dl, hB)
	a = m.M
	if hC == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dm = Fn7900(m, b7)
	a = m.M
	if dm == 0 {
		goto Q
	}
	r = dm
	goto an
bD:
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dn {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dn + 1
bY:
	do = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < do {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = do + 1
bZ:
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dp {
		goto av
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dq
	if dq != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	ay = b8
	ai = b9
	dr = b + 112
	ds = 3
	goto bE
bF:
	hJ = m.G26
	if az != hJ {
		goto b0
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dy) {
		goto b1
	}
	hK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cM = base.F64_convert_i32_s(hK * (1 - dy&3))
aw:
	hW = m.Env.PyFloat_FromDouble(m, cM)
	a = m.M
	aA = hW
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aA
	dA = 427
	if aA != 0 {
		goto b3
	}
	ca = 0
	cb = dA
ax:
	aB = 0
	p = aB
	J = h
	K = aB
	z = b
	L = aB
	N = aB
	O = aB
	P = j
	q = ca
	Z = cb
	goto f
b4:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	d = h0
	goto R
j:
	if base.F64_ne(at, float64(-1)) != 0 {
		cM = at
		goto aw
	}
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		cM = float64(-1)
		goto aw
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	ca = dz
	cb = 427
	goto ax
b1:
	kP = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	at = kP
	goto j
b0:
	hL = m.G27
	if az != hL {
		goto b5
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if hM&64 == 0 {
		goto b6
	}
	hN = m.Env.PyUnicode_AsUTF8AndSize(m, f, b+112)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kL = Fn8075(m, f, hN, hO)
	a = m.M
	at = kL
	goto j
b5:
	hP = m.G31
	if az != hP {
		goto b7
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kN = Fn8075(m, f, f+16, hQ)
	a = m.M
	at = kN
	goto j
b6:
	kM = Fn8076(m, f)
	a = m.M
	at = kM
	goto j
b7:
	hR = m.G32
	if az == hR {
		hS = *(*int32)(unsafe.Add(a, uint32(f)+20))
		hT = *(*int32)(unsafe.Add(a, uint32(f)+8))
		kO = Fn8075(m, f, hS, hT)
		a = m.M
		at = kO
		goto j
	}
	hU = m.Env.PyNumber_Float(m, f)
	a = m.M
	aA = hU
	goto b2
b3:
	hX = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hY = m.G10
	if hX == hY {
		d = aA
		goto R
	}
	dB = 0
	hZ = Fn8081(m, b+172)
	a = m.M
	if dB <= hZ {
		goto b4
	}
	ca = dB
	cb = dA
	goto ax
b:
	bk = 0
	p = bk
	J = h
	K = d
	z = b
	L = bk
	N = bk
	O = bk
	P = j
	q = H
	Z = I
	goto f
W:
	H = 0
	I = 428
	goto b
ay:
	H = 0
	I = f8
	goto b
aq:
	H = 0
	I = 429
	goto b
q:
	H = 0
	I = 431
	goto b
az:
	f7 = 0
	f9 = d
	ga = ex
	gb = j
	gc = 431
	gd = f6
	ge = f7
	gf = h
	gg = f7
	goto au
T:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = cr
	goto g
b8:
	jx = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[106])))
	jy = m.G5
	if aI != jy {
		goto b9
	}
	jz = m.G5
	if c != jz {
		goto r
	}
X:
	et = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[101])))
	cp = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[107])))
	jK = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, cp, jK)
	a = m.M
	if aJ == 0 {
		goto ca
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eu {
		S = aJ
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eu + 1
	S = aJ
aA:
	am = m.Env.PyNumber_Remainder(m, d, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = am
	ex = 0
	if am == ex {
		f6 = S
		goto az
	}
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ey {
		goto aB
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ez
	if ez != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aB:
	eA = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[101])))
	cq = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[107])))
	jP = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jO, cq, jP)
	a = m.M
	if aK == 0 {
		goto cb
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eB {
		T = aK
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eB + 1
	T = aK
aC:
	bc = m.Env.PyNumber_TrueDivide(m, am, T)
	a = m.M
	if bc == 0 {
		f6 = T
		goto az
	}
	eE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eE {
		goto aD
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eF
	if eF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eG {
		goto aE
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eH
	if eH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		g = bc
		goto g
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ
	if eJ == 0 {
		cr = bc
		goto T
	}
	g = bc
	goto g
a:
	iY = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[108])))
	iZ = m.G5
	if aF != iZ {
		goto cc
	}
	i0 = m.G5
	if c != i0 {
		goto s
	}
	aG = 1
t:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d4 {
		goto aF
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	if d5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d6
	if aG == d6 {
		goto b8
	}
	goto bJ
c:
	if C == 0 {
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = iX
	goto n
cd:
	iU = m.G5
	iV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(iU)+12))
	C = base.B2i32(iV-iW == 0)
	goto c
e:
	dY = 0
	if dY <= B {
		C = B
		goto c
	}
	H = dY
	I = 428
	goto b
Y:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	B = ci
	goto e
i:
	iO = m.G5
	v = m.Env.PyObject_RichCompare(m, c, iO, int32(2))
	a = m.M
	if v == 0 {
		goto W
	}
	iP = m.G18
	if v == iP {
		goto aG
	}
	iQ = m.G17
	if v == iQ {
		goto aG
	}
	iR = m.G5
	if v != iR {
		goto ce
	}
aG:
	iS = m.G18
	ba = base.B2i32(v == iS)
cf:
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		B = ba
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		B = ba
		goto e
	}
	ch = v
	ci = ba
	goto Y
bH:
	ig = m.G26
	if aC != ig {
		goto cg
	}
	dH = m.G5
	if c == dH {
		aj = s
		ak = dH
		goto o
	}
	ih = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	ii = m.G26
	if dI != ii {
		goto ch
	}
	ij = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	if a7 != ce {
		goto ci
	}
	aD = int32(uint32(a7) >> 3)
cj:
	if aD == 0 {
		aE = s
		goto n
	}
	if aD == 1 {
		goto cd
	}
	a8 = aD<<2 + 8
	cf = aD
ck:
	ik = m.G5
	il = *(*int32)(unsafe.Add(a, uint32(c+a8)))
	im = *(*int32)(unsafe.Add(a, uint32(ik+a8)))
	dN = il - im
	if uint32(cf) < 2 {
		goto cl
	}
	if dN == 0 {
		a8 = a8 + -4
		cf = cf + -1
		goto ck
	}
cl:
	C = base.B2i32(dN == 0)
	goto c
bI:
	h5 = m.G26
	if dD != h5 {
		goto i
	}
	h6 = m.G5
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(h6)+8))
	if 15 < uint32(cd) {
		goto cm
	}
	h7 = m.G5
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+12))
	if base.F64_ne(a2, base.F64_convert_i32_s(h8*(1-cd&3))) != 0 {
		goto a
	}
	aE = s
	goto n
cm:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(a2)<<1) {
		goto a
	}
	dE = cd & 3
	if base.F64_ge(a2, float64(0)) == 0 {
		goto cn
	}
	if 1 < uint32(dE) {
		goto a
	}
	if base.F64_lt(a2, float64(1.073741824e+09)) != 0 {
		goto a
	}
co:
	h9 = m.G5
	t = m.Env.PyObject_RichCompare(m, c, h9, int32(2))
	a = m.M
	if t == 0 {
		goto W
	}
	ia = m.G18
	if t == ia {
		goto aH
	}
	ib = m.G17
	if t == ib {
		goto aH
	}
	ic = m.G5
	if t != ic {
		goto cp
	}
aH:
	id = m.G18
	a6 = base.B2i32(t == id)
cq:
	dF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dF {
		B = a6
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dG
	if dG == 0 {
		ch = t
		ci = a6
		goto Y
	}
	B = a6
	goto e
cn:
	if dE == 0 {
		goto a
	}
	if base.F64_gt(a2, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto co
cp:
	ie = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	a6 = ie
	goto cq
cg:
	iw = m.G27
	if aC != iw {
		goto cr
	}
	dR = m.G5
	if c == dR {
		aj = s
		ak = dR
		goto o
	}
	ix = m.G5
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	iz = m.G27
	if iy != iz {
		goto i
	}
	iA = m.G5
	iB = m.Env.PyUnicode_Equal(m, c, iA)
	a = m.M
	C = base.B2i32(iB != 0)
	goto c
ch:
	in = m.G10
	if dI != in {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	io = m.G5
	a3 = *(*float64)(unsafe.Add(a, uint32(io)+8))
	if 15 < uint32(cg) {
		goto cs
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(a3, base.F64_convert_i32_s(ip*(1-cg&3))) != 0 {
		aE = s
		goto n
	}
	goto a
ci:
	dJ = 3
	dK = a7 & dJ
	if dK != ce&dJ {
		goto a
	}
	dL = 3
	dM = int32(uint32(a7) >> (uint(dL) % 32))
	if base.B2i32(dM-int32(uint32(ce)>>(uint(dL)%32)) != 0)&base.B2i32(dK != 1) != 0 {
		goto a
	}
	aD = dM
	goto cj
cs:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(a3)<<1) {
		goto a
	}
	dO = cg & 3
	if base.F64_ge(a3, float64(0)) == 0 {
		goto ct
	}
	if 1 < uint32(dO) {
		goto a
	}
	if base.F64_lt(a3, float64(1.073741824e+09)) != 0 {
		goto a
	}
cu:
	iq = m.G5
	u = m.Env.PyObject_RichCompare(m, c, iq, int32(2))
	a = m.M
	if u == 0 {
		goto W
	}
	ir = m.G18
	if u == ir {
		goto aI
	}
	is = m.G17
	if u == is {
		goto aI
	}
	it = m.G5
	if u != it {
		goto cv
	}
aI:
	iu = m.G18
	a9 = base.B2i32(u == iu)
cw:
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		B = a9
		goto e
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ == 0 {
		ch = u
		ci = a9
		goto Y
	}
	B = a9
	goto e
ct:
	if dO == 0 {
		goto a
	}
	if base.F64_gt(a3, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto cu
cv:
	iv = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	a9 = iv
	goto cw
cr:
	iC = m.G31
	if aC != iC {
		goto cx
	}
	dS = m.G5
	if c == dS {
		aj = s
		ak = dS
		goto o
	}
	iD = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	iE = m.G31
	if dT != iE {
		goto cy
	}
	iF = Fn8082(m, c)
	a = m.M
	C = iF
	goto c
cx:
	iI = m.G32
	if aC != iI {
		goto i
	}
	dU = m.G5
	if c == dU {
		aj = s
		ak = dU
		goto o
	}
	iJ = m.G5
	dV = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	iK = m.G32
	if dV != iK {
		goto cz
	}
	iL = Fn8084(m, c)
	a = m.M
	C = iL
	goto c
cy:
	iG = m.G32
	if dT != iG {
		goto i
	}
	iH = Fn8083(m, c)
	a = m.M
	C = iH
	goto c
cz:
	iM = m.G31
	if dV != iM {
		goto i
	}
	iN = Fn8085(m, c)
	a = m.M
	C = iN
	goto c
ce:
	iT = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	ba = iT
	goto cf
cA:
	i9 = m.Env.PyUnicode_Equal(m, c, aF)
	a = m.M
	aG = base.B2i32(i9 != 0)
	goto t
s:
	d0 = 428
	w = m.Env.PyObject_RichCompare(m, c, aF, int32(2))
	a = m.M
	if w == 0 {
		f8 = d0
		goto ay
	}
	i4 = m.G18
	if w == i4 {
		goto aJ
	}
	i5 = m.G17
	if w == i5 {
		goto aJ
	}
	i6 = m.G5
	if w != i6 {
		goto cB
	}
aJ:
	i7 = m.G18
	ck = base.B2i32(w == i7)
cC:
	d1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d1 {
		goto aK
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d2
	if d2 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aK:
	d3 = 0
	if d3 <= ck {
		aG = ck
		goto t
	}
	H = d3
	I = d0
	goto b
cc:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i1 = m.G10
	if cj == i1 {
		goto s
	}
	i2 = m.G26
	if cj != i2 {
		goto cD
	}
	if c != aF {
		goto s
	}
	aG = 1
	goto t
cD:
	i3 = m.G27
	if cj != i3 {
		goto s
	}
	if c != aF {
		goto cA
	}
	aG = 1
	goto t
cB:
	i8 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ck = i8
	goto cC
cE:
	ju = m.G10
	if ef != ju {
		goto cF
	}
	kS = *(*float64)(unsafe.Add(a, uint32(k)+8))
	jv = m.Env.PyFloat_FromDouble(m, base.F64_div(kS, float64(360)))
	a = m.M
	al = k
	R = jv
	goto S
u:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	if k == 0 {
		goto aq
	}
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jm = m.G26
	jn = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[104])))
	if ef != jm {
		goto cE
	}
	jo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aH = k
	cm = jo
	eh = eg
	goto bN
cG:
	eb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if d9 != 0 {
		goto cH
	}
	ec = eb
cI:
	ed = 360
	ee = base.I32_rem_s(ec, ed)
	jl = m.Env.PyLong_FromLong(m, ee>>31&ed+ee)
	a = m.M
	k = jl
	goto u
bK:
	jk = m.Env.PyNumber_Remainder(m, d, cl)
	a = m.M
	k = jk
	goto u
bL:
	d9 = bb & 2
	ea = int32(uint32(bb) >> 3)
	if ea == 1 {
		goto cG
	}
	if ea != 2 {
		goto cJ
	}
	kJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	kK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	g4 = kJ<<30 | kK
	if d9 != 0 {
		goto cK
	}
	g5 = g4
cL:
	g6 = 360
	g7 = base.I64_rem_s(g5, g6)
	jf = m.Env.PyLong_FromLongLong(m, g7>>63&g6+g7)
	a = m.M
	k = jf
	goto u
cJ:
	jg = m.G26
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+48))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	jj = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, d, cl)
	a = m.M
	k = jj
	goto u
cK:
	g5 = 0 - g4
	goto cL
cH:
	ec = 0 - eb
	goto cI
bO:
	jq = m.G26
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+48))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+120))
	jt = m.T0[js].(func(*base.Module, int32, int32) int32)(m, aH, eh)
	a = m.M
	al = aH
	R = jt
	goto S
bP:
	ej = 0 - ei
	goto bQ
cF:
	jw = m.Env.PyNumber_TrueDivide(m, k, eg)
	a = m.M
	al = k
	R = jw
	goto S
cM:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[109])))
	bd = Fn8086(m, d, jU, 1)
	a = m.M
	if bd != 0 {
		goto cN
	}
	H = 0
	I = 434
	goto b
aL:
	if es == 0 {
		goto cM
	}
	goto X
r:
	eo = 430
	x = m.Env.PyObject_RichCompare(m, c, aI, int32(2))
	a = m.M
	if x == 0 {
		f8 = eo
		goto ay
	}
	jE = m.G18
	if x == jE {
		goto aM
	}
	jF = m.G17
	if x == jF {
		goto aM
	}
	jG = m.G5
	if x != jG {
		goto cO
	}
aM:
	jH = m.G18
	co = base.B2i32(x == jH)
cP:
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		goto aN
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aN:
	er = 0
	if co < er {
		H = er
		I = eo
		goto b
	}
	es = co
	goto aL
b9:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jA = m.G10
	if cn == jA {
		goto r
	}
	jB = m.G26
	if cn != jB {
		goto cQ
	}
	if c == aI {
		goto X
	}
	goto r
cQ:
	jC = m.G27
	if cn != jC {
		goto r
	}
	if c == aI {
		goto X
	}
	jD = m.Env.PyUnicode_Equal(m, c, aI)
	a = m.M
	es = base.B2i32(jD != 0)
	goto aL
cO:
	jI = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	co = jI
	goto cP
ca:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cR
	}
	jL = m.G22
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, ev, jM)
	a = m.M
	if jN == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	ew = Fn7900(m, cp)
	a = m.M
	if ew == 0 {
		goto q
	}
	S = ew
	goto aA
cb:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto cS
	}
	jQ = m.G22
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, eC, jR)
	a = m.M
	if jS == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	eD = Fn7900(m, cq)
	a = m.M
	if eD == 0 {
		goto q
	}
	T = eD
	goto aC
cN:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		g = bd
		goto g
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eL
	if eL != 0 {
		g = bd
		goto g
	}
	cr = bd
	goto T
bR:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto aO
	}
	jX = m.G22
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_GivenExceptionMatches(m, eO, jY)
	a = m.M
	if jZ != 0 {
		goto cT
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ct
	U = ct
	V = ct
	W = 436
	goto h
aO:
	cu = Fn7900(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	if cu != 0 {
		D = cu
		goto bT
	}
	eP = 0
	U = eP
	V = eP
	W = 436
	goto h
cT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
bU:
	be = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eQ {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eQ + 1
cU:
	eR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eR {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eR + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eS {
		goto aP
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eT
	if eT != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aP:
	eU = b + 112
	aM = be
	an = cv
	eV = 4
	goto bV
bW:
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j2 = m.G13
	if e0 == j2 {
		goto cW
	}
	j3 = m.G14
	if e0 != j3 {
		goto cX
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e1 != 3 {
		aP = e1
		goto aQ
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e3 {
		cw = e2
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = e3 + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cw = j4
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	bg = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e4 {
		e5 = cw
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = e4 + 1
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e5 = j5
cZ:
	cx = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if e6 <= 1073741823 {
		cA = cx
		fd = e6
		fe = bg
		ff = aO
		goto aR
	}
	aR = cx
	aS = bg
	aT = aO
aS:
	fg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fg {
		E = aR
		F = aS
		G = aT
		goto v
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fh
	if fh == 0 {
		fp = e
		fq = aR
		fr = aS
		fs = aT
		goto aT
	}
	E = aR
	F = aS
	G = aT
v:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ft
	fu = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[101])))
	cB = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[110])))
	kk = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kj, cB, kk)
	a = m.M
	if aW == ft {
		goto c0
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fv {
		o = aW
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fv + 1
	o = aW
aU:
	fy = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[101])))
	cC = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[111])))
	kp = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cC, kp)
	a = m.M
	if aX == 0 {
		goto c1
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fz {
		y = aX
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fz + 1
	y = aX
aV:
	kt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ku = m.G12
	if kt == ku {
		goto c2
	}
	aY = y
	ap = 0
	fG = b + 116
	fH = -2147483647
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	kv = Fn7888(m, aY, fG, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kv
	if ap == 0 {
		goto Z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fI {
		goto Z
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fJ
	if fJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	fK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fK {
		goto aW
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fL
	if fL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aW:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fM == 0 {
		goto aa
	}
	kw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kx = m.G12
	if kw == kx {
		goto c4
	}
	fR = b + 112 | 4
	aq = 0
	aZ = o
	fS = -2147483644
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	fT = Fn7888(m, aZ, fR, fS)
	a = m.M
	if aq == 0 {
		goto ab
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fU {
		goto ab
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fV
	if fV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fW = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fW {
		goto aX
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = fX
	if fX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aX:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fZ {
		goto aY
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f0
	if f0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aY:
	if fT == 0 {
		f2 = fY
		goto aZ
	}
	bu = fT
	bv = h
	bw = g
	bx = b
	by = E
	bz = G
	bA = F
	bB = j
	goto bi
ac:
	f3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f3 {
		goto a0
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f4
	if f4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a0:
	ky = Fn7905(m)
	a = m.M
	if ky != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	kz = m.G1
	kA = m.G9
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, kz+52812, b+64)
	a = m.M
c6:
	n = 0
	f5 = 436
	if bj == n {
		p = n
		J = h
		K = g
		z = b
		L = n
		N = n
		O = n
		P = j
		q = n
		Z = f5
		goto f
	}
	bl = g
	X = n
	bm = n
	bn = j
	bo = f5
	as = bj
	bp = n
	bq = n
	br = h
	bs = n
	goto p
aT:
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
	E = fq
	F = fr
	G = fs
	goto v
cX:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i == 0 {
		U = e
		V = bf
		W = aN
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto a1
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fj
	if fj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a1:
	kd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(kd)+112))
	aU = m.T0[bi].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	ke = m.G1
	if aU != 0 {
		goto c7
	}
	fk = 0
	cI = ke + 27538
	cJ = fk
	bj = fk
	goto ac
aR:
	*(*int32)(unsafe.Add(a, uint32(cA))) = fd + 1
	aR = cA
	aS = fe
	aT = ff
	goto aS
c8:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	fa = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fa {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fa + 1
c9:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fb {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fb + 1
da:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fc = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741824 <= fc {
		aR = cz
		aS = bh
		aT = aQ
		goto aS
	}
	cA = cz
	fd = fc
	fe = bh
	ff = aQ
	goto aR
aQ:
	if aP < 4 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	j6 = m.G1
	j7 = m.G9
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, j6+124482, b+32)
	a = m.M
	U = e
	V = bf
	W = aN
	goto h
cW:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e7 == 3 {
		goto c8
	}
	aP = e7
	goto aQ
db:
	cy = 0
	if aP < cy {
		U = e
		V = cy
		W = aN
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	e8 = m.G1
	if aP == 1 {
		goto dc
	}
	e9 = 27538
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e8 + e9
	ka = m.G9
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, e8+52812, b+48)
	a = m.M
	U = e
	V = cy
	W = aN
	goto h
dc:
	e9 = 124857
	goto dd
c7:
	kf = m.G1
	ao = m.T0[bi].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ao == 0 {
		cI = kf + 124857
		cJ = 1
		bj = 0
		goto ac
	}
	kg = m.G1
	aV = m.T0[bi].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aV == 0 {
		cI = kg + 27538
		cJ = 2
		bj = ao
		goto ac
	}
	fl = 0
	kh = m.T0[bi].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ki = Fn8047(m, kh, 3)
	a = m.M
	if !(fl <= ki) {
		fm = 0
		bl = g
		X = aV
		bm = fl
		bn = j
		bo = 436
		as = ao
		bp = fm
		bq = i
		br = h
		bs = fm
		goto p
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fn {
		E = aV
		F = ao
		G = aU
		goto v
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fo
	if fo != 0 {
		E = aV
		F = ao
		G = aU
		goto v
	}
	fp = i
	fq = aV
	fr = ao
	fs = aU
	goto aT
aZ:
	p = 0
	J = h
	K = g
	z = b
	L = E
	N = G
	O = F
	P = j
	q = f2
	Z = 437
	goto f
a2:
	f2 = 0
	goto aZ
c0:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto de
	}
	kl = m.G22
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, fw, km)
	a = m.M
	if kn == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	fx = Fn7900(m, cB)
	a = m.M
	if fx == 0 {
		goto a2
	}
	o = fx
	goto aU
aa:
	f1 = 0
	bl = g
	X = f1
	bm = G
	bn = j
	bo = 437
	as = o
	bp = F
	bq = f1
	br = h
	bs = E
	goto p
c1:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto df
	}
	kq = m.G22
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, fA, kr)
	a = m.M
	if ks == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	fB = Fn7900(m, cC)
	a = m.M
	if fB == 0 {
		goto aa
	}
	y = fB
	goto aV
c2:
	cD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fC {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fC + 1
dg:
	fD = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fD {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fD + 1
dh:
	fE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fE {
		goto a3
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fF
	if fF != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a3:
	aY = cD
	ap = cE
	fG = b + 112
	fH = 2
	goto c3
c4:
	cF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fN {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fN + 1
di:
	fO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fO {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fO + 1
dj:
	fP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fP {
		goto a4
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fQ
	if fQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a4:
	fR = b + 112
	aq = cG
	aZ = cF
	fS = 5
	goto c5
}
func Fn9108(m *base.Module) int32 {
	a := m.M
	var ce, b, aM, c, j, cf, cg, ch, ci, cj, ck, cl, aN, k, cm, cn int32
	var co, cp, cq, cr, cs, aO, Z, ct, cu, cv, cw, aP, x, cx, cy, cz int32
	var cA, cB, cC, aQ, i, cD, cE, cF, cG, cH, cI, cJ, aR, G, cK, cL int32
	var cM, cN, cO, aS, aa, cP, cQ, cR, cS, aT, ab, cT, cU, cV, cW, aU int32
	var ac, cX, cY, cZ, c0, aV, ad, c1, c2, c3, c4, aW, ae, c5, c6, c7 int32
	var c8, aX, af, c9, da, db, dc, aY, ag, dd, de, df, dg, aZ, ah, dh int32
	var di, dj, dk, a0, ai, dl, dm, dn, do, a1, aj, dp, dq, dr, ds, a2 int32
	var ak, dt, du, dv, dw, a3, al, dx, dy, dz, dA, a4, am, dB, dC, dD int32
	var dE, a5, an, dF, dG, dH, dI, a6, H, dJ, dK, dL, dM, dN, a7, I int32
	var dO, dP, dQ, dR, dS, a8, J, dT, dU, dV, dW, dX, a9, K, dY, dZ int32
	var d0, d1, d2, ba, L, d3, d4, d5, d6, d7, bb, N, d8, d9, ea, eb int32
	var ec, bc, ao, ed, ee, ef, eg, bd, ap, eh, ei, ej, ek, be, g, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, bf, y, ex, ey, ez int32
	var eA, eB, eC, bg, l, eD, eE, eF, bh, eG, eH, eI, bi, n, eJ, eK int32
	var eL, eM, eN, eO, eP, bj, O, eQ, eR, eS, eT, eU, bk, aq, eV, eW int32
	var eX, eY, bl, ar, eZ, e0, e1, e2, bm, as, e3, e4, e5, e6, bn, at int32
	var e7, e8, e9, fa, bo, au, fb, fc, fd, fe, bp, av, ff, fg, fh, fi int32
	var bq, aw, fj, fk, fl, fm, br, ax, fn, fo, fp, fq, bs, ay, fr, fs int32
	var ft, fu, bt, az, fv, fw, fx, fy, bu, P, fz, fA, fB, fC, fD, bv int32
	var Q, fE, fF, fG, fH, fI, bw, aA, fJ, fK, fL, fM, bx, aB, fN, fO int32
	var fP, fQ, by, d, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, bz, e, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var bA, f, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, bB int32
	var z, gv, gw, gx, gy, gz, gA, bC, o, gB, gC, gD, bD, gE, gF, gG int32
	var bE, p, gH, gI, gJ, gK, gL, gM, gN, bF, aC, gO, gP, gQ, gR, bG int32
	var aD, gS, gT, gU, gV, bH, aE, gW, gX, gY, gZ, bI, aF, g0, g1, g2 int32
	var g3, bJ, aG, g4, g5, g6, g7, bK, aH, g8, g9, ha, hb, bL, A, hc int32
	var hd, he, hf, hg, hh, bM, q, hi, hj, hk, hl, hm, hn, ho, bN, R int32
	var hp, hq, hr, hs, ht, bO, B, hu, hv, hw, hx, hy, hz, bP, S, hA int32
	var hB, hC, hD, hE, bQ, r, hF, hG, hH, hI, hJ, hK, hL, bR, C, hM int32
	var hN, hO, hP, hQ, hR, bS, s, hS, hT, hU, hV, hW, hX, hY, bT, aI int32
	var hZ, h0, h1, h2, bU, T, h3, h4, h5, h6, h7, bV, t, h8, h9, ia int32
	var ib, ic, id, ie, bW, D, ig, ih, ii, ij, ik, il, bX, U, im, in int32
	var io, ip, iq, bY, V, ir, is, it, iu, iv, bZ, u, iw, ix, iy, iz int32
	var iA, iB, iC, b0, E, iD, iE, iF, iG, iH, iI, b1, W, iJ, iK, iL int32
	var iM, iN, b2, X, iO, iP, iQ, iR, iS, b3, v, iT, iU, iV, iW, iX int32
	var iY, iZ, b4, F, i0, i1, i2, i3, i4, i5, b5, Y, i6, i7, i8, i9 int32
	var ja, b6, w, jb, jc, jd, je, jf, jg, jh, b7, h, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, js, b8, b9, ca, aK, cb, aL, cc, cd, aJ int32
	var jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY int64
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke int64
	var kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku int64
	var kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK int64
	var kL, kM, kN, kO int64
	ce = m.G0
	b = ce - 704
	m.G0 = b
	aM = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aJ = aM
		goto b
	}
	j = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ci
	jt = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jt
	cj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	ck = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	aN = Fn9126(m, b+648, b+656, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120]))) = aN
	if aN == 0 {
		goto a
	}
	k = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = cp
	ju = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ju
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	aO = Fn9126(m, b+640, b+656, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122]))) = aO
	if aO == 0 {
		goto a
	}
	Z = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ct
	jv = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jv
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[117])))
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[125])))
	cw = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[126])))
	aP = Fn9126(m, b+632, b+656, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[127]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cz
	jw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jw
	cA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[117])))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[131])))
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[132])))
	aQ = Fn9126(m, b+624, b+656, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[133]))) = aQ
	if aQ == 0 {
		goto a
	}
	i = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cF
	jx = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+668)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+676)) = jy
	cG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = cG
	jz = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jz
	cH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	aR = Fn9126(m, b+616, b+656, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142]))) = aR
	if aR == 0 {
		goto a
	}
	G = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cL
	jA = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jA
	cM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[117])))
	cN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
	cO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	aS = Fn9126(m, b+608, b+656, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[147]))) = aS
	if aS == 0 {
		goto a
	}
	aa = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cP
	jB = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jB
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[117])))
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[149])))
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[150])))
	aT = Fn9126(m, b+600, b+656, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[151]))) = aT
	if aT == 0 {
		goto a
	}
	ab = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cT
	jC = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jC
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[117])))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[153])))
	cW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[154])))
	aU = Fn9126(m, b+592, b+656, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[155]))) = aU
	if aU == 0 {
		goto a
	}
	ac = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cX
	jD = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jD
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[117])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[157])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[154])))
	aV = Fn9126(m, b+584, b+656, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[158]))) = aV
	if aV == 0 {
		goto a
	}
	ad = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = c1
	jE = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jE
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[117])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[160])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[161])))
	aW = Fn9126(m, b+576, b+656, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[162]))) = aW
	if aW == 0 {
		goto a
	}
	ae = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = c5
	jF = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jF
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[117])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[164])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[165])))
	aX = Fn9126(m, b+568, b+656, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[166]))) = aX
	if aX == 0 {
		goto a
	}
	af = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = c9
	jG = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jG
	da = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[117])))
	db = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[168])))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[169])))
	aY = Fn9126(m, b+560, b+656, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[170]))) = aY
	if aY == 0 {
		goto a
	}
	ag = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dd
	jH = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jH
	de = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[117])))
	df = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[172])))
	dg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[169])))
	aZ = Fn9126(m, b+552, b+656, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[173]))) = aZ
	if aZ == 0 {
		goto a
	}
	ah = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dh
	jI = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jI
	di = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[117])))
	dj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[175])))
	dk = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[176])))
	a0 = Fn9126(m, b+544, b+656, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[177]))) = a0
	if a0 == 0 {
		goto a
	}
	ai = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dl
	jJ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jJ
	dm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[117])))
	dn = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[179])))
	do = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[180])))
	a1 = Fn9126(m, b+536, b+656, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[181]))) = a1
	if a1 == 0 {
		goto a
	}
	aj = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dp
	jK = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jK
	dq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[117])))
	dr = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[183])))
	ds = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[154])))
	a2 = Fn9126(m, b+528, b+656, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[184]))) = a2
	if a2 == 0 {
		goto a
	}
	ak = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dt
	jL = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jL
	du = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[117])))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[186])))
	dw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[187])))
	a3 = Fn9126(m, b+520, b+656, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[188]))) = a3
	if a3 == 0 {
		goto a
	}
	al = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dx
	jM = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jM
	dy = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[117])))
	dz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[190])))
	dA = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[191])))
	a4 = Fn9126(m, b+512, b+656, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[192]))) = a4
	if a4 == 0 {
		goto a
	}
	am = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dB
	jN = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jN
	dC = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[117])))
	dD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[194])))
	dE = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[195])))
	a5 = Fn9126(m, b+504, b+656, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[196]))) = a5
	if a5 == 0 {
		goto a
	}
	an = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dF
	jO = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jO
	dG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[117])))
	dH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[198])))
	dI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[199])))
	a6 = Fn9126(m, b+496, b+656, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[200]))) = a6
	if a6 == 0 {
		goto a
	}
	H = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dK
	jP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jP
	dL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
	dM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[203])))
	dN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[204])))
	a7 = Fn9126(m, b+488, b+656, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[205]))) = a7
	if a7 == 0 {
		goto a
	}
	I = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dP
	jQ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jQ
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[117])))
	dR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[208])))
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[209])))
	a8 = Fn9126(m, b+480, b+656, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[210]))) = a8
	if a8 == 0 {
		goto a
	}
	J = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dU
	jR = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jR
	dV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[117])))
	dW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[212])))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[213])))
	a9 = Fn9126(m, b+472, b+656, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[214]))) = a9
	if a9 == 0 {
		goto a
	}
	K = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dZ
	jS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jS
	d0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	d1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[216])))
	d2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[213])))
	ba = Fn9126(m, b+464, b+656, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[217]))) = ba
	if ba == 0 {
		goto a
	}
	L = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = d4
	jT = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jT
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[117])))
	d6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[219])))
	d7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[209])))
	bb = Fn9126(m, b+456, b+656, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[220]))) = bb
	if bb == 0 {
		goto a
	}
	N = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = d9
	jU = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jU
	ea = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[117])))
	eb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[222])))
	ec = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[209])))
	bc = Fn9126(m, b+448, b+656, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[223]))) = bc
	if bc == 0 {
		goto a
	}
	ao = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ed
	jV = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jV
	ee = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[117])))
	ef = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[125])))
	eg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[225])))
	bd = Fn9126(m, b+440, b+656, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[226]))) = bd
	if bd == 0 {
		goto a
	}
	ap = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eh
	jW = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jW
	ei = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[117])))
	ej = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[228])))
	ek = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[229])))
	be = Fn9126(m, b+432, b+656, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[230]))) = be
	if be == 0 {
		goto a
	}
	g = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = er
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = es
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = et
	jX = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jX
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	bf = Fn9126(m, b+424, b+656, eu, ev, ew, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235]))) = bf
	if bf == 0 {
		goto a
	}
	y = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ez
	jY = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jY
	eA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	eB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[238])))
	eC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[239])))
	bg = Fn9126(m, b+416, b+656, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[240]))) = bg
	if bg == 0 {
		goto a
	}
	l = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eF
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = bh
	jZ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jZ
	eG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	eH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	eI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	bi = Fn9126(m, b+408, b+656, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[243]))) = bi
	if bi == 0 {
		goto a
	}
	n = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = eM
	j0 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j0
	eN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	eO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[247])))
	eP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[248])))
	bj = Fn9126(m, b+400, b+656, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249]))) = bj
	if bj == 0 {
		goto a
	}
	O = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eR
	j1 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j1
	eS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[117])))
	eT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[145])))
	eU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[251])))
	bk = Fn9126(m, b+392, b+656, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[252]))) = bk
	if bk == 0 {
		goto a
	}
	aq = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eV
	j2 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j2
	eW = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[117])))
	eX = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[149])))
	eY = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[150])))
	bl = Fn9126(m, b+384, b+656, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[254]))) = bl
	if bl == 0 {
		goto a
	}
	ar = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eZ
	j3 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j3
	e0 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[117])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[172])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[169])))
	bm = Fn9126(m, b+376, b+656, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[256]))) = bm
	if bm == 0 {
		goto a
	}
	as = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = e3
	j4 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j4
	e4 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[117])))
	e5 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[175])))
	e6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[176])))
	bn = Fn9126(m, b+368, b+656, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[258]))) = bn
	if bn == 0 {
		goto a
	}
	at = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = e7
	j5 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j5
	e8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[117])))
	e9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[179])))
	fa = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[180])))
	bo = Fn9126(m, b+360, b+656, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[260]))) = bo
	if bo == 0 {
		goto a
	}
	au = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fb
	j6 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j6
	fc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[117])))
	fd = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[183])))
	fe = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[154])))
	bp = Fn9126(m, b+352, b+656, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[262]))) = bp
	if bp == 0 {
		goto a
	}
	av = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ff
	j7 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j7
	fg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[117])))
	fh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[264])))
	fi = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[265])))
	bq = Fn9126(m, b+344, b+656, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[266]))) = bq
	if bq == 0 {
		goto a
	}
	aw = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fj
	j8 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j8
	fk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[117])))
	fl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[190])))
	fm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[191])))
	br = Fn9126(m, b+336, b+656, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[268]))) = br
	if br == 0 {
		goto a
	}
	ax = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fn
	j9 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j9
	fo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[117])))
	fp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[186])))
	fq = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[270])))
	bs = Fn9126(m, b+328, b+656, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[271]))) = bs
	if bs == 0 {
		goto a
	}
	ay = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fr
	ka = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ka
	fs = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[117])))
	ft = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[194])))
	fu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[195])))
	bt = Fn9126(m, b+320, b+656, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[273]))) = bt
	if bt == 0 {
		goto a
	}
	az = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fv
	kb = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kb
	fw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[117])))
	fx = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[198])))
	fy = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[199])))
	bu = Fn9126(m, b+312, b+656, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[275]))) = bu
	if bu == 0 {
		goto a
	}
	P = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fA
	kc = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kc
	fB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[117])))
	fC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[203])))
	fD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[204])))
	bv = Fn9126(m, b+304, b+656, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[277]))) = bv
	if bv == 0 {
		goto a
	}
	Q = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fF
	kd = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kd
	fG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[117])))
	fH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[208])))
	fI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[209])))
	bw = Fn9126(m, b+296, b+656, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[279]))) = bw
	if bw == 0 {
		goto a
	}
	aA = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fJ
	ke = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ke
	fK = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[117])))
	fL = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[125])))
	fM = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[225])))
	bx = Fn9126(m, b+288, b+656, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[281]))) = bx
	if bx == 0 {
		goto a
	}
	aB = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fN
	kf = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kf
	fO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[117])))
	fP = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[228])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[229])))
	by = Fn9126(m, b+280, b+656, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[283]))) = by
	if by == 0 {
		goto a
	}
	d = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = f0
	kg = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kg
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	bz = Fn9126(m, b+272, b+656, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286]))) = bz
	if bz == 0 {
		goto a
	}
	e = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gd
	kh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kh
	ge = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	gf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	gg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	bA = Fn9126(m, b+264, b+656, ge, gf, gg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289]))) = bA
	if bA == 0 {
		goto a
	}
	f = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gr
	ki = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ki
	gs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	gt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	gu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[291])))
	bB = Fn9126(m, b+256, b+656, gs, gt, gu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[292]))) = bB
	if bB == 0 {
		goto a
	}
	z = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gx
	kj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kj
	gy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	gz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[238])))
	gA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[239])))
	bC = Fn9126(m, b+248, b+656, gy, gz, gA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[294]))) = bC
	if bC == 0 {
		goto a
	}
	o = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gD
	bD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = bD
	kk = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kk
	gE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	gF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	gG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[296])))
	bE = Fn9126(m, b+240, b+656, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[297]))) = bE
	if bE == 0 {
		goto a
	}
	p = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = gK
	kl = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kl
	gL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	gM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[247])))
	gN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[248])))
	bF = Fn9126(m, b+232, b+656, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[299]))) = bF
	if bF == 0 {
		goto a
	}
	aC = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gO
	km = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = km
	gP = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[117])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[301])))
	gR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[302])))
	bG = Fn9126(m, b+224, b+656, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[303]))) = bG
	if bG == 0 {
		goto a
	}
	aD = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gS
	kn = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kn
	gT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[117])))
	gU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[160])))
	gV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[305])))
	bH = Fn9126(m, b+216, b+656, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[306]))) = bH
	if bH == 0 {
		goto a
	}
	aE = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gW
	ko = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ko
	gX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[117])))
	gY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[160])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[305])))
	bI = Fn9126(m, b+208, b+656, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[308]))) = bI
	if bI == 0 {
		goto a
	}
	aF = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = g0
	kp = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kp
	g1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[117])))
	g2 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[160])))
	g3 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[305])))
	bJ = Fn9126(m, b+200, b+656, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[310]))) = bJ
	if bJ == 0 {
		goto a
	}
	aG = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = g4
	kq = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kq
	g5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[117])))
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[160])))
	g7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[305])))
	bK = Fn9126(m, b+192, b+656, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[312]))) = bK
	if bK == 0 {
		goto a
	}
	aH = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = g8
	kr = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kr
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[117])))
	ha = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[315])))
	hb = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[316])))
	bL = Fn9126(m, b+184, b+656, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[317]))) = bL
	if bL == 0 {
		goto a
	}
	A = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = he
	ks = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ks
	hf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	hg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	hh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[321])))
	bM = Fn9126(m, b+176, b+656, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[322]))) = bM
	if bM == 0 {
		goto a
	}
	q = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = hl
	kt = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kt
	hm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	hn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[247])))
	ho = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[325])))
	bN = Fn9126(m, b+168, b+656, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[326]))) = bN
	if bN == 0 {
		goto a
	}
	R = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hq
	ku = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ku
	hr = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[117])))
	hs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[329])))
	ht = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[330])))
	bO = Fn9126(m, b+160, b+656, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[331]))) = bO
	if bO == 0 {
		goto a
	}
	B = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hw
	kv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kv
	hx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[117])))
	hy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[145])))
	hz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[335])))
	bP = Fn9126(m, b+152, b+656, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[336]))) = bP
	if bP == 0 {
		goto a
	}
	S = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hB
	kw = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kw
	hC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[117])))
	hD = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[208])))
	hE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[338])))
	bQ = Fn9126(m, b+144, b+656, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[339]))) = bQ
	if bQ == 0 {
		goto a
	}
	r = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = hI
	kx = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kx
	hJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	hK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[247])))
	hL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[341])))
	bR = Fn9126(m, b+136, b+656, hJ, hK, hL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[342]))) = bR
	if bR == 0 {
		goto a
	}
	C = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hO
	ky = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ky
	hP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	hQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	hR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[344])))
	bS = Fn9126(m, b+128, b+656, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[345]))) = bS
	if bS == 0 {
		goto a
	}
	s = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = hV
	kz = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kz
	hW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	hX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[329])))
	hY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[347])))
	bT = Fn9126(m, b+120, b+656, hW, hX, hY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[348]))) = bT
	if bT == 0 {
		goto a
	}
	aI = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hZ
	kA = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kA
	h0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[117])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[194])))
	h2 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[350])))
	bU = Fn9126(m, b+112, b+656, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[351]))) = bU
	if bU == 0 {
		goto a
	}
	T = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = h4
	kB = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kB
	h5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[117])))
	h6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[353])))
	h7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[354])))
	bV = Fn9126(m, b+104, b+656, h5, h6, h7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[355]))) = bV
	if bV == 0 {
		goto a
	}
	t = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ib
	kC = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kC
	ic = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	id = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[247])))
	ie = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[357])))
	bW = Fn9126(m, b+96, b+656, ic, id, ie, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[358]))) = bW
	if bW == 0 {
		goto a
	}
	D = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ii
	kD = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kD
	ij = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[117])))
	ik = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
	il = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[360])))
	bX = Fn9126(m, b+88, b+656, ij, ik, il, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[361]))) = bX
	if bX == 0 {
		goto a
	}
	U = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = im
	in = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = in
	kE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kE
	io = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[117])))
	ip = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[329])))
	iq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[363])))
	bY = Fn9126(m, b+80, b+656, io, ip, iq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[364]))) = bY
	if bY == 0 {
		goto a
	}
	V = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = is
	kF = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kF
	it = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[117])))
	iu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[353])))
	iv = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[366])))
	bZ = Fn9126(m, b+72, b+656, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[367]))) = bZ
	if bZ == 0 {
		goto a
	}
	u = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = iz
	kG = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kG
	iA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	iB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[247])))
	iC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[357])))
	b0 = Fn9126(m, b+64, b+656, iA, iB, iC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[369]))) = b0
	if b0 == 0 {
		goto a
	}
	E = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = iF
	kH = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kH
	iG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	iH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	iI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[360])))
	b1 = Fn9126(m, b+56, b+656, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[371]))) = b1
	if b1 == 0 {
		goto a
	}
	W = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iK
	kI = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kI
	iL = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[117])))
	iM = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[329])))
	iN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[373])))
	b2 = Fn9126(m, b+48, b+656, iL, iM, iN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[374]))) = b2
	if b2 == 0 {
		goto a
	}
	X = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iP
	kJ = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kJ
	iQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[117])))
	iR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[353])))
	iS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[376])))
	b3 = Fn9126(m, b+40, b+656, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[377]))) = b3
	if b3 == 0 {
		goto a
	}
	v = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = iW
	kK = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kK
	iX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	iY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[247])))
	iZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[357])))
	b4 = Fn9126(m, b+32, b+656, iX, iY, iZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[379]))) = b4
	if b4 == 0 {
		goto a
	}
	F = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = i2
	kL = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kL
	i3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	i4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[140])))
	i5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[360])))
	b5 = Fn9126(m, b+24, b+656, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[381]))) = b5
	if b5 == 0 {
		goto a
	}
	Y = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = i7
	kM = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kM
	i8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[117])))
	i9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[329])))
	ja = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[373])))
	b6 = Fn9126(m, b+16, b+656, i8, i9, ja, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[383]))) = b6
	if b6 == 0 {
		goto a
	}
	w = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = je
	kN = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kN
	jf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	jg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[389])))
	jh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[390])))
	b7 = Fn9126(m, b+8, b+656, jf, jg, jh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[391]))) = b7
	if b7 == 0 {
		goto a
	}
	h = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	jr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[396])))
	js = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[397])))
	kO = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b))) = kO
	b8 = Fn9126(m, b, b+656, jq, jr, js, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[399]))) = b8
	if b8 == 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		aJ = 0
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	aK = 0
	if ca == aK {
		cd = aK
		goto c
	}
	aJ = aK
b:
	m.G0 = b + 704
	return aJ
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aJ = cd
	goto b
a:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		aJ = aM
		goto b
	}
	aL = -1
	cc = cb + aL
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		aJ = aL
		goto b
	}
	cd = aL
	goto c
}
func Fn10847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, gJ, b, gK, bp, bq, ci, gL, gM, O, aQ, gN, gO, gP, aR, cj int32
	var g, ck, cl, cm, gQ, br, gR, ao, cn, aS, gS, gT, gU, co, cp, cq int32
	var gV, gW, gX, cr, bs, cs, ap, ct, cu, cv, cw, cx, cy, cz, bt, gY int32
	var gZ, g0, g1, g2, g3, aq, cA, cB, g4, g5, cC, bu, g6, g7, ar, cD int32
	var cE, cF, cG, cH, as, e, bv, aT, g8, bw, P, g9, cI, bx, cJ, by int32
	var cK, ha, ad, A, B, cL, hb, bz, hc, at, cM, cN, hd, he, hf, cO int32
	var bA, Q, hg, cP, hh, cQ, hi, hj, C, cR, cS, cT, hk, hl, au, av int32
	var cU, cV, bB, bC, cW, cX, J, R, aU, aV, hm, cY, cZ, c0, c1, p int32
	var hn, ho, hp, hq, c2, c3, c4, S, c5, c6, c7, hr, bD, hs, aw, c8 int32
	var c9, ht, hu, hv, da, D, hw, db, hx, dc, hy, hz, u, dd, de, hA int32
	var hB, aW, bE, df, dg, dh, di, dj, ae, ax, dk, E, dl, dm, dn, do int32
	var bF, ay, bG, d, bH, dp, dq, dr, ds, dt, du, hC, hD, hE, hF, dv int32
	var dw, dx, aX, hG, hH, K, aY, hI, dy, hJ, dz, hK, hL, F, dA, dB int32
	var hM, hN, af, az, dC, dD, bI, bJ, dE, dF, T, aZ, a0, a1, dG, hO int32
	var hP, dH, dI, aA, dJ, dK, dL, dM, bK, hQ, hR, c, dN, dO, dP, hS int32
	var dQ, hT, dR, hU, hV, v, dS, hW, dT, hX, dU, hY, hZ, dV, bL, h0 int32
	var h1, h2, h3, dW, bM, bN, q, dX, dY, h4, dZ, bO, h5, h6, h7, h8 int32
	var aB, bP, d0, d1, h9, d2, ia, ib, ic, id, ie, d3, ig, d4, ih, aC int32
	var d5, ii, d6, a2, a3, aD, d7, d8, d9, bQ, ea, eb, bR, ec, ed, ee int32
	var ef, ij, h, eg, eh, ik, il, a4, w, ei, ej, ek, im, in, io, ip int32
	var el, em, en, eo, ep, eq, iq, ir, er, is, it, iu, G, aE, iv, es int32
	var iw, et, ix, iy, H, eu, ev, iz, ew, iA, ex, iB, iC, ey, bS, iD int32
	var iE, iF, iG, bT, ez, bU, aF, eA, eB, bV, iH, iI, iJ, eC, eD, eE int32
	var eF, iK, iL, eG, x, eH, eI, U, iM, iN, iO, iP, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, iQ, iR, eR, y, eS, eT, iS, iT, iU, iV, eU, eV int32
	var eW, eX, eY, eZ, e0, iW, iX, e1, iY, iZ, i0, t, e2, e3, i1, i2 int32
	var z, e4, bW, e5, e6, e7, i3, i4, i5, i6, e8, e9, fa, fb, fc, fd int32
	var fe, i7, i8, ff, i9, ja, jb, V, fg, bX, jc, jd, ag, fh, fi, bY int32
	var je, jf, jg, fj, fk, fl, I, jh, fm, ji, jj, jk, jl, fn, jm, jn int32
	var fo, jo, fp, fq, fr, fs, W, ft, jp, jq, bZ, b0, fu, fv, jr, a5 int32
	var a6, aG, b1, b2, ah, fw, fx, fy, a7, a8, a9, X, Y, js, ai, fz int32
	var fA, fB, r, fC, fD, jt, ju, jv, fE, jw, aj, jx, jy, jz, jA, aH int32
	var jB, b3, fF, fG, fH, fI, ba, bb, jC, jD, Z, ak, jE, jF, al, fJ int32
	var fK, fL, fM, b4, fN, fO, fP, aI, aJ, fQ, fR, fS, fT, aa, b5, fU int32
	var am, an, b6, s, bc, fV, fW, fX, bd, fY, fZ, f0, be, f1, f2, f3 int32
	var f4, f5, f6, jG, bf, ab, L, jH, f7, jI, jJ, jK, jL, jM, b7, f8 int32
	var f9, b8, jN, ga, b9, gb, jO, jP, ca, cb, gc, jQ, bg, jR, jS, aK int32
	var gd, ge, N, gf, bh, gg, gh, gi, gj, gk, gl, gm, bi, cc, cd, bj int32
	var i, j, k, f, l, n, o, bk, gn, gp, bl, gq, gr, bm, gs, gt int32
	var gu, gv, gw, aL, aM, gx, ce, aN, aO, gy, gz, gA, gB, gC, gD, gE int32
	var gF, jT, cf, bn, cg, gG, ac, bo, gH, gI, aP int32
	var jU int64
	_, _, _ = gP, gU, jk
	ch = 0
	gJ = m.G0
	b = gJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	gK = m.G1
	jU = *(*int64)(unsafe.Add(a, uint32(gK)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jU
	if l3 == ch {
		goto Z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto d
	}
	if bp == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto a3
	default:
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS + 48348
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS + 124857
	gS = m.G15
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, aS+124398, b+16)
	a = m.M
d:
	cs = m.G1
	Fn10755(m, cs+48321, 213, cs+3402)
	a = m.M
	aP = 0
k:
	m.G0 = b + 96
	return aP
l:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bo == 0 {
		aP = ac
		goto k
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gH {
		aP = ac
		goto k
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gI
	if gI != 0 {
		aP = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aP = ac
	goto k
ab:
	if 1073741823 < cf {
		ac = bn
		goto l
	}
	gG = cf + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gG
	if gG != 0 {
		ac = bn
		goto l
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	ac = bn
	goto l
ac:
	if aL == 0 {
		goto q
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gy {
		goto q
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gz
	if gz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
q:
	if aM == 0 {
		goto r
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gA {
		goto r
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gB
	if gB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
r:
	if aN == 0 {
		goto s
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gC {
		goto s
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gD
	if gD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
s:
	if aO == 0 {
		goto t
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gE {
		goto t
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gF
	if gF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
t:
	jT = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = jT
	bn = gx
	cg = ce
	goto ab
a:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bk == 0 {
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gn {
		goto u
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gp
	if gp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
u:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bl == 0 {
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gq {
		goto v
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gr
	if gr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
v:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bm == 0 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gs {
		goto w
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gt
	if gt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	gu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gu {
		goto x
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gv
	if gv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	gw = m.G1
	Fn10755(m, gw+48321, n, gw+3402)
	a = m.M
	aL = i
	aM = j
	gx = 0
	ce = k
	aN = l
	aO = o
	goto ac
y:
	bj = 0
	i = bj
	j = bj
	k = g
	f = cc
	l = bj
	n = cd
	o = bj
	goto a
a5:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bt)+84))
	gZ = m.G10
	if bt == gZ {
		goto ad
	}
	if gY&16777216 != 0 {
		goto ad
	}
	g0 = m.G10
	g1 = m.Env.PyType_IsSubtype(m, bt, g0)
	a = m.M
	if g1 == 0 {
		goto a6
	}
ad:
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[401])))
	aq = m.Env.PyObject_Format(m, g, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	if aq != 0 {
		goto a7
	}
	cc = 0
	cd = 226
	goto y
ae:
	cc = cz
	cd = 221
	goto y
af:
	cz = 0
	goto ae
ag:
	ct = m.Env.PyObject_IsInstance(m, g, ap)
	a = m.M
	if ct == -1 {
		goto af
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cu {
		goto ah
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cv
	if cv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ah:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cw
	if ct == cw {
		goto a5
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		ac = g
		goto l
	}
	cy = cx + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	cf = cy
	bn = g
	cg = g
	goto ab
a8:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto ai
	}
	gV = m.G22
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, cq, gW)
	a = m.M
	if gX != 0 {
		goto a9
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cr
	cz = cr
	goto ae
ba:
	if O == 0 {
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		goto d
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
z:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cl {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cl + 1
bb:
	cm = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[402])))
	br = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[403])))
	gR = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, br, gR)
	a = m.M
	if ao == 0 {
		goto a8
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cn + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = ao
	goto ag
Z:
	if l2 != 1 {
		goto a4
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cj {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cj + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	g = aR
	goto z
aa:
	gL = m.G1
	gM = Fn10802(m, l3, l1+l2<<2, b+72, b+68, l2, bp, gL+48348)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if gM < 0 {
		goto ba
	}
	if l2 != 0 {
		g = O
		goto z
	}
	if O != 0 {
		g = O
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ + 48348
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ + 124857
	gN = m.G15
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, aQ+124398, b+48)
	a = m.M
	goto d
a3:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ci {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ci + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	goto aa
ai:
	bs = Fn10757(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	if bs != 0 {
		ap = bs
		goto ag
	}
	goto af
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aj:
	bv = b + 76
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	bw = g8
bf:
	P = *(*int32)(unsafe.Add(a, uint32(bw)))
	if P == 0 {
		goto bg
	}
	g9 = m.G5
	if P != g9 {
		goto bh
	}
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if cI != 0 {
		bw = cI
		goto bf
	}
	bx = 0
	ad = bx
	A = bx
	B = bx
bi:
	cL = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[402])))
	bz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[404])))
	hc = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hb, bz, hc)
	a = m.M
	if at == 0 {
		goto bj
	}
	cM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cM {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cM + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	Q = at
bl:
	hg = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[405])))
	hh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if cQ == 0 {
		goto bm
	}
	hi = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, Q, cP)
	a = m.M
	C = hi
bn:
	if C != 0 {
		goto bo
	}
	s = 0
b:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bc == 0 {
		goto A
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fV {
		goto A
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fW
	if fW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fX
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd == fX {
		goto B
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fY {
		goto B
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fZ
	if fZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
B:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f0
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if be == f0 {
		goto C
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f1 {
		goto C
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f2
	if f2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
C:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f3
	if s == f3 {
		goto D
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f4 {
		goto D
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f5
	if f5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	f6 = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	jG = m.G15
	bf = 231
	if f6 == 0 {
		N = bf
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	L = *(*int32)(unsafe.Add(a, uint32(jG)))
	if ab == L {
		goto E
	}
	jH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(jH)+84))
	if f7&67108864 == 0 {
		goto bp
	}
	jI = Fn10805(m, ab, L)
	a = m.M
	ca = jI
ak:
	if ca == 0 {
		N = bf
		goto c
	}
E:
	cb = m.G1
	Fn10755(m, cb+48321, 231, cb+3402)
	a = m.M
	Fn10807(m, aT, b+92, b+88, b+84)
	a = m.M
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gc
	jQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jQ
	bg = 233
	jR = m.G15
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	aK = Fn10750(m, jS, b+76, -2147483647)
	a = m.M
	if aK == gc {
		N = bg
		goto c
	}
	Fn10808(m, aK)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gd {
		N = bg
		goto c
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ge
	if ge != 0 {
		N = bg
		goto c
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	N = bg
c:
	gf = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = ad
	if bh == 0 {
		goto F
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gg {
		goto F
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gh
	if gh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
F:
	if A == 0 {
		goto G
	}
	gi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gi {
		goto G
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gj
	if gj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	gk = 0
	if B == gk {
		goto H
	}
	gl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gl {
		goto H
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gm
	if gm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	bi = 0
	i = bi
	j = bi
	k = e
	f = gk
	l = bi
	n = N
	o = bi
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e = as
	goto aj
al:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	as = cH
	goto h
a6:
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+87)))
	if g5&8 != 0 {
		goto bq
	}
	e = g
	goto aj
a7:
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		as = aq
		goto h
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB == 0 {
		cH = aq
		goto al
	}
	as = aq
	goto h
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cC + 1
br:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ar = m.Env.PyObject_VectorcallMethod(m, g7, b+72, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto am
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cE
	if cE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if ar == 0 {
		cc = bu
		cd = 228
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		as = ar
		goto h
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		as = ar
		goto h
	}
	cH = ar
	goto al
bh:
	cJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cJ + 1
bs:
	by = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cK {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cK + 1
bt:
	ha = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	ad = P
	A = by
	B = ha
	goto bi
bj:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto an
	}
	hd = m.G22
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, cN, he)
	a = m.M
	if hf != 0 {
		goto bu
	}
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	s = cO
	goto b
an:
	bA = Fn10757(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	if bA != 0 {
		Q = bA
		goto bl
	}
	s = 0
	goto b
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bm:
	hj = m.Env.PyObject_GetAttr(m, Q, cP)
	a = m.M
	C = hj
	goto bn
bo:
	cR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cR {
		goto ao
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cS
	if cS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT
	hk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hl = m.G12
	if hk == hl {
		goto bv
	}
	J = cT
	R = C
	aU = bv
	aV = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	hm = Fn10750(m, R, aU, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hm
	if J == 0 {
		goto J
	}
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		goto J
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	if cZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto ap
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p != 0 {
		goto bw
	}
	s = 0
	goto b
bv:
	au = *(*int32)(unsafe.Add(a, uint32(C)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cU + 1
bx:
	cV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cV {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cV + 1
by:
	bB = 2
	bC = b + 72
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cW {
		J = av
		R = au
		aU = bC
		aV = bB
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cX
	if cX != 0 {
		J = av
		R = au
		aU = bC
		aV = bB
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	J = av
	R = au
	aU = bC
	aV = bB
	goto I
bw:
	hn = m.G18
	if p == hn {
		goto aq
	}
	ho = m.G17
	if p == ho {
		goto aq
	}
	hp = m.G5
	if p != hp {
		goto bz
	}
aq:
	hq = m.G18
	c4 = base.B2i32(p == hq)
bA:
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if c4 != 0 {
		goto bB
	}
	if 1073741823 < S {
		goto ar
	}
	c5 = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
	c7 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[402])))
	bD = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[408])))
	hs = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bD, hs)
	a = m.M
	if aw == c6 {
		goto bC
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		D = aw
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8 + 1
	D = aw
as:
	hw = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[405])))
	hx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dc == 0 {
		goto bD
	}
	hy = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, D, db)
	a = m.M
	u = hy
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	if u == 0 {
		s = D
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dd {
		goto at
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = de
	if de != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	hA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hB = m.G12
	if hA == hB {
		goto bF
	}
	dj = -2147483647
	ae = 0
	ax = u
	dk = bv
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	E = Fn10750(m, ax, dk, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if ae == 0 {
		goto K
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dl {
		goto K
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dm
	if dm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
K:
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dn {
		goto au
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do
	if do != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
au:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	if E == bF {
		s = bF
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		d = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ay + 1
	if ay == 1073741823 {
		d = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ay
	if ay != 0 {
		d = E
		goto e
	}
	bG = E
bH:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	d = bG
e:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	if A == bH {
		goto L
	}
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dp {
		goto L
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dq
	if dq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if ad == 0 {
		goto M
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dr {
		goto M
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ds
	if ds != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	if B == 0 {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	hC = m.G18
	if d == hC {
		goto av
	}
	hD = m.G17
	if d == hD {
		goto av
	}
	hE = m.G5
	if d != hE {
		goto bI
	}
av:
	hF = m.G18
	dx = base.B2i32(d == hF)
bJ:
	if dx != 0 {
		goto bK
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[409])))
	K = Fn10748(m, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	aY = 236
	if K == aX {
		am = aX
		an = aY
		goto i
	}
	hI = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[410])))
	hJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if dz == 0 {
		goto bL
	}
	hK = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, K, dy)
	a = m.M
	F = hK
bM:
	if F == 0 {
		am = aX
		an = aY
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dA {
		goto aw
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dB
	if dB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hN = m.G12
	if hM == hN {
		goto bN
	}
	T = F
	aZ = 0
	a0 = -2147483648
	a1 = bv
O:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	hO = Fn10750(m, T, a1, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10740(m, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dH {
		goto ax
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dI
	if dI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA != 0 {
		goto bO
	}
	am = 0
	an = aY
i:
	b6 = 0
	i = d
	j = b6
	k = e
	f = am
	l = b6
	n = an
	o = b6
	goto a
bz:
	c2 = 0
	c3 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if c3 < c2 {
		s = c2
		goto b
	}
	c4 = c3
	goto bA
bB:
	if S < 1073741824 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	d = p
	goto e
bC:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto ay
	}
	ht = m.G22
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, c9, hu)
	a = m.M
	if hv != 0 {
		goto bQ
	}
	s = 0
	goto b
ay:
	da = Fn10757(m, bD)
	a = m.M
	if da != 0 {
		D = da
		goto as
	}
	s = 0
	goto b
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bP:
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
	if S == 1073741823 {
		d = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S == 0 {
		bG = p
		goto bH
	}
	d = p
	goto e
bD:
	hz = m.Env.PyObject_GetAttr(m, D, db)
	a = m.M
	u = hz
	goto bE
bF:
	aW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < df {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = df + 1
bR:
	dg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dg {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dg + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dh {
		goto az
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = di
	if di != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	dj = 2
	ae = bE
	ax = aW
	dk = b + 72
	goto bG
bI:
	dv = 0
	dw = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dv <= dw {
		dx = dw
		goto bJ
	}
	am = dv
	an = 235
	goto i
bK:
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dM {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dM + 1
bT:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, hR, b+72, int32(-2147483647), bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dN {
		goto aA
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	if dO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	if c != 0 {
		goto bU
	}
	am = bK
	an = 238
	goto i
bL:
	hL = m.Env.PyObject_GetAttr(m, K, dy)
	a = m.M
	F = hL
	goto bM
bN:
	af = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	az = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dC {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dC + 1
bV:
	dD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dD {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dD + 1
bW:
	bI = 1
	bJ = b + 72
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		T = az
		aZ = af
		a0 = bI
		a1 = bJ
		goto O
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		T = az
		aZ = af
		a0 = bI
		a1 = bJ
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	T = az
	aZ = af
	a0 = bI
	a1 = bJ
	goto O
bO:
	Fn10808(m, aA)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dJ {
		goto aB
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dK
	if dK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dL
	am = dL
	an = aY
	goto i
bU:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dP
	hS = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[412])))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dR == dP {
		goto bX
	}
	hU = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	v = hU
bY:
	if v != 0 {
		goto bZ
	}
	dS = 0
	a2 = dS
	a3 = dS
P:
	i = d
	j = c
	k = e
	f = a2
	l = 0
	n = 239
	o = a3
	goto a
bX:
	hV = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	v = hV
	goto bY
j:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d7 {
		goto aC
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d8
	if d8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aC:
	if aD == 0 {
		goto b0
	}
	d9 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[413])))
	ea = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741824 <= ea {
		h = bQ
		goto aD
	}
	ed = ea
	ee = d9 + 1053096
	ef = bQ
b1:
	*(*int32)(unsafe.Add(a, uint32(ef))) = ed + 1
	ij = *(*int32)(unsafe.Add(a, uint32(ee)))
	h = ij
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eg {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eg + 1
b2:
	eh = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	a4 = 0
	w = m.Env.PyObject_VectorcallMethod(m, il, b+72, int32(-2147483646), a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ei {
		goto aE
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ej
	if ej != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ek = 240
	if w != 0 {
		goto b3
	}
	i = d
	j = c
	k = e
	f = a4
	l = h
	n = ek
	o = 0
	goto a
aF:
	aD = 1
	goto j
bZ:
	hW = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[416])))
	hX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hX)+64))
	if dU == 0 {
		goto b4
	}
	hY = m.G1
	hZ = m.Env.Py_EnterRecursiveCall(m, hY+12755)
	a = m.M
	if hZ != 0 {
		goto Q
	}
	dV = 0
	bL = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, v, dT, dV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bL == dV {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	q = bL
b6:
	dX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dX {
		goto aG
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dY
	if dY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	h4 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[417])))
	if q == dZ {
		goto aF
	}
	bO = 0
	h5 = m.G5
	if q == h5 {
		aD = bO
		goto j
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h7 = m.G27
	if h6 != h7 {
		goto b7
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if h8 != 1 {
		aD = bO
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bP = aB & 32
	d0 = int32(uint32(aB)>>2) & 7
	if d0 == 1 {
		goto b8
	}
	if d0 != 2 {
		goto b9
	}
	if bP == 0 {
		goto ca
	}
	if aB&64 != 0 {
		goto cb
	}
	d1 = 28
cc:
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(q+d1))))
	aC = h9
m:
	if aC == 45 {
		goto aF
	}
	aD = bO
	goto j
b4:
	bM = 0
	bN = m.Env.PyObject_Call(m, v, dT, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	if bN == bM {
		a2 = v
		a3 = bM
		goto P
	}
	q = bN
	goto b6
Q:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dW
	a2 = v
	a3 = dW
	goto P
b5:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 != 0 {
		goto Q
	}
	h1 = m.G1
	h2 = m.G20
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	m.Env.PyErr_SetString(m, h3, h1+51292)
	a = m.M
	goto Q
b7:
	d5 = 0
	ii = m.Env.PyObject_RichCompare(m, q, dZ, int32(2))
	a = m.M
	d6 = Fn10834(m, ii)
	a = m.M
	if d5 <= d6 {
		aD = d6
		goto j
	}
	a2 = d5
	a3 = 0
	goto P
b9:
	if bP == 0 {
		goto cd
	}
	if aB&64 != 0 {
		goto ce
	}
	d3 = 28
cf:
	d4 = q + d3
cg:
	ih = *(*int32)(unsafe.Add(a, uint32(d4)))
	aC = ih
	goto m
ca:
	id = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(id))))
	aC = ie
	goto m
b8:
	if bP == 0 {
		goto ch
	}
	if aB&64 != 0 {
		goto ci
	}
	d2 = 28
cj:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(q+d2))))
	aC = ia
	goto m
cb:
	d1 = 20
	goto cc
ch:
	ib = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	aC = ic
	goto m
ci:
	d2 = 20
	goto cj
cd:
	ig = *(*int32)(unsafe.Add(a, uint32(q)+28))
	d4 = ig
	goto cg
ce:
	d3 = 20
	goto cf
b0:
	eb = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[418])))
	ec = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ec {
		h = bR
		goto aD
	}
	ed = ec
	ee = eb + 1053100
	ef = bR
	goto b1
b3:
	im = m.G18
	if w == im {
		goto aH
	}
	in = m.G17
	if w == in {
		goto aH
	}
	io = m.G5
	if w != io {
		goto ck
	}
aH:
	ip = m.G18
	en = base.B2i32(w == ip)
cl:
	eo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eo {
		goto aI
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ep
	if ep != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aI:
	if en == 0 {
		goto n
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iq = m.G16
	ir = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[414])))
	if eq == iq {
		goto cm
	}
	is = m.G35
	if eq != is {
		goto cn
	}
cm:
	it = Fn10845(m, c, er)
	a = m.M
	G = it
co:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	aE = 241
	if G != 0 {
		goto cp
	}
	i = d
	j = c
	k = e
	f = a4
	l = h
	n = aE
	o = 0
	goto a
ck:
	el = 0
	em = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if el <= em {
		en = em
		goto cl
	}
	i = d
	j = c
	k = e
	f = 0
	l = h
	n = ek
	o = el
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eE + 1
cq:
	eF = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	eG = 0
	x = m.Env.PyObject_VectorcallMethod(m, iL, b+72, int32(-2147483646), eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eH {
		goto aJ
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eI
	if eI != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	U = 243
	if x != 0 {
		goto cr
	}
	i = d
	j = c
	k = e
	f = eG
	l = h
	n = U
	o = 0
	goto a
cn:
	iu = m.Env.PyObject_GetItem(m, c, er)
	a = m.M
	G = iu
	goto co
cp:
	iv = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[420])))
	iw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	et = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if et == 0 {
		goto cs
	}
	ix = m.T0[et].(func(*base.Module, int32, int32) int32)(m, G, es)
	a = m.M
	H = ix
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if H != 0 {
		goto cu
	}
	i = d
	j = c
	k = e
	f = a4
	l = h
	n = aE
	o = 0
	goto a
cs:
	iy = m.Env.PyObject_GetAttr(m, G, es)
	a = m.M
	H = iy
	goto ct
cu:
	eu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eu {
		goto aK
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ev
	if ev != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aK:
	iz = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[421])))
	iA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iA)+64))
	if ex == 0 {
		goto cv
	}
	iB = m.G1
	iC = m.Env.Py_EnterRecursiveCall(m, iB+12755)
	a = m.M
	if iC != 0 {
		goto R
	}
	ey = 0
	bS = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, H, ew, ey)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bS == ey {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	aF = bS
cx:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto aL
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aL:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[414])))
	iJ = m.Env.PyObject_SetItem(m, c, iI, aF)
	a = m.M
	if bV <= iJ {
		goto cy
	}
	i = d
	j = c
	k = e
	f = bV
	l = h
	n = aE
	o = 0
	goto a
cv:
	ez = 0
	bU = m.Env.PyObject_Call(m, H, ew, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	if bU != 0 {
		aF = bU
		goto cx
	}
	i = d
	j = c
	k = e
	f = ez
	l = h
	n = aE
	o = 0
	goto a
R:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	i = d
	j = c
	k = e
	f = bT
	l = h
	n = aE
	o = bT
	goto a
cw:
	iD = m.Env.PyErr_Occurred(m)
	a = m.M
	if iD != 0 {
		goto R
	}
	iE = m.G1
	iF = m.G20
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	m.Env.PyErr_SetString(m, iG, iE+51292)
	a = m.M
	goto R
cy:
	eC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eC {
		goto n
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eD
	if eD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto n
cr:
	iM = m.G18
	if x == iM {
		goto aM
	}
	iN = m.G17
	if x == iN {
		goto aM
	}
	iO = m.G5
	if x != iO {
		goto cz
	}
aM:
	iP = m.G18
	eL = base.B2i32(x == iP)
cA:
	eM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eM {
		goto aN
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eN
	if eN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aN:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eO
	if eL == eO {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eP + 1
cB:
	eQ = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	eR = 0
	y = m.Env.PyObject_VectorcallMethod(m, iR, b+72, int32(-2147483646), eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto aO
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if y != 0 {
		goto cC
	}
	i = d
	j = c
	k = e
	f = eR
	l = h
	n = U
	o = 0
	goto a
cz:
	eJ = 0
	eK = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eJ <= eK {
		eL = eK
		goto cA
	}
	i = d
	j = c
	k = e
	f = eJ
	l = h
	n = U
	o = 0
	goto a
S:
	fU = 0
	i = d
	j = c
	k = e
	f = fU
	l = h
	n = b5
	o = fU
	goto a
f:
	fl = 246
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		b5 = fl
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	jh = m.G5
	if c != jh {
		goto cD
	}
	fm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fm + 20011
	ji = m.G4
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_Format(m, jj, fm+124562, b)
	a = m.M
	jl = m.G5
	aa = jl
g:
	i = d
	j = aa
	k = e
	f = I
	l = h
	n = fl
	o = 0
	goto a
cC:
	iS = m.G18
	if y == iS {
		goto aP
	}
	iT = m.G17
	if y == iT {
		goto aP
	}
	iU = m.G5
	if y != iU {
		goto cE
	}
aP:
	iV = m.G18
	eW = base.B2i32(y == iV)
cF:
	eX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eX {
		goto aQ
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eY
	if eY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aQ:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eZ
	if eW == eZ {
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iW = m.G16
	iX = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[419])))
	if e0 == iW {
		goto cG
	}
	iY = m.G35
	if e0 != iY {
		goto cH
	}
cG:
	iZ = Fn10845(m, c, e1)
	a = m.M
	t = iZ
cI:
	if t == 0 {
		b5 = U
		goto S
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e2 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e2 + 1
cJ:
	e3 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	z = m.Env.PyObject_VectorcallMethod(m, i2, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	e4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if e4 < 1073741824 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
T:
	if z == 0 {
		b5 = U
		goto S
	}
	i3 = m.G18
	if z == i3 {
		goto aR
	}
	i4 = m.G17
	if z == i4 {
		goto aR
	}
	i5 = m.G5
	if z != i5 {
		goto cL
	}
aR:
	i6 = m.G18
	fa = base.B2i32(z == i6)
cM:
	fb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fb {
		goto aS
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fc
	if fc != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aS:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fd
	if fa == fd {
		goto f
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i7 = m.G16
	i8 = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[414])))
	if fe == i7 {
		goto cN
	}
	i9 = m.G35
	if fe != i9 {
		goto cO
	}
cN:
	ja = Fn10845(m, c, ff)
	a = m.M
	V = ja
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	fg = 0
	bX = 244
	if V != 0 {
		goto cQ
	}
	i = d
	j = c
	k = e
	f = fg
	l = h
	n = bX
	o = 0
	goto a
cE:
	eU = 0
	eV = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if eU <= eV {
		eW = eV
		goto cF
	}
	i = d
	j = c
	k = e
	f = eU
	l = h
	n = U
	o = 0
	goto a
cH:
	i0 = m.Env.PyObject_GetItem(m, c, e1)
	a = m.M
	t = i0
	goto cI
cK:
	bW = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW == 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	e6 = bW
cS:
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e7
	if e7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto T
cR:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e5 {
		goto T
	}
	e6 = e5
	goto cS
cL:
	e8 = 0
	e9 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if e8 <= e9 {
		fa = e9
		goto cM
	}
	i = d
	j = c
	k = e
	f = e8
	l = h
	n = U
	o = 0
	goto a
cO:
	jb = m.Env.PyObject_GetItem(m, c, ff)
	a = m.M
	V = jb
	goto cP
cQ:
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[417])))
	ag = m.Env.PyNumber_Add(m, jd, V)
	a = m.M
	if ag == 0 {
		i = d
		j = c
		k = e
		f = fg
		l = h
		n = bX
		o = 0
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fh {
		goto aT
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fi
	if fi != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[414])))
	jg = m.Env.PyObject_SetItem(m, c, jf, ag)
	a = m.M
	if !(bY <= jg) {
		i = d
		j = c
		k = e
		f = ag
		l = h
		n = bX
		o = bY
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fj {
		goto f
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fk
	if fk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto f
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jm = m.G16
	jn = m.G1
	if fn == jm {
		goto cT
	}
	fo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[423])))
	jo = m.G35
	if fn != jo {
		goto cU
	}
cT:
	fp = m.Env.PyDict_Size(m, c)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	if fq <= 1073741823 {
		goto cV
	}
	aG = c
	b1 = 1
	b2 = fp
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	if aG != 0 {
		ah = aG
		fw = b1
		fx = b2
		goto aV
	}
	aa = c
	goto g
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	fy = 0
	a7 = fy
	a8 = fy
	a9 = b + 88
U:
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	X = a7
	Y = a8
cW:
	js = Fn10839(m, ah, fx, b+80, b+88, b+92, fw)
	a = m.M
	switch js + 1 {
	case 0:
		aI = Y
		aJ = X
		goto aW
	case 1:
		goto cX
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto V
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fz {
		goto V
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fA
	if fA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fB
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == fB {
		goto W
	}
	fC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	jt = m.G5
	if r == jt {
		X = r
		Y = ai
		goto cW
	}
	ju = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jv = m.G10
	if ju != jv {
		goto cY
	}
	fE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fE {
		aj = r
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fE + 1
	aj = r
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	if aj == 0 {
		goto X
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jy = m.G10
	if jx == jy {
		aH = aj
		goto cZ
	}
	jz = Fn10804(m, b+92)
	a = m.M
	if jz < 0 {
		goto X
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aH = jA
cZ:
	jB = m.Env.PyDict_SetItem(m, I, ai, aH)
	a = m.M
	if jB != 0 {
		goto X
	}
	b3 = b + 92
	fF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fF {
		a7 = r
		a8 = ai
		a9 = b3
		goto U
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fG
	if fG != 0 {
		a7 = r
		a8 = ai
		a9 = b3
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	a7 = r
	a8 = ai
	a9 = b3
	goto U
aY:
	ah = W
	fw = 0
	fx = fs
	goto aV
cU:
	if fo == 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	fs = 0
	W = m.Env.PyObject_VectorcallMethod(m, fo, b+72, int32(-2147483647), fs)
	a = m.M
	if W != 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aa = c
	goto g
cV:
	fr = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fq + fr
	aG = c
	b1 = fr
	b2 = fp
	goto aU
o:
	aG = a5
	b1 = a6
	b2 = 0
	goto aU
c0:
	jr = m.Env.PyObject_GetIter(m, c)
	a = m.M
	a5 = jr
	a6 = 0
	goto o
c1:
	ft = *(*int32)(unsafe.Add(a, uint32(W)+4))
	jp = m.G13
	if ft == jp {
		goto aY
	}
	jq = m.G14
	if ft == jq {
		goto aY
	}
	bZ = m.Env.PyObject_GetIter(m, W)
	a = m.M
	b0 = 0
	fu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fu {
		a5 = bZ
		a6 = b0
		goto o
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fv
	if fv != 0 {
		a5 = bZ
		a6 = b0
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	a5 = bZ
	a6 = b0
	goto o
aW:
	if aI == 0 {
		goto Y
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fQ {
		goto Y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fR
	if fR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Y:
	if aJ == 0 {
		aa = c
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fS {
		aa = c
		goto g
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fT
	if fT != 0 {
		aa = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aa = c
	goto g
X:
	aI = ai
	aJ = r
	goto aW
cX:
	fH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fH {
		goto aZ
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fI
	if fI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aZ:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	Fn10740(m, Y)
	a = m.M
	Fn10740(m, X)
	a = m.M
	bb = 248
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[403])))
	Z = Fn10748(m, jD)
	a = m.M
	if Z == ba {
		i = d
		j = c
		k = e
		f = ba
		l = h
		n = bb
		o = I
		goto a
	}
	ak = m.Env.PyDict_Copy(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	if ak != 0 {
		goto c2
	}
	i = d
	j = c
	k = e
	f = Z
	l = h
	n = bb
	o = I
	goto a
cY:
	jw = Fn10803(m, r)
	a = m.M
	aj = jw
	goto aX
c2:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[424])))
	al = Fn10752(m, Z, jF, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	if al == 0 {
		i = d
		j = c
		k = e
		f = Z
		l = h
		n = bb
		o = I
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fJ {
		goto a0
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fK
	if fK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a0:
	fL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fL {
		goto a1
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fM
	if fM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a1:
	b4 = Fn10848(m, h, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	if b4 == 0 {
		i = d
		j = c
		k = e
		f = ba
		l = h
		n = bb
		o = I
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fN {
		goto a2
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fO
	if fO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a2:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fP
	aL = d
	aM = c
	gx = b4
	ce = e
	aN = h
	aO = I
	goto ac
bp:
	jJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+84))
	if -1 < jK {
		goto p
	}
	if -1 < f7 {
		goto p
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if jL&1073741824 == 0 {
		goto p
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if jM&64 == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if b7 == 0 {
		goto c3
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if f8 < 1 {
		N = bf
		goto c
	}
	f9 = f8
	b8 = b7 + 16
c4:
	jN = *(*int32)(unsafe.Add(a, uint32(b8)))
	if jN == L {
		goto E
	}
	ga = f9 + -1
	if ga == 0 {
		N = bf
		goto c
	}
	f9 = ga
	b8 = b8 + 4
	goto c4
p:
	jP = m.Env.PyErr_GivenExceptionMatches(m, ab, L)
	a = m.M
	ca = jP
	goto ak
c3:
	b9 = ab
c5:
	if b9 == 0 {
		goto c6
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	if gb != L {
		b9 = gb
		goto c5
	}
	goto E
c6:
	jO = m.G24
	ca = base.B2i32(L == jO)
	goto ak
}
func Fn11671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hm, b, bL, hn, a3, cB, bM, cC, bN, cD, bO, cE, bP, cF, bQ, ho int32
	var hp, bR, cG, bS, cH, bT, cI, bU, cJ, a4, hq, hr, hs, bV, ht, hu int32
	var cK, cL, bW, cM, bX, hv, cN, cO, bY, ac, ad, hw, hx, hy, hz, cP int32
	var cQ, ae, c, cR, a5, cS, cT, hA, hB, a6, e, cU, cV, hC, cW, hD int32
	var cX, hE, bZ, hF, at, cY, cZ, hG, hH, hI, hJ, hK, c0, C, hL, hM int32
	var b0, b1, c1, c2, c3, c4, af, c5, au, c6, c7, ag, c8, c9, da, db int32
	var hN, dc, hO, b2, hP, av, dd, de, hQ, hR, hS, hT, hU, df, ah, dg int32
	var dh, di, dj, hV, hW, d, dk, hX, b3, hY, aw, dl, dm, hZ, h0, h1 int32
	var h2, h3, dn, D, h4, h5, b4, b5, do, dp, dq, dr, ai, ds, ax, dt int32
	var du, I, dv, dw, dx, dy, h6, dz, dA, dB, h7, h8, h9, ia, ib, dC int32
	var ic, id, ie, ay, ig, t, dD, dE, dF, dG, ih, ii, dH, dI, dJ, ij int32
	var a7, ik, dK, il, im, b6, a8, a9, ba, dL, bb, q, az, E, s, in int32
	var io, dM, ip, b7, dN, b8, dO, b9, dP, ca, dQ, dR, iq, ir, is, dS int32
	var dT, dU, dV, dW, it, dX, iu, iv, bc, iw, ix, dY, iy, iz, iA, dZ int32
	var aj, iB, iC, iD, aA, d0, d1, d2, iE, iF, aB, d3, d4, iG, d5, cb int32
	var d6, iH, d7, d8, d9, iI, N, ea, eb, ec, iJ, ed, J, ee, ef, iK int32
	var eg, iL, eh, iM, ei, ej, iN, cc, iO, aC, ek, el, iP, iQ, iR, em int32
	var F, iS, en, iT, eo, iU, iV, G, ep, eq, iW, iX, aD, aE, er, es int32
	var cd, ce, et, eu, O, K, bd, be, ev, l, ew, ex, ey, ez, eA, eB int32
	var eC, iY, iZ, bf, eD, eE, eF, eG, i0, eH, i1, eI, i2, i3, r, eJ int32
	var i4, cf, i5, aF, eK, eL, i6, i7, i8, eM, P, cg, eN, eO, eP, i9 int32
	var ja, ak, eQ, eR, eS, eT, eU, jb, eV, bg, jc, jd, je, eW, al, jf int32
	var jg, aG, eX, eY, eZ, jh, ji, aH, e0, e1, e2, ch, e3, e4, e5, e6 int32
	var e7, e8, jj, ci, jk, aI, e9, fa, fb, jl, jm, jn, cj, jo, ck, aJ int32
	var fc, jp, jq, aK, fd, fe, jr, ff, js, fg, jt, ju, fh, jv, jw, jx int32
	var jy, jz, jA, fi, fj, fk, w, bh, fl, fm, fn, jB, cl, jC, aL, fo int32
	var fp, jD, jE, jF, fq, Q, fr, fs, ft, jG, cm, fu, jH, jI, p, n int32
	var fv, jJ, cn, jK, aM, fw, fx, jL, jM, jN, fy, R, fz, fA, fB, jO int32
	var jP, fC, bi, jQ, jR, jS, fD, am, jT, jU, aN, fE, fF, fG, jV, jW int32
	var aO, fH, fI, fJ, co, fK, fL, fM, fN, jX, fO, jY, fP, jZ, fQ, j0 int32
	var j1, bj, fR, fS, fT, fU, j2, fV, j3, cp, j4, aP, fW, fX, j5, j6 int32
	var j7, j8, j9, fY, u, ka, kb, kc, kd, ke, kf, kg, kh, fZ, cq, ki int32
	var f0, kj, bk, bl, bm, bn, bo, aQ, kk, kl, cr, cs, f1, f2, f3, f4 int32
	var f5, aR, an, f6, bp, f7, f8, f9, ga, gb, gc, km, kn, gd, ge, gf int32
	var gg, gh, o, ko, gi, kp, gj, kq, kr, ao, gk, gl, gm, ks, gn, gp int32
	var gq, kt, gr, ku, gs, kv, kw, ct, L, gt, gu, gv, gw, kx, ky, bq int32
	var gx, gy, gz, gA, br, gB, gC, S, T, U, V, W, gD, gE, gF, gG int32
	var gH, gI, gJ, bs, bt, gK, cu, kz, gL, kA, kB, cv, gM, gN, cw, x int32
	var y, v, z, A, B, gO, gP, X, Y, Z, aa, ab, gQ, gR, ap, aq int32
	var ar, as, cx, cy, gS, cz, cA, aS, aT, aU, aV, gT, gU, bu, bv, bw int32
	var bx, by, bz, bA, f, g, h, i, j, k, gV, aW, H, aX, aY, bB int32
	var aZ, gW, gX, gY, gZ, g0, g1, g2, g3, bC, g4, g5, bD, g6, g7, bE int32
	var g8, g9, bF, ha, hb, a0, bG, kC, kD, kE, bH, hc, hd, bI, he, hf int32
	var bJ, hg, hh, bK, hi, hj, hk, a1, a2 int32
	var hl, kF, kG int64
	_, _, _, _ = hs, ib, jz, kE
	hm = m.G0
	b = hm - 144
	m.G0 = b
	hl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hl
	bL = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hn
	kF = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kG
	if l3 == 0 {
		goto O
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto i
	}
	if a3 == 0 {
		goto O
	}
	cB = l1 + l2<<2
	switch l2 {
	case 0:
		goto a7
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto a8
	default:
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 46291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 27538
	hq = m.G15
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, a4+124398, b+32)
	a = m.M
j:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bI == 0 {
		goto r
	}
	he = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < he {
		goto r
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hf
	if hf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
r:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bJ == 0 {
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hg {
		goto s
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hh
	if hh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
s:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bK == 0 {
		goto t
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hi {
		goto t
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hj
	if hj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
t:
	hk = m.G1
	Fn11507(m, hk+46261, 439, hk+2541)
	a = m.M
	a1 = b
	a2 = 0
k:
	m.G0 = a1 + 144
	return a2
i:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bH == 0 {
		goto j
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hc {
		goto j
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hd
	if hd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG + 46291
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG + 27538
	kC = m.G15
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, bG+124398, b+64)
	a = m.M
	goto i
ba:
	a0 = ad + 2
	goto e
bb:
	a0 = ad + 3
	goto e
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	c = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cR + 1
bc:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS + 1
bd:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	a6 = 0
	e = m.Env.PyObject_VectorcallMethod(m, hB, b+96, int32(-2147483646), a6)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cU {
		goto S
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	if cV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	if e != 0 {
		goto be
	}
	f = 0
	g = b
	h = a6
	i = c
	j = e
	k = 455
a:
	gV = m.G1
	Fn11507(m, gV+46261, k, gV+2541)
	a = m.M
	aW = f
	H = g
	aX = 0
	aY = h
	bB = i
	aZ = j
bf:
	if aZ == 0 {
		goto u
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gW {
		goto u
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gX
	if gX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
u:
	if aW == 0 {
		goto v
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gY {
		goto v
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gZ
	if gZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	if aY == 0 {
		goto w
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g0 {
		goto w
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = g1
	if g1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	g2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < g2 {
		goto T
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = g3
	if g3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
T:
	bC = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if bC == 0 {
		goto x
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g4 {
		goto x
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g5
	if g5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(H)+132))
	if bD == 0 {
		goto y
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g6 {
		goto y
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g7
	if g7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
y:
	bE = *(*int32)(unsafe.Add(a, uint32(H)+136))
	if bE == 0 {
		goto z
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g8 {
		goto z
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g9
	if g9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
z:
	bF = *(*int32)(unsafe.Add(a, uint32(H)+140))
	if bF == 0 {
		a1 = H
		a2 = aX
		goto k
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ha {
		a1 = H
		a2 = aX
		goto k
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hb
	if hb != 0 {
		a1 = H
		a2 = aX
		goto k
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	a1 = H
	a2 = aX
	goto k
U:
	cK = 0
	cL = (cK - l2) & 3
	if cL == cK {
		bY = l2
		goto bg
	}
	bW = b + 128 + l2<<2
	cM = cL
	bX = l2
bh:
	hv = *(*int32)(unsafe.Add(a, uint32(bW)))
	if hv == 0 {
		a0 = bX
		goto e
	}
	cN = bX + 1
	cO = cM + -1
	if cO != 0 {
		bW = bW + 4
		cM = cO
		bX = cN
		goto bh
	}
	bY = cN
bg:
	if uint32(l2+-1) < 3 {
		goto l
	}
	ac = b + 128 + bY<<2
	ad = bY
bi:
	hw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hw == 0 {
		a0 = ad
		goto e
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if hx != 0 {
		goto bj
	}
	a0 = ad + 1
	goto e
a7:
	bV = 0
	ht = m.G1
	hu = Fn11625(m, l3, cB, b+96, bV, b+128, l2, a3, ht+46291, bV)
	a = m.M
	if hu < bV {
		goto i
	}
	goto U
O:
	if l2 != 4 {
		goto a9
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cG {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cG + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cH {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cH + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cI {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cI + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cJ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bU
	goto l
P:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cF {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cF + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = 0
	ho = m.G1
	hp = Fn11625(m, l3, cB, b+96, bQ, b+128, l2, a3, ho+46291, bQ)
	a = m.M
	if hp < bQ {
		goto i
	}
	if 3 < uint32(l2) {
		goto l
	}
	goto U
Q:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cE {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cE + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	goto P
R:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cD {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cD + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	goto Q
a8:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cC + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	goto R
bj:
	hy = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if hy == 0 {
		goto ba
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if hz == 0 {
		goto bb
	}
	cP = 4
	cQ = ad + cP
	if cQ != cP {
		ac = ac + 16
		ad = cQ
		goto bi
	}
	goto l
be:
	hC = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < cW {
		goto bs
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = cW + 1
bs:
	cX = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[429])))
	bZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[430])))
	hF = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bZ, hF)
	a = m.M
	if at == 0 {
		goto bt
	}
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cY {
		C = at
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cY + 1
	C = at
V:
	hL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hM = m.G12
	if hL == hM {
		goto bu
	}
	af = 0
	c5 = b + 100
	au = C
	c6 = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	c7 = 0
	ag = Fn11494(m, au, c5, c6, c7)
	a = m.M
	if af == c7 {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c8 {
		goto A
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c9
	if c9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto W
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
W:
	hN = m.G5
	if ag != 0 {
		goto bw
	}
	f = hN
	g = b
	h = 0
	i = c
	j = e
	k = 458
	goto a
bt:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto X
	}
	hG = m.G22
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.G5
	hJ = m.Env.PyErr_GivenExceptionMatches(m, cZ, hH)
	a = m.M
	if hJ != 0 {
		goto bx
	}
	f = hI
	g = b
	h = a6
	i = c
	j = e
	k = 458
	goto a
X:
	hK = m.G5
	c0 = Fn11510(m, bZ)
	a = m.M
	if c0 != 0 {
		C = c0
		goto V
	}
	f = hK
	g = b
	h = a6
	i = c
	j = e
	k = 458
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bu:
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c1 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c1 + 1
by:
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
bz:
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c3 {
		goto Y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c4
	if c4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	af = b1
	c5 = b + 96
	au = b0
	c6 = 2
	goto bv
bw:
	dc = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[429])))
	b2 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[431])))
	hP = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hO, b2, hP)
	a = m.M
	if av == 0 {
		goto bA
	}
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dd {
		ah = av
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dd + 1
	ah = av
Z:
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		goto aa
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	if dh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aa:
	di = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < di {
		goto ab
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dj
	if dj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	hV = m.G5
	if ag != ah {
		p = hV
		n = 0
		goto c
	}
	hW = m.G5
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d != 0 {
		goto bB
	}
	f = hW
	g = b
	h = 0
	i = c
	j = e
	k = 459
	goto a
m:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	f = bx
	g = b
	h = bz
	i = c
	j = e
	k = bA
	goto a
n:
	f = bu
	g = b
	h = bv
	i = c
	j = e
	k = bw
	goto a
B:
	gT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gT {
		bu = aS
		bv = aT
		bw = aV
		goto n
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gU
	if gU == 0 {
		bx = aS
		by = aU
		bz = aT
		bA = aV
		goto m
	}
	bu = aS
	bv = aT
	bw = aV
	goto n
ac:
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	if cz == 0 {
		bu = cx
		bv = cy
		bw = cA
		goto n
	}
	aS = cx
	aT = cy
	aU = cz
	aV = cA
	goto B
f:
	if ar != 0 {
		aS = ap
		aT = aq
		aU = ar
		aV = as
		goto B
	}
	bu = ap
	bv = aq
	bw = as
	goto n
g:
	gQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gQ {
		ap = X
		aq = Y
		ar = Z
		as = ab
		goto f
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gR
	if gR == 0 {
		cx = X
		cy = Y
		gS = aa
		cz = Z
		cA = ab
		goto ac
	}
	ap = X
	aq = Y
	ar = Z
	as = ab
	goto f
b:
	gO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gO {
		goto ad
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gP
	if gP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	if A == 0 {
		ap = x
		aq = y
		ar = z
		as = B
		goto f
	}
	X = x
	Y = y
	Z = z
	aa = A
	ab = B
	goto g
ae:
	cw = 0
	x = gN
	y = cw
	v = ag
	z = cw
	A = cw
	B = 458
	goto b
bA:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bC
	}
	hQ = m.G22
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.G5
	hT = m.Env.PyErr_GivenExceptionMatches(m, de, hR)
	a = m.M
	if hT == 0 {
		gN = hS
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	hU = m.G5
	df = Fn11510(m, b2)
	a = m.M
	if df == 0 {
		gN = hU
		goto ae
	}
	ah = df
	goto Z
C:
	gM = 0
	X = cv
	Y = gM
	Z = gM
	aa = d
	ab = 459
	goto g
af:
	gK = *(*int32)(unsafe.Add(a, uint32(bt)))
	cu = 0
	kz = m.G5
	if 1073741823 < gK {
		x = kz
		y = cu
		v = q
		z = bs
		A = d
		B = ay
		goto b
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gL
	kA = m.G5
	if gL != 0 {
		x = kA
		y = cu
		v = q
		z = bs
		A = d
		B = ay
		goto b
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	kB = m.G5
	x = kB
	y = cu
	v = q
	z = bs
	A = d
	B = ay
	goto b
ag:
	bs = gJ
	bt = w
	goto af
D:
	gJ = 0
	goto ag
ah:
	aS = gF
	aT = gH
	aU = gG
	aV = gI
	goto B
h:
	gD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gD {
		ap = S
		aq = V
		ar = U
		as = W
		goto f
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gE
	if gE != 0 {
		ap = S
		aq = V
		ar = U
		as = W
		goto f
	}
	cx = S
	cy = V
	gS = T
	cz = U
	cA = W
	goto ac
d:
	ko = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[432])))
	kp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if gj == 0 {
		goto bD
	}
	kq = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, o, gi)
	a = m.M
	ao = kq
bE:
	gk = 479
	if ao == 0 {
		f = o
		g = b
		h = n
		i = c
		j = e
		k = gk
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gl {
		goto ai
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gm
	if gm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ai:
	ks = m.G5
	if ao == ks {
		goto bF
	}
	gn = m.G5
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < gp {
		L = gn
		goto aj
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = gp + 1
	L = gq
aj:
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto ak
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gu
	if gu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	gv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gv {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gv + 1
bG:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gw
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	bq = m.Env.PyObject_VectorcallMethod(m, ky, b+96, int32(-2147483647), gw)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gx {
		goto al
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gy
	if gy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	if bq != 0 {
		goto bH
	}
	f = o
	g = b
	h = n
	i = L
	j = e
	k = 480
	goto a
am:
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
	o = gg
	goto d
an:
	kk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kl = m.G12
	if kk == kl {
		goto bI
	}
	f5 = b + 100
	aR = u
	an = 0
	f6 = -2147483647
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	bp = m.Env.PyObject_VectorcallDict(m, aR, f5, f6, aQ)
	a = m.M
	if an == 0 {
		goto E
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f7 {
		goto E
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f8
	if f8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	f9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f9 {
		goto ao
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ga
	if ga != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ao:
	gb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gb {
		goto ap
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gc
	if gc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ap:
	km = m.G5
	if bp != 0 {
		goto bK
	}
	f = km
	g = b
	h = n
	i = c
	j = e
	k = 478
	goto a
o:
	x = bk
	y = bn
	v = bl
	z = bm
	A = 0
	B = bo
	goto b
c:
	fv = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[429])))
	cn = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[434])))
	jK = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, cn, jK)
	a = m.M
	if aM == 0 {
		goto bL
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fw {
		R = aM
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fw + 1
	R = aM
aq:
	fz = m.Env.PyObject_IsInstance(m, c, R)
	a = m.M
	if fz != -1 {
		goto bM
	}
	S = p
	T = R
	U = 0
	V = n
	W = 472
	goto h
bB:
	dk = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[429])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[435])))
	hY = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hX, b3, hY)
	a = m.M
	if aw == 0 {
		goto bN
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		D = aw
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl + 1
	D = aw
ar:
	h4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h5 = m.G12
	if h4 == h5 {
		goto bO
	}
	ai = 0
	ds = b + 100
	ax = D
	dt = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	du = 0
	I = Fn11494(m, ax, ds, dt, du)
	a = m.M
	if ai == du {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dv {
		goto F
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dw
	if dw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dx {
		goto as
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dy
	if dy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
as:
	h6 = m.G5
	if I == 0 {
		cv = h6
		goto C
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+56))
	if dA == 0 {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if dB != 0 {
		goto bR
	}
bQ:
	h7 = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h7
	h8 = m.G1
	h9 = m.G15
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, h8+65605, b)
	a = m.M
	dC = 0
	ic = m.G5
	x = ic
	y = dC
	v = I
	z = dC
	A = d
	B = 459
	goto b
bN:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bS
	}
	hZ = m.G22
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.G5
	h2 = m.Env.PyErr_GivenExceptionMatches(m, dm, h0)
	a = m.M
	if h2 == 0 {
		cv = h1
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	h3 = m.G5
	dn = Fn11510(m, b3)
	a = m.M
	if dn == 0 {
		cv = h3
		goto C
	}
	D = dn
	goto ar
bO:
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	do = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < do {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = do + 1
bT:
	dp = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dp {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dp + 1
bU:
	dq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dq {
		goto at
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dr
	if dr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	ai = b5
	ds = b + 96
	ax = b4
	dt = 2
	goto bP
bR:
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[436])))
	ay = 459
	ig = m.G5
	t = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, I, ie)
	a = m.M
	if t == 0 {
		dD = 0
		x = ig
		y = dD
		v = I
		z = dD
		A = d
		B = ay
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dE {
		goto au
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dF
	if dF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
au:
	dG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ih = m.G14
	if dG == ih {
		goto bV
	}
	ii = m.G13
	if dG != ii {
		goto bW
	}
bV:
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	if dH <= 1073741823 {
		goto bX
	}
	bb = 0
	q = t
	az = 0
G:
	E = bb
	s = 0
H:
	if az != 0 {
		goto bY
	}
	in = *(*int32)(unsafe.Add(a, uint32(q)+4))
	io = m.G14
	dM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if in != io {
		goto bZ
	}
	if dM <= E {
		goto p
	}
	ip = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(ip+E<<2)))
	dN = *(*int32)(unsafe.Add(a, uint32(b7)))
	if dN < 1073741824 {
		b9 = b7
		dP = dN
		goto av
	}
	ca = b7
aw:
	w = ca
	bh = E + 1
b0:
	if s == 0 {
		goto I
	}
	fl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fl {
		goto I
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fm
	if fm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	fn = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[429])))
	cl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[434])))
	jC = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jB, cl, jC)
	a = m.M
	if aL == 0 {
		goto b1
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fo {
		Q = aL
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fo + 1
	Q = aL
ax:
	fr = m.Env.PyObject_IsInstance(m, w, Q)
	a = m.M
	if fr == -1 {
		gJ = Q
		goto ag
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fs {
		goto ay
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ft
	if ft != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	if fr == 0 {
		E = bh
		s = w
		goto H
	}
	jG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jG <= cm {
		goto b2
	}
	fu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fu {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fu + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cm + 1
	jH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jH+cm<<2))) = w
	E = bh
	s = w
	goto H
az:
	if 1073741823 < b6 {
		bb = a8
		q = a9
		az = ba
		goto G
	}
	dL = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dL
	if dL != 0 {
		bb = a8
		q = a9
		az = ba
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bb = a8
	q = a9
	az = ba
	goto G
bW:
	ij = m.G5
	a7 = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if a7 != 0 {
		goto b4
	}
	X = ij
	Y = 0
	Z = t
	aa = d
	ab = 459
	goto g
bX:
	dI = dH + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = dI
	dJ = 0
	b6 = dI
	a8 = dJ
	a9 = t
	ba = dJ
	goto az
b4:
	ik = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ik)+112))
	il = m.G5
	if dK == 0 {
		x = il
		y = 0
		v = a7
		z = t
		A = d
		B = 459
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(t)))
	b6 = im
	a8 = -1
	a9 = a7
	ba = dK
	goto az
b5:
	if dW < 2 {
		goto b6
	}
	iv = m.G1
	bc = m.Env.PyObject_Repr(m, a5)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[437])))
	ix = m.G5
	dY = 461
	if bc == 0 {
		f = ix
		g = b
		h = d
		i = c
		j = e
		k = dY
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	iz = m.G27
	if iy == iz {
		aj = bc
		goto b7
	}
	iA = m.G5
	dZ = Fn11672(m, bc, iw)
	a = m.M
	if dZ == 0 {
		f = iA
		g = b
		h = d
		i = c
		j = e
		k = dY
		goto a
	}
	aj = dZ
b7:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[438])))
	iD = m.G5
	aA = m.Env.PyUnicode_Concat(m, iC, aj)
	a = m.M
	if aA != 0 {
		goto b8
	}
	gF = iD
	gG = aj
	gH = d
	gI = 461
	goto ah
b9:
	dX = 0
	iu = m.G5
	if s != 0 {
		bs = dX
		bt = s
		goto af
	}
	x = iu
	y = 0
	v = q
	z = dX
	A = d
	B = ay
	goto b
p:
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dS {
		goto aA
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dT
	if dT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	if s == 0 {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dU {
		goto J
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	it = m.G5
	if dW != -1 {
		goto b5
	}
	f = it
	g = b
	h = d
	i = c
	j = e
	k = 460
	goto a
bY:
	dQ = m.T0[az].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if dQ != 0 {
		w = dQ
		bh = E
		goto b0
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto p
	}
	iq = m.G25
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = Fn11531(m, dR, ir)
	a = m.M
	if is == 0 {
		goto b9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
av:
	*(*int32)(unsafe.Add(a, uint32(b9))) = dP + 1
	ca = b9
	goto aw
bZ:
	if dM <= E {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q+16+E<<2)))
	dO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dO {
		ca = b8
		goto aw
	}
	b9 = b8
	dP = dO
	goto av
b6:
	iI = m.G5
	N = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if N != 0 {
		goto ca
	}
	f = iI
	g = b
	h = d
	i = c
	j = e
	k = 462
	goto a
b8:
	d0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d0 {
		goto aB
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d1
	if d1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	iE = m.G9
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	aB = Fn11494(m, iF, b+100, -2147483647, d2)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d3 {
		goto aC
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d4
	if d4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	iG = m.G5
	d5 = 461
	if aB == 0 {
		f = iG
		g = b
		h = d
		i = c
		j = e
		k = d5
		goto a
	}
	cb = 0
	Fn11542(m, aB, cb, cb, cb)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	iH = m.G5
	if 1073741823 < d6 {
		f = iH
		g = b
		h = d
		i = c
		j = e
		k = d5
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d7
	d8 = m.G5
	d9 = 461
	if d7 == 0 {
		bx = d8
		by = aB
		bz = d
		bA = d9
		goto m
	}
	f = d8
	g = b
	h = d
	i = c
	j = e
	k = d9
	goto a
ca:
	ea = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+112))
	if eb == 0 {
		goto cb
	}
	ec = m.T0[eb].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if ec != 0 {
		J = ec
		goto aD
	}
	iJ = m.G5
	ed = Fn11673(m)
	a = m.M
	if ed != 0 {
		J = ed
		goto aD
	}
	fi = iJ
	fj = 0
	fk = 462
cc:
	X = fi
	Y = d
	Z = fj
	aa = N
	ab = fk
	goto g
K:
	f = J
	g = b
	h = d
	i = c
	j = e
	k = 464
	goto a
aE:
	S = l
	T = r
	U = 0
	V = d
	W = 466
	goto h
cb:
	jv = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jv
	jw = m.G1
	jx = m.G15
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_Format(m, jy, jw+36289, b+16)
	a = m.M
	jA = m.G5
	fi = jA
	fj = 0
	fk = 462
	goto cc
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ee {
		goto aF
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ef
	if ef != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	iK = m.G5
	eg = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < eg {
		goto aG
	}
	iL = m.G5
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = eh
	if eh != 0 {
		goto aG
	}
	iM = m.G5
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
aG:
	ei = m.G5
	if J == ei {
		p = ei
		n = d
		goto c
	}
	ej = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[429])))
	cc = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[439])))
	iO = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, iN, cc, iO)
	a = m.M
	if aC == 0 {
		goto cd
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ek {
		F = aC
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek + 1
	F = aC
aH:
	iS = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[439])))
	iT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eo == 0 {
		goto ce
	}
	iU = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, F, en)
	a = m.M
	G = iU
cf:
	if G != 0 {
		goto cg
	}
	bk = J
	bl = F
	bm = 0
	bn = d
	bo = 464
	goto o
cd:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto ch
	}
	iP = m.G22
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, el, iQ)
	a = m.M
	if iR == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	em = Fn11510(m, cc)
	a = m.M
	if em == 0 {
		goto K
	}
	F = em
	goto aH
ce:
	iV = m.Env.PyObject_GetAttr(m, F, en)
	a = m.M
	G = iV
	goto cf
cg:
	ep = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ep {
		goto aI
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eq
	if eq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aI:
	iW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iX = m.G12
	if iW == iX {
		goto ci
	}
	O = G
	K = 0
	bd = -2147483647
	be = b + 100
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	ev = 0
	l = Fn11494(m, O, be, bd, ev)
	a = m.M
	if K == ev {
		goto M
	}
	ew = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ew {
		goto M
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ex
	if ex != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	ey = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ey {
		goto aJ
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ez
	if ez != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aJ:
	if l == 0 {
		goto K
	}
	eA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eA {
		goto aK
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eB
	if eB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aK:
	eC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eC {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eC + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	bf = m.Env.PyObject_VectorcallMethod(m, iZ, b+96, int32(-2147483646), int32(0))
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eD {
		goto aL
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eE
	if eE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	if bf != 0 {
		goto ck
	}
	f = l
	g = b
	h = d
	i = c
	j = e
	k = 465
	goto a
ci:
	aD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	er = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < er {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = er + 1
cl:
	es = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < es {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = es + 1
cm:
	cd = 2
	ce = b + 96
	et = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < et {
		O = aD
		K = aE
		bd = cd
		be = ce
		goto L
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eu
	if eu != 0 {
		O = aD
		K = aE
		bd = cd
		be = ce
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	O = aD
	K = aE
	bd = cd
	be = ce
	goto L
ck:
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto aM
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eG
	if eG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aM:
	i0 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[441])))
	i1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if eI == 0 {
		goto cn
	}
	i2 = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, l, eH)
	a = m.M
	r = i2
co:
	if r != 0 {
		goto cp
	}
	f = l
	g = b
	h = d
	i = c
	j = e
	k = 466
	goto a
cn:
	i3 = m.Env.PyObject_GetAttr(m, l, eH)
	a = m.M
	r = i3
	goto co
cp:
	eJ = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[429])))
	cf = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[442])))
	i5 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, i4, cf, i5)
	a = m.M
	if aF == 0 {
		goto cq
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eK {
		P = aF
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eK + 1
	P = aF
aN:
	cg = 466
	eN = Fn11645(m, r, P)
	a = m.M
	if eN < 0 {
		S = l
		T = r
		U = P
		V = d
		W = cg
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eO {
		goto aO
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eP
	if eP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	if eN == 0 {
		goto cr
	}
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[443])))
	ak = Fn11493(m, ja)
	a = m.M
	if ak != 0 {
		goto cs
	}
	S = l
	T = r
	U = 0
	V = d
	W = cg
	goto h
cq:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto ct
	}
	i6 = m.G22
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_GivenExceptionMatches(m, eL, i7)
	a = m.M
	if i8 == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	eM = Fn11510(m, cf)
	a = m.M
	if eM == 0 {
		goto aE
	}
	P = eM
	goto aN
q:
	e8 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[429])))
	ci = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[442])))
	jk = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jj, ci, jk)
	a = m.M
	if aI == 0 {
		goto cu
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if e9 < 1073741824 {
		goto cv
	}
	if c != aI {
		goto N
	}
	p = l
	n = d
	goto c
cr:
	e6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e6 {
		goto q
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e7
	if e7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto q
cs:
	eQ = Fn11645(m, r, ak)
	a = m.M
	if eQ < 0 {
		S = l
		T = r
		U = ak
		V = d
		W = cg
		goto h
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eR {
		goto aP
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eS
	if eS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto aQ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aQ:
	if eQ == 0 {
		goto q
	}
	jb = m.G1
	eV = 467
	bg = m.Env.PyObject_Repr(m, a5)
	a = m.M
	if bg == 0 {
		f = l
		g = b
		h = d
		i = c
		j = e
		k = eV
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[437])))
	jd = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	je = m.G27
	if jd == je {
		al = bg
		goto cw
	}
	eW = Fn11672(m, bg, jc)
	a = m.M
	if eW == 0 {
		f = l
		g = b
		h = d
		i = c
		j = e
		k = eV
		goto a
	}
	al = eW
cw:
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[444])))
	aG = m.Env.PyUnicode_Concat(m, jg, al)
	a = m.M
	if aG == 0 {
		X = l
		Y = d
		Z = 0
		aa = al
		ab = 467
		goto g
	}
	eX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eX {
		goto aR
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eY
	if eY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aR:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	jh = m.G9
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	aH = Fn11494(m, ji, b+100, -2147483647, eZ)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e0 {
		goto aS
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e1
	if e1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aS:
	e2 = 467
	if aH == 0 {
		f = l
		g = b
		h = d
		i = c
		j = e
		k = e2
		goto a
	}
	ch = 0
	Fn11542(m, aH, ch, ch, ch)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e3 {
		f = l
		g = b
		h = d
		i = c
		j = e
		k = e2
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e4
	e5 = 467
	if e4 != 0 {
		f = l
		g = b
		h = d
		i = c
		j = e
		k = e5
		goto a
	}
	bx = l
	by = aH
	bz = d
	bA = e5
	goto m
N:
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[443])))
	aK = Fn11493(m, jq)
	a = m.M
	if aK != 0 {
		goto cx
	}
	f = l
	g = b
	h = d
	i = c
	j = e
	k = 468
	goto a
aT:
	if 1073741823 < ck {
		goto aU
	}
	fc = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fc
	if fc != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	if c == aJ {
		p = l
		n = d
		goto c
	}
	goto N
cu:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto aV
	}
	jl = m.G22
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, fb, jm)
	a = m.M
	if jn != 0 {
		goto cy
	}
	f = l
	g = b
	h = d
	i = c
	j = e
	k = 468
	goto a
cv:
	fa = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fa
	ck = fa
	aJ = aI
	goto aT
aV:
	cj = Fn11510(m, ci)
	a = m.M
	if cj != 0 {
		goto cz
	}
	f = l
	g = b
	h = d
	i = c
	j = e
	k = 468
	goto a
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cz:
	jo = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = jo
	aJ = cj
	goto aT
aU:
	if c == aJ {
		p = l
		n = d
		goto c
	}
	goto N
cx:
	fd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fd {
		goto aW
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fe
	if fe != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aW:
	if c == aK {
		p = l
		n = d
		goto c
	}
	jr = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[441])))
	js = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(js)+76))
	if fg == 0 {
		goto cA
	}
	jt = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, l, ff, c)
	a = m.M
	fh = jt
cB:
	if 0 <= fh {
		p = l
		n = d
		goto c
	}
	f = l
	g = b
	h = d
	i = c
	j = e
	k = 470
	goto a
cA:
	ju = m.Env.PyObject_SetAttr(m, l, ff, c)
	a = m.M
	fh = ju
	goto cB
b1:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto cC
	}
	jD = m.G22
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, fp, jE)
	a = m.M
	if jF == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	fq = Fn11510(m, cl)
	a = m.M
	if fq == 0 {
		goto D
	}
	Q = fq
	goto ax
b2:
	jI = m.Env.PyList_Append(m, d, w)
	a = m.M
	if jI == 0 {
		E = bh
		s = w
		goto H
	}
	goto D
bL:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto aX
	}
	jL = m.G22
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, fx, jM)
	a = m.M
	if jN != 0 {
		goto cD
	}
	f = p
	g = b
	h = n
	i = c
	j = e
	k = 472
	goto a
aX:
	fy = Fn11510(m, cn)
	a = m.M
	if fy != 0 {
		R = fy
		goto aq
	}
	f = p
	g = b
	h = n
	i = c
	j = e
	k = 472
	goto a
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bM:
	fA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fA {
		goto aY
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fB
	if fB != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	if fz == 0 {
		goto cE
	}
	jO = m.G5
	if p == jO {
		goto cF
	}
	jP = m.G1
	fC = 474
	bi = m.Env.PyObject_Repr(m, a5)
	a = m.M
	if bi == 0 {
		f = p
		g = b
		h = n
		i = c
		j = e
		k = fC
		goto a
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[437])))
	jR = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	jS = m.G27
	if jR == jS {
		am = bi
		goto cG
	}
	fD = Fn11672(m, bi, jQ)
	a = m.M
	if fD == 0 {
		f = p
		g = b
		h = n
		i = c
		j = e
		k = fC
		goto a
	}
	am = fD
cG:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[445])))
	aN = m.Env.PyUnicode_Concat(m, jU, am)
	a = m.M
	if aN != 0 {
		goto cH
	}
	gF = p
	gG = am
	gH = n
	gI = 474
	goto ah
cE:
	j2 = m.G5
	if p != j2 {
		o = p
		goto d
	}
	fV = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[429])))
	cp = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[434])))
	j4 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, j3, cp, j4)
	a = m.M
	if aP == 0 {
		goto cI
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fW {
		u = aP
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fW + 1
	u = aP
aZ:
	ka = m.G5
	if e != ka {
		goto cJ
	}
	kb = m.G1
	kc = m.G15
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	m.Env.PyErr_SetString(m, kd, kb+62359)
	a = m.M
	ke = m.G5
	bk = ke
	bl = u
	bm = 0
	bn = n
	bo = 478
	goto o
cF:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
cK:
	jX = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < fO {
		goto a0
	}
	jY = m.G5
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = fP
	if fP != 0 {
		goto a0
	}
	jZ = m.G5
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
a0:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fQ {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fQ + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bj = m.Env.PyObject_VectorcallMethod(m, j1, b+96, int32(-2147483646), int32(0))
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fR {
		goto a1
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fS
	if fS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a1:
	if bj != 0 {
		goto cM
	}
	f = c
	g = b
	h = n
	i = c
	j = e
	k = 476
	goto a
cH:
	fE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fE {
		goto a2
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fF
	if fF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a2:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	jV = m.G9
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	aO = Fn11494(m, jW, b+100, -2147483647, fG)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fH {
		goto a3
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fI
	if fI != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a3:
	fJ = 474
	if aO == 0 {
		f = p
		g = b
		h = n
		i = c
		j = e
		k = fJ
		goto a
	}
	co = 0
	Fn11542(m, aO, co, co, co)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fK {
		f = p
		g = b
		h = n
		i = c
		j = e
		k = fJ
		goto a
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fL
	fM = 474
	if fL == 0 {
		bx = p
		by = aO
		bz = n
		bA = fM
		goto m
	}
	f = p
	g = b
	h = n
	i = c
	j = e
	k = fM
	goto a
cM:
	fT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fT {
		o = c
		goto d
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fU
	if fU == 0 {
		gg = c
		gh = bj
		goto am
	}
	o = c
	goto d
cI:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto a4
	}
	j5 = m.G22
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.G5
	j8 = m.Env.PyErr_GivenExceptionMatches(m, fX, j6)
	a = m.M
	if j8 != 0 {
		goto cN
	}
	f = j7
	g = b
	h = n
	i = c
	j = e
	k = 478
	goto a
a4:
	j9 = m.G5
	fY = Fn11510(m, cp)
	a = m.M
	if fY != 0 {
		u = fY
		goto aZ
	}
	f = j9
	g = b
	h = n
	i = c
	j = e
	k = 478
	goto a
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
cJ:
	kf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kg = m.G16
	if kf != kg {
		goto cO
	}
	kh = m.G5
	fZ = m.Env.PyDict_Copy(m, e)
	a = m.M
	if fZ != 0 {
		aQ = fZ
		goto an
	}
	bk = kh
	bl = u
	bm = 0
	bn = n
	bo = 478
	goto o
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cq
	ki = m.G16
	f0 = Fn11494(m, ki, b+100, -2147483647, cq)
	a = m.M
	kj = m.G5
	if f0 != 0 {
		aQ = f0
		goto an
	}
	bk = kj
	bl = u
	bm = cq
	bn = n
	bo = 478
	goto o
bI:
	cr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < f1 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = f1 + 1
cP:
	f2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < f2 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = f2 + 1
cQ:
	f3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f3 {
		goto a5
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f4
	if f4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a5:
	f5 = b + 96
	aR = cr
	an = cs
	f6 = 2
	goto bJ
bK:
	kn = m.G5
	gd = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < gd {
		o = bp
		goto d
	}
	ge = m.G5
	gf = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = gf
	if gf != 0 {
		o = bp
		goto d
	}
	gg = bp
	gh = ge
	goto am
bD:
	kr = m.Env.PyObject_GetAttr(m, o, gi)
	a = m.M
	ao = kr
	goto bE
bF:
	kt = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[441])))
	ku = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if gs == 0 {
		goto cR
	}
	kv = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, o, gr)
	a = m.M
	ct = kv
cS:
	if ct == 0 {
		f = o
		g = b
		h = n
		i = c
		j = e
		k = gk
		goto a
	}
	L = ct
	goto aj
cR:
	kw = m.Env.PyObject_GetAttr(m, o, gr)
	a = m.M
	ct = kw
	goto cS
bH:
	gz = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gz {
		goto a6
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gA
	if gA != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a6:
	br = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if br == 0 {
		f = o
		g = b
		h = n
		i = L
		j = e
		k = 481
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gB {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gB + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = o
	gC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gC {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gC + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(br)+20)) = L
	aW = o
	H = b
	aX = br
	aY = n
	bB = L
	aZ = e
	goto bf
}
