//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p52"
	"unsafe"
)

func Fn2835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ha, b, aK, hb, cr, bo, bp, cs, bq, ct, br, cu, bs, cv, bt, cw int32
	var bu, cx, hc, hd, cy, aL, cz, L, he, bv, hf, bw, hg, bx, hh, by int32
	var hi, aM, cA, bz, bA, cB, bB, cC, bC, cD, bD, cE, bE, cF, aN, cG int32
	var ar, hj, cH, cI, hk, hl, hm, w, hn, cJ, cK, bF, j, bG, cL, ho int32
	var bH, hp, as, cM, cN, hq, hr, hs, aO, bI, bJ, A, ht, hu, aP, aQ int32
	var cO, cP, cQ, cR, cS, ad, at, cT, cU, d, cV, cW, bK, cX, cY, cZ int32
	var c0, hv, bL, hw, au, c1, c2, hx, hy, hz, c3, x, hA, c4, hB, c5 int32
	var hC, hD, N, bM, c6, c7, c8, c9, da, hE, B, db, hF, hG, bN, dc int32
	var dd, de, df, dg, dh, di, dj, hH, O, dk, hI, hJ, bO, dl, dm, dn int32
	var do, dp, c, dq, dr, hK, bP, hL, av, ds, dt, hM, hN, hO, du, bQ int32
	var C, hP, dv, hQ, dw, hR, hS, ae, hT, hU, aR, bR, dx, dy, dz, dA int32
	var aw, af, dB, dC, ax, dD, dE, dF, dG, dH, dI, dJ, bS, dK, dL, dM int32
	var hV, dN, hW, dO, hX, hY, o, n, dP, hZ, h0, ag, dQ, bT, dR, dS int32
	var dT, aS, h1, dU, dV, P, h2, dW, dX, h3, h4, dY, i, dZ, h5, d0 int32
	var d1, Q, bU, d2, d3, bV, h6, D, bW, h7, aT, bX, d4, d5, d6, d7 int32
	var d8, ay, d9, ea, eb, aU, aV, ec, ed, ee, ef, eg, eh, bY, ei, ej int32
	var ek, aW, h8, bZ, R, h9, el, b0, em, b1, en, ia, S, r, s, eo int32
	var ib, ep, ic, eq, id, ie, y, T, er, ig, ih, ii, E, es, ij, ik int32
	var ah, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, il, eJ, im, eK, in, aX, eL, eM, U, aY, eN, eO, F, az, aZ int32
	var eP, eQ, eR, eS, eT, b2, b3, b4, ai, io, eU, ip, iq, ir, eV, is int32
	var it, iu, iv, p, eW, eX, eY, eZ, iw, ix, iy, iz, iA, b5, e0, e1 int32
	var iB, b6, e2, a0, e3, e4, e5, e6, aA, e7, e8, iC, iD, e9, iE, iF int32
	var iG, iH, aj, fa, fb, fc, fd, iI, iJ, b7, fe, ff, fg, k, fh, b8 int32
	var iK, iL, t, fi, fj, fk, fl, iM, iN, iO, iP, fm, fn, fo, fp, fq int32
	var b9, fr, iQ, iR, z, ca, fs, iS, iT, iU, iV, iW, ak, aB, ft, fu int32
	var cb, cc, fv, fw, V, aC, a1, a2, cd, fx, fy, fz, fA, fB, q, fC int32
	var fD, iX, ce, iY, aD, fE, fF, iZ, i0, i1, fG, cf, W, i2, fH, i3 int32
	var fI, i4, i5, l, fJ, fK, fL, fM, i6, i7, i8, fN, i9, cg, ja, aE int32
	var fO, fP, jb, jc, jd, fQ, u, je, fR, jf, fS, jg, jh, al, fT, ji int32
	var jj, ch, ci, fU, fV, fW, fX, aF, am, fY, fZ, cj, f0, f1, f2, f3 int32
	var f4, f5, jk, jl, a3, ck, f6, f7, f8, f9, ga, an, gb, gc, jm, X int32
	var gd, jn, jo, cl, ge, gf, gg, gh, gi, gj, aG, gk, cm, cn, co, cp int32
	var gl, gm, G, H, I, J, K, gn, gp, a4, a5, a6, a7, e, f, g int32
	var h, Y, Z, aa, ab, ac, a8, gq, gr, gs, gt, gu, aH, gv, a9, gw int32
	var gx, ba, gy, gz, gA, gB, gC, ao, ap, aq, v, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, bb, gL, gM, bc, gN, gO, bd, gP, gQ, be, gR, gS, bf int32
	var gT, gU, bg, gV, gW, aI, bh, jp, jq, jr, bi, gX, gY, bj, gZ, g0 int32
	var bk, g1, g2, bl, g3, g4, bm, g5, g6, bn, g7, g8, g9, aJ int32
	var cq, js, jt, ju int64
	_, _, _, _, _ = hj, hm, iU, i8, jr
	ha = m.G0
	b = ha - 176
	m.G0 = b
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cq
	aK = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hb
	js = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ju
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto V
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto j
	}
	if bo == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto a4
	default:
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 70670
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 21106
	hj = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto a6
	}
	cH = ar + 4536
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 5 {
		goto a8
	}
	cI = 6
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	hk = m.G13
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, ar+104387, b)
	a = m.M
f:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bj == 0 {
		goto k
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gZ {
		goto k
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g0
	if g0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
k:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bk == 0 {
		goto l
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g1 {
		goto l
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g2
	if g2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
l:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bl == 0 {
		goto m
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < g3 {
		goto m
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g4
	if g4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bm == 0 {
		goto n
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g5 {
		goto n
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g6
	if g6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
n:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bn == 0 {
		goto o
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g7 {
		goto o
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g8
	if g8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
o:
	g9 = m.G1
	Fn2460(m, g9+70619, 1756, g9+2690)
	a = m.M
	aJ = 0
g:
	m.G0 = b + 176
	return aJ
j:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bi == 0 {
		goto f
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gX {
		goto f
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gY
	if gY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 5
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh + 70670
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh + 21106
	jp = m.G13
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, bh+104387, b+64)
	a = m.M
	goto j
b:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	cL = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[4])))
	bH = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[5])))
	hp = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bH, hp)
	a = m.M
	if as == bG {
		goto ba
	}
	cM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cM {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cM + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = as
	A = as
bc:
	ht = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hu = m.G22
	if ht == hu {
		goto bd
	}
	cS = b + 100
	ad = 0
	at = A
	cT = -2147483648
be:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	d = Fn2447(m, at, cS, cT)
	a = m.M
	if ad == cU {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		goto ac
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if d != 0 {
		goto bf
	}
	cZ = 0
	e = cZ
	f = bK
	g = cZ
	h = 1776
a:
	Y = e
	Z = f
	aa = 0
	ab = g
	ac = h
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a8 == 0 {
		goto q
	}
	gq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gq {
		goto q
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gr
	if gr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
q:
	gs = ab
	gt = Y
	gu = Z
	aH = aa
	gv = ac
bg:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a9 == 0 {
		goto r
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gw {
		goto r
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gx
	if gx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gy {
		goto s
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gz
	if gz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	if aH == 0 {
		goto t
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gA {
		goto t
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gB
	if gB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	gC = m.G1
	Fn2460(m, gC+70619, gv, gC+2690)
	a = m.M
	ao = gs
	ap = gt
	aq = gu
	v = 0
ad:
	if ap == 0 {
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gD {
		goto u
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gE
	if gE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if aq == 0 {
		goto v
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gF {
		goto v
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gG
	if gG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
v:
	if ao == 0 {
		goto w
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gH {
		goto w
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gI
	if gI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gJ {
		goto x
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gK
	if gK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == 0 {
		goto y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gL {
		goto y
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gM
	if gM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bc == 0 {
		goto z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gN {
		goto z
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gO
	if gO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
z:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bd == 0 {
		goto A
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gP {
		goto A
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gQ
	if gQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if be == 0 {
		goto B
	}
	gR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gR {
		goto B
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gS
	if gS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
B:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf == 0 {
		goto C
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gT {
		goto C
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gU
	if gU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
C:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bg == 0 {
		aJ = v
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gV {
		aJ = v
		goto g
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gW
	if gW != 0 {
		aJ = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aJ = v
	goto g
V:
	switch l2 + -5 {
	case 0:
		bz = 0
		goto ae
	case 1:
		goto bh
	default:
		goto a5
	}
W:
	hc = m.G1
	hd = Fn2662(m, l3, l1+l2<<2, b+96, b+128, l2, bo, hc+70670)
	a = m.M
	if hd < 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cy != 0 {
		L = cy
		goto bi
	}
	aL = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cz + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	L = aL
bi:
	if 4 < uint32(l2) {
		w = L
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if he != 0 {
		goto bk
	}
	aI = l2
	goto d
X:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cx {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cx + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	goto W
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cw + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	goto X
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cv {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cv + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	goto Y
aa:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cu {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cu + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = br
	goto Z
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ct {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ct + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	goto aa
a4:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cs {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cs + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bp
	goto ab
bk:
	bv = l2 + 1
	if bv == 5 {
		w = L
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b+128+bv<<2)))
	if hf == 0 {
		aI = bv
		goto d
	}
	bw = l2 + 2
	if bw == 5 {
		w = L
		goto b
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b+128+bw<<2)))
	if hg == 0 {
		aI = bw
		goto d
	}
	bx = l2 + 3
	if bx == 5 {
		w = L
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b+128+bx<<2)))
	if hh == 0 {
		aI = bx
		goto d
	}
	by = l2 + 4
	if by == 5 {
		w = L
		goto b
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b+128+by<<2)))
	if hi == 0 {
		aI = by
		goto d
	}
	w = L
	goto b
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cB {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cB + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cC + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cD {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cD + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cF {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cF + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	if bz != 0 {
		w = bz
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cG {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cG + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN
	w = aN
	goto b
bh:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cA {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cA + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	bz = aM
	goto ae
a6:
	cH = ar + 5039
	goto a7
a8:
	cI = 5
	goto a9
ba:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto af
	}
	hq = m.G17
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, cN, hr)
	a = m.M
	if hs != 0 {
		goto by
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aO
	e = aO
	f = aO
	g = aO
	h = 1776
	goto a
af:
	bI = Fn2463(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bI
	if bI != 0 {
		A = bI
		goto bc
	}
	bJ = 0
	e = bJ
	f = bJ
	g = bJ
	h = 1776
	goto a
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bd:
	aP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cO {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cO + 1
bz:
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cP + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cQ {
		goto ag
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cR
	if cR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	cS = b + 96
	ad = aP
	at = aQ
	cT = 1
	goto be
bf:
	c0 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[4])))
	bL = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[6])))
	hw = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hv, bL, hw)
	a = m.M
	if au == 0 {
		goto bB
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		x = au
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c1 + 1
	x = au
ah:
	hA = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[7])))
	hB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if c5 == 0 {
		goto bC
	}
	hC = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, x, c4)
	a = m.M
	N = hC
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	if N != 0 {
		goto bE
	}
	bM = 0
	G = bM
	H = bM
	I = bM
	J = x
	K = 1778
e:
	gn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gn {
		a4 = G
		a5 = H
		a6 = I
		a7 = K
		goto D
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gp
	if gp != 0 {
		a4 = G
		a5 = H
		a6 = I
		a7 = K
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	a4 = G
	a5 = H
	a6 = I
	a7 = K
D:
	Y = d
	Z = a5
	aa = a6
	ab = a4
	ac = a7
	goto c
ai:
	e = d
	f = bK
	g = 0
	h = 1778
	goto a
bB:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bF
	}
	hx = m.G17
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, c2, hy)
	a = m.M
	if hz == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	c3 = Fn2463(m, bL)
	a = m.M
	if c3 == 0 {
		goto ai
	}
	x = c3
	goto ah
bC:
	hD = m.Env.PyObject_GetAttr(m, x, c4)
	a = m.M
	N = hD
	goto bD
aj:
	Y = d
	Z = c
	aa = 0
	ab = q
	ac = 1797
	goto c
bE:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ak
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	c8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c8 {
		goto al
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c9
	if c9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if w != N {
		goto bG
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = da + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	hE = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	if B == 0 {
		dh = d
		goto bI
	}
	db = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < db {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = db + 1
bJ:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[9])))
	bN = m.Env.PyObject_VectorcallMethod(m, hG, b+96, int32(-2147483646), B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		goto am
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	de = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < de {
		goto an
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = df
	if df != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
	if bN != 0 {
		c = bN
		goto ao
	}
	dh = dg
bI:
	di = 0
	cm = di
	cn = di
	co = dh
	cp = 1779
bK:
	gl = 0
	if co != 0 {
		G = cm
		H = cn
		I = gl
		J = co
		K = cp
		goto e
	}
	a4 = cm
	a5 = cn
	a6 = gl
	a7 = cp
	goto D
ap:
	G = q
	H = c
	I = 0
	J = l
	K = 1801
	goto e
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gm {
		ao = q
		ap = d
		aq = c
		v = aG
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gm + 1
	ao = q
	ap = d
	aq = c
	v = aG
	goto ad
ao:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dq
	dr = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[4])))
	bP = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[10])))
	hL = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hK, bP, hL)
	a = m.M
	if av == dq {
		goto bM
	}
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ds + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	C = av
bO:
	hP = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[11])))
	hQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if dw == 0 {
		goto bP
	}
	hR = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, j, dv)
	a = m.M
	ae = hR
bQ:
	if ae != 0 {
		goto bR
	}
	e = d
	f = c
	g = 0
	h = 1782
	goto a
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dj + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	hH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[8])))
	if O == 0 {
		goto bT
	}
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dk {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dk + 1
bU:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[12])))
	bO = m.Env.PyObject_VectorcallMethod(m, hJ, b+96, int32(-2147483645), O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	if bO != 0 {
		c = bO
		goto ao
	}
bT:
	dp = 0
	e = d
	f = dp
	g = dp
	h = 1781
	goto a
bV:
	dK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dK {
		goto as
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dL
	if dL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
as:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dM
	hV = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[13])))
	hW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if dO == dM {
		goto bW
	}
	hX = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, j, dN)
	a = m.M
	o = hX
bX:
	n = 1784
	if o != 0 {
		goto bY
	}
	e = d
	f = c
	g = 0
	h = n
	goto a
E:
	gs = 0
	gt = d
	gu = c
	aH = bS
	gv = 1782
	goto bg
bM:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto at
	}
	hM = m.G17
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_GivenExceptionMatches(m, dt, hN)
	a = m.M
	if hO != 0 {
		goto bZ
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = du
	bS = du
	goto E
at:
	bQ = Fn2463(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	if bQ != 0 {
		C = bQ
		goto bO
	}
	bS = 0
	goto E
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bP:
	hS = m.Env.PyObject_GetAttr(m, j, dv)
	a = m.M
	ae = hS
	goto bQ
bR:
	hT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hU = m.G22
	if hT == hU {
		goto b0
	}
	aw = C
	af = 0
	dB = b + 96 | 4
	dC = -2147483645
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	ax = Fn2447(m, aw, dB, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ax
	if af == 0 {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		goto au
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dG
	if dG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
au:
	dH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dH {
		goto av
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dI
	if dI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dJ
	if ax != 0 {
		goto bV
	}
	bS = dJ
	goto E
b0:
	aR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dx {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dx + 1
b2:
	dy = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dy {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dy + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto aw
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aw:
	aw = aR
	af = bR
	dB = b + 96
	dC = 4
	goto b1
bW:
	hY = m.Env.PyObject_GetAttr(m, j, dN)
	a = m.M
	o = hY
	goto bX
bY:
	dP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dP {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dP + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	ag = m.Env.PyObject_VectorcallMethod(m, h0, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ag
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if dQ < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
G:
	aS = 0
	if ag == aS {
		e = d
		f = c
		g = aS
		h = n
		goto a
	}
	h1 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[15])))
	P = m.Env.X_PyType_Lookup(m, dU, dV)
	a = m.M
	if P == 0 {
		goto b6
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(h2)+136))
	if dW != 0 {
		goto b7
	}
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dX {
		i = P
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dX + 1
	i = P
ax:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dZ
	h5 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[16])))
	Q = m.Env.X_PyType_Lookup(m, d0, d1)
	a = m.M
	if Q == dZ {
		goto b8
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bU)+136))
	if d2 != 0 {
		goto b9
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d3 {
		D = Q
		bW = bU
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3 + 1
	D = Q
	bW = bU
ay:
	h7 = m.G22
	if bW == h7 {
		goto ca
	}
	d8 = 0
	ay = D
	d9 = b + 100
	ea = -2147483648
cb:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d8
	aU = Fn2447(m, ay, d9, ea)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aV == eb {
		goto H
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ec {
		goto H
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ed
	if ed != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ee {
		goto az
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ef
	if ef != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	if aU == 0 {
		goto I
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eg {
		goto aA
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eh
	if eh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ei = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ei {
		goto aB
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ej
	if ej != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aB:
	ek = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(aW)+92))
	bZ = h8
cc:
	R = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if R == 0 {
		goto cd
	}
	h9 = m.G5
	if R != h9 {
		goto ce
	}
cd:
	el = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if el != 0 {
		bZ = el
		goto cc
	}
	b0 = 0
	S = b0
	r = b0
	s = b0
cf:
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eo {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eo + 1
cg:
	ib = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[17])))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if eq == 0 {
		goto ch
	}
	id = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	y = id
ci:
	if y != 0 {
		goto cj
	}
	U = 1786
J:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aY == 0 {
		F = j
		az = U
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eN {
		F = j
		az = U
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eO
	if eO != 0 {
		F = j
		az = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	F = j
	az = U
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aZ == 0 {
		goto K
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eP {
		goto K
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eQ
	if eQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
K:
	if F == 0 {
		goto L
	}
	eR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eR {
		goto L
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eS
	if eS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	eT = m.G1
	Fn2460(m, eT+70619, az, eT+2690)
	a = m.M
	Fn2770(m, aW, b+168, b+164, b+172)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	ai = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if ai == 0 {
		goto M
	}
	io = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(io)+64))
	if eU != 0 {
		goto ck
	}
	ip = m.Env.PyObject_Call(m, i, ai, int32(0))
	a = m.M
	p = ip
aC:
	eW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eW {
		goto aD
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eX
	if eX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	eY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eY {
		goto aE
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eZ
	if eZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aE:
	if p == 0 {
		goto M
	}
	iw = m.G12
	if p == iw {
		goto aF
	}
	ix = m.G11
	if p == ix {
		goto aF
	}
	iy = m.G5
	if p != iy {
		goto cl
	}
aF:
	iz = m.G12
	b5 = base.B2i32(p == iz)
cm:
	e0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e0 {
		goto aG
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e1
	if e1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aG:
	if b5 < 0 {
		goto M
	}
	if b5 != 0 {
		goto cn
	}
	iB = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2485(m, iB, b2, b3, b4)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
M:
	e2 = *(*int32)(unsafe.Add(a, uint32(aW)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = S
	if a0 == 0 {
		goto N
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e3 {
		goto N
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e4
	if e4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
N:
	if r == 0 {
		goto O
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e5 {
		goto O
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e6
	if e6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	aA = 0
	if s == aA {
		e = d
		f = c
		g = aA
		h = n
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e7 {
		e = d
		f = c
		g = aA
		h = n
		goto a
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		e = d
		f = c
		g = aA
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = d
	f = c
	g = aA
	h = n
	goto a
b5:
	bT = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT == 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dS = bT
cp:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dT
	if dT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto G
co:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dR {
		goto G
	}
	dS = dR
	goto cp
b7:
	dY = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, P, ag, dU)
	a = m.M
	if dY == 0 {
		e = d
		f = c
		g = aS
		h = n
		goto a
	}
	i = dY
	goto ax
b6:
	h3 = m.G4
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	m.Env.PyErr_SetObject(m, h4, dV)
	a = m.M
	e = d
	f = c
	g = aS
	h = n
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fh + 1
cq:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	t = m.Env.PyObject_VectorcallMethod(m, iL, b+96, int32(-2147483647), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fi {
		goto aH
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fj
	if fj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fk
	fl = 1794
	if t == fk {
		Y = d
		Z = c
		aa = b8
		ab = k
		ac = fl
		goto c
	}
	iM = m.G12
	if t == iM {
		goto aI
	}
	iN = m.G11
	if t == iN {
		goto aI
	}
	iO = m.G5
	if t != iO {
		goto cr
	}
aI:
	iP = m.G12
	fo = base.B2i32(t == iP)
cs:
	fp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fp {
		goto aJ
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fq
	if fq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aJ:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	if fo == b9 {
		goto ct
	}
	q = k
cu:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	fD = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[4])))
	ce = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[19])))
	iY = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, iX, ce, iY)
	a = m.M
	if aD == fC {
		goto cv
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fE {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fE + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aD
	W = aD
cx:
	i2 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[20])))
	i3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if fI == 0 {
		goto cy
	}
	i4 = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, W, fH)
	a = m.M
	l = i4
cz:
	if l == 0 {
		goto aj
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fJ {
		goto aK
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fK
	if fK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aK:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fL
	if q != 0 {
		goto cA
	}
	fM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fM + 70777
	i6 = m.G35
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, fM+5851, b+48)
	a = m.M
	G = 0
	H = c
	I = fL
	J = l
	K = 1799
	goto e
cn:
	Fn2410(m, b2)
	a = m.M
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fg
	Fn2410(m, b3)
	a = m.M
	Fn2410(m, b4)
	a = m.M
	Fn2774(m, aW, r, S, s)
	a = m.M
	k = fg
	goto i
I:
	b7 = 0
	fe = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fe {
		e = d
		f = c
		g = b7
		h = n
		goto a
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ff
	if ff != 0 {
		e = d
		f = c
		g = b7
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = d
	f = c
	g = b7
	h = n
	goto a
b8:
	iI = m.G4
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.Env.PyErr_SetObject(m, iJ, d1)
	a = m.M
	goto I
b9:
	bV = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, Q, ag, d0)
	a = m.M
	if bV == 0 {
		goto I
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	D = bV
	bW = h6
	goto ay
ca:
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	bX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d4 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d4 + 1
cB:
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d5 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d5 + 1
cC:
	d6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d6 {
		goto aL
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d7
	if d7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aL:
	d8 = aT
	ay = bX
	d9 = b + 96
	ea = 1
	goto cb
ce:
	em = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < em {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = em + 1
cD:
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	en = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < en {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = en + 1
cE:
	ia = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	S = R
	r = b1
	s = ia
	goto cf
ch:
	ie = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	y = ie
	goto ci
P:
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		goto aM
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fb
	if fb != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aM:
	if aj == 0 {
		e = d
		f = c
		g = ah
		h = n
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fc {
		k = ah
		goto i
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fd
	if fd != 0 {
		k = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	k = ah
	goto i
cF:
	iC = m.G1
	iD = m.Env.Py_EnterRecursiveCall(m, iC+8445)
	a = m.M
	if iD != 0 {
		goto aN
	}
	e9 = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, i, eJ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e9 != 0 {
		aj = e9
		goto P
	}
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE != 0 {
		goto aN
	}
	iF = m.G1
	iG = m.G18
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	m.Env.PyErr_SetString(m, iH, iF+40250)
	a = m.M
aN:
	aj = 0
	goto P
cj:
	T = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	if T != 0 {
		goto cG
	}
	aX = 1787
cH:
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		U = aX
		goto J
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		U = aX
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	U = aX
	goto J
cG:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = er + 1
cI:
	ig = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(ig))) = c
	ih = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	ii = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = E
	if E == 0 {
		goto cJ
	}
	es = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < es {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = es + 1
cK:
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[22])))
	ah = m.Env.PyObject_VectorcallMethod(m, ik, b+96, int32(-2147483645), E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ah
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto aO
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ev {
		goto aP
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ew
	if ew != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	ex = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ex {
		goto aQ
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ey
	if ey != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eA {
		goto aR
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eB
	if eB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if ah != 0 {
		goto cL
	}
	F = ez
	az = 1785
	goto h
cJ:
	aX = 1785
	goto cH
cL:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eC
	if r == eC {
		goto Q
	}
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eD {
		goto Q
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eE
	if eE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if S == 0 {
		goto R
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto R
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	if s == 0 {
		goto S
	}
	eH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eH {
		goto S
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eI
	if eI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	il = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[23])))
	im = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(im)+64))
	if eK != 0 {
		goto cF
	}
	in = m.Env.PyObject_Call(m, i, eJ, int32(0))
	a = m.M
	aj = in
	goto P
ck:
	iq = m.G1
	ir = m.Env.Py_EnterRecursiveCall(m, iq+8445)
	a = m.M
	if ir != 0 {
		goto aS
	}
	eV = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, i, ai, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eV != 0 {
		p = eV
		goto aC
	}
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is != 0 {
		goto aS
	}
	it = m.G1
	iu = m.G18
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	m.Env.PyErr_SetString(m, iv, it+40250)
	a = m.M
aS:
	p = 0
	goto aC
cl:
	iA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	b5 = iA
	goto cm
cr:
	fm = 0
	fn = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fn < fm {
		Y = d
		Z = c
		aa = fm
		ab = k
		ac = fl
		goto c
	}
	fo = fn
	goto cs
ct:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fr
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[24])))
	z = Fn2441(m, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	ca = 1795
	if z == fr {
		Y = d
		Z = c
		aa = b9
		ab = k
		ac = ca
		goto c
	}
	if k == 0 {
		fs = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fs + 70777
		iS = m.G35
		iT = *(*int32)(unsafe.Add(a, uint32(iS)))
		iU = m.Env.PyErr_Format(m, iT, fs+5851, b+32)
		a = m.M
		e = d
		f = c
		g = 0
		h = ca
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iW = m.G22
	if iV == iW {
		goto cM
	}
	V = z
	aC = 0
	a1 = -2147483646
	a2 = ek
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	cd = Fn2447(m, V, a2, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cd
	Fn2410(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fx {
		goto aT
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fy
	if fy != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fz
	if cd == fz {
		e = d
		f = c
		g = k
		h = ca
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fA {
		goto aU
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fB
	if fB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	q = cd
	goto cu
cM:
	ak = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ft {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ft + 1
cN:
	fu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fu {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fu + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	cb = 3
	cc = b + 96
	fv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fv {
		V = ak
		aC = aB
		a1 = cb
		a2 = cc
		goto T
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fw
	if fw != 0 {
		V = ak
		aC = aB
		a1 = cb
		a2 = cc
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	V = ak
	aC = aB
	a1 = cb
	a2 = cc
	goto T
cv:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto aV
	}
	iZ = m.G17
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, fF, i0)
	a = m.M
	if i1 != 0 {
		goto cP
	}
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fG
	Y = d
	Z = c
	aa = fG
	ab = q
	ac = 1797
	goto c
aV:
	cf = Fn2463(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf
	if cf == 0 {
		goto aj
	}
	W = cf
	goto cx
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cy:
	i5 = m.Env.PyObject_GetAttr(m, W, fH)
	a = m.M
	l = i5
	goto cz
cA:
	fN = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[4])))
	cg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[25])))
	ja = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, i9, cg, ja)
	a = m.M
	if aE == 0 {
		goto cQ
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fO {
		u = aE
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fO + 1
	u = aE
aW:
	je = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[26])))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if fS == 0 {
		goto cR
	}
	jg = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, c, fR)
	a = m.M
	al = jg
cS:
	fT = 1801
	if al == 0 {
		G = q
		H = c
		I = u
		J = l
		K = fT
		goto e
	}
	ji = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jj = m.G22
	if ji == jj {
		goto cT
	}
	aF = u
	am = 0
	fY = -2147483647
	fZ = ek
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	cj = Fn2447(m, aF, fZ, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cj
	if am == 0 {
		goto U
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f0 {
		goto U
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f1
	if f1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	f2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f2 {
		goto aX
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f3
	if f3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	f4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f4 {
		goto aY
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f5
	if f5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aY:
	if cj != 0 {
		goto cV
	}
	G = q
	H = c
	I = 0
	J = l
	K = fT
	goto e
cQ:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto cW
	}
	jb = m.G17
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, fP, jc)
	a = m.M
	if jd == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	fQ = Fn2463(m, cg)
	a = m.M
	if fQ == 0 {
		goto ap
	}
	u = fQ
	goto aW
cR:
	jh = m.Env.PyObject_GetAttr(m, c, fR)
	a = m.M
	al = jh
	goto cS
cT:
	ch = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fU {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fU + 1
cX:
	fV = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fV {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fV + 1
cY:
	fW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fW {
		goto aZ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fX
	if fX != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aZ:
	aF = ch
	am = ci
	fY = 2
	fZ = b + 96
	goto cU
cV:
	jk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jl = m.G22
	if jk == jl {
		goto cZ
	}
	ga = 0
	an = l
	gb = -2147483648
	gc = b + 96 | 4
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hn
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ga
	jm = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[27])))
	if X == 0 {
		gk = an
		goto c1
	}
	gd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gd {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gd + 1
c2:
	jn = m.Env.PyObject_Vectorcall(m, an, gc, gb, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2410(m, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ge = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ge {
		goto a0
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gf
	if gf != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto a1
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a1:
	gi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gi {
		goto a2
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gj
	if gj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a2:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aG != 0 {
		goto bL
	}
	gk = 0
c1:
	cm = q
	cn = c
	co = gk
	cp = 1797
	goto bK
cZ:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a3
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f6 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f6 + 1
c3:
	f7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < f7 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = f7 + 1
c4:
	f8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f8 {
		goto a3
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f9
	if f9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	ga = a3
	an = ck
	gb = 1
	gc = b + 96
	goto c0
}
func Fn5039(m *base.Module) int32 {
	a := m.M
	var ba, b, af, c, z, bb, bc, bd, be, bf, bg, ag, S, bh, bi, bj int32
	var bk, ah, T, bl, bm, bn, bo, ai, x, bp, bq, br, bs, bt, bu, bv int32
	var aj, e, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, ak, H, cd int32
	var ce, cf, cg, ch, al, r, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, am, l, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, an, p, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, ao, o, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, ap, s, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, aq, t, dq, dr, ds, dt, du, dv, dw, dx, dy, ar int32
	var U, dz, dA, dB, dC, as, V, dD, dE, dF, dG, at, A, dH, dI, dJ int32
	var dK, dL, dM, au, I, dN, dO, dP, dQ, dR, av, B, dS, dT, dU, dV int32
	var dW, dX, aw, W, dY, dZ, d0, d1, ax, X, d2, d3, d4, d5, ay, u int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, az, J, ef, eg, eh, ei, ej int32
	var aA, C, ek, el, em, en, eo, ep, aB, f, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, aC int32
	var g, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, aD, h, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, aE, i, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, aF, j, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, aG, k, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int32
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, aH int32
	var d, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, aI, iF, iG, iH, aJ int32
	var D, iI, iJ, iK, iL, iM, iN, aK, K, iO, iP, iQ, iR, iS, aL, w int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, aM, L, i1, i2, i3, i4, i5, aN int32
	var E, i6, i7, i8, i9, ja, jb, aO, N, jc, jd, je, jf, jg, aP, F int32
	var jh, ji, jj, jk, jl, jm, aQ, O, jn, jo, jp, jq, jr, aR, P, js int32
	var jt, ju, jv, jw, aS, Q, jx, jy, jz, jA, jB, aT, Y, jC, jD, jE int32
	var jF, aU, G, jG, jH, jI, jJ, jK, jL, aV, Z, jM, jN, jO, jP, aW int32
	var aa, jQ, jR, jS, jT, aX, y, jU, jV, jW, jX, jY, jZ, j0, aY, v int32
	var j1, j2, j3, j4, j5, j6, j7, j8, j9, aZ, R, ka, kb, kc, kd, ke int32
	var a0, ab, kf, kg, kh, ki, a1, q, kj, kk, kl, km, kn, ko, kp, kq int32
	var kr, ks, kt, ku, kv, kw, a2, n, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, kH, kI, a3, kJ, kK, kL, a4, a5, a6, ad, a7, ae, a8, a9 int32
	var ac int32
	var kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int64
	var k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int64
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx int64
	var ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI int64
	ba = m.G0
	b = ba - 592
	m.G0 = b
	af = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ac = af
		goto b
	}
	z = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bd
	kM = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kM
	be = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	ag = Fn5079(m, b+392, b+400, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35]))) = ag
	if ag == 0 {
		goto a
	}
	S = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bh
	kN = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kN
	bi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[32])))
	bj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[38])))
	bk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[39])))
	ah = Fn5079(m, b+384, b+400, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[40]))) = ah
	if ah == 0 {
		goto a
	}
	T = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bl
	kO = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kO
	bm = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[32])))
	bn = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[33])))
	bo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[34])))
	ai = Fn5079(m, b+376, b+400, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[42]))) = ai
	if ai == 0 {
		goto a
	}
	x = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = bs
	kP = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kP
	bt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[48])))
	bv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	aj = Fn5079(m, b+368, b+400, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50]))) = aj
	if aj == 0 {
		goto a
	}
	e = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bH
	kQ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kQ
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bN
	kR = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kR
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	kS = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kS
	ak = Fn5079(m, b+360, b+400, cc, cb, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))) = ak
	if ak == 0 {
		goto a
	}
	H = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ce
	kT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kT
	cf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[32])))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[97])))
	al = Fn5079(m, b+352, b+400, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cq
	kU = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kU
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	am = Fn5079(m, b+344, b+400, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110]))) = am
	if am == 0 {
		goto a
	}
	l = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	kV = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kV
	an = Fn5079(m, b+336, b+400, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117]))) = an
	if an == 0 {
		goto a
	}
	p = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cY
	kW = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kW
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	ao = Fn5079(m, b+328, b+400, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130]))) = ao
	if ao == 0 {
		goto a
	}
	o = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = da
	db = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dd
	kX = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kX
	de = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	df = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	dg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	ap = Fn5079(m, b+320, b+400, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140]))) = ap
	if ap == 0 {
		goto a
	}
	s = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dm
	kY = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kY
	dn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	do = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
	dp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	aq = Fn5079(m, b+312, b+400, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146]))) = aq
	if aq == 0 {
		goto a
	}
	t = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dv
	kZ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kZ
	dw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	dx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[150])))
	dy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	ar = Fn5079(m, b+304, b+400, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[152]))) = ar
	if ar == 0 {
		goto a
	}
	U = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dz
	k0 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k0
	dA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[32])))
	dB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[154])))
	dC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[155])))
	as = Fn5079(m, b+296, b+400, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[156]))) = as
	if as == 0 {
		goto a
	}
	V = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dD
	k1 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k1
	dE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[32])))
	dF = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[158])))
	dG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[159])))
	at = Fn5079(m, b+288, b+400, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[160]))) = at
	if at == 0 {
		goto a
	}
	A = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dJ
	k2 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k2
	dK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[32])))
	dL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	dM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[165])))
	au = Fn5079(m, b+280, b+400, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166]))) = au
	if au == 0 {
		goto a
	}
	I = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dO
	k3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k3
	dP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[32])))
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[164])))
	dR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[168])))
	av = Fn5079(m, b+272, b+400, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[169]))) = av
	if av == 0 {
		goto a
	}
	B = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dU
	k4 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k4
	dV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	dW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[164])))
	dX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[171])))
	aw = Fn5079(m, b+264, b+400, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[172]))) = aw
	if aw == 0 {
		goto a
	}
	W = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dY
	k5 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k5
	dZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[32])))
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[174])))
	d1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[175])))
	ax = Fn5079(m, b+256, b+400, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[176]))) = ax
	if ax == 0 {
		goto a
	}
	X = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = d2
	k6 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k6
	d3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[32])))
	d4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[178])))
	d5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[179])))
	ay = Fn5079(m, b+248, b+400, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[180]))) = ay
	if ay == 0 {
		goto a
	}
	u = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eb
	k7 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k7
	ec = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
	ed = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[186])))
	ee = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[187])))
	az = Fn5079(m, b+240, b+400, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[188]))) = az
	if az == 0 {
		goto a
	}
	J = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = eg
	k8 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k8
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[32])))
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[190])))
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[191])))
	aA = Fn5079(m, b+232, b+400, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[192]))) = aA
	if aA == 0 {
		goto a
	}
	C = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = el
	em = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = em
	k9 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k9
	en = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[32])))
	eo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[196])))
	ep = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[197])))
	aB = Fn5079(m, b+224, b+400, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[198]))) = aB
	if aB == 0 {
		goto a
	}
	f = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = er
	es = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = es
	et = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ey
	la = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = la
	ez = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	lb = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lb
	aC = Fn5079(m, b+216, b+400, e0, eZ, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204]))) = aC
	if aC == 0 {
		goto a
	}
	g = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e9
	lc = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = lc
	fa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	fA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	fB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	ld = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ld
	aD = Fn5079(m, b+208, b+400, fB, fA, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207]))) = aD
	if aD == 0 {
		goto a
	}
	h = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fK
	le = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = le
	fL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	gb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	gc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	lf = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lf
	aE = Fn5079(m, b+200, b+400, gc, gb, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210]))) = aE
	if aE == 0 {
		goto a
	}
	i = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gl
	lg = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = lg
	gm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	gN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	gO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	lh = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lh
	aF = Fn5079(m, b+192, b+400, gO, gN, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213]))) = aF
	if aF == 0 {
		goto a
	}
	j = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gX
	li = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = li
	gY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	ho = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	hp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	lj = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lj
	aG = Fn5079(m, b+184, b+400, hp, ho, hn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216]))) = aG
	if aG == 0 {
		goto a
	}
	k = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = hw
	lk = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = lk
	hx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = hD
	ll = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ll
	hE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	hW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[202])))
	hX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	lm = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lm
	aH = Fn5079(m, b+176, b+400, hX, hW, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220]))) = aH
	if aH == 0 {
		goto a
	}
	d = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = h7
	ln = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ln
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = il
	im = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = im
	in = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = in
	io = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = is
	it = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = iE
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aI
	iF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	iG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	iH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	lo = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lo
	aJ = Fn5079(m, b+168, b+400, iH, iG, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230]))) = aJ
	if aJ == 0 {
		goto a
	}
	D = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = iK
	lp = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lp
	iL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	iM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	iN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[232])))
	aK = Fn5079(m, b+160, b+400, iL, iM, iN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[233]))) = aK
	if aK == 0 {
		goto a
	}
	K = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = iP
	lq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lq
	iQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[32])))
	iR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[236])))
	iS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[237])))
	aL = Fn5079(m, b+152, b+400, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[238]))) = aL
	if aL == 0 {
		goto a
	}
	w = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iX
	lr = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lr
	iY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[32])))
	iZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[242])))
	i0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[243])))
	aM = Fn5079(m, b+144, b+400, iY, iZ, i0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[244]))) = aM
	if aM == 0 {
		goto a
	}
	L = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = i2
	ls = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ls
	i3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[32])))
	i4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[158])))
	i5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[246])))
	aN = Fn5079(m, b+136, b+400, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[247]))) = aN
	if aN == 0 {
		goto a
	}
	E = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = i8
	lt = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lt
	i9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[32])))
	ja = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[164])))
	jb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165])))
	aO = Fn5079(m, b+128, b+400, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[249]))) = aO
	if aO == 0 {
		goto a
	}
	N = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jd
	lu = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lu
	je = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	jf = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[164])))
	jg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[168])))
	aP = Fn5079(m, b+120, b+400, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[251]))) = aP
	if aP == 0 {
		goto a
	}
	F = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = jj
	lv = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lv
	jk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	jl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
	jm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[171])))
	aQ = Fn5079(m, b+112, b+400, jk, jl, jm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[253]))) = aQ
	if aQ == 0 {
		goto a
	}
	O = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jo
	lw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lw
	jp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32])))
	jq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[256])))
	jr = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[257])))
	aR = Fn5079(m, b+104, b+400, jp, jq, jr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[258]))) = aR
	if aR == 0 {
		goto a
	}
	P = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jt
	lx = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lx
	ju = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[32])))
	jv = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[260])))
	jw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[261])))
	aS = Fn5079(m, b+96, b+400, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[262]))) = aS
	if aS == 0 {
		goto a
	}
	Q = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jy
	ly = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ly
	jz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	jA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[260])))
	jB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[264])))
	aT = Fn5079(m, b+88, b+400, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[265]))) = aT
	if aT == 0 {
		goto a
	}
	Y = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jC
	lz = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lz
	jD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	jE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[260])))
	jF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[267])))
	aU = Fn5079(m, b+80, b+400, jD, jE, jF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[268]))) = aU
	if aU == 0 {
		goto a
	}
	G = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = jI
	lA = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lA
	jJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[32])))
	jK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[260])))
	jL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[270])))
	aV = Fn5079(m, b+72, b+400, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[271]))) = aV
	if aV == 0 {
		goto a
	}
	Z = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jM
	lB = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lB
	jN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[32])))
	jO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[273])))
	jP = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[274])))
	aW = Fn5079(m, b+64, b+400, jN, jO, jP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[275]))) = aW
	if aW == 0 {
		goto a
	}
	aa = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jQ
	lC = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lC
	jR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	jS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[154])))
	jT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[155])))
	aX = Fn5079(m, b+56, b+400, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[277]))) = aX
	if aX == 0 {
		goto a
	}
	y = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = jX
	lD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lD
	jY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[32])))
	jZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[281])))
	j0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[282])))
	aY = Fn5079(m, b+48, b+400, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[283]))) = aY
	if aY == 0 {
		goto a
	}
	v = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = j6
	lE = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lE
	j7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[32])))
	j8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[287])))
	j9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[288])))
	aZ = Fn5079(m, b+40, b+400, j7, j8, j9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[289]))) = aZ
	if aZ == 0 {
		goto a
	}
	R = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kb
	lF = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lF
	kc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32])))
	kd = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[293])))
	ke = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[294])))
	a0 = Fn5079(m, b+32, b+400, kc, kd, ke, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[295]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kf
	lG = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lG
	kg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[32])))
	kh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[298])))
	ki = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[299])))
	a1 = Fn5079(m, b+24, b+400, kg, kh, ki, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[300]))) = a1
	if a1 == 0 {
		goto a
	}
	q = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = kt
	lH = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lH
	ku = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	kv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[298])))
	kw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[303])))
	a2 = Fn5079(m, b+16, b+400, ku, kv, kw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[304]))) = a2
	if a2 == 0 {
		goto a
	}
	n = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = kI
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = a3
	lI = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lI
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	kK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[298])))
	kL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[306])))
	a4 = Fn5079(m, b+8, b+400, kJ, kK, kL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[307]))) = a4
	if a4 == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		ac = 0
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	ad = 0
	if a6 == ad {
		a9 = ad
		goto c
	}
	ac = ad
