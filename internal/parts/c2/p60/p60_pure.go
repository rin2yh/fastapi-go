//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p59"
	"unsafe"
)

func Fn428(m *base.Module, l0 int32) int32 {
	Fn422(m, l0)
	return 0
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gg, b, aq, gh, ar, a7, bT, a8, bU, a9, bV, ba, bW, gi, gj, bb int32
	var bX, bc, bd, be, bY, bZ, bf, bg, b0, gk, b1, b2, gl, gm, bh, b3 int32
	var bi, b4, gn, b5, gp, gq, b6, gr, as, b7, at, b8, gs, au, b9, av int32
	var ca, gt, cb, gu, cc, aw, cd, gv, ce, gw, cf, ax, cg, bj, ch, bk int32
	var gx, ci, cj, bl, D, E, gy, gz, gA, gB, ck, bm, ay, cl, cm, az int32
	var cn, bn, bo, bp, co, bq, cp, gC, aA, cq, cr, gD, aB, cs, ct, gE int32
	var aC, gF, cu, gG, br, O, P, Q, R, cv, j, bs, gH, cw, gI, cx int32
	var gJ, S, gK, cy, cz, gL, gM, gN, gO, n, gP, cA, cB, v, gQ, cC int32
	var cD, cE, c, gR, cF, cG, w, cH, cI, cJ, aD, gS, x, cK, gT, aE int32
	var bt, cL, cM, cN, cO, T, cP, cQ, F, bu, U, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, V, gU, bv, y, gV, c1, bw, c2, bx, c3, gW int32
	var aF, e, f, gX, c4, gY, c5, gZ, g0, k, g1, g2, g3, g4, c6, c7 int32
	var g5, g6, by, c8, c9, g7, g8, da, db, dc, dd, de, g9, df, ha, dg int32
	var hb, hc, o, bz, bA, hd, dh, he, di, hf, hg, g, dj, dk, dl, dm int32
	var hh, bB, hi, W, dn, do, hj, hk, hl, dp, p, hm, hn, bC, bD, dq int32
	var dr, ds, dt, du, G, z, dv, ho, A, dw, d, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, hp, hq, hr, hs, ht, hu, hv, hw, X, dG, dH, dI int32
	var dJ, bE, hx, bF, dK, dL, Y, hy, hz, hA, aG, bG, dM, dN, dO, dP int32
	var Z, dQ, dR, dS, hB, aH, dT, dU, bH, dV, dW, dX, dY, dZ, d0, hC int32
	var bI, hD, aa, d1, d2, hE, hF, hG, d3, bJ, d4, t, hH, hI, aI, bK int32
	var d5, d6, d7, d8, B, ab, d9, ea, hJ, u, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, hK, el, h, hL, em, hM, hN, i, hO, hP, en, aJ int32
	var eo, hQ, ep, hR, hS, hT, bL, aK, eq, er, es, et, eu, H, ac, ev int32
	var aL, ew, ex, ey, ez, eA, eB, hU, eC, hV, eD, hW, hX, hY, eE, hZ int32
	var h0, h1, h2, I, eF, eG, eH, eI, eJ, bM, eK, eL, eM, eN, ad, ae int32
	var bN, af, ag, ah, ai, aj, eO, ak, al, eP, am, eQ, aM, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, bO, bP, C, an, e0, aN, e1, e2, e3, e4 int32
	var e5, aO, e6, e7, e8, J, K, L, N, h3, e9, h4, h5, h6, fa, h7 int32
	var h8, h9, ia, l, fb, fc, fd, fe, ib, ic, id, ie, ig, bQ, ff, fg int32
	var ih, bR, fh, fi, fj, fk, fl, fm, fn, fo, fp, aP, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, aQ, fB, fC, fD, fE, fF, fG, q, aR int32
	var fH, fI, fJ, aS, fK, fL, aT, fM, fN, fO, r, s, fP, fQ, aU, fR int32
	var fS, aV, fT, fU, aW, fV, fW, aX, fX, fY, aY, fZ, f0, aZ, f1, f2 int32
	var ao, a0, ii, ij, ik, a1, f3, f4, a2, f5, f6, a3, f7, f8, a4, f9 int32
	var ga, a5, gb, gc, a6, gd, ge, gf, ap int32
	var bS, il, im, in int64
	_, _, _ = gK, gN, ik
	gg = m.G0
	b = gg - 144
	m.G0 = b
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	aq = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gh
	il = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = il
	im = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = im
	in = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = in
	if l3 == 0 {
		goto Y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto g
	}
	if ar == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 50553
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 27185
	gK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aX
	}
	cy = S + 6388
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cy
	if l2 < 2 {
		goto aZ
	}
	cz = 4
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cz
	gL = m.G10
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, S+122245, b)
	a = m.M
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a2 == 0 {
		goto l
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f5 {
		goto l
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f6
	if f6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == 0 {
		goto m
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f7 {
		goto m
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = f8
	if f8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		goto n
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f9 {
		goto n
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ga
	if ga != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a5 == 0 {
		goto o
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gb {
		goto o
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gc
	if gc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == 0 {
		goto p
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gd {
		goto p
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ge
	if ge != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	gf = m.G1
	Fn750(m, gf+50395, 658, gf+3987)
	a = m.M
	ap = 0
i:
	m.G0 = b + 144
	return ap
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a1 == 0 {
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f3 {
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f4
	if f4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0 + 50553
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0 + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0 + 27185
	ii = m.G10
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, a0+122245, b+32)
	a = m.M
	goto g
a1:
	ao = D + 2
	goto b
a2:
	ao = D + 3
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto a3
	}
	fJ = 0
a4:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS == 0 {
		goto q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aT == 0 {
		goto r
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fM {
		goto r
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fN
	if fN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
r:
	fO = m.G1
	Fn750(m, fO+50395, 668, fO+3987)
	a = m.M
	r = 0
	s = fJ
c:
	if s == 0 {
		goto s
	}
	fP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fP {
		goto s
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fQ
	if fQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aU == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
t:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aV == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW == 0 {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fV {
		goto v
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fW
	if fW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aX == 0 {
		goto w
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fX {
		goto w
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fY
	if fY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aY == 0 {
		goto x
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fZ {
		goto x
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f0
	if f0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == 0 {
		ap = r
		goto i
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f1 {
		ap = r
		goto i
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f2
	if f2 != 0 {
		ap = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ap = r
	goto i
a5:
	gO = m.Env.PyObject_GetAttr(m, j, cw)
	a = m.M
	n = gO
	goto ad
j:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	gH = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[4])))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cx == bs {
		goto a5
	}
	gJ = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, j, cw)
	a = m.M
	n = gJ
	goto ad
Y:
	bm = 0
	switch l2 + -2 {
	case 0:
		bn = bm
		bo = bm
		goto ae
	case 1:
		cm = bm
		goto af
	case 2:
		goto a6
	default:
		goto aW
	}
Z:
	gi = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+87)))
	if gj&4 == 0 {
		goto a7
	}
	bb = l2 << 2
	bX = l1 + bb
	bc = b + 64 + bb
	bd = 0
a8:
	be = bd << 2
	bY = *(*int32)(unsafe.Add(a, uint32(l3+16+be)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bZ == 0 {
		goto a9
	}
	bf = bc + 4
	bg = b + 96 + bb
	b0 = bZ
ba:
	gk = *(*int32)(unsafe.Add(a, uint32(b0)))
	if gk == bY {
		goto bb
	}
	b1 = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if b2 != 0 {
		bf = bf + b1
		bg = bg + b1
		b0 = b2
		goto ba
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gl = m.G1
	gm = Fn797(m, bY, b+64, bc, b+140, gl+50553)
	a = m.M
	switch gm + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto bc
	}
ag:
	b5 = bd + 1
	if b5 != ar {
		bd = b5
		goto a8
	}
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b6 != 0 {
		at = b6
		goto be
	}
	gr = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[5])))
	b7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b7 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b7 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	at = as
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b8 != 0 {
		av = b8
		goto bg
	}
	gs = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[5])))
	b9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b9 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b9 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = au
bg:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ca != 0 {
		aw = ca
		goto bi
	}
	gt = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < cb {
		goto bj
	}
	gu = m.G5
	*(*int32)(unsafe.Add(a, uint32(gu))) = cb + 1
bj:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cc
	aw = cc
bi:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cd != 0 {
		ax = cd
		goto bk
	}
	gv = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ce {
		goto bl
	}
	gw = m.G5
	*(*int32)(unsafe.Add(a, uint32(gw))) = ce + 1
bl:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	ax = cf
bk:
	if 1 < l2 {
		O = av
		P = ax
		Q = at
		R = aw
		goto j
	}
	cg = (2 - l2) & 3
	if cg == 0 {
		bl = l2
		goto bm
	}
	bj = l2
	ch = cg
	bk = b + 96 + l2<<2
bn:
	gx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gx == 0 {
		ao = bj
		goto b
	}
	ci = bj + 1
	cj = ch + -1
	if cj != 0 {
		bj = ci
		ch = cj
		bk = bk + 4
		goto bn
	}
	bl = ci
bm:
	if uint32(l2+1) < 3 {
		O = av
		P = ax
		Q = at
		R = aw
		goto j
	}
	D = bl
	E = b + 96 + bl<<2
bo:
	gy = *(*int32)(unsafe.Add(a, uint32(E)))
	if gy == 0 {
		ao = D
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if gz != 0 {
		goto bp
	}
	ao = D + 1
	goto b
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	goto Z
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	goto aa
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	goto ab
aV:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bT {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bT + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	goto ac
a7:
	gp = m.G1
	gq = Fn798(m, l3, b+64, b+96, l2, ar, gp+50553, 1)
	a = m.M
	if gq < 0 {
		goto g
	}
	goto bd
bc:
	bi = *(*int32)(unsafe.Add(a, uint32(bX+be)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b4 + 1
bu:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+96+gn<<2))) = bi
	goto ag
bb:
	bh = *(*int32)(unsafe.Add(a, uint32(bX+be)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b3 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b3 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	goto ag
bp:
	gA = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if gA == 0 {
		goto a1
	}
	gB = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if gB == 0 {
		goto a2
	}
	ck = D + 4
	if ck != 2 {
		D = ck
		E = E + 16
		goto bo
	}
	O = av
	P = ax
	Q = at
	R = aw
	goto j
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < co {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = co + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	if bo != 0 {
		cr = bo
		goto by
	}
	gC = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[5])))
	cq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	cr = aA
by:
	if bn != 0 {
		ct = bn
		goto bA
	}
	gD = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[5])))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	ct = aB
bA:
	gE = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(gE)))
	if aC < 1073741824 {
		goto bC
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gF
ah:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	O = ct
	P = br
	Q = cr
	R = br
	goto j
af:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cn {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cn + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	bn = cm
	bo = az
	goto ae
a6:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cl {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cl + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	cm = ay
	goto af
bC:
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cu
	if aC == 1073741823 {
		goto ah
	}
	gG = m.G5
	*(*int32)(unsafe.Add(a, uint32(gG))) = aC + 2
	goto ah
aX:
	cy = S + 6849
	goto aY
aZ:
	cz = 2
	goto a0
a3:
	gP = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[6])))
	v = m.Env.X_PyType_Lookup(m, cA, cB)
	a = m.M
	if v == 0 {
		goto bF
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gQ)+136))
	if cC != 0 {
		goto bG
	}
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		c = v
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cD + 1
	c = v
ai:
	gR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[7])))
	w = m.Env.X_PyType_Lookup(m, cF, cG)
	a = m.M
	if w == 0 {
		goto bH
	}
	cH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+136))
	if cI != 0 {
		goto bI
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	x = w
	cK = cH
bK:
	gT = m.G27
	if cK == gT {
		goto bL
	}
	T = x
	cP = b + 68
	cQ = -2147483648
	F = 0
bM:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	U = Fn742(m, T, cP, cQ, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	if F == bu {
		goto y
	}
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cR {
		goto y
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		goto aj
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cU
	if cU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	if U == cV {
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cW {
		goto ak
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cX
	if cX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		goto al
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	if cZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	c0 = b + 64 | 4
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(V)+92))
	bv = gU
bN:
	y = *(*int32)(unsafe.Add(a, uint32(bv)))
	if y == 0 {
		goto bO
	}
	gV = m.G5
	if y != gV {
		goto bP
	}
bO:
	c1 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if c1 != 0 {
		bv = c1
		goto bN
	}
	bw = 0
	aF = bw
	e = bw
	f = bw
bQ:
	gX = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[8])))
	gY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if c5 == 0 {
		goto bR
	}
	gZ = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, j, c4)
	a = m.M
	k = gZ
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if k != 0 {
		goto bT
	}
	bO = 0
	bP = 669
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	C = bO
	an = 0
	e0 = bP
bU:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN == 0 {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
A:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e3
	if an == e3 {
		goto B
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e4 {
		goto B
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e5
	if e5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
B:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aO == 0 {
		goto C
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e6 {
		goto C
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e7
	if e7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
C:
	e8 = m.G1
	Fn750(m, e8+50395, e0, e8+3987)
	a = m.M
	Fn805(m, V, b+140, b+132, b+136)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if N == 0 {
		goto D
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(h3)+64))
	if e9 != 0 {
		goto bV
	}
	h4 = m.Env.PyObject_Call(m, c, N, int32(0))
	a = m.M
	l = h4
an:
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fb {
		goto ao
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto ap
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fe
	if fe != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ap:
	if l == 0 {
		goto D
	}
	ib = m.G22
	if l == ib {
		goto aq
	}
	ic = m.G21
	if l == ic {
		goto aq
	}
	id = m.G5
	if l != id {
		goto bW
	}
aq:
	ie = m.G22
	bQ = base.B2i32(l == ie)
bX:
	ff = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ff {
		goto ar
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fg
	if fg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	if bQ < 0 {
		goto D
	}
	if bQ != 0 {
		goto bY
	}
	ih = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn806(m, ih, J, K, L)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
D:
	fA = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = aF
	if aQ == 0 {
		goto E
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fB {
		goto E
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fC
	if fC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fD {
		goto F
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fE
	if fE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if f == 0 {
		q = C
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fF {
		q = C
		goto a
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fG
	if fG != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aR == 0 {
		goto G
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fH {
		goto G
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fI
	if fI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	fJ = q
	goto a4
as:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aM == 0 {
		goto H
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eR {
		goto H
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eS
	if eS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
H:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eT
	if ak == eT {
		goto I
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eU {
		goto I
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eV
	if eV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	if am == 0 {
		goto J
	}
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto J
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	if al == 0 {
		goto K
	}
	eY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eY {
		goto K
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eZ
	if eZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
K:
	C = eP
	an = eO
	e0 = eQ
	goto bU
d:
	eO = af
	ak = ag
	al = ah
	eP = 0
	am = ai
	eQ = aj
	goto as
e:
	bN = 0
	af = bN
	ag = bN
	ah = ad
	ai = bN
	aj = ae
	goto d
at:
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < db {
		goto au
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dc
	if dc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dd
	if da == dd {
		goto bZ
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = de
	g9 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[8])))
	ha = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dg == de {
		goto b0
	}
	hb = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, j, df)
	a = m.M
	o = hb
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	bz = 0
	bA = 670
	if o == bz {
		ad = bz
		ae = bA
		goto e
	}
	hd = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[9])))
	he = *(*int32)(unsafe.Add(a, uint32(o)+4))
	di = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if di == 0 {
		goto b2
	}
	hf = m.T0[di].(func(*base.Module, int32, int32) int32)(m, o, dh)
	a = m.M
	g = hf
b3:
	if g == 0 {
		ad = bz
		ae = bA
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto av
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
av:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[10])))
	bB = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[11])))
	hi = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bB, hi)
	a = m.M
	if W == dl {
		goto b4
	}
	dn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dn {
		p = W
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dn + 1
	p = W
aw:
	hm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hn = m.G27
	if hm == hn {
		goto b5
	}
	du = -2147483648
	G = p
	z = 0
	dv = b + 68
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	ho = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[12])))
	if A == 0 {
		dE = G
		dF = z
		goto b7
	}
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dw + 1
b8:
	d = m.Env.PyObject_Vectorcall(m, G, dv, du, A)
	a = m.M
	if z == 0 {
		goto L
	}
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dz {
		goto ax
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dA
	if dA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	dB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dB {
		goto ay
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dC
	if dC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	if d != 0 {
		goto b9
	}
	dD = 0
	dE = dD
	dF = dD
b7:
	af = g
	ag = 0
	ah = dE
	ai = dF
	aj = 674
	goto d
az:
	q = 0
	goto a
bF:
	g7 = m.G4
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetObject(m, g8, cB)
	a = m.M
	goto az
bG:
	cE = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cA)
	a = m.M
	if cE == 0 {
		goto az
	}
	c = cE
	goto ai
z:
	by = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		q = by
		goto a
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		q = by
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = by
	goto a
bH:
	g5 = m.G4
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	m.Env.PyErr_SetObject(m, g6, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto z
bI:
	aD = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	if aD == 0 {
		goto z
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	x = aD
	cK = gS
	goto bK
bL:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cL {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cL + 1
ca:
	cM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cM {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cN {
		goto aA
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cO
	if cO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aA:
	T = aE
	cP = b + 64
	cQ = 1
	F = bt
	goto bM
bP:
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = c2 + 1
cc:
	bx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < c3 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = c3 + 1
cd:
	gW = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aF = y
	e = bx
	f = gW
	goto bQ
bR:
	g0 = m.Env.PyObject_GetAttr(m, j, c4)
	a = m.M
	k = g0
	goto bS
bT:
	g1 = m.G22
	if k == g1 {
		goto aB
	}
	g2 = m.G21
	if k == g2 {
		goto aB
	}
	g3 = m.G5
	if k != g3 {
		goto ce
	}
aB:
	g4 = m.G22
	da = base.B2i32(k == g4)
	goto at
ce:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if c6 <= c7 {
		da = c7
		goto at
	}
	ad = c6
	ae = 669
	goto e
aC:
	eN = 0
	af = eK
	ag = eN
	ah = eL
	ai = eN
	aj = eM
	goto d
aD:
	eK = g
	eL = 0
	eM = 674
	goto aC
aE:
	bM = 0
	eO = bM
	ak = bM
	al = eJ
	eP = h
	am = bM
	eQ = 682
	goto as
M:
	ev = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = aF
	if aL == 0 {
		goto N
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ew {
		goto N
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ex
	if ex != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	ey = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ey {
		goto O
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ez
	if ez != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if f == 0 {
		goto P
	}
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		goto P
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	hU = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[13])))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hV)+64))
	if eD != 0 {
		goto cf
	}
	hW = m.Env.PyObject_Call(m, c, eC, int32(0))
	a = m.M
	I = hW
aF:
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eF {
		goto aG
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eG
	if eG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	if I != 0 {
		goto cg
	}
	q = H
	goto a
aH:
	hH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hI = m.G27
	if hH == hI {
		goto ch
	}
	B = 0
	ab = t
	d9 = c0
	ea = -2147483644
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	hJ = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		ek = B
		goto cj
	}
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eb {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eb + 1
ck:
	ec = m.Env.PyObject_Vectorcall(m, ab, d9, ea, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ec
	if B == 0 {
		goto Q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ed {
		goto Q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ee
	if ee != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	ef = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ei {
		goto aJ
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ej
	if ej != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if ec != 0 {
		goto cl
	}
	ek = eh
cj:
	eK = ek
	eL = 0
	eM = 679
	goto aC
cm:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d4
	H = d4
	ac = dZ
	goto M
bZ:
	d0 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[10])))
	bI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[15])))
	hD = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bI, hD)
	a = m.M
	if aa == 0 {
		goto cn
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d1 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	t = aa
	goto aH
b0:
	hc = m.Env.PyObject_GetAttr(m, j, df)
	a = m.M
	o = hc
	goto b1
b2:
	hg = m.Env.PyObject_GetAttr(m, o, dh)
	a = m.M
	g = hg
	goto b3
b4:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto cp
	}
	hj = m.G13
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, do, hk)
	a = m.M
	if hl == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	dp = Fn752(m, bB)
	a = m.M
	if dp == 0 {
		goto aD
	}
	p = dp
	goto aw
b5:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dq {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dq + 1
cq:
	dr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dr {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dr + 1
cr:
	ds = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ds {
		goto aK
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dt
	if dt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	du = 1
	G = bC
	z = bD
	dv = b + 64
	goto b6
b9:
	hp = m.G5
	if d != hp {
		goto cs
	}
	hq = m.G1
	hr = m.G10
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.Env.PyErr_SetString(m, hs, hq+61584)
	a = m.M
	ht = m.G5
	dG = ht
ct:
	dH = 0
	af = g
	ag = dG
	ah = dH
	ai = dH
	aj = 674
	goto d
f:
	hy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hz = m.G27
	if hy == hz {
		goto cu
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Z = g
	dQ = -2147483645
	dR = hA
	dS = c0
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dR
	hB = m.Env.PyObject_VectorcallDict(m, Z, dS, dQ, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hB
	aH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aH == 0 {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dV {
		goto aL
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW
	if dW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dX {
		goto aM
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dY
	if dY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dZ != 0 {
		goto cm
	}
	bO = 0
	bP = 670
	goto am
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	hx = m.G9
	bF = Fn742(m, hx, b+68, -2147483647, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	if bF != 0 {
		goto cx
	}
	af = g
	ag = d
	ah = bE
	ai = 0
	aj = bA
	goto d
cy:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if dI <= 1073741823 {
		goto cz
	}
	Y = X
	goto f
cs:
	hu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hv = m.G9
	if hu != hv {
		goto cw
	}
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if hw == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
		Y = d
		goto f
	}
	X = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	if X != 0 {
		goto cy
	}
	dG = d
	goto ct
cz:
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	if dJ != 0 {
		Y = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = X
	goto f
cx:
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto aN
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aN:
	Y = bF
	goto f
cu:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	bG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dM {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dM + 1
cA:
	dN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dN {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dN + 1
cB:
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dO {
		goto aO
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dP
	if dP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aO:
	Z = bG
	dQ = 4
	dR = aG
	dS = b + 64
	goto cv
cn:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aP
	}
	hE = m.G13
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, d2, hF)
	a = m.M
	if hG != 0 {
		goto cC
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d3
	ad = d3
	ae = 679
	goto e
aP:
	bJ = Fn752(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	if bJ != 0 {
		t = bJ
		goto aH
	}
	ad = 0
	ae = 679
	goto e
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
ch:
	aI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d5 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = d5 + 1
cD:
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d6 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d6 + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d7 {
		goto aQ
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d8
	if d8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aQ:
	B = bK
	ab = aI
	d9 = b + 64
	ea = 5
	goto ci
cl:
	hK = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[16])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if em == 0 {
		goto cF
	}
	hM = m.T0[em].(func(*base.Module, int32, int32) int32)(m, j, el)
	a = m.M
	i = hM
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i != 0 {
		goto cH
	}
	bO = h
	bP = 682
	goto am
cF:
	hN = m.Env.PyObject_GetAttr(m, j, el)
	a = m.M
	i = hN
	goto cG
cH:
	hO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hP = m.G28
	if hO != hP {
		goto cI
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if en <= aJ {
		goto aR
	}
	if aJ <= en>>1 {
		goto aR
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eo + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aJ + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hQ+aJ<<2))) = h
k:
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < es {
		goto aS
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = et
	if et != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	if eu <= 1073741823 {
		goto cK
	}
	H = h
	ac = h
	goto M
cI:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bL = 0
	aK = m.Env.PyObject_VectorcallMethod(m, hT, b+64, int32(-2147483646), bL)
	a = m.M
	if aK == bL {
		eJ = bL
		goto aE
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eq {
		goto k
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = er
	if er != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto k
aR:
	ep = 0
	hR = m.Env.PyList_Append(m, i, h)
	a = m.M
	if ep <= hR {
		goto k
	}
	eJ = ep
	goto aE
cK:
	*(*int32)(unsafe.Add(a, uint32(h))) = eu + 1
	H = h
	ac = h
	goto M
cf:
	hX = m.G1
	hY = m.Env.Py_EnterRecursiveCall(m, hX+12537)
	a = m.M
	if hY != 0 {
		goto aT
	}
	eE = m.T0[eD].(func(*base.Module, int32, int32, int32) int32)(m, c, eC, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eE != 0 {
		I = eE
		goto aF
	}
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ != 0 {
		goto aT
	}
	h0 = m.G1
	h1 = m.G16
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetString(m, h2, h0+50997)
	a = m.M
aT:
	I = 0
	goto aF
cg:
	eH = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(eH <= 1073741823) {
		r = ac
		s = H
		goto c
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eI
	if eI != 0 {
		r = ac
		s = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = ac
	s = H
	goto c
bV:
	h5 = m.G1
	h6 = m.Env.Py_EnterRecursiveCall(m, h5+12537)
	a = m.M
	if h6 != 0 {
		goto aU
	}
	fa = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, c, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fa != 0 {
		l = fa
		goto an
	}
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 != 0 {
		goto aU
	}
	h8 = m.G1
	h9 = m.G16
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	m.Env.PyErr_SetString(m, ia, h8+50997)
	a = m.M
aU:
	l = 0
	goto an
bW:
	ig = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bQ = ig
	goto bX
bY:
	if J == 0 {
		goto S
	}
	fh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fh {
		goto S
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fi
	if fi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fj
	if K == fj {
		goto T
	}
	fk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fk {
		goto T
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fl
	if fl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fm
	if L == fm {
		goto U
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fn {
		goto U
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fo
	if fo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	fp = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = aF
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fq
	if aP == fq {
		goto V
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fr {
		goto V
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fs
	if fs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
V:
	if e == 0 {
		goto W
	}
	ft = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ft {
		goto W
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fu
	if fu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fv {
		goto X
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fw
	if fw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	fx = m.G5
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	if !(fy <= 1073741823) {
		r = fx
		s = C
		goto c
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = fy + 1
	r = fz
	s = C
	goto c
}
func Fn5247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hT, b, dj, hU, bv, dk, bM, dl, bN, dm, hV, hW, bO, dn, bP, do int32
	var bw, hX, hY, hZ, h0, h1, dp, bQ, bR, dq, h2, dr, ds, bS, am, an int32
	var h3, h4, h5, h6, dt, du, bx, bT, dv, h7, dw, dx, aI, h8, h9, dy int32
	var dz, dA, dB, dC, o, dD, by, ia, ib, ic, id, L, bU, bV, dE, dF int32
	var ie, dG, ig, v, aJ, c, aK, dH, dI, d, dJ, ih, bW, ii, aL, dK int32
	var dL, ij, ik, il, dM, N, dN, ao, im, in, io, dO, dP, dQ, ip, bX int32
	var iq, aM, dR, dS, ir, is, it, dT, O, dU, iu, iv, iw, dV, dW, dX int32
	var ix, bY, iy, aN, dY, dZ, iz, iA, iB, d0, P, d1, iC, iD, iE, d2 int32
	var d3, d4, iF, bZ, iG, aO, d5, d6, iH, iI, iJ, d7, Q, d8, iK, iL int32
	var iM, d9, ea, eb, iN, b0, iO, aP, ec, ed, iP, iQ, iR, ee, R, ef int32
	var iS, iT, iU, eg, eh, ei, iV, b1, iW, aQ, ej, ek, iX, iY, iZ, el int32
	var S, em, i0, i1, i2, en, eo, r, ep, eq, er, i3, i4, i5, es, et int32
	var i6, i7, i8, eu, ev, i9, ja, jb, ew, aR, jc, jd, je, jf, p, aS int32
	var jg, jh, A, ji, ex, jj, ey, jk, jl, e, b2, ez, eA, eB, bz, jm int32
	var jn, B, jo, eC, jp, eD, jq, jr, w, T, eE, eF, js, aT, aU, jt int32
	var ju, b3, b4, eG, eH, eI, eJ, b5, eK, aV, eL, f, eM, eN, eO, eP int32
	var b6, ap, jv, jw, C, jx, eQ, jy, eR, jz, jA, g, b7, b8, b9, ca int32
	var cb, eS, eT, eU, jB, jC, D, jD, eV, jE, eW, jF, jG, s, aq, eX int32
	var eY, jH, jI, E, jJ, eZ, jK, e0, jL, jM, x, cc, e1, e2, jN, jO int32
	var cd, ce, e3, e4, e5, e6, e7, aW, cf, e8, aX, e9, fa, fb, jP, jQ int32
	var cg, ch, fc, fd, fe, ff, ci, fg, fh, aY, jR, F, fi, fj, fk, fl int32
	var bA, jS, jT, G, jU, fm, jV, fn, jW, jX, y, aZ, fo, fp, jY, jZ int32
	var cj, ck, fq, fr, fs, ft, cl, a0, fu, fv, j0, ar, fw, fx, j1, j2 int32
	var cm, cn, fy, fz, fA, fB, bB, as, fC, fD, j3, U, fE, n, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, bC, fN, fO, fP, fQ, co, fR, j4, j5, H int32
	var fS, j6, fT, j7, fU, j8, j9, z, cp, fV, fW, ka, kb, cq, cr, fX int32
	var fY, fZ, f0, f1, at, f2, bD, kc, f3, kd, V, f4, t, f5, f6, f7 int32
	var f8, f9, ga, gb, cs, ct, cu, cv, cw, cx, cy, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, cz, bE, u, cA, cB, a1, ke, kf, kg, kh, cC int32
	var W, ki, gm, kj, kk, kl, gn, gp, km, kn, cD, cE, gq, gr, gs, gt int32
	var a2, X, gu, gv, ko, Y, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, I, cF, cG, gL, gM, gN, gO, gP, cH, cI, cJ int32
	var cK, cL, cM, gQ, gR, cN, a3, a4, a5, a6, a7, a8, gS, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, gT, gU, au, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var cW, g3, g4, g5, g6, g7, g8, g9, h, i, j, k, l, a9, cX, ba int32
	var bF, cY, cZ, c0, c1, c2, c3, c4, ha, hb, hc, hd, q, av, aw, ax int32
	var ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, he, hf, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, hg, hh, bo, Z, aa, ab, bp, bG, ac int32
	var ad, ae, af, ag, ah, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, di, bq, br, bs, hB, hC, ai, aj int32
	var ak, hD, hE, hF, hG, al, K, hH, hI, bH, hJ, hK, bI, hL, hM, bt int32
	var bJ, kp, kq, kr, bK, hN, hO, bL, hP, hQ, hR, bu int32
	var ks, hS int64
	_, _, _ = hZ, h8, kr
	hT = m.G0
	b = hT - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dj = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hU
	ks = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ks
	if l3 == 0 {
		goto F
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bv < 0 {
		goto e
	}
	if bv == 0 {
		goto F
	}
	dk = l1 + l2<<2
	switch l2 {
	case 0:
		goto a0
	case 1:
		goto G
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bw + 77738
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw + 27185
	hX = m.G10
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_Format(m, hY, bw+122245, b)
	a = m.M
f:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bL == 0 {
		goto k
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hP {
		goto k
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hQ
	if hQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
k:
	hR = m.G1
	Fn4944(m, hR+77687, 638, hR+3579)
	a = m.M
	bu = 0
g:
	m.G0 = b + 96
	return bu
e:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bK == 0 {
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hN {
		goto f
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hO
	if hO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 77738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 27185
	kp = m.G10
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_Format(m, kq, bJ+122245, b+32)
	a = m.M
	goto e
a3:
	bt = am + 2
	goto c
a4:
	bt = am + 3
	goto c
h:
	du = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[20])))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[21])))
	if dv < 1 {
		goto H
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if h7 != 16 {
		goto H
	}
	dw = m.G1
	dx = dv + -1
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[21]))) = dx
	aI = *(*int32)(unsafe.Add(a, uint32(dw+940308+dx<<2)+uint32(_consts[22])))
	hS = 0
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = hS
	*(*int64)(unsafe.Add(a, uint32(aI))) = hS
	h8 = m.Env.PyObject_Init(m, aI, bx)
	a = m.M
	m.Env.PyObject_GC_Track(m, aI)
	a = m.M
	o = aI
a5:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bT
	dD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dD {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dD + 1
a6:
	by = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[25])))
	id = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[26])))
	L = Fn4923(m, ic, b+64, 2, id, 1)
	a = m.M
	if L != 0 {
		goto a7
	}
	bU = o
	bV = 639
I:
	dE = m.G1
	Fn4944(m, dE+77687, bV, dE+3579)
	a = m.M
	al = bU
	K = 0
i:
	hH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hH {
		goto J
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hI
	if hI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
J:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bH == 0 {
		goto l
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hJ {
		goto l
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hK
	if hK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
l:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bI == 0 {
		bu = K
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hL {
		bu = K
		goto g
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hM
	if hM != 0 {
		bu = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	bu = K
	goto g
K:
	dp = (2 - l2) & 3
	if dp == 0 {
		bS = l2
		goto a8
	}
	bQ = l2
	bR = b + 56 + l2<<2
	dq = dp
a9:
	h2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if h2 == 0 {
		bt = bQ
		goto c
	}
	dr = bQ + 1
	ds = dq + -1
	if ds != 0 {
		bQ = dr
		bR = bR + 4
		dq = ds
		goto a9
	}
	bS = dr
a8:
	if uint32(l2+1) < 3 {
		goto h
	}
	am = bS
	an = b + 56 + bS<<2
ba:
	h3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if h3 == 0 {
		bt = am
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if h4 != 0 {
		goto bb
	}
	bt = am + 1
	goto c
a0:
	h0 = m.G1
	h1 = Fn5146(m, l3, dk, b+64, b+56, l2, bv, h0+77738)
	a = m.M
	if h1 < 0 {
		goto e
	}
	goto K
F:
	if l2 != 2 {
		goto a2
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dn + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	do = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < do {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = do + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	goto h
G:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dm {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dm + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	hV = m.G1
	hW = Fn5146(m, l3, dk, b+64, b+56, l2, bv, hV+77738)
	a = m.M
	if hW < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto K
a1:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dl {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dl + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	goto G
bb:
	h5 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if h5 == 0 {
		goto a3
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if h6 == 0 {
		goto a4
	}
	dt = am + 4
	if dt != 2 {
		am = dt
		an = an + 16
		goto ba
	}
	goto h
a7:
	dF = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[24])))
	dG = 0
	ig = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[23])))
	v = Fn4924(m, L, ig)
	a = m.M
	if v == dG {
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ + 1
	if aJ == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	c = Fn4924(m, L, ie)
	a = m.M
	if c == 0 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
	if aK == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	dH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dH {
		goto M
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dI
	if dI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto bg
	}
	cF = 0
	cG = 642
N:
	gL = m.G1
	Fn4944(m, gL+77687, cG, gL+3579)
	a = m.M
	bq = cF
	br = 0
	bs = c
O:
	hB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hB {
		ai = bq
		aj = br
		ak = bs
		goto o
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hC
	if hC != 0 {
		ai = bq
		aj = br
		ak = bs
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ai = bq
	aj = br
	ak = bs
o:
	if ak == 0 {
		goto p
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hD {
		goto p
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hE
	if hE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	if ai == 0 {
		al = o
		K = aj
		goto i
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hF {
		al = o
		K = aj
		goto i
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hG
	if hG != 0 {
		al = o
		K = aj
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	al = o
	K = aj
	goto i
H:
	h9 = *(*int32)(unsafe.Add(a, uint32(bx)+152))
	dy = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, bx, 0)
	a = m.M
	if dy != 0 {
		o = dy
		goto a5
	}
	dz = 638
	dA = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < dB {
		bU = dA
		bV = dz
		goto I
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB + 1
	bU = dC
	bV = dz
	goto I
j:
	if ac == 0 {
		goto q
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hi {
		goto q
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hj
	if hj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	if Z == 0 {
		goto r
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hk {
		goto r
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hl
	if hl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	if af == 0 {
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hm {
		goto s
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hn
	if hn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	if ad == 0 {
		goto t
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ho {
		goto t
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hp
	if hp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	if aa == 0 {
		goto u
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hq {
		goto u
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hr
	if hr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	if ab == 0 {
		goto v
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hs {
		goto v
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ht
	if ht != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if ae == 0 {
		goto w
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hu {
		goto w
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hv
	if hv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	if ag == 0 {
		goto x
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hw {
		goto x
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hx
	if hx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	if ah == 0 {
		goto y
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hy {
		goto y
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hz
	if hz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	hA = m.G1
	Fn4944(m, hA+77687, bG, hA+3579)
	a = m.M
	di = 0
	if v == di {
		ai = bo
		aj = di
		ak = bp
		goto o
	}
	bq = bo
	br = di
	bs = bp
	goto O
z:
	hg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hg {
		bo = bb
		Z = bc
		aa = bd
		ab = be
		bp = bf
		bG = bg
		ac = bi
		ad = bj
		ae = bk
		af = bl
		ag = bm
		ah = bn
		goto j
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hh
	if hh != 0 {
		bo = bb
		Z = bc
		aa = bd
		ab = be
		bp = bf
		bG = bg
		ac = bi
		ad = bj
		ae = bk
		af = bl
		ag = bm
		ah = bn
		goto j
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	bo = bb
	Z = bc
	aa = bd
	ab = be
	bp = bf
	bG = bg
	ac = bi
	ad = bj
	ae = bk
	af = bl
	ag = bm
	ah = bn
	goto j
P:
	if db == 0 {
		bo = c5
		Z = c6
		aa = c7
		ab = c8
		bp = c9
		bG = da
		ac = dc
		ad = dd
		ae = de
		af = df
		ag = dg
		ah = dh
		goto j
	}
	bb = c5
	bc = c6
	bd = c7
	be = c8
	bf = c9
	bg = da
	bh = db
	bi = dc
	bj = dd
	bk = de
	bl = df
	bm = dg
	bn = dh
	goto z
b:
	he = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < he {
		goto Q
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hf
	if hf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	c5 = av
	c6 = aw
	c7 = aH
	c8 = aE
	c9 = ax
	da = ay
	db = az
	dc = aA
	dd = aB
	de = aF
	df = aC
	dg = aG
	dh = aD
	goto P
R:
	ha = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ha {
		goto S
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hb
	if hb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
S:
	if ba == 0 {
		goto A
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hc {
		goto A
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hd
	if hd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
A:
	q = 0
	if c0 == q {
		c5 = cX
		c6 = q
		c7 = q
		c8 = q
		c9 = cY
		da = cZ
		db = c1
		dc = c2
		dd = c3
		de = q
		df = c4
		dg = q
		dh = q
		goto P
	}
	av = cX
	aw = q
	ax = cY
	ay = cZ
	J = c0
	az = c1
	aA = c2
	aB = c3
	aC = c4
	aD = q
	aE = q
	aF = q
	aG = q
	aH = q
	goto b
a:
	a9 = 0
	cX = h
	ba = i
	bF = j
	cY = k
	cZ = l
	c0 = a9
	c1 = a9
	c2 = a9
	c3 = a9
	c4 = a9
	goto R
L:
	g9 = 0
	h = dG
	i = g9
	j = L
	k = g9
	l = 639
	goto a
T:
	g8 = 0
	h = g8
	i = g8
	j = d
	k = c
	l = 642
	goto a
U:
	g7 = 0
	h = g7
	i = g7
	j = d
	k = c
	l = 643
	goto a
V:
	g6 = 0
	h = g6
	i = g6
	j = d
	k = c
	l = 644
	goto a
W:
	g5 = 0
	h = g5
	i = g5
	j = d
	k = c
	l = 645
	goto a
X:
	g4 = 0
	h = g4
	i = g4
	j = d
	k = c
	l = 646
	goto a
Y:
	g3 = 0
	h = g3
	i = g3
	j = d
	k = c
	l = 647
	goto a
B:
	h = cW
	i = 0
	j = r
	k = c
	l = eq
	goto a
Z:
	g2 = 0
	bb = p
	bc = g2
	bd = gV
	be = gW
	bf = c
	bg = eB
	bh = e
	bi = g2
	bj = gX
	bk = gY
	bl = gZ
	bm = g0
	bn = g1
	goto z
aa:
	au = 0
	gV = au
	gW = au
	gX = gU
	gY = au
	gZ = au
	g0 = au
	g1 = au
	goto Z
C:
	gT = 0
	av = p
	aw = cO
	ax = c
	ay = cP
	J = f
	az = e
	aA = cQ
	aB = cR
	aC = cS
	aD = cT
	aE = gT
	aF = cU
	aG = cV
	aH = gT
	goto b
d:
	gS = 0
	cO = a3
	cP = a4
	cQ = a5
	cR = a6
	cS = a7
	cT = a8
	cU = gS
	cV = gS
	goto C
ab:
	cN = 0
	a3 = gR
	a4 = 662
	a5 = cN
	a6 = g
	a7 = cN
	a8 = cN
	goto d
D:
	gQ = 0
	cO = cH
	cP = cI
	cQ = cJ
	cR = cK
	cS = cL
	cT = gQ
	cU = cM
	cV = gQ
	goto C
ac:
	cH = gO
	cI = 662
	cJ = gP
	cK = g
	cL = 0
	cM = s
	goto D
ad:
	gN = 0
	a3 = gM
	a4 = 663
	a5 = F
	a6 = g
	a7 = gN
	a8 = gN
	goto d
bg:
	dJ = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[27])))
	bW = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[28])))
	ii = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, ih, bW, ii)
	a = m.M
	if aL == 0 {
		goto bh
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dK {
		N = aL
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dK + 1
	N = aL
ae:
	dN = 0
	ao = 642
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[29])))
	io = m.Env.PyDict_SetItem(m, d, N, in)
	a = m.M
	if io < dN {
		h = dN
		i = N
		j = d
		k = c
		l = ao
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dO {
		goto af
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dP
	if dP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	dQ = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[27])))
	bX = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[30])))
	iq = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, ip, bX, iq)
	a = m.M
	if aM == 0 {
		goto bi
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dR {
		O = aM
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dR + 1
	O = aM
ag:
	dU = 0
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[31])))
	iw = m.Env.PyDict_SetItem(m, d, O, iv)
	a = m.M
	if iw < dU {
		h = dU
		i = O
		j = d
		k = c
		l = ao
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dV {
		goto ah
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dW
	if dW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ah:
	dX = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[27])))
	bY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[32])))
	iy = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, ix, bY, iy)
	a = m.M
	if aN == 0 {
		goto bj
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dY {
		P = aN
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dY + 1
	P = aN
ai:
	d1 = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[33])))
	iE = m.Env.PyDict_SetItem(m, d, P, iD)
	a = m.M
	if iE < d1 {
		h = d1
		i = P
		j = d
		k = c
		l = ao
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto aj
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	d4 = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[27])))
	bZ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[34])))
	iG = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, iF, bZ, iG)
	a = m.M
	if aO == 0 {
		goto bk
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d5 {
		Q = aO
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d5 + 1
	Q = aO
ak:
	d8 = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[35])))
	iM = m.Env.PyDict_SetItem(m, d, Q, iL)
	a = m.M
	if iM < d8 {
		h = d8
		i = Q
		j = d
		k = c
		l = ao
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d9 {
		goto al
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ea
	if ea != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
al:
	eb = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[27])))
	b0 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[36])))
	iO = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iN, b0, iO)
	a = m.M
	if aP == 0 {
		goto bl
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		R = aP
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ec + 1
	R = aP
am:
	ef = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[37])))
	iU = m.Env.PyDict_SetItem(m, d, R, iT)
	a = m.M
	if iU < ef {
		h = ef
		i = R
		j = d
		k = c
		l = ao
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	ei = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[27])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[38])))
	iW = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iV, b1, iW)
	a = m.M
	if aQ == 0 {
		goto bm
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ej {
		S = aQ
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ej + 1
	S = aQ
ao:
	em = 0
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[39])))
	i2 = m.Env.PyDict_SetItem(m, d, S, i1)
	a = m.M
	if i2 < em {
		h = em
		i = S
		j = d
		k = c
		l = ao
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < en {
		goto ap
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eo
	if eo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto bn
	}
	cF = 0
	cG = 650
	goto N
bh:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto bo
	}
	ij = m.G13
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, dL, ik)
	a = m.M
	if il == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dM = Fn4947(m, bW)
	a = m.M
	if dM == 0 {
		goto T
	}
	N = dM
	goto ae
bi:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto bp
	}
	ir = m.G13
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, dS, is)
	a = m.M
	if it == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	dT = Fn4947(m, bX)
	a = m.M
	if dT == 0 {
		goto U
	}
	O = dT
	goto ag
bj:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bq
	}
	iz = m.G13
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, dZ, iA)
	a = m.M
	if iB == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	d0 = Fn4947(m, bY)
	a = m.M
	if d0 == 0 {
		goto V
	}
	P = d0
	goto ai
bk:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto br
	}
	iH = m.G13
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_GivenExceptionMatches(m, d6, iI)
	a = m.M
	if iJ == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	d7 = Fn4947(m, bZ)
	a = m.M
	if d7 == 0 {
		goto W
	}
	Q = d7
	goto ak
bl:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto bs
	}
	iP = m.G13
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, ed, iQ)
	a = m.M
	if iR == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	ee = Fn4947(m, b0)
	a = m.M
	if ee == 0 {
		goto X
	}
	R = ee
	goto am
bm:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto bt
	}
	iX = m.G13
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_GivenExceptionMatches(m, ek, iY)
	a = m.M
	if iZ == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	el = Fn4947(m, b1)
	a = m.M
	if el == 0 {
		goto Y
	}
	S = el
	goto ao
bn:
	ep = 0
	eq = 650
	er = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[40])))
	i4 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[41])))
	i5 = m.Env.PyDict_SetItem(m, r, i3, i4)
	a = m.M
	if i5 < ep {
		cW = ep
		goto B
	}
	es = 0
	et = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[42])))
	i7 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[43])))
	i8 = m.Env.PyDict_SetItem(m, r, i6, i7)
	a = m.M
	if i8 < es {
		cW = es
		goto B
	}
	eu = 0
	ev = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[44])))
	ja = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[45])))
	jb = m.Env.PyDict_SetItem(m, r, i9, ja)
	a = m.M
	if jb < eu {
		cW = eu
		goto B
	}
	ew = 0
	aR = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[46])))
	jd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[47])))
	je = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[27])))
	jf = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[48])))
	p = Fn4932(m, aR+808224, ew, jc, o, jd, je, jf)
	a = m.M
	if p == 0 {
		h = 0
		i = ew
		j = r
		k = c
		l = eq
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = r
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aS + 1
	if aS == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[49])))
	A = Fn4925(m, jh)
	a = m.M
	if A == 0 {
		goto aq
	}
	ji = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[50])))
	jj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if ey == 0 {
		goto bu
	}
	jk = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, A, ex)
	a = m.M
	e = jk
