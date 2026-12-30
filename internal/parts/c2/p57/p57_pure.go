//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p56"
	"unsafe"
)

func Fn828(m *base.Module, l0 int32) int32 {
	Fn822(m, l0)
	return 0
}
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 19940
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 27635
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, aL+124861, b+16)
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
	Fn764(m, gU+19897, 194, gU+3943)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf + 19940
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf + 27635
	jk = m.G15
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_Format(m, jl, bf+124861, b+48)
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
	Fn764(m, gF+19897, gA, gF+3943)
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
	g3 = Fn852(m, l3, bT, b+80, b+72, l2, aK, g2+19940)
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
	gY = Fn852(m, l3, bT, b+80, b+72, l2, aK, gX+19940)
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
	aC = Fn757(m, aB, e4, e5)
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
	W = Fn885(m, x, V)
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
	Fn764(m, fT+19897, 198, fT+3943)
	a = m.M
	Fn871(m, a5, b+100, b+104, b+108)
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
	Fn789(m, jj, al, am, an)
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
	ck = Fn866(m, ho)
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
	br = Fn767(m, bq)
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
	d = Fn757(m, av, cH, cI)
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
	ay = Fn757(m, ax, c6, c7)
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
	Fn764(m, ei+19897, A, ei+3943)
	a = m.M
	Fn871(m, aR, b+104, b+108, b+100)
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
	Fn789(m, iG, ae, af, ag)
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
	io = m.Env.Py_EnterRecursiveCall(m, in+12782)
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
	m.Env.PyErr_SetString(m, is, iq+51519)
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
	ih = Fn864(m, ad, dO, b+96, b+100, b+108, dN)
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
	H = Fn885(m, o, ac)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = dz + 20102
	h5 = m.G4
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, dz+125025, b)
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
	Fn745(m, v)
	a = m.M
	Fn745(m, aS)
	a = m.M
	Fn745(m, w)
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
	iw = m.Env.Py_EnterRecursiveCall(m, iv+12782)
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
	m.Env.PyErr_SetString(m, iA, iy+51519)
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
	iZ = m.Env.Py_EnterRecursiveCall(m, iY+12782)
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
	m.Env.PyErr_SetString(m, i3, i1+51519)
	a = m.M
a7:
	ak = 0
	goto a5
bK:
	i8 = m.G1
	i9 = m.Env.Py_EnterRecursiveCall(m, i8+12782)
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
	m.Env.PyErr_SetString(m, jd, jb+51519)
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
func Fn4323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hE = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hE
	jN = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0 + 27635
	hH = m.G15
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, a0+124861, b)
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
	Fn4121(m, hC+11103, 1115, hC+3506)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP + 27635
	jK = m.G15
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_Format(m, jL, bP+124861, b+32)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[17])))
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
	Fn4121(m, hl+11103, cQ, hl+3506)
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
	hL = Fn4214(m, l3, cS, b+80, b+64, l2, aZ, hK+11119)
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
	hG = Fn4214(m, l3, cS, b+80, b+64, l2, aZ, hF+11119)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[18])))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[19])))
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
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[20])))
	da = Fn4239(m, F, h4)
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
	x = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[21])))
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
	h9 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[22])))
	b2 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[23])))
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
	as = Fn4130(m, H, a2, a3)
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
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[24])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[25])))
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
	dx = Fn4134(m, b2)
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
	ij = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[22])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[26])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[27])))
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
	dT = Fn4134(m, b7)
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
	iu = Fn4130(m, av, d0, d2)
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
	iF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[22])))
	ch = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[28])))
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
	ay = Fn4130(m, J, be, bd)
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
	aC = Fn4130(m, O, bm, bl)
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
	ja = Fn4135(m, P, E)
	a = m.M
	cD = ja
aR:
	if cD == 0 {
		aL = u
		goto k
	}
J:
	fV = m.G1
	Fn4121(m, fV+11103, u, fV+3506)
	a = m.M
	Fn4122(m, ae, b+124, b+116, b+120)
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
	ji = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[22])))
	cE = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[29])))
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
	h = Fn4130(m, Q, b+84, -2147483647)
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
	jA = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	jC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f7 = 25
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aG = Fn4261(m, b+80, 3, jC+f7, f8<<(uint(f7)%32)>>31+int32(uint32(f8)>>2)&7)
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
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[32])))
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
	Fn4122(m, aH, b+112, b+108, b+104)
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
	iE = Fn4159(m, el, iD)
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
	ez = Fn4134(m, ch)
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
	iY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[22])))
	cs = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[33])))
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
	aA = Fn4130(m, N, bj, bi)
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
	iX = Fn4159(m, eZ, iW)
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
	fd = Fn4134(m, cs)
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
	fZ = Fn4134(m, cE)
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
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[34])))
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
func Fn4324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hG, b, cP, hH, a4, cQ, bT, cR, bU, cS, hI, hJ, bV, cT, bW, cU int32
	var a5, hK, hL, hM, hN, hO, cV, bX, bY, cW, hP, cX, cY, bZ, aa, ab int32
	var hQ, hR, hS, hT, cZ, h, d, ac, hU, c0, hV, c1, hW, hX, f, c2 int32
	var hY, c3, hZ, c4, h0, h1, c, h2, c5, h3, c6, h4, h5, K, c7, c8 int32
	var h6, h7, c9, da, db, dc, dd, b0, de, b1, L, h8, h9, z, df, ia int32
	var ib, aA, dg, dh, di, dj, dk, dl, dm, dn, a6, do, dp, b2, dq, dr int32
	var ds, dt, du, ic, b3, id, aB, dv, dw, ie, ig, ih, dx, ad, ii, ij int32
	var ae, af, dy, dz, b4, b5, dA, dB, N, A, a7, a8, aC, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, b6, a9, ik, b7, O, il, dL, b8, dM, b9 int32
	var dN, im, ag, l, n, dO, in, io, dP, dQ, dR, ba, ip, dS, ca, P int32
	var bb, iq, e, o, aD, ir, is, dT, it, cb, dU, cc, dV, cd, dW, ce int32
	var dX, dY, dZ, iu, iv, iw, cf, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var aE, ix, iy, ah, cg, iz, d9, iA, ea, iB, iC, Q, eb, ec, ed, ee int32
	var ef, eg, eh, ei, iD, ch, iE, aF, ej, ek, iF, iG, iH, el, p, em int32
	var iI, en, iJ, eo, iK, iL, j, bc, ep, eq, iM, iN, B, er, es, et int32
	var eu, iO, iP, iQ, iR, C, ev, ew, ex, ey, ez, ci, aG, eA, eB, eC int32
	var eD, eE, iS, iT, ai, eF, eG, eH, eI, eJ, aH, eK, eL, eM, eN, eO int32
	var eP, eQ, iU, iV, aj, ak, eR, eS, cj, ck, eT, eU, aI, R, bd, be int32
	var aJ, eV, eW, eX, eY, cl, eZ, e0, e1, e2, e3, e4, e5, iW, cm, iX int32
	var aK, e6, e7, iY, iZ, i0, e8, cn, e9, fa, fb, i1, i2, al, aL, fc int32
	var fd, co, cp, fe, ff, S, bf, bg, bh, i3, bi, fg, fh, cq, fi, fj int32
	var fk, fl, bj, fm, fn, fo, i4, i5, fp, aM, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, am, bk, fz, fA, fB, i6, i7, aN, aO, fC, fD, cr, cs int32
	var fE, fF, T, D, bl, bm, bn, fG, fH, fI, fJ, ct, fK, fL, fM, an int32
	var ao, bo, fN, fO, E, q, fP, bp, fQ, fR, cu, fS, i8, U, F, i9 int32
	var fT, ja, jb, jc, jd, je, cv, fU, fV, cw, jf, fW, cx, fX, jg, jh int32
	var cy, fY, g, bq, fZ, ji, cz, jj, aP, f0, f1, jk, jl, jm, f2, V int32
	var f3, cA, i, f4, f5, cB, jn, f6, f7, jo, jp, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, br, jz, bs, cC, f8, k, f9, jA, jB, jC, ga, gb int32
	var aQ, gc, gd, jD, jE, bt, ge, gf, gg, gh, gi, gj, gk, bu, jF, ap int32
	var jG, bv, gl, gm, gn, gp, gq, gr, bw, gs, gt, gu, gv, gw, gx, aq int32
	var ar, cD, as, aR, bx, gy, gz, gA, gB, gC, gD, gE, r, cE, jH, gF int32
	var gG, cF, gH, aS, gI, cG, gJ, aT, aU, gK, gL, gM, gN, by, gO, gP int32
	var gQ, gR, gS, gT, at, bz, bA, jI, jJ, bB, gU, gV, gW, gX, gY, gZ int32
	var cH, G, g0, bC, g1, g2, g3, g4, aV, g5, g6, H, I, J, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, aW, cI, cJ, cK, cL, cM, cN, cO, g7, W int32
	var au, s, t, av, u, v, aw, w, x, bL, g8, g9, ha, hb, bM, hc int32
	var hd, bN, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, ax int32
	var ay, az, aX, aY, aZ, a0, hr, hs, X, y, Y, Z, ht, hu, hv, hw int32
	var bO, hx, hy, bP, hz, hA, a1, bQ, jK, jL, jM, bR, hB, hC, bS, hD int32
	var hE, hF, a2, a3 int32
	var jN int64
	_, _, _, _ = hM, jG, jJ, jM
	hG = m.G0
	b = hG - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cP = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hH
	jN = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jN
	if l3 == 0 {
		goto ah
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto e
	}
	if a4 == 0 {
		goto ah
	}
	cQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto bh
	case 1:
		goto ai
	case 2:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5 + 10949
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5 + 27635
	hK = m.G15
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, a5+124861, b)
	a = m.M
f:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bS == 0 {
		goto n
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hD {
		goto n
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hE
	if hE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
n:
	hF = m.G1
	Fn4121(m, hF+10933, 1137, hF+3506)
	a = m.M
	a2 = b
	a3 = 0
g:
	m.G0 = a2 + 128
	return a3
e:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bR == 0 {
		goto f
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hB {
		goto f
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hC
	if hC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ + 10949
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bQ + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bQ + 27635
	jK = m.G15
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_Format(m, jL, bQ+124861, b+32)
	a = m.M
	goto e
bk:
	a1 = aa + 2
	goto b
bl:
	a1 = aa + 3
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	hU = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[17])))
	hV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if c1 == ac {
		goto bm
	}
	hW = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, d, c0)
	a = m.M
	f = hW
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	c2 = 0
	if f != 0 {
		goto bo
	}
	g7 = 1138
bp:
	W = 0
	au = W
	s = W
	t = c2
	av = g7
	u = W
	v = W
	aw = W
	w = W
	x = W
c:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bL == 0 {
		goto o
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g8 {
		goto o
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g9
	if g9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	ha = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ha {
		goto p
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hb
	if hb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bM == 0 {
		goto q
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hc {
		goto q
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hd
	if hd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
q:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bN == 0 {
		goto r
	}
	he = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < he {
		goto r
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hf
	if hf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hg {
		goto s
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hh
	if hh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if u == 0 {
		goto t
	}
	hi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hi {
		goto t
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hj
	if hj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	hk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hk {
		goto u
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hl
	if hl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if v == 0 {
		goto v
	}
	hm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hm {
		goto v
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hn
	if hn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if t == 0 {
		goto w
	}
	ho = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ho {
		goto w
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hp
	if hp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	hq = m.G1
	Fn4121(m, hq+10933, av, hq+3506)
	a = m.M
	ax = au
	ay = 0
	az = aw
i:
	if f == 0 {
		X = ax
		y = b
		Y = ay
		Z = az
		goto x
	}
	aX = ax
	aY = b
	aZ = ay
	a0 = az
aj:
	hr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hr {
		X = aX
		y = aY
		Y = aZ
		Z = a0
		goto x
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hs
	if hs != 0 {
		X = aX
		y = aY
		Y = aZ
		Z = a0
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = aX
	y = aY
	Y = aZ
	Z = a0
x:
	if Z == 0 {
		goto y
	}
	ht = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ht {
		goto y
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hu
	if hu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	if X == 0 {
		goto z
	}
	hv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hv {
		goto z
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hw
	if hw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	bO = *(*int32)(unsafe.Add(a, uint32(y)+64))
	if bO == 0 {
		goto A
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hx {
		goto A
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hy
	if hy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
A:
	bP = *(*int32)(unsafe.Add(a, uint32(y)+68))
	if bP == 0 {
		a2 = y
		a3 = Y
		goto g
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hz {
		a2 = y
		a3 = Y
		goto g
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hA
	if hA != 0 {
		a2 = y
		a3 = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a2 = y
	a3 = Y
	goto g
ak:
	cV = (2 - l2) & 3
	if cV == 0 {
		bZ = l2
		goto bq
	}
	bX = l2
	bY = b + 64 + l2<<2
	cW = cV
br:
	hP = *(*int32)(unsafe.Add(a, uint32(bY)))
	if hP == 0 {
		a1 = bX
		goto b
	}
	cX = bX + 1
	cY = cW + -1
	if cY != 0 {
		bX = cX
		bY = bY + 4
		cW = cY
		goto br
	}
	bZ = cX
bq:
	if uint32(l2+1) < 3 {
		goto h
	}
	aa = bZ
	ab = b + 64 + bZ<<2
bs:
	hQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if hQ == 0 {
		a1 = aa
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if hR != 0 {
		goto bt
	}
	a1 = aa + 1
	goto b
bh:
	hN = m.G1
	hO = Fn4214(m, l3, cQ, b+80, b+64, l2, a4, hN+10949)
	a = m.M
	if hO < 0 {
		goto e
	}
	goto ak
ah:
	if l2 != 2 {
		goto bj
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cT {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cT + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cU {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cU + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	goto h
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cS {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cS + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	hI = m.G1
	hJ = Fn4214(m, l3, cQ, b+80, b+64, l2, a4, hI+10949)
	a = m.M
	if hJ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto ak
bi:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cR {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cR + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	goto ai
bt:
	hS = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if hS == 0 {
		goto bk
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if hT == 0 {
		goto bl
	}
	cZ = aa + 4
	if cZ != 2 {
		aa = cZ
		ab = ab + 16
		goto bs
	}
	goto h
bm:
	hX = m.Env.PyObject_GetAttr(m, d, c0)
	a = m.M
	f = hX
	goto bn
bo:
	hY = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[18])))
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if c4 == 0 {
		goto by
	}
	h0 = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, c3)
	a = m.M
	c = h0
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if c != 0 {
		goto bA
	}
	g7 = 1139
	goto bp
by:
	h1 = m.Env.PyObject_GetAttr(m, d, c3)
	a = m.M
	c = h1
	goto bz
bA:
	h2 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[19])))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if c6 == 0 {
		goto bB
	}
	h4 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	K = h4
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	c7 = 1141
	if K == 0 {
		bJ = c2
		bK = c7
		goto j
	}
	c8 = 0
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[20])))
	c9 = Fn4239(m, K, h7)
	a = m.M
	if c9 < c8 {
		bJ = c8
		bK = c7
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
al:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dc
	if c9 == dc {
		goto bD
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dd + 1
bE:
	b0 = m.Env.PySequence_List(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	de = 1142
	b1 = 0
	if b0 == b1 {
		goto am
	}
	L = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	if L == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	h8 = m.G48
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h9 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	if z != 0 {
		goto bF
	}
	dn = d
bG:
	a6 = 0
	cI = dn
	cJ = b1
	cK = de
	cL = a6
	cM = a6
	cN = a6
	cO = a6
an:
	au = 0
	s = cI
	t = cJ
	av = cK
	u = cL
	v = cM
	aw = c
	w = cN
	x = cO
	goto c
bB:
	h5 = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	K = h5
	goto bC
j:
	aW = 0
	cI = aW
	cJ = bJ
	cK = bK
	cL = aW
	cM = aW
	cN = aW
	cO = aW
	goto an
am:
	bI = 0
	cI = d
	cJ = b1
	cK = de
	cL = bI
	cM = bI
	cN = bI
	cO = bI
	goto an
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	du = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[22])))
	b3 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[28])))
	id = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ic, b3, id)
	a = m.M
	if aB == 0 {
		goto bI
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dv {
		ad = aB
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dv + 1
	ad = aB
ao:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ij = m.G12
	if ii == ij {
		goto bJ
	}
	N = c
	A = 0
	a7 = b + 84
	a8 = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aC = Fn4130(m, N, a7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	if A == 0 {
		goto C
	}
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		goto C
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dD
	if dD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	dG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dG {
		goto aq
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dH
	if dH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dI
	if aC != 0 {
		goto bK
	}
	bJ = dI
	bK = 1145
	goto j
bL:
	do = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ar:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	dq = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < dr {
		aX = b2
		aY = b
		aZ = dq
		a0 = c
		goto aj
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr + 1
	aX = b2
	aY = b
	aZ = ds
	a0 = c
	goto aj
bF:
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < df {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = df + 1
bM:
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[25])))
	aA = m.Env.PyObject_VectorcallMethod(m, ib, b+80, int32(-2147483645), z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto as
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	di = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < di {
		goto at
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dj
	if dj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto au
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if aA != 0 {
		goto bL
	}
	dn = dk
	goto bG
av:
	bJ = 0
	bK = 1145
	goto j
bI:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bN
	}
	ie = m.G22
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, dw, ig)
	a = m.M
	if ih == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	dx = Fn4134(m, b3)
	a = m.M
	if dx == 0 {
		goto av
	}
	ad = dx
	goto ao
bJ:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dy {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dy + 1
bO:
	dz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dz {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dz + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	b4 = 2
	b5 = b + 80
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		N = af
		A = ae
		a7 = b5
		a8 = b4
		goto B
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		N = af
		A = ae
		a7 = b5
		a8 = b4
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = af
	A = ae
	a7 = b5
	a8 = b4
	goto B
bK:
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dJ {
		goto aw
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dK
	if dK != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aw:
	b6 = b + 84
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	b7 = ik
bQ:
	O = *(*int32)(unsafe.Add(a, uint32(b7)))
	if O == 0 {
		goto bR
	}
	il = m.G5
	if O != il {
		goto bS
	}
bR:
	dL = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dL != 0 {
		b7 = dL
		goto bQ
	}
	b8 = 0
	ag = b8
	l = b8
	n = b8
bT:
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	in = m.G14
	if dO == in {
		goto bU
	}
	io = m.G13
	if dO != io {
		goto bV
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		ca = dP
		P = h
		bb = dP
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dQ + 1
	dR = 0
	ca = dR
	P = h
	bb = dR
ax:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	e = 0
	o = ca
	aD = iq
D:
	if bb != 0 {
		goto bW
	}
	ir = *(*int32)(unsafe.Add(a, uint32(P)+4))
	is = m.G14
	dT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if ir != is {
		goto bX
	}
	if dT <= o {
		goto ay
	}
	it = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(it+o<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(cb)))
	if dU < 1073741824 {
		cd = cb
		dW = dU
		goto az
	}
	ce = cb
aA:
	am = ce
	bk = o + 1
bY:
	if e == 0 {
		goto E
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fz {
		goto E
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fA
	if fA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	fB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fB {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fB + 1
bZ:
	i6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i7 = m.G12
	if i6 == i7 {
		goto b0
	}
	T = f
	D = 0
	bl = -2147483647
	bm = b6
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	bn = Fn4130(m, T, bm, bl)
	a = m.M
	if D == 0 {
		goto G
	}
	fG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fG {
		goto G
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fH
	if fH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fI {
		goto aB
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fJ
	if fJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aB:
	if bn == 0 {
		goto b1
	}
	ct = 0
	fK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fK {
		e = am
		o = bk
		aD = ct
		goto D
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fL
	if fL != 0 {
		e = am
		o = bk
		aD = ct
		goto D
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	e = am
	o = bk
	aD = ct
	goto D
bS:
	dM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dM {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dM + 1
b2:
	b9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dN {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dN + 1
b3:
	im = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	ag = O
	l = b9
	n = im
	goto bT
k:
	bH = 0
	au = bD
	s = bH
	t = bE
	av = bF
	u = bH
	v = bG
	aw = c
	w = bH
	x = bH
	goto c
a:
	bD = H
	bE = I
	bF = J
	bG = 0
	goto k
d:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fP
	bp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bp == fP {
		goto H
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fQ {
		goto H
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fR
	if fR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
H:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cu
	fS = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	i8 = m.G58
	if fS == cu {
		G = q
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	F = *(*int32)(unsafe.Add(a, uint32(i8)))
	if U == F {
		goto I
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(i9)+84))
	if fT&67108864 == 0 {
		goto b4
	}
	ja = Fn4135(m, U, F)
	a = m.M
	cy = ja
aC:
	if cy == 0 {
		G = q
		goto l
	}
I:
	fY = m.G1
	Fn4121(m, fY+10933, q, fY+3506)
	a = m.M
	Fn4122(m, a9, b+124, b+116, b+120)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + 1
	if bq == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + 2
aD:
	fZ = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[22])))
	cz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[29])))
	jj = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cz, jj)
	a = m.M
	if aP == 0 {
		goto b5
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f0 {
		V = aP
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = f0 + 1
	V = aP
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f3
	cA = 1150
	i = Fn4130(m, V, b+84, -2147483647)
	a = m.M
	if i == f3 {
		gv = V
		goto aF
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f4 {
		goto aG
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f5
	if f5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aG:
	cB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jn = m.G27
	if cB != jn {
		goto b6
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if f6 <= 1073741823 {
		goto b7
	}
	k = i
J:
	f9 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	jC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ga = 25
	gb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aQ = Fn4261(m, b+80, 3, jC+ga, gb<<(uint(ga)%32)>>31+int32(uint32(gb)>>2)&7)
	a = m.M
	if aQ == 0 {
		gv = k
		goto aF
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gc {
		goto aH
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gd
	if gd != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bt = m.Env.PyObject_VectorcallMethod(m, jE, b+72, int32(-2147483646), int32(0))
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ge {
		goto aI
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gf
	if gf != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aI:
	gg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gg {
		goto aJ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gh
	if gh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aJ:
	if bt != 0 {
		goto b8
	}
	gs = 0
	gt = cA
b9:
	gu = 0
	aq = gs
	ar = gu
	cD = gt
	as = gu
aK:
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	if as == bx {
		goto K
	}
	gy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gy {
		goto K
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gz
	if gz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	if ar == 0 {
		goto L
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gA {
		goto L
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gB
	if gB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	if aq == 0 {
		goto M
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gC {
		goto M
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gD
	if gD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
M:
	gE = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	r = *(*int32)(unsafe.Add(a, uint32(gE)))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(gE))) = cE
	if r == cE {
		goto ca
	}
	jH = m.G5
	if r != jH {
		goto cb
	}
ca:
	if r == 0 {
		goto N
	}
	gF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gF {
		goto N
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gG
	if gG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	gJ = 0
	aT = gJ
	aU = gJ
	gK = cE
cc:
	Fn4122(m, aR, b+112, b+108, b+104)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gL {
		goto aL
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gM
	if gM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aL:
	gN = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	by = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gK
	if by == 0 {
		goto O
	}
	gO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gO {
		goto O
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gP
	if gP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
O:
	if aU == 0 {
		goto P
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gQ {
		goto P
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gR
	if gR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
P:
	if aT == 0 {
		goto Q
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gS {
		goto Q
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gT
	if gT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bA == 0 {
		goto aM
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if jI == at {
		goto aM
	}
	jJ = m.Env.PyException_SetTraceback(m, bA, at)
	a = m.M
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	*(*int32)(unsafe.Add(a, uint32(aR)+88)) = bA
	if bB == 0 {
		goto R
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gU {
		goto R
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gV
	if gV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
R:
	if bz == 0 {
		goto S
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gW {
		goto S
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gX
	if gX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
S:
	if at == 0 {
		goto T
	}
	gY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gY {
		goto T
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gZ
	if gZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cH
	G = cD
l:
	g0 = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	bC = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = ag
	if bC == 0 {
		goto U
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g1 {
		goto U
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g2
	if g2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
U:
	if l == 0 {
		goto V
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g3 {
		goto V
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	if g4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	aV = 0
	if n == aV {
		H = E
		I = aV
		J = G
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g5 {
		H = E
		I = aV
		J = G
		goto a
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = g6
	if g6 != 0 {
		H = E
		I = aV
		J = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	H = E
	I = aV
	J = G
	goto a
W:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bo == 0 {
		E = an
		q = ao
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fN {
		E = an
		q = ao
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fO
	if fO != 0 {
		E = an
		q = ao
		goto d
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	E = an
	q = ao
	goto d
bV:
	ba = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	if ba == 0 {
		E = 0
		q = 1147
		goto d
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(ip)+112))
	if dS != 0 {
		ca = -1
		P = ba
		bb = dS
		goto ax
	}
	an = 0
	ao = 1147
	goto W
b1:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fM
	an = am
	ao = 1148
	goto W
X:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d0 {
		goto aN
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = d1
	if d1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aN:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d2
	if l == d2 {
		goto Y
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d3 {
		goto Y
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d4
	if d4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	if ag == 0 {
		goto Z
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d5 {
		goto Z
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d6
	if d6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Z:
	if n == 0 {
		goto aa
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d7 {
		goto aa
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d8
	if d8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[35])))
	ah = Fn4130(m, iy, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	cg = 1153
	if ah == aE {
		H = e
		I = aE
		J = cg
		goto a
	}
	iz = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[36])))
	iA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(iA)+72))
	if ea == 0 {
		goto cd
	}
	iB = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, d, d9)
	a = m.M
	Q = iB
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	if Q == 0 {
		H = e
		I = aE
		J = cg
		goto a
	}
	eb = 0
	ec = m.Env.PySequence_Contains(m, Q, ah)
	a = m.M
	if ec < eb {
		H = e
		I = eb
		J = cg
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ed {
		goto aO
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ee
	if ee != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aO:
	ef = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ef {
		goto aP
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eg
	if eg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if ec != 1 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eh {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eh + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	ei = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[22])))
	ch = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[37])))
	iE = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iD, ch, iE)
	a = m.M
	if aF == 0 {
		goto ch
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ej {
		p = aF
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ej + 1
	p = aF
aQ:
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = em + 1
ci:
	iI = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[36])))
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eo == 0 {
		goto cj
	}
	iK = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, d, en)
	a = m.M
	j = iK
ck:
	bc = 1157
	if j != 0 {
		goto cl
	}
	ep = 0
	eA = ep
	eB = ep
cm:
	eC = 0
	au = e
	s = p
	t = eA
	av = bc
	u = eC
	v = eB
	aw = c
	w = eC
	x = d
	goto c
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto X
bW:
	dX = m.T0[bb].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if dX != 0 {
		am = dX
		bk = o
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dY
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == dY {
		goto X
	}
	iu = m.G25
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = Fn4159(m, dZ, iv)
	a = m.M
	if iw != 0 {
		goto cn
	}
	an = e
	ao = 1147
	goto W
az:
	*(*int32)(unsafe.Add(a, uint32(cd))) = dW + 1
	ce = cd
	goto aA
bX:
	if dT <= o {
		goto ay
	}
	cc = *(*int32)(unsafe.Add(a, uint32(P+16+o<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dV {
		ce = cc
		goto aA
	}
	cd = cc
	dW = dV
	goto az
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
cd:
	iC = m.Env.PyObject_GetAttr(m, d, d9)
	a = m.M
	Q = iC
	goto ce
aR:
	fy = 0
	bD = e
	bE = fy
	bF = fx
	bG = fy
	goto k
aS:
	fx = 1157
	goto aR
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e4 + 1
co:
	e5 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[22])))
	cm = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[38])))
	iX = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iW, cm, iX)
	a = m.M
	if aK == 0 {
		goto cp
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e6 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = e6 + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	fb = aK
cr:
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i2 = m.G12
	if i1 == i2 {
		goto cs
	}
	S = c
	bf = 0
	bg = -2147483647
	bh = b6
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	i3 = Fn4130(m, S, bh, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i3
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bi == 0 {
		goto ac
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fg {
		goto ac
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fh
	if fh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fi = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fi {
		goto aT
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fj
	if fj != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fk {
		goto aU
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fl
	if fl != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aU:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bj != 0 {
		goto ct
	}
	fx = 1160
	goto aR
ch:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto cu
	}
	iF = m.G22
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, ek, iG)
	a = m.M
	if iH == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	el = Fn4134(m, ch)
	a = m.M
	if el == 0 {
		goto aS
	}
	p = el
	goto aQ
cj:
	iL = m.Env.PyObject_GetAttr(m, d, en)
	a = m.M
	j = iL
	goto ck
cv:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto aV
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ai = m.Env.PyObject_VectorcallMethod(m, iT, b+80, int32(-2147483646), int32(0))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto aW
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eG
	if eG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	eH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eH {
		goto aX
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eI
	if eI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aX:
	if ai != 0 {
		goto cw
	}
	eJ = 0
	eK = eJ
	eL = eJ
cx:
	eM = 0
	au = e
	s = p
	t = 0
	av = bc
	u = eM
	v = eK
	aw = c
	w = eL
	x = eM
	goto c
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[35])))
	B = Fn4130(m, iN, b+84, -2147483647)
	a = m.M
	if B != 0 {
		goto cy
	}
	ev = 0
cz:
	au = e
	s = p
	t = eq
	av = bc
	u = j
	v = ev
	aw = c
	w = 0
	x = d
	goto c
cA:
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ew {
		goto aY
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ex
	if ex != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aY:
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto aZ
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ez
	if ez != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aZ:
	ci = 0
	aG = Fn4131(m, C, ci, ci)
	a = m.M
	if aG != 0 {
		goto cv
	}
	eA = C
	eB = ci
	goto cm
cy:
	er = *(*int32)(unsafe.Add(a, uint32(j)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+52))
	et = *(*int32)(unsafe.Add(a, uint32(er)+56))
	if et == 0 {
		goto a0
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu == 0 {
		goto a0
	}
	iO = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, j, B)
	a = m.M
	C = iO
a1:
	if C != 0 {
		goto cA
	}
	ev = B
	goto cz
a0:
	if es == 0 {
		goto cB
	}
	iP = *(*int32)(unsafe.Add(a, uint32(es)+12))
	if iP != 0 {
		iQ = Fn4259(m, j, B)
		a = m.M
		C = iQ
		goto a1
	}
cB:
	iR = Fn4260(m, j, B)
	a = m.M
	C = iR
	goto a1
cC:
	eN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eN {
		goto a2
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eO
	if eO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	eP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eP {
		goto a3
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eQ
	if eQ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a3:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iV = m.G12
	if iU == iV {
		goto cD
	}
	aI = 0
	R = c
	bd = -2147483647
	be = b6
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aJ = Fn4130(m, R, be, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	Fn4106(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eV {
		goto a4
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eW
	if eW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a4:
	eX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eX {
		goto a5
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eY
	if eY != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a5:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	if aJ == cl {
		H = e
		I = cl
		J = bc
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eZ {
		goto a6
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e0
	if e0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e1 = m.G5
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < e2 {
		ax = e
		ay = e1
		az = c
		goto i
	}
	e3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e3))) = e2 + 1
	ax = e
	ay = e3
	az = c
	goto i
cw:
	aH = Fn4233(m, p, ai, 0)
	a = m.M
	if aH != 0 {
		goto cC
	}
	eK = 0
	eL = ai
	goto cx
cD:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eR {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eR + 1
cE:
	eS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eS {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eS + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	cj = 2
	ck = b + 80
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eT {
		aI = aj
		R = ak
		bd = cj
		be = ck
		goto ad
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eU
	if eU != 0 {
		aI = aj
		R = ak
		bd = cj
		be = ck
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aI = aj
	R = ak
	bd = cj
	be = ck
	goto ad
cp:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto a7
	}
	iY = m.G22
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, e7, iZ)
	a = m.M
	if i0 != 0 {
		goto cG
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e8
	e9 = e8
	fa = 1160
cH:
	bD = e
	bE = e9
	bF = fa
	bG = c
	goto k
a7:
	cn = Fn4134(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	if cn != 0 {
		fb = cn
		goto cr
	}
	e9 = 0
	fa = 1160
	goto cH
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cs:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fc {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fc + 1
cI:
	fd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fd {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fd + 1
cJ:
	co = 2
	cp = b + 80
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		S = aL
		bf = al
		bg = co
		bh = cp
		goto ab
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ff
	if ff != 0 {
		S = aL
		bf = al
		bg = co
		bh = cp
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = aL
	bf = al
	bg = co
	bh = cp
	goto ab
ct:
	fm = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fm {
		goto a8
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fn
	if fn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a8:
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fo + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	fp = 0
	aM = m.Env.PyObject_VectorcallMethod(m, i5, b+80, int32(-2147483646), fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fq {
		goto a9
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fr
	if fr != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a9:
	if aM == 0 {
		bD = e
		bE = fp
		bF = 1161
		bG = 0
		goto k
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fs {
		goto ba
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ft
	if ft != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fu = m.G5
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < fv {
		ax = e
		ay = fu
		az = c
		goto i
	}
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(fw))) = fv + 1
	ax = e
	ay = fw
	az = c
	goto i
b0:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fC {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fC + 1
cL:
	fD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fD {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fD + 1
cM:
	cr = 2
	cs = b + 80
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		T = aN
		D = aO
		bl = cr
		bm = cs
		goto F
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF != 0 {
		T = aN
		D = aO
		bl = cr
		bm = cs
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	T = aN
	D = aO
	bl = cr
	bm = cs
	goto F
b4:
	jb = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+84))
	if -1 < jc {
		goto m
	}
	if -1 < fT {
		goto m
	}
	jd = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if jd&1073741824 == 0 {
		goto m
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if je&64 == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(U)+172))
	if cv == 0 {
		goto cN
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if fU < 1 {
		G = q
		goto l
	}
	fV = fU
	cw = cv + 16
cO:
	jf = *(*int32)(unsafe.Add(a, uint32(cw)))
	if jf == F {
		goto I
	}
	fW = fV + -1
	if fW == 0 {
		G = q
		goto l
	}
	fV = fW
	cw = cw + 4
	goto cO
m:
	jh = m.Env.PyErr_GivenExceptionMatches(m, U, F)
	a = m.M
	cy = jh
	goto aC
cN:
	cx = U
cP:
	if cx == 0 {
		goto cQ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cx)+128))
	if fX != F {
		cx = fX
		goto cP
	}
	goto I
cQ:
	jg = m.G24
	cy = base.B2i32(F == jg)
	goto aC
bb:
	aq = gw
	ar = 0
	cD = gx
	as = g
	goto aK
bc:
	gw = 0
	gx = 1150
	goto bb
b5:
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto cR
	}
	jk = m.G22
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, f1, jl)
	a = m.M
	if jm == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	f2 = Fn4134(m, cz)
	a = m.M
	if f2 == 0 {
		goto bc
	}
	V = f2
	goto aE
aF:
	aq = 0
	ar = gv
	cD = cA
	as = g
	goto aK
bd:
	if 1073741823 < cC {
		k = bs
		goto J
	}
	f8 = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f8
	if f8 != 0 {
		k = bs
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = bs
	goto J
b6:
	jo = m.G26
	if cB != jo {
		goto cS
	}
	jp = m.G26
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+44))
	jr = m.T0[jq].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	br = jr
be:
	if br == 0 {
		gw = i
		gx = cA
		goto bb
	}
	jz = *(*int32)(unsafe.Add(a, uint32(i)))
	bs = br
	cC = jz
	goto bd
b7:
	f7 = f6 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	bs = i
	cC = f7
	goto bd
cS:
	js = m.G10
	if cB == js {
		jt = m.G10
		ju = *(*int32)(unsafe.Add(a, uint32(jt)+44))
		jv = m.T0[ju].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		br = jv
		goto be
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[34])))
	jy = m.Env.PyObject_Format(m, i, jx)
	a = m.M
	br = jy
	goto be
b8:
	gi = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gi {
		goto bf
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gj
	if gj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bf:
	gk = m.Env.PyThreadState_Get(m)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if jF == ap {
		goto cT
	}
	jG = m.Env.PyException_SetTraceback(m, g, ap)
	a = m.M
cT:
	bv = *(*int32)(unsafe.Add(a, uint32(gk)+88))
	*(*int32)(unsafe.Add(a, uint32(gk)+88)) = g
	if bv == 0 {
		goto ae
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gl {
		goto ae
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gm
	if gm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ae:
	if bu == 0 {
		goto af
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gn {
		goto af
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gp
	if gp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
af:
	if ap == 0 {
		goto ag
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gq {
		goto ag
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gr
	if gr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ag:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	gs = bw
	gt = 1151
	goto b9
cb:
	cF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gH {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gH + 1
cU:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aS != 0 {
		goto cV
	}
	cG = 0
bg:
	aT = cG
	aU = cF
	gK = r
	goto cc
cV:
	gI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gI {
		cG = aS
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gI + 1
	cG = aS
	goto bg
}
func Fn8107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	kG = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[42])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 51208
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 27635
	hj = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto a7
	}
	c2 = au + 6745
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
	hm = m.Env.PyErr_Format(m, hl, au+124861, b)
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
	Fn7921(m, g2+51165, 412, g2+2740)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI + 51208
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI + 27635
	kD = m.G15
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_Format(m, kE, bI+124861, b+80)
	a = m.M
	goto w
d:
	c4 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+152))
	c = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hp = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[43])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[44])))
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
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hx
	h = Fn7914(m, aw, dd, de)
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
	Fn7921(m, gv+51165, Z, gv+2740)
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
	ha = Fn8050(m, l3, l1+l2<<2, b+112, b+144, l2, bQ, g9+51208)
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
	c2 = au + 7219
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
	b5 = Fn7926(m, b4)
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
	hy = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[43])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[44])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hG
	hH = Fn7914(m, ay, dr, ds)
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
	cl = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[46])))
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
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[46])))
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
	jV = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[43])))
	cs = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[47])))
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
	e = Fn7914(m, aM, eU, eV)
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
	dm = Fn7926(m, b7)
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
	kL = Fn8102(m, f, hN, hO)
	a = m.M
	at = kL
	goto j
b5:
	hP = m.G31
	if az != hP {
		goto b7
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kN = Fn8102(m, f, f+16, hQ)
	a = m.M
	at = kN
	goto j
b6:
	kM = Fn8103(m, f)
	a = m.M
	at = kM
	goto j
b7:
	hR = m.G32
	if az == hR {
		hS = *(*int32)(unsafe.Add(a, uint32(f)+20))
		hT = *(*int32)(unsafe.Add(a, uint32(f)+8))
		kO = Fn8102(m, f, hS, hT)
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
	hZ = Fn8108(m, b+172)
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
	aI = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[48])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[43])))
	cp = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[49])))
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
	jO = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[43])))
	cq = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[49])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[50])))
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
	iF = Fn8109(m, c)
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
	iL = Fn8111(m, c)
	a = m.M
	C = iL
	goto c
cy:
	iG = m.G32
	if dT != iG {
		goto i
	}
	iH = Fn8110(m, c)
	a = m.M
	C = iH
	goto c
cz:
	iM = m.G31
	if dV != iM {
		goto i
	}
	iN = Fn8112(m, c)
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
	eg = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[46])))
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
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[51])))
	bd = Fn8113(m, d, jU, 1)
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
	ew = Fn7926(m, cp)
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
	eD = Fn7926(m, cq)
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
	cu = Fn7926(m, cs)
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
	kj = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[43])))
	cB = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[52])))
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
	ko = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[43])))
	cC = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[53])))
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
	kv = Fn7914(m, aY, fG, fH)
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
	fT = Fn7914(m, aZ, fR, fS)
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
	ky = Fn7931(m)
	a = m.M
	if ky != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	kz = m.G1
	kA = m.G9
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, kz+53039, b+64)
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
	cI = ke + 27635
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
	j9 = m.Env.PyErr_Format(m, j8, j6+124945, b+32)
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
	e9 = 27635
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e8 + e9
	ka = m.G9
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, e8+53039, b+48)
	a = m.M
	U = e
	V = cy
	W = aN
	goto h
dc:
	e9 = 125320
	goto dd
c7:
	kf = m.G1
	ao = m.T0[bi].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ao == 0 {
		cI = kf + 125320
		cJ = 1
		bj = 0
		goto ac
	}
	kg = m.G1
	aV = m.T0[bi].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aV == 0 {
		cI = kg + 27635
		cJ = 2
		bj = ao
		goto ac
	}
	fl = 0
	kh = m.T0[bi].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ki = Fn8074(m, kh, 3)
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
	fx = Fn7926(m, cB)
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
	fB = Fn7926(m, cC)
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
func Fn10883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	jU = *(*int64)(unsafe.Add(a, uint32(gK)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS + 48575
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS + 125320
	gS = m.G15
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, aS+124861, b+16)
	a = m.M
d:
	cs = m.G1
	Fn10791(m, cs+48548, 213, cs+3429)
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
	Fn10791(m, gw+48548, n, gw+3429)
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
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[55])))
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
	gQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[56])))
	br = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[57])))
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
	gM = Fn10838(m, l3, l1+l2<<2, b+72, b+68, l2, bp, gL+48575)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ + 48575
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ + 125320
	gN = m.G15
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, aQ+124861, b+48)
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
	bs = Fn10793(m, br)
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
	hb = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[56])))
	bz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[58])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[59])))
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
	jI = Fn10841(m, ab, L)
	a = m.M
	ca = jI