b:
	m.G0 = b + 592
	return ac
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = a9
	goto b
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		ac = af
		goto b
	}
	ae = -1
	a8 = a7 + ae
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		ac = ae
		goto b
	}
	a9 = ae
	goto c
}
func Fn5773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ic, b, c0, id, aS, c1, bN, c2, bO, c3, ie, ig, bP, c4, bQ, c5 int32
	var aT, ih, ii, ij, ik, il, c6, bR, bS, c7, im, c8, c9, bT, Z, aa int32
	var in, io, ip, iq, da, aU, f, C, h, db, ir, is, dc, it, iu, iv int32
	var o, at, iw, dd, ix, iy, iz, de, iA, iB, df, iC, iD, dg, dh, bU int32
	var L, bV, di, iE, iF, bW, bX, dj, dk, iG, D, ab, dl, E, dm, dn int32
	var do, F, d, e, dp, iH, iI, g, dq, dr, ds, s, dt, du, dv, iJ int32
	var bY, iK, au, dw, dx, iL, iM, iN, dy, bZ, dz, dA, dB, iO, iP, w int32
	var dC, ac, dD, iQ, iR, ad, ae, dE, dF, b0, b1, dG, dH, N, aV, aW int32
	var av, x, dI, dJ, b2, dK, dL, u, dM, iS, iT, iU, dN, iV, iW, dO int32
	var af, dP, dQ, iX, G, dR, dS, iY, iZ, i0, O, dT, dU, dV, dW, i1 int32
	var dX, dY, i2, b3, i3, dZ, aw, ax, b4, d0, i4, ag, b5, d1, i5, t int32
	var d2, d3, d4, d5, d6, d7, i6, i7, ah, d8, d9, i8, ea, eb, i9, ja int32
	var jb, ec, ed, ee, ef, eg, eh, jc, jd, je, ei, ej, jf, jg, ek, jh int32
	var el, em, en, ji, jj, jk, b6, b7, aX, eo, ep, eq, ay, er, es, et int32
	var eu, jl, ev, jm, ew, jn, b8, jo, aY, ex, ey, jp, jq, jr, js, jt int32
	var ju, ez, eA, eB, jv, jw, b9, eC, jx, jy, aZ, jz, eD, jA, eE, jB int32
	var eF, eG, ca, eH, eI, cb, eJ, eK, eL, eM, jC, cc, eN, eO, c, q int32
	var jD, cd, P, jE, eP, ce, eQ, cf, eR, jF, H, k, p, eS, jG, jH int32
	var v, eT, eU, eV, eW, eX, jI, jJ, eY, eZ, cg, e0, e1, e2, e3, jK int32
	var jL, e4, ch, e5, jM, jN, Q, e6, e7, ci, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, a0, fj, fk, fl, a1, fm, fn, a2, fo, fp, I int32
	var cj, fq, ai, fr, aj, fs, y, i, ft, jO, ck, jP, az, fu, fv, jQ int32
	var jR, jS, cl, l, jT, jU, jV, jW, fw, jX, fx, cm, fy, cn, co, fz int32
	var fA, cp, fB, jY, aA, fC, cq, cr, fD, jZ, fE, cs, ak, j0, j1, j2 int32
	var a3, ct, fF, cu, fG, j3, fH, cv, fI, j4, fJ, aB, cw, j5, a4, fK int32
	var fL, fM, j6, j7, a5, fN, fO, fP, fQ, fR, fS, fT, fU, cx, fV, fW int32
	var cy, fX, fY, fZ, a6, f0, f1, f2, a7, f3, f4, f5, f6, f7, f8, f9 int32
	var J, ga, gb, al, gc, am, gd, z, j, ge, j8, cz, j9, aC, gf, gg int32
	var ka, kb, kc, cA, n, kd, ke, kf, kg, gh, kh, gi, cB, gj, cC, cD int32
	var gk, gl, cE, gm, ki, aD, gn, cF, cG, gp, kj, gq, cH, an, kk, kl int32
	var km, a8, cI, gr, cJ, gs, kn, gt, cK, gu, ko, gv, aE, cL, kp, a9 int32
	var gw, gx, gy, kq, kr, ba, gz, gA, gB, gC, gD, gE, cM, gF, r, gG int32
	var gH, ks, gI, kt, gJ, ku, kv, ao, gK, kw, kx, bb, gL, gM, gN, gO int32
	var ky, gP, gQ, gR, gS, bc, gT, gU, gV, gW, gX, bd, gY, gZ, g0, be int32
	var g1, g2, g3, g4, g5, g6, g7, cN, g8, g9, K, ha, A, cO, kz, hb int32
	var hc, cP, hd, aF, he, cQ, hf, aG, hg, aH, hh, hi, hj, bf, hk, hl int32
	var hm, hn, ho, hp, ap, bg, bh, kA, kB, bi, hq, hr, hs, ht, hu, hv int32
	var hw, cR, cS, R, hx, bj, hy, hz, hA, hB, aI, hC, hD, aq, ar, as int32
	var hE, aJ, aK, aL, S, aM, aN, aO, hF, hG, bk, bl, bm, hH, cT, cU int32
	var cV, cW, cX, bn, bo, bp, bq, br, bs, bt, hI, hJ, bu, bv, bw, cY int32
	var bx, by, bz, hK, hL, bA, hM, hN, bB, hO, hP, hQ, cZ, bC, bD, bE int32
	var bF, bG, bH, hR, hS, T, U, B, V, W, X, Y, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, bI, h3, h4, bJ, h5, h6, aP, bK, kC, kD int32
	var kE, bL, h7, h8, bM, h9, ia, ib, aQ, aR int32
	var kF int64
	_, _, _, _, _, _ = ij, iz, j7, kr, kB, kE
	ic = m.G0
	b = ic - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	c0 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = id
	kF = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kF
	if l3 == 0 {
		goto az
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto n
	}
	if aS == 0 {
		goto az
	}
	c1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto bn
	case 1:
		goto aA
	case 2:
		goto bo
	default:
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 65015
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 21106
	ih = m.G13
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, aT+104387, b+16)
	a = m.M
o:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bM == 0 {
		goto u
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < h9 {
		goto u
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ia
	if ia != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
u:
	ib = m.G1
	Fn5516(m, ib+64975, 1467, ib+2659)
	a = m.M
	aQ = 0
	aR = b
p:
	m.G0 = aR + 144
	return aQ
n:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bL == 0 {
		goto o
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h7 {
		goto o
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h8
	if h8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK + 65015
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK + 21106
	kC = m.G13
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, bK+104387, b+48)
	a = m.M
	goto n
bq:
	aP = Z + 2
	goto d
br:
	aP = Z + 3
	goto d
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto bs
	}
	bk = 0
	bl = C
	bm = 1478
v:
	hH = 0
	cT = bk
	cU = hH
	cV = bl
	cW = bm
	cX = hH
aB:
	bn = cT
	bo = cU
	bp = cV
	bq = 0
	br = cW
	bs = cX
w:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bt == 0 {
		goto x
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hI {
		goto x
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hJ
	if hJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
x:
	bu = bn
	bv = bp
	bw = bq
	cY = br
	bx = bo
	by = bs
aC:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bz == 0 {
		goto y
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hK {
		goto y
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hL
	if hL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
y:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bA == 0 {
		goto z
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hM {
		goto z
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hN
	if hN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
z:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bB == 0 {
		goto A
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hO {
		goto A
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hP
	if hP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
A:
	hQ = m.G1
	Fn5516(m, hQ+64975, cY, hQ+2659)
	a = m.M
	cZ = 0
	if h == cZ {
		T = bu
		U = cZ
		B = b
		V = bv
		W = bw
		X = bx
		Y = by
		goto B
	}
	bC = bu
	bD = cZ
	bE = bv
	bF = bw
	bG = bx
	bH = by
bt:
	hR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hR {
		T = bC
		U = bD
		B = b
		V = bE
		W = bF
		X = bG
		Y = bH
		goto B
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hS
	if hS != 0 {
		T = bC
		U = bD
		B = b
		V = bE
		W = bF
		X = bG
		Y = bH
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	T = bC
	U = bD
	B = b
	V = bE
	W = bF
	X = bG
	Y = bH
B:
	if V == 0 {
		goto C
	}
	hT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hT {
		goto C
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hU
	if hU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if T == 0 {
		goto D
	}
	hV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hV {
		goto D
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hW
	if hW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	if Y == 0 {
		goto E
	}
	hX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hX {
		goto E
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hY
	if hY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	if X == 0 {
		goto F
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hZ {
		goto F
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h0
	if h0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if W == 0 {
		goto G
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h1 {
		goto G
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h2
	if h2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	bI = *(*int32)(unsafe.Add(a, uint32(B)+80))
	if bI == 0 {
		goto H
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < h3 {
		goto H
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = h4
	if h4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
H:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if bJ == 0 {
		aQ = U
		aR = B
		goto p
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < h5 {
		aQ = U
		aR = B
		goto p
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = h6
	if h6 != 0 {
		aQ = U
		aR = B
		goto p
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	aQ = U
	aR = B
	goto p
aD:
	c6 = (2 - l2) & 3
	if c6 == 0 {
		bT = l2
		goto bu
	}
	bR = l2
	bS = b + 80 + l2<<2
	c7 = c6
bv:
	im = *(*int32)(unsafe.Add(a, uint32(bS)))
	if im == 0 {
		aP = bR
		goto d
	}
	c8 = bR + 1
	c9 = c7 + -1
	if c9 != 0 {
		bR = c8
		bS = bS + 4
		c7 = c9
		goto bv
	}
	bT = c8
bu:
	if uint32(l2+1) < 3 {
		goto q
	}
	Z = bT
	aa = b + 80 + bT<<2
bw:
	in = *(*int32)(unsafe.Add(a, uint32(aa)))
	if in == 0 {
		aP = Z
		goto d
	}
	io = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if io != 0 {
		goto bx
	}
	aP = Z + 1
	goto d
bn:
	ik = m.G1
	il = Fn5653(m, l3, c1, b+88, b+80, l2, aS, ik+65015)
	a = m.M
	if il < 0 {
		goto n
	}
	goto aD
az:
	if l2 != 2 {
		goto bp
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < c4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = c4 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < c5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c5 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bQ
	goto q
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c3 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	ie = m.G1
	ig = Fn5653(m, l3, c1, b+88, b+80, l2, aS, ie+65015)
	a = m.M
	if ig < 0 {
		goto n
	}
	if 1 < uint32(l2) {
		goto q
	}
	goto aD
bo:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < c2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = c2 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	goto aA
bx:
	ip = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if ip == 0 {
		goto bq
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if iq == 0 {
		goto br
	}
	da = Z + 4
	if da != 2 {
		Z = da
		aa = aa + 16
		goto bw
	}
	goto q
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ir = m.G10
	is = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[310])))
	if db == ir {
		goto bC
	}
	it = m.G38
	if db != it {
		goto bD
	}
bC:
	iu = Fn5674(m, aU, dc)
	a = m.M
	o = iu
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	if o != 0 {
		goto bF
	}
	at = 0
	bu = at
	bv = at
	bw = at
	cY = 1479
	bx = at
	by = at
	goto aC
bD:
	iv = m.Env.PyObject_GetItem(m, aU, dc)
	a = m.M
	o = iv
	goto bE
bF:
	iw = m.G5
	if o != iw {
		goto bG
	}
	dd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dd + 14935
	ix = m.G4
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_Format(m, iy, dd+104551, b)
	a = m.M
bH:
	dl = 0
	bk = dl
	bl = dl
	bm = 1479
	goto v
aE:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto aF
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	if do != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	d = F
	e = F
a:
	dp = 0
	iH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iI = Fn5673(m, E, iH, b+136, b+124, b+128, dm)
	a = m.M
	switch iI + 1 {
	case 0:
		aJ = d
		aK = dp
		aL = e
		S = E
		aM = dp
		aN = 1479
		aO = F
		goto r
	case 1:
		goto bI
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if e == 0 {
		goto I
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto I
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ds
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d == ds {
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto J
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	dv = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[311])))
	bY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[312])))
	iK = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, bY, iK)
	a = m.M
	if au == 0 {
		goto bJ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dw {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dw + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	ay = au
bL:
	er = m.Env.PyObject_IsInstance(m, g, ay)
	a = m.M
	if er == -1 {
		b8 = F
		goto K
	}
	es = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < es {
		goto aG
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = et
	if et != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eu
	if er == eu {
		goto bM
	}
	jl = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[313])))
	jm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if ew == 0 {
		goto bN
	}
	jn = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, g, ev)
	a = m.M
	aY = jn
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	if aY != 0 {
		goto bP
	}
	aq = g
	ar = 1481
	as = F
e:
	hE = 0
	aJ = s
	aK = hE
	aL = aq
	S = E
	aM = hE
	aN = ar
	aO = as
r:
	hF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hF {
		goto aH
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hG
	if hG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aH:
	bn = aJ
	bo = aK
	bp = aL
	bq = aM
	br = aN
	bs = aO
	goto w
aI:
	E = L
	dm = 0
	goto aE
bG:
	de = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iA = m.G10
	iB = m.G1
	if de == iA {
		goto bQ
	}
	df = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[314])))
	iC = m.G38
	if de != iC {
		goto bR
	}
bQ:
	iD = m.Env.PyDict_Size(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iD
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		D = o
		ab = 1
		goto f
	}
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dg + dh
	D = o
	ab = dh
f:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	if D != 0 {
		E = D
		dm = ab
		goto aE
	}
	goto bH
bR:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	if df == bU {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	L = m.Env.PyObject_VectorcallMethod(m, df, b+88, int32(-2147483647), int32(0))
	a = m.M
	if L != 0 {
		goto bT
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	bk = bV
	bl = bV
	bm = 1479
	goto v
bS:
	iG = m.Env.PyObject_GetIter(m, o)
	a = m.M
	D = iG
	ab = bU
	goto f
bT:
	di = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iE = m.G32
	if di == iE {
		goto aI
	}
	iF = m.G37
	if di == iF {
		goto aI
	}
	bW = m.Env.PyObject_GetIter(m, L)
	a = m.M
	bX = 0
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		D = bW
		ab = bX
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	if dk != 0 {
		D = bW
		ab = bX
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	D = bW
	ab = bX
	goto f
L:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = s
	e = c
	goto a
b:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(q)+92))
	cd = jD
bU:
	P = *(*int32)(unsafe.Add(a, uint32(cd)))
	if P == 0 {
		goto bV
	}
	jE = m.G5
	if P != jE {
		goto bW
	}
bV:
	eP = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if eP != 0 {
		cd = eP
		goto bU
	}
	ce = 0
	H = ce
	k = ce
	p = ce
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	eS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eS {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eS + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	v = m.Env.PyObject_VectorcallMethod(m, jH, b+88, int32(-2147483646), int32(0))
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eT {
		goto aJ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eU
	if eU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eV
	if v == eV {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eW + 1
bZ:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eX
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	eY = m.Env.PyObject_VectorcallMethod(m, jJ, b+88, int32(-2147483647), eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if eZ < 1073741824 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
M:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e3
	if eY == e3 {
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jL = m.G25
	if jK != jL {
		goto b1
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e4 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	e5 = c
b3:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	jN = m.Env.PyDict_SetItem(m, h, e5, jM)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if jN < 0 {
		goto b4
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e6 {
		goto aK
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e7
	if e7 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	e8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < e8 {
		goto aL
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = e9
	if e9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aL:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fa
	if k == fa {
		goto N
	}
	fb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fb {
		goto N
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fc
	if fc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if H == 0 {
		goto O
	}
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fd {
		goto O
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fe
	if fe != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	if p == 0 {
		d = s
		e = c
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ff {
		d = s
		e = c
		goto a
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fg
	if fg != 0 {
		d = s
		e = c
		goto a
	}
	goto L
bM:
	jp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jq = m.G46
	if jp != jq {
		goto b5
	}
	jr = m.G12
	if g == jr {
		goto aM
	}
	js = m.G11
	if g == js {
		goto aM
	}
	jt = m.G5
	if g != jt {
		goto b6
	}
aM:
	ju = m.G12
	eF = base.B2i32(g == ju)
b7:
	if eF == 0 {
		goto b8
	}
	eG = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[317])))
	eH = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741824 <= eH {
		cc = ca
		goto aN
	}
	eK = eG + 843856
	eL = eH
	eM = ca
b9:
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL + 1
	jC = *(*int32)(unsafe.Add(a, uint32(eK)))
	cc = jC
aN:
	eN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eN {
		goto aO
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eO
	if eO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	c = cc
	goto b
bN:
	jo = m.Env.PyObject_GetAttr(m, g, ev)
	a = m.M
	aY = jo
	goto bO
K:
	aq = g
	ar = 1480
	as = b8
	goto e
bI:
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dz {
		goto aP
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	if dA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aP:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dB
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[318])))
	w = Fn5503(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	if w != 0 {
		goto ca
	}
	dC = 0
	bu = d
	bv = e
	bw = dB
	cY = 1497
	bx = dC
	by = dC
	goto aC
bJ:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto aQ
	}
	iL = m.G17
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, dx, iM)
	a = m.M
	if iN != 0 {
		goto cb
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dy
	b8 = dy
	goto K
aQ:
	bZ = Fn5519(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	if bZ != 0 {
		ay = bZ
		goto bL
	}
	b8 = F
	goto K
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
ca:
	ac = Fn5774(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	dD = 1497
	if ac == 0 {
		bk = d
		bl = e
		bm = dD
		goto v
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iR = m.G22
	if iQ == iR {
		goto cc
	}
	N = w
	aV = -2147483647
	aW = b + 92
	av = 0
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	x = Fn5509(m, N, aW, aV)
	a = m.M
	Fn5484(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dI {
		goto aR
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dJ
	if dJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aR:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dK {
		goto aS
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	if dL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if x != 0 {
		goto cd
	}
	cT = d
	cU = b2
	cV = e
	cW = dD
	cX = 0
	goto aB
cc:
	ad = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dE + 1
ce:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dF + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	b0 = 2
	b1 = b + 88
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		N = ae
		aV = b0
		aW = b1
		av = ad
		goto P
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dH
	if dH != 0 {
		N = ae
		aV = b0
		aW = b1
		av = ad
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	N = ae
	aV = b0
	aW = b1
	av = ad
	goto P
cd:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		cT = d
		cU = b2
		cV = e
		cW = 1498
		cX = x
		goto aB
	}
	dM = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[319])))
	iU = m.Env.PyDict_SetItem(m, u, iT, x)
	a = m.M
	if !(dM <= iU) {
		aJ = d
		aK = dM
		aL = e
		S = u
		aM = 0
		aN = 1498
		aO = x
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dN + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	dO = 0
	af = m.Env.PyObject_VectorcallMethod(m, iW, b+88, int32(-2147483645), dO)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dP {
		goto aT
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
	if dQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if af == 0 {
		bn = d
		bo = u
		bp = e
		bq = dO
		br = 1501
		bs = x
		goto w
	}
	iX = m.G5
	if af == iX {
		goto s
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto ch
	}
	bn = d
	bo = u
	bp = e
	bq = af
	br = 1504
	bs = x
	goto w
s:
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eq + 1
ci:
	bC = d
	bD = u
	bE = e
	bF = af
	bG = u
	bH = x
	goto bt
ch:
	dR = 0
	dS = 1504
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[321])))
	i0 = m.Env.PyDict_SetItem(m, G, iZ, af)
	a = m.M
	if i0 < dR {
		aX = dS
		goto Q
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	dT = 0
	if O == dT {
		b6 = dR
		b7 = dT
		goto aU
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dU
	dV = m.Env.PyDict_Size(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		dX = dV
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dW + 1
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dX = i1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	dY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	i2 = m.Env.PyDict_Size(m, h)
	a = m.M
	if dX == i2 {
		goto ck
	}
	el = dU
	em = dY
	en = 0
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ji = m.G1
	jj = m.G6
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	m.Env.PyErr_SetString(m, jk, ji+38454)
	a = m.M
	b6 = el
	b7 = en
aU:
	Fn5484(m, b7)
	a = m.M
	Fn5484(m, b6)
	a = m.M
	aX = 1505
Q:
	aJ = d
	aK = u
	aL = e
	S = G
	aM = af
	aN = aX
	aO = x
	goto r
cm:
	eo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eo {
		goto s
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ep
	if ep != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto s
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	b6 = t
	b7 = ag
	goto aU
ck:
	b3 = 0
	i3 = m.Env.PyDict_Next(m, h, b+132, b+88, b+140)
	a = m.M
	if i3 == b3 {
		ec = b3
		ed = dY
		ee = b3
		goto cn
	}
	dZ = 0
	aw = dZ
	ax = dZ
co:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d0 {
		ag = b4
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = d0 + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ag = i4
cp:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	d1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < d1 {
		t = b5
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = d1 + 1
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	t = i5
cq:
	if ax == 0 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
R:
	if aw == 0 {
		goto S
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		goto S
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d6 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d6 + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	d7 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[323])))
	ah = m.Env.PyObject_VectorcallMethod(m, i7, b+88, int32(-2147483645), int32(0))
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d8 {
		goto aW
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d9
	if d9 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	if ah == 0 {
		goto aV
	}
	i8 = m.Env.PyDict_SetItem(m, O, ag, ah)
	a = m.M
	if i8 != 0 {
		goto aV
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ea {
		goto aX
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eb
	if eb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aX:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ja = m.Env.PyDict_Size(m, h)
	a = m.M
	if i9 != ja {
		goto cs
	}
	jb = m.Env.PyDict_Next(m, h, b+132, b+88, b+140)
	a = m.M
	if jb != 0 {
		aw = t
		ax = ag
		goto co
	}
	ec = t
	ed = 0
	ee = ag
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		goto aY
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eg
	if eg != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aY:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eh
	Fn5484(m, ee)
	a = m.M
	Fn5484(m, ec)
	a = m.M
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[324])))
	je = m.Env.PyDict_SetItem(m, G, jd, O)
	a = m.M
	if je < eh {
		aX = dS
		goto Q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ei {
		goto aZ
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ej
	if ej != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aZ:
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[325])))
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ek
	jh = m.Env.PyDict_SetItem(m, u, jg, G)
	a = m.M
	if ek <= jh {
		goto cm
	}
	aX = 1503
	goto Q
cs:
	el = t
	em = 0
	en = ag
	goto cl
bP:
	ex = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ex {
		goto a0
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ey
	if ey != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	c = aY
	goto b
b5:
	jv = m.G5
	if g != jv {
		c = g
		goto b
	}
	jw = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[326])))
	eC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eC {
		aZ = b9
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eC + 1
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[326])))
	aZ = jy
ct:
	jz = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < eD {
		c = aZ
		goto b
	}
	jA = m.G5
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = eE
	if eE != 0 {
		c = aZ
		goto b
	}
	jB = m.G5
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
	c = aZ
	goto b
b6:
	ez = 0
	eA = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ez <= eA {
		eF = eA
		goto b7
	}
	eB = 0
	aJ = s
	aK = ez
	aL = g
	S = E
	aM = eB
	aN = 1485
	aO = eB
	goto r
b8:
	eI = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[327])))
	eJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eJ {
		cc = cb
		goto aN
	}
	eK = eI + 842608
	eL = eJ
	eM = cb
	goto b9
bW:
	eQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eQ {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eQ + 1
cu:
	cf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eR {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = eR + 1
cv:
	jF = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	H = P
	k = cf
	p = jF
	goto bX
g:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fl
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a1 == fl {
		goto T
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fm {
		goto T
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fn
	if fn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a2 == 0 {
		goto U
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fo {
		goto U
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fp
	if fp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
U:
	I = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	if I != 0 {
		goto cw
	}
	fq = 0
	y = fq
	i = fq
V:
	ft = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[311])))
	ck = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[328])))
	jP = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jO, ck, jP)
	a = m.M
	if az == 0 {
		goto cx
	}
	fu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fu {
		l = az
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fu + 1
	l = az
a1:
	if i == l {
		a4 = 1
		goto W
	}
	jT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+84))
	if -1 < jU {
		goto X
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jV&64 == 0 {
		goto X
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(jW)+84))
	if -1 < fw {
		goto a2
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if jX&64 == 0 {
		goto a2
	}
	fx = 1
	if i == l {
		aA = fx
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cm == 0 {
		goto cy
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if 1 <= fy {
		goto cz
	}
	fC = 0
cA:
	a4 = fC
W:
	fK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fK {
		goto a3
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fL
	if fL != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fM
	if I == fM {
		goto a4
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if j6 == y {
		goto a4
	}
	j7 = m.Env.PyException_SetTraceback(m, I, y)
	a = m.M
a4:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = I
	if a5 == 0 {
		goto Y
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fN {
		goto Y
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fO
	if fO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Y:
	if i == 0 {
		goto Z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fP {
		goto Z
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fQ
	if fQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	if y == 0 {
		goto aa
	}
	fR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fR {
		goto aa
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fS
	if fS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fT
	if a4 == fT {
		goto cB
	}
	fU = m.G1
	Fn5516(m, fU+64975, 1491, fU+2659)
	a = m.M
	Fn5668(m, q, b+124, b+120, b+128)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fX = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fX {
		goto a6
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = fY
	if fY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
a6:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fZ
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a6 == fZ {
		goto ab
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f0 {
		goto ab
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f1
	if f1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ab:
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = H
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f3
	if a7 == f3 {
		goto ac
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f4 {
		goto ac
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f5
	if f5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ac:
	if k == 0 {
		goto ad
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f6 {
		goto ad
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f7
	if f7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if p == 0 {
		d = s
		e = c
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f8 {
		d = s
		e = c
		goto a
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f9
	if f9 != 0 {
		d = s
		e = c
		goto a
	}
	goto L
b0:
	cg = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e1 = cg
cD:
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e2
	if e2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto M
cC:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto M
	}
	e1 = e0
	goto cD
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		goto g
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fj {
		goto g
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fk
	if fk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto g
b1:
	ch = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ch
	if ch == 0 {
		goto c
	}
	e5 = ch
	goto b3
b4:
	if Q == 0 {
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fh {
		goto c
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fi
	if fi != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
cw:
	ai = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	fr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fr {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fr + 1
cE:
	aj = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	if aj == 0 {
		y = 0
		i = ai
		goto V
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fs {
		y = aj
		i = ai
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs + 1
	y = aj
	i = ai
	goto V
t:
	hx = *(*int32)(unsafe.Add(a, uint32(q)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = H
	if bj == 0 {
		goto ae
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hy {
		goto ae
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hz
	if hz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ae:
	if k == 0 {
		goto af
	}
	hA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hA {
		goto af
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hB
	if hB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	aI = 0
	if p == aI {
		aq = c
		ar = R
		as = aI
		goto e
	}
	hC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hC {
		aq = c
		ar = R
		as = aI
		goto e
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hD
	if hD != 0 {
		aq = c
		ar = R
		as = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aq = c
	ar = R
	as = aI
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	R = cS
	goto t
cx:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto a7
	}
	jQ = m.G17
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, fv, jR)
	a = m.M
	if jS != 0 {
		goto cF
	}
	cR = b + 116
	cS = 1492
	goto ag
a7:
	cl = Fn5519(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	if cl != 0 {
		l = cl
		goto a1
	}
	R = 1492
	goto t
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
X:
	j5 = m.Env.PyErr_GivenExceptionMatches(m, i, l)
	a = m.M
	a4 = j5
	goto W
a2:
	if fw&67108864 == 0 {
		goto X
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= cq {
		goto cG
	}
	cw = 0
a8:
	a4 = cw
	goto W
h:
	fC = aA
	goto cA
cy:
	cp = i
cH:
	if cp == 0 {
		goto cI
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cp)+128))
	if fB != l {
		cp = fB
		goto cH
	}
	aA = fx
	goto h
cz:
	cn = cm + 16
	co = fy + -1
cJ:
	fz = *(*int32)(unsafe.Add(a, uint32(cn)))
	fA = base.B2i32(fz == l)
	if fz == l {
		aA = fA
		goto h
	}
	if co != 0 {
		cn = cn + 4
		co = co + -1
		goto cJ
	}
	aA = fA
	goto h
cI:
	jY = m.G19
	aA = base.B2i32(l == jY)
	goto h
cG:
	cr = l + 16
	fD = cq
cK:
	jZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if i == jZ {
		goto cL
	}
	fE = fD + -1
	if fE != 0 {
		cr = cr + 4
		fD = fE
		goto cK
	}
	cs = 0
cM:
	ak = *(*int32)(unsafe.Add(a, uint32(l+16+cs<<2)))
	j0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+84))
	if -1 < j1 {
		goto i
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+87)))
	if j2&64 == 0 {
		goto i
	}
	a3 = 1
	if i == ak {
		aB = a3
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ct == 0 {
		goto cN
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if fF < 1 {
		goto i
	}
	cu = ct + 16
	fG = fF
cO:
	j3 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if j3 == ak {
		aB = a3
		goto j
	}
	fH = fG + -1
	if fH == 0 {
		goto i
	}
	cu = cu + 4
	fG = fH
	goto cO
cL:
	cw = 1
	goto a8
j:
	cw = aB
	goto a8
cP:
	aB = 0
	goto j
i:
	fJ = cs + 1
	if fJ != cq {
		cs = fJ
		goto cM
	}
	goto cP
cN:
	cv = i
cQ:
	if cv == 0 {
		goto cR
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cv)+128))
	if fI != ak {
		cv = fI
		goto cQ
	}
	aB = a3
	goto j
cR:
	j4 = m.G19
	if ak == j4 {
		aB = a3
		goto j
	}
	goto i
cB:
	J = *(*int32)(unsafe.Add(a, uint32(q)+88))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	if J != 0 {
		goto cS
	}
	gb = 0
	z = gb
	j = gb
ah:
	ge = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[311])))
	cz = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[329])))
	j9 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, j8, cz, j9)
	a = m.M
	if aC == 0 {
		goto cT
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gf {
		n = aC
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gf + 1
	n = aC
a9:
	if j == n {
		a9 = 1
		goto ai
	}
	kd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+84))
	if -1 < ke {
		goto aj
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if kf&64 == 0 {
		goto aj
	}
	kg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(kg)+84))
	if -1 < gh {
		goto ba
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if kh&64 == 0 {
		goto ba
	}
	gi = 1
	if j == n {
		aD = gi
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if cB == 0 {
		goto cU
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if 1 <= gj {
		goto cV
	}
	gn = 0
cW:
	a9 = gn
ai:
	gw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gw {
		goto bb
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gx
	if gx != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bb:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gy
	if J == gy {
		goto bc
	}
	kq = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if kq == z {
		goto bc
	}
	kr = m.Env.PyException_SetTraceback(m, J, z)
	a = m.M
bc:
	ba = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = J
	if ba == 0 {
		goto ak
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gz {
		goto ak
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gA
	if gA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ak:
	if j == 0 {
		goto al
	}
	gB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gB {
		goto al
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gC
	if gC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	if z == 0 {
		goto am
	}
	gD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gD {
		goto am
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gE
	if gE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cM
	if a9 != 0 {
		goto cX
	}
	R = 1491
	goto t
cS:
	al = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
	gc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gc {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gc + 1
cY:
	am = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	if am == 0 {
		z = 0
		j = al
		goto ah
	}
	gd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gd {
		z = am
		j = al
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = gd + 1
	z = am
	j = al
	goto ah
cT:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto bd
	}
	ka = m.G17
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, gg, kb)
	a = m.M
	if kc != 0 {
		goto cZ
	}
	cR = b + 116
	cS = 1494
	goto ag
bd:
	cA = Fn5519(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cA
	if cA != 0 {
		n = cA
		goto a9
	}
	R = 1494
	goto t
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
aj:
	kp = m.Env.PyErr_GivenExceptionMatches(m, j, n)
	a = m.M
	a9 = kp
	goto ai
ba:
	if gh&67108864 == 0 {
		goto aj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= cF {
		goto c0
	}
	cL = 0
be:
	a9 = cL
	goto ai
k:
	gn = aD
	goto cW
cU:
	cE = j
c1:
	if cE == 0 {
		goto c2
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cE)+128))
	if gm != n {
		cE = gm
		goto c1
	}
	aD = gi
	goto k
cV:
	cC = cB + 16
	cD = gj + -1
c3:
	gk = *(*int32)(unsafe.Add(a, uint32(cC)))
	gl = base.B2i32(gk == n)
	if gk == n {
		aD = gl
		goto k
	}
	if cD != 0 {
		cC = cC + 4
		cD = cD + -1
		goto c3
	}
	aD = gl
	goto k
c2:
	ki = m.G19
	aD = base.B2i32(n == ki)
	goto k
c0:
	cG = n + 16
	gp = cF
c4:
	kj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if j == kj {
		goto c5
	}
	gq = gp + -1
	if gq != 0 {
		cG = cG + 4
		gp = gq
		goto c4
	}
	cH = 0
c6:
	an = *(*int32)(unsafe.Add(a, uint32(n+16+cH<<2)))
	kk = *(*int32)(unsafe.Add(a, uint32(an)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+84))
	if -1 < kl {
		goto l
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if km&64 == 0 {
		goto l
	}
	a8 = 1
	if j == an {
		aE = a8
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if cI == 0 {
		goto c7
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if gr < 1 {
		goto l
	}
	cJ = cI + 16
	gs = gr
c8:
	kn = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if kn == an {
		aE = a8
		goto m
	}
	gt = gs + -1
	if gt == 0 {
		goto l
	}
	cJ = cJ + 4
	gs = gt
	goto c8
c5:
	cL = 1
	goto be
m:
	cL = aE
	goto be
c9:
	aE = 0
	goto m
l:
	gv = cH + 1
	if gv != cF {
		cH = gv
		goto c6
	}
	goto c9
c7:
	cK = j
da:
	if cK == 0 {
		goto db
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cK)+128))
	if gu != an {
		cK = gu
		goto da
	}
	aE = a8
	goto m
db:
	ko = m.G19
	if an == ko {
		aE = a8
		goto m
	}
	goto l
cX:
	gF = m.G1
	Fn5516(m, gF+64975, 1491, gF+2659)
	a = m.M
	Fn5668(m, q, b+124, b+120, b+128)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gG {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gG + 1
dc:
	gH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gH {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gH + 1
dd:
	ks = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[330])))
	kt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if gJ == 0 {
		goto de
	}
	ku = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, r, gI)
	a = m.M
	ao = ku
df:
	if ao == 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	gK = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bb = m.Env.PyObject_VectorcallMethod(m, kx, b+88, int32(-2147483645), int32(0))
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gL {
		goto bf
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gM
	if gM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bf:
	gN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gN {
		goto bg
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gO
	if gO != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bg:
	if bb != 0 {
		goto dh
	}
	ky = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	K = ky
an:
	ha = *(*int32)(unsafe.Add(a, uint32(K)+92))
	A = *(*int32)(unsafe.Add(a, uint32(ha)))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(ha))) = cO
	if A == cO {
		goto di
	}
	kz = m.G5
	if A != kz {
		goto dj
	}
di:
	if A == 0 {
		goto ao
	}
	hb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hb {
		goto ao
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hc
	if hc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ao:
	hf = 0
	aG = hf
	hg = cO
	aH = hf
dk:
	Fn5668(m, K, b+112, b+108, b+104)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hh {
		goto bh
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hi
	if hi != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bh:
	hj = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hg
	if bf == 0 {
		goto ap
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hk {
		goto ap
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hl
	if hl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ap:
	if aG == 0 {
		goto aq
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hm {
		goto aq
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hn
	if hn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aq:
	if aH == 0 {
		goto ar
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ho {
		goto ar
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hp
	if hp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh == 0 {
		goto bi
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if kA == ap {
		goto bi
	}
	kB = m.Env.PyException_SetTraceback(m, bh, ap)
	a = m.M
bi:
	bi = *(*int32)(unsafe.Add(a, uint32(K)+88))
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = bh
	if bi == 0 {
		goto as
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hq {
		goto as
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hr
	if hr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
as:
	if bg == 0 {
		goto at
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hs {
		goto at
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ht
	if ht != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
at:
	if ap == 0 {
		goto au
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hu {
		goto au
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hv
	if hv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hw
	cR = b + 104
	cS = 1495
	goto ag
de:
	kv = m.Env.PyObject_GetAttr(m, r, gI)
	a = m.M
	ao = kv
	goto df
dg:
	cN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g8 {
		K = cN
		goto an
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g9
	if g9 != 0 {
		K = cN
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = cN
	goto an
dh:
	gP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gP {
		goto bj
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gQ
	if gQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gR {
		goto bk
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gS
	if gS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bk:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bc == 0 {
		goto av
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gT {
		goto av
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gU
	if gU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gV {
		goto bl
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gW
	if gW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bl:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gX
	bd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bd == gX {
		goto aw
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gY {
		goto aw
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gZ
	if gZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aw:
	g0 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	be = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = H
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g1
	if be == g1 {
		goto ax
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g2 {
		goto ax
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g3
	if g3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ax:
	if k == 0 {
		goto ay
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g4 {
		goto ay
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g5
	if g5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	if p == 0 {
		d = s
		e = c
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g6 {
		d = s
		e = c
		goto a
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g7
	if g7 != 0 {
		d = s
		e = c
		goto a
	}
	goto L
dj:
	cP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hd {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hd + 1
dl:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aF != 0 {
		goto dm
	}
	cQ = 0
bm:
	aG = cP
	hg = A
	aH = cQ
	goto dk
dm:
	he = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < he {
		cQ = aF
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = he + 1
	cQ = aF
	goto bm
}
func Fn6998(m *base.Module) int32 {
	a := m.M
	var e3, b, bF, e4, bG, aL, e5, e6, bH, bI, e7, bJ, bK, bL, e8, bM int32
	var bN, e9, bO, fa, fb, bP, bQ, fc, bR, bS, c, fd, fe, ff, fg, fh int32
	var bT, aM, fi, fj, bU, bV, fk, bW, d, fl, fm, fn, bX, e, fo, fp int32
	var fq, bY, aN, fr, bZ, b0, f, fs, ft, fu, b1, aO, fv, b2, b3, aP int32
	var b4, fw, b5, g, fx, fy, fz, b6, b7, aQ, b8, h, fA, fB, fC, b9 int32
	var aR, ca, fD, cb, i, fE, fF, fG, cc, aS, fH, cd, ce, j, fI, fJ int32
	var fK, cf, aT, fL, cg, k, fM, fN, fO, ch, l, fP, fQ, fR, ci, n int32
	var fS, fT, fU, cj, o, fV, fW, fX, ck, p, fY, fZ, f0, cl, q, f1 int32
	var f2, f3, cm, aU, cn, f4, co, aV, f5, cp, cq, r, f6, f7, f8, cr int32
	var cs, aW, ct, aX, cu, f9, cv, s, ga, gb, gc, cw, aY, cx, gd, cy int32
	var t, ge, gf, gg, cz, u, gh, gi, gj, cA, v, gk, gl, gm, cB, aZ int32
	var gn, cC, cD, w, gp, gq, gr, cE, a0, cF, gs, cG, x, gt, gu, gv int32
	var cH, a1, gw, cI, cJ, y, gx, gy, gz, cK, z, gA, gB, gC, cL, A int32
	var gD, gE, gF, cM, B, gG, gH, gI, cN, cO, a2, cP, C, gJ, gK, gL int32
	var cQ, a3, gM, cR, cS, D, gN, gO, gP, cT, a4, cU, gQ, cV, a5, cW int32
	var gR, cX, cY, a6, cZ, a7, c0, gS, c1, E, gT, gU, gV, c2, F, gW int32
	var gX, gY, c3, c4, a8, c5, a9, c6, gZ, c7, G, g0, g1, g2, c8, ba int32
	var c9, g3, da, H, g4, g5, g6, db, bb, g7, dc, dd, I, g8, g9, ha int32
	var de, bc, df, hb, dg, J, hc, hd, he, dh, bd, di, hf, dj, K, hg int32
	var hh, hi, dk, L, hj, hk, hl, dl, N, hm, hn, ho, dm, O, hp, hq int32
	var hr, dn, be, hs, do, dp, bf, ht, dq, dr, bg, ds, hu, dt, du, bh int32
	var dv, bi, dw, hv, dx, P, hw, hx, hy, dy, Q, hz, hA, hB, dz, R int32
	var hC, hD, hE, dA, S, hF, hG, hH, dB, T, hI, hJ, hK, dC, U, hL int32
	var hM, hN, dD, bj, dE, hO, dF, bk, dG, hP, dH, bl, dI, hQ, dJ, V int32
	var hR, hS, hT, dK, bm, hU, dL, dM, W, hV, hW, hX, dN, bn, dO, hY int32
	var dP, X, hZ, h0, h1, dQ, Y, h2, h3, h4, dR, Z, h5, h6, h7, dS int32
	var aa, h8, h9, ia, dT, ab, ib, ic, id, dU, ac, ie, ig, ih, dV, ad int32
	var ii, ij, ik, dW, bo, dX, il, dY, ae, im, in, io, dZ, af, ip, iq int32
	var ir, d0, ag, is, it, iu, d1, ah, iv, iw, ix, d2, bp, d3, iy, d4 int32
	var ai, iz, iA, iB, d5, bq, d6, iC, d7, aj, iD, iE, iF, d8, ak, iG int32
	var iH, iI, d9, al, iJ, iK, iL, ea, am, iM, iN, iO, eb, an, iP, iQ int32
	var iR, ec, br, ed, iS, ee, bs, iT, ef, eg, ao, iU, iV, iW, eh, ap int32
	var iX, iY, iZ, ei, aq, i0, i1, i2, ej, ar, i3, i4, i5, ek, as, i6 int32
	var i7, i8, el, bt, em, i9, en, at, ja, jb, jc, eo, bu, ep, jd, eq int32
	var bv, je, er, es, bw, jf, et, eu, au, jg, jh, ji, ev, av, jj, jk int32
	var jl, ew, aw, jm, jn, jo, ex, ax, jp, jq, jr, ey, ay, js, jt, ju int32
	var ez, az, jv, jw, jx, eA, aA, jy, jz, jA, eB, eC, bx, eD, aB, jB int32
	var jC, jD, eE, aC, jE, jF, jG, eF, aD, jH, jI, jJ, eG, by, jK, eH int32
	var eI, aE, jL, jM, jN, eJ, aF, jO, jP, jQ, eK, aG, jR, jS, jT, eL int32
	var bz, jU, eM, eN, bA, eO, jV, eP, aH, jW, jX, jY, eQ, aI, jZ, j0 int32
	var j1, eR, bB, eS, j2, eT, aJ, j3, j4, j5, eU, eV, bC, eW, eX, bD int32
	var eY, bE, eZ, j6, e0, aK, j7, j8, j9, e1, e2 int32
	var ka int64
	e3 = m.G0
	b = e3 - 32
	m.G0 = b
	bF = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e4
	bG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[334]))) = bG
	if bG == 0 {
		goto a
	}
	aL = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e6
	bH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[337]))) = bH
	if bH == 0 {
		goto a
	}
	bI = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[338])))
	bJ = m.G5
	bK = m.Env.PySlice_New(m, bJ, e7, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[339]))) = bK
	if bK == 0 {
		goto a
	}
	bL = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	bM = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[341]))) = bM
	if bM == 0 {
		goto a
	}
	bN = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e9
	bO = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[343]))) = bO
	if bO == 0 {
		goto a
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = fa
	fb = m.G1
	bP = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[344]))) = bP
	if bP == 0 {
		goto a
	}
	bQ = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[345])))
	bR = m.G5
	bS = m.Env.PySlice_New(m, bR, fc, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[346]))) = bS
	if bS == 0 {
		goto a
	}
	c = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	bT = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[351]))) = bT
	if bT == 0 {
		goto a
	}
	aM = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fj
	bU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[354]))) = bU
	if bU == 0 {
		goto a
	}
	bV = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fk
	bW = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[356]))) = bW
	if bW == 0 {
		goto a
	}
	d = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fn
	bX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[359]))) = bX
	if bX == 0 {
		goto a
	}
	e = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fq
	bY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[363]))) = bY
	if bY == 0 {
		goto a
	}
	aN = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fr
	bZ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	b0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[365]))) = b0
	if b0 == 0 {
		goto a
	}
	f = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fu
	b1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[368]))) = b1
	if b1 == 0 {
		goto a
	}
	aO = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fv
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	b3 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[369]))) = b3
	if b3 == 0 {
		goto a
	}
	aP = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	fw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fw
	b5 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[372]))) = b5
	if b5 == 0 {
		goto a
	}
	g = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fz
	b6 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[375]))) = b6
	if b6 == 0 {
		goto a
	}
	b7 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	b8 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[376]))) = b8
	if b8 == 0 {
		goto a
	}
	h = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fC
	b9 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[378]))) = b9
	if b9 == 0 {
		goto a
	}
	aR = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	fD = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fD
	cb = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[379]))) = cb
	if cb == 0 {
		goto a
	}
	i = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fG
	cc = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[383]))) = cc
	if cc == 0 {
		goto a
	}
	aS = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	cd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[386]))) = ce
	if ce == 0 {
		goto a
	}
	j = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fK
	cf = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[390]))) = cf
	if cf == 0 {
		goto a
	}
	aT = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fL
	ka = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ka
	cg = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[393]))) = cg
	if cg == 0 {
		goto a
	}
	k = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fO
	ch = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[394]))) = ch
	if ch == 0 {
		goto a
	}
	l = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fR
	ci = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[398]))) = ci
	if ci == 0 {
		goto a
	}
	n = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fU
	cj = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[400]))) = cj
	if cj == 0 {
		goto a
	}
	o = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fX
	ck = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[404]))) = ck
	if ck == 0 {
		goto a
	}
	p = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f0
	cl = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[405]))) = cl
	if cl == 0 {
		goto a
	}
	q = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f3
	cm = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[408]))) = cm
	if cm == 0 {
		goto a
	}
	aU = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	f4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f4
	co = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[410]))) = co
	if co == 0 {
		goto a
	}
	aV = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	cp = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	cq = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[411]))) = cq
	if cq == 0 {
		goto a
	}
	r = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f8
	cr = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[414]))) = cr
	if cr == 0 {
		goto a
	}
	cs = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	ct = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[416]))) = ct
	if ct == 0 {
		goto a
	}
	aX = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	f9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f9
	cv = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[417]))) = cv
	if cv == 0 {
		goto a
	}
	s = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gc
	cw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[421]))) = cw
	if cw == 0 {
		goto a
	}
	aY = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	gd = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gd
	cy = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[422]))) = cy
	if cy == 0 {
		goto a
	}
	t = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gg
	cz = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[425]))) = cz
	if cz == 0 {
		goto a
	}
	u = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gj
	cA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[427]))) = cA
	if cA == 0 {
		goto a
	}
	v = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gm
	cB = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[431]))) = cB
	if cB == 0 {
		goto a
	}
	aZ = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gn
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	cD = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[432]))) = cD
	if cD == 0 {
		goto a
	}
	w = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gr
	cE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[436]))) = cE
	if cE == 0 {
		goto a
	}
	a0 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cF
	gs = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gs
	cG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[439]))) = cG
	if cG == 0 {
		goto a
	}
	x = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gv
	cH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[442]))) = cH
	if cH == 0 {
		goto a
	}
	a1 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gw
	cI = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	cJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[444]))) = cJ
	if cJ == 0 {
		goto a
	}
	y = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gz
	cK = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[447]))) = cK
	if cK == 0 {
		goto a
	}
	z = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gC
	cL = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[450]))) = cL
	if cL == 0 {
		goto a
	}
	A = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gF
	cM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[452]))) = cM
	if cM == 0 {
		goto a
	}
	B = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gI
	cN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[454]))) = cN
	if cN == 0 {
		goto a
	}
	cO = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	cP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[455]))) = cP
	if cP == 0 {
		goto a
	}
	C = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gL
	cQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[457]))) = cQ
	if cQ == 0 {
		goto a
	}
	a3 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gM
	cR = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cR
	cS = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[460]))) = cS
	if cS == 0 {
		goto a
	}
	D = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gP
	cT = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[461]))) = cT
	if cT == 0 {
		goto a
	}
	a4 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cU
	gQ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gQ
	cV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[462]))) = cV
	if cV == 0 {
		goto a
	}
	a5 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	gR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gR
	cX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[463]))) = cX
	if cX == 0 {
		goto a
	}
	cY = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	cZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[464]))) = cZ
	if cZ == 0 {
		goto a
	}
	a7 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	gS = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gS
	c1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[465]))) = c1
	if c1 == 0 {
		goto a
	}
	E = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gV
	c2 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[466]))) = c2
	if c2 == 0 {
		goto a
	}
	F = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gY
	c3 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[469]))) = c3
	if c3 == 0 {
		goto a
	}
	c4 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	c5 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[471]))) = c5
	if c5 == 0 {
		goto a
	}
	a9 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c6
	gZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gZ
	c7 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[472]))) = c7
	if c7 == 0 {
		goto a
	}
	G = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g2
	c8 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[474]))) = c8
	if c8 == 0 {
		goto a
	}
	ba = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	g3 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g3
	da = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[475]))) = da
	if da == 0 {
		goto a
	}
	H = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g6
	db = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[477]))) = db
	if db == 0 {
		goto a
	}
	bb = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g7
	dc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	dd = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[479]))) = dd
	if dd == 0 {
		goto a
	}
	I = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ha
	de = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[482]))) = de
	if de == 0 {
		goto a
	}
	bc = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	hb = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hb
	dg = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[483]))) = dg
	if dg == 0 {
		goto a
	}
	J = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = he
	dh = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[485]))) = dh
	if dh == 0 {
		goto a
	}
	bd = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	hf = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hf
	dj = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[486]))) = dj
	if dj == 0 {
		goto a
	}
	K = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hi
	dk = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[487]))) = dk
	if dk == 0 {
		goto a
	}
	L = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hl
	dl = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[490]))) = dl
	if dl == 0 {
		goto a
	}
	N = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ho
	dm = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[491]))) = dm
	if dm == 0 {
		goto a
	}
	O = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hr
	dn = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[493]))) = dn
	if dn == 0 {
		goto a
	}
	be = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hs
	do = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	dp = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[494]))) = dp
	if dp == 0 {
		goto a
	}
	bf = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ht
	dq = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	dr = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[496]))) = dr
	if dr == 0 {
		goto a
	}
	bg = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	hu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hu
	dt = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[497]))) = dt
	if dt == 0 {
		goto a
	}
	du = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	dv = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[498]))) = dv
	if dv == 0 {
		goto a
	}
	bi = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dw
	hv = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hv
	dx = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[500]))) = dx
	if dx == 0 {
		goto a
	}
	P = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hy
	dy = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[503]))) = dy
	if dy == 0 {
		goto a
	}
	Q = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hB
	dz = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[505]))) = dz
	if dz == 0 {
		goto a
	}
	R = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hE
	dA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[507]))) = dA
	if dA == 0 {
		goto a
	}
	S = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hH
	dB = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[508]))) = dB
	if dB == 0 {
		goto a
	}
	T = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hK
	dC = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[511]))) = dC
	if dC == 0 {
		goto a
	}
	U = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hN
	dD = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[513]))) = dD
	if dD == 0 {
		goto a
	}
	bj = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(b))) = dE
	hO = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hO
	dF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[514]))) = dF
	if dF == 0 {
		goto a
	}
	bk = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dG
	hP = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hP
	dH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[515]))) = dH
	if dH == 0 {
		goto a
	}
	bl = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	hQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hQ
	dJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[516]))) = dJ
	if dJ == 0 {
		goto a
	}
	V = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hT
	dK = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[517]))) = dK
	if dK == 0 {
		goto a
	}
	bm = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hU
	dL = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dL
	dM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[518]))) = dM
	if dM == 0 {
		goto a
	}
	W = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hX
	dN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[520]))) = dN
	if dN == 0 {
		goto a
	}
	bn = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	hY = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hY
	dP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[521]))) = dP
	if dP == 0 {
		goto a
	}
	X = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h1
	dQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[523]))) = dQ
	if dQ == 0 {
		goto a
	}
	Y = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h4
	dR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[526]))) = dR
	if dR == 0 {
		goto a
	}
	Z = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h7
	dS = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[529]))) = dS
	if dS == 0 {
		goto a
	}
	aa = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ia
	dT = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[532]))) = dT
	if dT == 0 {
		goto a
	}
	ab = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = id
	dU = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[534]))) = dU
	if dU == 0 {
		goto a
	}
	ac = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ih
	dV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[535]))) = dV
	if dV == 0 {
		goto a
	}
	ad = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ik
	dW = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[539]))) = dW
	if dW == 0 {
		goto a
	}
	bo = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	il = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = il
	dY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[541]))) = dY
	if dY == 0 {
		goto a
	}
	ae = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = im
	in = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = in
	io = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = io
	dZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[542]))) = dZ
	if dZ == 0 {
		goto a
	}
	af = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ir
	d0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[544]))) = d0
	if d0 == 0 {
		goto a
	}
	ag = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = is
	it = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iu
	d1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[546]))) = d1
	if d1 == 0 {
		goto a
	}
	ah = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ix
	d2 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[547]))) = d2
	if d2 == 0 {
		goto a
	}
	bp = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(b))) = d3
	iy = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iy
	d4 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[548]))) = d4
	if d4 == 0 {
		goto a
	}
	ai = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iB
	d5 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[550]))) = d5
	if d5 == 0 {
		goto a
	}
	bq = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(b))) = d6
	iC = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iC
	d7 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[551]))) = d7
	if d7 == 0 {
		goto a
	}
	aj = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iF
	d8 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[554]))) = d8
	if d8 == 0 {
		goto a
	}
	ak = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iI
	d9 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[555]))) = d9
	if d9 == 0 {
		goto a
	}
	al = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iL
	ea = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[557]))) = ea
	if ea == 0 {
		goto a
	}
	am = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iO
	eb = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[559]))) = eb
	if eb == 0 {
		goto a
	}
	an = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iR
	ec = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[561]))) = ec
	if ec == 0 {
		goto a
	}
	br = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ed
	iS = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iS
	ee = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[564]))) = ee
	if ee == 0 {
		goto a
	}
	bs = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iT
	ef = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ef
	eg = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[566]))) = eg
	if eg == 0 {
		goto a
	}
	ao = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iW
	eh = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[567]))) = eh
	if eh == 0 {
		goto a
	}
	ap = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iZ
	ei = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[570]))) = ei
	if ei == 0 {
		goto a
	}
	aq = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i2
	ej = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[572]))) = ej
	if ej == 0 {
		goto a
	}
	ar = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i5
	ek = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[574]))) = ek
	if ek == 0 {
		goto a
	}
	as = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i8
	el = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[577]))) = el
	if el == 0 {
		goto a
	}
	bt = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b))) = em
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = em
	i9 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i9
	en = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[579]))) = en
	if en == 0 {
		goto a
	}
	at = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jc
	eo = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[580]))) = eo
	if eo == 0 {
		goto a
	}
	bu = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ep
	jd = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jd
	eq = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[581]))) = eq
	if eq == 0 {
		goto a
	}
	bv = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = je
	er = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = er
	es = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[582]))) = es
	if es == 0 {
		goto a
	}
	bw = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jf
	et = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	eu = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[583]))) = eu
	if eu == 0 {
		goto a
	}
	au = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ji
	ev = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[585]))) = ev
	if ev == 0 {
		goto a
	}
	av = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jl
	ew = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[587]))) = ew
	if ew == 0 {
		goto a
	}
	aw = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jo
	ex = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[589]))) = ex
	if ex == 0 {
		goto a
	}
	ax = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[590])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[591])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[592])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jr
	ey = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[593]))) = ey
	if ey == 0 {
		goto a
	}
	ay = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b))) = js
	jt = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ju
	ez = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[596]))) = ez
	if ez == 0 {
		goto a
	}
	az = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jx
	eA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[597]))) = eA
	if eA == 0 {
		goto a
	}
	aA = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[598])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[599])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jA
	eB = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[600]))) = eB
	if eB == 0 {
		goto a
	}
	eC = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	eD = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[601]))) = eD
	if eD == 0 {
		goto a
	}
	aB = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jD
	eE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[602]))) = eE
	if eE == 0 {
		goto a
	}
	aC = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jG
	eF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[605]))) = eF
	if eF == 0 {
		goto a
	}
	aD = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jJ
	eG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[606]))) = eG
	if eG == 0 {
		goto a
	}
	by = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jK
	eH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eH
	eI = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[607]))) = eI
	if eI == 0 {
		goto a
	}
	aE = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jN
	eJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[608]))) = eJ
	if eJ == 0 {
		goto a
	}
	aF = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jQ
	eK = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[610]))) = eK
	if eK == 0 {
		goto a
	}
	aG = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jT
	eL = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[611]))) = eL
	if eL == 0 {
		goto a
	}
	bz = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jU
	eM = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eM
	eN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[612]))) = eN
	if eN == 0 {
		goto a
	}
	bA = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eO
	jV = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jV
	eP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[613]))) = eP
	if eP == 0 {
		goto a
	}
	aH = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[615])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jY
	eQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[616]))) = eQ
	if eQ == 0 {
		goto a
	}
	aI = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[617])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j1
	eR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[619]))) = eR
	if eR == 0 {
		goto a
	}
	bB = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eS
	j2 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j2
	eT = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[620]))) = eT
	if eT == 0 {
		goto a
	}
	aJ = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j5
	eU = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[621]))) = eU
	if eU == 0 {
		goto a
	}
	eV = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	eW = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[622]))) = eW
	if eW == 0 {
		goto a
	}
	eX = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	eY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[623]))) = eY
	if eY == 0 {
		goto a
	}
	bE = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b))) = eZ
	j6 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j6
	e0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[624]))) = e0
	if e0 == 0 {
		goto a
	}
	aK = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j9
	e1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[625]))) = e1
	if e1 != 0 {
		e2 = 0
		goto b
	}