bv:
	if e != 0 {
		goto bw
	}
	b2 = 0
	b7 = b2
	b8 = 659
	b9 = A
	ca = b2
	cb = b2
ar:
	eS = 0
	cs = b7
	ct = b8
	cu = b9
	cv = ca
	cw = cb
	cx = eS
	cy = eS
as:
	gc = 0
	gd = cs
	ge = ct
	gf = cu
	gg = cv
	gh = cw
	gi = cx
	gj = cy
	gk = gc
	gl = gc
bx:
	cz = 0
	av = p
	aw = gd
	ax = c
	ay = ge
	J = gf
	az = gg
	aA = gh
	aB = cz
	aC = gi
	aD = gj
	aE = cz
	aF = gk
	aG = gl
	aH = cz
	goto b
aq:
	cF = p
	cG = 659
	goto N
bu:
	jl = m.Env.PyObject_GetAttr(m, A, ex)
	a = m.M
	e = jl
	goto bv
by:
	bE = 667
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto bz
	}
	cA = 0
	a3 = cA
	a4 = bE
	a5 = cA
	a6 = t
	a7 = n
	a8 = cA
	goto d
bA:
	eT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[49])))
	D = Fn4925(m, jC)
	a = m.M
	if D == 0 {
		gR = ap
		goto ab
	}
	jD = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[51])))
	jE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eW == 0 {
		goto bB
	}
	jF = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, D, eV)
	a = m.M
	s = jF
bC:
	if s != 0 {
		goto bD
	}
	aq = 0
	av = p
	aw = ap
	ax = c
	ay = 662
	J = f
	az = e
	aA = aq
	aB = g
	aC = aq
	aD = aq
	aE = D
	aF = aq
	aG = aq
	aH = aq
	goto b
bw:
	ez = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ez {
		goto au
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eA
	if eA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	eB = 660
	bz = 0
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[49])))
	B = Fn4925(m, jn)
	a = m.M
	if B == bz {
		gU = bz
		goto aa
	}
	jo = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[52])))
	jp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if eD == 0 {
		goto bE
	}
	jq = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, B, eC)
	a = m.M
	w = jq
bF:
	if w != 0 {
		goto bG
	}
	T = 0
	bb = p
	bc = B
	bd = T
	be = T
	bf = c
	bg = eB
	bh = e
	bi = T
	bj = bz
	bk = T
	bl = T
	bm = T
	bn = T
	goto z
bE:
	jr = m.Env.PyObject_GetAttr(m, B, eC)
	a = m.M
	w = jr
	goto bF
bG:
	eE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eE {
		goto av
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eF
	if eF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	js = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aT = Fn4928(m, v, js)
	a = m.M
	if aT == 0 {
		aU = 0
		gV = aU
		gW = aU
		gX = bz
		gY = aU
		gZ = w
		g0 = aU
		g1 = aU
		goto Z
	}
	jt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ju = m.G27
	if jt == ju {
		goto bH
	}
	b5 = 0
	eK = b + 68
	aV = w
	eL = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	f = Fn4931(m, aV, eK, eL)
	a = m.M
	Fn4894(m, b5)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eM {
		goto aw
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eN
	if eN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aw:
	eO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eO {
		goto ax
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eP
	if eP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ax:
	if f != 0 {
		goto bJ
	}
	gU = 0
	goto aa
bH:
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eG {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eG + 1
bK:
	eH = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eH {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eH + 1
bL:
	eI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eI {
		goto ay
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eJ
	if eJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	b5 = b4
	eK = b + 64
	aV = b3
	eL = 2
	goto bI
bJ:
	b6 = 661
	ap = 0
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[49])))
	C = Fn4925(m, jw)
	a = m.M
	if C == 0 {
		b7 = ap
		b8 = b6
		b9 = f
		ca = e
		cb = 0
		goto ar
	}
	jx = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[53])))
	jy = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if eR == 0 {
		goto bM
	}
	jz = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, C, eQ)
	a = m.M
	g = jz
bN:
	if g != 0 {
		goto bA
	}
	b7 = ap
	b8 = b6
	b9 = f
	ca = e
	cb = C
	goto ar
bM:
	jA = m.Env.PyObject_GetAttr(m, C, eQ)
	a = m.M
	g = jA
	goto bN
bB:
	jG = m.Env.PyObject_GetAttr(m, D, eV)
	a = m.M
	s = jG
	goto bC
bD:
	eX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eX {
		goto az
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eY
	if eY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[49])))
	E = Fn4925(m, jI)
	a = m.M
	if E == 0 {
		gO = ap
		gP = 0
		goto ac
	}
	jJ = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[54])))
	jK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if e0 == 0 {
		goto bO
	}
	jL = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, E, eZ)
	a = m.M
	x = jL
bP:
	if x != 0 {
		goto bQ
	}
	cc = 0
	cO = ap
	cP = 662
	cQ = cc
	cR = g
	cS = cc
	cT = cc
	cU = s
	cV = E
	goto C
bO:
	jM = m.Env.PyObject_GetAttr(m, E, eZ)
	a = m.M
	x = jM
	goto bP
bQ:
	e1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e1 {
		goto aA
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e2
	if e2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aA:
	jN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jO = m.G27
	if jN == jO {
		goto bR
	}
	e7 = b + 68
	aW = x
	cf = 0
	e8 = -2147483648
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cf
	aX = Fn4931(m, aW, e7, e8)
	a = m.M
	Fn4894(m, cf)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aB:
	if aX != 0 {
		goto bT
	}
	fb = 0
	gO = fb
	gP = fb
	goto ac
bR:
	cd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < e3 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = e3 + 1
bU:
	e4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < e4 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = e4 + 1
bV:
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		goto aC
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	e7 = b + 64
	aW = cd
	cf = ce
	e8 = 1
	goto bS
bT:
	jP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jQ = m.G27
	if jP == jQ {
		goto bW
	}
	ci = 0
	fg = b + 68
	fh = -2147483646
	aY = s
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci
	jR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jR
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	F = Fn4931(m, aY, fg, fh)
	a = m.M
	Fn4894(m, ci)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fi {
		goto aD
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fj
	if fj != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aD:
	fk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fk {
		goto aE
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fl
	if fl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aE:
	bA = 0
	if F == bA {
		gR = bA
		goto ab
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[49])))
	G = Fn4925(m, jT)
	a = m.M
	if G == 0 {
		gM = bA
		goto ad
	}
	jU = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[55])))
	jV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if fn == 0 {
		goto bY
	}
	jW = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, G, fm)
	a = m.M
	y = jW
bZ:
	if y != 0 {
		goto b0
	}
	aZ = 0
	av = p
	aw = bA
	ax = c
	ay = 663
	J = f
	az = e
	aA = F
	aB = g
	aC = aZ
	aD = aZ
	aE = aZ
	aF = aZ
	aG = aZ
	aH = G
	goto b