ak:
	if ca == 0 {
		N = bf
		goto c
	}
E:
	cb = m.G1
	Fn10791(m, cb+48548, 231, cb+3429)
	a = m.M
	Fn10843(m, aT, b+92, b+88, b+84)
	a = m.M
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gc
	jQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jQ
	bg = 233
	jR = m.G15
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	aK = Fn10786(m, jS, b+76, -2147483647)
	a = m.M
	if aK == gc {
		N = bg
		goto c
	}
	Fn10844(m, aK)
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
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[61])))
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
	bA = Fn10793(m, bz)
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
	hm = Fn10786(m, R, aU, aV)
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
	hr = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[56])))
	bD = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[62])))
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
	db = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[59])))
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
	E = Fn10786(m, ax, dk, dj)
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
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[63])))
	K = Fn10784(m, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	aY = 236
	if K == aX {
		am = aX
		an = aY
		goto i
	}
	hI = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[64])))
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
	hO = Fn10786(m, T, a1, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10776(m, hP)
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
	da = Fn10793(m, bD)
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
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[65])))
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
	Fn10844(m, aA)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[66])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[67])))
	ea = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741824 <= ea {
		h = bQ
		goto aD
	}
	ed = ea
	ee = d9 + 1057736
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
	ik = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[69])))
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
	dT = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[70])))
	hX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hX)+64))
	if dU == 0 {
		goto b4
	}
	hY = m.G1
	hZ = m.Env.Py_EnterRecursiveCall(m, hY+12782)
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
	dZ = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[71])))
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
	m.Env.PyErr_SetString(m, h3, h1+51519)
	a = m.M
	goto Q