a:
	e2 = -1
b:
	m.G0 = b + 32
	return e2
}
func Fn7755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i6, b, ec, i7, bY, ed, cX, ee, cY, ef, cZ, i8, i9, c0, eg, c1 int32
	var eh, bZ, ja, jb, jc, c2, jd, je, ei, c3, c4, ej, jf, ek, el, c5 int32
	var a7, a8, jg, jh, ji, jj, em, r, g, aq, d, a9, en, b0, jk, jl int32
	var B, eo, ep, c6, ba, eq, jm, jn, er, es, b1, bB, et, eu, ev, ew int32
	var ex, ey, b2, jo, ez, ae, c7, T, eA, eB, eC, s, t, jp, jq, eD int32
	var bb, jr, c8, eE, c9, eF, da, eG, js, db, dc, eH, eI, jt, ju, jv int32
	var dd, eJ, eK, eL, eM, eN, eO, jw, eP, jx, eQ, jy, jz, af, bC, eR int32
	var eS, ag, Y, jA, eT, eU, ah, e, eV, eW, eX, eY, jB, eZ, jC, e0 int32
	var jD, jE, ar, e1, e2, e3, e4, de, b3, n, e5, e6, e7, jF, e8, jG int32
	var df, u, v, c, e9, jH, dg, fa, jI, C, dh, fb, jJ, f, fc, fd int32
	var fe, ff, fg, jK, jL, fh, jM, fi, jN, jO, as, fj, fk, di, fl, fm int32
	var dj, jP, b4, jQ, jR, jS, fn, jT, fo, fp, jU, jV, jW, jX, fq, fr int32
	var jY, fs, ft, jZ, fu, j0, fv, j1, fw, j2, j3, j4, j5, j6, j7, j8 int32
	var j9, ka, kb, dk, kc, fx, kd, fy, fz, fA, ke, fB, fC, kf, fD, kg int32
	var fE, fF, kh, ki, fG, kj, fH, fI, bD, bc, kk, kl, fJ, fK, km, fL int32
	var kn, fM, ko, fN, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, U int32
	var b5, kA, fO, b6, fP, kB, dl, kC, kD, kE, dm, b7, dn, fQ, fR, fS int32
	var fT, kF, fU, kG, fV, kH, kI, D, kJ, kK, fW, fX, b8, Z, fY, fZ int32
	var aa, do, kL, kM, kN, kO, kP, dp, kQ, kR, kS, kT, kU, kV, f0, bd int32
	var kW, f1, kX, kY, f2, kZ, k0, k1, k2, f3, b9, f4, f5, f6, f7, f8 int32
	var f9, be, bf, ga, gb, bg, dq, gc, gd, o, w, k3, k4, ge, gf, gg int32
	var k5, k6, k7, k8, gh, k9, gi, la, lb, E, gj, lc, ld, le, lf, gk int32
	var gl, ca, gm, gn, gp, dr, h, x, gq, gr, gs, lg, gt, lh, gu, y int32
	var z, li, ds, gv, lj, ab, dt, gw, lk, p, gx, gy, gz, gA, ll, gB int32
	var lm, gC, ln, lo, at, gD, gE, du, gF, gG, lp, lq, gH, cb, gI, lr int32
	var gJ, ls, lt, lu, dv, cc, gK, gL, gM, lv, gN, gO, lw, gP, lx, gQ int32
	var ly, lz, ac, lA, lB, gR, gS, ai, gT, gU, au, dw, lC, lD, lE, lF int32
	var lG, dx, lH, cd, gV, gW, gX, gY, gZ, g0, dy, dz, g1, lI, lJ, g2 int32
	var g3, lK, lL, lM, lN, g4, lO, g5, lP, lQ, j, aj, g6, k, lR, lS int32
	var lT, lU, lV, dA, lW, lX, lY, lZ, l4, l5, g7, bh, l6, g8, l7, g9 int32
	var l8, l9, ha, ma, mb, mc, md, hb, hc, hd, he, hf, hg, dB, ak, al int32
	var am, an, ao, bi, hh, hi, hj, hk, hl, hm, bE, bF, bG, bH, bI, hn int32
	var ce, cf, cg, ch, bJ, bK, bL, bM, bN, dC, ho, hp, hq, hr, bO, bP int32
	var dD, i, hs, me, mf, ht, hu, ci, hv, mg, hw, dE, hx, hy, bQ, mh int32
	var mi, mj, mk, dF, hz, hA, ml, mm, mn, cj, hB, dG, hC, hD, hE, dH int32
	var bR, bS, hF, hG, A, hH, hI, mo, dI, ap, bT, hJ, mp, mq, hK, hL int32
	var hM, hN, hO, l, V, hP, hQ, hR, hS, mr, hT, ms, hU, mt, mu, av int32
	var hV, hW, hX, hY, mv, hZ, mw, h0, mx, my, W, dJ, h1, h2, h3, h4 int32
	var mz, mA, mB, mC, X, h5, h6, mD, h7, mE, h8, mF, mG, F, h9, ia int32
	var ib, mH, mI, mJ, mK, ic, id, ie, ig, ih, mL, dK, dL, ii, ij, ik int32
	var ck, il, im, in, dM, mM, io, ip, mN, mO, mP, cl, iq, dN, dO, dP int32
	var cm, cn, co, cp, bj, bk, bl, bm, bn, bo, ir, is, aw, cq, cr, cs int32
	var ct, it, iu, iv, bU, G, H, I, q, J, K, L, N, O, P, Q int32
	var R, S, iw, ix, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, iy, iz, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, iA, iB, iC, iD, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, cu, cv, cw, cx, cy, cz, cA, cB, cC, iE int32
	var iF, cD, cE, cF, cG, cH, cI, cJ, aR, iG, iH, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, iI, d2, d3, d4, d5, d6, d7, d8, d9, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, iJ, iK, a1, ad, a2, a3, a4, a5, a6, iL, iM int32
	var iN, iO, iP, iQ, iR, iS, iT, iU, cS, iV, iW, cT, iX, iY, bV, cU int32
	var mQ, mR, mS, cV, iZ, i0, cW, i1, i2, i3, bW, bX int32
	var mT int64
	var mU, mV, i4, ea, mW, i5, eb, mX float64
	_, _, _, _, _, _, _ = jc, ka, kx, mk, mn, mP, mS
	i6 = m.G0
	b = i6 - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	ec = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[626])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i7
	mT = *(*int64)(unsafe.Add(a, uint32(ec)+uint32(_consts[627])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mT
	if l3 == 0 {
		goto ae
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bY < 0 {
		goto m
	}
	if bY == 0 {
		goto ae
	}
	ed = l1 + l2<<2
	switch l2 {
	case 0:
		goto a9
	case 1:
		goto af
	case 2:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ + 47207
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bZ + 21106
	ja = m.G13
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_Format(m, jb, bZ+104387, b+80)
	a = m.M
n:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cW == 0 {
		goto y
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < i1 {
		goto y
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = i2
	if i2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
y:
	i3 = m.G1
	Fn7649(m, i3+47167, 179, i3+1729)
	a = m.M
	bW = b
	bX = 0
o:
	m.G0 = bW + 176
	return bX
m:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cV == 0 {
		goto n
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < iZ {
		goto n
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = i0
	if i0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU + 47207
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU + 21106
	mQ = m.G13
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, cU+104387, b+112)
	a = m.M
	goto m
bc:
	bV = a7 + 2
	goto g
bd:
	bV = a7 + 3
	goto g
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aq = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto be
	}
	a9 = 0
	aS = a9
	aT = b
	aU = a9
	aV = a9
	aW = a9
	aX = aq
	aY = 180
	aZ = a9
	a0 = a9
e:
	iI = m.G1
	Fn7649(m, iI+47167, aY, iI+1729)
	a = m.M
	d2 = aS
	d3 = aT
	d4 = aU
	d5 = aV
	d6 = aW
	d7 = aX
	d8 = aZ
	d9 = a0
bf:
	if d5 == 0 {
		a1 = d2
		ad = d3
		a2 = d4
		a3 = d6
		a4 = d7
		a5 = d8
		a6 = d9
		goto z
	}
	cK = d2
	cL = d3
	cM = d4
	cN = d5
	cO = d6
	cP = d7
	cQ = d8
	cR = d9
bg:
	iJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < iJ {
		a1 = cK
		ad = cL
		a2 = cM
		a3 = cO
		a4 = cP
		a5 = cQ
		a6 = cR
		goto z
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = iK
	if iK != 0 {
		a1 = cK
		ad = cL
		a2 = cM
		a3 = cO
		a4 = cP
		a5 = cQ
		a6 = cR
		goto z
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	a1 = cK
	ad = cL
	a2 = cM
	a3 = cO
	a4 = cP
	a5 = cQ
	a6 = cR
z:
	if a6 == 0 {
		goto A
	}
	iL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iL {
		goto A
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iM
	if iM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
A:
	if a3 == 0 {
		goto B
	}
	iN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iN {
		goto B
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iO
	if iO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
B:
	if a5 == 0 {
		goto C
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iP {
		goto C
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iQ
	if iQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	if a1 == 0 {
		goto D
	}
	iR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iR {
		goto D
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iS
	if iS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	if a2 == 0 {
		goto E
	}
	iT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iT {
		goto E
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iU
	if iU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
E:
	cS = *(*int32)(unsafe.Add(a, uint32(ad)+152))
	if cS == 0 {
		goto F
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < iV {
		goto F
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = iW
	if iW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
F:
	cT = *(*int32)(unsafe.Add(a, uint32(ad)+156))
	if cT == 0 {
		bW = ad
		bX = a4
		goto o
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < iX {
		bW = ad
		bX = a4
		goto o
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = iY
	if iY != 0 {
		bW = ad
		bX = a4
		goto o
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	bW = ad
	bX = a4
	goto o
ag:
	ei = (2 - l2) & 3
	if ei == 0 {
		c5 = l2
		goto bh
	}
	c3 = l2
	c4 = b + 152 + l2<<2
	ej = ei
bi:
	jf = *(*int32)(unsafe.Add(a, uint32(c4)))
	if jf == 0 {
		bV = c3
		goto g
	}
	ek = c3 + 1
	el = ej + -1
	if el != 0 {
		c3 = ek
		c4 = c4 + 4
		ej = el
		goto bi
	}
	c5 = ek
bh:
	if uint32(l2+1) < 3 {
		goto p
	}
	a7 = c5
	a8 = b + 152 + c5<<2
bj:
	jg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if jg == 0 {
		bV = a7
		goto g
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	if jh != 0 {
		goto bk
	}
	bV = a7 + 1
	goto g
a9:
	c2 = 0
	jd = m.G1
	je = Fn7715(m, l3, ed, b+136, c2, b+152, l2, bY, jd+47207, c2)
	a = m.M
	if je < c2 {
		goto m
	}
	goto ag
ae:
	if l2 != 2 {
		goto bb
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eg {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eg + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eh {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eh + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c1
	goto p
af:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	ef = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ef {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ef + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cY
	cZ = 0
	i8 = m.G1
	i9 = Fn7715(m, l3, ed, b+136, cZ, b+152, l2, bY, i8+47207, cZ)
	a = m.M
	if i9 < cZ {
		goto m
	}
	if 1 < uint32(l2) {
		goto p
	}
	goto ag
ba:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ee {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ee + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cX
	goto af
bk:
	ji = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	if ji == 0 {
		goto bc
	}
	jj = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	if jj == 0 {
		goto bd
	}
	em = a7 + 4
	if em != 2 {
		a7 = em
		a8 = a8 + 16
		goto bj
	}
	goto p
be:
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < en {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = en + 1
bp:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	B = m.Env.PyObject_VectorcallMethod(m, jl, b+136, int32(-2147483647), b0)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eo {
		goto ah
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ep
	if ep != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	c6 = 180
	if B != 0 {
		goto bq
	}
	ba = 0
	et = ba
	eu = ba
	ev = ba
	ew = ba
	ex = ba
	ey = ba
br:
	b2 = 0
	G = et
	H = eu
	I = ev
	q = d
	J = ew
	K = c6
	L = ex
	N = ey
	O = b0
	P = b2
	Q = b2
	R = b2
	S = b2
b:
	iw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iw {
		goto ai
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ix
	if ix != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	dQ = G
	dR = H
	dS = I
	dT = O
	dU = J
	dV = K
	dW = L
	dX = N
	dY = P
	dZ = Q
	d0 = R
	d1 = S
bs:
	if dS == 0 {
		ax = dQ
		ay = dR
		az = dT
		aA = dU
		aB = dV
		aC = dW
		aD = dX
		aE = dY
		aF = dZ
		aG = d0
		aH = d1
		goto G
	}
	bp = dQ
	bq = dR
	br = dS
	bs = dT
	bt = dU
	bu = dV
	bv = dW
	bw = dX
	bx = dY
	by = dZ
	bz = d0
	bA = d1
H:
	iy = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iy {
		ax = bp
		ay = bq
		az = bs
		aA = bt
		aB = bu
		aC = bv
		aD = bw
		aE = bx
		aF = by
		aG = bz
		aH = bA
		goto G
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = iz
	if iz != 0 {
		ax = bp
		ay = bq
		az = bs
		aA = bt
		aB = bu
		aC = bv
		aD = bw
		aE = bx
		aF = by
		aG = bz
		aH = bA
		goto G
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	ax = bp
	ay = bq
	az = bs
	aA = bt
	aB = bu
	aC = bv
	aD = bw
	aE = bx
	aF = by
	aG = bz
	aH = bA
G:
	if aE == 0 {
		goto I
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iA {
		goto I
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iB
	if iB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
I:
	if aF == 0 {
		aI = ax
		aJ = ay
		aK = az
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aG
		aQ = aH
		goto h
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iC {
		aI = ax
		aJ = ay
		aK = az
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aG
		aQ = aH
		goto h
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iD
	if iD != 0 {
		aI = ax
		aJ = ay
		aK = az
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aG
		aQ = aH
		goto h
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aI = ax
	aJ = ay
	aK = az
	aL = aA
	aM = aB
	aN = aC
	aO = aD
	aP = aG
	aQ = aH
h:
	if aP == 0 {
		cD = aI
		cE = aJ
		cF = aK
		cG = aL
		cH = aM
		cI = aN
		cJ = aO
		aR = aQ
		goto J
	}
	cu = aI
	cv = aJ
	cw = aK
	cx = aL
	cy = aM
	cz = aN
	cA = aO
	cB = aP
	cC = aQ
bt:
	iE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iE {
		cD = cu
		cE = cv
		cF = cw
		cG = cx
		cH = cy
		cI = cz
		cJ = cA
		aR = cC
		goto J
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = iF
	if iF != 0 {
		cD = cu
		cE = cv
		cF = cw
		cG = cx
		cH = cy
		cI = cz
		cJ = cA
		aR = cC
		goto J
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	cD = cu
	cE = cv
	cF = cw
	cG = cx
	cH = cy
	cI = cz
	cJ = cA
	aR = cC
J:
	if aR == 0 {
		goto K
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iG {
		goto K
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iH
	if iH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
K:
	aS = cD
	aT = b
	aU = cE
	aV = cF
	aW = cG
	aX = aq
	aY = cH
	aZ = cI
	a0 = cJ
	goto e
aj:
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto ak
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eB
	if eB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	eC = 0
	s = eC
	t = eC
al:
	if c7 != 0 {
		goto bu
	}
	jp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jq = m.G37
	eD = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if jp != jq {
		goto bv
	}
	if eD <= bb {
		goto q
	}
	jr = *(*int32)(unsafe.Add(a, uint32(T)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(jr+bb<<2)))
	eE = *(*int32)(unsafe.Add(a, uint32(c8)))
	if eE < 1073741824 {
		da = c8
		eG = eE
		goto am
	}
	db = bb
	dc = c8
an:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = db + 1
	i = dc
bw:
	hs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	me = m.G32
	if hs == me {
		goto bx
	}
	mf = m.G37
	if hs != mf {
		goto by
	}
	ht = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ht != 2 {
		bQ = ht
		goto ao
	}
	hu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hv {
		hw = hu
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hv + 1
	mg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hw = mg
bz:
	dE = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(dE)))
	if hx <= 1073741823 {
		hD = hx
		hE = ci
		dH = dE
		goto ap
	}
	bR = ci
	bS = dE
aq:
	hF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hF {
		l = bR
		V = bS
		goto r
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hG
	if hG == 0 {
		hM = i
		hN = bR
		hO = bS
		goto ar
	}
	l = bR
	V = bS
r:
	if t == 0 {
		goto L
	}
	hP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hP {
		goto L
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hQ
	if hQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if s == 0 {
		goto M
	}
	hR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hR {
		goto M
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hS
	if hS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	mr = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[629])))
	ms = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if hU == 0 {
		goto bA
	}
	mt = m.T0[hU].(func(*base.Module, int32, int32) int32)(m, r, hT)
	a = m.M
	av = mt
bB:
	if av == 0 {
		goto as
	}
	hV = 0
	hW = m.Env.PySequence_Contains(m, av, l)
	a = m.M
	if hW < hV {
		dK = av
		dL = hV
		goto N
	}
	hX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hX {
		goto at
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hY
	if hY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
at:
	if hW == 1 {
		goto au
	}
	mv = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[630])))
	mw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(mw)+72))
	if h0 == 0 {
		goto bC
	}
	mx = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, r, hZ)
	a = m.M
	W = mx
bD:
	dJ = 0
	if W != 0 {
		goto bE
	}
	ii = 0
	ij = dJ
bF:
	ik = 0
	bj = V
	bk = l
	bl = ii
	bm = ik
	bn = ik
	bo = ij
O:
	ir = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ir {
		aw = bj
		cq = bl
		cr = bm
		cs = bn
		ct = bo
		goto P
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = is
	if is != 0 {
		aw = bj
		cq = bl
		cr = bm
		cs = bn
		ct = bo
		goto P
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aw = bj
	cq = bl
	cr = bm
	cs = bn
	ct = bo
P:
	it = 0
	if aw == it {
		goto Q
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iu {
		goto Q
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iv
	if iv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	bU = 0
	G = bU
	H = bU
	I = cq
	q = d
	J = bU
	K = c6
	L = bU
	N = bU
	O = it
	P = T
	Q = cr
	R = cs
	S = ct
	goto b
bG:
	jo = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jo)+112))
	if ez != 0 {
		c7 = ez
		T = b1
		goto aj
	}
	ae = 0
	G = ae
	H = ae
	I = B
	q = d
	J = ae
	K = c6
	L = ae
	N = ae
	O = b0
	P = b1
	Q = ae
	R = ae
	S = ae
	goto b
bq:
	eq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jm = m.G37
	if eq == jm {
		goto bH
	}
	jn = m.G32
	if eq != jn {
		goto bI
	}
bH:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = er + 1
bJ:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = es
	c7 = es
	T = B
	goto aj
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	b1 = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if b1 != 0 {
		goto bG
	}
	bB = 0
	et = bB
	eu = bB
	ev = B
	ew = bB
	ex = bB
	ey = bB
	goto br
R:
	if t == 0 {
		aw = s
		cq = cm
		cr = cn
		cs = co
		ct = cp
		goto P
	}
	bj = s
	bk = t
	bl = cm
	bm = cn
	bn = co
	bo = cp
	goto O
S:
	cm = 0
	cn = dN
	co = dO
	cp = dP
	goto R
s:
	iq = 0
	cm = i
	cn = iq
	co = iq
	cp = cl
	goto R
av:
	im = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < im {
		goto aw
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = in
	if in != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	dM = 0
	mM = Fn7734(m)
	a = m.M
	if mM == dM {
		goto bK
	}
	dN = ap
	dO = 0
	dP = dM
	goto S
as:
	ck = 0
	bj = V
	bk = l
	bl = ck
	bm = ck
	bn = ck
	bo = ck
	goto O
bL:
	ii = dK
	ij = dL
	goto bF
q:
	eJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eJ {
		goto ax
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eK
	if eK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	if t == 0 {
		goto T
	}
	eL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eL {
		goto T
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eM
	if eM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	if s == 0 {
		goto U
	}
	eN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eN {
		goto U
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eO
	if eO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	jw = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[631])))
	jx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if eQ == 0 {
		goto bM
	}
	jy = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, g, eP)
	a = m.M
	af = jy
bN:
	if af != 0 {
		goto bO
	}
	bC = 0
	aS = bC
	aT = b
	aU = bC
	aV = d
	aW = bC
	aX = aq
	aY = 181
	aZ = bC
	a0 = bC
	goto e
bu:
	eH = m.T0[c7].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if eH != 0 {
		i = eH
		goto bw
	}
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto q
	}
	jt = m.G27
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = Fn7741(m, eI, ju)
	a = m.M
	if jv != 0 {
		goto bP
	}
	dd = 0
	dN = dd
	dO = dd
	dP = dd
	goto S
am:
	*(*int32)(unsafe.Add(a, uint32(da))) = eG + 1
	js = *(*int32)(unsafe.Add(a, uint32(b)+168))
	db = js
	dc = da
	goto an
bv:
	if eD <= bb {
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(T+16+bb<<2)))
	eF = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < eF {
		db = bb
		dc = c9
		goto an
	}
	da = c9
	eG = eF
	goto am
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
bM:
	jz = m.Env.PyObject_GetAttr(m, g, eP)
	a = m.M
	af = jz
	goto bN
bO:
	eR = 181
	eS = 0
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		Y = 0
		G = Y
		H = Y
		I = Y
		q = af
		J = eS
		K = eR
		L = Y
		N = Y
		O = d
		P = Y
		Q = Y
		R = Y
		S = Y
		goto b
	}
	jA = m.Env.PyDict_Pop(m, d, af, b+136)
	a = m.M
	if jA != 0 {
		goto bQ
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eT {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = eT + 1
bR:
	e = ag
bS:
	eV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eV {
		goto ay
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eW
	if eW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ay:
	eX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eX {
		goto az
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eY
	if eY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	jB = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[632])))
	jC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if e0 == 0 {
		goto bT
	}
	jD = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, g, eZ)
	a = m.M
	ar = jD
bU:
	if ar != 0 {
		goto bV
	}
	bO = 0
	bP = 183
t:
	dD = 0
	aS = dD
	aT = b
	aU = bO
	aV = d
	aW = dD
	aX = aq
	aY = bP
	aZ = dD
	a0 = e
	goto e
bQ:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eU != 0 {
		e = eU
		goto bS
	}
	ah = 0
	G = ah
	H = ah
	I = ah
	q = af
	J = eS
	K = eR
	L = ah
	N = ah
	O = d
	P = ag
	Q = ah
	R = ah
	S = ah
	goto b
bT:
	jE = m.Env.PyObject_GetAttr(m, g, eZ)
	a = m.M
	ar = jE
	goto bU
bV:
	e1 = 0
	e2 = m.Env.PyDict_Contains(m, d, ar)
	a = m.M
	if e1 <= e2 {
		goto bW
	}
	ak = ar
	al = 183
	am = e
	an = e1
	ao = 0
d:
	bi = 0
	bp = bi
	bq = bi
	br = ak
	bs = d
	bt = bi
	bu = al
	bv = bi
	bw = am
	bx = an
	by = bi
	bz = bi
	bA = ao
	goto H
aA:
	hr = 0
	aS = hr
	aT = b
	aU = ho
	aV = d
	aW = hp
	aX = aq
	aY = hq
	aZ = hr
	a0 = e
	goto e
i:
	dC = 0
	bp = bJ
	bq = bK
	br = d
	bs = d
	bt = bL
	bu = bM
	bv = n
	bw = e
	bx = bN
	by = dC
	bz = dC
	bA = dC
	goto H
V:
	bJ = C
	bK = f
	bL = c
	bM = 191
	bN = 0
	goto i
u:
	aI = ce
	aJ = cf
	aK = d
	aL = h
	aM = cg
	aN = x
	aO = e
	aP = d
	aQ = ch
	goto h
aB:
	ce = ab
	cf = p
	cg = 201
	ch = hn
	goto u
j:
	cK = bE
	cL = b
	cM = bG
	cN = d
	cO = bH
	cP = bF
	cQ = bI
	cR = e
	goto bg
aC:
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
	bE = hh
	bF = hi
	bG = hj
	bH = hk
	bI = hl
	goto j
bW:
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e3 {
		goto aD
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e4
	if e4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aD:
	if e2 != 1 {
		goto bX
	}
	de = 0
	b3 = m.Env.PyList_New(m, de)
	a = m.M
	if b3 != 0 {
		goto bY
	}
	bO = de
	bP = 184
	goto t
bX:
	k8 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[633])))
	k9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if gi == 0 {
		goto bZ
	}
	la = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, g, gh)
	a = m.M
	E = la
b0:
	gj = 0
	if E != 0 {
		goto b1
	}
	bO = gj
	bP = 196
	goto t
bY:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		ho = de
		hp = b3
		hq = 186
		goto aA
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e5
	e6 = m.Env.PyDict_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e7 {
		e8 = e6
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e7 + 1
	jF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	e8 = jF
b2:
	jG = m.Env.PyDict_Size(m, d)
	a = m.M
	if e8 == jG {
		goto b3
	}
	ge = 0
	gf = e5
	gg = b3
b4:
	k5 = m.G1
	k6 = m.G6
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	m.Env.PyErr_SetString(m, k7, k5+38454)
	a = m.M
	bJ = ge
	bK = gf
	bL = gg
	bM = 187
	bN = 0
	goto i
b3:
	df = 0
	u = df
	v = df
	c = b3
	e9 = df
b5:
	jH = m.Env.PyDict_Next(m, d, b+168, b+136, b+172)
	a = m.M
	if jH == 0 {
		goto b6
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fa = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < fa {
		C = dg
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = fa + 1
	jI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	C = jI
b7:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fb = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < fb {
		f = dh
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = fb + 1
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	f = jJ
b8:
	if u == 0 {
		goto W
	}
	fc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fc {
		goto W
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fd
	if fd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	if v == 0 {
		goto X
	}
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fe {
		goto X
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ff
	if ff != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	if e9 == 0 {
		goto b9
	}
	fg = 0
	jK = m.Env.PyDict_SetItem(m, n, C, f)
	a = m.M
	if jK < fg {
		goto ca
	}
	o = c
	w = 1
a:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	k4 = m.Env.PyDict_Size(m, d)
	a = m.M
	if k3 == k4 {
		u = C
		v = f
		c = o
		e9 = w
		goto b5
	}
	ge = C
	gf = f
	gg = o
	goto b4
v:
	dq = 1
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if gc <= 1073741823 {
		goto cb
	}
	o = bg
	w = dq
	goto a
aE:
	bJ = C
	bK = f
	bL = c
	bM = 194
	bN = gb
	goto i
b6:
	fS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fS {
		goto aF
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fT
	if fT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	kF = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[634])))
	kG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kG)+72))
	if fV == 0 {
		goto cc
	}
	kH = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, g, fU)
	a = m.M
	D = kH
cd:
	if D != 0 {
		goto ce
	}
	aS = u
	aT = b
	aU = v
	aV = d
	aW = c
	aX = aq
	aY = 195
	aZ = n
	a0 = e
	goto e
b9:
	jL = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[632])))
	jM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jM)+72))
	if fi == 0 {
		goto cf
	}
	jN = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, g, fh)
	a = m.M
	as = jN
cg:
	if as != 0 {
		goto ch
	}
	bJ = C
	bK = f
	bL = c
	bM = 190
	bN = 0
	goto i
ca:
	bJ = C
	bK = f
	bL = c
	bM = 189
	bN = fg
	goto i
cf:
	jO = m.Env.PyObject_GetAttr(m, g, fh)
	a = m.M
	as = jO
	goto cg
ch:
	fj = 0
	fk = Fn7733(m, C, as)
	a = m.M
	if !(fj <= fk) {
		di = 0
		G = C
		H = f
		I = d
		q = as
		J = c
		K = 190
		L = n
		N = e
		O = d
		P = di
		Q = fj
		R = di
		S = di
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fl {
		goto aG
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fm
	if fm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aG:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fk == 0 {
		goto ci
	}
	jP = m.G23
	if dj != jP {
		goto cj
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jQ = m.G23
	if b4 != jQ {
		goto ck
	}
	mU = *(*float64)(unsafe.Add(a, uint32(f)+8))
	mV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	jR = m.Env.PyFloat_FromDouble(m, base.F64_add(mU, mV))
	a = m.M
	U = jR
c:
	if U != 0 {
		bg = U
		goto v
	}
cl:
	b5 = 0
	dQ = C
	dR = f
	dS = d
	dT = d
	dU = c
	dV = 191
	dW = n
	dX = e
	dY = b5
	dZ = b5
	d0 = b5
	d1 = b5
	goto bs
ci:
	kA = m.G37
	if dj != kA {
		goto cm
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fO <= b6 {
		goto aH
	}
	if b6 <= fO>>1 {
		goto aH
	}
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fP + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b6 + 1
	kB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kB+b6<<2))) = f
	o = c
	w = 0
	goto a
co:
	kz = m.Env.PyLong_FromSsize_t(m, fB+fy)
	a = m.M
	U = kz
	goto c
cp:
	ky = m.Env.PyNumber_InPlaceAdd(m, c, f)
	a = m.M
	U = ky
	goto c
Y:
	fJ = *(*int32)(unsafe.Add(a, uint32(dk)+48))
	if fJ == 0 {
		goto w
	}
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if fK == 0 {
		goto w
	}
	km = m.G34
	fL = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	if km != fL {
		U = fL
		goto c
	}
	kn = m.G34
	fM = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < fM {
		goto w
	}
	ko = m.G34
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = fN
	if fN != 0 {
		goto w
	}
	kp = m.G34
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 15659
	kq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+12))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kt
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kr
	ku = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 136
	kv = m.G13
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_Format(m, kw, ku+104640, b+64)
	a = m.M
	goto cl
Z:
	mX = *(*float64)(unsafe.Add(a, uint32(f)+8))
	kl = m.Env.PyFloat_FromDouble(m, base.F64_add(eb, mX))
	a = m.M
	U = kl
	goto c
cq:
	eb = base.F64_convert_i32_s(fH)
	goto Z
cr:
	i5 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(i5, float64(-1)) != 0 {
		eb = i5
		goto Z
	}
	kk = m.Env.PyErr_Occurred(m)
	a = m.M
	if kk != 0 {
		goto V
	}
	eb = float64(-1)
	goto Z
k:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bD + 1
	bg = bc
	goto v
cj:
	kb = m.G24
	if dj != kb {
		goto cp
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kc = m.G24
	if dk != kc {
		goto cs
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(fx) {
		goto ct
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fy = kd * (1 - fx&3)
	if fy != 0 {
		goto cu
	}
	fz = *(*int32)(unsafe.Add(a, uint32(f)))
	if fz < 1073741824 {
		bD = fz
		bc = f
		goto k
	}
	bg = f
	goto v
ck:
	jS = m.G24
	if b4 != jS {
		goto cv
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(fn) {
		goto cw
	}
	jT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fo = jT * (1 - fn&3)
	if fo != 0 {
		goto cx
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	if fp < 1073741824 {
		bD = fp
		bc = c
		goto k
	}
	o = c
	w = 1
	goto a
cv:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+87)))
	if jW&1 == 0 {
		goto aa
	}
	jX = m.G23
	fq = *(*int32)(unsafe.Add(a, uint32(jX)+48))
	if fq == 0 {
		goto aa
	}
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	if fr == 0 {
		goto aa
	}
	jY = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	U = jY
	goto c
ab:
	mW = *(*float64)(unsafe.Add(a, uint32(c)+8))
	jV = m.Env.PyFloat_FromDouble(m, base.F64_add(ea, mW))
	a = m.M
	U = jV
	goto c
cx:
	ea = base.F64_convert_i32_s(fo)
	goto ab
cw:
	i4 = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(i4, float64(-1)) != 0 {
		ea = i4
		goto ab
	}
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU == 0 {
		ea = float64(-1)
		goto ab
	}
	goto V
aa:
	fs = *(*int32)(unsafe.Add(a, uint32(b4)+48))
	if fs == 0 {
		goto x
	}
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ft == 0 {
		goto x
	}
	jZ = m.G34
	fu = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	if jZ != fu {
		U = fu
		goto c
	}
	j0 = m.G34
	fv = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < fv {
		goto x
	}
	j1 = m.G34
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = fw
	if fw != 0 {
		goto x
	}
	j2 = m.G34
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 15659
	j3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+12))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j4
	j7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 136
	j8 = m.G13
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, j7+104640, b+48)
	a = m.M
	goto V
cs:
	ki = m.G23
	if dk != ki {
		goto Y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(fG) {
		goto cr
	}
	kj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fH = kj * (1 - fG&3)
	if fH != 0 {
		goto cq
	}
	fI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= fI {
		bg = f
		goto v
	}
	bD = fI
	bc = f
	goto k
aI:
	kg = m.G24
	fE = *(*int32)(unsafe.Add(a, uint32(kg)+48))
	if fE == 0 {
		goto Y
	}
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	if fF == 0 {
		goto Y
	}
	kh = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	U = kh
	goto c
ct:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if kf&1 == 0 {
		goto aI
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if fD < 1073741824 {
		bD = fD
		bc = c
		goto k
	}
	o = c
	w = 1
	goto a
cu:
	fA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(fA) {
		goto aI
	}
	ke = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fB = ke * (1 - fA&3)
	if fB != 0 {
		goto co
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if fC < 1073741824 {
		bD = fC
		bc = c
		goto k
	}
	o = c
	w = 1
	goto a
cm:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	dm = 0
	b7 = m.Env.PyObject_VectorcallMethod(m, kE, b+136, int32(-2147483646), dm)
	a = m.M
	if b7 == dm {
		gb = dm
		goto aE
	}
	dn = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fQ {
		o = c
		w = dn
		goto a
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = fR
	if fR != 0 {
		o = c
		w = dn
		goto a
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	o = c
	w = dn
	goto a
aH:
	dl = 0
	kC = m.Env.PyList_Append(m, c, f)
	a = m.M
	if dl <= kC {
		o = c
		w = dl
		goto a
	}
	gb = dl
	goto aE
cc:
	kI = m.Env.PyObject_GetAttr(m, g, fU)
	a = m.M
	D = kI
	goto cd
ce:
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kK = m.G32
	if kJ != kK {
		goto cy
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fW {
		Z = c
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + 1
	Z = c
aJ:
	fY = 195
	fZ = 0
	aa = m.Env.PyDict_Copy(m, n)
	a = m.M
	if aa != 0 {
		goto cz
	}
	do = 0
	G = u
	H = v
	I = D
	q = Z
	J = c
	K = fY
	L = n
	N = e
	O = d
	P = do
	Q = fZ
	R = do
	S = do
	goto b
cy:
	fX = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if fX != 0 {
		Z = fX
		goto aJ
	}
	b8 = 0
	bp = u
	bq = v
	br = D
	bs = d
	bt = c
	bu = 195
	bv = n
	bw = e
	bx = b8
	by = b8
	bz = b8
	bA = b8
	goto H
cz:
	kL = m.G5
	if e != kL {
		goto cA
	}
	kM = m.G1
	kN = m.G13
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	m.Env.PyErr_SetString(m, kO, kM+49899)
	a = m.M
	kP = m.G5
	be = kP
	bf = fZ
l:
	ga = 0
	G = u
	H = v
	I = D
	q = Z
	J = c
	K = fY
	L = n
	N = be
	O = d
	P = aa
	Q = bf
	R = ga
	S = ga
	goto b
cA:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(dp)+84))
	kR = m.G38
	if dp == kR {
		goto aK
	}
	if kQ&536870912 != 0 {
		goto aK
	}
	kS = m.G38
	kT = m.Env.PyType_IsSubtype(m, dp, kS)
	a = m.M
	if kT == 0 {
		goto cB
	}
aK:
	kU = Fn7756(m, aa, e)
	a = m.M
	f0 = kU
cC:
	bd = 0
	if f0 < bd {
		be = e
		bf = bd
		goto l
	}
	kW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(kW)+64))
	if f1 == 0 {
		goto cD
	}
	kX = m.G1
	kY = m.Env.Py_EnterRecursiveCall(m, kX+8445)
	a = m.M
	if kY != 0 {
		be = e
		bf = bd
		goto l
	}
	f2 = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, D, Z, aa)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if f2 != 0 {
		b9 = f2
		goto aL
	}
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ != 0 {
		be = e
		bf = bd
		goto l
	}
	k0 = m.G1
	k1 = m.G18
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	m.Env.PyErr_SetString(m, k2, k0+40250)
	a = m.M
	be = e
	bf = bd
	goto l
cB:
	kV = Fn7757(m, aa, e)
	a = m.M
	f0 = kV
	goto cC
aL:
	f4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f6 {
		goto aN
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f7
	if f7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aN:
	f8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f8 {
		bE = u
		bF = b9
		bG = v
		bH = c
		bI = n
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f9
	if f9 == 0 {
		hh = u
		hi = b9
		hj = v
		hk = c
		hl = n
		hm = aa
		goto aC
	}
	bE = u
	bF = b9
	bG = v
	bH = c
	bI = n
	goto j
cD:
	f3 = m.Env.PyObject_Call(m, D, Z, aa)
	a = m.M
	if f3 == 0 {
		be = e
		bf = bd
		goto l
	}
	b9 = f3
	goto aL
cb:
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gd
	if gd != 0 {
		o = bg
		w = dq
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = bg
	w = dq
	goto a
bZ:
	lb = m.Env.PyObject_GetAttr(m, g, gh)
	a = m.M
	E = lb
	goto b0
b1:
	lc = m.G12
	if E == lc {
		goto aO
	}
	ld = m.G11
	if E == ld {
		goto aO
	}
	le = m.G5
	if E != le {
		goto cE
	}
aO:
	lf = m.G12
	gm = base.B2i32(E == lf)
cF:
	gn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gn {
		goto aP
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gp
	if gp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aP:
	if gm == 0 {
		goto cG
	}
	dr = 0
	h = m.Env.PyList_New(m, dr)
	a = m.M
	if h != 0 {
		goto cH
	}
	bO = dr
	bP = 197
	goto t
cE:
	gk = 0
	gl = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if gk <= gl {
		gm = gl
		goto cF
	}
	ca = 0
	aI = ca
	aJ = ca
	aK = d
	aL = ca
	aM = 196
	aN = ca
	aO = e
	aP = E
	aQ = gk
	goto h
cG:
	lN = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[634])))
	lO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if g5 == 0 {
		goto cI
	}
	lP = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, g, g4)
	a = m.M
	j = lP
cJ:
	aj = 206
	if j == 0 {
		bO = gj
		bP = aj
		goto t
	}
	g6 = 0
	k = m.Env.PyDict_Copy(m, d)
	a = m.M
	if k != 0 {
		goto cK
	}
	ak = j
	al = aj
	am = e
	an = 0
	ao = g6
	goto d
cH:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		ho = dr
		hp = h
		hq = 198
		goto aA
	}
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gq
	gr = m.Env.PyDict_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gs {
		gt = gr
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gs + 1
	lg = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gt = lg
cL:
	lh = m.Env.PyDict_Size(m, d)
	a = m.M
	if gt != lh {
		g2 = 0
		g3 = gq
		goto aQ
	}
	gu = 0
	y = gu
	z = gu
cM:
	li = m.Env.PyDict_Next(m, d, b+164, b+136, b+172)
	a = m.M
	if li == 0 {
		goto cN
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+136))
	gv = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gv {
		ab = ds
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gv + 1
	lj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ab = lj
cO:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gw = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gw {
		p = dt
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = gw + 1
	lk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	p = lk
cP:
	if y == 0 {
		goto ac
	}
	gx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gx {
		goto ac
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gy
	if gy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	if z == 0 {
		goto ad
	}
	gz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gz {
		goto ad
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gA
	if gA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	ll = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[633])))
	lm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if gC == 0 {
		goto cQ
	}
	ln = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, g, gB)
	a = m.M
	at = ln
cR:
	if at != 0 {
		goto cS
	}
	ce = ab
	cf = p
	cg = 200
	ch = 0
	goto u
aQ:
	lK = m.G1
	lL = m.G6
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	m.Env.PyErr_SetString(m, lM, lK+38454)
	a = m.M
	ce = g2
	cf = g3
	cg = 199
	ch = 0
	goto u
cT:
	g2 = ab
	g3 = p
	goto aQ
f:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lJ = m.Env.PyDict_Size(m, d)
	a = m.M
	if lI == lJ {
		y = ab
		z = p
		goto cM
	}
	goto cT
cN:
	gN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gN {
		goto aR
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gO
	if gO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aR:
	lw = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[634])))
	lx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(lx)+72))
	if gQ == 0 {
		goto cU
	}
	ly = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, g, gP)
	a = m.M
	ac = ly
cV:
	if ac != 0 {
		goto cW
	}
	aS = y
	aT = b
	aU = z
	aV = d
	aW = h
	aX = aq
	aY = 204
	aZ = x
	a0 = e
	goto e
cQ:
	lo = m.Env.PyObject_GetAttr(m, g, gB)
	a = m.M
	at = lo
	goto cR
cS:
	gD = 0
	gE = m.Env.PySequence_Contains(m, at, ab)
	a = m.M
	if !(gD <= gE) {
		du = 0
		G = ab
		H = p
		I = gD
		q = at
		J = h
		K = 200
		L = x
		N = e
		O = d
		P = du
		Q = du
		R = d
		S = du
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gF {
		goto aS
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gG
	if gG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aS:
	if gE != 1 {
		goto cX
	}
	lp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lq = m.G37
	if lp != lq {
		goto cY
	}
	gH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gH <= cb {
		goto aT
	}
	if cb <= gH>>1 {
		goto aT
	}
	gI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gI {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gI + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cb + 1
	lr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(lr+cb<<2))) = p
	goto f
cX:
	gM = 0
	lv = m.Env.PyDict_SetItem(m, x, ab, p)
	a = m.M
	if gM <= lv {
		goto f
	}
	ce = ab
	cf = p
	cg = 203
	ch = gM
	goto u
cY:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	dv = 0
	cc = m.Env.PyObject_VectorcallMethod(m, lu, b+136, int32(-2147483646), dv)
	a = m.M
	if cc == dv {
		hn = dv
		goto aB
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gK {
		goto f
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gL
	if gL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto f
aT:
	gJ = 0
	ls = m.Env.PyList_Append(m, h, p)
	a = m.M
	if gJ <= ls {
		goto f
	}
	hn = gJ
	goto aB
cU:
	lz = m.Env.PyObject_GetAttr(m, g, gP)
	a = m.M
	ac = lz
	goto cV
cW:
	lA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lB = m.G32
	if lA != lB {
		goto c0
	}
	gR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gR {
		ai = h
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gR + 1
	ai = h
aU:
	gT = 204
	gU = 0
	au = m.Env.PyDict_Copy(m, x)
	a = m.M
	if au != 0 {
		goto c1
	}
	dw = 0
	G = y
	H = z
	I = gU
	q = ai
	J = h
	K = gT
	L = x
	N = e
	O = d
	P = dw
	Q = dw
	R = ac
	S = dw
	goto b
c0:
	gS = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if gS != 0 {
		ai = gS
		goto aU
	}
	cu = y
	cv = z
	cw = d
	cx = h
	cy = 204
	cz = x
	cA = e
	cB = ac
	cC = 0
	goto bt
c1:
	lC = m.G5
	if e != lC {
		goto c2
	}
	lD = m.G1
	lE = m.G13
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	m.Env.PyErr_SetString(m, lF, lD+49899)
	a = m.M
	lG = m.G5
	dy = gU
	dz = lG
aV:
	g1 = 0
	G = y
	H = z
	I = dy
	q = ai
	J = h
	K = gT
	L = x
	N = dz
	O = d
	P = au
	Q = g1
	R = ac
	S = g1
	goto b
c2:
	dx = 0
	lH = Fn7758(m, au, e)
	a = m.M
	if lH < dx {
		dy = dx
		dz = e
		goto aV
	}
	cd = Fn7721(m, ac, ai, au)
	a = m.M
	if cd == 0 {
		dy = dx
		dz = e
		goto aV
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gV {
		goto aW
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gW
	if gW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aW:
	gX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gX {
		goto aX
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gY
	if gY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aX:
	gZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gZ {
		bE = y
		bF = cd
		bG = z
		bH = h
		bI = x
		goto j
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g0
	if g0 != 0 {
		bE = y
		bF = cd
		bG = z
		bH = h
		bI = x
		goto j
	}
	hh = y
	hi = cd
	hj = z
	hk = h
	hl = x
	hm = au
	goto aC
cI:
	lQ = m.Env.PyObject_GetAttr(m, g, g4)
	a = m.M
	j = lQ
	goto cJ
cK:
	lR = m.G5
	if e == lR {
		lS = m.G1
		lT = m.G13
		lU = *(*int32)(unsafe.Add(a, uint32(lT)))
		m.Env.PyErr_SetString(m, lU, lS+49899)
		a = m.M
		lV = m.G5
		ak = j
		al = aj
		am = lV
		an = k
		ao = g6
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(dA)+84))
	lX = m.G38
	if dA == lX {
		goto aY
	}
	if lW&536870912 != 0 {
		goto aY
	}
	lY = m.G38
	lZ = m.Env.PyType_IsSubtype(m, dA, lY)
	a = m.M
	if lZ == 0 {
		goto c3
	}
aY:
	l4 = Fn7756(m, k, e)
	a = m.M
	g7 = l4
c4:
	bh = 0
	if g7 < bh {
		ak = j
		al = aj
		am = e
		an = k
		ao = bh
		goto d
	}
	l6 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[636])))
	l7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(l7)+64))
	if g9 == 0 {
		goto c5
	}
	l8 = m.G1
	l9 = m.Env.Py_EnterRecursiveCall(m, l8+8445)
	a = m.M
	if l9 != 0 {
		ak = j
		al = aj
		am = e
		an = k
		ao = bh
		goto d
	}
	ha = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, j, g8, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ha != 0 {
		hc = ha
		goto aZ
	}
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma != 0 {
		ak = j
		al = aj
		am = e
		an = k
		ao = bh
		goto d
	}
	mb = m.G1
	mc = m.G18
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	m.Env.PyErr_SetString(m, md, mb+40250)
	a = m.M
	ak = j
	al = aj
	am = e
	an = k
	ao = bh
	goto d
c3:
	l5 = Fn7757(m, k, e)
	a = m.M
	g7 = l5
	goto c4
aZ:
	hd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hd {
		goto a0
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = he
	if he != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a0:
	hf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hf {
		goto a1
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hg
	if hg != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a1:
	dB = 0
	d2 = dB
	d3 = b
	d4 = 0
	d5 = d
	d6 = dB
	d7 = hc
	d8 = dB
	d9 = e
	goto bf
c5:
	hb = m.Env.PyObject_Call(m, j, g8, k)
	a = m.M
	if hb == 0 {
		ak = j
		al = aj
		am = e
		an = k
		ao = bh
		goto d
	}
	hc = hb
	goto aZ
ar:
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
	l = hN
	V = hO
	goto r
by:
	A = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if A != 0 {
		goto c6
	}
	cl = 0
	goto s
ap:
	*(*int32)(unsafe.Add(a, uint32(dH))) = hD + 1
	bR = hE
	bS = dH
	goto aq
c7:
	cj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hB {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hB + 1
c8:
	dG = *(*int32)(unsafe.Add(a, uint32(i)+20))
	hC = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741824 <= hC {
		bR = cj
		bS = dG
		goto aq
	}
	hD = hC
	hE = cj
	dH = dG
	goto ap
ao:
	if bQ < 3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mh = m.G1
	mi = m.G26
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_Format(m, mj, mh+104471, b)
	a = m.M
	cl = 0
	goto s
bx:
	hy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hy == 2 {
		goto c7
	}
	bQ = hy
	goto ao
c9:
	dF = 0
	if bQ < dF {
		cl = dF
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ
	hz = m.G1
	if bQ == 1 {
		goto da
	}
	hA = 21106
db:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hz + hA
	ml = m.G26
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_Format(m, mm, hz+41674, b+16)
	a = m.M
	cl = dF
	goto s
da:
	hA = 104795
	goto db
c6:
	hH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hH {
		goto a2
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hI
	if hI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a2:
	mo = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(mo)+112))
	ap = m.T0[dI].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ap == 0 {
		il = 0
		goto av
	}
	bT = m.T0[dI].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bT == 0 {
		il = 1
		goto av
	}
	hJ = 0
	mp = m.T0[dI].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	mq = Fn7744(m, mp)
	a = m.M
	if mq < hJ {
		cm = hJ
		cn = ap
		co = bT
		cp = A
		goto R
	}
	hK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hK {
		l = ap
		V = bT
		goto r
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hL
	if hL != 0 {
		l = ap
		V = bT
		goto r
	}
	hM = A
	hN = ap
	hO = bT
	goto ar
bA:
	mu = m.Env.PyObject_GetAttr(m, r, hT)
	a = m.M
	av = mu
	goto bB
N:
	goto bL
au:
	mL = m.Env.PyDict_SetItem(m, d, l, V)
	a = m.M
	if mL == 0 {
		s = V
		t = l
		goto al
	}
	goto as
bC:
	my = m.Env.PyObject_GetAttr(m, r, hZ)
	a = m.M
	W = my
	goto bD
bE:
	h1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+52))
	h3 = *(*int32)(unsafe.Add(a, uint32(h1)+56))
	if h3 == 0 {
		goto a3
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	if h4 == 0 {
		goto a3
	}
	mz = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, W, l)
	a = m.M
	X = mz
a4:
	if X == 0 {
		dK = W
		dL = dJ
		goto N
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h5 {
		goto a5
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h6
	if h6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a5:
	mD = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[637])))
	mE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if h8 == 0 {
		goto dc
	}
	mF = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, X, h7)
	a = m.M
	F = mF
dd:
	if F != 0 {
		goto de
	}
	h9 = 0
	bj = V
	bk = l
	bl = h9
	bm = h9
	bn = X
	bo = dJ
	goto O
a3:
	if h2 == 0 {
		goto df
	}
	mA = *(*int32)(unsafe.Add(a, uint32(h2)+12))
	if mA != 0 {
		mB = Fn7653(m, W, l)
		a = m.M
		X = mB
		goto a4
	}
df:
	mC = Fn7654(m, W, l)
	a = m.M
	X = mC
	goto a4
dc:
	mG = m.Env.PyObject_GetAttr(m, X, h7)
	a = m.M
	F = mG
	goto dd
de:
	ia = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ia {
		goto a6
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ib
	if ib != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a6:
	mH = m.G12
	if F == mH {
		goto a7
	}
	mI = m.G11
	if F == mI {
		goto a7
	}
	mJ = m.G5
	if F != mJ {
		goto dg
	}
a7:
	mK = m.G12
	ie = base.B2i32(F == mK)
dh:
	ig = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ig {
		goto a8
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ih
	if ih != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a8:
	if ie == 0 {
		s = V
		t = l
		goto al
	}
	goto au
dg:
	ic = 0
	id = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if id < ic {
		dK = F
		dL = ic
		goto N
	}
	ie = id
	goto dh
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = il
	io = m.G1
	if ap != 0 {
		goto di
	}
	ip = 21106
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = io + ip
	mN = m.G26
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, io+41674, b+32)
	a = m.M
	dN = ap
	dO = 0
	dP = dM
	goto S
di:
	ip = 104795
	goto dj
}
func Fn8108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bG, eG, b, c, eH, eI, bH, eJ, eK, eL, aa, bI, eM, eN, bJ, bK int32
	var at, eO, bL, ab, bM, bN, bO, bP, bQ, bR, aS, eP, eQ, aT, d, v int32
	var aU, t, eR, eS, bS, eT, aV, bT, aW, bU, bV, aX, aY, bW, bX, eU int32
	var eV, eW, bY, bZ, b0, b1, eX, T, b2, au, b3, b4, b5, eY, aZ, eZ int32
	var ac, b6, b7, e0, e1, e2, b8, w, e3, b9, ca, cb, ad, e4, e5, e6 int32
	var e7, cc, cd, x, av, e8, ce, e9, a0, fa, ae, cf, cg, fb, fc, fd int32
	var ch, n, fe, ff, a1, a2, ci, cj, ck, cl, U, cm, cn, y, fg, fh int32
	var z, co, af, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var a3, cC, cD, aw, cE, cF, fi, cG, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, ag, V, ah, fv, fw, ai, a4, cH, cI, a5, fx, fy int32
	var aj, cJ, cK, ak, cL, cM, cN, j, ax, cO, fz, fA, e, cP, cQ, A int32
	var W, f, cR, fB, ay, fC, fD, fE, cS, fF, cT, cU, fG, fH, fI, fJ int32
	var cV, cW, fK, cX, cY, fL, cZ, c0, a6, a7, fM, c1, fN, c2, fO, c3 int32
	var az, aA, fP, fQ, fR, fS, fT, fU, fV, fW, fX, a8, fY, c4, fZ, c5 int32
	var c6, c7, f0, c8, c9, f1, f2, da, f3, db, dc, f4, f5, dd, f6, de int32
	var df, f7, f8, dg, dh, f9, di, dj, a9, ba, ga, dk, gb, dl, gc, dm int32
	var aB, aC, gd, ge, gf, gg, gh, gi, gj, gk, gl, l, dn, gm, gn, do int32
	var dp, dq, aD, dr, ds, bb, dt, gp, bc, aE, bd, du, al, aF, dv, dw int32
	var dx, gq, dy, be, gr, dz, gs, gt, u, B, bf, dA, gu, bg, gv, am int32
	var dB, dC, gw, gx, gy, dD, C, dE, bh, dF, dG, dH, dI, dJ, gz, bi int32
	var gA, an, dK, dL, gB, gC, gD, dM, k, gE, dN, bj, gF, dO, gG, gH int32
	var o, aG, bk, gI, dP, gJ, dQ, gK, gL, X, dR, dS, dT, gM, gN, bl int32
	var bm, dU, dV, dW, dX, dY, ao, dZ, Y, gO, gP, d0, ap, d1, d2, d3 int32
	var d4, d5, d6, bn, d7, d8, d9, bo, ea, eb, ec, aH, ed, ee, bp, gQ int32
	var gR, p, gS, ef, bq, gT, eg, gU, gV, Z, gW, gX, aq, ar, eh, ei int32
	var br, bs, ej, ek, aI, D, as, aJ, gY, gZ, el, em, en, eo, ep, bt int32
	var eq, q, r, s, bu, g, h, i, bv, bw, bx, by, bz, bA, bB, E int32
	var F, G, H, I, J, K, aK, aL, aM, aN, aO, aP, aQ, er, es, L int32
	var N, O, P, Q, R, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, S int32
	var g0, eD, aR, g1, bC, bD int32
	var g2 int64
	var g3, g4, eE, bE, g5, eF, bF, g6 float64
	_, _ = fW, gk
	bG = 0
	eG = m.G0
	b = eG - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eH {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	default:
		bC = b
		bD = bG
	}
J:
	m.G0 = bC + 64
	return bD
m:
	g1 = *(*int32)(unsafe.Add(a, uint32(aR)+60))
	bC = aR
	bD = g1
	goto J
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7992(m, l0)
	a = m.M
	aR = b
	goto m
d:
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if g0 == 0 {
		goto g
	}
	eD = m.G1
	Fn8100(m)
	a = m.M
	Fn7978(m, eD+13094, S, eD+1015)
	a = m.M
	goto g
h:
	if L == 0 {
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < et {
		goto n
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eu
	if eu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if O == 0 {
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ev {
		goto o
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ew
	if ew != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	if P == 0 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ex {
		goto p
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ey
	if ey != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if Q == 0 {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ez {
		goto q
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eA
	if eA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if R == 0 {
		S = N
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eB {
		S = N
		goto d
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eC
	if eC != 0 {
		S = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = N
	goto d
K:
	er = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < er {
		L = aK
		N = aL
		O = aN
		P = aO
		Q = aP
		R = aQ
		goto h
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = es
	if es != 0 {
		L = aK
		N = aL
		O = aN
		P = aO
		Q = aP
		R = aQ
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	L = aK
	N = aL
	O = aN
	P = aO
	Q = aP
	R = aQ
	goto h
e:
	if G == 0 {
		L = E
		N = F
		O = H
		P = I
		Q = J
		R = K
		goto h
	}
	aK = E
	aL = F
	aM = G
	aN = H
	aO = I
	aP = J
	aQ = K
	goto K
r:
	E = 0
	F = bw
	G = bx
	H = by
	I = bz
	J = bA
	K = bB
	goto e
a:
	bv = 0
	bw = g
	bx = h
	by = bv
	bz = bv
	bA = bv
	bB = i
	goto r
s:
	aU = b + 32 | 4
	t = aT
L:
	if v != 0 {
		goto aA
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eS = m.G37
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eR != eS {
		goto aB
	}
	if bS <= t {
		goto i
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(eT+t<<2)))
	bT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if bT < 1073741824 {
		bV = bT
		aX = aV
		goto M
	}
	aY = aV
N:
	T = t + 1
	b2 = aY
aC:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b2
	if au == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b3 {
		goto t
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b4
	if b4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	b5 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[638])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[639])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aZ, eZ)
	a = m.M
	if ac == 0 {
		goto aD
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b6 {
		w = ac
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b6 + 1
	w = ac
O:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = m.Env.PyObject_IsInstance(m, e3, w)
	a = m.M
	if b9 != -1 {
		goto aE
	}
	q = w
	r = 103
	s = 0
b:
	bu = 0
	E = q
	F = r
	G = d
	H = bu
	I = bu
	J = bu
	K = s
	goto e
u:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aT = eQ
	d = aS
	v = eP
	goto s
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bR
	if l2 != 0 {
		aS = bQ
		goto u
	}
	g = 114
	h = bQ
	i = bR
	goto a
ay:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bP
	if l2 != 0 {
		aS = bO
		goto u
	}
	g = 112
	h = bO
	i = bP
	goto a
ax:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	if l2 != 0 {
		aS = bM
		goto u
	}
	g = 110
	h = bM
	i = bN
	goto a
aw:
	eI = m.G5
	if l2 == eI {
		goto aF
	}
	bH = 99
	if l2 == 0 {
		S = bH
		goto d
	}
	eJ = m.G1
	eK = m.G13
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	m.Env.PyErr_SetString(m, eL, eJ+29677)
	a = m.M
	S = bH
	goto d
aF:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eM = m.G37
	if bI == eM {
		goto aG
	}
	eN = m.G32
	if bI != eN {
		goto aH
	}
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bJ {
		bK = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ + 1
	bK = 0
aI:
	aT = 0
	d = aa
	v = bK
	goto s
aH:
	at = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	if at == 0 {
		S = 102
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eO)+112))
	if bL != 0 {
		aT = -1
		d = at
		v = bL
		goto s
	}
	ab = 0
	aK = ab
	aL = 102
	aM = at
	aN = ab
	aO = ab
	aP = ab
	aQ = ab
	goto K
P:
	g = 103
	h = d
	i = 0
	goto a
Q:
	q = B
	r = eq
	s = 0
	goto b
R:
	bt = 0
	E = B
	F = bf
	G = d
	H = u
	I = bt
	J = bt
	K = bt
	goto e
aJ:
	q = B
	r = 110
	s = 0
	goto b
i:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		goto g
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = b1 + 1
	goto g
aA:
	bW = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bW != 0 {
		T = t
		b2 = bW
		goto aC
	}
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto i
	}
	eU = m.G27
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = Fn8005(m, bX, eV)
	a = m.M
	if eW != 0 {
		goto aK
	}
	g = 102
	h = d
	i = 0
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(aX))) = bV + 1
	aY = aX
	goto N
aB:
	if bS <= t {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+16+t<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bU {
		aY = aW
		goto N
	}
	bV = bU
	aX = aW
	goto M
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aD:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aL
	}
	e0 = m.G17
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, b7, e1)
	a = m.M
	if e2 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	b8 = Fn7981(m, aZ)
	a = m.M
	if b8 == 0 {
		goto P
	}
	w = b8
	goto O
aE:
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	if b9 == 0 {
		goto aM
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e4 = m.G12
	if ad == e4 {
		goto U
	}
	e5 = m.G11
	if ad == e5 {
		goto U
	}
	e6 = m.G5
	if ad != e6 {
		goto aN
	}
U:
	e7 = m.G12
	cN = base.B2i32(ad == e7)
aO:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if cN == 0 {
		goto aP
	}
	if 1073741823 < ax {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
aQ:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cO
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	e = m.Env.PyObject_VectorcallMethod(m, fA, b+32, int32(-2147483647), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		goto V
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	A = 0
	W = 105
	if e == A {
		g = W
		h = d
		i = A
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fB = m.G23
	if cR != fB {
		goto aR
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fC = m.G23
	if ay != fC {
		goto aS
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	g4 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fD = m.Env.PyFloat_FromDouble(m, base.F64_add(g3, g4))
	a = m.M
	l = fD
c:
	if l == 0 {
		q = e
		r = W
		s = A
		goto b
	}
	dt = l
aT:
	gp = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = dt
	bd = gp
aU:
	if 1073741823 < bd {
		al = aE
		goto j
	}
	du = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du != 0 {
		al = aE
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	al = aE
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	if aF == 0 {
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dv {
		goto f
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dw
	if dw != 0 {
		goto f
	}
	dx = aF
aV:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
f:
	gq = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[641])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(be)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if dz == 0 {
		goto aW
	}
	gs = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, be, dy)
	a = m.M
	u = gs
aX:
	B = 0
	bf = 109
	if u == B {
		eq = bf
		goto Q
	}
	dA = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[638])))
	bg = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[642])))
	gv = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bg, gv)
	a = m.M
	if am == 0 {
		goto aY
	}
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		C = am
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dB + 1
	C = am
W:
	dE = m.Env.PyObject_IsInstance(m, u, C)
	a = m.M
	if dE != -1 {
		goto aZ
	}
	bh = 0
	E = C
	F = bf
	G = d
	H = u
	I = bh
	J = bh
	K = bh
	goto e
X:
	goto aJ
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	t = T
	goto L
a0:
	bp = 112
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[643])))
	p = Fn7970(m, gR)
	a = m.M
	if p == 0 {
		eq = bp
		goto Q
	}
	gS = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[641])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if eg == 0 {
		goto a1
	}
	gU = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, bq, ef)
	a = m.M
	Z = gU
a2:
	if Z == 0 {
		q = B
		r = bp
		s = p
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gX = m.G22
	if gW == gX {
		goto a3
	}
	aI = -2147483645
	D = p
	as = 0
	aJ = aU
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	gY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	el = Fn7984(m, D, aJ, aI, 0)
	a = m.M
	Fn7958(m, as)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < em {
		goto Y
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = en
	if en != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	eo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eo {
		goto Z
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ep
	if ep != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	if el != 0 {
		goto a4
	}
	g = bp
	h = d
	i = 0
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ed {
		goto w
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ee
	if ee != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aR = b
	goto m
aa:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	t = T
	goto L
aM:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if e8&2 == 0 {
		goto a6
	}
	ce = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[638])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[644])))
	fa = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, e9, a0, fa)
	a = m.M
	if ae == 0 {
		goto a7
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		n = ae
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf + 1
	n = ae
ab:
	fe = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ff = m.G22
	if fe == ff {
		goto a8
	}
	U = n
	cm = -2147483646
	cn = aU
	y = 0
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	g2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = base.I64_rotl(g2, int64(32))
	fh = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[645])))
	if z == 0 {
		cw = U
		cx = y
		goto ba
	}
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = co + 1
bb:
	af = m.Env.PyObject_Vectorcall(m, U, cn, cm, z)
	a = m.M
	if y == 0 {
		goto x
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cp {
		goto x
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cq
	if cq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cr {
		goto ac
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto ad
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	if af != 0 {
		goto bc
	}
	cv = 0
	cw = cv
	cx = cv
ba:
	cy = 0
	bw = 114
	bx = d
	by = cw
	bz = cy
	bA = cy
	bB = cx
	goto r
aN:
	cc = 0
	cd = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if cc <= cd {
		cN = cd
		goto aO
	}
	g = 104
	h = d
	i = cc
	goto a
y:
	g = 114
	h = d
	i = 0
	goto a
a6:
	fi = m.G25
	if av != fi {
		goto bd
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		V = x
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cG + 1
	fj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = fj
z:
	if ag != 0 {
		V = ag
		goto ae
	}
	g = 116
	h = d
	i = 0
	goto a
a7:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto be
	}
	fb = m.G17
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, cg, fc)
	a = m.M
	if fd == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ch = Fn7981(m, a0)
	a = m.M
	if ch == 0 {
		goto y
	}
	n = ch
	goto ab
a8:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ci {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ci + 1
bf:
	cj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cj {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cj + 1
bg:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	U = a1
	cm = 3
	cn = b + 32
	y = a2
	goto a9
bc:
	cz = Fn8109(m, l0, af, b+60)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	if cz == 1 {
		goto bh
	}
	if cz != 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cD
	if cD == 0 {
		ec = a3
		goto aa
	}
	goto k
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cE {
		goto A
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cF
	if cF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aR = b
	goto m
ae:
	ah = 116
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[646])))
	ai = m.Env.PyUnicode_Concat(m, fw, V)
	a = m.M
	if ai != 0 {
		goto bi
	}
	a4 = 0
	bw = ah
	bx = d
	by = a4
	bz = V
	bA = a4
	bB = a4
	goto r
bd:
	fk = m.G24
	if av == fk {
		fl = m.G24
		fm = *(*int32)(unsafe.Add(a, uint32(fl)+44))
		fn = m.T0[fm].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		ag = fn
		goto z
	}
	fo = m.G23
	if av == fo {
		fp = m.G23
		fq = *(*int32)(unsafe.Add(a, uint32(fp)+44))
		fr = m.T0[fq].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		ag = fr
		goto z
	}
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[647])))
	fu = m.Env.PyObject_Format(m, x, ft)
	a = m.M
	ag = fu
	goto z
bi:
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cH {
		goto ah
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cI
	if cI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	fx = m.G6
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	aj = Fn7984(m, fy, b+36, -2147483647, a5)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cJ {
		goto ai
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cK
	if cK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ai:
	if aj == 0 {
		g = ah
		h = d
		i = a5
		goto a
	}
	ak = 0
	Fn8016(m, aj, ak, ak)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cL {
		g = ah
		h = d
		i = ak
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cM
	if cM != 0 {
		g = ah
		h = d
		i = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	g = ah
	h = d
	i = ak
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	aE = e
	bd = bc
	goto aU
l:
	dt = f
	goto aT
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = bb + 1
	goto l
aP:
	if 1073741823 < ax {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
bj:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	do = m.Env.PyObject_VectorcallMethod(m, gn, b+32, int32(-2147483647), dn)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto ak
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	if do != 0 {
		goto bk
	}
	g = 107
	h = d
	i = 0
	goto a
aR:
	fX = m.G24
	if cR != fX {
		goto bl
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fY = m.G24
	if a8 != fY {
		goto bm
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(c4) {
		goto bn
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c5 = fZ * (1 - c4&3)
	if c5 != 0 {
		goto bo
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c6 <= 1073741823 {
		goto bp
	}
	al = e
	goto j
aS:
	fE = m.G24
	if ay != fE {
		goto bq
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cS) {
		goto br
	}
	fF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cT = fF * (1 - cS&3)
	if cT != 0 {
		goto bs
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if cU < 1073741824 {
		bb = cU
		goto B
	}
	goto l
bq:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if fI&1 == 0 {
		goto C
	}
	fJ = m.G23
	cV = *(*int32)(unsafe.Add(a, uint32(fJ)+48))
	if cV == 0 {
		goto C
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if cW == 0 {
		goto C
	}
	fK = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	l = fK
	goto c
D:
	g5 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fH = m.Env.PyFloat_FromDouble(m, base.F64_add(bE, g5))
	a = m.M
	l = fH
	goto c
bs:
	bE = base.F64_convert_i32_s(cT)
	goto D
br:
	eE = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(eE, float64(-1)) != 0 {
		bE = eE
		goto D
	}
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		bE = float64(-1)
		goto D
	}
	q = e
	r = W
	s = A
	goto b
C:
	cX = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	if cX == 0 {
		goto al
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cY == 0 {
		goto al
	}
	fL = m.G34
	cZ = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if fL != cZ {
		l = cZ
		goto c
	}
	c0 = 4
	a6 = e + c0
	a7 = f + c0
	fM = m.G34
	c1 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < c1 {
		az = a7
		aA = a6
		goto E
	}
	fN = m.G34
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = c2
	if c2 != 0 {
		az = a7
		aA = a6
		goto E
	}
	fO = m.G34
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
	az = a7
	aA = a6
E:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 43
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(az)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fQ
	fT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	fU = m.G13
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, fT+104640, b)
	a = m.M
	q = e
	r = W
	s = A
	goto b
al:
	c3 = 4
	az = f + c3
	aA = e + c3
	goto E
bl:
	gl = m.Env.PyNumber_Add(m, f, e)
	a = m.M
	l = gl
	goto c
F:
	dg = *(*int32)(unsafe.Add(a, uint32(a8)+48))
	if dg == 0 {
		goto am
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if dh == 0 {
		goto am
	}
	f9 = m.G34
	di = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if f9 != di {
		l = di
		goto c
	}
	dj = 4
	a9 = e + dj
	ba = f + dj
	ga = m.G34
	dk = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < dk {
		aB = ba
		aC = a9
		goto G
	}
	gb = m.G34
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = dl
	if dl != 0 {
		aB = ba
		aC = a9
		goto G
	}
	gc = m.G34
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	aB = ba
	aC = a9
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 43
	gd = *(*int32)(unsafe.Add(a, uint32(aC)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(aB)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ge
	gh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	gi = m.G13
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, gh+104640, b+16)
	a = m.M
	q = e
	r = W
	s = A
	goto b
bm:
	f5 = m.G23
	if a8 != f5 {
		goto F
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dd) {
		goto bt
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	de = f6 * (1 - dd&3)
	if de != 0 {
		goto bu
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if df <= 1073741823 {
		goto bv
	}
	al = e
	goto j
an:
	f3 = m.G24
	db = *(*int32)(unsafe.Add(a, uint32(f3)+48))
	if db == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc == 0 {
		goto F
	}
	f4 = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	l = f4
	goto c
bn:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if f2&1 == 0 {
		goto an
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if da < 1073741824 {
		bb = da
		goto B
	}
	goto l
bo:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(c7) {
		goto an
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c8 = f0 * (1 - c7&3)
	if c8 != 0 {
		goto bw
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= c9 {
		goto l
	}
	bb = c9
	goto B
bp:
	bc = c6 + 1
	goto aj
bw:
	f1 = m.Env.PyLong_FromSsize_t(m, c8+c5)
	a = m.M
	l = f1
	goto c
H:
	g6 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	f8 = m.Env.PyFloat_FromDouble(m, base.F64_add(bF, g6))
	a = m.M
	l = f8
	goto c
bu:
	bF = base.F64_convert_i32_s(de)
	goto H
bt:
	eF = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(eF, float64(-1)) != 0 {
		bF = eF
		goto H
	}
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		bF = float64(-1)
		goto H
	}
	q = e
	r = W
	s = A
	goto b
bv:
	bc = df + 1
	goto aj
am:
	dm = 4
	aB = f + dm
	aC = e + dm
	goto G
bk:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = do
	if aD == 0 {
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dr {
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ds
	if ds != 0 {
		goto f
	}
	dx = aD
	goto aV
aW:
	gt = m.Env.PyObject_GetAttr(m, be, dy)
	a = m.M
	u = gt
	goto aX
aY:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto bx
	}
	gw = m.G17
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, dC, gx)
	a = m.M
	if gy == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	dD = Fn7981(m, bg)
	a = m.M
	if dD == 0 {
		goto R
	}
	C = dD
	goto W
aZ:
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto ao
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dG
	if dG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dH {
		goto ap
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	if dI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	if dE == 0 {
		goto a0
	}
	dJ = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[638])))
	bi = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[644])))
	gA = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bi, gA)
	a = m.M
	if an == 0 {
		goto by
	}
	dK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dK {
		k = an
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dK + 1
	k = an
aq:
	gE = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[641])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dO == 0 {
		goto bz
	}
	gG = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, bj, dN)
	a = m.M
	o = gG
bA:
	aG = 110
	if o != 0 {
		goto bB
	}
	bk = 0
	E = B
	F = aG
	G = d
	H = bk
	I = k
	J = bk
	K = bk
	goto e
by:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto bC
	}
	gB = m.G17
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, dL, gC)
	a = m.M
	if gD == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dM = Fn7981(m, bi)
	a = m.M
	if dM == 0 {
		goto X
	}
	k = dM
	goto aq
bz:
	gH = m.Env.PyObject_GetAttr(m, bj, dN)
	a = m.M
	o = gH
	goto bA
bB:
	gI = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[648])))
	gJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if dQ == 0 {
		goto bD
	}
	gK = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, o, dP)
	a = m.M
	X = gK
bE:
	if X != 0 {
		goto bF
	}
	dR = 0
	E = B
	F = aG
	G = d
	H = dR
	I = k
	J = o
	K = dR
	goto e
bD:
	gL = m.Env.PyObject_GetAttr(m, o, dP)
	a = m.M
	X = gL
	goto bE
bF:
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	gM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gN = m.G22
	if gM == gN {
		goto bG
	}
	dY = -2147483645
	ao = k
	dZ = aU
	Y = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	gO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gP
	d0 = 0
	ap = Fn7984(m, ao, dZ, dY, d0)
	a = m.M
	if Y == d0 {
		goto I
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	d3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
as:
	d5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
at:
	bn = 0
	if ap == bn {
		g = aG
		h = d
		i = bn
		goto a
	}
	d7 = Fn8109(m, l0, ap, b+60)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d8 {
		goto au
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d9
	if d9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	if d7 == 1 {
		goto a5
	}
	if d7 != 0 {
		g = aG
		h = d
		i = bn
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ea {
		goto k
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eb
	if eb != 0 {
		goto k
	}
	ec = bo
	goto aa
bG:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dU + 1
bI:
	dV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dV {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dV + 1
bJ:
	dW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	dY = 4
	ao = bl
	dZ = b + 32
	Y = bm
	goto bH
a1:
	gV = m.Env.PyObject_GetAttr(m, bq, ef)
	a = m.M
	Z = gV
	goto a2
a3:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eh {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eh + 1
bK:
	ei = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ei {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ei + 1
bL:
	br = 4
	bs = b + 32
	ej = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ej {
		aI = br
		D = aq
		as = ar
		aJ = bs
		goto v
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ek
	if ek != 0 {
		aI = br
		D = aq
		as = ar
		aJ = bs
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aI = br
	D = aq
	as = ar
	aJ = bs
	goto v
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	Fn8003(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bC = b
	bD = el
	goto J
}
func Fn8503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cr, hy, b, hz, bP, bQ, cs, bR, hA, hB, Q, bn, hC, hD, hE, bo int32
	var ct, d, cu, hF, bS, hG, ax, cv, bp, hH, hI, hJ, cw, cx, cy, hK int32
	var hL, hM, cz, s, hN, cA, hO, cB, hP, hQ, ag, hR, hS, bT, bU, cC int32
	var cD, cE, cF, ay, cG, ah, cH, cI, c, cJ, cK, cL, cM, cN, cO, hT int32
	var cP, hU, cQ, hV, hW, L, cR, hX, bV, hY, az, cS, cT, hZ, h0, h1 int32
	var cU, R, cV, cW, cX, cY, cZ, c0, c1, h2, bW, h3, aA, c2, c3, h4 int32
	var h5, h6, c4, h7, c5, h8, c6, h9, ia, N, c7, ib, bX, ic, aB, c8 int32
	var c9, id, ie, ig, da, S, db, dc, dd, de, df, dg, ih, j, dh, ii int32
	var di, ij, dj, ik, il, l, bq, dk, dl, br, dm, im, dn, do, aC, in int32
	var io, dp, dq, dr, ds, ip, dt, iq, du, ir, is, O, dv, it, bY, iu int32
	var aD, dw, dx, iv, iw, ix, dy, T, dz, dA, dB, dC, dD, dE, iy, iz int32
	var iA, dF, iB, dG, iC, iD, n, dH, iE, iF, iG, iH, dI, dJ, iI, dK int32
	var iJ, dL, iK, iL, U, dM, iM, bZ, iN, aE, dN, dO, iO, iP, iQ, dP int32
	var V, dQ, dR, dS, dT, dU, dV, dW, iR, b0, iS, aF, dX, dY, iT, iU int32
	var iV, dZ, o, iW, d0, iX, d1, iY, iZ, w, d2, d3, d4, d5, i0, i1 int32
	var i2, i3, k, d6, d7, d8, d9, ea, i4, i5, bs, eb, b1, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, i6, i7, b2, i8, h, ep int32
	var eq, i9, b3, ja, aG, er, es, jb, jc, jd, et, t, je, eu, jf, ev int32
	var jg, jh, ai, aH, b4, ji, jj, b5, b6, ew, ex, ey, ez, eA, aI, aj int32
	var eB, eC, u, eD, eE, eF, eG, eH, eI, aJ, jk, eJ, jl, eK, jm, jn int32
	var v, eL, bt, eM, jo, eN, eO, aK, jp, jq, eP, eQ, eR, eS, W, eT int32
	var jr, aL, js, jt, ju, jv, jw, x, eU, eV, eW, eX, jx, jy, b7, jz int32
	var jA, jB, aM, b8, eY, eZ, e0, jC, jD, e1, ak, e2, e3, e4, e5, jE int32
	var jF, aN, e6, e7, e8, jG, jH, X, e9, fa, fb, fc, fd, fe, ff, jI int32
	var jJ, fg, jK, jL, jM, jN, fh, fi, fj, fk, fl, b9, Y, fm, jO, aO int32
	var jP, jQ, jR, jS, jT, y, fn, fo, fp, fq, jU, jV, ca, jW, jX, jY int32
	var aP, bu, fr, fs, ft, jZ, j0, fu, al, fv, fw, fx, fy, j1, j2, aQ int32
	var fz, fA, j3, j4, Z, fB, fC, fD, fE, fF, j5, j6, fG, fH, fI, j7 int32
	var j8, j9, ka, z, kb, fJ, kc, fK, kd, ke, A, bv, bw, bx, fL, fM int32
	var fN, fO, fP, kf, fQ, kg, fR, kh, ki, aa, fS, fT, cb, i, fU, fV int32
	var fW, fX, cc, kj, fY, fZ, kk, kl, km, kn, ko, kp, kq, kr, ks, kt int32
	var ku, by, kv, cd, bz, f0, p, ce, kw, f1, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, bA, f2, B, cf, kI, kJ, kK, f3, kL, kM, f4 int32
	var f5, f6, f7, f8, bB, f9, ga, gb, gc, gd, ge, gf, bC, e, kN, gg int32
	var kO, gh, kP, kQ, q, gi, kR, kS, kT, kU, gj, gk, gl, gm, kV, gn int32
	var kW, gp, kX, kY, P, gq, kZ, cg, k0, aR, gr, gs, k1, k2, k3, gt int32
	var ab, gu, gv, gw, gx, gy, k4, gz, k5, gA, k6, k7, r, k8, k9, la int32
	var lb, gB, gC, gD, gE, gF, ch, lc, gG, ld, le, lf, lg, lh, li, lj int32
	var lk, ll, lm, ln, bD, C, gH, lo, lp, lq, gI, bE, gJ, gK, gL, gM int32
	var D, gN, lr, ci, ls, aS, gO, gP, lt, lu, lv, gQ, E, lw, lx, cj int32
	var ck, gR, gS, gT, gU, am, aT, gV, gW, gX, gY, gZ, g0, g1, g2, an int32
	var ao, ap, ac, ad, ae, af, g3, g4, g5, g6, g7, aU, aV, aW, aX, aY int32
	var aZ, bF, g8, g9, ha, hb, hc, hd, he, hf, cl, cm, cn, co, cp, cq int32
	var a0, a1, a2, a3, a4, a5, hg, hh, a6, a7, a8, a9, ba, F, G, H int32
	var I, J, K, hi, hj, bb, bc, bd, be, bf, bG, bH, bI, bJ, bK, hk int32
	var hl, aq, ar, as, at, bg, bh, bi, bj, hm, hn, au, av, aw, bL, bM int32
	var bN, ho, hp, f, g, hq, bk, bl, hr, hs, bO, ht, hu, hv, bm int32
	var ly, hw, hx int64
	_, _, _, _, _, _, _, _ = hE, hJ, in, jp, jD, jN, j0, ka
	cr = 0
	hy = m.G0
	b = hy - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	hz = m.G1
	ly = *(*int64)(unsafe.Add(a, uint32(hz)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ly
	if l3 == cr {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bP < 0 {
		goto d
	}
	if bP == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bp + 3313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp + 104795
	hH = m.G13
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, bp+104387, b+32)
	a = m.M
d:
	hv = m.G1
	Fn8287(m, hv+3283, 1171, hv+1665)
	a = m.M
	bm = 0
h:
	m.G0 = b + 144
	return bm
D:
	if bl == 0 {
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hr {
		goto n
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hs
	if hs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
n:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bO == 0 {
		bm = bk
		goto h
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ht {
		bm = bk
		goto h
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hu
	if hu != 0 {
		bm = bk
		goto h
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bm = bk
	goto h
a:
	hq = m.G1
	Fn8287(m, hq+3283, g, hq+1665)
	a = m.M
	bk = 0
	bl = f
	goto D
o:
	f = 0
	g = 1172
	goto a
p:
	hN = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[652])))
	hO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if cB == 0 {
		goto bb
	}
	hP = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	ag = hP
bc:
	if ag != 0 {
		goto bd
	}
	bv = s
	bw = 0
	bx = 1172
q:
	fL = bv
	fM = bw
	fN = bx
	fO = 0
be:
	fP = 0
	F = fL
	G = fM
	H = fP
	I = fP
	J = fN
	K = fO
e:
	hi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hi {
		bb = G
		bc = H
		bd = I
		be = J
		bf = K
		goto r
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hj
	if hj != 0 {
		bb = G
		bc = H
		bd = I
		be = J
		bf = K
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bb = G
	bc = H
	bd = I
	be = J
	bf = K
r:
	if bf == 0 {
		aq = bb
		ar = bc
		as = bd
		at = be
		goto i
	}
	bG = bb
	bH = bc
	bI = bd
	bJ = be
	bK = bf
bf:
	hk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hk {
		aq = bG
		ar = bH
		as = bI
		at = bJ
		goto i
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hl
	if hl != 0 {
		aq = bG
		ar = bH
		as = bI
		at = bJ
		goto i
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	aq = bG
	ar = bH
	as = bI
	at = bJ
i:
	if as == 0 {
		au = aq
		av = ar
		aw = at
		goto j
	}
	bg = aq
	bh = ar
	bi = as
	bj = at
E:
	hm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hm {
		au = bg
		av = bh
		aw = bj
		goto j
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hn
	if hn != 0 {
		au = bg
		av = bh
		aw = bj
		goto j
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	au = bg
	av = bh
	aw = bj
j:
	if av == 0 {
		f = au
		g = aw
		goto a
	}
	bL = au
	bM = av
	bN = aw
bg:
	ho = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ho {
		f = bL
		g = bN
		goto a
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hp
	if hp != 0 {
		f = bL
		g = bN
		goto a
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	f = bL
	g = bN
	goto a
bh:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto bi
	}
	hK = m.G17
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, cy, hL)
	a = m.M
	if hM == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cz = Fn8290(m, bS)
	a = m.M
	if cz == 0 {
		goto o
	}
	s = cz
	goto p
bj:
	if Q == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
s:
	cu = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[650])))
	bS = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[651])))
	hG = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hF, bS, hG)
	a = m.M
	if ax == 0 {
		goto bh
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cv {
		s = ax
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cv + 1
	s = ax
	goto p
B:
	if l2 != 1 {
		goto ba
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ct {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ct + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	d = bo
	goto s
C:
	bR = 0
	hA = m.G1
	hB = Fn8405(m, l3, l1+l2<<2, b+112, bR, b+88, l2, bP, hA+3313, bR)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if hB < bR {
		goto bj
	}
	if l2 != 0 {
		d = Q
		goto s
	}
	if Q != 0 {
		d = Q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn + 3313
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn + 104795
	hC = m.G13
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_Format(m, hD, bn+104387, b+64)
	a = m.M
	goto d
a9:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cs {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cs + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	goto C
bb:
	hQ = m.Env.PyObject_GetAttr(m, d, cA)
	a = m.M
	ag = hQ
	goto bc
k:
	if a6 == 0 {
		bb = c
		bc = a7
		bd = a8
		be = a9
		bf = ba
		goto r
	}
	F = a6
	G = c
	H = a7
	I = a8
	J = a9
	K = ba
	goto e
t:
	hg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hg {
		a6 = a0
		a7 = a1
		a8 = a2
		a9 = a3
		ba = a4
		goto k
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hh
	if hh != 0 {
		a6 = a0
		a7 = a1
		a8 = a2
		a9 = a3
		ba = a4
		goto k
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	a6 = a0
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
	goto k
F:
	if cq == 0 {
		a6 = cl
		a7 = cm
		a8 = cn
		a9 = co
		ba = cp
		goto k
	}
	a0 = cl
	a1 = cm
	a2 = cn
	a3 = co
	a4 = cp
	a5 = cq
	goto t
G:
	he = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < he {
		goto H
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hf
	if hf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
H:
	cl = g8
	cm = g9
	cn = ha
	co = hb
	cp = hc
	cq = hd
	goto F
g:
	bF = aU
	g8 = aV
	g9 = 0
	ha = aW
	hb = aX
	hc = aY
	hd = aZ
	goto G
I:
	aU = g3
	aV = g4
	aW = 0
	aX = g5
	aY = g6
	aZ = g7
	goto g
c:
	g3 = ac
	g4 = ad
	g5 = ae
	g6 = 0
	g7 = af
	goto I
f:
	ac = an
	ad = 0
	ae = ao
	af = ap
	goto c
J:
	an = L
	ao = 1174
	ap = 0
	goto f
b:
	kN = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[653])))
	kO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gh == 0 {
		goto bm
	}
	kP = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, d, gg)
	a = m.M
	q = kP
bn:
	gi = 1186
	if q != 0 {
		goto bo
	}
	f = e
	g = gi
	goto a
l:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = bC
	goto b
bp:
	kf = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[652])))
	kg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if fR == 0 {
		goto bq
	}
	kh = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, A, fQ)
	a = m.M
	aa = kh
br:
	if aa != 0 {
		goto bs
	}
	ac = A
	ad = z
	ae = 1175
	af = 0
	goto c
bd:
	hR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hS = m.G22
	if hR == hS {
		goto bt
	}
	ay = s
	cG = b + 116
	ah = 0
	cH = -2147483647
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	cI = 0
	c = Fn8274(m, ay, cG, cH, cI)
	a = m.M
	if ah == cI {
		goto u
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		goto u
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto K
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM
	if cM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	cN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cN {
		goto L
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	if c == 0 {
		goto o
	}
	hT = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[654])))
	hU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if cQ == 0 {
		goto bv
	}
	hV = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, d, cP)
	a = m.M
	L = hV
bw:
	if L != 0 {
		goto bx
	}
	f = c
	g = 1174
	goto a
bt:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cC {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cC + 1
by:
	cD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cD + 1
bz:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		goto M
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	ay = bT
	cG = b + 112
	ah = bU
	cH = 2
	goto bu
bv:
	hW = m.Env.PyObject_GetAttr(m, d, cP)
	a = m.M
	L = hW
	goto bw
bx:
	cR = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[650])))
	bV = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[655])))
	hY = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hX, bV, hY)
	a = m.M
	if az == 0 {
		goto bA
	}
	cS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cS {
		R = az
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cS + 1
	R = az
N:
	cV = 0
	cW = m.Env.PySequence_Contains(m, R, L)
	a = m.M
	if cV <= cW {
		goto bB
	}
	ac = L
	ad = R
	ae = 1174
	af = cV
	goto c
bA:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bC
	}
	hZ = m.G17
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_GivenExceptionMatches(m, cT, h0)
	a = m.M
	if h1 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	cU = Fn8290(m, bV)
	a = m.M
	if cU == 0 {
		goto J
	}
	R = cU
	goto N
bB:
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		goto O
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	cZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cZ {
		goto P
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c0
	if c0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	if cW != 1 {
		goto bD
	}
	c1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[650])))
	bW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[651])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bW, h3)
	a = m.M
	if aA == 0 {
		goto bE
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c2 {
		z = aA
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c2 + 1
	z = aA
Q:
	kb = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[656])))
	kc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if fK == 0 {
		goto bF
	}
	kd = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, d, fJ)
	a = m.M
	A = kd
bG:
	if A != 0 {
		goto bp
	}
	bv = z
	bw = c
	bx = 1175
	goto q
bD:
	h7 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[654])))
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if c6 == 0 {
		goto bH
	}
	h9 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	N = h9
bI:
	if N != 0 {
		goto bJ
	}
	f = c
	g = 1176
	goto a
bE:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto R
	}
	h4 = m.G17
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, c3, h5)
	a = m.M
	if h6 != 0 {
		goto bK
	}
	f = c
	g = 1175
	goto a
R:
	c4 = Fn8290(m, bW)
	a = m.M
	if c4 != 0 {
		z = c4
		goto Q
	}
	f = c
	g = 1175
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
bH:
	ia = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	N = ia
	goto bI
bJ:
	c7 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[650])))
	bX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[657])))
	ic = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ib, bX, ic)
	a = m.M
	if aB == 0 {
		goto bL
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c8 {
		S = aB
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c8 + 1
	S = aB
S:
	db = 0
	dc = Fn8472(m, N, S)
	a = m.M
	if db <= dc {
		goto bM
	}
	ac = S
	ad = N
	ae = 1176
	af = db
	goto c
T:
	bv = N
	bw = c
	bx = 1176
	goto q
bL:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto bN
	}
	id = m.G17
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, c9, ie)
	a = m.M
	if ig == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	da = Fn8290(m, bX)
	a = m.M
	if da == 0 {
		goto T
	}
	S = da
	goto S
bM:
	dd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = de
	if de != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	df = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < df {
		goto V
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dg
	if dg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	if dc == 0 {
		goto bO
	}
	ih = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[658])))
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
bP:
	ii = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[659])))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if dj == 0 {
		goto bQ
	}
	ik = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, d, di)
	a = m.M
	l = ik