bW:
	cg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fc {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fc + 1
b1:
	fd = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fd {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fd + 1
b2:
	fe = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fe {
		goto aF
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ff
	if ff != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aF:
	ci = ch
	fg = b + 64
	fh = 3
	aY = cg
	goto bX
bY:
	jX = m.Env.PyObject_GetAttr(m, G, fm)
	a = m.M
	y = jX
	goto bZ
b0:
	fo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fo {
		goto aG
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fp
	if fp != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aG:
	jY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jZ = m.G27
	if jY == jZ {
		goto b3
	}
	cl = 0
	a0 = y
	fu = b + 68
	fv = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cl
	j0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j0
	ar = Fn4931(m, a0, fu, fv)
	a = m.M
	Fn4894(m, cl)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fw {
		goto aH
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fx
	if fx != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aH:
	if ar != 0 {
		goto b5
	}
	gM = 0
	goto ad
b3:
	cj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fq {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fq + 1
b6:
	fr = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fr {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fr + 1
b7:
	fs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fs {
		goto aI
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ft
	if ft != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aI:
	cl = ck
	a0 = cj
	fu = b + 64
	fv = 2
	goto b4
b5:
	j1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j2 = m.G27
	if j1 == j2 {
		goto b8
	}
	bB = 0
	as = g
	fC = b + 68
	fD = -2147483648
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	j3 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[56])))
	if U == 0 {
		fN = bB
		fO = F
		fP = as
		fQ = ar
		goto ca
	}
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fE {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fE + 1
cb:
	n = m.Env.PyObject_Vectorcall(m, as, fC, fD, U)
	a = m.M
	Fn4894(m, bB)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fF {
		goto aJ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fG
	if fG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	fH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fH {
		goto aK
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fI
	if fI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aK:
	fJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fJ {
		goto aL
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fK
	if fK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aL:
	fL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fL {
		goto aM
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fM
	if fM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	if n != 0 {
		goto cc
	}
	bC = 0
	fN = bC
	fO = bC
	fP = bC
	fQ = bC
ca:
	cH = fN
	cI = b6
	cJ = fO
	cK = fP
	cL = 0
	cM = fQ
	goto D
b8:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fy {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fy + 1
cd:
	fz = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fz {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fz + 1
ce:
	fA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fA {
		goto aN
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fB
	if fB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	bB = cn
	as = cm
	fC = b + 64
	fD = 1
	goto b9
cc:
	co = 665
	fR = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[49])))
	H = Fn4925(m, j5)
	a = m.M
	if H == 0 {
		fS = 0
		cs = fR
		ct = co
		cu = f
		cv = e
		cw = fS
		cx = n
		cy = fS
		goto as
	}
	j6 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[57])))
	j7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if fU == 0 {
		goto cf
	}
	j8 = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, H, fT)
	a = m.M
	z = j8
cg:
	if z != 0 {
		goto ch
	}
	cp = 0
	gd = fR
	ge = co
	gf = f
	gg = e
	gh = cp
	gi = n
	gj = cp
	gk = H
	gl = cp
	goto bx
cf:
	j9 = m.Env.PyObject_GetAttr(m, H, fT)
	a = m.M
	z = j9
	goto cg
ch:
	fV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fV {
		goto aO
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fW
	if fW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aO:
	ka = *(*int32)(unsafe.Add(a, uint32(z)+4))
	kb = m.G27
	if ka == kb {
		goto ci
	}
	f1 = b + 64 | 4
	at = z
	f2 = -2147483647
	bD = 0
cj:
	kc = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	f3 = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kd
	V = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[59])))
	if V == 0 {
		ga = at
		gb = bD
		goto ck
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f4 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = f4 + 1
cl:
	t = m.Env.PyObject_Vectorcall(m, at, f1, f2, V)
	a = m.M
	Fn4894(m, bD)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f5 {
		goto aP
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f6
	if f6 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	f7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f7 {
		goto aQ
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f8
	if f8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aQ:
	if t != 0 {
		goto by
	}
	f9 = 0
	ga = f9
	gb = f9
ck:
	cs = 0
	ct = co
	cu = f
	cv = e
	cw = ga
	cx = n
	cy = gb
	goto as
ci:
	cq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fX {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fX + 1
cm:
	fY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fY {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fY + 1
cn:
	fZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fZ {
		goto aR
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f0
	if f0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aR:
	f1 = b + 64
	at = cq
	f2 = 2
	bD = cr
	goto cj
bz:
	cB = 0
	a1 = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[60])))
	kf = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[47])))
	kg = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[27])))
	kh = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[61])))
	cC = Fn4932(m, a1+808240, cB, ke, o, kf, kg, kh)
	a = m.M
	if cC == 0 {
		a3 = cB
		a4 = bE
		a5 = u
		a6 = t
		a7 = n
		a8 = 0
		goto d
	}
	W = m.Env.PyList_New(m, int32(1))
	a = m.M
	if W == 0 {
		cH = cB
		cI = bE
		cJ = u
		cK = t
		cL = n
		cM = cC
		goto D
	}
	ki = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(ki))) = cC
	gm = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[62])))
	kl = m.Env.PyDict_SetItem(m, u, kk, W)
	a = m.M
	if kl < gm {
		a3 = gm
		a4 = bE
		a5 = u
		a6 = t
		a7 = n
		a8 = W
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gn {
		goto aS
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gp
	if gp != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	km = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kn = m.G27
	if km == kn {
		goto co
	}
	a2 = 0
	X = e
	gu = b + 64 | 4
	gv = -2147483648
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	ko = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[63])))
	if Y == 0 {
		goto cq
	}
	gw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gw {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gw + 1
cr:
	gx = m.Env.PyObject_Vectorcall(m, X, gu, gv, Y)
	a = m.M
	Fn4894(m, a2)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gy {
		goto aT
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gz
	if gz != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aT:
	gA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gA {
		goto aU
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gB
	if gB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aU:
	gC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gC {
		goto aV
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gD
	if gD != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aV:
	gE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gE {
		goto aW
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gF
	if gF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aW:
	gG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gG {
		goto aX
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gH
	if gH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aX:
	gI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gI {
		goto aY
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gJ
	if gJ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aY:
	if gx == 0 {
		goto aq
	}
	bq = p
	br = gx
	bs = c
	goto O
co:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gq {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gq + 1
cs:
	gr = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gr {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gr + 1
ct:
	gs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gs {
		goto aZ
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gt
	if gt != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aZ:
	a2 = cE
	X = cD
	gu = b + 64
	gv = 1
	goto cp
cq:
	gK = 659
	I = 0
	if a2 == I {
		av = p
		aw = I
		ax = c
		ay = gK
		J = f
		az = X
		aA = u
		aB = t
		aC = n
		aD = I
		aE = I
		aF = I
		aG = I
		aH = I
		goto b
	}
	cX = p
	ba = I
	bF = a2
	cY = c
	cZ = gK
	c0 = f
	c1 = X
	c2 = u
	c3 = t
	c4 = n
	goto R
}
func Fn5362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, iu, b, cp, d6, cq, cr, d7, cs, d8, ct, d9, cu, ea, cv, eb int32
	var iv, iw, ec, bA, ed, aG, ee, ix, ef, iy, eg, aH, iz, cw, iA, cx int32
	var iB, bB, eh, ei, bC, ej, cy, cz, cA, ek, cB, el, cC, em, bD, en int32
	var cD, iC, eo, iD, ep, aI, iE, eq, er, iF, iG, iH, al, F, es, bE int32
	var f, cE, cF, et, iI, eu, ev, am, iJ, cG, iK, ew, ex, ey, ez, eA int32
	var eB, eC, c, eD, eE, eF, eG, p, cH, cI, eH, iL, iM, iN, eI, eJ int32
	var iO, iP, iQ, eK, aJ, iR, iS, iT, iU, d, aK, iV, iW, iX, iY, eL int32
	var eM, eN, J, eO, j, G, eP, eQ, eR, eS, iZ, i0, aL, aM, eT, eU int32
	var eV, eW, i1, i2, eX, cJ, i3, eY, i4, i5, q, eZ, e0, i6, i7, e1 int32
	var bF, e2, cK, e3, e4, e5, e6, e7, K, e8, i8, cL, i9, aN, e9, fa int32
	var ja, jb, jc, fb, r, jd, fc, cM, je, fd, jf, jg, z, jh, fe, ji int32
	var ff, jj, jk, an, fg, aO, fh, fi, jl, jm, cN, cO, fj, fk, fl, fm int32
	var ao, fn, fo, aP, jn, fp, fq, fr, fs, ft, fu, fv, cP, cQ, fw, jo int32
	var cR, jp, aQ, fx, fy, jq, jr, js, fz, A, jt, fA, ju, fB, jv, jw int32
	var B, aR, fC, fD, jx, jy, cS, cT, fE, fF, fG, fH, ap, fI, aS, fJ int32
	var n, fK, fL, fM, fN, jz, jA, jB, fO, fP, fQ, jC, cU, bG, fR, g int32
	var fS, fT, bH, h, fU, jD, cV, jE, aT, fV, fW, jF, jG, jH, fX, C int32
	var jI, jJ, cW, cX, fY, fZ, f0, f1, aq, f2, f3, aU, jK, bI, f4, f5 int32
	var f6, f7, cY, f8, jL, jM, f9, ga, gb, bJ, jN, gc, gd, cZ, l, bK int32
	var ge, bL, bM, e, L, k, jO, jP, gf, jQ, c0, gg, c1, gh, c2, gi int32
	var c3, gj, gk, jR, jS, jT, gl, gm, gn, jU, jV, aV, aW, gp, gq, c4 int32
	var c5, gr, gs, H, N, bN, bO, jW, i, gt, gu, gv, gw, gx, jX, gy int32
	var aX, gz, jY, jZ, O, gA, gB, gC, gD, j0, j1, I, j2, j3, c6, c7 int32
	var gE, gF, gG, gH, gI, ar, bP, gJ, j4, P, gK, bQ, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, Q, j5, j6, s, j7, gU, c8, j8, gV, j9, ka int32
	var D, gW, gX, kb, gY, kc, gZ, kd, ke, as, g0, g1, kf, kg, c9, da int32
	var g2, g3, g4, g5, g6, db, aY, g7, kh, g8, g9, ha, hb, hc, aZ, E int32
	var hd, he, ki, R, hf, kj, S, hg, kk, kl, bR, hh, hi, hj, hk, bS int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, dc, dd int32
	var hz, de, t, u, v, w, x, y, df, dg, dh, di, dj, dk, dl, hA int32
	var dm, dn, do, hB, hC, hD, hE, at, dp, dq, dr, ds, a0, dt, du, dv int32
	var dw, dx, dy, hF, hG, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, hH, hI, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, hJ, hK, bd, be, bf, bg, bh, bi, bj, T, bk int32
	var bl, hL, hM, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, hN, hO int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, hP, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, hQ, hR, aF, ae, af, o, ag int32
	var ah, ai, aj, ak, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int32
	var h4, h5, ce, h6, h7, cf, h8, h9, cg, ia, ib, ch, ic, id, ci, ie int32
	var ig, d5, cj, km, kn, ko, ck, ih, ii, cl, ij, ik, cm, il, im, cn int32
	var in, io, co, ip, iq, ir, bx, by int32
	var is, kp, kq, kr, it int64
	_, _, _, _ = iE, iH, iJ, ko
	bz = 0
	iu = m.G0
	b = iu - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	is = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = is
	cp = m.G1
	kp = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kr
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bz {
		goto T
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cq < 0 {
		goto i
	}
	if cq == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 19307
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI + 27185
	iE = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aX
	}
	eq = aI + 6388
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eq
	if l2 < 3 {
		goto aZ
	}
	er = 5
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	iF = m.G10
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, aI+122245, b)
	a = m.M
e:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cl == 0 {
		goto j
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ij {
		goto j
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ik
	if ik != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
j:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cm == 0 {
		goto k
	}
	il = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < il {
		goto k
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = im
	if im != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
k:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cn == 0 {
		goto l
	}
	in = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < in {
		goto l
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = io
	if io != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
l:
	co = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if co == 0 {
		goto m
	}
	ip = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ip {
		goto m
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iq
	if iq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
m:
	ir = m.G1
	Fn4944(m, ir+19256, 2343, ir+3579)
	a = m.M
	bx = 0
	by = b
f:
	m.G0 = by + 128
	return bx
i:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ck == 0 {
		goto e
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ih {
		goto e
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ii
	if ii != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj + 19307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cj + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cj + 27185
	km = m.G10
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, cj+122245, b+32)
	a = m.M
	goto i
c:
	es = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[67])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[68])))
	if et < 1 {
		goto Z
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if iI != 20 {
		goto Z
	}
	eu = m.G1
	ev = et + -1
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[68]))) = ev
	am = *(*int32)(unsafe.Add(a, uint32(eu+940308+ev<<2)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = 0
	it = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = it
	*(*int64)(unsafe.Add(a, uint32(am))) = it
	iJ = m.Env.PyObject_Init(m, am, bE)
	a = m.M
	m.Env.PyObject_GC_Track(m, am)
	a = m.M
	c = am
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cF
	eD = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = eD + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cE
	eE = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < eE {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = eE + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	eF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eF + 1
a4:
	eG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eG {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eG + 1
a5:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto a6
	}
	cH = 0
	t = c
	u = f
	v = cH
	w = cH
	x = 2357
	y = cH
a:
	df = t
	dg = u
	dh = v
	di = w
	dj = x
	dk = y
	dl = 0
aa:
	hA = 0
	dL = df
	dM = dg
	dN = b
	dO = hA
	dP = hA
	dQ = dh
	dR = di
	dS = dj
	dT = dk
	dU = dl
ab:
	hP = m.G1
	Fn4944(m, hP+19256, dS, hP+3579)
	a = m.M
	dV = dL
	dW = dM
	dX = 0
	dY = dN
	dZ = dO
	d0 = dP
	d1 = dQ
	d2 = dR
	d3 = dT
	d4 = dU
a7:
	if d2 == 0 {
		aF = dV
		ae = dW
		af = dX
		o = dY
		ag = dZ
		ah = d0
		ai = d1
		aj = d3
		ak = d4
		goto o
	}
	b4 = dV
	b5 = dW
	b6 = dX
	b7 = dY
	b8 = dZ
	b9 = d0
	ca = d1
	cb = d2
	cc = d3
	cd = d4
a8:
	hQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hQ {
		aF = b4
		ae = b5
		af = b6
		o = b7
		ag = b8
		ah = b9
		ai = ca
		aj = cc
		ak = cd
		goto o
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hR
	if hR != 0 {
		aF = b4
		ae = b5
		af = b6
		o = b7
		ag = b8
		ah = b9
		ai = ca
		aj = cc
		ak = cd
		goto o
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	aF = b4
	ae = b5
	af = b6
	o = b7
	ag = b8
	ah = b9
	ai = ca
	aj = cc
	ak = cd
o:
	if ai == 0 {
		goto p
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hS {
		goto p
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hT
	if hT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hU {
		goto q
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hV
	if hV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hW {
		goto r
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hX
	if hX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if ah == 0 {
		goto s
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hY {
		goto s
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hZ
	if hZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h0 {
		goto t
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h1
	if h1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	if ae == 0 {
		goto u
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < h2 {
		goto u
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = h3
	if h3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	h4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h4 {
		goto ac
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h5
	if h5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if ce == 0 {
		goto v
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h6 {
		goto v
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h7
	if h7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if cf == 0 {
		goto w
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h8 {
		goto w
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = h9
	if h9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
w:
	cg = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if cg == 0 {
		goto x
	}
	ia = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ia {
		goto x
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ib
	if ib != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
x:
	ch = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if ch == 0 {
		goto y
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ic {
		goto y
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = id
	if id != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
y:
	ci = *(*int32)(unsafe.Add(a, uint32(o)+112))
	if ci == 0 {
		bx = af
		by = o
		goto f
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ie {
		bx = af
		by = o
		goto f
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ig
	if ig != 0 {
		bx = af
		by = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	bx = af
	by = o
	goto f
T:
	switch l2 + -3 {
	case 0:
		cy = bz
		cz = 0
		goto ad
	case 1:
		ei = bz
		goto ae
	case 2:
		goto a9
	default:
		goto aW
	}
U:
	iv = m.G1
	iw = Fn5146(m, l3, l1+l2<<2, b+64, b+96, l2, cq, iv+19307)
	a = m.M
	if iw < 0 {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ec != 0 {
		aG = ec
		goto ba
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ed {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ed + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	aG = bA
ba:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ee != 0 {
		aH = ee
		goto bc
	}
	ix = m.G22
	ef = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < ef {
		goto bd
	}
	iy = m.G22
	*(*int32)(unsafe.Add(a, uint32(iy))) = ef + 1
bd:
	eg = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eg
	aH = eg
bc:
	if 2 < uint32(l2) {
		al = aH
		F = aG
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if iz != 0 {
		goto be
	}
	d5 = l2
	goto n
V:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	eb = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eb {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eb + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	goto U
W:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ea {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ea + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	goto V
X:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < d9 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = d9 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ct
	goto W
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < d8 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = d8 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	goto X
aV:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d7 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d7 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	goto Y
be:
	cw = l2 + 1
	if cw == 3 {
		al = aH
		F = aG
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b+96+cw<<2)))
	if iA == 0 {
		d5 = cw
		goto n
	}
	cx = l2 + 2
	if cx == 3 {
		al = aH
		F = aG
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b+96+cx<<2)))
	if iB == 0 {
		d5 = cx
		goto n
	}
	al = aH
	F = aG
	goto c
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ek {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ek + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	el = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < el {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = el + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	em = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < em {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = em + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cC
	if cz != 0 {
		cD = cz
		goto bn
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	en = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < en {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = en + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	cD = bD
bn:
	if cy != 0 {
		al = cy
		F = cD
		goto c
	}
	iC = m.G22
	eo = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < eo {
		goto bp
	}
	iD = m.G22
	*(*int32)(unsafe.Add(a, uint32(iD))) = eo + 1
bp:
	ep = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep
	al = ep
	F = cD
	goto c
ae:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ej {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ej + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC
	cy = ei
	cz = bC
	goto ad
a9:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eh {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eh + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bB
	ei = bB
	goto ae
aX:
	eq = aI + 6849
	goto aY
aZ:
	er = 3
	goto a0
b:
	dL = U
	dM = ad
	dN = V
	dO = W
	dP = X
	dQ = Y
	dR = Z
	dS = aa
	dT = ab
	dU = ac
	goto ab
z:
	hN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hN {
		U = bm
		V = bn
		W = bo
		X = bp
		Y = br
		Z = bs
		aa = bt
		ab = bu
		ac = bv
		ad = bw
		goto b
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hO
	if hO != 0 {
		U = bm
		V = bn
		W = bo
		X = bp
		Y = br
		Z = bs
		aa = bt
		ab = bu
		ac = bv
		ad = bw
		goto b
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	U = bm
	V = bn
	W = bo
	X = bp
	Y = br
	Z = bs
	aa = bt
	ab = bu
	ac = bv
	ad = bw
	goto b
g:
	if T == 0 {
		goto A
	}
	hL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hL {
		goto A
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hM
	if hM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	if bf == 0 {
		U = c
		V = b
		W = bd
		X = be
		Y = bg
		Z = bh
		aa = bi
		ab = bj
		ac = bk
		ad = bl
		goto b
	}
	bm = c
	bn = b
	bo = bd
	bp = be
	bq = bf
	br = bg
	bs = bh
	bt = bi
	bu = bj
	bv = bk
	bw = bl
	goto z
af:
	hJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hJ {
		bd = bU
		be = bV
		bf = bW
		bg = bX
		bh = bY
		bi = bZ
		bj = b0
		T = b1
		bk = b2
		bl = b3
		goto g
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hK
	if hK != 0 {
		bd = bU
		be = bV
		bf = bW
		bg = bX
		bh = bY
		bi = bZ
		bj = b0
		T = b1
		bk = b2
		bl = b3
		goto g
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	bd = bU
	be = bV
	bf = bW
	bg = bX
	bh = bY
	bi = bZ
	bj = b0
	T = b1
	bk = b2
	bl = b3
	goto g
d:
	if au == 0 {
		bd = av
		be = aw
		bf = ax
		bg = ay
		bh = az
		bi = aA
		bj = aB
		T = aC
		bk = aD
		bl = aE
		goto g
	}
	bT = au
	bU = av
	bV = aw
	bW = ax
	bX = ay
	bY = az
	bZ = aA
	b0 = aB
	b1 = aC
	b2 = aD
	b3 = aE
	goto af
B:
	hH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hH {
		au = a1
		av = a2
		aw = a3
		ax = a4
		ay = a5
		az = a6
		aA = a7
		aB = a8
		aC = ba
		aD = bb
		aE = bc
		goto d
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hI
	if hI != 0 {
		au = a1
		av = a2
		aw = a3
		ax = a4
		ay = a5
		az = a6
		aA = a7
		aB = a8
		aC = ba
		aD = bb
		aE = bc
		goto d
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	au = a1
	av = a2
	aw = a3
	ax = a4
	ay = a5
	az = a6
	aA = a7
	aB = a8
	aC = ba
	aD = bb
	aE = bc
	goto d
ag:
	dK = 0
	if dH == dK {
		au = dz
		av = dA
		aw = dB
		ax = dC
		ay = dD
		az = dE
		aA = dF
		aB = dG
		aC = dK
		aD = dI
		aE = dJ
		goto d
	}
	a1 = dz
	a2 = dA
	a3 = dB
	a4 = dC
	a5 = dD
	a6 = dE
	a7 = dF
	a8 = dG
	a9 = dH
	ba = dK
	bb = dI
	bc = dJ
	goto B
C:
	hF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hF {
		goto ah
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hG
	if hG != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ah:
	dz = dr
	dA = ds
	dB = dq
	dC = 0
	dD = dt
	dE = du
	dF = dv
	dG = dw
	dH = dx
	dI = dy
	dJ = dp
	goto ag
ai:
	at = 0
	dp = f
	dq = at
	dr = at
	ds = at
	a0 = hB
	dt = hC
	du = hD
	dv = hE
	dw = at
	dx = at
	dy = at
	goto C
D:
	hB = dm
	hC = 0
	hD = dn
	hE = do
	goto ai
Z:
	cG = 0
	iK = *(*int32)(unsafe.Add(a, uint32(bE)+152))
	ew = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, bE, cG)
	a = m.M
	if ew != 0 {
		c = ew
		goto a1
	}
	ex = 2343
	ey = m.G5
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	if !(ez <= 1073741823) {
		eA = 0
		t = ey
		u = f
		v = eA
		w = cG
		x = ex
		y = eA
		goto a
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = ez + 1
	eC = 0
	t = eB
	u = f
	v = eC
	w = cG
	x = ex
	y = eC
	goto a
a6:
	cI = 2357
	eH = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[70])))
	iM = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[41])))
	iN = m.Env.PyDict_SetItem(m, p, iL, iM)
	a = m.M
	if !(0 <= iN) {
		dm = p
		dn = 0
		do = cI
		goto D
	}
	eI = 0
	eJ = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[44])))
	iP = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[71])))
	iQ = m.Env.PyDict_SetItem(m, p, iO, iP)
	a = m.M
	if iQ < eI {
		dm = p
		dn = eI
		do = cI
		goto D
	}
	eK = 0
	aJ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[72])))
	iS = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[47])))
	iT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[27])))
	iU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[73])))
	d = Fn4932(m, aJ+809064, eK, iR, c, iS, iT, iU)
	a = m.M
	if d == 0 {
		hB = p
		hC = eK
		hD = 0
		hE = cI
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = p
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + 1
	if aK == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	iV = m.G22
	if f == iV {
		goto aj
	}
	iW = m.G21
	if f == iW {
		goto aj
	}
	iX = m.G5
	if f != iX {
		goto bs
	}
aj:
	iY = m.G22
	eN = base.B2i32(f == iY)
bt:
	if eN != 0 {
		goto bu
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eO {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eO + 1
bv:
	j = Fn5363(m, d, J)
	a = m.M
	if j != 0 {
		goto bw
	}
	G = 0
	a1 = G
	a2 = G
	a3 = G
	a4 = G
	a5 = G
	a6 = d
	a7 = 2380
	a8 = G
	a9 = J
	ba = G
	bb = G
	bc = f
	goto B
bs:
	eL = 0
	eM = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if eL <= eM {
		eN = eM
		goto bt
	}
	t = c
	u = f
	v = eL
	w = d
	x = 2379
	y = 0
	goto a
F:
	t = c
	u = f
	v = K
	w = d
	x = 2384
	y = de
	goto a
bu:
	fw = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[27])))
	cR = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[74])))
	jp = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jo, cR, jp)
	a = m.M
	if aQ == 0 {
		goto bx
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fx {
		A = aQ
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fx + 1
	A = aQ
ak:
	jt = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[75])))
	ju = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if fB == 0 {
		goto by
	}
	jv = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, A, fA)
	a = m.M
	B = jv
bz:
	if B != 0 {
		goto bA
	}
	aR = 0
	bm = c
	bn = b
	bo = aR
	bp = aR
	bq = A
	br = aR
	bs = d
	bt = 2386
	bu = aR
	bv = aR
	bw = f
	goto z
bw:
	eP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eP {
		goto al
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eQ
	if eQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	eR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eR {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eR + 1
bB:
	eS = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aL = 0
	aM = m.Env.PyObject_VectorcallMethod(m, i0, b+64, int32(-2147483646), aL)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eT {
		goto am
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eU
	if eU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if aM == 0 {
		t = c
		u = f
		v = j
		w = d
		x = 2382
		y = aL
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eV {
		goto an
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eW
	if eW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
an:
	i1 = m.G5
	if aM != i1 {
		goto bC
	}
	K = j
G:
	e8 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[27])))
	cL = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[78])))
	i9 = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, i8, cL, i9)
	a = m.M
	if aN == 0 {
		goto bD
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e9 {
		r = aN
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = e9 + 1
	r = aN
ao:
	jd = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[79])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	je = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fd == 0 {
		goto bE
	}
	jf = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, cM, fc)
	a = m.M
	z = jf
bF:
	if z != 0 {
		goto bG
	}
	fg = 0
bH:
	aO = 0
	a1 = aO
	a2 = aO
	a3 = aO
	a4 = 0
	a5 = K
	a6 = d
	a7 = 2384
	a8 = aO
	a9 = r
	ba = fg
	bb = aO
	bc = f
	goto B
bC:
	i2 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[80])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if eY == 0 {
		goto bI
	}
	i4 = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, cJ, eX)
	a = m.M
	q = i4
bJ:
	eZ = 2383
	if q == 0 {
		t = c
		u = f
		v = j
		w = d
		x = eZ
		y = aL
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = e0 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	e1 = 0
	bF = m.Env.PyObject_VectorcallMethod(m, i7, b+64, int32(-2147483646), e1)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e2 {
		goto H
	}
	cK = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		e4 = cK
		goto bL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		goto H
	}
	e4 = e3
bL:
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e5
	if e5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if bF != 0 {
		goto bM
	}
	df = c
	dg = f
	dh = j
	di = d
	dj = eZ
	dk = 0
	dl = e1
	goto aa
bI:
	i5 = m.Env.PyObject_GetAttr(m, cJ, eX)
	a = m.M
	q = i5
	goto bJ
bM:
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e6 {
		K = bF
		goto G
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e7
	if e7 != 0 {
		K = bF
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	K = bF
	goto G
bD:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto bN
	}
	ja = m.G13
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_GivenExceptionMatches(m, fa, jb)
	a = m.M
	if jc == 0 {
		de = aL
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	fb = Fn4947(m, cL)
	a = m.M
	if fb == 0 {
		de = aL
		goto F
	}
	r = fb
	goto ao
bE:
	jg = m.Env.PyObject_GetAttr(m, cM, fc)
	a = m.M
	z = jg
	goto bF
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fh {
		goto ap
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fi
	if fi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	jl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jm = m.G27
	if jl == jm {
		goto bP
	}
	ao = 0
	fn = b + 64 | 4
	fo = -2147483645
	aP = r
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	jn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jn
	fp = Fn4931(m, aP, fn, fo)
	a = m.M
	if ao == 0 {
		goto I
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fq {
		goto I
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fr
	if fr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	fs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fs {
		goto aq
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ft
	if ft != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aq:
	fu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fu {
		goto ar
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fv
	if fv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ar:
	cP = 0
	if fp == cP {
		de = cP
		goto F
	}
	cQ = 0
	b4 = c
	b5 = f
	b6 = fp
	b7 = b
	b8 = cQ
	b9 = cQ
	ca = K
	cb = d
	cc = cP
	cd = cQ
	goto a8
bG:
	jh = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[82])))
	ji = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if ff == 0 {
		goto bR
	}
	jj = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, z, fe)
	a = m.M
	an = jj
bS:
	if an != 0 {
		goto bO
	}
	fg = z
	goto bH
bR:
	jk = m.Env.PyObject_GetAttr(m, z, fe)
	a = m.M
	an = jk
	goto bS
bP:
	cN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fj {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fj + 1
bT:
	fk = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fk {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fk + 1
bU:
	fl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fl {
		goto as
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fm
	if fm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	ao = cO
	fn = b + 64
	fo = 4
	aP = cN
	goto bQ
J:
	hz = 0
	t = c
	u = f
	v = hz
	w = d
	x = 2386
	y = hz
	goto a
bx:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto bV
	}
	jq = m.G13
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, fy, jr)
	a = m.M
	if js == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	fz = Fn4947(m, cR)
	a = m.M
	if fz == 0 {
		goto J
	}
	A = fz
	goto ak
by:
	jw = m.Env.PyObject_GetAttr(m, A, fA)
	a = m.M
	B = jw
	goto bz
bA:
	fC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fC {
		goto at
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fD
	if fD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	jx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jy = m.G27
	if jx == jy {
		goto bW
	}
	ap = 0
	fI = b + 68
	aS = B
	fJ = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	n = Fn4931(m, aS, fI, fJ)
	a = m.M
	if ap == 0 {
		goto K
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fK {
		goto K
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fL
	if fL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	fM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fM {
		goto au
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fN
	if fN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
au:
	if n == 0 {
		goto J
	}
	jz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jA = m.G28
	if jz != jA {
		goto av
	}
	jB = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, n)
	a = m.M
	if jB == 0 {
		goto av
	}
	fO = *(*int32)(unsafe.Add(a, uint32(n)))
	if fO <= 1073741823 {
		goto bY
	}
	g = n
L:
	fS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fS {
		goto aw
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fT
	if fT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	bH = 0
	h = m.Env.PyList_New(m, bH)
	a = m.M
	if h != 0 {
		goto bZ
	}
	t = c
	u = g
	v = bH
	w = d
	x = 2387
	y = 0
	goto a
bW:
	cS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fE {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fE + 1
b0:
	fF = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fF {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fF + 1
b1:
	fG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fG {
		goto ax
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fH
	if fH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	ap = cT
	fI = b + 64
	aS = cS
	fJ = 2
	goto bX
ay:
	if 1073741823 < cU {
		g = bG
		goto L
	}
	fR = cU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fR
	if fR != 0 {
		g = bG
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = bG
	goto L
av:
	fQ = m.Env.PySequence_List(m, n)
	a = m.M
	if fQ != 0 {
		goto b2
	}
	dm = n
	dn = d
	do = 2386
	goto D
bY:
	fP = fO + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = fP
	cU = fP
	bG = n
	goto ay
b2:
	jC = *(*int32)(unsafe.Add(a, uint32(n)))
	cU = jC
	bG = fQ
	goto ay
bZ:
	fU = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[27])))
	cV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[83])))
	jE = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, jD, cV, jE)
	a = m.M
	if aT == 0 {
		goto b3
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fV {
		C = aT
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fV + 1
	C = aT
az:
	jI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jJ = m.G27
	if jI == jJ {
		goto b4
	}
	aq = 0
	f2 = b + 68
	f3 = -2147483646
	aU = C
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	jK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jK
	bI = Fn4931(m, aU, f2, f3)
	a = m.M
	if aq == 0 {
		goto M
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f4 {
		goto M
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f5
	if f5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
M:
	f6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < f6 {
		goto aA
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = f7
	if f7 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aA:
	cY = 0
	if bI == cY {
		dd = cY
		goto N
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jL = m.G28
	if f8 == jL {
		goto b6
	}
	jM = m.G29
	if f8 != jM {
		goto b7
	}
b6:
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ga {
		cZ = f9
		l = g
		bK = f9
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ga + 1
	gb = 0
	cZ = gb
	l = g
	bK = gb
aB:
	ge = b + 68
	bL = cZ
	bM = 0
	e = bI
O:
	L = bL
	k = bM
b8:
	if bK != 0 {
		goto b9
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jP = m.G28
	gf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jO != jP {
		goto ca
	}
	if gf <= L {
		goto h
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(jQ+L<<2)))
	gg = *(*int32)(unsafe.Add(a, uint32(c0)))
	if gg < 1073741824 {
		c2 = c0
		gi = gg
		goto aC
	}
	c3 = c0
aD:
	aZ = L + 1
	E = c3
cb:
	if k == 0 {
		goto P
	}
	hd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hd {
		goto P
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = he
	if he != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	ki = m.G5
	if E == ki {
		L = aZ
		k = E
		goto b8
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hf {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = hf + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	kj = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[84])))
	if S == 0 {
		goto cd
	}
	hg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hg {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hg + 1
ce:
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[85])))
	bR = m.Env.PyObject_VectorcallMethod(m, kl, b+64, int32(-2147483644), S)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hh {
		goto aE
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hi
	if hi != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	hj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hj {
		goto aF
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hk
	if hk != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	if bR != 0 {
		goto cf
	}
	bS = 0
	au = l
	av = bS
	aw = E
	ax = bS
	ay = bS
	az = d
	aA = 2393
	aB = h
	aC = bS
	aD = e
	aE = g
	goto d
N:
	t = c
	u = g
	v = dd
	w = d
	x = 2388
	y = h
	goto a
b3:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto cg
	}
	jF = m.G13
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_GivenExceptionMatches(m, fW, jG)
	a = m.M
	if jH == 0 {
		dd = bH
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	fX = Fn4947(m, cV)
	a = m.M
	if fX == 0 {
		dd = bH
		goto N
	}
	C = fX
	goto az
b4:
	cW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fY {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fY + 1
ch:
	fZ = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fZ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fZ + 1
ci:
	f0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f0 {
		goto aG
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f1
	if f1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aG:
	aq = cX
	f2 = b + 64
	f3 = 3
	aU = cW
	goto b5
aH:
	dc = 0
	bT = hu
	bU = dc
	bV = hv
	bW = dc
	bX = hw
	bY = d
	bZ = hx
	b0 = h
	b1 = dc
	b2 = hy
	b3 = g
	goto af
b7:
	bJ = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if bJ == 0 {
		df = c
		dg = g
		dh = cY
		di = d
		dj = 2390
		dk = h
		dl = bI
		goto aa
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(jN)+112))
	if gc != 0 {
		cZ = -1
		l = bJ
		bK = gc
		goto aB
	}
	gd = 0
	hu = bJ
	hv = gd
	hw = gd
	hx = 2390
	hy = bI
	goto aH
aI:
	dp = g
	dq = ho
	dr = hp
	ds = hq
	a0 = hr
	dt = hs
	du = d
	dv = ht
	dw = h
	dx = 0
	dy = e
	goto C
cd:
	hn = 0
	ho = E
	hp = l
	hq = hn
	hr = R
	hs = hn
	ht = 2393
	goto aI
h:
	gl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gl {
		goto aJ
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gm
	if gm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	gn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gn {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gn + 1
cj:
	jU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jV = m.G27
	if jU == jV {
		goto ck
	}
	H = 0
	N = e
	bN = -2147483647
	bO = ge
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	jW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jW
	i = Fn4931(m, N, bO, bN)
	a = m.M
	if H == 0 {
		goto R
	}
	gt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gt {
		goto R
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gu
	if gu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	gv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gv {
		goto aK
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gw
	if gw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aK:
	if i != 0 {
		goto cl
	}
	gx = 0
	dL = c
	dM = g
	dN = b
	dO = gx
	dP = k
	dQ = gx
	dR = d
	dS = 2400
	dT = h
	dU = e
	goto ab
b9:
	gj = m.T0[bK].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if gj != 0 {
		aZ = L
		E = gj
		goto cb
	}
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto h
	}
	jR = m.G18
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = Fn4968(m, gk, jS)
	a = m.M
	if jT != 0 {
		goto cm
	}
	hu = l
	hv = k
	hw = 0
	hx = 2390
	hy = e
	goto aH
aC:
	*(*int32)(unsafe.Add(a, uint32(c2))) = gi + 1
	c3 = c2
	goto aD
ca:
	if gf <= L {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l+16+L<<2)))
	gh = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gh {
		c3 = c1
		goto aD
	}
	c2 = c1
	gi = gh
	goto aC
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ck:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gp {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gp + 1
cn:
	gq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gq {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gq + 1
co:
	c4 = 2
	c5 = b + 64
	gr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gr {
		H = aW
		N = aV
		bN = c4
		bO = c5
		goto Q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gs
	if gs != 0 {
		H = aW
		N = aV
		bN = c4
		bO = c5
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	H = aW
	N = aV
	bN = c4
	bO = c5
	goto Q
cl:
	jX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jX != 0 {
		goto cp
	}
	Q = 0
S:
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[78])))
	s = Fn4925(m, j6)
	a = m.M
	if s == 0 {
		goto aL
	}
	j7 = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[79])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gV == 0 {
		goto cq
	}
	j9 = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, c8, gU)
	a = m.M
	D = j9
cr:
	gW = 2404
	gX = 0
	if D != 0 {
		goto cs
	}
	ho = k
	hp = gX
	hq = Q
	hr = s
	hs = i
	ht = gW
	goto aI
cp:
	gy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gy {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gy + 1
ct:
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		bm = c
		bn = b
		bo = 0
		bp = k
		bq = i
		br = i
		bs = d
		bt = 2402
		bu = h
		bv = e
		bw = g
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	gz = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	O = m.Env.PyObject_VectorcallMethod(m, jZ, b+64, int32(-2147483645), int32(0))
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gA {
		goto aM
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aM:
	gC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gC {
		goto aN
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gD
	if gD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aN:
	if O == 0 {
		U = c
		V = b
		W = 0
		X = k
		Y = i
		Z = d
		aa = 2402
		ab = h
		ac = e
		ad = g
		goto b
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[88])))
	I = Fn4925(m, j1)
	a = m.M
	if I == 0 {
		U = c
		V = b
		W = O
		X = k
		Y = i
		Z = d
		aa = 2403
		ab = h
		ac = e
		ad = g
		goto b
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j3 = m.G27
	if j2 == j3 {
		goto cu
	}
	gI = -2147483647
	ar = I
	bP = 0
	gJ = ge
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	j4 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[89])))
	if P == 0 {
		gQ = ar
		gR = bP
		goto cw
	}
	gK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gK {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gK + 1
cx:
	bQ = m.Env.PyObject_Vectorcall(m, ar, gJ, gI, P)
	a = m.M
	Fn4894(m, bP)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gL {
		goto aO
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gM
	if gM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	gN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gN {
		goto aP
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gO
	if gO != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aP:
	if bQ != 0 {
		goto cy
	}
	gP = 0
	gQ = gP
	gR = gP
cw:
	dz = 0
	dA = O
	dB = k
	dC = gQ
	dD = i
	dE = d
	dF = 2403
	dG = h
	dH = gR
	dI = e
	dJ = g
	goto ag
cu:
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gE {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gE + 1
cz:
	gF = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gF {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gF + 1
cA:
	gG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gG {
		goto aQ
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gH
	if gH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aQ:
	gI = 2
	ar = c6
	bP = c7
	gJ = b + 64
	goto cv
cy:
	gS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gS {
		Q = O
		goto S
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gT
	if gT != 0 {
		Q = O
		goto S
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	Q = O
	goto S
aL:
	U = c
	V = b
	W = Q
	X = k
	Y = i
	Z = d
	aa = 2404
	ab = h
	ac = e
	ad = g
	goto b
cq:
	ka = m.Env.PyObject_GetAttr(m, c8, gU)
	a = m.M
	D = ka
	goto cr
cs:
	kb = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[82])))
	kc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if gZ == 0 {
		goto cB
	}
	kd = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, D, gY)
	a = m.M
	as = kd
cC:
	if as != 0 {
		goto cD
	}
	dp = g
	dq = k
	dr = gX
	ds = Q
	a0 = s
	dt = i
	du = d
	dv = gW
	dw = h
	dx = D
	dy = e
	goto C
cB:
	ke = m.Env.PyObject_GetAttr(m, D, gY)
	a = m.M
	as = ke
	goto cC
cD:
	g0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g0 {
		goto aR
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g1
	if g1 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aR:
	kf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kg = m.G27
	if kf == kg {
		goto cE
	}
	g6 = -2147483645
	db = 0
	aY = s
	g7 = b + 64 | 4
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = db
	kh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	g8 = Fn4931(m, aY, g7, g6)
	a = m.M
	Fn4894(m, db)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g9 {
		goto aS
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ha
	if ha != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aS:
	hb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hb {
		goto aT
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hc
	if hc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aT:
	if g8 == 0 {
		goto aL
	}
	dV = c
	dW = g
	dX = g8
	dY = b
	dZ = Q
	d0 = k
	d1 = i
	d2 = d
	d3 = h
	d4 = e
	goto a7
cE:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	da = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < g2 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = g2 + 1
cG:
	g3 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < g3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = g3 + 1
cH:
	g4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g4 {
		goto aU
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g5
	if g5 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aU:
	g6 = 4
	db = da
	aY = c9
	g7 = b + 64
	goto cF
cf:
	hl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hl {
		bL = aZ
		bM = E
		e = bR
		goto O
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hm
	if hm != 0 {
		bL = aZ
		bM = E
		e = bR
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bL = aZ
	bM = E
	e = bR
	goto O
}
func Fn5610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dZ, b, bt, d0, ai, bu, aL, bv, aM, bw, d1, d2, aN, bx, aO, by int32
	var aj, d3, d4, d5, d6, d7, bz, aP, aQ, bA, d8, bB, bC, aR, C, D int32
	var d9, ea, eb, ec, bD, h, i, ak, al, x, ed, aS, y, ee, bE, aT int32
	var bF, aU, bG, ef, E, j, k, bH, eg, eh, F, G, bI, bJ, aV, aW int32
	var bK, bL, z, p, am, an, bM, l, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, N, q, aX, bX, H, bY, I, bZ, n, c, b0, ei, aY, ej int32
	var O, b1, b2, ek, el, em, b3, d, en, eo, ep, eq, b4, er, b5, aZ int32
	var b6, a0, a1, b7, b8, a2, b9, es, P, ca, a3, a4, cb, et, cc, a5 int32
	var J, eu, ev, ew, ao, a6, cd, a7, ce, ex, cf, a8, cg, ey, ch, Q int32
	var a9, ez, ap, ci, cj, eA, eB, aq, ck, cl, cm, cn, co, cp, ba, cq int32
	var e, ar, bb, eC, eD, K, cr, cs, bc, as, r, ct, cu, cv, eE, eF int32
	var cw, eG, eH, eI, A, bd, cx, cy, cz, eJ, eK, cA, cB, cC, s, cD int32
	var eL, eM, eN, be, eO, cE, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, R, f, bf, e1, cF, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, at, bg, g, t, cG, fd, fe, ff, bh, fg, cH, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, S, u, au, ft, fu, fv, fw int32
	var cI, av, fx, fy, fz, cJ, bi, bj, bk, cK, T, cL, cM, cN, cO, cP int32
	var cQ, bl, fA, fB, U, cR, cS, aw, V, cT, cU, v, w, bm, bn, bo int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, bp, W, X, Y, Z int32
	var aa, ab, ac, ax, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, o int32
	var bq, fC, dh, di, br, dj, ad, dk, bs, dl, ae, af, dm, dn, do, dp int32
	var ay, dq, dr, ds, dt, du, dv, L, az, aA, fD, fE, aB, dw, dx, dy int32
	var dz, dA, dB, B, dC, aC, dD, dE, dF, dG, dH, dI, aD, dJ, dK, aE int32
	var dL, dM, aF, dN, dO, dP, aG, dQ, dR, aH, dS, dT, ag, aI, fF, fG int32
	var fH, aJ, dU, dV, aK, dW, dX, dY, ah int32
	var fI int64
	_, _, _, _, _, _ = d5, eB, eN, ff, fE, fH
	dZ = m.G0
	b = dZ - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bt = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d0
	fI = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fI
	if l3 == 0 {
		goto T
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto g
	}
	if ai == 0 {
		goto T
	}
	bu = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto U
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 45786
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 27185
	d3 = m.G10
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aj+122245, b+32)
	a = m.M
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aK == 0 {
		goto l
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		goto l
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX
	if dX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
l:
	dY = m.G1
	Fn5488(m, dY+45720, 236, dY+3493)
	a = m.M
	ah = 0
i:
	m.G0 = b + 176
	return ah
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aJ == 0 {
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI + 45786
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI + 27185
	fF = m.G10
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, aI+122245, b+64)
	a = m.M
	goto g
ax:
	ag = C + 2
	goto c
ay:
	ag = C + 3
	goto c
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aS = ed
az:
	y = *(*int32)(unsafe.Add(a, uint32(aS)))
	if y == 0 {
		goto aA
	}
	ee = m.G5
	if y != ee {
		goto aB
	}
aA:
	bE = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bE != 0 {
		aS = bE
		goto az
	}
	aT = 0
	E = aT
	j = aT
	k = aT
aC:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bH + 1
aD:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G27
	if eg == eh {
		goto aE
	}
	z = h
	p = 0
	am = -2147483647
	an = b + 132
m:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	bM = 0
	l = Fn5481(m, z, an, am, bM)
	a = m.M
	if p == bM {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bN {
		goto n
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bO
	if bO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	if l == 0 {
		goto aF
	}
	if j == 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if E == 0 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= N {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	if N == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto r
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dQ {
		goto r
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dR
	if dR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		ah = l
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dS {
		ah = l
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dT
	if dT != 0 {
		ah = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ah = l
	goto i
W:
	bz = (2 - l2) & 3
	if bz == 0 {
		aR = l2
		goto aG
	}
	aP = l2
	aQ = b + 96 + l2<<2
	bA = bz
aH:
	d8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if d8 == 0 {
		ag = aP
		goto c
	}
	bB = aP + 1
	bC = bA + -1
	if bC != 0 {
		aP = bB
		aQ = aQ + 4
		bA = bC
		goto aH
	}
	aR = bB
aG:
	if uint32(l2+1) < 3 {
		goto j
	}
	C = aR
	D = b + 96 + aR<<2
aI:
	d9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d9 == 0 {
		ag = C
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ea != 0 {
		goto aJ
	}
	ag = C + 1
	goto c
au:
	d6 = m.G1
	d7 = Fn5583(m, l3, bu, b+128, b+96, l2, ai, d6+45786)
	a = m.M
	if d7 < 0 {
		goto g
	}
	goto W
T:
	if l2 != 2 {
		goto aw
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bx {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bx + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < by {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = by + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	goto j
U:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bw {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bw + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	d1 = m.G1
	d2 = Fn5583(m, l3, bu, b+128, b+96, l2, ai, d1+45786)
	a = m.M
	if d2 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto W
av:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bv + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	goto U
aJ:
	eb = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if eb == 0 {
		goto ax
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if ec == 0 {
		goto ay
	}
	bD = C + 4
	if bD != 2 {
		C = bD
		D = D + 16
		goto aI
	}
	goto j
aB:
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bF + 1
aO:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bG {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
aP:
	ef = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	E = y
	j = aU
	k = ef
	goto aC
aE:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bI + 1
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	aV = 2
	aW = b + 128
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		z = G
		p = F
		am = aV
		an = aW
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		z = G
		p = F
		am = aV
		an = aW
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	z = G
	p = F
	am = aV
	an = aW
	goto m
aF:
	q = *(*int32)(unsafe.Add(a, uint32(x)+88))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = q
	if q != 0 {
		goto aS
	}
	bX = 0
	n = bX
	c = bX
s:
	b0 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[92])))
	aY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[93])))
	ej = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aY, ej)
	a = m.M
	if O == 0 {
		goto aT
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		d = O
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b1 + 1
	d = O
X:
	if c == d {
		ap = 1
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto u
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ep&64 == 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eq)+84))
	if -1 < b4 {
		goto Y
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if er&64 == 0 {
		goto Y
	}
	b5 = 1
	if c == d {
		P = b5
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aZ == 0 {
		goto aU
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if 1 <= b6 {
		goto aV
	}
	ca = 0
aW:
	ap = ca
t:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if q == 0 {
		goto aa
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eA == n {
		goto aa
	}
	eB = m.Env.PyException_SetTraceback(m, q, n)
	a = m.M
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(x)+88))
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = q
	if aq == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ba
	if ap != 0 {
		goto aX
	}
	B = 240
b:
	dC = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = E
	if aC == 0 {
		goto y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dD {
		goto y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dE
	if dE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	if j == 0 {
		goto z
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dF {
		goto z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto A
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	if dI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aD == 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aE == 0 {
		goto C
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dL {
		goto C
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dM
	if dM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
C:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aF == 0 {
		goto D
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto D
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
D:
	dP = m.G1
	Fn5488(m, dP+45720, B, dP+3493)
	a = m.M
	goto k
aS:
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bY + 1
aY:
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	if I == 0 {
		n = 0
		c = H
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		n = I
		c = H
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bZ + 1
	n = I
	c = H
	goto s
aT:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto ab
	}
	ek = m.G13
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, b2, el)
	a = m.M
	if em != 0 {
		goto aZ
	}
	B = 241
	goto b
ab:
	b3 = Fn5491(m, aY)
	a = m.M
	if b3 != 0 {
		d = b3
		goto X
	}
	B = 241
	goto b
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
u:
	ez = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	ap = ez
	goto t
Y:
	if b4&67108864 == 0 {
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= a3 {
		goto a0
	}
	a9 = 0
ac:
	ap = a9
	goto t
d:
	ca = P
	goto aW
aU:
	a2 = c
a1:
	if a2 == 0 {
		goto a2
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if b9 != d {
		a2 = b9
		goto a1
	}
	P = b5
	goto d
aV:
	a0 = aZ + 16
	a1 = b6 + -1
a3:
	b7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	b8 = base.B2i32(b7 == d)
	if b7 == d {
		P = b8
		goto d
	}
	if a1 != 0 {
		a0 = a0 + 4
		a1 = a1 + -1
		goto a3
	}
	P = b8
	goto d
a2:
	es = m.G15
	P = base.B2i32(d == es)
	goto d
a0:
	a4 = d + 16
	cb = a3
a4:
	et = *(*int32)(unsafe.Add(a, uint32(a4)))
	if c == et {
		goto a5
	}
	cc = cb + -1
	if cc != 0 {
		a4 = a4 + 4
		cb = cc
		goto a4
	}
	a5 = 0
a6:
	J = *(*int32)(unsafe.Add(a, uint32(d+16+a5<<2)))
	eu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+84))
	if -1 < ev {
		goto e
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if ew&64 == 0 {
		goto e
	}
	ao = 1
	if c == J {
		Q = ao
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a6 == 0 {
		goto a7
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if cd < 1 {
		goto e
	}
	a7 = a6 + 16
	ce = cd
a8:
	ex = *(*int32)(unsafe.Add(a, uint32(a7)))
	if ex == J {
		Q = ao
		goto f
	}
	cf = ce + -1
	if cf == 0 {
		goto e
	}
	a7 = a7 + 4
	ce = cf
	goto a8
a5:
	a9 = 1
	goto ac
f:
	a9 = Q
	goto ac
a9:
	Q = 0
	goto f
e:
	ch = a5 + 1
	if ch != a3 {
		a5 = ch
		goto a6
	}
	goto a9
a7:
	a8 = c
ba:
	if a8 == 0 {
		goto bb
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a8)+128))
	if cg != J {
		a8 = cg
		goto ba
	}
	Q = ao
	goto f
bb:
	ey = m.G15
	if J == ey {
		Q = ao
		goto f
	}
	goto e
aX:
	cq = m.G1
	Fn5488(m, cq+45720, 240, cq+3493)
	a = m.M
	Fn5592(m, x, b+168, b+164, b+172)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
	if ar == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 2
ad:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	K = m.Env.PyObject_VectorcallMethod(m, eD, b+128, int32(-2147483647), bb)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto ae
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	bc = 247
	if K == 0 {
		v = bb
		w = bc
		goto a
	}
	as = 0
	r = Fn5578(m, K, as, as)
	a = m.M
	if r == as {
		c4 = K
		c5 = as
		goto af
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ct {
		goto ag
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eE = m.G9
	eF = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[95])))
	if cv == eE {
		goto bc
	}
	eG = m.G33
	if cv != eG {
		goto bd
	}
bc:
	eH = Fn5597(m, r, cw)
	a = m.M
	A = eH
be:
	if A != 0 {
		goto bf
	}
	bd = 0
	cZ = bd
	c0 = r
	c1 = bd
	c2 = bc
	c3 = bd
bg:
	W = 0
	X = cZ
	Y = c0
	Z = c1
	aa = c2
	ab = c3
bh:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	if Y == ax {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	if Z == 0 {
		goto F
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		goto F
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c9
	if c9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	if X == 0 {
		goto G
	}
	da = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < da {
		goto G
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = db
	if db != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	if ab == 0 {
		goto H
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dc {
		goto H
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dd
	if dd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	if W == 0 {
		goto I
	}
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		goto I
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = df
	if df != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	dg = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	o = *(*int32)(unsafe.Add(a, uint32(dg)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(dg))) = bq
	if o == bq {
		goto bi
	}
	fC = m.G5
	if o != fC {
		goto bj
	}
bi:
	if o == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	dl = 0
	ae = dl
	af = dl
	dm = bq
bk:
	Fn5592(m, ac, b+124, b+120, b+116)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto ah
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	dp = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dm
	if ay == 0 {
		goto K
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto K
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dr
	if dr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	if af == 0 {
		goto L
	}
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ds {
		goto L
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dt
	if dt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	if ae == 0 {
		goto M
	}
	du = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < du {
		goto M
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv
	if dv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aA == 0 {
		goto ai
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if fD == L {
		goto ai
	}
	fE = m.Env.PyException_SetTraceback(m, aA, L)
	a = m.M
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = aA
	if aB == 0 {
		goto N
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto N
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
N:
	if az == 0 {
		goto O
	}
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		goto O
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	if L == 0 {
		B = aa
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dA {
		B = aa
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dB
	if dB != 0 {
		B = aa
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = aa
	goto b
af:
	bp = 0
	W = c4
	X = bp
	Y = bp
	Z = c5
	aa = bc
	ab = bp
	goto bh
aj:
	cZ = cV
	c0 = 0
	c1 = cW
	c2 = cX
	c3 = cY
	goto bg
P:
	cV = bm
	cW = bn
	cX = bo
	cY = 0
	goto aj
a:
	bm = 0
	bn = v
	bo = w
	goto P
bd:
	eI = m.Env.PyObject_GetItem(m, r, cw)
	a = m.M
	A = eI
	goto be
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cx {
		goto ak
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	if cy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	cz = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[95])))
	cA = m.Env.PySequence_Contains(m, A, eK)
	a = m.M
	if cA < cz {
		c4 = A
		c5 = cz
		goto af
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		goto al
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cC
	if cC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	if cA != 1 {
		goto bl
	}
	s = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if s != 0 {
		goto bm
	}
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cD + 7324
	eL = m.G11
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, cD+61685, b)
	a = m.M
bn:
	v = 0
	w = 249
	goto a
Q:
	t = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if t != 0 {
		goto bo
	}
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cG + 61361
	fd = m.G11
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, cG+61685, b+16)
	a = m.M
	bm = g
	bn = f
	bo = 249
	goto P
bl:
	bg = 0
	Fn5525(m, e, bg, bg)
	a = m.M
	v = bg
	w = 251
	goto a
am:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = m.G26
	if bf != e1 {
		goto bp
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		g = i
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cF + 1
	g = i
	goto Q
bm:
	be = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eO = m.G26
	if be != eO {
		goto bq
	}
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		f = s
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cE + 1
	eP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	R = eP
R:
	if R != 0 {
		f = R
		goto am
	}
	goto bn
bq:
	eQ = m.G24
	if be == eQ {
		eR = m.G24
		eS = *(*int32)(unsafe.Add(a, uint32(eR)+44))
		eT = m.T0[eS].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		R = eT
		goto R
	}
	eU = m.G25
	if be == eU {
		eV = m.G25
		eW = *(*int32)(unsafe.Add(a, uint32(eV)+44))
		eX = m.T0[eW].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		R = eX
		goto R
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[96])))
	e0 = m.Env.PyObject_Format(m, s, eZ)
	a = m.M
	R = e0
	goto R
bp:
	e2 = m.G24
	if bf != e2 {
		goto br
	}
	e3 = m.G24
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+44))
	e5 = m.T0[e4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	at = e5
an:
	if at != 0 {
		g = at
		goto Q
	}
	v = f
	w = 249
	goto a
br:
	e6 = m.G25
	if bf == e6 {
		e7 = m.G25
		e8 = *(*int32)(unsafe.Add(a, uint32(e7)+44))
		e9 = m.T0[e8].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		at = e9
		goto an
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[96])))
	fc = m.Env.PyObject_Format(m, i, fb)
	a = m.M
	at = fc
	goto an
bo:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fg = m.G26
	if bh != fg {
		goto bs
	}
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cH {
		u = t
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cH + 1
	fh = *(*int32)(unsafe.Add(a, uint32(al)+20))
	S = fh
S:
	if S != 0 {
		u = S
		goto ao
	}
	bm = g
	bn = f
	bo = 249
	goto P
ao:
	au = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	cI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	av = 7
	fx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = 25
	bj = 31
	bk = 2
	cK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	T = Fn5606(m, b+128, av, fx+fy+fz+70, cJ<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(cJ)>>(uint(bk)%32))&av|(cI<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(cI)>>(uint(bk)%32))&av)|(cK<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(cK)>>(uint(bk)%32))&av))
	a = m.M
	if T != 0 {
		goto bt
	}
	cV = g
	cW = f
	cX = 249
	cY = u
	goto aj
bs:
	fi = m.G24
	if bh == fi {
		fj = m.G24
		fk = *(*int32)(unsafe.Add(a, uint32(fj)+44))
		fl = m.T0[fk].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		S = fl
		goto S
	}
	fm = m.G25
	if bh == fm {
		fn = m.G25
		fo = *(*int32)(unsafe.Add(a, uint32(fn)+44))
		fp = m.T0[fo].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		S = fp
		goto S
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[96])))
	fs = m.Env.PyObject_Format(m, t, fr)
	a = m.M
	S = fs
	goto S
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto ap
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto aq
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	cP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cP {
		goto ar
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cQ
	if cQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	fA = m.G10
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	U = Fn5481(m, fB, b+112, -2147483647, bl)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cR {
		goto as
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cS
	if cS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	aw = 248
	if U == 0 {
		v = bl
		w = aw
		goto a
	}
	V = 0
	Fn5525(m, U, V, V)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cT {
		v = V
		w = aw
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	if cU != 0 {
		v = V
		w = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	v = V
	w = aw
	goto a
bj:
	br = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dj {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dj + 1
bu:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ad != 0 {
		goto bv
	}
	bs = 0
at:
	ae = bs
	af = br
	dm = o
	goto bk
bv:
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		bs = ad
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dk + 1
	bs = ad
	goto at
}
func Fn7713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i6, c, bO, dX, i7, i8, i9, dY, dZ, i, d0, d1, d2, E, bP, cD int32
	var ja, jb, n, d3, cE, d4, d5, d6, jc, d7, jd, d8, je, jf, x, d9 int32
	var ea, eb, jg, jh, bo, bQ, ec, cF, ed, ee, ef, eg, eh, ei, ji, cG int32
	var jj, bp, ej, ek, jk, jl, jm, el, I, jn, jo, jp, em, en, al, bR int32
	var cH, cI, eo, ep, jq, bq, eq, aO, f, b, y, o, br, s, aP, F int32
	var ag, am, jr, js, jt, cJ, j, er, es, et, ju, eu, jv, ev, jw, jx int32
	var z, ew, ex, ey, jy, jz, k, ez, cK, eA, eB, eC, eD, eE, eF, an int32
	var jA, cL, ao, jB, eG, cM, eH, cN, eI, jC, ap, t, r, eJ, eK, jD int32
	var jE, d, eL, eM, eN, eO, jF, jG, eP, jH, jI, e, eQ, eR, eS, jJ int32
	var jK, jL, jM, jN, cO, eT, jO, jP, jQ, jR, jS, jT, jU, jV, eU, eV int32
	var jW, eW, J, jX, jY, jZ, j0, j1, eX, j2, j3, j4, j5, j6, j7, j8 int32
	var j9, ka, kb, kc, kd, eY, eZ, ke, e0, kf, e1, kg, cP, kh, bs, e2 int32
	var e3, ki, kj, kk, e4, kl, km, kn, ko, u, e5, kp, cQ, kq, bt, e6 int32
	var e7, kr, ks, kt, e8, aQ, ku, kv, cR, cS, e9, fa, fb, fc, bu, fd int32
	var fe, aR, kw, kx, ff, bS, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, cT, fu, fv, aS, fw, fx, l, g, h, bv, ky, aq int32
	var ah, kz, fy, kA, kB, kC, kD, kE, cU, fz, cV, fA, kF, fB, cW, fC int32
	var kG, kH, cX, kI, bT, fD, bU, fE, fF, fG, bV, fH, fI, fJ, fK, fL int32
	var fM, fN, bW, fO, fP, fQ, fR, fS, fT, fU, cY, fV, fW, bw, bx, K int32
	var L, bX, fX, fY, kJ, fZ, kK, f0, kL, kM, v, f1, f2, f3, kN, kO int32
	var f4, f5, bY, kP, f6, A, cZ, f7, f8, N, kQ, kR, f9, aT, kS, c0 int32
	var ga, c1, gb, c2, gc, kT, c3, c4, gd, ge, kU, kV, kW, gf, gg, kX int32
	var kY, ar, gh, gi, gj, kZ, bZ, k0, by, gk, gl, k1, k2, k3, k4, k5 int32
	var k6, gm, gn, gp, k7, k8, k9, la, lb, as, gq, gr, gs, gt, lc, ld int32
	var B, O, c5, G, C, ai, p, P, Q, R, S, gu, b0, gv, gw, gx int32
	var le, c6, lf, bz, gy, gz, lg, lh, li, gA, H, at, lj, gB, lk, gC int32
	var c7, c8, ll, lm, gD, ln, lo, lp, lq, gE, w, gF, gG, gH, gI, gJ int32
	var gK, lr, aU, ls, c9, lt, gL, lu, da, lv, lw, lx, ly, lz, lA, lB int32
	var lC, bA, lD, gM, gN, lE, lF, lG, lH, gO, gP, lI, gQ, D, au, db int32
	var gR, gS, lJ, gT, lK, gU, lL, lM, gV, gW, gX, gY, gZ, g0, dc, b1 int32
	var b2, g1, g2, bB, bC, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, dd, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, ht, hu int32
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, aV, aJ, hJ, hK, lN int32
	var lO, hL, lP, de, lQ, bD, hM, hN, lR, lS, lT, hO, bE, hP, hQ, q int32
	var hR, lU, df, lV, bF, hS, hT, hU, lW, lX, lY, dg, lZ, dh, bG, hV int32
	var l3, hW, l4, hX, l5, l6, hY, hZ, h0, l7, h1, aj, ak, l8, l9, di int32
	var h2, ma, b3, dj, h3, mb, b4, h4, h5, h6, h7, mc, aK, h8, h9, ia int32
	var aW, ib, aX, md, me, mf, aL, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, aY, ci, cj, ic, id, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, ie, ig, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, bH, a7, a8, a9, ba, bb, ih, bc, bd, be, bI, ii, ij, ik, il int32
	var im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var dz, iC, iD, iE, iF, iG, iH, mg, dA, dB, dC, dD, dE, dF, dG, cz int32
	var dH, dI, dJ, dK, dL, dM, cA, iI, dN, dO, bf, dP, dQ, dR, bg, dS int32
	var dT, dU, dV, dW, bh, iJ, iK, iL, iM, iN, iO, cB, cC, iP, bJ, bK int32
	var bL, bM, bN, bi, bj, bk, bl, bm, bn, iQ, iR, iS, iT, iU, iV, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, aM, aN int32
	_, _, _ = ka, k6, lb
	i6 = m.G0
	c = i6 - 48
	m.G0 = c
	if l2 == 0 {
		goto Z
	}
	bO = 0
	dX = m.Env.PyDict_Size(m, l2)
	a = m.M
	if dX < bO {
		aM = c
		aN = bO
		goto c
	}
	if dX == 0 {
		goto Z
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+87)))
	if i8&4 != 0 {
		goto a6
	}
	i9 = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if i9 == 0 {
		aM = c
		aN = bO
		goto c
	}
a6:
	dY = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if dY == 0 {
		aM = c
		aN = bO
		goto c
	}
	i = dY
a7:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d0 + 1
a8:
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d1
	d2 = 0
	switch d1 + 1 {
	case 0:
		cB = 761
		cC = d2
		goto p
	default:
	case 2:
		goto a9
	}
	bR = m.Env.PyDict_New(m)
	a = m.M
	if bR != 0 {
		goto ba
	}
	cB = 776
	cC = 0
p:
	iP = m.G1
	Fn7562(m, iP+18792, cB, iP+2283)
	a = m.M
	bJ = 0
	bK = l1
	bL = c
	bM = d2
	bN = i
	bi = cC
	bj = bJ
	bk = bJ
	bl = bJ
	bm = bJ
	bn = bJ
aa:
	if bi == 0 {
		goto q
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iQ {
		goto q
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iR
	if iR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
q:
	if bj == 0 {
		goto r
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iS {
		goto r
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iT
	if iT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
r:
	if bk == 0 {
		goto s
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iU {
		goto s
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iV
	if iV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
s:
	if bl == 0 {
		goto t
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iW {
		goto t
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iX
	if iX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
t:
	if bm == 0 {
		goto u
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iY {
		goto u
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iZ
	if iZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
u:
	if bn == 0 {
		goto v
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < i0 {
		goto v
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = i1
	if i1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
v:
	i2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < i2 {
		goto ab
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = i3
	if i3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ab:
	i4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < i4 {
		aM = bL
		aN = bM
		goto c
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = i5
	if i5 != 0 {
		aM = bL
		aN = bM
		goto c
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	aM = bL
	aN = bM
c:
	m.G0 = aM + 48
	return aN
Z:
	dZ = m.Env.PyDict_New(m)
	a = m.M
	if dZ != 0 {
		i = dZ
		goto a7
	}
	aM = c
	aN = 0
	goto c
w:
	if bh == 0 {
		goto x
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iJ {
		goto x
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iK
	if iK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
x:
	if bf == 0 {
		goto y
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iL {
		goto y
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iM
	if iM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
y:
	if bg == 0 {
		goto z
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iN {
		goto z
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iO
	if iO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
z:
	bK = dN
	bL = dO
	bM = dR
	bN = dP
	bi = dQ
	bj = dS
	bk = dT
	bl = dU
	bm = dV
	bn = dW
	goto aa
A:
	if 1073741823 < cA {
		goto ac
	}
	iI = cA + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iI
	if iI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ac:
	dN = dA
	dO = dC
	bf = dE
	dP = dF
	dQ = dG
	dR = dD
	bg = dH
	dS = dI
	dT = dJ
	dU = dM
	dV = dL
	dW = dK
	bh = dB
	goto w
ad:
	mg = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = iw
	dB = ix
	dC = iy
	dD = 0
	dE = iz
	dF = iA
	dG = iB
	cz = dz
	dH = iC
	dI = iD
	dJ = iE
	dK = iF
	dL = iG
	dM = iH
	cA = mg
	goto A
ae:
	iu = m.G1
	Fn7562(m, iu+18792, il, iu+2283)
	a = m.M
	iv = 0
	iw = ii
	ix = ij
	iy = ik
	iz = iv
	iA = im
	iB = in
	dz = io
	iC = iv
	iD = ip
	iE = iq
	iF = ir
	iG = is
	iH = it
	goto ad
d:
	bI = 0
	ii = l1
	ij = bc
	ik = c
	il = bd
	im = i
	in = be
	io = n
	ip = bI
	iq = bI
	ir = bI
	is = bI
	it = bI
	goto ae
af:
	bc = 0
	bd = 766
	be = bo
	goto d
ag:
	bc = aJ
	bd = 768
	be = bo
	goto d
f:
	ih = m.G1
	Fn7562(m, ih+18792, bH, ih+2283)
	a = m.M
	if a5 == 0 {
		goto bb
	}
	iw = aZ
	ix = a0
	iy = a1
	iz = a2
	iA = a3
	iB = a4
	dz = a5
	iC = a6
	iD = a7
	iE = a8
	iF = bb
	iG = ba
	iH = a9
	goto ad
ah:
	ie = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ie {
		aZ = ck
		a0 = cl
		a1 = cm
		a2 = cn
		a3 = co
		a4 = cp
		a5 = cq
		a6 = cr
		bH = cs
		a7 = ct
		a8 = cu
		a9 = cv
		ba = cw
		bb = cx
		goto f
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ig
	if ig != 0 {
		aZ = ck
		a0 = cl
		a1 = cm
		a2 = cn
		a3 = co
		a4 = cp
		a5 = cq
		a6 = cr
		bH = cs
		a7 = ct
		a8 = cu
		a9 = cv
		ba = cw
		bb = cx
		goto f
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	aZ = ck
	a0 = cl
	a1 = cm
	a2 = cn
	a3 = co
	a4 = cp
	a5 = cq
	a6 = cr
	bH = cs
	a7 = ct
	a8 = cu
	a9 = cv
	ba = cw
	bb = cx
	goto f
ai:
	if dy == 0 {
		aZ = dk
		a0 = dl
		a1 = dm
		a2 = dn
		a3 = do
		a4 = dp
		a5 = dq
		a6 = dr
		bH = ds
		a7 = dt
		a8 = du
		a9 = dv
		ba = dw
		bb = dx
		goto f
	}
	ck = dk
	cl = dl
	cm = dm
	cn = dn
	co = do
	cp = dp
	cq = dq
	cr = dr
	cs = ds
	ct = dt
	cu = du
	cv = dv
	cw = dw
	cx = dx
	cy = dy
	goto ah
k:
	ic = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ic {
		goto aj
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = id
	if id != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aj:
	dk = b5
	dl = ci
	dm = b6
	dn = b7
	do = b8
	dp = b9
	dq = ca
	dr = cb
	ds = cc
	dt = cd
	du = ce
	dv = cf
	dw = cg
	dx = ch
	dy = cj
	goto ai
ak:
	hJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hJ {
		goto al
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hK
	if hK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[101])))
	if aJ == lO {
		goto bc
	}
	q = aJ
B:
	hR = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[102])))
	df = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[103])))
	lV = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, lU, df, lV)
	a = m.M
	if bF == 0 {
		goto bd
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hS < 1073741824 {
		goto be
	}
	if q != bF {
		goto C
	}
D:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h0
	l7 = m.Env.PyDict_Size(m, i)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h1 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = h1 + 1
bf:
	aj = 0
	ak = h0
bg:
	l8 = m.Env.PyDict_Size(m, i)
	a = m.M
	if l7 != l8 {
		goto bh
	}
	l9 = m.Env.PyDict_Next(m, i, c+40, c+28, c+44)
	a = m.M
	if l9 == 0 {
		goto bi
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h2 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < h2 {
		b3 = di
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = h2 + 1
	ma = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b3 = ma
bj:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	h3 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < h3 {
		b4 = dj
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = h3 + 1
	mb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b4 = mb
bk:
	if aj == 0 {
		goto E
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h4 {
		goto E
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = h5
	if h5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	if ak == 0 {
		goto F
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h6 {
		goto F
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h7
	if h7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	mc = m.Env.PyObject_SetAttr(m, n, b3, b4)
	a = m.M
	if mc != -1 {
		aj = b3
		ak = b4
		goto bg
	}
	aK = 0
	b5 = l1
	b6 = c
	b7 = b3
	b8 = i
	b9 = aK
	ca = n
	cb = b4
	cc = 773
	cd = aK
	ce = aK
	cf = aK
	cg = aK
	ch = aK
	aY = i
	ci = q
	cj = aK
	goto k
b:
	aV = 0
	if ae != 0 {
		b5 = T
		b6 = U
		b7 = aV
		b8 = V
		b9 = W
		ca = X
		cb = aV
		cc = Y
		cd = Z
		ce = aa
		cf = ab
		cg = ac
		ch = ad
		aY = ae
		ci = aV
		cj = af
		goto k
	}
	dk = T
	dl = aV
	dm = U
	dn = aV
	do = V
	dp = W
	dq = X
	dr = aV
	ds = Y
	dt = Z
	du = aa
	dv = ab
	dw = ac
	dx = ad
	dy = af
	goto ai
am:
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
	T = hv
	U = hw
	V = hy
	W = hz
	X = hA
	Y = hB
	Z = hC
	aa = hD
	ab = hE
	ac = hF
	ad = hG
	ae = hH
	af = hI
	goto b
g:
	ht = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ht {
		T = av
		U = aw
		V = ay
		W = az
		X = aA
		Y = aB
		Z = aC
		aa = aD
		ab = aE
		ac = aF
		ad = aG
		ae = aH
		af = aI
		goto b
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hu
	if hu != 0 {
		T = av
		U = aw
		V = ay
		W = az
		X = aA
		Y = aB
		Z = aC
		aa = aD
		ab = aE
		ac = aF
		ad = aG
		ae = aH
		af = aI
		goto b
	}
	hv = av
	hw = aw
	hx = ax
	hy = ay
	hz = az
	hA = aA
	hB = aB
	hC = aC
	hD = aD
	hE = aE
	hF = aF
	hG = aG
	hH = aH
	hI = aI
	goto am
an:
	av = hg
	aw = hh
	ax = hi
	ay = hj
	az = hk
	aA = hl
	aB = hm
	aC = hn
	aD = ho
	aE = hp
	aF = hq
	aG = hr
	aH = hs
	aI = 0
	goto g
a9:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bP + 1
	if bP == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bP + 2
ao:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cD
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	n = m.Env.PyObject_VectorcallMethod(m, jb, c+28, int32(-2147483647), cD)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d3 {
		goto G
	}
	cE = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		d5 = cE
		goto bl
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d4 {
		goto G
	}
	d5 = d4
bl:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d6
	if d6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if n == 0 {
		cB = 763
		cC = cD
		goto p
	}
	jc = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[105])))
	jd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if d8 == 0 {
		goto bm
	}
	je = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, n, d7)
	a = m.M
	x = je
bn:
	d9 = 764
	if x != 0 {
		goto bo
	}
	ea = 0
	bc = ea
	bd = d9
	be = ea
	goto d
bm:
	jf = m.Env.PyObject_GetAttr(m, n, d7)
	a = m.M
	x = jf
	goto bn
bo:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eb + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	bo = 0
	bQ = m.Env.PyObject_VectorcallMethod(m, jh, c+28, int32(-2147483646), bo)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ec {
		goto H
	}
	cF = ec + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		ee = cF
		goto bq
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ed {
		goto H
	}
	ee = ed
bq:
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if bQ == 0 {
		bc = 0
		bd = d9
		be = bo
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eg {
		goto ap
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eh
	if eh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ap:
	ei = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[102])))
	cG = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[103])))
	jj = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cG, jj)
	a = m.M
	if bp == 0 {
		goto br
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ej {
		I = bp
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ej + 1
	I = bp
aq:
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[107])))
	jp = m.Env.PyDict_Pop(m, i, jo, c+28)
	a = m.M
	if jp != 0 {
		goto bs
	}
	em = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < em {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = em + 1
bt:
	aJ = I
	goto ak
br:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto bu
	}
	jk = m.G13
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, ek, jl)
	a = m.M
	if jm == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	el = Fn7565(m, cG)
	a = m.M
	if el == 0 {
		goto af
	}
	I = el
	goto aq
bs:
	en = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if en != 0 {
		aJ = en
		goto ak
	}
	al = 0
	hg = l1
	hh = c
	hi = I
	hj = i
	hk = al
	hl = n
	hm = 766
	hn = al
	ho = al
	hp = al
	hq = al
	hr = al
	hs = al
	goto an
ba:
	cH = m.Env.PyDict_New(m)
	a = m.M
	if cH == 0 {
		cB = 777
		cC = bR
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cI {
		ep = cI
		goto bv
	}
	eo = cI + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = eo
	ep = eo
bv:
	jq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= jq {
		goto bw
	}
	bq = 0
	B = l1
	O = c
	c5 = ep
	G = i
	C = bR
	ai = bq
	p = cH
	P = bq
	Q = bq
	R = bq
	S = bq
bx:
	if 1073741823 < c5 {
		goto ar
	}
	gu = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gu
	if gu != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	b0 = Fn7694(m, C, G)
	a = m.M
	if b0 != 0 {
		goto by
	}
	g1 = 813
bz:
	g2 = 0
	aZ = B
	a0 = 0
	a1 = O
	a2 = g2
	a3 = G
	a4 = C
	a5 = ai
	a6 = g2
	bH = g1
	a7 = p
	a8 = P
	a9 = S
	ba = R
	bb = Q
	goto f
as:
	dd = 0
	b5 = g3
	b6 = g4
	b7 = dd
	b8 = g5
	b9 = g6
	ca = g7
	cb = dd
	cc = g8
	cd = g9
	ce = ha
	cf = hb
	cg = hc
	ch = hd
	aY = he
	ci = dd
	cj = hf
	goto k
at:
	g3 = f
	g4 = b
	g5 = y
	g6 = o
	g7 = j
	g8 = 779
	g9 = s
	ha = aP
	hb = am
	hc = ag
	hd = F
	he = f
	hf = ew
	goto as
h:
	av = f
	aw = b
	ax = A
	ay = y
	az = o
	aA = j
	aB = bB
	aC = s
	aD = k
	aE = L
	aF = K
	aG = ar
	aH = f
	aI = bC
	goto g
bw:
	eq = c + 32
	aO = 0
	f = l1
	b = c
	y = i
	o = bR
	br = aO
	s = cH
	aP = aO
	F = aO
	ag = aO
	am = aO
	jr = eq
	js = l1 + 16
	jt = eq
	cJ = aO
bA:
	j = *(*int32)(unsafe.Add(a, uint32(js+cJ<<2)))
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < er {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = er + 1
bB:
	if br == 0 {
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < es {
		goto I
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = et
	if et != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
I:
	ju = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[105])))
	jv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if ev == 0 {
		goto bC
	}
	jw = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, j, eu)
	a = m.M
	z = jw
bD:
	ew = 0
	if z == ew {
		goto at
	}
	ex = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ex {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ex + 1
bE:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ey
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	k = m.Env.PyObject_VectorcallMethod(m, jz, b+28, int32(-2147483647), ey)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ez {
		goto J
	}
	cK = ez + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		eB = cK
		goto bF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA
bF:
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eC
	if eC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if k == 0 {
		goto at
	}
	if aP == 0 {
		goto K
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eD {
		goto K
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eE
	if eE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	eF = cJ + 1
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cL = jA
bG:
	ao = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ao == 0 {
		goto bH
	}
	jB = m.G5
	if ao != jB {
		goto bI
	}
bH:
	eG = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if eG != 0 {
		cL = eG
		goto bG
	}
	cM = 0
	ap = cM
	t = cM
	r = cM
bJ:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eJ + 1
bK:
	eK = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	d = m.Env.PyObject_VectorcallMethod(m, jE, b+28, int32(-2147483646), int32(0))
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eL {
		goto au
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eM
	if eM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	if d != 0 {
		goto bL
	}
	l = 782
	g = am
	h = ag
a:
	bv = *(*int32)(unsafe.Add(a, uint32(an)+88))
	ky = m.G39
	if bv == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ky)))
	if aq != ah {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = 0
	bU = bv
bN:
	fE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fE {
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fF
	if fF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
L:
	fG = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = ap
	if bV == 0 {
		goto M
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fH {
		goto M
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fI
	if fI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
M:
	if r == 0 {
		goto N
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fJ {
		goto N
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fK
	if fK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if t == 0 {
		bw = g
		bx = h
		goto i
	}
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fL {
		bw = g
		bx = h
		goto i
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	if fM == 0 {
		fV = g
		fW = h
		goto av
	}
	K = h
	L = g
aw:
	bX = Fn7694(m, o, k)
	a = m.M
	if bX != 0 {
		goto bO
	}
	f2 = 807
bP:
	T = f
	U = b
	V = y
	W = o
	X = j
	Y = f2
	Z = s
	aa = k
	ab = L
	ac = K
	ad = F
	ae = f
	af = 0
	goto b
bQ:
	bB = 811
	bC = gt
	goto h
bC:
	jx = m.Env.PyObject_GetAttr(m, j, eu)
	a = m.M
	z = jx
	goto bD
bI:
	eH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eH {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eH + 1
bR:
	cN = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < eI {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = eI + 1
bS:
	jC = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	ap = ao
	t = jC
	r = cN
	goto bJ
i:
	K = bx
	L = bw
	goto aw
av:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bw = fV
	bx = fW
	goto i
bL:
	if am == 0 {
		goto O
	}
	eN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eN {
		goto O
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eO
	if eO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
O:
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[109])))
	eP = m.Env.PyDict_GetItemWithError(m, o, jG)
	a = m.M
	if eP != 0 {
		e = eP
		goto ax
	}
	jH = m.G5
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		e = jH
		goto ax
	}
	l = 783
	g = d
	h = ag
	goto a
ax:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eQ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ + 1
bT:
	if ag == 0 {
		goto P
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eR {
		goto P
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eS
	if eS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	jJ = m.G5
	if e != jJ {
		goto bU
	}
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[109])))
	jM = m.Env.PyDict_SetItem(m, o, jL, d)
	a = m.M
	jN = m.G5
	if !(0 <= jM) {
		l = 786
		g = d
		h = jN
		goto a
	}
bU:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+87)))
	if jO&32 == 0 {
		goto bV
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+87)))
	if jP&32 == 0 {
		e0 = cO
		goto ay
	}
	jQ = m.G5
	if e != jQ {
		goto bW
	}
	jR = m.G1
	jS = m.G10
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	m.Env.PyErr_SetString(m, jT, jR+61584)
	a = m.M
	jU = m.G5
	l = 790
	g = d
	h = jU
	goto a
m:
	fw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fw {
		l = aS
		g = d
		h = e
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fx
	if fx != 0 {
		l = aS
		g = d
		h = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	l = aS
	g = d
	h = e
	goto a
az:
	cT = 798
	fu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fu {
		l = cT
		g = d
		h = e
		goto a
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fv
	if fv != 0 {
		l = cT
		g = d
		h = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = cT
	g = d
	h = e
	goto a
e:
	if r == 0 {
		goto Q
	}
	fo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fo {
		goto Q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fp
	if fp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if ap == 0 {
		goto R
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fq {
		goto R
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fr
	if fr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
R:
	if t == 0 {
		bw = d
		bx = e
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fs {
		bw = d
		bx = e
		goto i
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ft
	if ft != 0 {
		K = e
		L = d
		goto aw
	}
	fV = d
	fW = e
	goto av
S:
	e5 = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[102])))
	cQ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[111])))
	kq = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cQ, kq)
	a = m.M
	if bt == 0 {
		goto bX
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < e6 {
		aQ = bt
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = e6 + 1
	aQ = bt
aA:
	ku = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kv = m.G27
	if ku == kv {
		goto bY
	}
	bu = u
	fd = jr
	fe = -2147483646
	aR = 0
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kx
	ff = 0
	bS = Fn7547(m, bu, fd, fe, ff)
	a = m.M
	if aR == ff {
		goto T
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fg {
		goto T
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fh
	if fh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
T:
	fi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fi {
		goto aB
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fj
	if fj != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aB:
	fk = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fk {
		goto aC
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fl
	if fl != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aC:
	if bS != 0 {
		goto b0
	}
	l = 794
	g = d
	h = e
	goto a
bV:
	kl = *(*int32)(unsafe.Add(a, uint32(cO)+64))
	if kl == 0 {
		goto e
	}
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[109])))
	ko = m.Env.PyDict_SetItem(m, o, kn, d)
	a = m.M
	if 0 <= ko {
		goto e
	}
	l = 802
	g = d
	h = e
	goto a
ay:
	kf = *(*int32)(unsafe.Add(a, uint32(e0)+64))
	if kf == 0 {
		goto e
	}
	e1 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[102])))
	cP = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[113])))
	kh = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, kg, cP, kh)
	a = m.M
	if bs == 0 {
		goto b1
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e2 {
		u = bs
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = e2 + 1
	u = bs
	goto S
bW:
	jV = m.G9
	if eT != jV {
		goto b2
	}
	eU = m.Env.PyDict_Copy(m, e)
	a = m.M
	if eU != 0 {
		J = eU
		goto aD
	}
	l = 790
	g = d
	h = e
	goto a
aD:
	jX = m.G5
	if d != jX {
		goto b3
	}
	jY = m.G1
	jZ = m.G10
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetString(m, j0, jY+61584)
	a = m.M
	aS = 791
	goto m
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eV
	jW = m.G9
	eW = Fn7547(m, jW, jt, -2147483647, eV)
	a = m.M
	if eW != 0 {
		J = eW
		goto aD
	}
	l = 789
	g = d
	h = e
	goto a
b3:
	j1 = m.Env.PyDict_Update(m, J, d)
	a = m.M
	if -1 < j1 {
		goto b4
	}
	eX = 791
	j2 = m.G4
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_ExceptionMatches(m, j3)
	a = m.M
	if j4 == 0 {
		aS = eX
		goto m
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j6
	j7 = m.G1
	j8 = m.G10
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, j7+54983, b+16)
	a = m.M
	aS = eX
	goto m
b4:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[109])))
	kd = m.Env.PyDict_SetItem(m, o, kc, J)
	a = m.M
	if !(0 <= kd) {
		aS = 789
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eY {
		goto aE
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eZ
	if eZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aE:
	ke = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e0 = ke
	goto ay
b1:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto aF
	}
	ki = m.G13
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_GivenExceptionMatches(m, e3, kj)
	a = m.M
	if kk != 0 {
		goto b5
	}
	l = 794
	g = d
	h = e
	goto a
aF:
	e4 = Fn7565(m, cP)
	a = m.M
	if e4 != 0 {
		u = e4
		goto S
	}
	l = 794
	g = d
	h = e
	goto a
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bX:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto b6
	}
	kr = m.G13
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, e7, ks)
	a = m.M
	if kt == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	e8 = Fn7565(m, cQ)
	a = m.M
	if e8 == 0 {
		goto az
	}
	aQ = e8
	goto aA
bY:
	cR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < e9 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = e9 + 1
b7:
	fa = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fa {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fa + 1
b8:
	fb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fb {
		goto aG
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fc
	if fc != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	bu = cR
	fd = b + 28
	fe = 3
	aR = cS
	goto bZ
b0:
	fm = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fm {
		goto e
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fn
	if fn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto e
l:
	fN = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = ap
	if bW == 0 {
		goto U
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fO {
		goto U
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fP
	if fP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
U:
	if r == 0 {
		goto V
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fQ {
		goto V
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fR
	if fR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	fS = 0
	if t != 0 {
		goto b9
	}
	T = f
	U = b
	V = y
	W = o
	X = j
	Y = l
	Z = s
	aa = k
	ab = g
	ac = h
	ad = F
	ae = f
	af = fS
	goto b
bM:
	kz = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kz)+84))
	if fy&67108864 == 0 {
		goto ca
	}
	kA = Fn7714(m, aq, ah)
	a = m.M
	cX = kA
aH:
	if cX == 0 {
		goto l
	}
	kI = *(*int32)(unsafe.Add(a, uint32(an)+88))
	bT = kI
aI:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = fD
	if bT == fD {
		goto L
	}
	bU = bT
	goto bN
ca:
	kB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+84))
	if -1 < kC {
		goto n
	}
	if -1 < fy {
		goto n
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if kD&1073741824 == 0 {
		goto n
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if kE&64 == 0 {
		goto n
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if cU == 0 {
		goto cb
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if fz < 1 {
		goto l
	}
	cV = cU + 16
	fA = fz
cc:
	kF = *(*int32)(unsafe.Add(a, uint32(cV)))
	if kF == ah {
		bT = bv
		goto aI
	}
	fB = fA + -1
	if fB == 0 {
		goto l
	}
	cV = cV + 4
	fA = fB
	goto cc
n:
	kH = m.Env.PyErr_GivenExceptionMatches(m, aq, ah)
	a = m.M
	cX = kH
	goto aH
cb:
	cW = aq
cd:
	if cW == 0 {
		goto ce
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	if fC != ah {
		cW = fC
		goto cd
	}
	bT = bv
	goto aI
ce:
	kG = m.G15
	cX = base.B2i32(ah == kG)
	goto aH
b9:
	fT = *(*int32)(unsafe.Add(a, uint32(t)))
	if !(fT <= 1073741823) {
		T = f
		U = b
		V = y
		W = o
		X = j
		Y = l
		Z = s
		aa = k
		ab = g
		ac = h
		ad = F
		ae = f
		af = fS
		goto b
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fU
	cY = 0
	if fU == cY {
		hv = f
		hw = b
		hx = t
		hy = y
		hz = o
		hA = j
		hB = l
		hC = s
		hD = k
		hE = g
		hF = h
		hG = F
		hH = f
		hI = cY
		goto am
	}
	T = f
	U = b
	V = y
	W = o
	X = j
	Y = l
	Z = s
	aa = k
	ab = g
	ac = h
	ad = F
	ae = f
	af = cY
	goto b
cf:
	f3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kN = m.G28
	if f3 == kN {
		goto cg
	}
	kO = m.G29
	if f3 != kO {
		goto ch
	}
cg:
	f4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f4 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = f4 + 1
ci:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f5
	A = v
	cZ = f5
cj:
	f7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f7 {
		goto aJ
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f8
	if f8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	N = F
aK:
	if cZ != 0 {
		goto ck
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kR = m.G28
	f9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if kQ != kR {
		goto cl
	}
	if f9 <= aT {
		goto o
	}
	kS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(kS+aT<<2)))
	ga = *(*int32)(unsafe.Add(a, uint32(c0)))
	if ga < 1073741824 {
		c2 = c0
		gc = ga
		goto aL
	}
	c3 = aT
	c4 = c0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c3 + 1
	ar = c4
cm:
	if N == 0 {
		goto W
	}
	gh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gh {
		goto W
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gi
	if gi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	gj = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[102])))
	bZ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[114])))
	k0 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, bZ, k0)
	a = m.M
	if by == 0 {
		goto cn
	}
	gk = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gk {
		as = by
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gk + 1
	as = by
aN:
	gq = m.Env.PyObject_IsInstance(m, ar, as)
	a = m.M
	if gq != -1 {
		goto co
	}
	bB = 810
	bC = as
	goto h
bO:
	fX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fX {
		goto aO
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fY
	if fY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aO:
	kJ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[115])))
	kK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if f0 == 0 {
		goto cp
	}
	kL = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, j, fZ)
	a = m.M
	v = kL
cq:
	f1 = 809
	if v != 0 {
		goto cf
	}
	f2 = f1
	goto bP
cp:
	kM = m.Env.PyObject_GetAttr(m, j, fZ)
	a = m.M
	v = kM
	goto cq
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	bY = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if bY == 0 {
		T = f
		U = b
		V = y
		W = o
		X = j
		Y = f1
		Z = s
		aa = k
		ab = L
		ac = K
		ad = F
		ae = f
		af = v
		goto b
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(kP)+112))
	if f6 != 0 {
		A = bY
		cZ = f6
		goto cj
	}
	av = f
	aw = b
	ax = bY
	ay = y
	az = o
	aA = j
	aB = 809
	aC = s
	aD = k
	aE = L
	aF = K
	aG = F
	aH = f
	aI = v
	goto g
o:
	gf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gf {
		goto aP
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gg
	if gg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	kX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eF < kX {
		br = j
		aP = k
		F = N
		ag = K
		am = L
		cJ = eF
		goto bA
	}
	kY = *(*int32)(unsafe.Add(a, uint32(f)))
	B = f
	O = b
	c5 = kY
	G = y
	C = o
	ai = j
	p = s
	P = k
	Q = N
	R = K
	S = L
	goto bx
ck:
	gd = m.T0[cZ].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if gd != 0 {
		ar = gd
		goto cm
	}
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto o
	}
	kU = m.G18
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = Fn7585(m, ge, kV)
	a = m.M
	if kW != 0 {
		goto cr
	}
	av = f
	aw = b
	ax = A
	ay = y
	az = o
	aA = j
	aB = 809
	aC = s
	aD = k
	aE = L
	aF = K
	aG = N
	aH = f
	aI = 0
	goto g
aL:
	*(*int32)(unsafe.Add(a, uint32(c2))) = gc + 1
	kT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c3 = kT
	c4 = c2
	goto aM
cl:
	if f9 <= aT {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(A+16+aT<<2)))
	gb = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gb {
		c3 = aT
		c4 = c1
		goto aM
	}
	c2 = c1
	gc = gb
	goto aL
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cn:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto aQ
	}
	k1 = m.G13
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, gl, k2)
	a = m.M
	if k3 != 0 {
		goto cs
	}
	bB = 810
	bC = 0
	goto h
aQ:
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[116])))
	k6 = m.Env.PyObject_GetOptionalAttr(m, k5, bZ, b+28)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gm != 0 {
		as = gm
		goto aN
	}
	gn = 0
	gp = 810
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 != 0 {
		bB = gp
		bC = gn
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	k8 = m.G1
	k9 = m.G11
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, k8+70190, b)
	a = m.M
	bB = gp
	bC = gn
	goto h
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
co:
	gr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gr {
		goto aR
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gs
	if gs != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	if gq != 0 {
		N = ar
		goto aK
	}
	gt = 0
	lc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ld = m.Env.PyDict_SetItem(m, s, lc, ar)
	a = m.M
	if gt <= ld {
		N = ar
		goto aK
	}
	goto bQ
by:
	gv = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gv {
		goto aS
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gw
	if gw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aS:
	gx = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[102])))
	c6 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[114])))
	lf = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, le, c6, lf)
	a = m.M
	if bz == 0 {
		goto ct
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gy {
		H = bz
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gy + 1
	H = bz
aT:
	at = m.Env.PyDict_Copy(m, C)
	a = m.M
	if at != 0 {
		goto cu
	}
	g3 = B
	g4 = O
	g5 = G
	g6 = C
	g7 = ai
	g8 = 814
	g9 = p
	ha = P
	hb = S
	hc = R
	hd = Q
	he = H
	hf = 0
	goto as
aU:
	g1 = 814
	goto bz
ct:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto cv
	}
	lg = m.G13
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_GivenExceptionMatches(m, gz, lh)
	a = m.M
	if li == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	gA = Fn7565(m, c6)
	a = m.M
	if gA == 0 {
		goto aU
	}
	H = gA
	goto aT
cu:
	lj = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[117])))
	lk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(lk)+64))
	if gC == 0 {
		goto cw
	}
	c7 = 0
	c8 = 814
	ll = m.G1
	lm = m.Env.Py_EnterRecursiveCall(m, ll+12537)
	a = m.M
	if lm != 0 {
		b1 = c8
		b2 = c7
		goto X
	}
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, H, gB, at)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gD != 0 {
		w = gD
		goto aV
	}
	ln = m.Env.PyErr_Occurred(m)
	a = m.M
	if ln != 0 {
		b1 = c8
		b2 = c7
		goto X
	}
	lo = m.G1
	lp = m.G16
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	m.Env.PyErr_SetString(m, lq, lo+50997)
	a = m.M
	b1 = c8
	b2 = c7
X:
	av = B
	aw = O
	ax = at
	ay = G
	az = C
	aA = ai
	aB = b1
	aC = p
	aD = P
	aE = S
	aF = R
	aG = Q
	aH = H
	aI = b2
	goto g
aV:
	gF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gF {
		goto aW
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gG
	if gG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aW:
	gH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gH {
		goto aX
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gI
	if gI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aX:
	if ai == 0 {
		goto Y
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gJ {
		goto Y
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gK
	if gK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	lr = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[118])))
	if aU == 0 {
		goto aY
	}
	ls = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[119])))
	if c9 == 4 {
		goto cx
	}
	switch c9 + -128 {
	case 0:
		goto cy
	case 1:
		goto aY
	case 2:
		goto cz
	default:
	}
	switch c9 + -1 {
	case 0:
		goto cA
	default:
	case 2:
		goto cB
	}
aY:
	lC = m.G0
	bA = lC - 16
	m.G0 = bA
	lD = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[120])))
	if gM != 0 {
		gO = gM
		goto cC
	}
	gN = 0
	lE = m.G1
	lF = Fn7700(m, lE+968992)
	a = m.M
	if lF < gN {
		gQ = gN
		goto cD
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[120])))
	gO = lH
cC:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = p
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = gP
	lI = Fn7547(m, gO, bA+12, -2147483647, gP)
	a = m.M
	gQ = lI
cD:
	m.G0 = bA + 16
	D = gQ
j:
	if D != 0 {
		goto cE
	}
	ii = B
	ij = 0
	ik = O
	il = 815
	im = G
	in = C
	io = w
	ip = p
	iq = P
	ir = Q
	is = R
	it = S
	goto ae
cw:
	gE = m.Env.PyObject_Call(m, H, gB, at)
	a = m.M
	if gE != 0 {
		w = gE
		goto aV
	}
	b1 = 814
	b2 = 0
	goto X
cA:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[117])))
	lB = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, p, lA)
	a = m.M
	D = lB
	goto j
cB:
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[117])))
	ly = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, p, lx, 0)
	a = m.M
	D = ly
	goto j
cz:
	da = 0
	lv = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, da, da, da)
	a = m.M
	D = lv
	goto j
cy:
	gL = 0
	lu = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, p, gL, gL)
	a = m.M
	D = lu
	goto j
cx:
	lt = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	D = lt
	goto j
cE:
	au = m.Env.PySequence_List(m, D)
	a = m.M
	if au == 0 {
		db = 0
		ck = B
		cl = db
		cm = O
		cn = db
		co = G
		cp = C
		cq = w
		cr = db
		cs = 815
		ct = p
		cu = P
		cv = S
		cw = R
		cx = Q
		cy = D
		goto ah
	}
	gR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gR {
		goto aZ
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gS
	if gS != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	lJ = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[115])))
	lK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(lK)+76))
	if gU == 0 {
		goto cF
	}
	lL = m.T0[gU].(func(*base.Module, int32, int32, int32) int32)(m, w, gT, au)
	a = m.M
	gV = lL
cG:
	gW = 0
	if gW <= gV {
		goto cH
	}
	hg = B
	hh = O
	hi = au
	hj = G
	hk = C
	hl = w
	hm = 815
	hn = p
	ho = P
	hp = S
	hq = R
	hr = Q
	hs = gW
	goto an
cF:
	lM = m.Env.PyObject_SetAttr(m, w, gT, au)
	a = m.M
	gV = lM
	goto cG
cH:
	gX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gX {
		goto a0
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gY
	if gY != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a0:
	gZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(gZ <= 1073741823) {
		bK = B
		bL = O
		bM = w
		bN = G
		bi = C
		bj = p
		bk = P
		bl = S
		bm = R
		bn = Q
		goto aa
	}
	g0 = gZ + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = g0
	dc = 0
	dA = B
	dB = dc
	dC = O
	dD = w
	dE = dc
	dF = G
	dG = C
	cz = w
	dH = dc
	dI = p
	dJ = P
	dK = Q
	dL = R
	dM = S
	cA = g0
	goto A
bc:
	hL = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[102])))
	de = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[103])))
	lQ = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, lP, de, lQ)
	a = m.M
	if bD == 0 {
		goto cI
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hM {
		bE = bD
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hM + 1
	bE = bD
a1:
	hP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hP {
		q = bE
		goto B
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hQ
	if hQ != 0 {
		q = bE
		goto B
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	q = bE
	goto B
cI:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto cJ
	}
	lR = m.G13
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, hN, lS)
	a = m.M
	if lT == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	hO = Fn7565(m, de)
	a = m.M
	if hO == 0 {
		goto ag
	}
	bE = hO
	goto a1
a2:
	bc = q
	bd = 769
	be = bo
	goto d
C:
	l3 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[107])))
	l4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(l4)+76))
	if hX == 0 {
		goto cK
	}
	l5 = m.T0[hX].(func(*base.Module, int32, int32, int32) int32)(m, n, hW, q)
	a = m.M
	hY = l5
cL:
	hZ = 0
	if hZ <= hY {
		goto D
	}
	bc = q
	bd = 770
	be = hZ
	goto d
a3:
	if 1073741823 < dh {
		goto a4
	}
	hV = dh + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hV
	if hV != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	if q == bG {
		goto D
	}
	goto C
bd:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto cM
	}
	lW = m.G13
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_GivenExceptionMatches(m, hU, lX)
	a = m.M
	if lY == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	dg = Fn7565(m, df)
	a = m.M
	if dg == 0 {
		goto a2
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = lZ
	bG = dg
	goto a3
be:
	hT = hS + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hT
	dh = hT
	bG = bF
	goto a3
a4:
	if q == bG {
		goto D
	}
	goto C
cK:
	l6 = m.Env.PyObject_SetAttr(m, n, hW, q)
	a = m.M
	hY = l6
	goto cL
bh:
	md = m.G1
	me = m.G6
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	m.Env.PyErr_SetString(m, mf, md+48271)
	a = m.M
	aL = 0
	b5 = l1
	b6 = c
	b7 = aj
	b8 = i
	b9 = aL
	ca = n
	cb = ak
	cc = 772
	cd = aL
	ce = aL
	cf = aL
	cg = aL
	ch = aL
	aY = i
	ci = q
	cj = aL
	goto k
bi:
	h8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h8 {
		goto a5
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h9
	if h9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	ia = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(ia <= 1073741823) {
		aW = 0
		dN = l1
		dO = c
		bf = aj
		dP = i
		dQ = aW
		dR = n
		bg = ak
		dS = aW
		dT = aW
		dU = aW
		dV = aW
		dW = aW
		bh = q
		goto w
	}
	ib = ia + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ib
	aX = 0
	dA = l1
	dB = q
	dC = c
	dD = n
	dE = aj
	dF = i
	dG = aX
	cz = n
	dH = ak
	dI = aX
	dJ = aX
	dK = aX
	dL = aX
	dM = aX
	cA = ib
	goto A
bb:
	dN = aZ
	dO = a1
	bf = a2
	dP = a3
	dQ = a4
	dR = 0
	bg = a6
	dS = a7
	dT = a8
	dU = a9
	dV = ba
	dW = bb
	bh = a0
	goto w
}
func Fn8177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iw, b, dF, ix, bF, dG, cc, dH, cd, dI, iy, iz, ce, dJ, cf, dK int32
	var bG, iA, iB, iC, iD, iE, dL, cg, ch, dM, iF, dN, dO, ci, aG, aH int32
	var iG, iH, iI, iJ, dP, iK, dQ, I, c, iL, dR, iM, iN, J, o, iO int32
	var iP, iQ, iR, dS, dT, dU, dV, dW, dX, iS, iT, K, iU, dY, cj, iV int32
	var dZ, iW, iX, s, d0, ab, ck, iY, d1, d2, iZ, i0, i1, i2, i3, i4 int32
	var i5, i6, i7, i8, i9, bH, aI, d3, d4, d5, d6, d7, d8, d9, ea, ja int32
	var cl, bI, eb, L, ec, jb, jc, jd, ed, aJ, W, ee, ef, je, jf, cm int32
	var cn, eg, eh, ei, ej, ek, aK, bJ, el, em, jg, ac, en, bh, eo, ep int32
	var eq, er, es, et, co, eu, ev, ew, Q, N, ex, ey, t, ez, eA, jh int32
	var ji, eB, eC, eD, bK, jj, eE, r, bL, cp, cq, p, q, e, R, jk int32
	var jl, eF, jm, cr, eG, cs, eH, ct, eI, cu, eJ, eK, jn, jo, jp, eL int32
	var eM, eN, bi, jq, jr, d, eO, eP, cv, f, eQ, eR, js, jt, eS, eT int32
	var bM, ju, eU, l, eV, cw, eW, g, h, S, j, i, jv, jw, eX, jx int32
	var cx, eY, cy, eZ, cz, e0, cA, e1, e2, jy, jz, jA, e3, e4, e5, T int32
	var jB, e6, jC, e7, jD, jE, ad, e8, e9, jF, jG, jH, fa, fb, fc, fd int32
	var fe, jI, jJ, U, ff, fg, fh, fi, jK, fj, jL, fk, jM, jN, jO, jP int32
	var fl, fm, fn, jQ, jR, fo, jS, jT, jU, aL, cB, jV, jW, cC, fp, fq int32
	var fr, fs, bN, ft, k, bO, fu, jX, jY, fv, fw, bP, fx, jZ, cD, bQ int32
	var fy, j0, fz, cE, fA, fB, bj, j1, j2, j3, j4, cF, fC, fD, fE, j5 int32
	var j6, j7, bR, fF, bS, fG, cG, fH, fI, fJ, fK, cH, bk, bl, bm, fL int32
	var fM, bT, v, fN, fO, fP, j8, j9, bU, ae, fQ, ka, aM, kb, bn, fR int32
	var kc, kd, fS, fT, fU, fV, fW, fX, x, u, O, fY, fZ, f0, f1, f2 int32
	var f3, ke, f4, kf, f5, kg, kh, f6, f7, f8, ki, kj, X, f9, ga, gb int32
	var gc, gd, kk, kl, af, ge, gf, cI, Y, gg, gh, gi, km, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, cJ, cK, bV, gy, gz int32
	var cL, kn, ko, kp, kq, kr, n, bW, gA, ks, kt, gB, gC, bX, gD, ku int32
	var cM, bY, gE, kv, gF, cN, gG, gH, bo, kw, kx, ky, kz, cO, gI, gJ int32
	var gK, kA, kB, kC, bZ, gL, b0, gM, cP, gN, cQ, gO, gP, gQ, bp, bq int32
	var br, gR, gS, cR, w, gT, gU, kD, gV, kE, b1, aN, kF, aO, kG, bs int32
	var gW, kH, kI, b2, gX, gY, gZ, g0, g1, g2, V, P, Z, g3, g4, g5 int32
	var g6, g7, g8, kJ, g9, kK, ha, kL, kM, hb, hc, hd, kN, kO, b3, he int32
	var hf, hg, hh, hi, cS, cT, cU, hj, hk, kP, kQ, kR, kS, kT, aP, b4 int32
	var b5, b6, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, hI, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, hJ, aQ, aR, aS, aT, aU int32
	var aa, aV, aW, aX, aY, aZ, a0, a1, a2, hK, hL, dg, dh, bt, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, hM, hN, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, hO, hP, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, aE, y, z, A, B, C, D, E, F, G, H int32
	var h7, bu, aF, bv, bw, bx, by, bz, bA, bB, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, b7, in, io, b8, ip, iq, bC, b9 int32
	var kU, kV, kW, ca, ir, is, cb, it, iu, iv, bD, bE int32
	var kX int64
	_, _, _, _, _, _, _, _ = iC, j4, j7, kr, kz, kC, kT, kW
	iw = m.G0
	b = iw - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	dF = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ix
	kX = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kX
	if l3 == 0 {
		goto Q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF < 0 {
		goto e
	}
	if bF == 0 {
		goto Q
	}
	dG = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto R
	case 2:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG + 19112
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG + 27185
	iA = m.G10
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, bG+122245, b+96)
	a = m.M
f:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cb == 0 {
		goto o
	}
	it = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < it {
		goto o
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iu
	if iu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
o:
	iv = m.G1
	Fn8000(m, iv+19072, 354, iv+3548)
	a = m.M
	bD = b
	bE = 0
g:
	m.G0 = bD + 192
	return bE
e:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca == 0 {
		goto f
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ir {
		goto f
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = is
	if is != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b9 + 19112
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b9 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b9 + 27185
	kU = m.G10
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, b9+122245, b+128)
	a = m.M
	goto e
aR:
	bC = aG + 2
	goto d
aS:
	bC = aG + 3
	goto d
h:
	iK = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[123])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c = *(*int32)(unsafe.Add(a, uint32(b)+152))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if dR == 0 {
		goto aT
	}
	iM = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	J = iM
aU:
	o = 0
	if J != 0 {
		goto aV
	}
	dE = 379
S:
	aE = 0
	y = aE
	z = b
	A = aE
	B = aE
	C = o
	D = dE
	E = aE
	F = aE
	G = aE
	H = aE
a:
	h7 = m.G1
	Fn8000(m, h7+19072, D, h7+3548)
	a = m.M
	bu = y
	aF = z
	bv = A
	bw = B
	bx = C
	by = E
	bz = F
	bA = G
	bB = H
aW:
	if bw == 0 {
		goto p
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < h8 {
		goto p
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = h9
	if h9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
p:
	if bv == 0 {
		goto q
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ia {
		goto q
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ib
	if ib != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
q:
	if bu == 0 {
		goto r
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ic {
		goto r
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = id
	if id != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
r:
	if bB == 0 {
		goto s
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ie {
		goto s
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ig
	if ig != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
s:
	if bA == 0 {
		goto t
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ih {
		goto t
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ii
	if ii != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
t:
	if bz == 0 {
		goto u
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ij {
		goto u
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ik
	if ik != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
u:
	if by == 0 {
		goto v
	}
	il = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < il {
		goto v
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = im
	if im != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)+152))
	if b7 == 0 {
		goto w
	}
	in = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < in {
		goto w
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = io
	if io != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+156))
	if b8 == 0 {
		bD = aF
		bE = bx
		goto g
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ip {
		bD = aF
		bE = bx
		goto g
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iq
	if iq != 0 {
		bD = aF
		bE = bx
		goto g
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	bD = aF
	bE = bx
	goto g
T:
	dL = (2 - l2) & 3
	if dL == 0 {
		ci = l2
		goto aX
	}
	cg = l2
	ch = b + 152 + l2<<2
	dM = dL
aY:
	iF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if iF == 0 {
		bC = cg
		goto d
	}
	dN = cg + 1
	dO = dM + -1
	if dO != 0 {
		cg = dN
		ch = ch + 4
		dM = dO
		goto aY
	}
	ci = dN
aX:
	if uint32(l2+1) < 3 {
		goto h
	}
	aG = ci
	aH = b + 152 + ci<<2
aZ:
	iG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if iG == 0 {
		bC = aG
		goto d
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if iH != 0 {
		goto a0
	}
	bC = aG + 1
	goto d
aO:
	iD = m.G1
	iE = Fn8137(m, l3, dG, b+176, b+152, l2, bF, iD+19112)
	a = m.M
	if iE < 0 {
		goto e
	}
	goto T
Q:
	if l2 != 2 {
		goto aQ
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dJ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dJ + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dK {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dK + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	goto h
R:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dI + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cd
	iy = m.G1
	iz = Fn8137(m, l3, dG, b+176, b+152, l2, bF, iy+19112)
	a = m.M
	if iz < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto T
aP:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dH {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dH + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cc
	goto R
a0:
	iI = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	if iI == 0 {
		goto aR
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	if iJ == 0 {
		goto aS
	}
	dP = aG + 4
	if dP != 2 {
		aG = dP
		aH = aH + 16
		goto aZ
	}
	goto h
aT:
	iN = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	J = iN
	goto aU
aV:
	iO = m.G22
	if J == iO {
		goto U
	}
	iP = m.G21
	if J == iP {
		goto U
	}
	iQ = m.G5
	if J != iQ {
		goto a5
	}
U:
	iR = m.G22
	dU = base.B2i32(J == iR)
a6:
	dV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dV {
		goto V
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dW
	if dW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	if dU == 0 {
		goto a7
	}
	dX = 380
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[124])))
	K = Fn7987(m, iT)
	a = m.M
	if K == 0 {
		dE = dX
		goto S
	}
	iU = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[125])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if dZ == 0 {
		goto a8
	}
	iW = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, cj, dY)
	a = m.M
	s = iW
a9:
	d0 = 0
	if s != 0 {
		goto ba
	}
	ab = 0
	d3 = ab
	d4 = ab
	d5 = ab
	d6 = ab
	d7 = ab
	d8 = ab
	d9 = ab
bb:
	ea = 0
	a3 = K
	a4 = b
	a5 = d0
	a6 = d3
	a7 = o
	a8 = 382
	a9 = d4
	ba = d5
	bb = d6
	bc = d7
	bd = d8
	be = d9
	bf = ea
	bg = ea
x:
	hO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hO {
		ar = a4
		as = a5
		at = a6
		au = a7
		av = a8
		aw = a9
		ax = ba
		ay = bb
		az = bc
		aA = bd
		aB = be
		aC = bf
		aD = bg
		goto y
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hP
	if hP != 0 {
		ar = a4
		as = a5
		at = a6
		au = a7
		av = a8
		aw = a9
		ax = ba
		ay = bb
		az = bc
		aA = bd
		aB = be
		aC = bf
		aD = bg
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ar = a4
	as = a5
	at = a6
	au = a7
	av = a8
	aw = a9
	ax = ba
	ay = bb
	az = bc
	aA = bd
	aB = be
	aC = bf
	aD = bg
y:
	if aw == 0 {
		goto z
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hQ {
		goto z
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hR
	if hR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hS {
		goto A
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hT
	if hT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aD == 0 {
		du = ar
		dv = as
		dw = at
		dx = au
		dy = av
		dz = ax
		dA = ay
		dB = az
		dC = aA
		dD = aB
		goto W
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hU {
		du = ar
		dv = as
		dw = at
		dx = au
		dy = av
		dz = ax
		dA = ay
		dB = az
		dC = aA
		dD = aB
		goto W
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hV
	if hV != 0 {
		y = at
		z = ar
		A = ax
		B = as
		C = au
		D = av
		E = aB
		F = aA
		G = az
		H = ay
		goto a
	}
	hW = ar
	hX = as
	hY = at
	hZ = au
	h0 = av
	h1 = ax
	h2 = ay
	h3 = az
	h4 = aA
	h5 = aB
	h6 = aD
bc:
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
	du = hW
	dv = hX
	dw = hY
	dx = hZ
	dy = h0
	dz = h1
	dA = h2
	dB = h3
	dC = h4
	dD = h5
W:
	y = dw
	z = du
	A = dz
	B = dv
	C = dx
	D = dy
	E = dD
	F = dC
	G = dB
	H = dA
	goto a
X:
	if bt == 0 {
		goto B
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hM {
		goto B
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hN
	if hN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
B:
	if dg == 0 {
		ar = dh
		as = di
		at = dj
		au = dk
		av = dl
		aw = dm
		ax = dn
		ay = do
		az = dp
		aA = dq
		aB = dr
		aC = ds
		aD = dt
		goto y
	}
	a3 = dg
	a4 = dh
	a5 = di
	a6 = dj
	a7 = dk
	a8 = dl
	a9 = dm
	ba = dn
	bb = do
	bc = dp
	bd = dq
	be = dr
	bf = ds
	bg = dt
	goto x
c:
	hK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hK {
		goto Y
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hL
	if hL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	dg = aR
	dh = b
	bt = aS
	di = aU
	dj = aQ
	dk = o
	dl = aV
	dm = aW
	dn = aT
	do = a2
	dp = a1
	dq = a0
	dr = aX
	ds = aY
	dt = aZ
	goto X
C:
	hJ = 0
	aQ = c4
	aR = c5
	aS = c6
	aT = c7
	aU = c8
	aa = c9
	aV = da
	aW = db
	aX = dc
	aY = hJ
	aZ = hJ
	a0 = dd
	a1 = de
	a2 = df
	goto c
b:
	c4 = ag
	c5 = ah
	c6 = ai
	c7 = aj
	c8 = ak
	c9 = al
	da = am
	db = 0
	dc = an
	dd = ao
	de = ap
	df = aq
	goto C
D:
	hI = 0
	ag = cV
	ah = hI
	ai = hI
	aj = cW
	ak = cX
	al = cY
	am = cZ
	an = c0
	ao = c1
	ap = c2
	aq = c3
	goto b
Z:
	hH = 0
	cV = hA
	cW = hB
	cX = hC
	cY = hD
	cZ = hE
	c0 = hH
	c1 = hH
	c2 = hF
	c3 = hG
	goto D
aa:
	hA = hu
	hB = hv
	hC = hw
	hD = hx
	hE = hy
	hF = 0
	hG = hz
	goto Z
ab:
	hu = hp
	hv = hq
	hw = hr
	hx = hs
	hy = ht
	hz = 0
	goto aa
ac:
	ho = 0
	hp = ho
	hq = ho
	hr = hl
	hs = hm
	ht = hn
	goto ab
a5:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if dS <= dT {
		dU = dT
		goto a6
	}
	hl = dS
	hm = J
	hn = 379
	goto ac
a7:
	eA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jh = m.G28
	if eA == jh {
		goto bd
	}
	ji = m.G29
	if eA != ji {
		goto be
	}
bd:
	eB = 0
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eC {
		r = I
		bL = eB
		cp = eB
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eC + 1
	eD = 0
	r = I
	bL = eD
	cp = eD
ad:
	cq = 0
	p = cq
	q = cq
	e = cq
	R = cp
E:
	if bL != 0 {
		goto bf
	}
	jk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jl = m.G28
	eF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jk != jl {
		goto bg
	}
	if eF <= R {
		goto i
	}
	jm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(jm+R<<2)))
	eG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if eG < 1073741824 {
		ct = cr
		eI = eG
		goto ae
	}
	cu = cr
af:
	n = cu
	bW = R + 1
bh:
	gA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ks = m.G29
	if gA == ks {
		goto bi
	}
	kt = m.G28
	if gA != kt {
		goto bj
	}
	gB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gB != 3 {
		bo = gB
		goto ag
	}
	gC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gD {
		cM = gC
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gD + 1
	ku = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cM = ku
bk:
	bY = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gE {
		gF = cM
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = gE + 1
	kv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gF = kv
bl:
	cN = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(cN)))
	if gG <= 1073741823 {
		cQ = cN
		gO = bY
		gP = bX
		gQ = gG
		goto ah
	}
	bp = cN
	bq = bY
	br = bX
ai:
	gR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gR {
		V = bp
		P = bq
		Z = br
		goto j
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gS
	if gS == 0 {
		gZ = n
		g0 = bp
		g1 = bq
		g2 = br
		goto aj
	}
	V = bp
	P = bq
	Z = br
j:
	if e == 0 {
		goto F
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g3 {
		goto F
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g4
	if g4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if q == 0 {
		goto G
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g5 {
		goto G
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g6
	if g6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	if p == 0 {
		goto H
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g7 {
		goto H
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g8
	if g8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	kJ = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[126])))
	kK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(kK)+76))
	if ha == 0 {
		goto bm
	}
	kL = m.T0[ha].(func(*base.Module, int32, int32, int32) int32)(m, c, g9, P)
	a = m.M
	hb = kL
bn:
	hc = 0
	if hc <= hb {
		goto bo
	}
	hi = 387
bp:
	hu = V
	hv = P
	hw = Z
	hx = r
	hy = hi
	hz = hc
	goto aa
a8:
	iX = m.Env.PyObject_GetAttr(m, cj, dY)
	a = m.M
	s = iX
	goto a9
k:
	ec = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = L
	jd = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aJ = Fn8172(m, b+176, 3, jd+141, ed<<25>>31+int32(uint32(ed)>>2)&7)
	a = m.M
	if aJ != 0 {
		goto bq
	}
	W = 0
	a3 = K
	a4 = b
	a5 = d0
	a6 = W
	a7 = o
	a8 = 381
	a9 = W
	ba = W
	bb = W
	bc = W
	bd = W
	be = W
	bf = L
	bg = W
	goto x
ak:
	if 1073741823 < cl {
		L = bI
		goto k
	}
	eb = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	if eb != 0 {
		L = bI
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	L = bI
	goto k
br:
	ja = *(*int32)(unsafe.Add(a, uint32(s)))
	cl = ja
	bI = bH
	goto ak
ba:
	ck = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iY = m.G26
	if ck != iY {
		goto bs
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if d1 <= 1073741823 {
		goto bt
	}
	L = s
	goto k
bs:
	iZ = m.G24
	if ck != iZ {
		goto bu
	}
	i0 = m.G24
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+44))
	i2 = m.T0[i1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	bH = i2
al:
	if bH != 0 {
		goto br
	}
	aI = 0
	d3 = aI
	d4 = s
	d5 = aI
	d6 = aI
	d7 = aI
	d8 = aI
	d9 = aI
	goto bb
bt:
	d2 = d1 + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = d2
	cl = d2
	bI = s
	goto ak
bu:
	i3 = m.G25
	if ck == i3 {
		i4 = m.G25
		i5 = *(*int32)(unsafe.Add(a, uint32(i4)+44))
		i6 = m.T0[i5].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		bH = i6
		goto al
	}
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[129])))
	i9 = m.Env.PyObject_Format(m, s, i8)
	a = m.M
	bH = i9
	goto al
bq:
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto am
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	je = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jf = m.G27
	if je == jf {
		goto bv
	}
	ek = b + 168
	aK = K
	bJ = 0
	el = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bJ
	em = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jg
	ac = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[131])))
	if ac == 0 {
		eu = aK
		ev = bJ
		ew = aJ
		goto bx
	}
	en = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < en {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = en + 1
by:
	bh = m.Env.PyObject_Vectorcall(m, aK, ek, el, ac)
	a = m.M
	Fn7968(m, bJ)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		goto an
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	eq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eq {
		goto ao
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = er
	if er != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	es = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < es {
		goto ap
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = et
	if et != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ap:
	if bh != 0 {
		goto bz
	}
	co = 0
	eu = co
	ev = co
	ew = co
bx:
	Q = 0
	dg = eu
	dh = b
	bt = ev
	di = Q
	dj = Q
	dk = o
	dl = 380
	dm = ew
	dn = Q
	do = Q
	dp = Q
	dq = Q
	dr = Q
	ds = Q
	dt = Q
	goto X
bv:
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eg + 1
bA:
	eh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eh {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eh + 1
bB:
	ei = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ei {
		goto aq
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ej
	if ej != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	ek = b + 164
	aK = cm
	bJ = cn
	el = 2
	goto bw
bz:
	N = 0
	Fn8035(m, bh, N, N, N)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ex {
		y = N
		z = b
		A = N
		B = N
		C = o
		D = dX
		E = N
		F = N
		G = N
		H = N
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ey
	t = 0
	ez = 380
	if ey != 0 {
		y = t
		z = b
		A = t
		B = t
		C = o
		D = ez
		E = t
		F = t
		G = t
		H = t
		goto a
	}
	hW = b
	hX = t
	hY = t
	hZ = o
	h0 = ez
	h1 = t
	h2 = t
	h3 = t
	h4 = t
	h5 = t
	h6 = bh
	goto bc
be:
	bK = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if bK == 0 {
		dE = 386
		goto S
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jj)+112))
	if eE != 0 {
		r = bK
		bL = eE
		cp = -1
		goto ad
	}
	hl = 0
	hm = bK
	hn = 386
	goto ac
l:
	b6 = 0
	ag = p
	ah = n
	ai = b6
	aj = q
	ak = e
	al = r
	am = b4
	an = b6
	ao = b6
	ap = b6
	aq = b5
	goto b
I:
	hj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hj {
		goto ar
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hk
	if hk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	kP = Fn8160(m)
	a = m.M
	if kP != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cS
	kQ = m.G1
	kR = m.G17
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+52540, b+32)
	a = m.M
bC:
	aP = 0
	aQ = p
	aR = aP
	aS = aP
	aT = q
	aU = e
	aa = r
	aV = cR
	aW = cU
	aX = aP
	aY = aN
	aZ = aP
	a0 = aP
	a1 = aP
	a2 = 0
	goto c
i:
	eL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eL {
		goto as
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eM
	if eM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eN + 1
bD:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bi
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	d = m.Env.PyObject_VectorcallMethod(m, jr, b+176, int32(-2147483647), bi)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto at
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	if d != 0 {
		goto bE
	}
	cv = 0
	y = p
	z = b
	A = q
	B = e
	C = o
	D = 390
	E = bi
	F = cv
	G = cv
	H = cv
	goto a
bf:
	eJ = m.T0[bL].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if eJ != 0 {
		n = eJ
		bW = R
		goto bh
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto i
	}
	jn = m.G18
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = Fn8024(m, eK, jo)
	a = m.M
	if jp != 0 {
		goto bF
	}
	hp = p
	hq = q
	hr = e
	hs = r
	ht = 386
	goto ab
ae:
	*(*int32)(unsafe.Add(a, uint32(ct))) = eI + 1
	cu = ct
	goto af
bg:
	if eF <= R {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r+16+R<<2)))
	eH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eH {
		cu = cs
		goto af
	}
	ct = cs
	eI = eH
	goto ae
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bE:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		eQ = 0
		y = p
		z = b
		A = q
		B = e
		C = o
		D = 392
		E = bi
		F = eQ
		G = eQ
		H = d
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	js = m.G28
	if eR == js {
		goto bG
	}
	jt = m.G29
	if eR != jt {
		goto bH
	}
bG:
	eS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eS {
		eT = 0
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eS + 1
	eT = 0
bI:
	l = I
	eV = 0
	cw = eT
bJ:
	eW = 0
	g = p
	h = q
	S = eV
	j = eW
	i = eW
J:
	if cw != 0 {
		goto bK
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jw = m.G28
	eX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jv != jw {
		goto bL
	}
	if eX <= S {
		goto m
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(jx+S<<2)))
	eY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if eY < 1073741824 {
		cz = cx
		e0 = eY
		goto au
	}
	cA = cx
av:
	k = cA
	bO = S + 1
bM:
	fu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jX = m.G29
	if fu == jX {
		goto bN
	}
	jY = m.G28
	if fu != jY {
		goto bO
	}
	fv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fv != 3 {
		bj = fv
		goto aw
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fx {
		cD = fw
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fx + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cD = jZ
bP:
	bQ = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fy {
		fz = cD
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fy + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fz = j0
bQ:
	cE = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(cE)))
	if fA <= 1073741823 {
		fI = bP
		fJ = fA
		fK = bQ
		cH = cE
		goto ax
	}
	bk = bP
	bl = bQ
	bm = cE
ay:
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fL {
		x = bk
		u = bl
		O = bm
		goto n
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fM
	if fM == 0 {
		fU = k
		fV = bk
		fW = bl
		fX = bm
		goto az
	}
	x = bk
	u = bl
	O = bm
n:
	if i == 0 {
		goto K
	}
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fY {
		goto K
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fZ
	if fZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f0 {
		goto L
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f1
	if f1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	if g == 0 {
		goto M
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f2 {
		goto M
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f3
	if f3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	ke = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[126])))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(kf)+76))
	if f5 == 0 {
		goto bR
	}
	kg = m.T0[f5].(func(*base.Module, int32, int32, int32) int32)(m, c, f4, u)
	a = m.M
	f6 = kg
bS:
	f7 = 0
	if f7 <= f6 {
		goto bT
	}
	gp = 394
bU:
	gq = gp
	gr = j
bV:
	gs = 0
	gt = gs
	gu = gs
	gv = gq
	gw = gr
bW:
	gx = 0
	aQ = O
	aR = gt
	aS = gu
	aT = u
	aU = e
	aa = l
	aV = gv
	aW = gx
	aX = gw
	aY = f7
	aZ = gx
	a0 = x
	a1 = f
	a2 = d
	goto c
bX:
	hA = p
	hB = q
	hC = e
	hD = bM
	hE = 393
	hF = f
	hG = d
	goto Z
bH:
	bM = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if bM == 0 {
		y = p
		z = b
		A = q
		B = e
		C = o
		D = 393
		E = bi
		F = 0
		G = f
		H = d
		goto a
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(ju)+112))
	if eU == 0 {
		goto bX
	}
	l = bM
	eV = -1
	cw = eU
	goto bJ
N:
	gy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gy {
		goto aA
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gz
	if gz != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	cL = 0
	kn = Fn8160(m)
	a = m.M
	if kn == cL {
		goto bY
	}
	c4 = g
	c5 = cL
	c6 = ae
	c7 = h
	c8 = e
	c9 = l
	da = bT
	db = bV
	dc = j
	dd = i
	de = f
	df = d
	goto C
m:
	e4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e4 {
		goto aB
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e5
	if e5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T != 0 {
		goto bZ
	}
	y = g
	z = b
	A = h
	B = e
	C = o
	D = 398
	E = j
	F = i
	G = f
	H = d
	goto a
bK:
	e1 = m.T0[cw].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if e1 != 0 {
		k = e1
		bO = S
		goto bM
	}
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto m
	}
	jy = m.G18
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = Fn8024(m, e2, jz)
	a = m.M
	if jA != 0 {
		goto b0
	}
	e3 = 0
	ag = g
	ah = e3
	ai = e3
	aj = h
	ak = e
	al = l
	am = 393
	an = j
	ao = i
	ap = f
	aq = d
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(cz))) = e0 + 1
	cA = cz
	goto av
bL:
	if eX <= S {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l+16+S<<2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eZ {
		cA = cy
		goto av
	}
	cz = cy
	e0 = eZ
	goto au
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bZ:
	jB = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[133])))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if e7 == 0 {
		goto b1
	}
	jD = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, c, e6)
	a = m.M
	ad = jD
b2:
	e8 = 398
	if ad == 0 {
		cV = g
		cW = h
		cX = e
		cY = T
		cZ = e8
		c0 = j
		c1 = i
		c2 = f
		c3 = d
		goto D
	}
	e9 = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[134])))
	jH = m.Env.PyDict_SetItem(m, T, jG, ad)
	a = m.M
	if jH < e9 {
		ag = g
		ah = ad
		ai = e9
		aj = h
		ak = e
		al = T
		am = e8
		an = j
		ao = i
		ap = f
		aq = d
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fa {
		goto aC
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	if j == 0 {
		goto O
	}
	fc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fc {
		goto O
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fd
	if fd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fe {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fe + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = T
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	U = m.Env.PyObject_VectorcallMethod(m, jJ, b+176, int32(-2147483646), int32(0))
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ff {
		goto aD
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fg
	if fg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	if U != 0 {
		goto b4
	}
	y = g
	z = b
	A = h
	B = e
	C = o
	D = 399
	E = T
	F = i
	G = f
	H = d
	goto a
b1:
	jE = m.Env.PyObject_GetAttr(m, c, e6)
	a = m.M
	ad = jE
	goto b2
b4:
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto aE
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	jK = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[123])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jL)+76))
	if fk == 0 {
		goto b5
	}
	jM = m.G22
	jN = m.T0[fk].(func(*base.Module, int32, int32, int32) int32)(m, c, fj, jM)
	a = m.M
	fl = jN
b6:
	if 0 <= fl {
		goto b7
	}
	y = g
	z = b
	A = h
	B = e
	C = o
	D = 400
	E = U
	F = i
	G = f
	H = d
	goto a
b5:
	jO = m.G22
	jP = m.Env.PyObject_SetAttr(m, c, fj, jO)
	a = m.M
	fl = jP
	goto b6
b7:
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fm {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fm + 1
b8:
	fn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jQ = m.G9
	jR = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[134])))
	if fn == jQ {
		goto b9
	}
	jS = m.G33
	if fn != jS {
		goto ca
	}
b9:
	jT = Fn8158(m, U, fo)
	a = m.M
	aL = jT
cb:
	if aL != 0 {
		goto cc
	}
	cB = 0
	a3 = c
	a4 = b
	a5 = e
	a6 = g
	a7 = o
	a8 = 401
	a9 = cB
	ba = h
	bb = d
	bc = f
	bd = i
	be = U
	bf = cB
	bg = cB
	goto x
ca:
	jU = m.Env.PyObject_GetItem(m, U, fo)
	a = m.M
	aL = jU
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aL
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	cC = m.Env.PyObject_VectorcallMethod(m, jW, b+176, int32(-2147483646), int32(0))
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fp {
		goto aF
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fq
	if fq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	fr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fr {
		goto aG
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fs
	if fs != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aG:
	if cC == 0 {
		y = g
		z = b
		A = h
		B = e
		C = o
		D = 401
		E = U
		F = i
		G = f
		H = d
		goto a
	}
	bN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bN == 0 {
		cV = g
		cW = h
		cX = e
		cY = cC
		cZ = 401
		c0 = U
		c1 = i
		c2 = f
		c3 = d
		goto D
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ft {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ft + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = f
	bu = g
	aF = b
	bv = h
	bw = e
	bx = bN
	by = U
	bz = i
	bA = f
	bB = d
	goto aW
az:
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	x = fV
	u = fW
	O = fX
	goto n
ce:
	fO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fO {
		goto aH
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fP
	if fP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(j9)+112))
	ae = m.T0[bU].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ae != 0 {
		goto cf
	}
	fQ = 0
	cJ = j8 + 27185
	cK = fQ
	bV = fQ
	goto N
aI:
	ag = g
	ah = k
	ai = 0
	aj = h
	ak = e
	al = l
	am = fN
	an = j
	ao = i
	ap = f
	aq = d
	goto b
bO:
	bT = 393
	v = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if v != 0 {
		goto ce
	}
	fN = bT
	goto aI
ax:
	*(*int32)(unsafe.Add(a, uint32(cH))) = fJ + 1
	bk = fI
	bl = fK
	bm = cH
	goto ay
cg:
	bR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fF {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fF + 1
ch:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fG {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fG + 1
ci:
	cG = *(*int32)(unsafe.Add(a, uint32(k)+24))
	fH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741824 <= fH {
		bk = bR
		bl = bS
		bm = cG
		goto ay
	}
	fI = bR
	fJ = fH
	fK = bS
	cH = cG
	goto ax
aw:
	if bj < 4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	j1 = m.G1
	j2 = m.G17
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, j1+122329, b+48)
	a = m.M
	fN = 393
	goto aI
bN:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fB == 3 {
		goto cg
	}
	bj = fB
	goto aw
cj:
	cF = 0
	fC = 393
	if !(cF <= bj) {
		ag = g
		ah = k
		ai = cF
		aj = h
		ak = e
		al = l
		am = fC
		an = j
		ao = i
		ap = f
		aq = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	fD = m.G1
	if bj == 1 {
		goto ck
	}
	fE = 27185
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fD + fE
	j5 = m.G17
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, fD+52540, b+64)
	a = m.M
	ag = g
	ah = k
	ai = cF
	aj = h
	ak = e
	al = l
	am = fC
	an = j
	ao = i
	ap = f
	aq = d
	goto b
ck:
	fE = 122704
	goto cl
cf:
	ka = m.G1
	aM = m.T0[bU].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aM == 0 {
		cJ = ka + 122704
		cK = 1
		bV = 0
		goto N
	}
	kb = m.G1
	bn = m.T0[bU].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bn == 0 {
		cJ = kb + 27185
		cK = 2
		bV = aM
		goto N
	}
	fR = 0
	kc = m.T0[bU].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	kd = Fn8164(m, kc, 3)
	a = m.M
	if !(fR <= kd) {
		aQ = g
		aR = fR
		aS = ae
		aT = h
		aU = e
		aa = l
		aV = bT
		aW = aM
		aX = j
		aY = bn
		aZ = v
		a0 = i
		a1 = f
		a2 = d
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fS {
		x = ae
		u = aM
		O = bn
		goto n
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fT
	if fT != 0 {
		x = ae
		u = aM
		O = bn
		goto n
	}
	fU = v
	fV = ae
	fW = aM
	fX = bn
	goto az
bR:
	kh = m.Env.PyObject_SetAttr(m, c, f4, u)
	a = m.M
	f6 = kh
	goto bS
bT:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f8 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f8 + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	X = m.Env.PyObject_VectorcallMethod(m, kj, b+176, int32(-2147483646), int32(0))
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f9 {
		goto aJ
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ga
	if ga != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	if X == 0 {
		gp = 395
		goto bU
	}
	if j == 0 {
		goto P
	}
	gb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gb {
		goto P
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gc
	if gc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	gd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gd {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gd + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = X
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	af = m.Env.PyObject_VectorcallMethod(m, kl, b+176, int32(-2147483646), int32(0))
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ge {
		goto aK
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gf
	if gf != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	cI = 396
	if af == 0 {
		gq = cI
		gr = X
		goto bV
	}
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y == 0 {
		gt = af
		gu = 0
		gv = cI
		gw = X
		goto bW
	}
	gg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gg {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gg + 1
co:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = x
	gh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gh {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gh + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = u
	gi = 0
	km = m.Env.PyDict_SetItem(m, f, Y, af)
	a = m.M
	if !(gi <= km) {
		gj = 0
		aQ = O
		aR = af
		aS = gj
		aT = u
		aU = e
		aa = l
		aV = cI
		aW = gj
		aX = X
		aY = Y
		aZ = gi
		a0 = x
		a1 = f
		a2 = d
		goto c
	}
	gk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gk {
		goto aL
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gl
	if gl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	gm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gm {
		g = O
		h = u
		S = bO
		j = X
		i = x
		goto J
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gn
	if gn != 0 {
		g = O
		h = u
		S = bO
		j = X
		i = x
		goto J
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = O
	h = u
	S = bO
	j = X
	i = x
	goto J
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	ko = m.G1
	kp = m.G17
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_Format(m, kq, ko+52540, b+80)
	a = m.M
	c4 = g
	c5 = cL
	c6 = ae
	c7 = h
	c8 = e
	c9 = l
	da = bT
	db = bV
	dc = j
	dd = i
	de = f
	df = d
	goto C
aj:
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
	V = g0
	P = g1
	Z = g2
	goto j
bj:
	cR = 386
	w = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if w != 0 {
		goto cq
	}
	b4 = cR
	b5 = 0
	goto l
ah:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gQ + 1
	bp = cQ
	bq = gO
	br = gP
	goto ai
cr:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gL {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gL + 1
cs:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gM {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gM + 1
ct:
	cP = *(*int32)(unsafe.Add(a, uint32(n)+24))
	gN = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741824 <= gN {
		bp = cP
		bq = b0
		br = bZ
		goto ai
	}
	cQ = cP
	gO = b0
	gP = bZ
	gQ = gN
	goto ah
ag:
	if bo < 4 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	kw = m.G1
	kx = m.G17
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, kw+122329, b)
	a = m.M
	b4 = 386
	b5 = 0
	goto l
bi:
	gH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gH == 3 {
		goto cr
	}
	bo = gH
	goto ag
cu:
	cO = 0
	gI = 386
	if bo < cO {
		b4 = gI
		b5 = cO
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	gJ = m.G1
	if bo == 1 {
		goto cv
	}
	gK = 27185
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gJ + gK
	kA = m.G17
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, gJ+52540, b+16)
	a = m.M
	b4 = gI
	b5 = cO
	goto l
cv:
	gK = 122704
	goto cw
cq:
	gT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gT {
		goto aM
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gU
	if gU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aM:
	kD = m.G1
	gV = 0
	kE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(kE)+112))
	aN = m.T0[b1].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aN == 0 {
		cS = kD + 27185
		cT = 0
		cU = gV
		goto I
	}
	kF = m.G1
	aO = m.T0[b1].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aO == 0 {
		cS = kF + 122704
		cT = 1
		cU = gV
		goto I
	}
	kG = m.G1
	bs = m.T0[b1].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if bs == 0 {
		cS = kG + 27185
		cT = 2
		cU = aO
		goto I
	}
	gW = 0
	kH = m.T0[b1].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	kI = Fn8164(m, kH, 3)
	a = m.M
	if !(gW <= kI) {
		b2 = 0
		aQ = p
		aR = b2
		aS = bs
		aT = q
		aU = e
		aa = r
		aV = cR
		aW = aO
		aX = b2
		aY = aN
		aZ = w
		a0 = b2
		a1 = b2
		a2 = gW
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gX {
		V = bs
		P = aO
		Z = aN
		goto j
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gY
	if gY != 0 {
		V = bs
		P = aO
		Z = aN
		goto j
	}
	gZ = w
	g0 = bs
	g1 = aO
	g2 = aN
	goto aj
bm:
	kM = m.Env.PyObject_SetAttr(m, c, g9, P)
	a = m.M
	hb = kM
	goto bn
bo:
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hd {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hd + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	b3 = m.Env.PyObject_VectorcallMethod(m, kO, b+176, int32(-2147483646), int32(0))
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < he {
		goto aN
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hf
	if hf != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	if b3 == 0 {
		hi = 388
		goto bp
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hg {
		p = V
		q = P
		e = Z
		R = bW
		goto E
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hh
	if hh != 0 {
		p = V
		q = P
		e = Z
		R = bW
		goto E
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	p = V
	q = P
	e = Z
	R = bW
	goto E
}
func Fn8697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, fS, b, bX, fT, a8, fU, aq, bY, bZ, fV, fW, fX, b0, a9, N int32
	var fY, b1, fZ, b2, f0, f1, y, b3, b4, b5, f2, f3, ba, bb, b6, b7 int32
	var b8, b9, U, ar, ca, cb, f4, f5, f6, cc, cd, ce, cf, cg, c, ch int32
	var f7, bc, f8, as, ci, cj, f9, ga, gb, ck, bd, z, gc, gd, ge, gf int32
	var cl, cm, cn, co, cp, at, gg, be, cq, cr, gh, au, gi, gj, bf, gk int32
	var gl, gm, gn, cs, A, gp, gq, gr, gs, gt, bg, ct, cu, cv, cw, gu int32
	var cx, gv, gw, gx, gy, av, bh, cy, cz, gz, cA, gA, gB, gC, gD, gE int32
	var cB, gF, cC, gG, aw, cD, gH, cE, gI, cF, cG, gJ, cH, gK, V, bi int32
	var gL, gM, gN, gO, bj, cI, B, gP, gQ, gR, gS, gT, bk, cJ, cK, cL int32
	var ax, cM, cN, gU, gV, W, cO, cP, cQ, gW, X, cR, cS, gX, gY, gZ int32
	var cT, cU, bl, cV, g0, g1, g2, g3, ay, g4, g5, C, g6, g7, Y, cW int32
	var g8, g9, bm, bn, cX, cY, cZ, c0, c1, c2, Z, aJ, ha, I, c3, l int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, hb, hc, de, df, dg, dh int32
	var aK, di, dj, hd, dk, he, bo, aL, aM, aN, dl, aO, e, az, dm, n int32
	var s, hf, hg, dn, hh, bp, do, bq, dp, dq, br, aP, bs, dr, hi, hj int32
	var hk, ds, dt, du, hl, hm, hn, ho, d, aA, dv, dw, dx, hp, dy, hq int32
	var dz, hr, hs, O, bt, dA, ht, bu, hu, aB, dB, dC, hv, hw, hx, dD int32
	var bv, aC, bw, dE, dF, dG, dH, dI, hy, hz, dJ, hA, dK, hB, aQ, hC int32
	var P, dL, dM, hD, hE, aa, dN, dO, dP, dQ, dR, dS, dT, dU, dV, aD int32
	var dW, dX, hF, hG, Q, dY, dZ, d0, hH, hI, ab, hJ, d1, hK, d2, hL int32
	var hM, R, hN, d3, d4, d5, d6, d7, d8, aR, hO, hP, hQ, aE, hR, hS int32
	var d9, hT, ea, hU, hV, hW, hX, hY, eb, k, ec, bx, hZ, h0, J, aS int32
	var h1, ed, h2, ee, h3, h4, f, aF, ef, eg, h5, eh, h6, ei, h7, h8 int32
	var D, by, h9, ej, ia, ek, ib, ic, g, el, em, bz, id, en, eo, ie int32
	var ig, ih, ii, ij, ik, il, im, in, io, ip, aT, ep, bA, bB, bC, bD int32
	var bE, eq, iq, aU, bF, er, j, ir, es, is, et, it, iu, h, bG, iv int32
	var eu, ev, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, aV, bH, iH int32
	var bI, aW, ew, o, iI, aX, iJ, iK, iL, ex, K, ey, iM, iN, ez, iO int32
	var iP, iQ, eA, bJ, bK, bL, bM, eB, ac, eC, eD, eE, eF, eG, eH, eI int32
	var iR, iS, bN, bO, eJ, eK, eL, eM, eN, ad, eO, aY, eP, iT, S, eQ int32
	var aZ, eR, eS, eT, eU, eV, eW, bP, eX, eY, eZ, bQ, e0, e1, e2, e3 int32
	var iU, bR, iV, iW, iX, iY, iZ, aG, i0, i1, L, i2, e4, i3, e5, i4 int32
	var i5, t, e6, e7, e8, i6, i7, a0, a1, e9, fa, fb, fc, fd, aH, bS int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, ae, af, ag, ah int32
	var ai, aj, ak, a2, al, fq, fr, i8, i9, ja, jb, jc, jd, am, fs, je int32
	var jf, jg, u, v, w, x, a3, E, jh, ji, jj, ft, jk, jl, jm, jn int32
	var jo, jp, jq, fu, jr, js, jt, ju, fv, aI, fw, fx, fy, fz, fA, fB int32
	var jv, bT, fC, fD, fE, jw, jx, fF, p, q, r, a4, fG, fH, F, G int32
	var H, a5, fI, fJ, a6, fK, fL, fM, bU, bV, bW, an, ao, ap, fN, fO int32
	var a7, T, fP, fQ, fR int32
	i = 0
	fS = m.G0
	b = fS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	bX = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[138])))
	a8 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[139])))
	fU = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fT, a8, fU)
	a = m.M
	if aq == i {
		goto aM
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bY {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bY + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	N = aq
aO:
	fY = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[140])))
	fZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if b2 == 0 {
		goto aP
	}
	f0 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, N, b1)
	a = m.M
	y = f0
aQ:
	if y == 0 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	f2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f3 = m.G27
	if f2 == f3 {
		goto aR
	}
	U = b5
	ar = y
	ca = -2147483647
	cb = b + 52
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f5
	f6 = Fn8678(m, ar, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f6
	if U == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	ce = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	cg = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c != 0 {
		goto aT
	}
	F = 0
	G = 28
	H = cg
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a5 == 0 {
		goto p
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fI {
		goto p
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fJ
	if fJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a6 == 0 {
		goto q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fK {
		goto q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fL
	if fL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	fM = m.G1
	Fn8658(m, fM+19459, G, fM+2648)
	a = m.M
	bU = 0
	bV = F
	bW = H
aU:
	if bV == 0 {
		a7 = bU
		T = bW
		goto r
	}
	an = bU
	ao = bV
	ap = bW
s:
	fN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fN {
		a7 = an
		T = ap
		goto r
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fO
	if fO != 0 {
		a7 = an
		T = ap
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	a7 = an
	T = ap
r:
	if T == 0 {
		goto t
	}
	fP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fP {
		goto t
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fQ
	if fQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	m.G0 = b + 96
	return a7
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a4 == 0 {
		goto u
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fG {
		goto u
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fH
	if fH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	F = p
	G = r
	H = q
	goto c
y:
	fF = 0
	p = fF
	q = fF
	r = 28
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE + 1
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[142])))
	an = jx
	ao = c
	ap = at
	goto s
C:
	jv = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[142])))
	fC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741824 <= fC {
		an = bT
		ao = c
		ap = at
		goto s
	}
	fD = bT
	fE = fC
	goto B
d:
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto D
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	if fB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	p = fx
	q = fy
	r = fz
	goto a
aM:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto F
	}
	fV = m.G13
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, bZ, fW)
	a = m.M
	if fX != 0 {
		goto aV
	}
	b0 = 0
	fw = b + 88
	fx = b0
	fy = b0
	fz = 28
	goto E
F:
	a9 = Fn8659(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	if a9 == 0 {
		goto y
	}
	N = a9
	goto aO
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aP:
	f1 = m.Env.PyObject_GetAttr(m, N, b1)
	a = m.M
	y = f1
	goto aQ
aR:
	ba = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b6 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b6 + 1
aW:
	b7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b7 + 1
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto G
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	U = bb
	ar = ba
	ca = 2
	cb = b + 48
	goto aS
aT:
	ch = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[138])))
	bc = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[143])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bc, f8)
	a = m.M
	if as == 0 {
		goto aY
	}
	ci = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ci {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ci + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	z = as
a0:
	gc = m.G22
	if z == gc {
		goto H
	}
	gd = m.G21
	if z == gd {
		goto H
	}
	ge = m.G5
	if z != ge {
		goto a1
	}
H:
	gf = m.G22
	cn = base.B2i32(z == gf)
a2:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto I
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	if cn == at {
		goto a3
	}
	gg = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[142])))
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= cq {
		an = be
		ao = c
		ap = at
		goto s
	}
	fD = be
	fE = cq
	goto B
aY:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto J
	}
	f9 = m.G13
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cj, ga)
	a = m.M
	if gb != 0 {
		goto a4
	}
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ck
	F = c
	G = 30
	H = ck
	goto c
J:
	bd = Fn8659(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	if bd != 0 {
		z = bd
		goto a0
	}
	F = c
	G = 30
	H = cg
	goto c
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
a1:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if cl <= cm {
		cn = cm
		goto a2
	}
	p = c
	q = cl
	r = 30
	goto a
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	gh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[144])))
	gi = m.G5
	if au != gi {
		goto a6
	}
	gj = m.G5
	if c != gj {
		goto f
	}
	goto d
K:
	if cw != 0 {
		goto d
	}
	gu = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[145])))
	if c == cx {
		goto d
	}
	gv = m.G5
	if c == gv {
		goto a7
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = m.G26
	if gw != gx {
		goto a8
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gy != 1 {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = av & 32
	cy = int32(uint32(av)>>2) & 7
	if cy == 1 {
		goto a9
	}
	if cy != 2 {
		goto ba
	}
	if bh == 0 {
		goto bb
	}
	if av&64 != 0 {
		goto bc
	}
	cz = 28
bd:
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(c+cz))))
	aw = gz
g:
	if aw == 49 {
		goto d
	}
L:
	gI = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[146])))
	cG = m.G5
	if cF == cG {
		bj = cG
		goto v
	}
	V = cF
be:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gL = m.G25
	if bi == gL {
		goto M
	}
	gM = m.G24
	if bi != gM {
		goto bf
	}
	if c != V {
		bj = V
		goto v
	}
	ax = 1
h:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto N
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if ax != 0 {
		goto C
	}
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[147])))
	W = Fn8656(m, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	if W != 0 {
		goto bg
	}
	F = c
	G = 35
	H = 0
	goto c
f:
	cs = 33
	A = m.Env.PyObject_RichCompare(m, c, au, int32(2))
	a = m.M
	if A != 0 {
		goto bh
	}
	p = c
	q = 0
	r = cs
	goto a
a6:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gk = m.G25
	if bf == gk {
		goto f
	}
	gl = m.G24
	if bf != gl {
		goto bi
	}
	if c == au {
		goto d
	}
	goto f
bi:
	gm = m.G26
	if bf != gm {
		goto f
	}
	if c == au {
		goto d
	}
	gn = m.Env.PyUnicode_Equal(m, c, au)
	a = m.M
	cw = base.B2i32(gn != 0)
	goto K
bh:
	gp = m.G22
	if A == gp {
		goto O
	}
	gq = m.G21
	if A == gq {
		goto O
	}
	gr = m.G5
	if A != gr {
		goto bj
	}
O:
	gs = m.G22
	bg = base.B2i32(A == gs)
bk:
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto P
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	cv = 0
	if bg < cv {
		p = c
		q = cv
		r = cs
		goto a
	}
	cw = bg
	goto K
bj:
	gt = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bg = gt
	goto bk
v:
	cI = 33
	B = m.Env.PyObject_RichCompare(m, c, bj, int32(2))
	a = m.M
	if B != 0 {
		goto bl
	}
	p = c
	q = 0
	r = cI
	goto a
a7:
	gJ = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[146])))
	gK = m.G5
	if cH != gK {
		V = cH
		goto be
	}
	ax = 1
	goto h
a8:
	cD = 0
	gH = m.Env.PyObject_RichCompare(m, c, cx, int32(2))
	a = m.M
	cE = Fn8698(m, gH)
	a = m.M
	if cD <= cE {
		goto bm
	}
	p = c
	q = cD
	r = 33
	goto a
ba:
	if bh == 0 {
		goto bn
	}
	if av&64 != 0 {
		goto bo
	}
	cB = 28
bp:
	cC = c + cB
bq:
	gG = *(*int32)(unsafe.Add(a, uint32(cC)))
	aw = gG
	goto g
bb:
	gD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(gD))))
	aw = gE
	goto g
a9:
	if bh == 0 {
		goto br
	}
	if av&64 != 0 {
		goto bs
	}
	cA = 28
bt:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(c+cA))))
	aw = gA
	goto g
bc:
	cz = 20
	goto bd
br:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	aw = gC
	goto g
bs:
	cA = 20
	goto bt
bn:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cC = gF
	goto bq
bo:
	cB = 20
	goto bp
bm:
	if cE != 0 {
		goto d
	}
	goto L
M:
	bj = V
	goto v
bf:
	gN = m.G26
	if bi != gN {
		goto M
	}
	if c == V {
		ax = 1
		goto h
	}
	gO = m.Env.PyUnicode_Equal(m, c, V)
	a = m.M
	ax = base.B2i32(gO != 0)
	goto h
bl:
	gP = m.G22
	if B == gP {
		goto Q
	}
	gQ = m.G21
	if B == gQ {
		goto Q
	}
	gR = m.G5
	if B != gR {
		goto bu
	}
Q:
	gS = m.G22
	bk = base.B2i32(B == gS)
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cJ {
		goto R
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cK
	if cK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	cL = 0
	if bk < cL {
		p = c
		q = cL
		r = cI
		goto a
	}
	ax = bk
	goto h
bu:
	gT = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bk = gT
	goto bv
bg:
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cO {
		goto S
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cP
	if cP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
S:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	gW = m.G5
	if W != gW {
		aG = cQ
		goto T
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	if X != 0 {
		goto bw
	}
	F = c
	G = 36
	H = 0
	goto c
b:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	jh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8648(m, jh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	Fn8648(m, w)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8648(m, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	Fn8648(m, x)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8648(m, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	Fn8706(m, a3, b+24, b+28, b+32)
	a = m.M
	Fn8702(m, a3, b+72, b+76, b+80)
	a = m.M
	ft = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[138])))
	jl = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[143])))
	jm = m.G21
	jn = m.Env.PyDict_SetItem(m, jk, jl, jm)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8705(m, a3, jo, jp, jq)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if -1 < jn {
		goto bx
	}
	Fn8648(m, fu)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8648(m, jr)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8648(m, js)
	a = m.M
	fv = 54
by:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI
	fw = b + 32
	fx = c
	fy = u
	fz = fv
	goto E
U:
	je = *(*int32)(unsafe.Add(a, uint32(b)+80))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8705(m, aD, je, jf, jg)
	a = m.M
	u = d
	v = fs
	w = e
	x = 0
	goto b
e:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	Fn8648(m, ak)
	a = m.M
	Fn8648(m, af)
	a = m.M
	Fn8648(m, ag)
	a = m.M
	Fn8648(m, ae)
	a = m.M
	Fn8648(m, aj)
	a = m.M
	Fn8648(m, ai)
	a = m.M
	Fn8706(m, a2, b+32, b+28, b+24)
	a = m.M
	Fn8702(m, a2, b+44, b+40, b+36)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fq {
		goto V
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fr
	if fr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8705(m, a2, i8, i9, ja)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8707(m, a2, jb, jc, jd)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	fs = ah
	goto U
W:
	fp = 0
	ae = fp
	af = fl
	ag = f
	ah = fm
	ai = fn
	aj = fo
	ak = fp
	goto e
X:
	fk = 0
	fl = fj
	fm = 49
	fn = fk
	fo = fk
	goto W
Y:
	fl = j
	fm = 50
	fn = 0
	fo = o
	goto W
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[147])))
	L = Fn8656(m, i1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	if L != 0 {
		goto bz
	}
	p = c
	q = aG
	r = 56
	goto a
bw:
	cR = 0
	cS = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[138])))
	gY = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[147])))
	gZ = m.Env.PyDict_SetItem(m, gX, gY, X)
	a = m.M
	if !(cR <= gZ) {
		p = c
		q = cR
		r = 36
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto Z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl
	cV = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[138])))
	g1 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[143])))
	g2 = m.G22
	g3 = m.Env.PyDict_SetItem(m, g0, g1, g2)
	a = m.M
	if !(bl <= g3) {
		F = c
		G = 38
		H = bl
		goto c
	}
	ay = 40
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[148])))
	C = Fn8656(m, g5)
	a = m.M
	if C != 0 {
		goto bA
	}
	di = 0
bB:
	dj = 0
	u = dj
	v = ay
	w = dj
	x = di
	goto b
i:
	fR = 16
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	n = dm
	s = aO
j:
	if az != 0 {
		goto bC
	}
	hf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hg = m.G28
	dn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hf != hg {
		goto bD
	}
	if dn <= s {
		goto k
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(hh+s<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(bp)))
	if do < 1073741824 {
		dq = do
		br = bp
		goto aa
	}
	aP = bp
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	d = aP
	aA = s + 1
bE:
	if n == 0 {
		goto w
	}
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto w
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	hp = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[149])))
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dz == dx {
		goto bF
	}
	hr = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, d, dy)
	a = m.M
	O = hr
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	bt = 0
	if O == bt {
		aQ = bt
		goto l
	}
	dA = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[138])))
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[147])))
	hu = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ht, bu, hu)
	a = m.M
	if aB == 0 {
		goto bH
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dB {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = aB
bJ:
	bw = 0
	dE = m.Env.PySequence_Contains(m, aC, O)
	a = m.M
	if dE < bw {
		aQ = bw
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dF {
		goto ac
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dG
	if dG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dH {
		goto ad
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dI
	if dI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if dE == 1 {
		n = d
		s = aA
		goto j
	}
	hy = m.G5
	if c == hy {
		goto ae
	}
	hz = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[150])))
	hA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dK == 0 {
		goto bK
	}
	hB = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, d, dJ)
	a = m.M
	P = hB
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	if P != 0 {
		goto bM
	}
	u = d
	v = 43
	w = e
	x = bw
	goto b
af:
	if 1073741823 < bo {
		aO = aL
		e = aM
		az = aN
		goto i
	}
	dl = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dl
	if dl != 0 {
		aO = aL
		e = aM
		az = aN
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aO = aL
	e = aM
	az = aN
	goto i
bN:
	hd = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hd)+112))
	if dk != 0 {
		goto bO
	}
	u = 0
	v = ay
	w = aK
	x = dh
	goto b