b7:
	d5 = 0
	ii = m.Env.PyObject_RichCompare(m, q, dZ, int32(2))
	a = m.M
	d6 = Fn10870(m, ii)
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
	bR = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[72])))
	ec = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ec {
		h = bR
		goto aD
	}
	ed = ec
	ee = eb + 1057740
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
	er = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[68])))
	if eq == iq {
		goto cm
	}
	is = m.G35
	if eq != is {
		goto cn
	}
cm:
	it = Fn10881(m, c, er)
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
	iK = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[69])))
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
	es = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[74])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[75])))
	iA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iA)+64))
	if ex == 0 {
		goto cv
	}
	iB = m.G1
	iC = m.Env.Py_EnterRecursiveCall(m, iB+12782)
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
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[68])))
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
	m.Env.PyErr_SetString(m, iG, iE+51519)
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
	iQ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = fm + 20102
	ji = m.G4
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_Format(m, jj, fm+125025, b)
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
	e1 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[73])))
	if e0 == iW {
		goto cG
	}
	iY = m.G35
	if e0 != iY {
		goto cH
	}
cG:
	iZ = Fn10881(m, c, e1)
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
	i1 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[76])))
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
	ff = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[68])))
	if fe == i7 {
		goto cN
	}
	i9 = m.G35
	if fe != i9 {
		goto cO
	}