bR:
	bq = 0
	if l != 0 {
		goto bS
	}
	dk = 0
	F = j
	G = c
	H = dk
	I = bq
	J = 1177
	K = dk
	goto e
bT:
	fx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fx {
		goto W
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fy
	if fy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[660])))
	aQ = m.Env.PyUnicode_Join(m, j2, al)
	a = m.M
	if aQ != 0 {
		goto bU
	}
	fL = j
	fM = c
	fN = 1177
	fO = al
	goto be
X:
	fw = 0
	a0 = j
	a1 = fv
	a2 = fw
	a3 = 1177
	a4 = fw
	a5 = y
	goto t
bV:
	jZ = m.G5
	j0 = Fn8305(m, y, jZ, b+112)
	a = m.M
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(fu)
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al != 0 {
		goto bT
	}
	fv = fu
	goto X
v:
	bu = 1177
	fr = m.G1
	Fn8287(m, fr+25828, bu, fr+1665)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if fs <= 1073741823 {
		goto bW
	}
	F = j
	G = c
	H = 0
	I = bq
	J = bu
	K = l
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l
	fm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fm {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fm + 1
bX:
	jO = m.G2
	aO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[661])))
	jQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[662])))
	jR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[663])))
	jS = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[664])))
	jT = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[665])))
	y = Fn8423(m, jP, jO+4541, jQ, Y, jR, jS, jT)
	a = m.M
	if y == 0 {
		aP = Y
		goto v
	}
	fn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fn {
		goto Z
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fo
	if fo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Z:
	fp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fp {
		goto aa
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fq
	if fq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+60)))
	jV = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(jV)
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	if jU == ca {
		goto bV
	}
	jW = m.G1
	jX = m.G26
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	m.Env.PyErr_SetString(m, jY, jW+43162)
	a = m.M
	fv = ca
	goto X