bA:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[151])))
	Y = Fn8656(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	if Y == 0 {
		cW = 0
		u = cW
		v = ay
		w = C
		x = cW
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g9 = m.G27
	if g8 == g9 {
		goto bP
	}
	c1 = b + 52
	c2 = -2147483648
	Z = C
	aJ = 0
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	ha = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	if I == 0 {
		db = Z
		dc = aJ
		goto bR
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c3 + 1
bS:
	l = m.Env.PyObject_Vectorcall(m, Z, c1, c2, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	Fn8648(m, aJ)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto ah
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	if l != 0 {
		goto bT
	}
	da = 0
	db = da
	dc = da
bR:
	u = 0
	v = ay
	w = db
	x = dc
	goto b
bP:
	bm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cX {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cX + 1
bU:
	cY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cY {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cY + 1
bV:
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cZ {
		goto aj
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	if c0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	c1 = b + 48
	c2 = 1
	Z = bm
	aJ = bn
	goto bQ
bT:
	dd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hb = m.G28
	if dd == hb {
		goto bW
	}
	hc = m.G29
	if dd != hc {
		goto bX
	}
bW:
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	if de <= 1073741823 {
		goto bY
	}
	aO = 0
	e = l
	az = 0
	goto i
bX:
	dh = 0
	aK = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aK != 0 {
		goto bN
	}
	di = dh
	goto bB
bY:
	df = de + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = df
	dg = 0
	bo = df
	aL = dg
	aM = l
	aN = dg
	goto af
bO:
	he = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = he
	aL = -1
	aM = aK
	aN = dk
	goto af
k:
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ds {
		goto ak
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	if dt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	du = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[138])))
	hm = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[143])))
	hn = m.G21
	ho = m.Env.PyDict_SetItem(m, hl, hm, hn)
	a = m.M
	if 0 <= ho {
		aG = n
		goto T
	}
	p = c
	q = n
	r = 54
	goto a
bC:
	bs = m.T0[az].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	if bs != 0 {
		d = bs
		aA = s
		goto bE
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto k
	}
	hi = m.G18
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = Fn8699(m, dr, hj)
	a = m.M
	if hk != 0 {
		goto bZ
	}
	u = n
	v = ay
	w = e
	x = 0
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(br))) = dq + 1
	aP = br
	goto ab