cN:
	ja = Fn10881(m, c, ff)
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
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[71])))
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
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[68])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[77])))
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
	js = Fn10875(m, ah, fx, b+80, b+88, b+92, fw)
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
	jz = Fn10840(m, b+92)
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
	Fn10776(m, Y)
	a = m.M
	Fn10776(m, X)
	a = m.M
	bb = 248
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[57])))
	Z = Fn10784(m, jD)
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
	jw = Fn10839(m, r)
	a = m.M
	aj = jw
	goto aX
c2:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[78])))
	al = Fn10788(m, Z, jF, ak)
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
	b4 = Fn10884(m, h, al)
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
func Fn11711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hn = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hn
	kF = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 46496
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 27635
	hq = m.G15
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, a4+124861, b+32)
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
	Fn11546(m, hk+46466, 439, hk+2541)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG + 46496
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG + 27635
	kC = m.G15
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, bG+124861, b+64)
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
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[82])))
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
	Fn11546(m, gV+46466, k, gV+2541)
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
	hu = Fn11665(m, l3, cB, b+96, bV, b+128, l2, a3, ht+46496, bV)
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
	hp = Fn11665(m, l3, cB, b+96, bQ, b+128, l2, a3, ho+46496, bQ)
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
	hE = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[83])))
	bZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[84])))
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
	ag = Fn11533(m, au, c5, c6, c7)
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
	c0 = Fn11549(m, bZ)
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
	hO = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[83])))
	b2 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[85])))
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
	df = Fn11549(m, b2)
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
	gi = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[86])))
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
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[87])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[83])))
	cn = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[88])))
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
	hX = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[83])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[89])))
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
	I = Fn11533(m, ax, ds, dt, du)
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
	ib = m.Env.PyErr_Format(m, ia, h8+65850, b)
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
	dn = Fn11549(m, b3)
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
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[90])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[83])))
	cl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[88])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[91])))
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
	dZ = Fn11712(m, bc, iw)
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
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[92])))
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
	is = Fn11570(m, dR, ir)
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
	aB = Fn11533(m, iF, b+100, -2147483647, d2)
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
	Fn11581(m, aB, cb, cb, cb)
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
	ed = Fn11713(m)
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
	jz = m.Env.PyErr_Format(m, jy, jw+36386, b+16)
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
	iN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[83])))
	cc = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[93])))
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
	en = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[93])))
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
	em = Fn11549(m, cc)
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
	l = Fn11533(m, O, be, bd, ev)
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
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[94])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[95])))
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
	i4 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[83])))
	cf = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[96])))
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
	eN = Fn11685(m, r, P)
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
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[97])))
	ak = Fn11532(m, ja)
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
	eM = Fn11549(m, cf)
	a = m.M
	if eM == 0 {
		goto aE
	}
	P = eM
	goto aN
q:
	e8 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[83])))
	ci = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[96])))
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
	eQ = Fn11685(m, r, ak)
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
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[91])))
	jd = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	je = m.G27
	if jd == je {
		al = bg
		goto cw
	}
	eW = Fn11712(m, bg, jc)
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
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[98])))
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
	aH = Fn11533(m, ji, b+100, -2147483647, eZ)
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
	Fn11581(m, aH, ch, ch, ch)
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
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[97])))
	aK = Fn11532(m, jq)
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
	cj = Fn11549(m, ci)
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
	ff = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[95])))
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
	fq = Fn11549(m, cl)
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
	fy = Fn11549(m, cn)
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
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[91])))
	jR = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	jS = m.G27
	if jR == jS {
		am = bi
		goto cG
	}
	fD = Fn11712(m, bi, jQ)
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
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[99])))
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
	j3 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[83])))
	cp = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[88])))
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
	m.Env.PyErr_SetString(m, kd, kb+62604)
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
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[94])))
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
	aO = Fn11533(m, jW, b+100, -2147483647, fG)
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
	Fn11581(m, aO, co, co, co)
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
	fY = Fn11549(m, cp)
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
	f0 = Fn11533(m, ki, b+100, -2147483647, cq)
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
	gr = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[95])))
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
func Fn11715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gQ, b, cK, gR, bF, cL, b4, cM, b5, cN, b6, gS, gT, b7, cO, b8 int32
	var cP, bG, gU, gV, gW, b9, gX, gY, cQ, ca, cb, cR, gZ, cS, cT, cc int32
	var ak, al, g0, g1, g2, g3, cU, g4, cV, k, g, g5, cW, g6, g7, cX int32
	var cY, cZ, g8, c0, g9, c1, ha, hb, am, C, hc, hd, d, c2, c3, c4 int32
	var c5, c6, he, hf, c7, bH, c8, c9, da, db, dc, dd, de, hg, hh, df int32
	var e, dg, dh, di, dj, dk, hi, hj, dl, l, dm, dn, do, hk, hl, hm int32
	var hn, dp, dq, bI, dr, T, ds, dt, du, dv, c, ho, hp, hq, hr, dw int32
	var dx, dy, hs, dz, ht, dA, hu, hv, r, hw, dB, hx, dC, hy, hz, j int32
	var dD, dE, dF, hA, hB, hC, hD, dG, dH, cd, dI, U, dJ, ce, dK, f int32
	var aM, hE, dL, hF, hG, cf, dM, hH, dN, dO, hI, bJ, dP, hJ, aN, cg int32
	var dQ, ch, dR, dS, dT, dU, aO, dV, ci, cj, ck, hK, hL, cl, dW, hM int32
	var cm, dX, hN, dY, dZ, s, hO, hP, hQ, hR, hS, bK, d0, d1, hT, hU int32
	var hV, d2, hW, hX, d3, hY, hZ, h0, h1, h2, d4, h3, h4, h5, h6, t int32
	var h7, h8, h9, ia, ib, bL, d5, d6, ic, id, aP, d7, bM, u, ie, ig int32
	var ih, ii, ij, bN, d8, d9, cn, co, D, ea, h, eb, ec, ik, ed, il int32
	var ee, im, in, v, io, ef, ip, eg, iq, ir, eh, ei, ej, ek, is, el int32
	var it, em, iu, iv, w, iw, en, ix, eo, iy, iz, ep, eq, er, es, iA int32
	var et, iB, eu, iC, iD, ev, ew, ex, E, F, G, H, ey, ez, iE, iF int32
	var bO, i, eA, eB, iG, eC, iH, cp, iI, aQ, eD, eE, iJ, iK, iL, eF int32
	var x, iM, eG, iN, eH, iO, iP, o, eI, eJ, eK, eL, eM, eN, eO, iQ int32
	var eP, iR, eQ, iS, iT, y, eR, iU, eS, iV, eT, iW, iX, an, eU, eV int32
	var eW, iY, iZ, cq, cr, eX, eY, eZ, e0, e1, ao, aR, e2, e3, I, e4 int32
	var e5, e6, e7, e8, e9, i0, fa, i1, fb, i2, i3, z, fc, aS, aT, aU int32
	var fd, i4, fe, i5, ff, i6, i7, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, i8, i9, fu, n, fv, fw, ja, jb, jc, J, jd int32
	var fx, je, fy, jf, jg, p, fz, fA, jh, fB, ji, fC, jj, jk, A, fD int32
	var fE, jl, fF, jm, fG, jn, jo, K, fH, fI, jp, jq, cs, ct, fJ, fK int32
	var fL, fM, aV, fN, fO, V, jr, js, W, fP, L, fQ, fR, fS, fT, fU int32
	var fV, fW, jt, fX, ju, fY, jv, jw, B, jx, fZ, jy, f0, jz, jA, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, cu, cv, cw, cx, bP, gc int32
	var gd, ge, gf, gg, gh, gi, gj, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, ap, aq, ar, as, at, au, av, aw, ax, ay, az, gk, gl, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, gm, gn, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, gp, gq, bo, bp, bq, br, bs, bt, bu int32
	var bv, bQ, bR, bS, bT, bU, bV, bW, bX, gr, gs, bw, bx, by, bz, bA int32
	var bY, bB, gt, cJ, N, O, P, Q, R, gu, X, Y, Z, aa, ab, ac int32
	var ad, gv, gw, ae, af, ag, ah, ai, aj, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, q, S, bZ, gH, gI, b0, gJ, gK, bC, b1, jB, jC, jD int32
	var b2, gL, gM, b3, gN, gO, gP, bD, bE int32
	var jE int64
	var jF, jG, aK, aL float64
	_, _ = gW, jD
	gQ = m.G0
	b = gQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cK = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gR
	jE = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jE
	if l3 == 0 {
		goto K
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF < 0 {
		goto i
	}
	if bF == 0 {
		goto K
	}
	cL = l1 + l2<<2
	switch l2 {
	case 0:
		goto aG
	case 1:
		goto L
	case 2:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bG + 56154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG + 27635
	gU = m.G15
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, bG+124861, b)
	a = m.M
j:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b3 == 0 {
		goto u
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gN {
		goto u
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gO
	if gO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
u:
	gP = m.G1
	Fn11546(m, gP+56124, 516, gP+2541)
	a = m.M
	bD = b
	bE = 0
k:
	m.G0 = bD + 80
	return bE
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b2 == 0 {
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gL {
		goto j
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gM
	if gM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1 + 56154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1 + 27635
	jB = m.G15
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, b1+124861, b+32)
	a = m.M
	goto i
aJ:
	bC = ak + 2
	goto g
aK:
	bC = ak + 3
	goto g
l:
	g4 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[102])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(g5)+76))
	if cW == 0 {
		goto aL
	}
	g6 = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, g, cV, k)
	a = m.M
	cX = g6