bO:
	ip = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[654])))
	iq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if du == 0 {
		goto bY
	}
	ir = m.T0[du].(func(*base.Module, int32, int32) int32)(m, d, dt)
	a = m.M
	O = ir
bZ:
	if O != 0 {
		goto b0
	}
	f = c
	g = 1178
	goto a
bQ:
	il = m.Env.PyObject_GetAttr(m, d, di)
	a = m.M
	l = il
	goto bR
bS:
	dl = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[666])))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[667])))
	if dm < 1 {
		goto b1
	}
	im = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if im == 16 {
		dn = m.G1
		do = dm + -1
		*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[667]))) = do
		aC = *(*int32)(unsafe.Add(a, uint32(dn+869588+do<<2)+2644))
		hw = 0
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = hw
		*(*int64)(unsafe.Add(a, uint32(aC))) = hw
		in = m.Env.PyObject_Init(m, aC, br)
		a = m.M
		m.Env.PyObject_GC_Track(m, aC)
		a = m.M
		Y = aC
		goto Y
	}
b1:
	io = *(*int32)(unsafe.Add(a, uint32(br)+152))
	dp = m.T0[io].(func(*base.Module, int32, int32) int32)(m, br, 0)
	a = m.M
	if dp != 0 {
		Y = dp
		goto Y
	}
	dq = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < dr {
		aP = dq
		goto v
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr + 1
	aP = ds
	goto v
bY:
	is = m.Env.PyObject_GetAttr(m, d, dt)
	a = m.M
	O = is
	goto bZ
b0:
	dv = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[650])))
	bY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[668])))
	iu = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, it, bY, iu)
	a = m.M
	if aD == 0 {
		goto b2
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dw {
		T = aD
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dw + 1
	T = aD
ab:
	dz = 0
	dA = Fn8472(m, O, T)
	a = m.M
	if dz <= dA {
		goto b3
	}
	ac = O
	ad = dz
	ae = 1178
	af = T
	goto c
ac:
	an = O
	ao = 1178
	ap = 0
	goto f
b2:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto b4
	}
	iv = m.G17
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_GivenExceptionMatches(m, dx, iw)
	a = m.M
	if ix == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	dy = Fn8290(m, bY)
	a = m.M
	if dy == 0 {
		goto ac
	}
	T = dy
	goto ab
b3:
	dB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dB {
		goto ad
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dC
	if dC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ad:
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dD {
		goto ae
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dE
	if dE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ae:
	if dA == 0 {
		goto b5
	}
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[669])))
	if iz == 0 {
		goto af
	}
	iA = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[659])))
	iB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if dG == 0 {
		goto b6
	}
	iC = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, d, dF)
	a = m.M
	n = iC