bD:
	if dn <= s {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e+fR+s<<2)))
	dp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dp {
		aP = bq
		goto ab
	}
	dq = dp
	br = bq
	goto aa
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bF:
	hs = m.Env.PyObject_GetAttr(m, d, dy)
	a = m.M
	O = hs
	goto bG
ae:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8700(m, aD, b+80, b+76, b+72)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dW + 1
b0:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Q = m.Env.PyObject_VectorcallMethod(m, hG, b+12, int32(-2147483647), dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dY {
		goto al
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
	if dZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	if Q == d0 {
		goto m
	}
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[147])))
	ab = Fn8656(m, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	if ab == 0 {
		goto m
	}
	hJ = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[149])))
	hK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if d2 == 0 {
		goto b1
	}
	hL = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, d, d1)
	a = m.M
	R = hL
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	if R == 0 {
		goto m
	}
	hN = m.Env.PyObject_SetItem(m, ab, R, Q)
	a = m.M
	if hN < 0 {
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d3 {
		goto am
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d4
	if d4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d5 {
		goto an
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d6
	if d6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d7 {
		goto ao
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d8
	if d8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	hO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8648(m, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	hP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8648(m, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8648(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	n = d
	s = aA
	goto j
bK:
	hC = m.Env.PyObject_GetAttr(m, d, dJ)
	a = m.M
	P = hC
	goto bL
l:
	u = d
	v = 41
	w = e
	x = aQ
	goto b
bH:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto ap
	}
	hv = m.G13
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_GivenExceptionMatches(m, dC, hw)
	a = m.M
	if hx != 0 {
		goto b3
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	aQ = dD
	goto l
ap:
	bv = Fn8659(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	if bv == 0 {
		aQ = bt
		goto l
	}
	aC = bv
	goto bJ
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bM:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dL + 1
b4:
	dM = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, hE, b+12, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dP
	if aa == 0 {
		u = d
		v = 43
		w = e
		x = dP
		goto b
	}
	dQ = 0
	dR = m.Env.PySequence_Contains(m, aa, P)
	a = m.M
	if !(dQ <= dR) {
		u = d
		v = 43
		w = e
		x = dQ
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dU {
		goto as
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dV
	if dV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if dR == 1 {
		n = d
		s = aA
		goto j
	}
	goto ae
m:
	Fn8648(m, Q)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	hR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8648(m, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	hS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8648(m, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	if d9 == aE {
		ea = aE
		goto b5
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	ea = hT
b5:
	hU = m.G4
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.G3
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = Fn8701(m, ea, hX, hV)
	a = m.M
	if hY != 0 {
		goto b6
	}
	fs = 46
	goto U
b1:
	hM = m.Env.PyObject_GetAttr(m, d, d1)
	a = m.M
	R = hM
	goto b2
b6:
	eb = m.G1
	Fn8658(m, eb+19459, 46, eb+2648)
	a = m.M
	Fn8702(m, aD, b+92, b+88, b+84)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ec + 1
b7:
	bx = 48
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[156])))
	J = Fn8656(m, h0)
	a = m.M
	if J != 0 {
		goto b8
	}
	aS = 0
	bA = aS
	bB = aS
	bC = bx
	bD = aS
	bE = aS
at:
	eq = 0
	ae = bA
	af = eq
	ag = bB
	ah = bC
	ai = bD
	aj = bE
	ak = eq
	goto e
n:
	ir = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[150])))
	is = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if et == 0 {
		goto b9
	}
	it = m.T0[et].(func(*base.Module, int32, int32) int32)(m, d, es)
	a = m.M
	h = it
ca:
	if h == 0 {
		fj = j
		goto X
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iv = m.G26
	if bG != iv {
		goto cb
	}
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	if eu <= 1073741823 {
		goto cc
	}
	o = h
x:
	iI = m.G1
	aX = m.Env.PyObject_Repr(m, k)
	a = m.M
	if aX == 0 {
		goto Y
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[157])))
	iK = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	iL = m.G26
	if iK == iL {
		K = aX
		goto cd
	}
	ex = Fn8703(m, aX, iJ)
	a = m.M
	if ex == 0 {
		goto Y
	}
	K = ex
cd:
	ey = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	ez = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	iO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bJ = 25
	bK = 31
	bL = 2
	bM = 7
	eB = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ac = Fn8704(m, b+48, iO+iP+iQ+75, eA<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(eA)>>(uint(bL)%32))&bM|(ez<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(ez)>>(uint(bL)%32))&bM)|(eB<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(eB)>>(uint(bL)%32))&bM))
	a = m.M
	if ac != 0 {
		goto ce
	}
	eC = 0
	ae = K
	af = j
	ag = f
	ah = 49
	ai = eC
	aj = o
	ak = eC
	goto e
au:
	if 1073741823 < bF {
		j = aU
		goto n
	}
	er = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = er
	if er != 0 {
		j = aU
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = aU
	goto n
cf:
	iq = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = aT
	bF = iq
	goto au
b8:
	h1 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[160])))
	h2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if ee == 0 {
		goto cg
	}
	h3 = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, J, ed)
	a = m.M
	f = h3