aM:
	cY = 0
	if cY <= cX {
		goto aN
	}
	gF = 517
aO:
	gG = m.G1
	Fn11546(m, gG+56124, gF, gG+2541)
	a = m.M
	q = b
	S = cY
m:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if bZ == 0 {
		goto v
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gH {
		goto v
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gI
	if gI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+60))
	if b0 == 0 {
		bD = q
		bE = S
		goto k
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gJ {
		bD = q
		bE = S
		goto k
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gK
	if gK != 0 {
		bD = q
		bE = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bD = q
	bE = S
	goto k
M:
	cQ = (2 - l2) & 3
	if cQ == 0 {
		cc = l2
		goto aP
	}
	ca = l2
	cb = b + 56 + l2<<2
	cR = cQ
aQ:
	gZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if gZ == 0 {
		bC = ca
		goto g
	}
	cS = ca + 1
	cT = cR + -1
	if cT != 0 {
		ca = cS
		cb = cb + 4
		cR = cT
		goto aQ
	}
	cc = cS
aP:
	if uint32(l2+1) < 3 {
		goto l
	}
	ak = cc
	al = b + 56 + cc<<2
aR:
	g0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if g0 == 0 {
		bC = ak
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if g1 != 0 {
		goto aS
	}
	bC = ak + 1
	goto g
aG:
	b9 = 0
	gX = m.G1
	gY = Fn11665(m, l3, cL, b+64, b9, b+56, l2, bF, gX+56154, b9)
	a = m.M
	if gY < b9 {
		goto i
	}
	goto M
K:
	if l2 != 2 {
		goto aI
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < cO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = cO + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < cP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = cP + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b8
	goto l
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < cN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = cN + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5
	b6 = 0
	gS = m.G1
	gT = Fn11665(m, l3, cL, b+64, b6, b+56, l2, bF, gS+56154, b6)
	a = m.M
	if gT < b6 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto M
aH:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < cM {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = cM + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	goto L
aS:
	g2 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if g2 == 0 {
		goto aJ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if g3 == 0 {
		goto aK
	}
	cU = ak + 4
	if cU != 2 {
		ak = cU
		al = al + 16
		goto aR
	}
	goto l
aL:
	g7 = m.Env.PyObject_SetAttr(m, g, cV, k)
	a = m.M
	cX = g7
	goto aM
aN:
	cZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cZ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ + 1
aX:
	g8 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[103])))
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if c1 == 0 {
		goto aY
	}
	ha = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, g, c0)
	a = m.M
	am = ha
aZ:
	if am != 0 {
		goto a0
	}
	C = 0
	ap = C
	aq = k
	ar = b
	as = C
	at = C
	au = C
	av = C
	aw = 518
	ax = C
	ay = C
	az = C
w:
	gk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gk {
		aA = ap
		aB = ar
		aC = as
		aD = at
		aE = au
		aF = av
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		goto n
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gl
	if gl != 0 {
		aA = ap
		aB = ar
		aC = as
		aD = at
		aE = au
		aF = av
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aA = ap
	aB = ar
	aC = as
	aD = at
	aE = au
	aF = av
	aG = aw
	aH = ax
	aI = ay
	aJ = az
n:
	if aD == 0 {
		a6 = aA
		a7 = aB
		a8 = aC
		a9 = aE
		ba = aF
		bb = aG
		bc = aH
		bd = aI
		be = aJ
		goto x
	}
	aW = aA
	aX = aB
	aY = aC
	aZ = aD
	a0 = aE
	a1 = aF
	a2 = aG
	a3 = aH
	a4 = aI
	a5 = aJ
N:
	gm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gm {
		a6 = aW
		a7 = aX
		a8 = aY
		a9 = a0
		ba = a1
		bb = a2
		bc = a3
		bd = a4
		be = a5
		goto x
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gn
	if gn != 0 {
		a6 = aW
		a7 = aX
		a8 = aY
		a9 = a0
		ba = a1
		bb = a2
		bc = a3
		bd = a4
		be = a5
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	a6 = aW
	a7 = aX
	a8 = aY
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
x:
	if bd == 0 {
		bo = a6
		bp = a7
		bq = a8
		br = a9
		bs = ba
		bt = bb
		bu = bc
		bv = be
		goto y
	}
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
	bm = bd
	bn = be
O:
	gp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gp {
		bo = bf
		bp = bg
		bq = bh
		br = bi
		bs = bj
		bt = bk
		bu = bl
		bv = bn
		goto y
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gq
	if gq != 0 {
		bo = bf
		bp = bg
		bq = bh
		br = bi
		bs = bj
		bt = bk
		bu = bl
		bv = bn
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	bo = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
	bu = bl
	bv = bn
y:
	if bv == 0 {
		bw = bo
		bx = bp
		by = bq
		bz = br
		bA = bs
		bY = bt
		bB = bu
		goto z
	}
	bQ = bo
	bR = bp
	bS = bq
	bT = br
	bU = bs
	bV = bt
	bW = bu
	bX = bv
a1:
	gr = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gr {
		bw = bQ
		bx = bR
		by = bS
		bz = bT
		bA = bU
		bY = bV
		bB = bW
		goto z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gs
	if gs != 0 {
		bw = bQ
		bx = bR
		by = bS
		bz = bT
		bA = bU
		bY = bV
		bB = bW
		goto z
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	bw = bQ
	bx = bR
	by = bS
	bz = bT
	bA = bU
	bY = bV
	bB = bW
z:
	gt = m.G1
	Fn11546(m, gt+56124, bY, gt+2541)
	a = m.M
	cJ = 0
	if by == cJ {
		ae = bw
		af = bx
		ag = cJ
		ah = bz
		ai = bA
		aj = bB
		goto A
	}
	X = bw
	Y = bx
	Z = by
	aa = cJ
	ab = bz
	ac = bA
	ad = bB
o:
	gv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gv {
		ae = X
		af = Y
		ag = aa
		ah = ab
		ai = ac
		aj = ad
		goto A
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gw
	if gw != 0 {
		ae = X
		af = Y
		ag = aa
		ah = ab
		ai = ac
		aj = ad
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	ae = X
	af = Y
	ag = aa
	ah = ab
	ai = ac
	aj = ad
A:
	if ae == 0 {
		goto B
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gx {
		goto B
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	if ah == 0 {
		goto C
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gz {
		goto C
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gA
	if gA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	if ai == 0 {
		goto D
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gB {
		goto D
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gC
	if gC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	if aj == 0 {
		q = af
		S = ag
		goto m
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gD {
		q = af
		S = ag
		goto m
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gE
	if gE != 0 {
		q = af
		S = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	q = af
	S = ag
	goto m
aY:
	hb = m.Env.PyObject_GetAttr(m, g, c0)
	a = m.M
	am = hb
	goto aZ
c:
	gu = m.G1
	Fn11546(m, gu+56124, O, gu+2541)
	a = m.M
	X = N
	Y = b
	Z = d
	aa = 0
	ab = P
	ac = Q
	ad = R
	goto o
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	d = m.Env.PyObject_VectorcallMethod(m, hd, b+64, int32(-2147483646), int32(0))
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto P
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto Q
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	if d == 0 {
		gF = 518
		goto aO
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c6 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	c7 = 0
	bH = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483646), c7)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c8 {
		goto R
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c9
	if c9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if bH != 0 {
		goto a3
	}
	da = 0
	E = c7
	F = 519
	G = da
	H = da
d:
	N = E
	O = F
	P = G
	Q = H
	R = 0
	goto c
S:
	cI = 0
	if cz == cI {
		aA = cy
		aB = cA
		aC = cB
		aD = cC
		aE = cD
		aF = cE
		aG = cF
		aH = cG
		aI = cH
		aJ = cI
		goto n
	}
	ap = cy
	aq = cz
	ar = cA
	as = cB
	at = cC
	au = cD
	av = cE
	aw = cF
	ax = cG
	ay = cH
	az = cI
	goto w
T:
	gi = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gi {
		goto U
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gj
	if gj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
U:
	cy = e
	cz = gh
	cA = b
	cB = d
	cC = gc
	cD = c
	cE = gd
	cF = ge
	cG = gg
	cH = gf
	goto S
p:
	fs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fs {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fs + 1
a4:
	ft = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fu = 0
	n = m.Env.PyObject_VectorcallMethod(m, i9, b+64, int32(-2147483646), fu)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fv {
		goto V
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fw
	if fw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	if n != 0 {
		goto a5
	}
	N = e
	O = 529
	P = c
	Q = i
	R = fu
	goto c
a6:
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto W
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	fq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fq {
		goto p
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fr
	if fr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto p
X:
	fn = 0
	bP = fi
	gc = fj
	gd = fk
	ge = fl
	gf = fm
	gg = fn
	gh = fn
	goto T
a7:
	i4 = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[107])))
	i5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(i5)+76))
	if ff == 0 {
		goto a8
	}
	i6 = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, z, fe, I)
	a = m.M
	fg = i6
a9:
	fh = 0
	if fh <= fg {
		goto a6
	}
	fi = I
	fj = fh
	fk = i
	fl = fc
	fm = z
	goto X
h:
	fd = 0
	fi = aS
	fj = fd
	fk = aT
	fl = aU
	fm = fd
	goto X
ba:
	eN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eN {
		goto Y
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eO
	if eO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	iQ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[108])))
	iR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if eQ == 0 {
		goto bb
	}
	iS = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, g, eP)
	a = m.M
	y = iS
bc:
	if y != 0 {
		goto bd
	}
	eR = 0
	bf = e
	bg = b
	bh = d
	bi = c
	bj = i
	bk = 528
	bl = eR
	bm = o
	bn = eR
	goto O
Z:
	eM = 0
	aW = e
	aX = b
	aY = d
	aZ = eI
	a0 = c
	a1 = eJ
	a2 = eK
	a3 = eM
	a4 = eM
	a5 = eL
	goto N
E:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ey + 1
be:
	ez = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bO = 0
	i = m.Env.PyObject_VectorcallMethod(m, iF, b+64, int32(-2147483646), bO)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if i != 0 {
		goto bf
	}
	N = e
	O = 526
	P = c
	Q = 0
	R = bO
	goto c
a3:
	db = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < db {
		goto ab
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = dc
	if dc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ab:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dd + 1
bg:
	de = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	df = 0
	e = m.Env.PyObject_VectorcallMethod(m, hh, b+64, int32(-2147483646), df)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto ac
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if e == 0 {
		di = 0
		E = di
		F = 520
		G = df
		H = di
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dj + 1
bh:
	dk = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dl = 0
	l = m.Env.PyObject_VectorcallMethod(m, hj, b+64, int32(-2147483646), dl)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto ad
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dn
	if dn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	do = 521
	if l == 0 {
		E = e
		F = do
		G = dl
		H = 0
		goto d
	}
	hk = m.G18
	if l == hk {
		goto ae
	}
	hl = m.G17
	if l == hl {
		goto ae
	}
	hm = m.G5
	if l != hm {
		goto bi
	}
ae:
	hn = m.G18
	dr = base.B2i32(l == hn)
bj:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if dr != 0 {
		goto bk
	}
	if 1073741823 < T {
		goto af
	}
	ds = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ds
	if ds != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	dt = 0
	du = m.Env.PyLong_FromLong(m, dt)
	a = m.M
	if du != 0 {
		c = du
		goto ag
	}
	dv = 0
	N = e
	O = do
	P = dv
	Q = dv
	R = dt
	goto c
bi:
	dp = 0
	dq = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if dp <= dq {
		dr = dq
		goto bj
	}
	bI = 0
	aA = e
	aB = b
	aC = d
	aD = l
	aE = bI
	aF = bI
	aG = 521
	aH = dp
	aI = bI
	aJ = bI
	goto n
ag:
	ho = m.G18
	if e == ho {
		goto ah
	}
	hp = m.G17
	if e == hp {
		goto ah
	}
	hq = m.G5
	if e != hq {
		goto bl
	}
ah:
	hr = m.G18
	dy = base.B2i32(e == hr)
bm:
	if dy == 0 {
		goto E
	}
	hs = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[108])))
	ht = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dA == 0 {
		goto bn
	}
	hu = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, g, dz)
	a = m.M
	r = hu
bo:
	if r != 0 {
		goto bp
	}
	E = e
	F = 522
	G = c
	H = 0
	goto d
bk:
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	if T == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	c = l
	goto ag
ai:
	E = e
	F = 522
	G = c
	H = ex
	goto d
bl:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dx < dw {
		ex = dw
		goto ai
	}
	dy = dx
	goto bm
bn:
	hv = m.Env.PyObject_GetAttr(m, g, dz)
	a = m.M
	r = hv
	goto bo
bp:
	hw = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[110])))
	hx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dC == 0 {
		goto bq
	}
	hy = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, r, dB)
	a = m.M
	j = hy
br:
	if j != 0 {
		goto bs
	}
	dD = 0
	eI = r
	eJ = dD
	eK = 522
	eL = dD
	goto Z
bq:
	hz = m.Env.PyObject_GetAttr(m, r, dB)
	a = m.M
	j = hz
	goto br
bs:
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto aj
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aj:
	hA = m.G18
	if j == hA {
		goto ak
	}
	hB = m.G17
	if j == hB {
		goto ak
	}
	hC = m.G5
	if j != hC {
		goto bt
	}
ak:
	hD = m.G18
	dI = base.B2i32(j == hD)
bu:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if dI != 0 {
		goto bv
	}
	if 1073741823 < U {
		goto al
	}
	dJ = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	ce = 0
	dK = m.Env.PyLong_FromLong(m, ce)
	a = m.M
	if dK == ce {
		ex = ce
		goto ai
	}
	f = dK
q:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hE = m.G10
	if aM != hE {
		goto bw
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hF = m.G10
	if dL != hF {
		goto bx
	}
	jF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	jG = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ge(jF, jG) == 0 {
		goto b
	}
	h = 1
a:
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	if h == 0 {
		goto E
	}
	ik = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[108])))
	il = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if ee == 0 {
		goto by
	}
	im = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, g, ed)
	a = m.M
	v = im
bz:
	if v != 0 {
		goto bA
	}
	E = e
	F = 523
	G = c
	H = 0
	goto d
bt:
	dG = 0
	dH = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if dG <= dH {
		dI = dH
		goto bu
	}
	cd = 0
	cy = e
	cz = j
	cA = b
	cB = d
	cC = cd
	cD = c
	cE = dG
	cF = 522
	cG = cd
	cH = cd
	goto S
bv:
	if 1073741823 < U {
		f = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	if U == 1073741823 {
		f = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = j
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = j
	goto q
e:
	ea = 0
	if ea <= D {
		h = D
		goto a
	}
	aS = f
	aT = ea
	aU = 522
	goto h
G:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	D = cn
	goto e
bB:
	ie = m.G18
	if u == ie {
		goto an
	}
	ig = m.G17
	if u == ig {
		goto an
	}
	ih = m.G5
	if u != ih {
		goto bC
	}
an:
	ii = m.G18
	bN = base.B2i32(u == ii)
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d8 {
		D = bN
		goto e
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d9
	if d9 != 0 {
		D = bN
		goto e
	}
	cn = bN
	co = u
	goto G
r:
	aS = f
	aT = 0
	aU = 522
	goto h
ao:
	u = m.Env.PyObject_RichCompare(m, c, f, int32(5))
	a = m.M
	if u != 0 {
		goto bB
	}
	goto r
s:
	h = int32(uint32(bM^-1) >> 31)
	goto a
H:
	if aP != 0 {
		goto bE
	}
	h = 1
	goto a
b:
	h = 0
	goto a
bF:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+12))
	id = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = ic - id
	goto H
f:
	t = m.Env.PyObject_RichCompare(m, c, f, int32(5))
	a = m.M
	if t == 0 {
		goto r
	}
	h7 = m.G18
	if t == h7 {
		goto ap
	}
	h8 = m.G17
	if t == h8 {
		goto ap
	}
	h9 = m.G5
	if t != h9 {
		goto bG
	}
ap:
	ia = m.G18
	bL = base.B2i32(t == ia)
bH:
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d5 {
		D = bL
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d6
	if d6 != 0 {
		D = bL
		goto e
	}
	cn = bL
	co = t
	goto G
bw:
	hI = m.G26
	if aM != hI {
		goto bI
	}
	bJ = 1
	if c == f {
		h = bJ
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hJ = m.G26
	if dP != hJ {
		goto bJ
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aN != cg {
		goto bK
	}
	aO = int32(uint32(aN) >> 3)
bL:
	if aO == 0 {
		h = bJ
		goto a
	}
	if aO == 1 {
		goto bF
	}
	dV = aO<<2 + 8
	ci = c + dV
	cj = aO
	ck = f + dV
bM:
	hK = *(*int32)(unsafe.Add(a, uint32(ci)))
	hL = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = hK - hL
	if uint32(cj) < 2 {
		aP = cl
		goto H
	}
	dW = -4
	if cl == 0 {
		ci = ci + dW
		cj = cj + -1
		ck = ck + dW
		goto bM
	}
	aP = cl
	goto H
bx:
	hG = m.G26
	if dL != hG {
		goto f
	}
	aK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(cf) {
		goto bN
	}
	dM = 1
	hH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ge(aK, base.F64_convert_i32_s(hH*(dM-cf&3))) == 0 {
		goto b
	}
	h = dM
	goto a
bN:
	if uint64(base.I64_reinterpret_f64(aK)<<1) < 18437736874454810624 {
		goto bO
	}
	if base.F64_ge(aK, float64(0)) == 0 {
		goto b
	}
	h = 1
	goto a
bO:
	dN = cf & 3
	if base.F64_ge(aK, float64(0)) == 0 {
		goto bP
	}
	dO = 1
	if uint32(dO) < uint32(dN) {
		h = dO
		goto a
	}
	if base.F64_lt(aK, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto ao
bP:
	if dN == 0 {
		goto b
	}
	if base.F64_gt(aK, float64(-1.073741824e+09)) == 0 {
		goto ao
	}
	h = 1
	goto a
bI:
	hT = m.G27
	if aM != hT {
		goto bQ
	}
	if c != f {
		goto bR
	}
	h = 1
	goto a
bJ:
	hM = m.G10
	if dP != hM {
		goto f
	}
	aL = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cm) {
		goto bS
	}
	dX = 1
	hN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(aL, base.F64_convert_i32_s(hN*(dX-cm&3))) != 0 {
		h = dX
		goto a
	}
	goto b
bK:
	dQ = 3
	ch = aN & dQ
	dR = cg & dQ
	if !(uint32(ch) <= uint32(dR)) {
		bM = -1
		goto s
	}
	if !(uint32(dR) <= uint32(ch)) {
		bM = 1
		goto s
	}
	dS = 3
	dT = int32(uint32(aN) >> (uint(dS) % 32))
	dU = (dT - int32(uint32(cg)>>(uint(dS)%32))) * (1 - ch)
	if dU != 0 {
		bM = dU
		goto s
	}
	aO = dT
	goto bL
bS:
	if uint64(base.I64_reinterpret_f64(aL)<<1) < 18437736874454810624 {
		goto bT
	}
	if base.F64_le(aL, float64(0)) == 0 {
		goto b
	}
	h = bJ
	goto a
bT:
	dY = cm & 3
	if base.F64_ge(aL, float64(0)) == 0 {
		goto bU
	}
	dZ = 1
	if uint32(dZ) < uint32(dY) {
		goto b
	}
	if base.F64_lt(aL, float64(1.073741824e+09)) != 0 {
		h = dZ
		goto a
	}
bV:
	s = m.Env.PyObject_RichCompare(m, c, f, int32(5))
	a = m.M
	if s == 0 {
		goto r
	}
	hO = m.G18
	if s == hO {
		goto aq
	}
	hP = m.G17
	if s == hP {
		goto aq
	}
	hQ = m.G5
	if s != hQ {
		goto bW
	}
aq:
	hR = m.G18
	bK = base.B2i32(s == hR)
bX:
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		D = bK
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	if d1 == 0 {
		cn = bK
		co = s
		goto G
	}
	D = bK
	goto e
bU:
	if dY == 0 {
		h = bJ
		goto a
	}
	if base.F64_gt(aL, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto bV
bW:
	hS = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bK = hS
	goto bX
bQ:
	hX = m.G31
	if aM != hX {
		goto bY
	}
	if c != f {
		goto bZ
	}
	h = 1
	goto a
bR:
	hU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hV = m.G27
	if hU != hV {
		goto f
	}
	d2 = m.Env.PyUnicode_Compare(m, c, f)
	a = m.M
	if d2 != -1 {
		goto b0
	}
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW != 0 {
		goto r
	}
b0:
	h = int32(uint32(d2^-1) >> 31)
	goto a
bY:
	h2 = m.G32
	if aM != h2 {
		goto f
	}
	if c != f {
		goto b1
	}
	h = 1
	goto a
bZ:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hY = m.G31
	if d3 == hY {
		hZ = Fn11716(m, c, f)
		a = m.M
		h = hZ
		goto a
	}
	h0 = m.G32
	if d3 != h0 {
		goto f
	}
	h1 = Fn11717(m, c, f)
	a = m.M
	h = h1
	goto a
b1:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h3 = m.G32
	if d4 == h3 {
		h4 = Fn11718(m, c, f)
		a = m.M
		h = h4
		goto a
	}
	h5 = m.G31
	if d4 != h5 {
		goto f
	}
	h6 = Fn11719(m, c, f)
	a = m.M
	h = h6
	goto a
bG:
	ib = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bL = ib
	goto bH
bE:
	if aN&2 != 0 {
		goto b2
	}
	d7 = aP
b3:
	bM = d7
	goto s
b2:
	d7 = 0 - aP
	goto b3
bC:
	ij = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bN = ij
	goto bD
by:
	in = m.Env.PyObject_GetAttr(m, g, ed)
	a = m.M
	v = in
	goto bz
bA:
	io = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[109])))
	ip = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ip)+76))
	if eg == 0 {
		goto b4
	}
	iq = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, v, ef, e)
	a = m.M
	eh = iq
b5:
	ei = 0
	if ei <= eh {
		goto b6
	}
	aS = v
	aT = ei
	aU = 523
	goto h
b4:
	ir = m.Env.PyObject_SetAttr(m, v, ef, e)
	a = m.M
	eh = ir
	goto b5
b6:
	ej = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ej {
		goto ar
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ek
	if ek != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	is = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[108])))
	it = *(*int32)(unsafe.Add(a, uint32(g)+4))
	em = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if em == 0 {
		goto b7
	}
	iu = m.T0[em].(func(*base.Module, int32, int32) int32)(m, g, el)
	a = m.M
	w = iu
b8:
	if w != 0 {
		goto b9
	}
	E = e
	F = 524
	G = c
	H = 0
	goto d
b7:
	iv = m.Env.PyObject_GetAttr(m, g, el)
	a = m.M
	w = iv
	goto b8
b9:
	iw = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[110])))
	ix = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ix)+76))
	if eo == 0 {
		goto ca
	}
	iy = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, w, en, c)
	a = m.M
	ep = iy