b7:
	dH = 1179
	if n == 0 {
		f = c
		g = dH
		goto a
	}
	iE = m.G12
	if n == iE {
		goto ag
	}
	iF = m.G11
	if n == iF {
		goto ag
	}
	iG = m.G5
	if n != iG {
		goto b8
	}
ag:
	iH = m.G12
	em = base.B2i32(n == iH)
b9:
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < en {
		goto ah
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eo
	if eo != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	if em != 0 {
		goto af
	}
	i6 = m.G52
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	b2 = 0
	Fn8322(m, i7, b2, b2, b2)
	a = m.M
	f = c
	g = dH
	goto a
ai:
	b9 = 0
	cl = fj
	cm = b9
	cn = b9
	co = fk
	cp = b9
	cq = fl
	goto F
af:
	i8 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[670])))
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ep {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ep + 1
ca:
	eq = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[650])))
	b3 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[651])))
	ja = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, i9, b3, ja)
	a = m.M
	if aG == 0 {
		goto cb
	}
	er = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < er {
		t = aG
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = er + 1
	t = aG
aj:
	je = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[652])))
	jf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if ev == 0 {
		goto cc
	}
	jg = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, d, eu)
	a = m.M
	ai = jg
cd:
	aH = 1181
	if ai != 0 {
		goto ce
	}
	b4 = 0
	aU = h
	aV = b4
	aW = t
	aX = aH
	aY = b4
	aZ = b4
	goto g