ch:
	if f != 0 {
		goto ci
	}
	aF = 0
	ae = aF
	af = J
	ag = aF
	ah = bx
	ai = aF
	aj = aF
	ak = aF
	goto e
cg:
	h4 = m.Env.PyObject_GetAttr(m, J, ed)
	a = m.M
	f = h4
	goto ch
ci:
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto av
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	h5 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[161])))
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if ei == 0 {
		goto cj
	}
	h7 = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, k, eh)
	a = m.M
	D = h7
ck:
	if D != 0 {
		goto cl
	}
	by = 0
	bA = by
	bB = f
	bC = 49
	bD = by
	bE = by
	goto at
cj:
	h8 = m.Env.PyObject_GetAttr(m, k, eh)
	a = m.M
	D = h8
	goto ck
cl:
	h9 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[162])))
	ia = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if ek == 0 {
		goto cm
	}
	ib = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, D, ej)
	a = m.M
	g = ib
cn:
	if g == 0 {
		fj = D
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < el {
		goto aw
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = em
	if em != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aw:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	id = m.G26
	if bz != id {
		goto co
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	if en <= 1073741823 {
		goto cp
	}
	j = g
	goto n
cm:
	ic = m.Env.PyObject_GetAttr(m, D, ej)
	a = m.M
	g = ic
	goto cn
co:
	ie = m.G24
	if bz != ie {
		goto cq
	}
	ig = m.G24
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+44))
	ii = m.T0[ih].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aT = ii
ax:
	if aT != 0 {
		goto cf
	}
	ep = 0
	bA = g
	bB = f
	bC = 49
	bD = ep
	bE = ep
	goto at
cp:
	eo = en + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eo
	aU = g
	bF = eo
	goto au
cq:
	ij = m.G25
	if bz == ij {
		ik = m.G25
		il = *(*int32)(unsafe.Add(a, uint32(ik)+44))
		im = m.T0[il].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aT = im
		goto ax
	}
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[157])))
	ip = m.Env.PyObject_Format(m, g, io)
	a = m.M
	aT = ip
	goto ax