cb:
	eq = 0
	if eq <= ep {
		goto cc
	}
	aS = w
	aT = eq
	aU = 524
	goto h
ca:
	iz = m.Env.PyObject_SetAttr(m, w, en, c)
	a = m.M
	ep = iz
	goto cb
cc:
	er = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < er {
		goto as
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = es
	if es != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
as:
	iA = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[109])))
	iB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iB)+76))
	if eu == 0 {
		goto cd
	}
	iC = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, g, et, e)
	a = m.M
	ev = iC
ce:
	ew = 0
	if ew <= ev {
		goto E
	}
	E = e
	F = 525
	G = c
	H = ew
	goto d
cd:
	iD = m.Env.PyObject_SetAttr(m, g, et, e)
	a = m.M
	ev = iD
	goto ce
bf:
	iG = m.G5
	if i == iG {
		goto p
	}
	eC = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[83])))
	cp = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[111])))
	iI = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iH, cp, iI)
	a = m.M
	if aQ == 0 {
		goto cf
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eD {
		x = aQ
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eD + 1
	x = aQ
at:
	iM = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[112])))
	iN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if eH == 0 {
		goto cg
	}
	iO = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, x, eG)
	a = m.M
	o = iO
ch:
	if o != 0 {
		goto ba
	}
	eI = x
	eJ = i
	eK = 528
	eL = 0
	goto Z