b5:
	iI = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[654])))
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if dL == 0 {
		goto cf
	}
	iK = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, d, dK)
	a = m.M
	U = iK
cg:
	if U != 0 {
		goto ch
	}
	f = c
	g = 1183
	goto a
b6:
	iD = m.Env.PyObject_GetAttr(m, d, dF)
	a = m.M
	n = iD
	goto b7
b8:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dI <= dJ {
		em = dJ
		goto b9
	}
	fj = dI
	fk = 1179
	fl = n
	goto ai
cf:
	iL = m.Env.PyObject_GetAttr(m, d, dK)
	a = m.M
	U = iL
	goto cg
ch:
	dM = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[650])))
	bZ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[671])))
	iN = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iM, bZ, iN)
	a = m.M
	if aE == 0 {
		goto ci
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		V = aE
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dN + 1
	V = aE
ak:
	dQ = 0
	dR = Fn8425(m, U, V)
	a = m.M
	if dQ <= dR {
		goto cj
	}
	ei = V
	ej = dQ
	ek = 1183
ck:
	el = 0
	a0 = el
	a1 = ei
	a2 = ej
	a3 = ek
	a4 = el
	a5 = U
	goto t
al:
	eh = 0
	ei = eh
	ej = eh
	ek = 1183
	goto ck
ci:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto cl
	}
	iO = m.G17
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_GivenExceptionMatches(m, dO, iP)
	a = m.M
	if iQ == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	dP = Fn8290(m, bZ)
	a = m.M
	if dP == 0 {
		goto al
	}
	V = dP
	goto ak
cj:
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto am
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	dU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dU {
		goto an
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dV
	if dV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	if dR == 0 {
		e = c
		goto b
	}
	dW = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[650])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[672])))
	iS = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iR, b0, iS)
	a = m.M
	if aF == 0 {
		goto cm
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dX {
		o = aF
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX + 1
	o = aF
ao:
	iW = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[654])))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if d1 == 0 {
		goto cn
	}
	iY = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, d, d0)
	a = m.M
	w = iY
co:
	if w != 0 {
		goto cp
	}
	bv = o
	bw = c
	bx = 1184
	goto q
cm:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto ap
	}
	iT = m.G17
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_GivenExceptionMatches(m, dY, iU)
	a = m.M
	if iV != 0 {
		goto cq
	}
	f = c
	g = 1184
	goto a
ap:
	dZ = Fn8290(m, b0)
	a = m.M
	if dZ != 0 {
		o = dZ
		goto ao
	}
	f = c
	g = 1184
	goto a
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
cn:
	iZ = m.Env.PyObject_GetAttr(m, d, d0)
	a = m.M
	w = iZ
	goto co
cp:
	d2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+52))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)+56))
	if d4 == 0 {
		goto aq
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if d5 == 0 {
		goto aq
	}
	i0 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, o, w)
	a = m.M
	k = i0
ar:
	if k != 0 {
		goto cr
	}
	ac = w
	ad = o
	ae = 1184
	af = 0
	goto c
aq:
	if d3 == 0 {
		goto cs
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	if i1 != 0 {
		i2 = Fn8295(m, o, w)
		a = m.M
		k = i2
		goto ar
	}
cs:
	i3 = Fn8296(m, o, w)
	a = m.M
	k = i3
	goto ar
cr:
	d6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d6 {
		goto as
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d7
	if d7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto at
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	ea = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ea {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ea + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	bs = m.Env.PyObject_VectorcallMethod(m, i5, b+112, int32(-2147483646), int32(0))
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eb {
		goto w
	}
	b1 = eb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		ed = b1
		goto cu
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec
cu:
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	if ee != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if bs == 0 {
		f = c
		g = 1184
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ef {
		e = bs
		goto b
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	if eg != 0 {
		e = bs
		goto b
	}
	bC = bs
	goto l
au:
	an = h
	ao = 1181
	ap = 0
	goto f
cb:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto cv
	}
	jb = m.G17
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, es, jc)
	a = m.M
	if jd == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	et = Fn8290(m, b3)
	a = m.M
	if et == 0 {
		goto au
	}
	t = et
	goto aj
cc:
	jh = m.Env.PyObject_GetAttr(m, d, eu)
	a = m.M
	ai = jh
	goto cd
ce:
	ji = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jj = m.G22
	if ji == jj {
		goto cw
	}
	eA = b + 116
	aI = t
	aj = 0
	eB = -2147483647
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	eC = 0
	u = Fn8274(m, aI, eA, eB, eC)
	a = m.M
	if aj == eC {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	eF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eF {
		goto av
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eG
	if eG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	eH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eH {
		goto aw
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eI
	if eI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aw:
	aJ = 0
	if u == aJ {
		an = h
		ao = aH
		ap = aJ
		goto f
	}
	jk = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[659])))
	jl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if eK == 0 {
		goto cy
	}
	jm = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, d, eJ)
	a = m.M
	v = jm
cz:
	if v == 0 {
		ac = h
		ad = u
		ae = aH
		af = aJ
		goto c
	}
	eL = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[674])))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[675])))
	if eM < 1 {
		goto ax
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if jo != 16 {
		goto ax
	}
	eN = m.G1
	eO = eM + -1
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[675]))) = eO
	aK = *(*int32)(unsafe.Add(a, uint32(eN+869588+eO<<2)+2680))
	hx = 0
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = hx
	*(*int64)(unsafe.Add(a, uint32(aK))) = hx
	jp = m.Env.PyObject_Init(m, aK, bt)
	a = m.M
	m.Env.PyObject_GC_Track(m, aK)
	a = m.M
	W = aK
cA:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = v
	eT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eT {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eT + 1
cB:
	jr = m.G2
	aL = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[661])))
	jt = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[676])))
	ju = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[663])))
	jv = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[664])))
	jw = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[665])))
	x = Fn8423(m, js, jr+4540, jt, W, ju, jv, jw)
	a = m.M
	if x == 0 {
		aM = W
		goto y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eU {
		goto ay
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eV
	if eV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		goto az
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eX
	if eX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+60)))
	jy = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(jy)
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	if jx == b7 {
		goto cC
	}
	jz = m.G1
	jA = m.G26
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	m.Env.PyErr_SetString(m, jB, jz+43162)
	a = m.M
	e2 = b7
cD:
	e3 = 0
	bF = h
	g8 = u
	g9 = x
	ha = e3
	hb = aH
	hc = e3
	hd = e2
	goto G
cw:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ew {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ew + 1
cE:
	ex = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ex {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = ex + 1
cF:
	ey = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	eA = b + 112
	aI = b5
	aj = b6
	eB = 2
	goto cx
cy:
	jn = m.Env.PyObject_GetAttr(m, d, eJ)
	a = m.M
	v = jn
	goto cz
aB:
	aU = h
	aV = u
	aW = v
	aX = b8
	aY = 0
	aZ = aJ
	goto g
cG:
	e4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e4 {
		goto aC
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e5
	if e5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[660])))
	aN = m.Env.PyUnicode_Join(m, jF, ak)
	a = m.M
	if aN != 0 {
		goto cH
	}
	e6 = 0
	aU = h
	aV = u
	aW = ak
	aX = aH
	aY = e6
	aZ = e6
	goto g
cC:
	jC = m.G5
	jD = Fn8305(m, x, jC, b+112)
	a = m.M
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(e1)
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak != 0 {
		goto cG
	}
	e2 = e1
	goto cD
y:
	b8 = 1181
	eY = m.G1
	Fn8287(m, eY+25828, b8, eY+1665)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eZ {
		goto aB
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e0
	if e0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aU = h
	aV = u
	aW = v
	aX = b8
	aY = 0
	aZ = aJ
	goto g
ax:
	jq = *(*int32)(unsafe.Add(a, uint32(bt)+152))
	eP = m.T0[jq].(func(*base.Module, int32, int32) int32)(m, bt, 0)
	a = m.M
	if eP != 0 {
		W = eP
		goto cA
	}
	eQ = m.G5
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < eR {
		aM = eQ
		goto y
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = eR + 1
	aM = eS
	goto y
cH:
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e7 {
		goto aD
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e8
	if e8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	X = m.Env.PyObject_VectorcallMethod(m, jH, b+112, int32(-2147483645), int32(0))
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e9 {
		goto aE
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fa
	if fa != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	fb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fb {
		goto aF
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fc
	if fc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	fd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fd {
		goto aG
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fe
	if fe != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aG:
	if X == 0 {
		f = c
		g = 1180
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jI = m.G25
	if ff == jI {
		goto cI
	}
	jJ = m.G5
	if X != jJ {
		fg = m.G1
		jK = *(*int32)(unsafe.Add(a, uint32(ff)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = fg + 21491
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = jK
		jL = m.G13
		jM = *(*int32)(unsafe.Add(a, uint32(jL)))
		jN = m.Env.PyErr_Format(m, jM, fg+21069, b)
		a = m.M
		fj = 0
		fk = 1180
		fl = X
		goto ai
	}
cI:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		e = X
		goto b
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fi
	if fi == 0 {
		bC = X
		goto l
	}
	e = X
	goto b
bW:
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ft
	if ft != 0 {
		F = j
		G = c
		H = 0
		I = bq
		J = bu
		K = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	F = j
	G = c
	H = 0
	I = bq
	J = bu
	K = l
	goto e
bU:
	fz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fz {
		goto aH
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fA
	if fA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	Z = m.Env.PyObject_VectorcallMethod(m, j4, b+112, int32(-2147483646), int32(0))
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fB {
		goto aI
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fC
	if fC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto aJ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aJ:
	if Z == 0 {
		f = c
		g = 1177
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	j5 = m.G25
	if fF == j5 {
		goto cJ
	}
	j6 = m.G5
	if Z != j6 {
		goto cK
	}
cJ:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		e = Z
		goto b
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	if fH == 0 {
		bC = Z
		goto l
	}
	e = Z
	goto b
cK:
	fI = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fI + 21491
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j7
	j8 = m.G13
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, fI+21069, b+16)
	a = m.M
	an = Z
	ao = 1177
	ap = 0
	goto f
bF:
	ke = m.Env.PyObject_GetAttr(m, d, fJ)
	a = m.M
	A = ke
	goto bG
bq:
	ki = m.Env.PyObject_GetAttr(m, A, fQ)
	a = m.M
	aa = ki
	goto br
bs:
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fS {
		goto aK
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fT
	if fT != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	i = Fn8274(m, z, b+116, -2147483647, cb)
	a = m.M
	if i == 0 {
		F = z
		G = c
		H = 0
		I = cb
		J = 1175
		K = aa
		goto e
	}
	fU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fU {
		goto aL
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fV
	if fV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aL:
	fW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fW {
		goto aM
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fX
	if fX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aM:
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kj = m.G25
	if cc != kj {
		goto cL
	}
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if fY <= 1073741823 {
		goto cM
	}
	p = i
z:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kw = m.G25
	if ce != kw {
		goto cN
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f1 {
		B = c
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f1 + 1
	B = c
aN:
	cf = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[678])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kK
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	kL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	f5 = 25
	f6 = 31
	f7 = 2
	f8 = 7
	bB = Fn8468(m, b+112, 5, kL+kM+11, f4<<(uint(f5)%32)>>(uint(f6)%32)+int32(uint32(f4)>>(uint(f7)%32))&f8|(f3<<(uint(f5)%32)>>(uint(f6)%32)+int32(uint32(f3)>>(uint(f7)%32))&f8))
	a = m.M
	if bB != 0 {
		goto cO
	}
	f9 = 0
	g3 = B
	g4 = f9
	g5 = 1175
	g6 = p
	g7 = f9
	goto I
aO:
	if 1073741823 < cd {
		p = bz
		goto z
	}
	f0 = cd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f0
	if f0 != 0 {
		p = bz
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = bz
	goto z
cL:
	kk = m.G24
	if cc != kk {
		goto cP
	}
	kl = m.G24
	km = *(*int32)(unsafe.Add(a, uint32(kl)+44))
	kn = m.T0[km].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	by = kn
aP:
	if by != 0 {
		goto cQ
	}
	an = i
	ao = 1175
	ap = 0
	goto f
cM:
	fZ = fY + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fZ
	cd = fZ
	bz = i
	goto aO
cP:
	ko = m.G23
	if cc == ko {
		kp = m.G23
		kq = *(*int32)(unsafe.Add(a, uint32(kp)+44))
		kr = m.T0[kq].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		by = kr
		goto aP
	}
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[679])))
	ku = m.Env.PyObject_Format(m, i, kt)
	a = m.M
	by = ku
	goto aP
cQ:
	kv = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = kv
	bz = by
	goto aO
cN:
	kx = m.G24
	if ce != kx {
		goto cR
	}
	ky = m.G24
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+44))
	kA = m.T0[kz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bA = kA
aQ:
	if bA != 0 {
		B = bA
		goto aN
	}
	f2 = 0
	bG = c
	bH = f2
	bI = f2
	bJ = 1175
	bK = p
	goto bf
cR:
	kB = m.G23
	if ce == kB {
		kC = m.G23
		kD = *(*int32)(unsafe.Add(a, uint32(kC)+44))
		kE = m.T0[kD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bA = kE
		goto aQ
	}
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[679])))
	kH = m.Env.PyObject_Format(m, c, kG)
	a = m.M
	bA = kH
	goto aQ
cO:
	ga = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ga {
		goto aR
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gb
	if gb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	gc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gc {
		goto aS
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gd
	if gd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ge {
		e = bB
		goto b
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	if gf != 0 {
		e = bB
		goto b
	}
	bC = bB
	goto l
bm:
	kQ = m.Env.PyObject_GetAttr(m, d, gg)
	a = m.M
	q = kQ
	goto bn
bo:
	kR = m.G12
	if q == kR {
		goto aT
	}
	kS = m.G11
	if q == kS {
		goto aT
	}
	kT = m.G5
	if q != kT {
		goto cS
	}
aT:
	kU = m.G12
	gk = base.B2i32(q == kU)
cT:
	gl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gl {
		goto aU
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gm
	if gm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aU:
	if gk != 0 {
		goto cU
	}
	D = e
m:
	gN = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[650])))
	ci = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[680])))
	ls = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, lr, ci, ls)
	a = m.M
	if aS == 0 {
		goto cV
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gO {
		E = aS
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gO + 1
	E = aS
aV:
	lw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lx = m.G22
	if lw == lx {
		goto cW
	}
	am = 0
	aT = E
	gV = b + 96
	gW = -2147483647
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	gX = 0
	gY = Fn8274(m, aT, gV, gW, gX)
	a = m.M
	if am == gX {
		goto A
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gZ {
		goto A
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g0
	if g0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	g1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g1 {
		goto aW
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g2
	if g2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aW:
	if gY != 0 {
		bk = gY
		bl = D
		goto D
	}
	f = D
	g = 1188
	goto a
cS:
	gj = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= gj {
		gk = gj
		goto cT
	}
	au = e
	av = q
	aw = 1186
	goto j
aX:
	bL = e
	bM = P
	bN = 1186
	goto bg
cU:
	kV = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[654])))
	kW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if gp == 0 {
		goto cY
	}
	kX = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, d, gn)
	a = m.M
	P = kX
cZ:
	if P != 0 {
		goto c0
	}
	f = e
	g = gi
	goto a
cY:
	kY = m.Env.PyObject_GetAttr(m, d, gn)
	a = m.M
	P = kY
	goto cZ
c0:
	gq = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[650])))
	cg = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[671])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cg, k0)
	a = m.M
	if aR == 0 {
		goto c1
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gr {
		ab = aR
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gr + 1
	ab = aR
aY:
	gu = Fn8425(m, P, ab)
	a = m.M
	if 0 <= gu {
		goto c2
	}
	bg = e
	bh = P
	bi = ab
	bj = 1186
	goto E
c1:
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs == 0 {
		goto c3
	}
	k1 = m.G17
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, gs, k2)
	a = m.M
	if k3 == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	gt = Fn8290(m, cg)
	a = m.M
	if gt == 0 {
		goto aX
	}
	ab = gt
	goto aY
c2:
	gv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gv {
		goto aZ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aZ:
	gx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gx {
		goto a0
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gy
	if gy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	if gu != 0 {
		goto a1
	}
	k4 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[659])))
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(k5)+72))
	if gA == 0 {
		goto c4
	}
	k6 = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, d, gz)
	a = m.M
	r = k6
c5:
	if r != 0 {
		goto c6
	}
	f = e
	g = 1186
	goto a
a1:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lc = m.G25
	if ch != lc {
		goto c7
	}
	gG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gG {
		C = e
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gG + 1
	C = e
a2:
	gH = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[681])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lp
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	lq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bE = Fn8468(m, b+100, 3, lq+10, gI<<25>>31+int32(uint32(gI)>>2)&7)
	a = m.M
	if bE != 0 {
		goto c8
	}
	bg = e
	bh = 0
	bi = C
	bj = 1187
	goto E
c4:
	k7 = m.Env.PyObject_GetAttr(m, d, gz)
	a = m.M
	r = k7
	goto c5
c6:
	k8 = m.G12
	if r == k8 {
		goto a3
	}
	k9 = m.G11
	if r == k9 {
		goto a3
	}
	la = m.G5
	if r != la {
		goto c9
	}
a3:
	lb = m.G12
	gD = base.B2i32(r == lb)
da:
	gE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gE {
		goto a4
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gF
	if gF != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a4:
	if gD == 0 {
		goto a1
	}
	D = e
	goto m
c9:
	gB = 0
	gC = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if gB <= gC {
		gD = gC
		goto da
	}
	aq = e
	ar = gB
	as = r
	at = 1186
	goto i
c7:
	ld = m.G24
	if ch != ld {
		goto db
	}
	le = m.G24
	lf = *(*int32)(unsafe.Add(a, uint32(le)+44))
	lg = m.T0[lf].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bD = lg
a5:
	if bD != 0 {
		C = bD
		goto a2
	}
	f = e
	g = 1187
	goto a
db:
	lh = m.G23
	if ch == lh {
		li = m.G23
		lj = *(*int32)(unsafe.Add(a, uint32(li)+44))
		lk = m.T0[lj].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bD = lk
		goto a5
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[679])))
	ln = m.Env.PyObject_Format(m, e, lm)
	a = m.M
	bD = ln
	goto a5
c8:
	gJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gJ {
		goto a6
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gK
	if gK != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	gL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gL {
		D = bE
		goto m
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gM
	if gM != 0 {
		D = bE
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	D = bE
	goto m
cV:
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == 0 {
		goto a7
	}
	lt = m.G17
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_GivenExceptionMatches(m, gP, lu)
	a = m.M
	if lv != 0 {
		goto dc
	}
	f = D
	g = 1188
	goto a
a7:
	gQ = Fn8290(m, ci)
	a = m.M
	if gQ != 0 {
		E = gQ
		goto aV
	}
	f = D
	g = 1188
	goto a
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cW:
	cj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gR {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gR + 1
dd:
	gS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gS {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gS + 1
de:
	gT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gT {
		goto a8
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gU
	if gU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a8:
	am = ck
	aT = cj
	gV = b + 92
	gW = 2
	goto cX
}