b9:
	iu = m.Env.PyObject_GetAttr(m, d, es)
	a = m.M
	h = iu
	goto ca
ay:
	if 1073741823 < bI {
		o = aW
		goto x
	}
	ew = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ew
	if ew != 0 {
		o = aW
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = aW
	goto x
cb:
	iw = m.G24
	if bG != iw {
		goto cr
	}
	ix = m.G24
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+44))
	iz = m.T0[iy].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aV = iz
az:
	if aV != 0 {
		goto cs
	}
	bH = 0
	ae = h
	af = j
	ag = f
	ah = 49
	ai = bH
	aj = bH
	ak = bH
	goto e
cc:
	ev = eu + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ev
	bI = ev
	aW = h
	goto ay
cr:
	iA = m.G25
	if bG == iA {
		iB = m.G25
		iC = *(*int32)(unsafe.Add(a, uint32(iB)+44))
		iD = m.T0[iC].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aV = iD
		goto az
	}
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[157])))
	iG = m.Env.PyObject_Format(m, h, iF)
	a = m.M
	aV = iG
	goto az
cs:
	iH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = iH
	aW = aV
	goto ay
ce:
	eD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eD {
		goto aA
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eE
	if eE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aC:
	iR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iS = m.G27
	if iR == iS {
		goto ct
	}
	eN = -2147483647
	ad = f
	eO = b + fR
	aY = 0
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	eP = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iT
	S = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[164])))
	if S == 0 {
		eX = ad
		eY = ac
		eZ = aY
		goto cv
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eQ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eQ + 1
cw:
	aZ = m.Env.PyObject_Vectorcall(m, ad, eO, eN, S)
	a = m.M
	Fn8648(m, aY)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eR {
		goto aD
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eS
	if eS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aD:
	eT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eT {
		goto aE
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eU
	if eU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aE:
	eV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eV {
		goto aF
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eW
	if eW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aF:
	if aZ != 0 {
		goto cx
	}
	bP = 0
	eX = bP
	eY = bP
	eZ = bP
cv:
	bQ = 0
	ae = bQ
	af = bQ
	ag = eX
	ah = bx
	ai = eY
	aj = bQ
	ak = eZ
	goto e
ct:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eJ {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eJ + 1
cy:
	eK = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eK {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eK + 1
cz:
	eL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eL {
		goto aG
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eM
	if eM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	eN = 2
	ad = bN
	eO = b + 12
	aY = bO
	goto cu
cx:
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e0 {
		goto aH
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e1
	if e1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aH:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e2 {
		goto aI
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e3
	if e3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	iU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8648(m, iU)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	iV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8648(m, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	iW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8648(m, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR
	iX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8705(m, aD, iX, iY, iZ)
	a = m.M
	n = d
	s = aA
	goto j
bz:
	i2 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[165])))
	i3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if e5 == 0 {
		goto cA
	}
	i4 = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, L, e4)
	a = m.M
	t = i4
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	e6 = 56
	if t == 0 {
		F = c
		G = e6
		H = aG
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e7 {
		goto aJ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e8
	if e8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i7 = m.G27
	if i6 == i7 {
		goto cC
	}
	fd = b + 16
	aH = t
	bS = 0
	fe = -2147483648
cD:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	fg = Fn8678(m, aH, fd, fe)
	a = m.M
	Fn8648(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ff
	fh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fh {
		goto aK
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fi
	if fi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if fg != 0 {
		bU = fg
		bV = c
		bW = aG
		goto aU
	}
	F = c
	G = e6
	H = aG
	goto c
cA:
	i5 = m.Env.PyObject_GetAttr(m, L, e4)
	a = m.M
	t = i5
	goto cB
cC:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = e9 + 1
cE:
	fa = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fa {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fa + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	fb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fb {
		goto aL
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fc
	if fc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	fd = b + 12
	aH = a1
	bS = a0
	fe = 1
	goto cD
bx:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8707(m, a3, fu, jt, ju)
	a = m.M
	fv = v
	goto by
}
func Fn9152(m *base.Module, l0 int32) int32 {
	a := m.M
	var eU, b, eV, bz, eW, eX, eY, bA, bB, au, aR, bC, bD, bE, bF, bG int32
	var bH, aS, eZ, e0, e1, e2, aT, bI, aU, bJ, e3, bK, aV, e4, bL, e5 int32
	var bM, bN, bO, bP, bQ, bR, bS, aW, p, av, bT, bU, aX, e6, e7, J int32
	var aw, y, e8, e9, bV, bW, fa, bX, bY, aY, ao, fb, fc, aZ, ax, a0 int32
	var a1, ay, az, a2, aA, a3, a4, fd, fe, bZ, b0, aB, ff, aC, b1, b2 int32
	var fg, b3, b4, b5, a5, fh, fi, fj, b6, fk, fl, a6, fm, fn, fo, fp int32
	var a7, fq, fr, b7, fs, ft, b8, fu, u, fv, z, b9, fw, ca, K, fx int32
	var fy, fz, cb, cc, cd, ce, cf, fA, r, cg, ch, aD, ci, L, fB, fC int32
	var fD, cj, ck, N, fE, fF, fG, cl, cm, cn, co, a8, fH, fI, fJ, s int32
	var cp, cq, aE, cr, O, fK, fL, fM, cs, ct, P, fN, fO, fP, cu, cv int32
	var cw, cx, aF, fQ, fR, fS, fT, n, a9, cy, cz, Q, cA, R, fU, fV int32
	var fW, cB, cC, S, fX, fY, fZ, cD, cE, T, f0, f1, f2, cF, cG, cH int32
	var cI, cJ, f3, f4, A, cK, f5, cL, U, f6, f7, f8, cM, cN, cO, cP int32
	var cQ, f9, ga, B, cR, gb, cS, V, gc, gd, ge, cT, cU, cV, cW, cX int32
	var gf, gg, C, cY, gh, cZ, W, gi, gj, gk, c0, c1, c2, c3, c4, gl int32
	var gm, X, ba, gn, c5, c6, aG, gp, gq, gr, gs, o, bb, c7, c8, Y int32
	var c9, Z, gt, gu, gv, da, db, aa, gw, gx, gy, dc, dd, ab, gz, gA int32
	var gB, de, df, dg, dh, di, gC, gD, ac, dj, gE, dk, dl, dm, gF, gG int32
	var ad, bc, gH, dn, do, dp, gI, gJ, D, dq, gK, dr, ae, gL, gM, gN int32
	var ds, dt, du, dv, dw, gO, gP, af, dx, gQ, dy, dz, dA, gR, gS, ag int32
	var bd, gT, dB, dC, be, gU, gV, gW, t, dD, dE, aH, dF, ah, gX, gY int32
	var gZ, dG, dH, ai, g0, g1, g2, dI, dJ, dK, dL, g3, g4, aj, dM, dN int32
	var g5, g6, g7, dO, dP, c, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int32
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var ak, dQ, dR, iB, iC, iD, dS, dT, al, dU, dV, iE, iF, iG, dW, dX int32
	var j, k, f, g, h, dY, dZ, d0, d1, d2, iH, iI, iJ, bf, bg, d3 int32
	var d4, e, d, iK, iL, iM, iN, iO, ap, aq, iP, aI, d5, iQ, aJ, bh int32
	var ar, bi, bj, bk, iR, iS, iT, iU, iV, d6, d7, bl, d8, iW, aK, d9 int32
	var v, bm, E, ea, q, eb, ec, bn, ed, ee, ef, eg, eh, ei, iX, iY int32
	var ej, ek, el, am, an, i, aL, em, en, eo, ep, eq, er, iZ, F, aM int32
	var es, et, i0, w, eu, i1, aN, bo, as, bp, bq, br, i2, ev, ew, at int32
	var bs, i3, bt, ex, ey, ez, G, i4, i5, eA, bu, bv, i6, x, aO, bw int32
	var aP, eB, eC, bx, H, eD, eE, eF, eG, eH, i7, i8, eI, i9, eJ, eK int32
	var l, ja, jb, eL, I, jc, eM, eN, eO, eP, eQ, jd, aQ, je, eR, eS int32
	var jf, jg, eT, by int32
	var jh, ji, jj, jk, jl, jm, jn, jo int64
	_, _, _ = e3, iY, jc
	eU = m.G0
	b = eU - 416
	m.G0 = b
	eV = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[166])))
	if bz == 0 {
		goto ah
	}
	if bz != l0 {
		goto ai
	}
	by = 0
o:
	m.G0 = b + 416
	return by
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bA + 1
aj:
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[166]))) = l0
	au = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[167]))) = au
	aR = 0
	if au != 0 {
		goto ak
	}
	e = aR
	d = 1
a:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[166])))
	if iL == 0 {
		goto al
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[167])))
	if e^1|base.B2i32(iN == 0) != 0 {
		goto e
	}
	iO = m.G1
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[168])))
	if aq == 0 {
		goto g
	}
	iP = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[169])))
	if aI < 1 {
		goto p
	}
	d5 = aI + -1
	iQ = *(*int32)(unsafe.Add(a, uint32(aq+d5<<3)+4))
	if iQ < d {
		goto g
	}
	if aI == 1 {
		goto p
	}
	aJ = 0
	bh = d5