cf:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto au
	}
	iJ = m.G22
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, eE, iK)
	a = m.M
	if iL != 0 {
		goto ci
	}
	N = e
	O = 528
	P = c
	Q = i
	R = bO
	goto c
au:
	eF = Fn11549(m, cp)
	a = m.M
	if eF != 0 {
		x = eF
		goto at
	}
	N = e
	O = 528
	P = c
	Q = i
	R = bO
	goto c
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cg:
	iP = m.Env.PyObject_GetAttr(m, x, eG)
	a = m.M
	o = iP
	goto ch
bb:
	iT = m.Env.PyObject_GetAttr(m, g, eP)
	a = m.M
	y = iT
	goto bc
bd:
	iU = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[107])))
	iV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eT == 0 {
		goto cj
	}
	iW = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, y, eS)
	a = m.M
	an = iW
ck:
	if an != 0 {
		goto cl
	}
	eU = 0
	aW = e
	aX = b
	aY = d
	aZ = y
	a0 = c
	a1 = i
	a2 = 528
	a3 = eU
	a4 = o
	a5 = eU
	goto N
cj:
	iX = m.Env.PyObject_GetAttr(m, y, eS)
	a = m.M
	an = iX
	goto ck
cl:
	eV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eV {
		goto av
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eW
	if eW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	iY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iZ = m.G12
	if iY == iZ {
		goto cm
	}
	e1 = b + 68
	ao = 0
	aR = o
	e2 = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	e3 = 0
	I = Fn11533(m, aR, e1, e2, e3)
	a = m.M
	if ao == e3 {
		goto I
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e4 {
		goto I
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e5
	if e5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	e6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e6 {
		goto aw
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e7
	if e7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aw:
	e8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e8 {
		goto ax
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e9
	if e9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ax:
	if I != 0 {
		goto co
	}
	N = e
	O = 528
	P = c
	Q = i
	R = 0
	goto c
cm:
	cq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eX {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eX + 1
cp:
	eY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eY {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eY + 1
cq:
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto ay
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e0
	if e0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	e1 = b + 64
	ao = cr
	aR = cq
	e2 = 3
	goto cn
co:
	i0 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[108])))
	i1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if fb == 0 {
		goto cr
	}
	i2 = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, g, fa)
	a = m.M
	z = i2
cs:
	fc = 528
	if z != 0 {
		goto a7
	}
	aS = I
	aT = i
	aU = fc
	goto h
cr:
	i3 = m.Env.PyObject_GetAttr(m, g, fa)
	a = m.M
	z = i3
	goto cs
a8:
	i7 = m.Env.PyObject_SetAttr(m, z, fe, I)
	a = m.M
	fg = i7
	goto a9
a5:
	ja = m.G5
	if n == ja {
		goto t
	}
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[111])))
	J = Fn11532(m, jc)
	a = m.M
	if J != 0 {
		goto ct
	}
	N = e
	O = 531
	P = c
	Q = i
	R = n
	goto c
J:
	ap = e
	aq = cu
	ar = b
	as = d
	at = cv
	au = c
	av = i
	aw = cw
	ax = n
	ay = cx
	az = 0
	goto w
cu:
	ga = 531
	gb = 0
	if aV != 0 {
		bP = aV
		gc = K
		gd = i
		ge = ga
		gf = gb
		gg = n
		gh = V
		goto T
	}
	cu = V
	cv = K
	cw = ga
	cx = gb
	goto J
t:
	f7 = m.G5
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if f8 <= 1073741823 {
		goto cv
	}
	X = e
	Y = b
	Z = d
	aa = f7
	ab = c
	ac = i
	ad = n
	goto o
ct:
	jd = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[112])))
	je = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fy == 0 {
		goto cw
	}
	jf = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, J, fx)
	a = m.M
	p = jf
cx:
	if p != 0 {
		goto cy
	}
	bQ = e
	bR = b
	bS = d
	bT = c
	bU = i
	bV = 531
	bW = n
	bX = J
	goto a1
cw:
	jg = m.Env.PyObject_GetAttr(m, J, fx)
	a = m.M
	p = jg
	goto cx
cy:
	fz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fz {
		goto az
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fA
	if fA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
az:
	jh = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[108])))
	ji = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if fC == 0 {
		goto cz
	}
	jj = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, g, fB)
	a = m.M
	A = jj
cA:
	fD = 531
	fE = 0
	if A != 0 {
		goto cB
	}
	cu = p
	cv = 0
	cw = fD
	cx = fE
	goto J
cz:
	jk = m.Env.PyObject_GetAttr(m, g, fB)
	a = m.M
	A = jk
	goto cA
cB:
	jl = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[105])))
	jm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if fG == 0 {
		goto cC
	}
	jn = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, A, fF)
	a = m.M
	K = jn
cD:
	if K != 0 {
		goto cE
	}
	ap = e
	aq = p
	ar = b
	as = d
	at = 0
	au = c
	av = i
	aw = fD
	ax = n
	ay = fE
	az = A
	goto w
cC:
	jo = m.Env.PyObject_GetAttr(m, A, fF)
	a = m.M
	K = jo
	goto cD
cE:
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto aA
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	jp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jq = m.G12
	if jp == jq {
		goto cF
	}
	aV = 0
	fN = b + 64 | 4
	fO = -2147483646
	V = p
cG:
	jr = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	js = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[113])))
	if W == 0 {
		goto cu
	}
	fP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fP {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fP + 1
cH:
	L = m.Env.PyObject_Vectorcall(m, V, fN, fO, W)
	a = m.M
	Fn11515(m, aV)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fQ {
		goto aB
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fR
	if fR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	fS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fS {
		goto aC
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	fU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fU {
		goto aD
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fV
	if fV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	if L != 0 {
		goto cI
	}
	fW = m.G1
	Fn11546(m, fW+56124, 531, fW+2541)
	a = m.M
	X = e
	Y = b
	Z = d
	aa = 0
	ab = c
	ac = i
	ad = n
	goto o
cF:
	cs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fJ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fJ + 1
cJ:
	fK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fK {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fK + 1
cK:
	fL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fL {
		goto aE
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fM
	if fM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	aV = ct
	fN = b + 64
	fO = 3
	V = cs
	goto cG
cI:
	jt = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[108])))
	ju = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if fY == 0 {
		goto cL
	}
	jv = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, g, fX)
	a = m.M
	B = jv
cM:
	if B != 0 {
		goto cN
	}
	bf = e
	bg = b
	bh = d
	bi = c
	bj = i
	bk = 531
	bl = n
	bm = L
	bn = 0
	goto O
cL:
	jw = m.Env.PyObject_GetAttr(m, g, fX)
	a = m.M
	B = jw
	goto cM
cN:
	jx = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[105])))
	jy = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(jy)+76))
	if f0 == 0 {
		goto cO
	}
	jz = m.T0[f0].(func(*base.Module, int32, int32, int32) int32)(m, B, fZ, L)
	a = m.M
	f1 = jz
cP:
	f2 = 0
	if f2 <= f1 {
		goto cQ
	}
	cu = B
	cv = f2
	cw = 531
	cx = L
	goto J
cO:
	jA = m.Env.PyObject_SetAttr(m, B, fZ, L)
	a = m.M
	f1 = jA
	goto cP
cQ:
	f3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f3 {
		goto aF
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f4
	if f4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aF:
	f5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f5 {
		goto t
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f6
	if f6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto t
cv:
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = f8 + 1
	X = e
	Y = b
	Z = d
	aa = f9
	ab = c
	ac = i
	ad = n
	goto o
}