am:
	ar = int32(uint32(bh-aJ)>>1) + aJ
	bi = *(*int32)(unsafe.Add(a, uint32(aq+ar<<3)+4))
	if d < bi {
		bj = aJ
		bk = ar
		goto an
	}
	if d <= bi {
		bl = ar
		goto ao
	}
	bj = ar + 1
	bk = bh
an:
	if bj < bk {
		aJ = bj
		bh = bk
		goto am
	}
	d6 = ar
	d7 = bi
ap:
	bl = d6 + base.B2i32(d7 < d)
ao:
	if aI <= bl {
		goto g
	}
	d8 = aq + bl<<3
	iW = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	if iW != d {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d9 {
		l = aK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d9 + 1
	l = aK
d:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[167])))
	eL = 0
	I = m.Env.PyFrame_New(m, ap, l, jb, eL)
	a = m.M
	if I == eL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = d
	jc = m.Env.PyTraceBack_Here(m, I)
	a = m.M
aq:
	eM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eM {
		goto q
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eN
	if eN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if I == 0 {
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eO {
		goto e
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eP
	if eP != 0 {
		goto e
	}
	eQ = I
ar:
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
e:
	jd = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[166])))
	if aQ == 0 {
		goto f
	}
	je = m.G1
	*(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[166]))) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eR {
		goto f
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eS
	if eS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
f:
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[166])))
	if jg != 0 {
		goto as
	}
	eT = -1
at:
	by = eT
	goto o
ai:
	eW = m.G1
	eX = m.G6
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	m.Env.PyErr_SetString(m, eY, eW+122121)
	a = m.M
	by = -1
	goto o
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bC + 1
au:
	bD = m.G1
	bE = m.Env.PyImport_AddModuleRef(m, bD+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[170]))) = bE
	if bE == 0 {
		e = aR
		d = 1
		goto a
	}
	bF = m.G1
	bG = m.Env.PyImport_AddModuleRef(m, bF+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[171]))) = bG
	if bG == 0 {
		e = aR
		d = 1
		goto a
	}
	bH = 0
	aS = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[166])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[170])))
	e1 = m.Env.PyObject_SetAttrString(m, eZ, aS+93996, e0)
	a = m.M
	if !(bH <= e1) {
		e = bH
		d = 1
		goto a
	}
	e2 = m.G7
	aT = *(*int32)(unsafe.Add(a, uint32(e2)))
	if aT&-65536 == 51314688 {
		goto av
	}
	bI = 16
	*(*int32)(unsafe.Add(a, uint32(b+bI))) = int32(uint32(aT) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(aT)>>(uint(bI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU + 113844
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU + 53884
	bJ = b + 32
	e3 = m.Env.PyOS_snprintf(m, bJ, int32(200), aU+71310, b)
	a = m.M
	bK = 1
	aV = 0
	e4 = m.Env.PyErr_WarnEx(m, aV, bJ, bK)
	a = m.M
	if e4 < aV {
		e = aV
		d = bK
		goto a
	}
av:
	bL = 0
	e5 = m.G1
	bM = m.Env.PyTuple_New(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[172]))) = bM
	if bM == 0 {
		e = bL
		d = 1
		goto a
	}
	bN = 0
	bO = m.G1
	bP = m.Env.PyBytes_FromStringAndSize(m, bO+122704, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[173]))) = bP
	if bP == 0 {
		e = bN
		d = 1
		goto a
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyUnicode_FromStringAndSize(m, bR+122704, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[174]))) = bS
	if bS == 0 {
		e = bQ
		d = 1
		goto a
	}
	aW = 0
	p = m.Env.PyBytes_FromStringAndSize(m, aW, int32(1413))
	a = m.M
	if p == aW {
		e = aW
		d = 1
		goto a
	}
	av = p + 16
	bT = 0
	bU = bT
	aX = bT
aw:
	e6 = m.G1
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6+647456+aX))))
	J = bU
	aw = e7 | 65280
	y = aX + 1
ax:
	if aw&1 == 0 {
		goto ay
	}
	e8 = m.G1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8+647456+y))))
	*(*uint8)(unsafe.Add(a, uint32(av+J))) = uint8(e9)
	bV = 1
	ay = J + bV
	az = y + bV
az:
	if 1413 <= uint32(ay) {
		goto aA
	}
	if aw&512 == 0 {
		bU = ay
		aX = az
		goto aw
	}
	J = ay
	aw = int32(uint32(aw) >> 1)
	y = az
	goto ax
aA:
	if az != 890 {
		goto aB
	}
	a2 = 0
	aA = a2
	a3 = a2
	a4 = a2
aC:
	fd = m.G1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+646960+aA))))
	bZ = fe & 31
	b0 = 0
	aB = m.Env.PyUnicode_DecodeUTF8(m, av+a3, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	if aB == b0 {
		aC = aB
		goto r
	}
	if uint32(a4) < 2 {
		aC = aB
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = ff
r:
	if aC != 0 {
		goto aD
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	e = 0
	d = 1
	goto a
ay:
	bW = y + 2
	fa = m.G1
	bX = fa + 647456 + y
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	aY = bY & 255
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bX+1))))
	if bY <= -1 {
		goto aE
	}
	aZ = bW
	ax = ao
	a0 = aY
s:
	a1 = ax + 3
	if a1 == 0 {
		goto aF
	}
	base.MemoryCopy(m, av+J, av+(J-(a0+ax))+-3, a1)
aF:
	ay = a1 + J
	az = aZ
	goto az
aE:
	if !(base.I32_extend8_s(ao) < 0) {
		aZ = bW
		ax = ao & 31
		a0 = ao<<2&384 + aY
		goto s
	}
	fb = m.G1
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb+647456+y+2))))
	aZ = y + 3
	ax = fc
	a0 = ao<<7&16256 + aY
	goto s
aB:
	iH = m.G1
	iI = m.G6
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.Env.PyErr_SetString(m, iJ, iH+70322)
	a = m.M
	bf = 0
	bg = 1
	d3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d3 {
		e = bf
		d = bg
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d4
	if d4 != 0 {
		e = bf
		d = bg
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = bf
	d = bg
	goto a
aG:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto t
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	a5 = 24
aH:
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh+988564+a5)))
	fj = m.Env.PyObject_Hash(m, fi)
	a = m.M
	if fj == -1 {
		goto i
	}
	b6 = a5 + 4
	if b6 != 508 {
		a5 = b6
		goto aH
	}
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[175])))
	if fl == 0 {
		goto aI
	}
	a6 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[166])))
	fn = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[176])))
	fo = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[177])))
	fp = m.Env.PyObject_SetAttr(m, fm, fn, fo)
	a = m.M
	if fp < 0 {
		goto h
	}
aI:
	a7 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a7 == 0 {
		goto h
	}
	fq = m.G1
	fr = m.Env.PyDict_GetItemString(m, a7, fq+113844)
	a = m.M
	if fr != 0 {
		goto aJ
	}
	b7 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[166])))
	ft = m.Env.PyDict_SetItemString(m, a7, b7+113844, fs)
	a = m.M
	if ft < 0 {
		goto h
	}
aJ:
	b8 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fu
	u = 1
	fv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[179])))
	z = Fn9153(m, fv, b+32, u)
	a = m.M
	if z != 0 {
		goto aK
	}
	e = u
	d = 2
	goto a
aD:
	fg = m.G1
	*(*int32)(unsafe.Add(a, uint32(fg+988564+aA+24))) = aC
	b3 = a4 + 1
	if b3 != 121 {
		aA = aA + 4
		a3 = a3 + bZ
		a4 = b3
		goto aC
	}
	goto aG
h:
	d2 = 1
	e = d2
	d = d2
	goto a
aK:
	b9 = 2
	fw = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[178])))
	K = Fn9154(m, z, ca)
	a = m.M
	if K == 0 {
		j = b9
		k = z
		goto c
	}
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[167])))
	fz = m.Env.PyDict_SetItem(m, fy, ca, K)
	a = m.M
	if fz < 0 {
		f = b9
		g = K
		h = z
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cb {
		goto u
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cc
	if cc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	cf = m.G1
	jh = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jh
	fA = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[181])))
	r = Fn9153(m, fA, b+32, 2)
	a = m.M
	if r != 0 {
		goto aL
	}
	e = u
	d = 3
	goto a
b:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if g == 0 {
		e = u
		d = f
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		e = u
		d = f
		goto a
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		e = u
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = u
	d = f
	goto a
c:
	f = j
	g = 0
	h = k
	goto b
aL:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[182])))
	aD = 3
	ci = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[180])))
	L = Fn9154(m, r, ci)
	a = m.M
	if L == 0 {
		j = aD
		k = r
		goto c
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[167])))
	fD = m.Env.PyDict_SetItem(m, fC, ci, L)
	a = m.M
	if fD < 0 {
		f = aD
		g = L
		h = r
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto x
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	N = Fn9154(m, r, ch)
	a = m.M
	if N == 0 {
		j = aD
		k = r
		goto c
	}
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[167])))
	fG = m.Env.PyDict_SetItem(m, fF, ch, N)
	a = m.M
	if fG < 0 {
		f = aD
		g = N
		h = r
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	a8 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[185])))
	s = Fn9153(m, fJ, b+32, 2)
	a = m.M
	if s == 0 {
		e = u
		d = 4
		goto a
	}
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[184])))
	aE = 4
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[183])))
	O = Fn9154(m, s, cr)
	a = m.M
	if O == 0 {
		j = aE
		k = s
		goto c
	}
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[167])))
	fM = m.Env.PyDict_SetItem(m, fL, cr, O)
	a = m.M
	if fM < 0 {
		f = aE
		g = O
		h = s
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	P = Fn9154(m, s, cq)
	a = m.M
	if P == 0 {
		j = aE
		k = s
		goto c
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[167])))
	fP = m.Env.PyDict_SetItem(m, fO, cq, P)
	a = m.M
	if fP < 0 {
		f = aE
		g = P
		h = s
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aF = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[189])))
	n = Fn9153(m, fT, b+32, 3)
	a = m.M
	if n == 0 {
		e = u
		d = 5
		goto a
	}
	a9 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[188])))
	cz = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[187])))
	Q = 5
	cA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[186])))
	R = Fn9154(m, n, cA)
	a = m.M
	if R == 0 {
		j = Q
		k = n
		goto c
	}
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[167])))
	fW = m.Env.PyDict_SetItem(m, fV, cA, R)
	a = m.M
	if fW < 0 {
		f = Q
		g = R
		h = n
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	S = Fn9154(m, n, cz)
	a = m.M
	if S == 0 {
		j = Q
		k = n
		goto c
	}
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[167])))
	fZ = m.Env.PyDict_SetItem(m, fY, cz, S)
	a = m.M
	if fZ < 0 {
		f = Q
		g = S
		h = n
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto E
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	T = Fn9154(m, n, cy)
	a = m.M
	if T == 0 {
		j = Q
		k = n
		goto c
	}
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[167])))
	f2 = m.Env.PyDict_SetItem(m, f1, cy, T)
	a = m.M
	if f2 < 0 {
		f = Q
		g = T
		h = n
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		goto G
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	cJ = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[191])))
	A = Fn9153(m, f4, b+32, 1)
	a = m.M
	if A == 0 {
		e = 1
		d = 6
		goto a
	}
	cK = 6
	f5 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[190])))
	U = Fn9154(m, A, cL)
	a = m.M
	if U == 0 {
		j = cK
		k = A
		goto c
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[167])))
	f8 = m.Env.PyDict_SetItem(m, f7, cL, U)
	a = m.M
	if f8 < 0 {
		f = cK
		g = U
		h = A
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cM {
		goto H
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cN
	if cN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cO {
		goto I
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	cQ = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[193])))
	B = Fn9153(m, ga, b+32, 1)
	a = m.M
	if B == 0 {
		e = 1
		d = 7
		goto a
	}
	cR = 7
	gb = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[192])))
	V = Fn9154(m, B, cS)
	a = m.M
	if V == 0 {
		j = cR
		k = B
		goto c
	}
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[167])))
	ge = m.Env.PyDict_SetItem(m, gd, cS, V)
	a = m.M
	if ge < 0 {
		f = cR
		g = V
		h = B
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cT {
		goto J
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cU
	if cU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
J:
	cV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cV {
		goto K
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	if cW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	cX = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[195])))
	C = Fn9153(m, gg, b+32, 1)
	a = m.M
	if C == 0 {
		e = 1
		d = 8
		goto a
	}
	cY = 8
	gh = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[194])))
	W = Fn9154(m, C, cZ)
	a = m.M
	if W == 0 {
		j = cY
		k = C
		goto c
	}
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[167])))
	gk = m.Env.PyDict_SetItem(m, gj, cZ, W)
	a = m.M
	if gk < 0 {
		f = cY
		g = W
		h = C
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c0 {
		goto L
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c1
	if c1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		goto M
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c3
	if c3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	c4 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[197])))
	X = Fn9153(m, gm, b+32, 1)
	a = m.M
	if X == 0 {
		e = 1
		d = 9
		goto a
	}
	ba = 0
	gn = Fn9155(m, X)
	a = m.M
	if !(ba <= gn) {
		f = 9
		g = ba
		h = X
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c6
	if c6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	aG = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[201])))
	o = Fn9153(m, gs, b+32, 3)
	a = m.M
	if o == 0 {
		e = 1
		d = 10
		goto a
	}
	bb = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[200])))
	c8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[199])))
	Y = 10
	c9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[198])))
	Z = Fn9154(m, o, c9)
	a = m.M
	if Z == 0 {
		f = Y
		g = ba
		h = o
		goto b
	}
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[167])))
	gv = m.Env.PyDict_SetItem(m, gu, c9, Z)
	a = m.M
	if !(0 <= gv) {
		f = Y
		g = Z
		h = o
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < da {
		goto O
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = db
	if db != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	aa = Fn9154(m, o, c8)
	a = m.M
	if aa == 0 {
		j = Y
		k = o
		goto c
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[167])))
	gy = m.Env.PyDict_SetItem(m, gx, c8, aa)
	a = m.M
	if gy < 0 {
		f = Y
		g = aa
		h = o
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dc {
		goto P
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dd
	if dd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
P:
	ab = Fn9154(m, o, c7)
	a = m.M
	if ab == 0 {
		j = Y
		k = o
		goto c
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[167])))
	gB = m.Env.PyDict_SetItem(m, gA, c7, ab)
	a = m.M
	if gB < 0 {
		f = Y
		g = ab
		h = o
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < de {
		goto Q
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = df
	if df != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto R
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	di = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[202])))
	ac = Fn9153(m, gD, b+32, 1)
	a = m.M
	if ac == 0 {
		e = 1
		d = 11
		goto a
	}
	dj = 0
	gE = Fn9155(m, ac)
	a = m.M
	if !(dj <= gE) {
		f = 11
		g = dj
		h = ac
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dk {
		goto S
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dl
	if dl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	dm = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[203])))
	ad = Fn9153(m, gG, b+32, 1)
	a = m.M
	if ad == 0 {
		e = 1
		d = 12
		goto a
	}
	bc = 0
	gH = Fn9155(m, ad)
	a = m.M
	if !(bc <= gH) {
		f = 12
		g = bc
		h = ad
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dn {
		goto T
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = do
	if do != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	dp = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[205])))
	D = Fn9153(m, gJ, b+32, 1)
	a = m.M
	if D == 0 {
		e = 1
		d = 13
		goto a
	}
	dq = 13
	gK = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[204])))
	ae = Fn9154(m, D, dr)
	a = m.M
	if ae == 0 {
		f = dq
		g = bc
		h = D
		goto b
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[167])))
	gN = m.Env.PyDict_SetItem(m, gM, dr, ae)
	a = m.M
	if !(0 <= gN) {
		f = dq
		g = ae
		h = D
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ds {
		goto U
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dt
	if dt != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto V
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	if dv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	dw = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[206])))
	af = Fn9153(m, gP, b+32, 1)
	a = m.M
	if af == 0 {
		e = 1
		d = 14
		goto a
	}
	dx = 0
	gQ = Fn9155(m, af)
	a = m.M
	if !(dx <= gQ) {
		f = 14
		g = dx
		h = af
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	dA = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[207])))
	ag = Fn9153(m, gS, b+32, 1)
	a = m.M
	if ag == 0 {
		e = 1
		d = 15
		goto a
	}
	bd = 0
	gT = Fn9155(m, ag)
	a = m.M
	if !(bd <= gT) {
		f = 15
		g = bd
		h = ag
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dB {
		goto X
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dC
	if dC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	be = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[210])))
	t = Fn9153(m, gW, b+32, 2)
	a = m.M
	if t == 0 {
		e = 1
		d = 16
		goto a
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[209])))
	aH = 16
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[208])))
	ah = Fn9154(m, t, dF)
	a = m.M
	if ah == 0 {
		f = aH
		g = bd
		h = t
		goto b
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[167])))
	gZ = m.Env.PyDict_SetItem(m, gY, dF, ah)
	a = m.M
	if !(0 <= gZ) {
		f = aH
		g = ah
		h = t
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dG {
		goto Y
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dH
	if dH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	ai = Fn9154(m, t, dE)
	a = m.M
	if ai == 0 {
		j = aH
		k = t
		goto c
	}
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[167])))
	g2 = m.Env.PyDict_SetItem(m, g1, dE, ai)
	a = m.M
	if g2 < 0 {
		f = aH
		g = ai
		h = t
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dI {
		goto Z
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dJ
	if dJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dK {
		goto aa
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dL
	if dL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[208])))
	aj = Fn9156(m, g4)
	a = m.M
	if aj == 0 {
		e = 1
		d = 18
		goto a
	}
	dM = 0
	dN = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[167])))
	g6 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[211])))
	g7 = m.Env.PyDict_SetItem(m, g5, g6, aj)
	a = m.M
	if !(dM <= g7) {
		f = 18
		g = dM
		h = aj
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dO {
		goto ab
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dP
	if dP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	c = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g8
	ji = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ji
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ht
	jj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jj
	hu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = il
	im = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = im
	in = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = in
	io = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = is
	it = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = iA
	ak = Fn9157(m, b+32, 94)
	a = m.M
	if ak == 0 {
		e = 1
		d = 22
		goto a
	}
	dQ = 0
	dR = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[167])))
	iC = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[288])))
	iD = m.Env.PyDict_SetItem(m, iB, iC, ak)
	a = m.M
	if !(dQ <= iD) {
		f = 22
		g = dQ
		h = ak
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dS {
		goto ac
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dT
	if dT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		goto h
	}
	dU = 0
	dV = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[167])))
	iF = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[289])))
	iG = m.Env.PyDict_SetItem(m, iE, iF, al)
	a = m.M
	if !(dU <= iG) {
		f = 1
		g = dU
		h = al
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dW {
		goto f
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dX
	if dX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+88)) = bm
	if v == bm {
		goto aM
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ea {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ea + 1
aN:
	q = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if q == 0 {
		goto ad
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eb {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eb + 1
ad:
	ec = m.G1
	bn = m.Env.PyCode_NewEmpty(m, ec+4175, ec+113839, d)
	a = m.M
	if bn != 0 {
		goto aO
	}
	ed = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ed {
		goto ae
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ee
	if ee != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto af
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	if q == 0 {
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eh {
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ei
	if ei == 0 {
		eQ = q
		goto ar
	}
	goto e
p:
	iV = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d6 = 0
	d7 = iV
	goto ap
al:
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR != 0 {
		goto f
	}
	iS = m.G1
	iT = m.G3
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetString(m, iU, iS+113839)
	a = m.M
	goto f
j:
	aL = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	*(*int32)(unsafe.Add(a, uint32(ap)+88)) = v
	if aL == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = en
	if en != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
k:
	if an == 0 {
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eo {
		goto l
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ep
	if ep != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	if am == 0 {
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eq {
		goto m
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = er
	if er != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	iZ = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[168])))
	if F != 0 {
		goto aP
	}
	aM = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if aM == 0 {
		l = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aM))) = i
	es = m.G1
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[168]))) = aM
	*(*int64)(unsafe.Add(a, uint32(es)+uint32(_consts[169]))) = 274877906945
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < et {
		l = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = et + 1
	l = i
	goto d
aM:
	ej = 0
	ek = m.G1
	el = m.Env.PyCode_NewEmpty(m, ek+4175, ek+113839, d)
	a = m.M
	if el == ej {
		goto e
	}
	am = ej
	an = bm
	i = el
	goto j
aO:
	iX = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if iX == q {
		am = q
		an = E
		i = bn
		goto j
	}
	iY = m.Env.PyException_SetTraceback(m, v, q)
	a = m.M
	am = q
	an = E
	i = bn
	goto j
aP:
	i0 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[169])))
	if w < 1 {
		goto ag
	}
	eu = w + -1
	i1 = *(*int32)(unsafe.Add(a, uint32(F+eu<<3)+4))
	if i1 < d {
		G = w
		goto n
	}
	if w == 1 {
		goto ag
	}
	aN = 0
	bo = eu
aQ:
	as = int32(uint32(bo-aN)>>1) + aN
	bp = *(*int32)(unsafe.Add(a, uint32(F+as<<3)+4))
	if d < bp {
		bq = aN
		br = as
		goto aR
	}
	if d <= bp {
		at = as
		goto aS
	}
	bq = as + 1
	br = bo
aR:
	if bq < br {
		aN = bq
		bo = br
		goto aQ
	}
	ev = as
	ew = bp
aT:
	at = ev + base.B2i32(ew < d)
aS:
	if w <= at {
		G = at
		goto n
	}
	bs = F + at<<3
	i3 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if i3 != d {
		G = at
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = i
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ex {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ex + 1
aU:
	ey = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ey {
		l = i
		goto d
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ez
	if ez != 0 {
		l = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	l = i
	goto d
n:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[290])))
	if w != i5 {
		x = w
		aO = F
		goto aV
	}
	eA = w + 64
	bu = m.Env.PyMem_Realloc(m, F, eA<<3)
	a = m.M
	if bu == 0 {
		l = i
		goto d
	}
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[290]))) = eA
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[168]))) = bu
	i6 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[169])))
	x = i6
	aO = bu
aV:
	if x <= G {
		eI = x
		goto aW
	}
	bw = (x - G) & 3
	if bw == 0 {
		bx = x
		goto aX
	}
	aP = x<<3 + aO + -8
	eB = bw
aY:
	jk = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(aP+8))) = jk
	eC = eB + -1
	if eC != 0 {
		aP = aP + -8
		eB = eC
		goto aY
	}
	bx = x - bw
aX:
	if 4294967292 < uint32(G-x) {
		goto aZ
	}
	H = bx<<3 + aO + -32
	eD = bx
a0:
	eE = H + 24
	jl = *(*int64)(unsafe.Add(a, uint32(eE)))
	*(*int64)(unsafe.Add(a, uint32(H+32))) = jl
	eF = H + 16
	jm = *(*int64)(unsafe.Add(a, uint32(eF)))
	eG = H + 8
	jn = *(*int64)(unsafe.Add(a, uint32(eG)))
	*(*int64)(unsafe.Add(a, uint32(eF))) = jn
	*(*int64)(unsafe.Add(a, uint32(eE))) = jm
	jo = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(eG))) = jo
	eH = eD + -4
	if G < eH {
		H = H + -32
		eD = eH
		goto a0
	}
aZ:
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[169])))
	eI = i8
aW:
	i9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[169]))) = eI + 1
	eJ = aO + G<<3
	*(*int32)(unsafe.Add(a, uint32(eJ))) = i
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = d
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eK {
		l = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eK + 1
	l = i
	goto d
ag:
	i2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ev = 0
	ew = i2
	goto aT
as:
	eT = 0
	goto at
}
