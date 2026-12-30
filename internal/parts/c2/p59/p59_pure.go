//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p58"
	"unsafe"
)

func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gq, b, ar, gr, as, a8, bU, a9, bV, ba, bW, bb, bX, bc, bY, gs int32
	var gt, bd, bZ, be, bf, bg, b0, b1, bh, bi, b2, gu, b3, b4, gv, gw int32
	var bj, b5, bk, b6, gx, b7, gy, gz, b8, gA, b9, gB, ca, at, cb, gC int32
	var au, cc, av, cd, gD, aw, ce, ax, cf, gE, cg, gF, ch, ay, ci, bl int32
	var cj, bm, gG, ck, cl, bn, D, E, gH, gI, gJ, gK, cm, F, az, cn int32
	var co, aA, cp, cq, cr, aB, cs, bo, bp, bq, br, ct, bs, cu, gL, cv int32
	var gM, cw, cx, gN, aC, cy, cz, gO, aD, cA, cB, gP, cC, gQ, cD, P int32
	var Q, R, S, cE, j, bt, gR, cF, gS, cG, gT, T, gU, cH, cI, gV int32
	var gW, gX, gY, n, gZ, cJ, cK, v, g0, cL, cM, cN, c, g1, cO, cP int32
	var w, cQ, cR, cS, aE, g2, x, cT, g3, aF, bu, cU, cV, cW, cX, U int32
	var cY, cZ, G, bv, V, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, W int32
	var g4, bw, y, g5, da, bx, db, by, dc, g6, aG, e, f, g7, dd, g8 int32
	var de, g9, ha, k, hb, hc, hd, he, df, dg, hf, hg, bz, dh, di, hh int32
	var hi, dj, dk, dl, dm, dn, hj, do, hk, dp, hl, hm, o, bA, bB, hn int32
	var dq, ho, dr, hp, hq, g, ds, dt, du, dv, hr, bC, hs, X, dw, dx int32
	var ht, hu, hv, dy, p, hw, hx, bD, bE, dz, dA, dB, dC, dD, H, z int32
	var dE, hy, A, dF, d, dG, dH, dI, dJ, dK, dL, dM, dN, dO, hz, hA int32
	var hB, hC, hD, hE, hF, hG, Y, dP, dQ, dR, dS, bF, hH, bG, dT, dU int32
	var Z, hI, hJ, hK, aH, bH, dV, dW, dX, dY, aa, dZ, d0, d1, hL, aI int32
	var d2, d3, bI, d4, d5, d6, d7, d8, d9, hM, bJ, hN, ab, ea, eb, hO int32
	var hP, hQ, ec, bK, ed, t, hR, hS, aJ, bL, ee, ef, eg, eh, B, ac int32
	var ei, ej, hT, u, ek, el, em, en, eo, ep, eq, er, es, et, hU, eu int32
	var h, hV, ev, hW, hX, i, hY, hZ, ew, aK, ex, h0, ey, h1, h2, h3 int32
	var bM, aL, ez, eA, eB, eC, eD, I, ad, eE, aM, eF, eG, eH, eI, eJ int32
	var eK, h4, eL, h5, eM, h6, h7, h8, eN, h9, ia, ib, ic, J, eO, eP int32
	var eQ, eR, eS, bN, eT, eU, eV, eW, ae, af, bO, ag, ah, ai, aj, ak int32
	var eX, al, am, eY, an, eZ, aN, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var bP, bQ, C, ao, e9, aO, fa, fb, fc, fd, fe, aP, ff, fg, fh, K int32
	var L, N, O, id, fi, ie, ig, ih, fj, ii, ij, ik, il, l, fk, fl int32
	var fm, fn, im, in, io, ip, iq, bR, fo, fp, ir, bS, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, aQ, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, aR, fK, fL, fM, fN, fO, fP, q, aS, fQ, fR, fS, aT, fT, fU int32
	var aU, fV, fW, fX, r, s, fY, fZ, aV, f0, f1, aW, f2, f3, aX, f4 int32
	var f5, aY, f6, f7, aZ, f8, f9, a0, ga, gb, ap, a1, is, it, iu, a2 int32
	var gc, gd, a3, ge, gf, a4, gg, gh, a5, gi, gj, a6, gk, gl, a7, gm int32
	var gn, gp, aq int32
	var bT, iv, iw, ix int64
	_, _, _ = gU, gX, iu
	gq = m.G0
	b = gq - 144
	m.G0 = b
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	ar = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gr
	iv = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto g
	}
	if as == 0 {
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
		goto ad
	case 5:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 40200
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 27185
	gU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aY
	}
	cH = T + 6388
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 2 {
		goto a0
	}
	cI = 5
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, T+122245, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gg {
		goto m
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gh
	if gh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gi {
		goto n
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj
	if gj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto o
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gk {
		goto o
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gl
	if gl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto p
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gm {
		goto p
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gn
	if gn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	gp = m.G1
	Fn750(m, gp+40024, 633, gp+3987)
	a = m.M
	aq = 0
i:
	m.G0 = b + 144
	return aq
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gc {
		goto h
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gd
	if gd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 40200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 27185
	is = m.G10
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, a1+122245, b+32)
	a = m.M
	goto g
a2:
	ap = D + 2
	goto b
a3:
	ap = D + 3
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto a4
	}
	fS = 0
a5:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT == 0 {
		goto q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fT {
		goto q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU
	if fU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto r
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fV {
		goto r
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fW
	if fW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	fX = m.G1
	Fn750(m, fX+40024, 643, fX+3987)
	a = m.M
	r = 0
	s = fS
c:
	if s == 0 {
		goto s
	}
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto s
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aV == 0 {
		goto t
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f0 {
		goto t
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f1
	if f1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == 0 {
		goto u
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f2 {
		goto u
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f3
	if f3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto v
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto v
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f5
	if f5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f8 {
		goto x
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f9
	if f9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		aq = r
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ga {
		aq = r
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gb
	if gb != 0 {
		aq = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aq = r
	goto i
a6:
	gY = m.Env.PyObject_GetAttr(m, j, cF)
	a = m.M
	n = gY
	goto ae
j:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	gR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[4])))
	gS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if cG == bt {
		goto a6
	}
	gT = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, j, cF)
	a = m.M
	n = gT
	goto ae
Y:
	F = 0
	switch l2 + -2 {
	case 0:
		bo = F
		bp = F
		bq = F
		goto af
	case 1:
		cq = F
		cr = F
		goto ag
	case 2:
		co = F
		goto ah
	case 3:
		goto a7
	default:
		goto aX
	}
Z:
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+87)))
	if gt&4 == 0 {
		goto a8
	}
	bd = l2 << 2
	bZ = l1 + bd
	be = b + 64 + bd
	bf = 0
a9:
	bg = bf << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(l3+16+bg)))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if b1 == 0 {
		goto ba
	}
	bh = be + 4
	bi = b + 96 + bd
	b2 = b1
bb:
	gu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gu == b0 {
		goto bc
	}
	b3 = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if b4 != 0 {
		bh = bh + b3
		bi = bi + b3
		b2 = b4
		goto bb
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gv = m.G1
	gw = Fn797(m, b0, b+64, be, b+140, gv+40200)
	a = m.M
	switch gw + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto bd
	}
ai:
	b7 = bf + 1
	if b7 != as {
		bf = b7
		goto a9
	}
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b8 != 0 {
		at = b8
		goto bf
	}
	gA = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < b9 {
		goto bg
	}
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gB))) = b9 + 1
bg:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	at = ca
bf:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cb != 0 {
		av = cb
		goto bh
	}
	gC = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[5])))
	cc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cc {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cc + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = au
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cd != 0 {
		ax = cd
		goto bj
	}
	gD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[5])))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = aw
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cf != 0 {
		ay = cf
		goto bl
	}
	gE = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < cg {
		goto bm
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(gF))) = cg + 1
bm:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	ay = ch
bl:
	if 1 < l2 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	ci = (2 - l2) & 3
	if ci == 0 {
		bn = l2
		goto bn
	}
	bl = l2
	cj = ci
	bm = b + 96 + l2<<2
bo:
	gG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gG == 0 {
		ap = bl
		goto b
	}
	ck = bl + 1
	cl = cj + -1
	if cl != 0 {
		bl = ck
		cj = cl
		bm = bm + 4
		goto bo
	}
	bn = ck
bn:
	if uint32(l2+1) < 3 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	D = bn
	E = b + 96 + bn<<2
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(E)))
	if gH == 0 {
		ap = D
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if gI != 0 {
		goto bq
	}
	ap = D + 1
	goto b
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bY + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	goto aa
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	goto ab
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	goto ac
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	goto ad
a8:
	gy = m.G1
	gz = Fn798(m, l3, b+64, b+96, l2, as, gy+40200, 1)
	a = m.M
	if gz < 0 {
		goto g
	}
	goto be
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b6 + 1
bw:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+96+gx<<2))) = bk
	goto ai
bc:
	bj = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b5 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	goto ai
bq:
	gJ = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if gJ == 0 {
		goto a2
	}
	gK = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if gK == 0 {
		goto a3
	}
	cm = D + 4
	if cm != 2 {
		D = cm
		E = E + 16
		goto bp
	}
	P = av
	Q = ax
	R = at
	S = ay
	goto j
af:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ct {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ct + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cu {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cu + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	if bq != 0 {
		cx = bq
		goto bA
	}
	gL = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cv {
		goto bB
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = cv + 1
bB:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = cw
bA:
	if bo != 0 {
		cz = bo
		goto bC
	}
	gN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[5])))
	cy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cy + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	cz = aC
bC:
	if bp != 0 {
		cB = bp
		goto bE
	}
	gO = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[5])))
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cA + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	cB = aD
bE:
	gP = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < cC {
		goto bG
	}
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cC + 1
bG:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	P = cz
	Q = cB
	R = cx
	S = cD
	goto j
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	bo = cq
	bp = cr
	bq = aB
	goto af
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	cq = aA
	cr = co
	goto ag
a7:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cn {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cn + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	co = az
	goto ah
aY:
	cH = T + 6849
	goto aZ
a0:
	cI = 2
	goto a1
a4:
	gZ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[6])))
	v = m.Env.X_PyType_Lookup(m, cJ, cK)
	a = m.M
	if v == 0 {
		goto bK
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(g0)+136))
	if cL != 0 {
		goto bL
	}
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		c = v
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cM + 1
	c = v
aj:
	g1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[7])))
	w = m.Env.X_PyType_Lookup(m, cO, cP)
	a = m.M
	if w == 0 {
		goto bM
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+136))
	if cR != 0 {
		goto bN
	}
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cS + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	x = w
	cT = cQ
bP:
	g3 = m.G27
	if cT == g3 {
		goto bQ
	}
	U = x
	cY = b + 68
	cZ = -2147483648
	G = 0
bR:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	V = Fn742(m, U, cY, cZ, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	if G == bv {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c4
	if V == c4 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto am
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	c9 = b + 64 | 4
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bw = g4
bS:
	y = *(*int32)(unsafe.Add(a, uint32(bw)))
	if y == 0 {
		goto bT
	}
	g5 = m.G5
	if y != g5 {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if da != 0 {
		bw = da
		goto bS
	}
	bx = 0
	aG = bx
	e = bx
	f = bx
bV:
	g7 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[8])))
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if de == 0 {
		goto bW
	}
	g9 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, j, dd)
	a = m.M
	k = g9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if k != 0 {
		goto bY
	}
	bP = 0
	bQ = 644
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	C = bP
	ao = 0
	e9 = bQ
bZ:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == 0 {
		goto A
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fa {
		goto A
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fb
	if fb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
A:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if ao == fc {
		goto B
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto B
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto C
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ff {
		goto C
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fg
	if fg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	fh = m.G1
	Fn750(m, fh+40024, e9, fh+3987)
	a = m.M
	Fn805(m, W, b+140, b+132, b+136)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if O == 0 {
		goto D
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(id)+64))
	if fi != 0 {
		goto b0
	}
	ie = m.Env.PyObject_Call(m, c, O, int32(0))
	a = m.M
	l = ie
ao:
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		goto ap
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fl
	if fl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto aq
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	if l == 0 {
		goto D
	}
	im = m.G22
	if l == im {
		goto ar
	}
	in = m.G21
	if l == in {
		goto ar
	}
	io = m.G5
	if l != io {
		goto b1
	}
ar:
	ip = m.G22
	bR = base.B2i32(l == ip)
b2:
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fo {
		goto as
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fp
	if fp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	if bR < 0 {
		goto D
	}
	if bR != 0 {
		goto b3
	}
	ir = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn806(m, ir, K, L, N)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
D:
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aG
	if aR == 0 {
		goto E
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fK {
		goto E
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fL
	if fL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fM {
		goto F
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fN
	if fN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if f == 0 {
		q = C
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fO {
		q = C
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if fP != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS == 0 {
		goto G
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	fS = q
	goto a5
at:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		goto H
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e0 {
		goto H
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e1
	if e1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e2
	if al == e2 {
		goto I
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e3 {
		goto I
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e4
	if e4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto J
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto K
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	C = eY
	ao = eX
	e9 = eZ
	goto bZ
d:
	eX = ag
	al = ah
	am = ai
	eY = 0
	an = aj
	eZ = ak
	goto at
e:
	bO = 0
	ag = bO
	ah = bO
	ai = ae
	aj = bO
	ak = af
	goto d
au:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto av
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	if dj == dm {
		goto b4
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dn
	hj = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[8])))
	hk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if dp == dn {
		goto b5
	}
	hl = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, j, do)
	a = m.M
	o = hl
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	bA = 0
	bB = 645
	if o == bA {
		ae = bA
		af = bB
		goto e
	}
	hn = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[9])))
	ho = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dr == 0 {
		goto b7
	}
	hp = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, o, dq)
	a = m.M
	g = hp
b8:
	if g == 0 {
		ae = bA
		af = bB
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ds {
		goto aw
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dt
	if dt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = du
	dv = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[10])))
	bC = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[11])))
	hs = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bC, hs)
	a = m.M
	if X == du {
		goto b9
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dw {
		p = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dw + 1
	p = X
ax:
	hw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hx = m.G27
	if hw == hx {
		goto ca
	}
	dD = -2147483648
	H = p
	z = 0
	dE = b + 68
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	hy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[12])))
	if A == 0 {
		dN = H
		dO = z
		goto cc
	}
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dF {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dF + 1
cd:
	d = m.Env.PyObject_Vectorcall(m, H, dE, dD, A)
	a = m.M
	if z == 0 {
		goto L
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto L
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto ay
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	if d != 0 {
		goto ce
	}
	dM = 0
	dN = dM
	dO = dM
cc:
	ag = g
	ah = 0
	ai = dN
	aj = dO
	ak = 650
	goto d
aA:
	q = 0
	goto a
bK:
	hh = m.G4
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetObject(m, hi, cK)
	a = m.M
	goto aA
bL:
	cN = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cJ)
	a = m.M
	if cN == 0 {
		goto aA
	}
	c = cN
	goto aj
z:
	bz = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		q = bz
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		q = bz
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bz
	goto a
bM:
	hf = m.G4
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetObject(m, hg, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto z
bN:
	aE = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	if aE == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	x = aE
	cT = g2
	goto bP
bQ:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cU + 1
cf:
	cV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto aB
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	U = aF
	cY = b + 64
	cZ = 1
	G = bu
	goto bR
bU:
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = db + 1
ch:
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dc {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dc + 1
ci:
	g6 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aG = y
	e = by
	f = g6
	goto bV
bW:
	ha = m.Env.PyObject_GetAttr(m, j, dd)
	a = m.M
	k = ha
	goto bX
bY:
	hb = m.G22
	if k == hb {
		goto aC
	}
	hc = m.G21
	if k == hc {
		goto aC
	}
	hd = m.G5
	if k != hd {
		goto cj
	}
aC:
	he = m.G22
	dj = base.B2i32(k == he)
	goto au
cj:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if df <= dg {
		dj = dg
		goto au
	}
	ae = df
	af = 644
	goto e
aD:
	eW = 0
	ag = eT
	ah = eW
	ai = eU
	aj = eW
	ak = eV
	goto d
aE:
	eT = g
	eU = 0
	eV = 650
	goto aD
aF:
	bN = 0
	eX = bN
	al = bN
	am = eS
	eY = h
	an = bN
	eZ = 655
	goto at
M:
	eE = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aG
	if aM == 0 {
		goto N
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto N
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if f == 0 {
		goto P
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto P
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	h4 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[13])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(h5)+64))
	if eM != 0 {
		goto ck
	}
	h6 = m.Env.PyObject_Call(m, c, eL, int32(0))
	a = m.M
	J = h6
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	if J != 0 {
		goto cl
	}
	q = I
	goto a
aI:
	hR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hS = m.G27
	if hR == hS {
		goto cm
	}
	B = 0
	ac = t
	ei = c9
	ej = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	hT = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		et = B
		goto co
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
cp:
	el = m.Env.PyObject_Vectorcall(m, ac, ei, ej, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = el
	if B == 0 {
		goto Q
	}
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < em {
		goto Q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eo {
		goto aJ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ep
	if ep != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto aK
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = es
	if es != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if el != 0 {
		goto cq
	}
	et = eq
co:
	eT = et
	eU = 0
	eV = 652
	goto aD
cr:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ed
	I = ed
	ad = d8
	goto M
b4:
	d9 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[10])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[15])))
	hN = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bJ, hN)
	a = m.M
	if ab == 0 {
		goto cs
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	t = ab
	goto aI
b5:
	hm = m.Env.PyObject_GetAttr(m, j, do)
	a = m.M
	o = hm
	goto b6
b7:
	hq = m.Env.PyObject_GetAttr(m, o, dq)
	a = m.M
	g = hq
	goto b8
b9:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto cu
	}
	ht = m.G13
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, dx, hu)
	a = m.M
	if hv == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	dy = Fn752(m, bC)
	a = m.M
	if dy == 0 {
		goto aE
	}
	p = dy
	goto ax
ca:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dz + 1
cv:
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dA {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dA + 1
cw:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	dD = 1
	H = bD
	z = bE
	dE = b + 64
	goto cb
ce:
	hz = m.G5
	if d != hz {
		goto cx
	}
	hA = m.G1
	hB = m.G10
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+61584)
	a = m.M
	hD = m.G5
	dP = hD
cy:
	dQ = 0
	ag = g
	ah = dP
	ai = dQ
	aj = dQ
	ak = 650
	goto d
f:
	hI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = m.G27
	if hI == hJ {
		goto cz
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aa = g
	dZ = -2147483644
	d0 = hK
	d1 = c9
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	hL = m.Env.PyObject_VectorcallDict(m, aa, d1, dZ, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hL
	aI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aI == 0 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d4 {
		goto aM
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = d5
	if d5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d8 != 0 {
		goto cr
	}
	bP = 0
	bQ = 645
	goto an
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	hH = m.G9
	bG = Fn742(m, hH, b+68, -2147483647, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	if bG != 0 {
		goto cC
	}
	ag = g
	ah = d
	ai = bF
	aj = 0
	ak = bB
	goto d
cD:
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if dR <= 1073741823 {
		goto cE
	}
	Z = Y
	goto f
cx:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hF = m.G9
	if hE != hF {
		goto cB
	}
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	if hG == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
		Z = d
		goto f
	}
	Y = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	if Y != 0 {
		goto cD
	}
	dP = d
	goto cy
cE:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dS
	if dS != 0 {
		Z = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = Y
	goto f
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto aO
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	Z = bG
	goto f
cz:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV + 1
cF:
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dW {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW + 1
cG:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto aP
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	aa = bH
	dZ = 5
	d0 = aH
	d1 = b + 64
	goto cA
cs:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aQ
	}
	hO = m.G13
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, eb, hP)
	a = m.M
	if hQ != 0 {
		goto cH
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ae = ec
	af = 652
	goto e
aQ:
	bK = Fn752(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	if bK != 0 {
		t = bK
		goto aI
	}
	ae = 0
	af = 652
	goto e
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cm:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ee {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ee + 1
cI:
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ef + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	B = bL
	ac = aJ
	ei = b + 64
	ej = 3
	goto cn
cq:
	hU = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[16])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if ev == 0 {
		goto cK
	}
	hW = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, j, eu)
	a = m.M
	i = hW
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i != 0 {
		goto cM
	}
	bP = h
	bQ = 655
	goto an
cK:
	hX = m.Env.PyObject_GetAttr(m, j, eu)
	a = m.M
	i = hX
	goto cL
cM:
	hY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hZ = m.G28
	if hY != hZ {
		goto cN
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ew <= aK {
		goto aS
	}
	if aK <= ew>>1 {
		goto aS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ex + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(h0+aK<<2))) = h
k:
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto aT
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if eD <= 1073741823 {
		goto cP
	}
	I = h
	ad = h
	goto M
cN:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bM = 0
	aL = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483646), bM)
	a = m.M
	if aL == bM {
		eS = bM
		goto aF
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ez {
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	if eA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto k
aS:
	ey = 0
	h1 = m.Env.PyList_Append(m, i, h)
	a = m.M
	if ey <= h1 {
		goto k
	}
	eS = ey
	goto aF
cP:
	*(*int32)(unsafe.Add(a, uint32(h))) = eD + 1
	I = h
	ad = h
	goto M
ck:
	h7 = m.G1
	h8 = m.Env.Py_EnterRecursiveCall(m, h7+12537)
	a = m.M
	if h8 != 0 {
		goto aU
	}
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, c, eL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eN != 0 {
		J = eN
		goto aG
	}
	h9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h9 != 0 {
		goto aU
	}
	ia = m.G1
	ib = m.G16
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	m.Env.PyErr_SetString(m, ic, ia+50997)
	a = m.M
aU:
	J = 0
	goto aG
cl:
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(eQ <= 1073741823) {
		r = ad
		s = I
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eR
	if eR != 0 {
		r = ad
		s = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = ad
	s = I
	goto c
b0:
	ig = m.G1
	ih = m.Env.Py_EnterRecursiveCall(m, ig+12537)
	a = m.M
	if ih != 0 {
		goto aV
	}
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fj != 0 {
		l = fj
		goto ao
	}
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii != 0 {
		goto aV
	}
	ij = m.G1
	ik = m.G16
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	m.Env.PyErr_SetString(m, il, ij+50997)
	a = m.M
aV:
	l = 0
	goto ao
b1:
	iq = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bR = iq
	goto b2
b3:
	if K == 0 {
		goto S
	}
	fq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fq {
		goto S
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fr
	if fr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fs
	if L == fs {
		goto T
	}
	ft = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ft {
		goto T
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fu
	if fu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fv
	if N == fv {
		goto U
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	fy = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aG
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fz
	if aQ == fz {
		goto V
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fA {
		goto V
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fB
	if fB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if e == 0 {
		goto W
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	fG = m.G5
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if !(fH <= 1073741823) {
		r = fG
		s = C
		goto c
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	r = fI
	s = C
	goto c
}
func Fn836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gq, b, ar, gr, as, a8, bU, a9, bV, ba, bW, bb, bX, bc, bY, gs int32
	var gt, bd, bZ, be, bf, bg, b0, b1, bh, bi, b2, gu, b3, b4, gv, gw int32
	var bj, b5, bk, b6, gx, b7, gy, gz, b8, gA, b9, gB, ca, at, cb, gC int32
	var au, cc, av, cd, gD, aw, ce, ax, cf, gE, cg, gF, ch, ay, ci, bl int32
	var cj, bm, gG, ck, cl, bn, D, E, gH, gI, gJ, gK, cm, F, az, cn int32
	var co, aA, cp, cq, cr, aB, cs, bo, bp, bq, br, ct, bs, cu, gL, cv int32
	var gM, cw, cx, gN, aC, cy, cz, gO, aD, cA, cB, gP, cC, gQ, cD, P int32
	var Q, R, S, cE, j, bt, gR, cF, gS, cG, gT, T, gU, cH, cI, gV int32
	var gW, gX, gY, n, gZ, cJ, cK, v, g0, cL, cM, cN, c, g1, cO, cP int32
	var w, cQ, cR, cS, aE, g2, x, cT, g3, aF, bu, cU, cV, cW, cX, U int32
	var cY, cZ, G, bv, V, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, W int32
	var g4, bw, y, g5, da, bx, db, by, dc, g6, aG, e, f, g7, dd, g8 int32
	var de, g9, ha, k, hb, hc, hd, he, df, dg, hf, hg, bz, dh, di, hh int32
	var hi, dj, dk, dl, dm, dn, hj, do, hk, dp, hl, hm, o, bA, bB, hn int32
	var dq, ho, dr, hp, hq, g, ds, dt, du, dv, hr, bC, hs, X, dw, dx int32
	var ht, hu, hv, dy, p, hw, hx, bD, bE, dz, dA, dB, dC, dD, H, z int32
	var dE, hy, A, dF, d, dG, dH, dI, dJ, dK, dL, dM, dN, dO, hz, hA int32
	var hB, hC, hD, hE, hF, hG, Y, dP, dQ, dR, dS, bF, hH, bG, dT, dU int32
	var Z, hI, hJ, hK, aH, bH, dV, dW, dX, dY, aa, dZ, d0, d1, hL, aI int32
	var d2, d3, bI, d4, d5, d6, d7, d8, d9, hM, bJ, hN, ab, ea, eb, hO int32
	var hP, hQ, ec, bK, ed, t, hR, hS, aJ, bL, ee, ef, eg, eh, B, ac int32
	var ei, ej, hT, u, ek, el, em, en, eo, ep, eq, er, es, et, hU, eu int32
	var h, hV, ev, hW, hX, i, hY, hZ, ew, aK, ex, h0, ey, h1, h2, h3 int32
	var bM, aL, ez, eA, eB, eC, eD, I, ad, eE, aM, eF, eG, eH, eI, eJ int32
	var eK, h4, eL, h5, eM, h6, h7, h8, eN, h9, ia, ib, ic, J, eO, eP int32
	var eQ, eR, eS, bN, eT, eU, eV, eW, ae, af, bO, ag, ah, ai, aj, ak int32
	var eX, al, am, eY, an, eZ, aN, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var bP, bQ, C, ao, e9, aO, fa, fb, fc, fd, fe, aP, ff, fg, fh, K int32
	var L, N, O, id, fi, ie, ig, ih, fj, ii, ij, ik, il, l, fk, fl int32
	var fm, fn, im, in, io, ip, iq, bR, fo, fp, ir, bS, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, aQ, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, aR, fK, fL, fM, fN, fO, fP, q, aS, fQ, fR, fS, aT, fT, fU int32
	var aU, fV, fW, fX, r, s, fY, fZ, aV, f0, f1, aW, f2, f3, aX, f4 int32
	var f5, aY, f6, f7, aZ, f8, f9, a0, ga, gb, ap, a1, is, it, iu, a2 int32
	var gc, gd, a3, ge, gf, a4, gg, gh, a5, gi, gj, a6, gk, gl, a7, gm int32
	var gn, gp, aq int32
	var bT, iv, iw, ix int64
	_, _, _ = gU, gX, iu
	gq = m.G0
	b = gq - 144
	m.G0 = b
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	ar = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gr
	iv = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto g
	}
	if as == 0 {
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
		goto ad
	case 5:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 65332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 27185
	gU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aY
	}
	cH = T + 6388
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 2 {
		goto a0
	}
	cI = 5
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, T+122245, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gg {
		goto m
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gh
	if gh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gi {
		goto n
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj
	if gj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto o
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gk {
		goto o
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gl
	if gl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto p
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gm {
		goto p
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gn
	if gn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	gp = m.G1
	Fn750(m, gp+65160, 706, gp+3987)
	a = m.M
	aq = 0
i:
	m.G0 = b + 144
	return aq
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gc {
		goto h
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gd
	if gd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 65332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 27185
	is = m.G10
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, a1+122245, b+32)
	a = m.M
	goto g
a2:
	ap = D + 2
	goto b
a3:
	ap = D + 3
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto a4
	}
	fS = 0
a5:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT == 0 {
		goto q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fT {
		goto q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU
	if fU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto r
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fV {
		goto r
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fW
	if fW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	fX = m.G1
	Fn750(m, fX+65160, 716, fX+3987)
	a = m.M
	r = 0
	s = fS
c:
	if s == 0 {
		goto s
	}
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto s
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aV == 0 {
		goto t
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f0 {
		goto t
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f1
	if f1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == 0 {
		goto u
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f2 {
		goto u
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f3
	if f3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto v
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto v
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f5
	if f5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f8 {
		goto x
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f9
	if f9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		aq = r
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ga {
		aq = r
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gb
	if gb != 0 {
		aq = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aq = r
	goto i
a6:
	gY = m.Env.PyObject_GetAttr(m, j, cF)
	a = m.M
	n = gY
	goto ae
j:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	gR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[4])))
	gS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if cG == bt {
		goto a6
	}
	gT = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, j, cF)
	a = m.M
	n = gT
	goto ae
Y:
	F = 0
	switch l2 + -2 {
	case 0:
		bo = F
		bp = F
		bq = F
		goto af
	case 1:
		cq = F
		cr = F
		goto ag
	case 2:
		co = F
		goto ah
	case 3:
		goto a7
	default:
		goto aX
	}
Z:
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+87)))
	if gt&4 == 0 {
		goto a8
	}
	bd = l2 << 2
	bZ = l1 + bd
	be = b + 64 + bd
	bf = 0
a9:
	bg = bf << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(l3+16+bg)))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if b1 == 0 {
		goto ba
	}
	bh = be + 4
	bi = b + 96 + bd
	b2 = b1
bb:
	gu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gu == b0 {
		goto bc
	}
	b3 = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if b4 != 0 {
		bh = bh + b3
		bi = bi + b3
		b2 = b4
		goto bb
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gv = m.G1
	gw = Fn797(m, b0, b+64, be, b+140, gv+65332)
	a = m.M
	switch gw + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto bd
	}
ai:
	b7 = bf + 1
	if b7 != as {
		bf = b7
		goto a9
	}
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b8 != 0 {
		at = b8
		goto bf
	}
	gA = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < b9 {
		goto bg
	}
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gB))) = b9 + 1
bg:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	at = ca
bf:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cb != 0 {
		av = cb
		goto bh
	}
	gC = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[5])))
	cc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cc {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cc + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = au
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cd != 0 {
		ax = cd
		goto bj
	}
	gD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[5])))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = aw
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cf != 0 {
		ay = cf
		goto bl
	}
	gE = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < cg {
		goto bm
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(gF))) = cg + 1
bm:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	ay = ch
bl:
	if 1 < l2 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	ci = (2 - l2) & 3
	if ci == 0 {
		bn = l2
		goto bn
	}
	bl = l2
	cj = ci
	bm = b + 96 + l2<<2
bo:
	gG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gG == 0 {
		ap = bl
		goto b
	}
	ck = bl + 1
	cl = cj + -1
	if cl != 0 {
		bl = ck
		cj = cl
		bm = bm + 4
		goto bo
	}
	bn = ck
bn:
	if uint32(l2+1) < 3 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	D = bn
	E = b + 96 + bn<<2
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(E)))
	if gH == 0 {
		ap = D
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if gI != 0 {
		goto bq
	}
	ap = D + 1
	goto b
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bY + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	goto aa
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	goto ab
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	goto ac
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	goto ad
a8:
	gy = m.G1
	gz = Fn798(m, l3, b+64, b+96, l2, as, gy+65332, 1)
	a = m.M
	if gz < 0 {
		goto g
	}
	goto be
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b6 + 1
bw:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+96+gx<<2))) = bk
	goto ai
bc:
	bj = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b5 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	goto ai
bq:
	gJ = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if gJ == 0 {
		goto a2
	}
	gK = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if gK == 0 {
		goto a3
	}
	cm = D + 4
	if cm != 2 {
		D = cm
		E = E + 16
		goto bp
	}
	P = av
	Q = ax
	R = at
	S = ay
	goto j
af:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ct {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ct + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cu {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cu + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	if bq != 0 {
		cx = bq
		goto bA
	}
	gL = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cv {
		goto bB
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = cv + 1
bB:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = cw
bA:
	if bo != 0 {
		cz = bo
		goto bC
	}
	gN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[5])))
	cy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cy + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	cz = aC
bC:
	if bp != 0 {
		cB = bp
		goto bE
	}
	gO = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[5])))
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cA + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	cB = aD
bE:
	gP = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < cC {
		goto bG
	}
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cC + 1
bG:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	P = cz
	Q = cB
	R = cx
	S = cD
	goto j
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	bo = cq
	bp = cr
	bq = aB
	goto af
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	cq = aA
	cr = co
	goto ag
a7:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cn {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cn + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	co = az
	goto ah
aY:
	cH = T + 6849
	goto aZ
a0:
	cI = 2
	goto a1
a4:
	gZ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[6])))
	v = m.Env.X_PyType_Lookup(m, cJ, cK)
	a = m.M
	if v == 0 {
		goto bK
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(g0)+136))
	if cL != 0 {
		goto bL
	}
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		c = v
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cM + 1
	c = v
aj:
	g1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[7])))
	w = m.Env.X_PyType_Lookup(m, cO, cP)
	a = m.M
	if w == 0 {
		goto bM
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+136))
	if cR != 0 {
		goto bN
	}
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cS + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	x = w
	cT = cQ
bP:
	g3 = m.G27
	if cT == g3 {
		goto bQ
	}
	U = x
	cY = b + 68
	cZ = -2147483648
	G = 0
bR:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	V = Fn742(m, U, cY, cZ, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	if G == bv {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c4
	if V == c4 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto am
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	c9 = b + 64 | 4
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bw = g4
bS:
	y = *(*int32)(unsafe.Add(a, uint32(bw)))
	if y == 0 {
		goto bT
	}
	g5 = m.G5
	if y != g5 {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if da != 0 {
		bw = da
		goto bS
	}
	bx = 0
	aG = bx
	e = bx
	f = bx
bV:
	g7 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[8])))
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if de == 0 {
		goto bW
	}
	g9 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, j, dd)
	a = m.M
	k = g9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if k != 0 {
		goto bY
	}
	bP = 0
	bQ = 717
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	C = bP
	ao = 0
	e9 = bQ
bZ:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == 0 {
		goto A
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fa {
		goto A
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fb
	if fb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
A:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if ao == fc {
		goto B
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto B
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto C
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ff {
		goto C
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fg
	if fg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	fh = m.G1
	Fn750(m, fh+65160, e9, fh+3987)
	a = m.M
	Fn805(m, W, b+140, b+132, b+136)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if O == 0 {
		goto D
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(id)+64))
	if fi != 0 {
		goto b0
	}
	ie = m.Env.PyObject_Call(m, c, O, int32(0))
	a = m.M
	l = ie
ao:
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		goto ap
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fl
	if fl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto aq
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	if l == 0 {
		goto D
	}
	im = m.G22
	if l == im {
		goto ar
	}
	in = m.G21
	if l == in {
		goto ar
	}
	io = m.G5
	if l != io {
		goto b1
	}
ar:
	ip = m.G22
	bR = base.B2i32(l == ip)
b2:
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fo {
		goto as
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fp
	if fp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	if bR < 0 {
		goto D
	}
	if bR != 0 {
		goto b3
	}
	ir = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn806(m, ir, K, L, N)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
D:
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aG
	if aR == 0 {
		goto E
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fK {
		goto E
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fL
	if fL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fM {
		goto F
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fN
	if fN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if f == 0 {
		q = C
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fO {
		q = C
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if fP != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS == 0 {
		goto G
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	fS = q
	goto a5
at:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		goto H
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e0 {
		goto H
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e1
	if e1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e2
	if al == e2 {
		goto I
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e3 {
		goto I
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e4
	if e4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto J
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto K
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	C = eY
	ao = eX
	e9 = eZ
	goto bZ
d:
	eX = ag
	al = ah
	am = ai
	eY = 0
	an = aj
	eZ = ak
	goto at
e:
	bO = 0
	ag = bO
	ah = bO
	ai = ae
	aj = bO
	ak = af
	goto d
au:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto av
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	if dj == dm {
		goto b4
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dn
	hj = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[8])))
	hk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if dp == dn {
		goto b5
	}
	hl = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, j, do)
	a = m.M
	o = hl
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	bA = 0
	bB = 718
	if o == bA {
		ae = bA
		af = bB
		goto e
	}
	hn = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[18])))
	ho = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dr == 0 {
		goto b7
	}
	hp = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, o, dq)
	a = m.M
	g = hp
b8:
	if g == 0 {
		ae = bA
		af = bB
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ds {
		goto aw
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dt
	if dt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = du
	dv = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[10])))
	bC = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[11])))
	hs = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bC, hs)
	a = m.M
	if X == du {
		goto b9
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dw {
		p = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dw + 1
	p = X
ax:
	hw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hx = m.G27
	if hw == hx {
		goto ca
	}
	dD = -2147483648
	H = p
	z = 0
	dE = b + 68
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	hy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[12])))
	if A == 0 {
		dN = H
		dO = z
		goto cc
	}
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dF {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dF + 1
cd:
	d = m.Env.PyObject_Vectorcall(m, H, dE, dD, A)
	a = m.M
	if z == 0 {
		goto L
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto L
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto ay
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	if d != 0 {
		goto ce
	}
	dM = 0
	dN = dM
	dO = dM
cc:
	ag = g
	ah = 0
	ai = dN
	aj = dO
	ak = 723
	goto d
aA:
	q = 0
	goto a
bK:
	hh = m.G4
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetObject(m, hi, cK)
	a = m.M
	goto aA
bL:
	cN = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cJ)
	a = m.M
	if cN == 0 {
		goto aA
	}
	c = cN
	goto aj
z:
	bz = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		q = bz
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		q = bz
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bz
	goto a
bM:
	hf = m.G4
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetObject(m, hg, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto z
bN:
	aE = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	if aE == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	x = aE
	cT = g2
	goto bP
bQ:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cU + 1
cf:
	cV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto aB
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	U = aF
	cY = b + 64
	cZ = 1
	G = bu
	goto bR
bU:
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = db + 1
ch:
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dc {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dc + 1
ci:
	g6 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aG = y
	e = by
	f = g6
	goto bV
bW:
	ha = m.Env.PyObject_GetAttr(m, j, dd)
	a = m.M
	k = ha
	goto bX
bY:
	hb = m.G22
	if k == hb {
		goto aC
	}
	hc = m.G21
	if k == hc {
		goto aC
	}
	hd = m.G5
	if k != hd {
		goto cj
	}
aC:
	he = m.G22
	dj = base.B2i32(k == he)
	goto au
cj:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if df <= dg {
		dj = dg
		goto au
	}
	ae = df
	af = 717
	goto e
aD:
	eW = 0
	ag = eT
	ah = eW
	ai = eU
	aj = eW
	ak = eV
	goto d
aE:
	eT = g
	eU = 0
	eV = 723
	goto aD
aF:
	bN = 0
	eX = bN
	al = bN
	am = eS
	eY = h
	an = bN
	eZ = 728
	goto at
M:
	eE = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aG
	if aM == 0 {
		goto N
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto N
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if f == 0 {
		goto P
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto P
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	h4 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[13])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(h5)+64))
	if eM != 0 {
		goto ck
	}
	h6 = m.Env.PyObject_Call(m, c, eL, int32(0))
	a = m.M
	J = h6
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	if J != 0 {
		goto cl
	}
	q = I
	goto a
aI:
	hR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hS = m.G27
	if hR == hS {
		goto cm
	}
	B = 0
	ac = t
	ei = c9
	ej = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	hT = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		et = B
		goto co
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
cp:
	el = m.Env.PyObject_Vectorcall(m, ac, ei, ej, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = el
	if B == 0 {
		goto Q
	}
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < em {
		goto Q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eo {
		goto aJ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ep
	if ep != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto aK
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = es
	if es != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if el != 0 {
		goto cq
	}
	et = eq
co:
	eT = et
	eU = 0
	eV = 725
	goto aD
cr:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ed
	I = ed
	ad = d8
	goto M
b4:
	d9 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[10])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[19])))
	hN = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bJ, hN)
	a = m.M
	if ab == 0 {
		goto cs
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	t = ab
	goto aI
b5:
	hm = m.Env.PyObject_GetAttr(m, j, do)
	a = m.M
	o = hm
	goto b6
b7:
	hq = m.Env.PyObject_GetAttr(m, o, dq)
	a = m.M
	g = hq
	goto b8
b9:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto cu
	}
	ht = m.G13
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, dx, hu)
	a = m.M
	if hv == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	dy = Fn752(m, bC)
	a = m.M
	if dy == 0 {
		goto aE
	}
	p = dy
	goto ax
ca:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dz + 1
cv:
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dA {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dA + 1
cw:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	dD = 1
	H = bD
	z = bE
	dE = b + 64
	goto cb
ce:
	hz = m.G5
	if d != hz {
		goto cx
	}
	hA = m.G1
	hB = m.G10
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+61584)
	a = m.M
	hD = m.G5
	dP = hD
cy:
	dQ = 0
	ag = g
	ah = dP
	ai = dQ
	aj = dQ
	ak = 723
	goto d
f:
	hI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = m.G27
	if hI == hJ {
		goto cz
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aa = g
	dZ = -2147483644
	d0 = hK
	d1 = c9
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	hL = m.Env.PyObject_VectorcallDict(m, aa, d1, dZ, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hL
	aI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aI == 0 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d4 {
		goto aM
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = d5
	if d5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d8 != 0 {
		goto cr
	}
	bP = 0
	bQ = 718
	goto an
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	hH = m.G9
	bG = Fn742(m, hH, b+68, -2147483647, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	if bG != 0 {
		goto cC
	}
	ag = g
	ah = d
	ai = bF
	aj = 0
	ak = bB
	goto d
cD:
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if dR <= 1073741823 {
		goto cE
	}
	Z = Y
	goto f
cx:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hF = m.G9
	if hE != hF {
		goto cB
	}
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	if hG == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
		Z = d
		goto f
	}
	Y = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	if Y != 0 {
		goto cD
	}
	dP = d
	goto cy
cE:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dS
	if dS != 0 {
		Z = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = Y
	goto f
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto aO
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	Z = bG
	goto f
cz:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV + 1
cF:
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dW {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW + 1
cG:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto aP
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	aa = bH
	dZ = 5
	d0 = aH
	d1 = b + 64
	goto cA
cs:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aQ
	}
	hO = m.G13
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, eb, hP)
	a = m.M
	if hQ != 0 {
		goto cH
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ae = ec
	af = 725
	goto e
aQ:
	bK = Fn752(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	if bK != 0 {
		t = bK
		goto aI
	}
	ae = 0
	af = 725
	goto e
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cm:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ee {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ee + 1
cI:
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ef + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	B = bL
	ac = aJ
	ei = b + 64
	ej = 3
	goto cn
cq:
	hU = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[16])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if ev == 0 {
		goto cK
	}
	hW = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, j, eu)
	a = m.M
	i = hW
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i != 0 {
		goto cM
	}
	bP = h
	bQ = 728
	goto an
cK:
	hX = m.Env.PyObject_GetAttr(m, j, eu)
	a = m.M
	i = hX
	goto cL
cM:
	hY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hZ = m.G28
	if hY != hZ {
		goto cN
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ew <= aK {
		goto aS
	}
	if aK <= ew>>1 {
		goto aS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ex + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(h0+aK<<2))) = h
k:
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto aT
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if eD <= 1073741823 {
		goto cP
	}
	I = h
	ad = h
	goto M
cN:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bM = 0
	aL = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483646), bM)
	a = m.M
	if aL == bM {
		eS = bM
		goto aF
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ez {
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	if eA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto k
aS:
	ey = 0
	h1 = m.Env.PyList_Append(m, i, h)
	a = m.M
	if ey <= h1 {
		goto k
	}
	eS = ey
	goto aF
cP:
	*(*int32)(unsafe.Add(a, uint32(h))) = eD + 1
	I = h
	ad = h
	goto M
ck:
	h7 = m.G1
	h8 = m.Env.Py_EnterRecursiveCall(m, h7+12537)
	a = m.M
	if h8 != 0 {
		goto aU
	}
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, c, eL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eN != 0 {
		J = eN
		goto aG
	}
	h9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h9 != 0 {
		goto aU
	}
	ia = m.G1
	ib = m.G16
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	m.Env.PyErr_SetString(m, ic, ia+50997)
	a = m.M
aU:
	J = 0
	goto aG
cl:
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(eQ <= 1073741823) {
		r = ad
		s = I
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eR
	if eR != 0 {
		r = ad
		s = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = ad
	s = I
	goto c
b0:
	ig = m.G1
	ih = m.Env.Py_EnterRecursiveCall(m, ig+12537)
	a = m.M
	if ih != 0 {
		goto aV
	}
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fj != 0 {
		l = fj
		goto ao
	}
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii != 0 {
		goto aV
	}
	ij = m.G1
	ik = m.G16
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	m.Env.PyErr_SetString(m, il, ij+50997)
	a = m.M
aV:
	l = 0
	goto ao
b1:
	iq = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bR = iq
	goto b2
b3:
	if K == 0 {
		goto S
	}
	fq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fq {
		goto S
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fr
	if fr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fs
	if L == fs {
		goto T
	}
	ft = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ft {
		goto T
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fu
	if fu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fv
	if N == fv {
		goto U
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	fy = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aG
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fz
	if aQ == fz {
		goto V
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fA {
		goto V
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fB
	if fB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if e == 0 {
		goto W
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	fG = m.G5
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if !(fH <= 1073741823) {
		r = fG
		s = C
		goto c
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	r = fI
	s = C
	goto c
}
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gq, b, ar, gr, as, a8, bU, a9, bV, ba, bW, bb, bX, bc, bY, gs int32
	var gt, bd, bZ, be, bf, bg, b0, b1, bh, bi, b2, gu, b3, b4, gv, gw int32
	var bj, b5, bk, b6, gx, b7, gy, gz, b8, gA, b9, gB, ca, at, cb, gC int32
	var au, cc, av, cd, gD, aw, ce, ax, cf, gE, cg, gF, ch, ay, ci, bl int32
	var cj, bm, gG, ck, cl, bn, D, E, gH, gI, gJ, gK, cm, F, az, cn int32
	var co, aA, cp, cq, cr, aB, cs, bo, bp, bq, br, ct, bs, cu, gL, cv int32
	var gM, cw, cx, gN, aC, cy, cz, gO, aD, cA, cB, gP, cC, gQ, cD, P int32
	var Q, R, S, cE, j, bt, gR, cF, gS, cG, gT, T, gU, cH, cI, gV int32
	var gW, gX, gY, n, gZ, cJ, cK, v, g0, cL, cM, cN, c, g1, cO, cP int32
	var w, cQ, cR, cS, aE, g2, x, cT, g3, aF, bu, cU, cV, cW, cX, U int32
	var cY, cZ, G, bv, V, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, W int32
	var g4, bw, y, g5, da, bx, db, by, dc, g6, aG, e, f, g7, dd, g8 int32
	var de, g9, ha, k, hb, hc, hd, he, df, dg, hf, hg, bz, dh, di, hh int32
	var hi, dj, dk, dl, dm, dn, hj, do, hk, dp, hl, hm, o, bA, bB, hn int32
	var dq, ho, dr, hp, hq, g, ds, dt, du, dv, hr, bC, hs, X, dw, dx int32
	var ht, hu, hv, dy, p, hw, hx, bD, bE, dz, dA, dB, dC, dD, H, z int32
	var dE, hy, A, dF, d, dG, dH, dI, dJ, dK, dL, dM, dN, dO, hz, hA int32
	var hB, hC, hD, hE, hF, hG, Y, dP, dQ, dR, dS, bF, hH, bG, dT, dU int32
	var Z, hI, hJ, hK, aH, bH, dV, dW, dX, dY, aa, dZ, d0, d1, hL, aI int32
	var d2, d3, bI, d4, d5, d6, d7, d8, d9, hM, bJ, hN, ab, ea, eb, hO int32
	var hP, hQ, ec, bK, ed, t, hR, hS, aJ, bL, ee, ef, eg, eh, B, ac int32
	var ei, ej, hT, u, ek, el, em, en, eo, ep, eq, er, es, et, hU, eu int32
	var h, hV, ev, hW, hX, i, hY, hZ, ew, aK, ex, h0, ey, h1, h2, h3 int32
	var bM, aL, ez, eA, eB, eC, eD, I, ad, eE, aM, eF, eG, eH, eI, eJ int32
	var eK, h4, eL, h5, eM, h6, h7, h8, eN, h9, ia, ib, ic, J, eO, eP int32
	var eQ, eR, eS, bN, eT, eU, eV, eW, ae, af, bO, ag, ah, ai, aj, ak int32
	var eX, al, am, eY, an, eZ, aN, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var bP, bQ, C, ao, e9, aO, fa, fb, fc, fd, fe, aP, ff, fg, fh, K int32
	var L, N, O, id, fi, ie, ig, ih, fj, ii, ij, ik, il, l, fk, fl int32
	var fm, fn, im, in, io, ip, iq, bR, fo, fp, ir, bS, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, aQ, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, aR, fK, fL, fM, fN, fO, fP, q, aS, fQ, fR, fS, aT, fT, fU int32
	var aU, fV, fW, fX, r, s, fY, fZ, aV, f0, f1, aW, f2, f3, aX, f4 int32
	var f5, aY, f6, f7, aZ, f8, f9, a0, ga, gb, ap, a1, is, it, iu, a2 int32
	var gc, gd, a3, ge, gf, a4, gg, gh, a5, gi, gj, a6, gk, gl, a7, gm int32
	var gn, gp, aq int32
	var bT, iv, iw, ix int64
	_, _, _ = gU, gX, iu
	gq = m.G0
	b = gq - 144
	m.G0 = b
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	ar = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gr
	iv = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto g
	}
	if as == 0 {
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
		goto ad
	case 5:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 39821
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 27185
	gU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aY
	}
	cH = T + 6388
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 2 {
		goto a0
	}
	cI = 5
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, T+122245, b)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gg {
		goto m
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gh
	if gh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gi {
		goto n
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj
	if gj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto o
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gk {
		goto o
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gl
	if gl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto p
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gm {
		goto p
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gn
	if gn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	gp = m.G1
	Fn750(m, gp+39629, 731, gp+3987)
	a = m.M
	aq = 0
i:
	m.G0 = b + 144
	return aq
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gc {
		goto h
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gd
	if gd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 39821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 27185
	is = m.G10
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, a1+122245, b+32)
	a = m.M
	goto g
a2:
	ap = D + 2
	goto b
a3:
	ap = D + 3
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto a4
	}
	fS = 0
a5:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT == 0 {
		goto q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fT {
		goto q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU
	if fU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto r
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fV {
		goto r
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fW
	if fW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	fX = m.G1
	Fn750(m, fX+39629, 741, fX+3987)
	a = m.M
	r = 0
	s = fS
c:
	if s == 0 {
		goto s
	}
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto s
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aV == 0 {
		goto t
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f0 {
		goto t
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f1
	if f1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == 0 {
		goto u
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f2 {
		goto u
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f3
	if f3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto v
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto v
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f5
	if f5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f8 {
		goto x
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f9
	if f9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		aq = r
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ga {
		aq = r
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gb
	if gb != 0 {
		aq = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aq = r
	goto i
a6:
	gY = m.Env.PyObject_GetAttr(m, j, cF)
	a = m.M
	n = gY
	goto ae
j:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	gR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[4])))
	gS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if cG == bt {
		goto a6
	}
	gT = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, j, cF)
	a = m.M
	n = gT
	goto ae
Y:
	F = 0
	switch l2 + -2 {
	case 0:
		bo = F
		bp = F
		bq = F
		goto af
	case 1:
		cq = F
		cr = F
		goto ag
	case 2:
		co = F
		goto ah
	case 3:
		goto a7
	default:
		goto aX
	}
Z:
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+87)))
	if gt&4 == 0 {
		goto a8
	}
	bd = l2 << 2
	bZ = l1 + bd
	be = b + 64 + bd
	bf = 0
a9:
	bg = bf << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(l3+16+bg)))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if b1 == 0 {
		goto ba
	}
	bh = be + 4
	bi = b + 96 + bd
	b2 = b1
bb:
	gu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gu == b0 {
		goto bc
	}
	b3 = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if b4 != 0 {
		bh = bh + b3
		bi = bi + b3
		b2 = b4
		goto bb
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gv = m.G1
	gw = Fn797(m, b0, b+64, be, b+140, gv+39821)
	a = m.M
	switch gw + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto bd
	}
ai:
	b7 = bf + 1
	if b7 != as {
		bf = b7
		goto a9
	}
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b8 != 0 {
		at = b8
		goto bf
	}
	gA = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < b9 {
		goto bg
	}
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gB))) = b9 + 1
bg:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	at = ca
bf:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cb != 0 {
		av = cb
		goto bh
	}
	gC = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[5])))
	cc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cc {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cc + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = au
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cd != 0 {
		ax = cd
		goto bj
	}
	gD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[5])))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ce + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = aw
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cf != 0 {
		ay = cf
		goto bl
	}
	gE = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < cg {
		goto bm
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(gF))) = cg + 1
bm:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	ay = ch
bl:
	if 1 < l2 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	ci = (2 - l2) & 3
	if ci == 0 {
		bn = l2
		goto bn
	}
	bl = l2
	cj = ci
	bm = b + 96 + l2<<2
bo:
	gG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gG == 0 {
		ap = bl
		goto b
	}
	ck = bl + 1
	cl = cj + -1
	if cl != 0 {
		bl = ck
		cj = cl
		bm = bm + 4
		goto bo
	}
	bn = ck
bn:
	if uint32(l2+1) < 3 {
		P = av
		Q = ax
		R = at
		S = ay
		goto j
	}
	D = bn
	E = b + 96 + bn<<2
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(E)))
	if gH == 0 {
		ap = D
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if gI != 0 {
		goto bq
	}
	ap = D + 1
	goto b
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bY + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	goto aa
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	goto ab
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	goto ac
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	goto ad
a8:
	gy = m.G1
	gz = Fn798(m, l3, b+64, b+96, l2, as, gy+39821, 1)
	a = m.M
	if gz < 0 {
		goto g
	}
	goto be
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b6 + 1
bw:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+96+gx<<2))) = bk
	goto ai
bc:
	bj = *(*int32)(unsafe.Add(a, uint32(bZ+bg)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b5 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	goto ai
bq:
	gJ = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if gJ == 0 {
		goto a2
	}
	gK = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if gK == 0 {
		goto a3
	}
	cm = D + 4
	if cm != 2 {
		D = cm
		E = E + 16
		goto bp
	}
	P = av
	Q = ax
	R = at
	S = ay
	goto j
af:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ct {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ct + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cu {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cu + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	if bq != 0 {
		cx = bq
		goto bA
	}
	gL = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cv {
		goto bB
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = cv + 1
bB:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = cw
bA:
	if bo != 0 {
		cz = bo
		goto bC
	}
	gN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[5])))
	cy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cy + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	cz = aC
bC:
	if bp != 0 {
		cB = bp
		goto bE
	}
	gO = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[5])))
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cA + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	cB = aD
bE:
	gP = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < cC {
		goto bG
	}
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cC + 1
bG:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	P = cz
	Q = cB
	R = cx
	S = cD
	goto j
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	bo = cq
	bp = cr
	bq = aB
	goto af
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	cq = aA
	cr = co
	goto ag
a7:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cn {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cn + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	co = az
	goto ah
aY:
	cH = T + 6849
	goto aZ
a0:
	cI = 2
	goto a1
a4:
	gZ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[6])))
	v = m.Env.X_PyType_Lookup(m, cJ, cK)
	a = m.M
	if v == 0 {
		goto bK
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(g0)+136))
	if cL != 0 {
		goto bL
	}
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		c = v
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cM + 1
	c = v
aj:
	g1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[7])))
	w = m.Env.X_PyType_Lookup(m, cO, cP)
	a = m.M
	if w == 0 {
		goto bM
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+136))
	if cR != 0 {
		goto bN
	}
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cS + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	x = w
	cT = cQ
bP:
	g3 = m.G27
	if cT == g3 {
		goto bQ
	}
	U = x
	cY = b + 68
	cZ = -2147483648
	G = 0
bR:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	V = Fn742(m, U, cY, cZ, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	if G == bv {
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c0 {
		goto y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c1
	if c1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c4
	if V == c4 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto am
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	c9 = b + 64 | 4
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bw = g4
bS:
	y = *(*int32)(unsafe.Add(a, uint32(bw)))
	if y == 0 {
		goto bT
	}
	g5 = m.G5
	if y != g5 {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if da != 0 {
		bw = da
		goto bS
	}
	bx = 0
	aG = bx
	e = bx
	f = bx
bV:
	g7 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[8])))
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if de == 0 {
		goto bW
	}
	g9 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, j, dd)
	a = m.M
	k = g9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if k != 0 {
		goto bY
	}
	bP = 0
	bQ = 742
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	C = bP
	ao = 0
	e9 = bQ
bZ:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == 0 {
		goto A
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fa {
		goto A
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fb
	if fb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
A:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if ao == fc {
		goto B
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto B
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto C
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ff {
		goto C
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fg
	if fg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	fh = m.G1
	Fn750(m, fh+39629, e9, fh+3987)
	a = m.M
	Fn805(m, W, b+140, b+132, b+136)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if O == 0 {
		goto D
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(id)+64))
	if fi != 0 {
		goto b0
	}
	ie = m.Env.PyObject_Call(m, c, O, int32(0))
	a = m.M
	l = ie
ao:
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		goto ap
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fl
	if fl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto aq
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	if l == 0 {
		goto D
	}
	im = m.G22
	if l == im {
		goto ar
	}
	in = m.G21
	if l == in {
		goto ar
	}
	io = m.G5
	if l != io {
		goto b1
	}
ar:
	ip = m.G22
	bR = base.B2i32(l == ip)
b2:
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fo {
		goto as
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fp
	if fp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	if bR < 0 {
		goto D
	}
	if bR != 0 {
		goto b3
	}
	ir = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn806(m, ir, K, L, N)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
D:
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aG
	if aR == 0 {
		goto E
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fK {
		goto E
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fL
	if fL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fM {
		goto F
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fN
	if fN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if f == 0 {
		q = C
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fO {
		q = C
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if fP != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS == 0 {
		goto G
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	fS = q
	goto a5
at:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		goto H
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e0 {
		goto H
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e1
	if e1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e2
	if al == e2 {
		goto I
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e3 {
		goto I
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e4
	if e4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto J
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto K
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	C = eY
	ao = eX
	e9 = eZ
	goto bZ
d:
	eX = ag
	al = ah
	am = ai
	eY = 0
	an = aj
	eZ = ak
	goto at
e:
	bO = 0
	ag = bO
	ah = bO
	ai = ae
	aj = bO
	ak = af
	goto d
au:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto av
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	if dj == dm {
		goto b4
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dn
	hj = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[8])))
	hk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if dp == dn {
		goto b5
	}
	hl = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, j, do)
	a = m.M
	o = hl
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	bA = 0
	bB = 743
	if o == bA {
		ae = bA
		af = bB
		goto e
	}
	hn = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[20])))
	ho = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dr == 0 {
		goto b7
	}
	hp = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, o, dq)
	a = m.M
	g = hp
b8:
	if g == 0 {
		ae = bA
		af = bB
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ds {
		goto aw
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dt
	if dt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = du
	dv = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[10])))
	bC = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[11])))
	hs = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bC, hs)
	a = m.M
	if X == du {
		goto b9
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dw {
		p = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dw + 1
	p = X
ax:
	hw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hx = m.G27
	if hw == hx {
		goto ca
	}
	dD = -2147483648
	H = p
	z = 0
	dE = b + 68
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	hy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[12])))
	if A == 0 {
		dN = H
		dO = z
		goto cc
	}
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dF {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dF + 1
cd:
	d = m.Env.PyObject_Vectorcall(m, H, dE, dD, A)
	a = m.M
	if z == 0 {
		goto L
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto L
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto ay
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	if d != 0 {
		goto ce
	}
	dM = 0
	dN = dM
	dO = dM
cc:
	ag = g
	ah = 0
	ai = dN
	aj = dO
	ak = 748
	goto d
aA:
	q = 0
	goto a
bK:
	hh = m.G4
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetObject(m, hi, cK)
	a = m.M
	goto aA
bL:
	cN = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cJ)
	a = m.M
	if cN == 0 {
		goto aA
	}
	c = cN
	goto aj
z:
	bz = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		q = bz
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		q = bz
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bz
	goto a
bM:
	hf = m.G4
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetObject(m, hg, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto z
bN:
	aE = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	if aE == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	x = aE
	cT = g2
	goto bP
bQ:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cU + 1
cf:
	cV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto aB
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	U = aF
	cY = b + 64
	cZ = 1
	G = bu
	goto bR
bU:
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = db + 1
ch:
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dc {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dc + 1
ci:
	g6 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aG = y
	e = by
	f = g6
	goto bV
bW:
	ha = m.Env.PyObject_GetAttr(m, j, dd)
	a = m.M
	k = ha
	goto bX
bY:
	hb = m.G22
	if k == hb {
		goto aC
	}
	hc = m.G21
	if k == hc {
		goto aC
	}
	hd = m.G5
	if k != hd {
		goto cj
	}
aC:
	he = m.G22
	dj = base.B2i32(k == he)
	goto au
cj:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if df <= dg {
		dj = dg
		goto au
	}
	ae = df
	af = 742
	goto e
aD:
	eW = 0
	ag = eT
	ah = eW
	ai = eU
	aj = eW
	ak = eV
	goto d
aE:
	eT = g
	eU = 0
	eV = 748
	goto aD
aF:
	bN = 0
	eX = bN
	al = bN
	am = eS
	eY = h
	an = bN
	eZ = 753
	goto at
M:
	eE = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aG
	if aM == 0 {
		goto N
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto N
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto O
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if f == 0 {
		goto P
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto P
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	h4 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[13])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(h5)+64))
	if eM != 0 {
		goto ck
	}
	h6 = m.Env.PyObject_Call(m, c, eL, int32(0))
	a = m.M
	J = h6
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	if J != 0 {
		goto cl
	}
	q = I
	goto a
aI:
	hR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hS = m.G27
	if hR == hS {
		goto cm
	}
	B = 0
	ac = t
	ei = c9
	ej = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	hT = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		et = B
		goto co
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
cp:
	el = m.Env.PyObject_Vectorcall(m, ac, ei, ej, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = el
	if B == 0 {
		goto Q
	}
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < em {
		goto Q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eo {
		goto aJ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ep
	if ep != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto aK
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = es
	if es != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if el != 0 {
		goto cq
	}
	et = eq
co:
	eT = et
	eU = 0
	eV = 750
	goto aD
cr:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ed
	I = ed
	ad = d8
	goto M
b4:
	d9 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[10])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[21])))
	hN = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bJ, hN)
	a = m.M
	if ab == 0 {
		goto cs
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	t = ab
	goto aI
b5:
	hm = m.Env.PyObject_GetAttr(m, j, do)
	a = m.M
	o = hm
	goto b6
b7:
	hq = m.Env.PyObject_GetAttr(m, o, dq)
	a = m.M
	g = hq
	goto b8
b9:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto cu
	}
	ht = m.G13
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, dx, hu)
	a = m.M
	if hv == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	dy = Fn752(m, bC)
	a = m.M
	if dy == 0 {
		goto aE
	}
	p = dy
	goto ax
ca:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dz + 1
cv:
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dA {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dA + 1
cw:
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	dD = 1
	H = bD
	z = bE
	dE = b + 64
	goto cb
ce:
	hz = m.G5
	if d != hz {
		goto cx
	}
	hA = m.G1
	hB = m.G10
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+61584)
	a = m.M
	hD = m.G5
	dP = hD
cy:
	dQ = 0
	ag = g
	ah = dP
	ai = dQ
	aj = dQ
	ak = 748
	goto d
f:
	hI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = m.G27
	if hI == hJ {
		goto cz
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aa = g
	dZ = -2147483644
	d0 = hK
	d1 = c9
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	hL = m.Env.PyObject_VectorcallDict(m, aa, d1, dZ, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hL
	aI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aI == 0 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d4 {
		goto aM
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = d5
	if d5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d8 != 0 {
		goto cr
	}
	bP = 0
	bQ = 743
	goto an
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	hH = m.G9
	bG = Fn742(m, hH, b+68, -2147483647, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	if bG != 0 {
		goto cC
	}
	ag = g
	ah = d
	ai = bF
	aj = 0
	ak = bB
	goto d
cD:
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if dR <= 1073741823 {
		goto cE
	}
	Z = Y
	goto f
cx:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hF = m.G9
	if hE != hF {
		goto cB
	}
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	if hG == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
		Z = d
		goto f
	}
	Y = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	if Y != 0 {
		goto cD
	}
	dP = d
	goto cy
cE:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dS
	if dS != 0 {
		Z = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = Y
	goto f
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto aO
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	Z = bG
	goto f
cz:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV + 1
cF:
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dW {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW + 1
cG:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto aP
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	aa = bH
	dZ = 5
	d0 = aH
	d1 = b + 64
	goto cA
cs:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aQ
	}
	hO = m.G13
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, eb, hP)
	a = m.M
	if hQ != 0 {
		goto cH
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ae = ec
	af = 750
	goto e
aQ:
	bK = Fn752(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	if bK != 0 {
		t = bK
		goto aI
	}
	ae = 0
	af = 750
	goto e
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cm:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ee {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ee + 1
cI:
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ef + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	B = bL
	ac = aJ
	ei = b + 64
	ej = 3
	goto cn
cq:
	hU = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[16])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if ev == 0 {
		goto cK
	}
	hW = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, j, eu)
	a = m.M
	i = hW
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i != 0 {
		goto cM
	}
	bP = h
	bQ = 753
	goto an
cK:
	hX = m.Env.PyObject_GetAttr(m, j, eu)
	a = m.M
	i = hX
	goto cL
cM:
	hY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hZ = m.G28
	if hY != hZ {
		goto cN
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ew <= aK {
		goto aS
	}
	if aK <= ew>>1 {
		goto aS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ex + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(h0+aK<<2))) = h
k:
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto aT
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if eD <= 1073741823 {
		goto cP
	}
	I = h
	ad = h
	goto M
cN:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bM = 0
	aL = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483646), bM)
	a = m.M
	if aL == bM {
		eS = bM
		goto aF
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ez {
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	if eA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto k
aS:
	ey = 0
	h1 = m.Env.PyList_Append(m, i, h)
	a = m.M
	if ey <= h1 {
		goto k
	}
	eS = ey
	goto aF
cP:
	*(*int32)(unsafe.Add(a, uint32(h))) = eD + 1
	I = h
	ad = h
	goto M
ck:
	h7 = m.G1
	h8 = m.Env.Py_EnterRecursiveCall(m, h7+12537)
	a = m.M
	if h8 != 0 {
		goto aU
	}
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, c, eL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eN != 0 {
		J = eN
		goto aG
	}
	h9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h9 != 0 {
		goto aU
	}
	ia = m.G1
	ib = m.G16
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	m.Env.PyErr_SetString(m, ic, ia+50997)
	a = m.M
aU:
	J = 0
	goto aG
cl:
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(eQ <= 1073741823) {
		r = ad
		s = I
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eR
	if eR != 0 {
		r = ad
		s = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = ad
	s = I
	goto c
b0:
	ig = m.G1
	ih = m.Env.Py_EnterRecursiveCall(m, ig+12537)
	a = m.M
	if ih != 0 {
		goto aV
	}
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fj != 0 {
		l = fj
		goto ao
	}
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii != 0 {
		goto aV
	}
	ij = m.G1
	ik = m.G16
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	m.Env.PyErr_SetString(m, il, ij+50997)
	a = m.M
aV:
	l = 0
	goto ao
b1:
	iq = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bR = iq
	goto b2
b3:
	if K == 0 {
		goto S
	}
	fq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fq {
		goto S
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fr
	if fr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fs
	if L == fs {
		goto T
	}
	ft = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ft {
		goto T
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fu
	if fu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fv
	if N == fv {
		goto U
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	fy = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aG
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fz
	if aQ == fz {
		goto V
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fA {
		goto V
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fB
	if fB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if e == 0 {
		goto W
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	fG = m.G5
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if !(fH <= 1073741823) {
		r = fG
		s = C
		goto c
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	r = fI
	s = C
	goto c
}
func Fn1083(m *base.Module, l0 int32) int32 {
	a := m.M
	var fQ, b, fR, bT, fS, fT, fU, bU, bV, aQ, bc, bW, bX, bY, bZ, b0 int32
	var b1, bd, fV, fW, fX, fY, be, b2, bf, b3, fZ, b4, bg, f0, b5, f1 int32
	var b6, b7, b8, b9, ca, cb, cc, bh, s, cd, as, ce, cf, bi, f2, f3 int32
	var Z, aR, R, f4, f5, cg, ch, f6, ci, cj, bj, at, f7, f8, bk, aS int32
	var bl, bm, aT, aU, bn, aV, bo, bp, f9, ga, ck, cl, aW, gb, aX, cm int32
	var cn, gc, co, cp, gd, au, cq, ge, cr, gf, cs, gg, ct, gh, cu, cv int32
	var cw, bq, gi, gj, gk, cx, gl, cy, av, cz, cA, cB, cC, gm, gn, cD int32
	var gp, gq, gr, gs, br, gt, gu, gv, gw, bs, gx, gy, cE, gz, gA, z int32
	var bt, gB, gC, gD, gE, cF, gF, aa, gG, S, cG, gH, cH, ab, cI, gI int32
	var gJ, gK, cJ, cK, cL, cM, cN, gL, gM, T, cO, gN, cP, ac, cQ, gO int32
	var gP, gQ, cR, cS, cT, cU, cV, gR, gS, U, cW, gT, cX, ad, cY, gU int32
	var gV, gW, cZ, c0, c1, c2, c3, gX, gY, V, c4, gZ, c5, ae, c6, g0 int32
	var g1, g2, c7, c8, c9, da, bu, g3, g4, g5, y, db, dc, aY, dd, af int32
	var de, g6, g7, g8, df, dg, ag, dh, g9, ha, hb, di, dj, dk, dl, hc int32
	var hd, ah, he, hf, aw, ai, dm, dn, do, dp, dq, dr, hg, hh, hi, ds int32
	var dt, h, du, aj, dv, hj, hk, hl, dw, dx, hm, hn, ho, dy, dz, hp int32
	var hq, hr, bv, dA, hs, ht, hu, ax, hv, hw, hx, hy, q, hz, aZ, hA int32
	var hB, dB, dC, hC, hD, G, hE, dD, hF, dE, hG, hH, bw, dF, dG, hI int32
	var hJ, ay, dH, dI, hK, hL, hM, dJ, dK, i, dL, az, dM, hN, hO, hP int32
	var dN, dO, hQ, hR, hS, dP, dQ, hT, hU, hV, bx, dR, hW, hX, hY, aA int32
	var hZ, h0, h1, h2, r, h3, a0, h4, h5, dS, dT, h6, h7, H, h8, dU int32
	var h9, dV, ia, ib, by, dW, dX, ic, id, aB, dY, dZ, ie, ig, ih, d0 int32
	var d1, A, bz, d2, d3, ii, ij, ik, aC, il, im, in, io, I, ip, aD int32
	var d4, d5, iq, ir, is, d6, d7, d8, it, iu, aE, ak, d9, ea, eb, ec int32
	var iv, iw, ix, ed, ee, ef, al, eg, iy, iz, iA, eh, ei, iB, iC, J int32
	var iD, ej, iE, ek, iF, iG, W, el, em, iH, iI, aF, en, iJ, iK, am int32
	var eo, ep, eq, er, es, et, iL, iM, iN, eu, ev, iO, iP, K, iQ, ew int32
	var iR, ex, iS, iT, B, ey, ez, iU, iV, bA, bB, eA, eB, eC, eD, aG int32
	var bC, eE, eF, iW, iX, t, eG, eH, eI, iY, iZ, eJ, eK, eL, eM, a1 int32
	var i0, eN, i1, bD, a2, a3, a4, eO, aH, a5, j, C, i2, i3, eP, i4 int32
	var bE, eQ, bF, eR, eS, bG, bH, eT, eU, i5, i6, i7, eV, eW, D, eX int32
	var eY, i8, i9, ja, aI, jb, jc, jd, je, L, jf, aJ, eZ, e0, jg, jh int32
	var ji, e1, e2, x, e3, bI, e4, jj, jk, jl, e5, jm, jn, jo, aK, jp int32
	var jq, jr, js, N, jt, aL, e6, ju, jv, jw, e7, e8, an, e9, jx, jy int32
	var jz, fa, fb, ao, a6, fc, jA, jB, jC, fd, fe, jD, jE, O, jF, ff int32
	var jG, fg, jH, jI, E, fh, fi, fj, jJ, jK, bJ, bK, fk, fl, fm, fn int32
	var aM, bL, fo, fp, ap, fq, fr, fs, jL, jM, jN, ft, fu, aq, ar, u int32
	var v, w, fv, l, k, n, o, p, fw, fx, a7, a8, a9, ba, fy, fz int32
	var aN, aO, aP, e, f, g, fA, fB, X, Y, P, Q, fC, fD, fE, bM int32
	var bN, fF, fG, jO, jP, jQ, bO, bP, fH, fI, fJ, fK, c, d, jR, fL int32
	var jS, jT, bQ, fM, bb, jU, fN, fO, jV, jW, jX, jY, F, jZ, j0, fP int32
	var bR, bS int32
	_, _, _, _, _, _ = fZ, hz, h3, ip, jf, jt
	fQ = m.G0
	b = fQ - 256
	m.G0 = b
	fR = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[22])))
	if bT == 0 {
		goto ar
	}
	if bT != l0 {
		goto as
	}
	bR = 0
	bS = b
u:
	m.G0 = bS + 256
	return bR
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bU + 1
at:
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[22]))) = l0
	aQ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[23]))) = aQ
	bc = 0
	if aQ != 0 {
		goto au
	}
	c = bc
	d = 1
a:
	jR = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[22])))
	if fL == 0 {
		goto av
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[23])))
	if c^1|base.B2i32(jT == 0) != 0 {
		bb = fL
		goto aw
	}
	bQ = m.G1
	Fn1097(m, bQ+59326, d, bQ+4038)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[22])))
	if fM == 0 {
		F = b
		goto f
	}
	bb = fM
aw:
	jU = m.G1
	*(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[22]))) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fN {
		F = b
		goto f
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fO
	if fO != 0 {
		F = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	F = b
f:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[22])))
	if j0 != 0 {
		goto ax
	}
	fP = -1
ay:
	bR = fP
	bS = F
	goto u
as:
	fS = m.G1
	fT = m.G6
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	m.Env.PyErr_SetString(m, fU, fS+120933)
	a = m.M
	bR = -1
	bS = b
	goto u
au:
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bW {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bW + 1
az:
	bX = m.G1
	bY = m.Env.PyImport_AddModuleRef(m, bX+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[24]))) = bY
	if bY == 0 {
		c = bc
		d = 1
		goto a
	}
	bZ = m.G1
	b0 = m.Env.PyImport_AddModuleRef(m, bZ+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[25]))) = b0
	if b0 == 0 {
		c = bc
		d = 1
		goto a
	}
	b1 = 0
	bd = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[22])))
	fW = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[24])))
	fX = m.Env.PyObject_SetAttrString(m, fV, bd+93996, fW)
	a = m.M
	if !(b1 <= fX) {
		c = b1
		d = 1
		goto a
	}
	fY = m.G7
	be = *(*int32)(unsafe.Add(a, uint32(fY)))
	if be&-65536 == 51314688 {
		goto aA
	}
	b2 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(be) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(be)>>(uint(b2)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bf + 59331
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf + 53884
	b3 = b + 48
	fZ = m.Env.PyOS_snprintf(m, b3, int32(200), bf+71310, b+b2)
	a = m.M
	b4 = 1
	bg = 0
	f0 = m.Env.PyErr_WarnEx(m, bg, b3, b4)
	a = m.M
	if f0 < bg {
		c = bg
		d = b4
		goto a
	}
aA:
	b5 = 0
	f1 = m.G1
	b6 = m.Env.PyTuple_New(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[26]))) = b6
	if b6 == 0 {
		c = b5
		d = 1
		goto a
	}
	b7 = 0
	b8 = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, b8+122704, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[27]))) = b9
	if b9 == 0 {
		c = b7
		d = 1
		goto a
	}
	ca = 0
	cb = m.G1
	cc = m.Env.PyUnicode_FromStringAndSize(m, cb+122704, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[28]))) = cc
	if cc == 0 {
		c = ca
		d = 1
		goto a
	}
	bh = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bh, int32(1565))
	a = m.M
	if s == bh {
		c = bh
		d = 1
		goto a
	}
	cd = b + 52
	as = s + 16
	ce = 0
	cf = ce
	bi = ce
aB:
	f2 = m.G1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f2+169200+bi))))
	Z = cf
	aR = f3 | 65280
	R = bi + 1
aC:
	if aR&1 == 0 {
		goto aD
	}
	f4 = m.G1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4+169200+R))))
	*(*uint8)(unsafe.Add(a, uint32(as+Z))) = uint8(f5)
	cg = 1
	aT = Z + cg
	aU = R + cg
aE:
	if 1565 <= uint32(aT) {
		goto aF
	}
	if aR&512 == 0 {
		cf = aT
		bi = aU
		goto aB
	}
	Z = aT
	aR = int32(uint32(aR) >> 1)
	R = aU
	goto aC
aF:
	if aU != 1078 {
		goto aG
	}
	bn = 0
	aV = bn
	bo = bn
	bp = bn
aH:
	f9 = m.G1
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9+168848+aV))))
	ck = ga & 127
	cl = 0
	aW = m.Env.PyUnicode_DecodeUTF8(m, as+bo, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	if aW == cl {
		aX = aW
		goto v
	}
	if uint32(bp) < 18 {
		aX = aW
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aX = gb
v:
	if aX != 0 {
		goto aI
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	c = 0
	d = 1
	goto a
aD:
	ch = R + 2
	f6 = m.G1
	ci = f6 + 169200 + R
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	bj = cj & 255
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ci+1))))
	if cj <= -1 {
		goto aJ
	}
	bk = ch
	aS = at
	bl = bj
w:
	bm = aS + 3
	if bm == 0 {
		goto aK
	}
	base.MemoryCopy(m, as+Z, as+(Z-(bl+aS))+-3, bm)
aK:
	aT = bm + Z
	aU = bk
	goto aE
aJ:
	if !(base.I32_extend8_s(at) < 0) {
		bk = ch
		aS = at & 31
		bl = at<<2&384 + bj
		goto w
	}
	f7 = m.G1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7+169200+R+2))))
	bk = R + 3
	aS = f8
	bl = at<<7&16256 + bj
	goto w
x:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = fJ
	d = fK
	goto a
aG:
	jO = m.G1
	jP = m.G6
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	m.Env.PyErr_SetString(m, jQ, jO+70322)
	a = m.M
	bO = 0
	bP = 1
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		c = bO
		d = bP
		goto a
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		c = bO
		d = bP
		goto a
	}
	fJ = bO
	fK = bP
	goto x
aL:
	gd = m.G1
	au = as + co
	cq = m.Env.PyBytes_FromStringAndSize(m, au, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[29]))) = cq
	if cq == 0 {
		goto h
	}
	ge = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, au+41, int32(42))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[30]))) = cr
	if cr == 0 {
		goto h
	}
	gf = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, au+83, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[31]))) = cs
	if cs == 0 {
		goto h
	}
	gg = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, au+99, int32(229))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[32]))) = ct
	if ct == 0 {
		goto h
	}
	gh = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, au+328, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[33]))) = cu
	if cu == 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bq = 124
aM:
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi+907012+bq)))
	gk = m.Env.PyObject_Hash(m, gj)
	a = m.M
	if gk == -1 {
		goto l
	}
	cx = bq + 4
	if cx != 488 {
		bq = cx
		goto aM
	}
	gl = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = gl
	cy = 1
	av = m.Env.PyTuple_Pack(m, cy, b)
	a = m.M
	if av == 0 {
		goto aN
	}
	cz = m.G1
	cA = Fn1084(m, 0, cz+745696, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[34]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cB {
		cD = cA
		goto aO
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cC
	if cC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aP:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[34])))
	cD = gn
aO:
	if cD != 0 {
		goto z
	}
aN:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp == 0 {
		goto z
	}
	c = 1
	d = cy
	goto a
aI:
	gc = m.G1
	*(*int32)(unsafe.Add(a, uint32(gc+907012+aV+124))) = aX
	co = bo + ck
	cp = bp + 1
	if cp != 86 {
		aV = aV + 4
		bo = co
		bp = cp
		goto aH
	}
	goto aL
h:
	bM = 0
	bN = 1
	fF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fF {
		c = bM
		d = bN
		goto a
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fG
	if fG == 0 {
		fJ = bM
		fK = bN
		goto x
	}
	c = bM
	d = bN
	goto a
z:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto e
	}
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[35])))
	if gs == 0 {
		goto aQ
	}
	br = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[22])))
	gu = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[36])))
	gv = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[37])))
	gw = m.Env.PyObject_SetAttr(m, gt, gu, gv)
	a = m.M
	if gw < 0 {
		goto e
	}
aQ:
	bs = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bs == 0 {
		goto e
	}
	gx = m.G1
	gy = m.Env.PyDict_GetItemString(m, bs, gx+59331)
	a = m.M
	if gy != 0 {
		goto aR
	}
	cE = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[22])))
	gA = m.Env.PyDict_SetItemString(m, bs, cE+59331, gz)
	a = m.M
	if gA < 0 {
		goto e
	}
aR:
	z = m.G1
	bt = m.G9
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38]))) = bt
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39]))) = bt
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40]))) = bt
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[41]))) = z + 907476
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[42]))) = z + 907436
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[43]))) = z + 907368
	gB = Fn1085(m)
	a = m.M
	if gB < 0 {
		goto e
	}
	gC = Fn1086(m)
	a = m.M
	if gC < 0 {
		goto e
	}
	gD = Fn1087(m)
	a = m.M
	if gD < 0 {
		goto e
	}
	gE = Fn1088(m)
	a = m.M
	if gE < 0 {
		goto e
	}
	cF = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gF
	aa = 1
	gG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[45])))
	S = Fn1089(m, gG, b+48, aa)
	a = m.M
	if S != 0 {
		goto aS
	}
	c = aa
	d = 56
	goto a
e:
	fE = 1
	c = fE
	d = fE
	goto a
aS:
	cG = 56
	gH = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[44])))
	ab = Fn1090(m, S, cH)
	a = m.M
	if ab == 0 {
		aq = cG
		ar = S
		goto g
	}
	cI = 0
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[23])))
	gK = m.Env.PyDict_SetItem(m, gJ, cH, ab)
	a = m.M
	if cI <= gK {
		goto aT
	}
	l = cG
	k = S
	n = cI
	o = ab
	p = 0
c:
	fw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fw {
		goto A
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fx
	if fx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if o == 0 {
		aN = l
		aO = n
		aP = p
		goto m
	}
	a7 = l
	a8 = n
	a9 = o
	ba = p
aU:
	fy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fy {
		aN = a7
		aO = a8
		aP = ba
		goto m
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fz
	if fz != 0 {
		aN = a7
		aO = a8
		aP = ba
		goto m
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aN = a7
	aO = a8
	aP = ba
m:
	if aO == 0 {
		X = aN
		Y = aP
		goto i
	}
	e = aN
	f = aO
	g = aP
b:
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fA {
		X = e
		Y = g
		goto i
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fB
	if fB != 0 {
		X = e
		Y = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = e
	Y = g
i:
	if Y == 0 {
		c = aa
		d = X
		goto a
	}
	P = X
	Q = Y
j:
	fC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fC {
		c = aa
		d = P
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fD
	if fD != 0 {
		c = aa
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = aa
	d = P
	goto a
d:
	fv = 0
	l = u
	k = v
	n = fv
	o = w
	p = fv
	goto c
g:
	u = aq
	v = ar
	w = 0
	goto d
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
B:
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	cN = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[47])))
	T = Fn1089(m, gM, b+48, 1)
	a = m.M
	if T == 0 {
		c = 1
		d = 57
		goto a
	}
	cO = 57
	gN = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[46])))
	ac = Fn1090(m, T, cP)
	a = m.M
	if ac == 0 {
		aq = cO
		ar = T
		goto g
	}
	cQ = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[23])))
	gQ = m.Env.PyDict_SetItem(m, gP, cP, ac)
	a = m.M
	if !(cQ <= gQ) {
		l = cO
		k = T
		n = cQ
		o = ac
		p = 0
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	cV = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[49])))
	U = Fn1089(m, gS, b+48, 1)
	a = m.M
	if U == 0 {
		c = 1
		d = 59
		goto a
	}
	cW = 59
	gT = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[48])))
	ad = Fn1090(m, U, cX)
	a = m.M
	if ad == 0 {
		aq = cW
		ar = U
		goto g
	}
	cY = 0
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[23])))
	gW = m.Env.PyDict_SetItem(m, gV, cX, ad)
	a = m.M
	if !(cY <= gW) {
		l = cW
		k = U
		n = cY
		o = ad
		p = 0
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		goto F
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
F:
	c1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	c3 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[51])))
	V = Fn1089(m, gY, b+48, 1)
	a = m.M
	if V == 0 {
		c = 1
		d = 60
		goto a
	}
	c4 = 60
	gZ = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[50])))
	ae = Fn1090(m, V, c5)
	a = m.M
	if ae == 0 {
		aq = c4
		ar = V
		goto g
	}
	c6 = 0
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[23])))
	g2 = m.Env.PyDict_SetItem(m, g1, c5, ae)
	a = m.M
	if !(c6 <= g2) {
		l = c4
		k = V
		n = c6
		o = ae
		p = 0
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto I
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	bu = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[54])))
	y = Fn1089(m, g5, b+48, 2)
	a = m.M
	if y == 0 {
		c = 1
		d = 61
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[53])))
	aY = 61
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[52])))
	af = Fn1090(m, y, dd)
	a = m.M
	if af == 0 {
		aq = aY
		ar = y
		goto g
	}
	de = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[23])))
	g8 = m.Env.PyDict_SetItem(m, g7, dd, af)
	a = m.M
	if !(de <= g8) {
		l = aY
		k = y
		n = de
		o = af
		p = 0
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < df {
		goto J
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dg
	if dg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
J:
	ag = Fn1090(m, y, dc)
	a = m.M
	if ag == 0 {
		aq = aY
		ar = y
		goto g
	}
	dh = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[23])))
	hb = m.Env.PyDict_SetItem(m, ha, dc, ag)
	a = m.M
	if !(dh <= hb) {
		l = aY
		k = y
		n = dh
		o = ag
		p = 0
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < di {
		goto K
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dj
	if dj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		goto L
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[44])))
	ah = Fn1091(m, hd)
	a = m.M
	if ah == 0 {
		goto M
	}
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[36])))
	aw = Fn1091(m, hf)
	a = m.M
	if aw != 0 {
		goto aV
	}
	e = 63
	f = ah
	g = 0
	goto b
M:
	c = 1
	d = 63
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ai = Fn1092(m, ah, b+52, -2147483647)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto N
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	if ai == 0 {
		goto M
	}
	dq = 0
	dr = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[23])))
	hh = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[55])))
	hi = m.Env.PyDict_SetItem(m, hg, hh, ai)
	a = m.M
	if !(dq <= hi) {
		u = 63
		v = ai
		w = dq
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ds {
		goto P
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dt
	if dt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
P:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		c = 1
		d = 66
		goto a
	}
	du = 0
	aj = 66
	dv = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[56])))
	hk = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[57])))
	hl = m.Env.PyDict_SetItem(m, h, hj, hk)
	a = m.M
	if hl < du {
		u = aj
		v = h
		w = du
		goto d
	}
	dw = 0
	dx = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[58])))
	hn = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[59])))
	ho = m.Env.PyDict_SetItem(m, h, hm, hn)
	a = m.M
	if ho < dw {
		u = aj
		v = h
		w = dw
		goto d
	}
	dy = 0
	dz = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[60])))
	hq = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[61])))
	hr = m.Env.PyDict_SetItem(m, h, hp, hq)
	a = m.M
	if hr < dy {
		u = aj
		v = h
		w = dy
		goto d
	}
	bv = 0
	dA = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[62])))
	ht = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[48])))
	hu = m.Env.PyDict_SetItem(m, h, hs, ht)
	a = m.M
	if hu < bv {
		u = aj
		v = h
		w = bv
		goto d
	}
	ax = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[63])))
	hw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[64])))
	hx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[23])))
	hy = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[65])))
	q = Fn1093(m, ax+745616, hv, hw, hx, hy)
	a = m.M
	if q == 0 {
		u = aj
		v = h
		w = bv
		goto d
	}
	hz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	aZ = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[66])))
	dB = m.Env.PyObject_CallObject(m, hB, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = dB
	if dB == 0 {
		l = aj
		k = h
		n = q
		o = aZ
		p = 0
		goto c
	}
	dC = 69
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[53])))
	G = Fn1091(m, hD)
	a = m.M
	if G == 0 {
		l = dC
		k = h
		n = q
		o = aZ
		p = 0
		goto c
	}
	hE = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[67])))
	hF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if dE == 0 {
		goto aW
	}
	hG = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, G, dD)
	a = m.M
	bw = hG
aX:
	if bw == 0 {
		l = dC
		k = h
		n = q
		o = aZ
		p = G
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = h
	hI = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(hI)+8)) = bw
	hJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = hJ + 488
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay + 1
	if ay == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	dH = 0
	dI = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[23])))
	hL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[63])))
	hM = m.Env.PyDict_SetItem(m, hK, hL, q)
	a = m.M
	if dH <= hM {
		goto aY
	}
	e = 66
	f = q
	g = dH
	goto b
aW:
	hH = m.Env.PyObject_GetAttr(m, G, dD)
	a = m.M
	bw = hH
	goto aX
aY:
	dJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dJ {
		goto R
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dK
	if dK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = 1
		d = 87
		goto a
	}
	dL = 0
	az = 87
	dM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[56])))
	hO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[57])))
	hP = m.Env.PyDict_SetItem(m, i, hN, hO)
	a = m.M
	if hP < dL {
		e = az
		f = i
		g = dL
		goto b
	}
	dN = 0
	dO = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[58])))
	hR = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[59])))
	hS = m.Env.PyDict_SetItem(m, i, hQ, hR)
	a = m.M
	if hS < dN {
		e = az
		f = i
		g = dN
		goto b
	}
	dP = 0
	dQ = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[68])))
	hU = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[69])))
	hV = m.Env.PyDict_SetItem(m, i, hT, hU)
	a = m.M
	if hV < dP {
		e = az
		f = i
		g = dP
		goto b
	}
	bx = 0
	dR = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[62])))
	hX = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[70])))
	hY = m.Env.PyDict_SetItem(m, i, hW, hX)
	a = m.M
	if hY < bx {
		e = az
		f = i
		g = bx
		goto b
	}
	aA = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[71])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[64])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23])))
	h2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[72])))
	r = Fn1093(m, aA+745632, hZ, h0, h1, h2)
	a = m.M
	if r == 0 {
		e = az
		f = i
		g = bx
		goto b
	}
	h3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	a0 = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[66])))
	dS = m.Env.PyObject_CallObject(m, h5, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = dS
	dT = 87
	if dS == 0 {
		l = dT
		k = r
		n = i
		o = 0
		p = a0
		goto c
	}
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[53])))
	H = Fn1091(m, h7)
	a = m.M
	if H == 0 {
		l = 90
		k = r
		n = i
		o = 0
		p = a0
		goto c
	}
	h8 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[73])))
	h9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if dV == 0 {
		goto aZ
	}
	ia = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, H, dU)
	a = m.M
	by = ia
a0:
	if by != 0 {
		goto a1
	}
	l = 90
	k = r
	n = i
	o = H
	p = a0
	goto c
aZ:
	ib = m.Env.PyObject_GetAttr(m, H, dU)
	a = m.M
	by = ib
	goto a0
a1:
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = i
	ic = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(ic)+8)) = by
	id = m.G2
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = id + 489
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
	if aB == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	dY = 0
	dZ = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[23])))
	ig = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[71])))
	ih = m.Env.PyDict_SetItem(m, ie, ig, r)
	a = m.M
	if ih < dY {
		u = dT
		v = r
		w = dY
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c = 1
		d = 107
		goto a
	}
	bz = 0
	d2 = 107
	d3 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[62])))
	ij = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[74])))
	ik = m.Env.PyDict_SetItem(m, A, ii, ij)
	a = m.M
	if ik < bz {
		u = d2
		v = A
		w = bz
		goto d
	}
	aC = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[75])))
	im = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[64])))
	in = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[23])))
	io = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[76])))
	I = Fn1093(m, aC+745648, il, im, in, io)
	a = m.M
	if I == 0 {
		u = d2
		v = A
		w = bz
		goto d
	}
	ip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = A
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
	if aD == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	d4 = 0
	d5 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[23])))
	ir = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[75])))
	is = m.Env.PyDict_SetItem(m, iq, ir, I)
	a = m.M
	if !(d4 <= is) {
		e = 107
		f = I
		g = d4
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto U
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	d8 = 152
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[75])))
	aE = Fn1091(m, iu)
	a = m.M
	if aE == 0 {
		c = 1
		d = d8
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ak = Fn1092(m, aE, b+52, -2147483648)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d9 {
		goto V
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ea
	if ea != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
V:
	if ak == 0 {
		c = 1
		d = d8
		goto a
	}
	eb = 0
	ec = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[23])))
	iw = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[77])))
	ix = m.Env.PyDict_SetItem(m, iv, iw, ak)
	a = m.M
	if !(eb <= ix) {
		e = 152
		f = ak
		g = eb
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ed {
		goto W
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ee
	if ee != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	ef = 0
	al = m.Env.PyList_New(m, ef)
	a = m.M
	if al == 0 {
		c = 1
		d = 155
		goto a
	}
	eg = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[23])))
	iz = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[78])))
	iA = m.Env.PyDict_SetItem(m, iy, iz, al)
	a = m.M
	if !(0 <= iA) {
		e = 155
		f = al
		g = ef
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eh {
		goto X
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ei
	if ei != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[46])))
	J = Fn1091(m, iC)
	a = m.M
	if J == 0 {
		goto Y
	}
	iD = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[79])))
	iE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if ek == 0 {
		goto a2
	}
	iF = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, J, ej)
	a = m.M
	W = iF
a3:
	if W != 0 {
		goto a4
	}
	u = 157
	v = J
	w = 0
	goto d
Y:
	c = 1
	d = 157
	goto a
a2:
	iG = m.Env.PyObject_GetAttr(m, J, ej)
	a = m.M
	W = iG
	goto a3
a4:
	el = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < el {
		goto Z
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = em
	if em != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[50])))
	aF = Fn1091(m, iI)
	a = m.M
	if aF == 0 {
		en = 0
		a7 = 157
		a8 = en
		a9 = W
		ba = en
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	am = Fn1092(m, W, b+52, -2147483646)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eo {
		goto aa
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep
	if ep != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aa:
	eq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eq {
		goto ab
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = er
	if er != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	if am == 0 {
		goto Y
	}
	es = 0
	et = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[23])))
	iM = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[81])))
	iN = m.Env.PyDict_SetItem(m, iL, iM, am)
	a = m.M
	if !(es <= iN) {
		e = 157
		f = am
		g = es
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eu {
		goto ac
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ev
	if ev != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[81])))
	K = Fn1091(m, iP)
	a = m.M
	if K == 0 {
		goto ad
	}
	iQ = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[82])))
	iR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if ex == 0 {
		goto a5
	}
	iS = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, K, ew)
	a = m.M
	B = iS
a6:
	if B != 0 {
		goto a7
	}
	u = 159
	v = K
	w = 0
	goto d
ad:
	c = 1
	d = 159
	goto a
a5:
	iT = m.Env.PyObject_GetAttr(m, K, ew)
	a = m.M
	B = iT
	goto a6
a7:
	ey = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	iU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iV = m.G27
	if iU == iV {
		goto a8
	}
	aG = B
	bC = 0
	eE = cd
	eF = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iX
	t = Fn1092(m, aG, eE, eF)
	a = m.M
	Fn1082(m, bC)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eG {
		goto af
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eH
	if eH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
af:
	if t == 0 {
		goto ad
	}
	eI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iY = m.G28
	if eI == iY {
		goto ba
	}
	iZ = m.G29
	if eI != iZ {
		goto bb
	}
ba:
	eJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if eJ <= 1073741823 {
		goto bc
	}
	aH = 0
	a5 = 0
	j = t
q:
	C = a5
r:
	if aH != 0 {
		goto bd
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i3 = m.G28
	eP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i2 != i3 {
		goto be
	}
	if eP <= C {
		goto k
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(i4+C<<2)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if eQ < 1073741824 {
		eS = eQ
		bG = bE
		goto ag
	}
	bH = bE
ah:
	ao = bH
	a6 = C + 1
bf:
	fc = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[23])))
	jB = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[84])))
	jC = m.Env.PyDict_SetItem(m, jA, jB, ao)
	a = m.M
	if 0 <= jC {
		goto bg
	}
	e = 159
	f = ao
	g = j
	goto b
a8:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eA + 1
bh:
	eB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eB {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eB + 1
bi:
	eC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eC {
		goto ai
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eD
	if eD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ai:
	aG = bA
	bC = bB
	eE = b + 48
	eF = 2
	goto a9
aj:
	if 1073741823 < bD {
		aH = a2
		a5 = a3
		j = a4
		goto q
	}
	eO = bD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eO
	if eO != 0 {
		aH = a2
		a5 = a3
		j = a4
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aH = a2
	a5 = a3
	j = a4
	goto q
bb:
	eM = 159
	a1 = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if a1 != 0 {
		goto bj
	}
	e = eM
	f = t
	g = 0
	goto b
bc:
	eK = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = eK
	eL = 0
	bD = eK
	a2 = eL
	a3 = eL
	a4 = t
	goto aj
bj:
	i0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(i0)+112))
	if eN == 0 {
		e = eM
		f = t
		g = a1
		goto b
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(t)))
	bD = i1
	a2 = eN
	a3 = -1
	a4 = a1
	goto aj
k:
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eV {
		goto ak
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eW
	if eW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D != 0 {
		goto bk
	}
	c = 1
	d = 163
	goto a
bd:
	eT = m.T0[aH].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if eT != 0 {
		ao = eT
		a6 = C
		goto bf
	}
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto k
	}
	i5 = m.G18
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = Fn1096(m, eU, i6)
	a = m.M
	if i7 != 0 {
		goto bl
	}
	P = 159
	Q = j
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(bG))) = eS + 1
	bH = bG
	goto ah
be:
	if eP <= C {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+16+C<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eR {
		bH = bF
		goto ah
	}
	eS = eR
	bG = bF
	goto ag
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bk:
	eX = 163
	eY = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[62])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[74])))
	ja = m.Env.PyDict_SetItem(m, D, i8, i9)
	a = m.M
	if ja < 0 {
		P = eX
		Q = D
		goto j
	}
	aI = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[85])))
	jc = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[64])))
	jd = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[23])))
	je = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[86])))
	L = Fn1093(m, aI+745664, jb, jc, jd, je)
	a = m.M
	if L == 0 {
		P = eX
		Q = D
		goto j
	}
	jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = D
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ + 1
	if aJ == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	eZ = 0
	e0 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[23])))
	jh = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[85])))
	ji = m.Env.PyDict_SetItem(m, jg, jh, L)
	a = m.M
	if !(eZ <= ji) {
		e = 163
		f = L
		g = eZ
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e1 {
		goto al
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e2
	if e2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = 1
		d = 167
		goto a
	}
	e3 = 0
	bI = 167
	e4 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[87])))
	jk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[74])))
	jl = m.Env.PyDict_SetItem(m, x, jj, jk)
	a = m.M
	if jl < e3 {
		e = bI
		f = x
		g = e3
		goto b
	}
	e5 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[62])))
	jn = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[70])))
	jo = m.Env.PyDict_SetItem(m, x, jm, jn)
	a = m.M
	if !(0 <= jo) {
		e = bI
		f = x
		g = 0
		goto b
	}
	aK = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[88])))
	jq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[64])))
	jr = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[23])))
	js = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[89])))
	N = Fn1093(m, aK+745680, jp, jq, jr, js)
	a = m.M
	if N == 0 {
		e = bI
		f = x
		g = 0
		goto b
	}
	jt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = x
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
	if aL == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	e6 = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[23])))
	jv = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[88])))
	jw = m.Env.PyDict_SetItem(m, ju, jv, N)
	a = m.M
	if !(0 <= jw) {
		P = 167
		Q = N
		goto j
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e7 {
		goto am
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e8
	if e8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		goto e
	}
	e9 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[23])))
	jy = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[90])))
	jz = m.Env.PyDict_SetItem(m, jx, jy, an)
	a = m.M
	if !(0 <= jz) {
		P = 1
		Q = an
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fa {
		F = b
		goto f
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fb
	if fb != 0 {
		F = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	F = b
	goto f
bg:
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto an
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
an:
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[84])))
	O = Fn1091(m, jE)
	a = m.M
	if O == 0 {
		X = 160
		Y = j
		goto i
	}
	jF = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[91])))
	jG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if fg == 0 {
		goto bm
	}
	jH = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, O, ff)
	a = m.M
	E = jH
bn:
	if E != 0 {
		goto bo
	}
	fh = 0
	l = 160
	k = O
	n = fh
	o = fh
	p = j
	goto c
bm:
	jI = m.Env.PyObject_GetAttr(m, O, ff)
	a = m.M
	E = jI
	goto bn
bo:
	fi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fi {
		goto ao
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fj
	if fj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	jJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jK = m.G27
	if jJ == jK {
		goto bp
	}
	aM = E
	bL = 0
	fo = -2147483648
	fp = cd
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	ap = Fn1092(m, aM, fp, fo)
	a = m.M
	Fn1082(m, bL)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fq {
		goto ap
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fr
	if fr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	if ap != 0 {
		goto br
	}
	X = 160
	Y = j
	goto i
bp:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fk {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fk + 1
bs:
	fl = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fl {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fl + 1
bt:
	fm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fm {
		goto aq
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fn
	if fn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aq:
	aM = bJ
	bL = bK
	fo = 1
	fp = b + 48
	goto bq
br:
	fs = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[23])))
	jM = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[84])))
	jN = m.Env.PyDict_SetItem(m, jL, jM, ap)
	a = m.M
	if !(0 <= jN) {
		e = 160
		f = ap
		g = j
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ft {
		C = a6
		goto r
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fu
	if fu != 0 {
		C = a6
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	C = a6
	goto r
av:
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV != 0 {
		F = b
		goto f
	}
	jW = m.G1
	jX = m.G3
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	m.Env.PyErr_SetString(m, jY, jW+59326)
	a = m.M
	F = b
	goto f
ax:
	fP = 0
	goto ay
}
func Fn1555(m *base.Module, l0 int32) int32 {
	a := m.M
	var gt, e, gu, ca, gv, gw, gx, cb, cc, a3, by, cd, ce, cf, cg, ch int32
	var ci, bz, gy, gz, gA, gB, bA, cj, bB, ck, gC, cl, bC, gD, cm, gE int32
	var cn, co, cp, cq, cr, cs, ct, bD, n, aF, cu, cv, bE, gF, gG, am int32
	var a4, T, gH, gI, cw, cx, gJ, cy, cz, bF, aG, gK, gL, bG, a5, bH int32
	var bI, a6, a7, bJ, a8, bK, bL, gM, gN, cA, cB, a9, gO, ba, cC, cD int32
	var gP, cE, cF, cG, gQ, bb, cH, gR, cI, gS, cJ, gT, cK, cL, cM, bM int32
	var I, gU, gV, gW, cN, J, gX, cO, gY, cP, gZ, cQ, g0, cR, g1, cS int32
	var g2, cT, g3, cU, g4, g5, cV, aH, cW, cX, cY, cZ, g6, g7, c0, g8 int32
	var g9, bN, ha, c1, hb, hc, hd, bO, he, hf, hg, hh, bP, hi, hj, c2 int32
	var hk, hl, hm, hn, ho, hp, hq, hr, an, bQ, hs, ht, ao, c3, hu, hv int32
	var hw, c4, c5, bc, hx, hy, ap, c6, hz, hA, hB, c7, c8, c9, hC, hD int32
	var U, da, hE, db, aq, dc, hF, hG, hH, dd, de, df, dg, dh, hI, hJ int32
	var V, di, hK, dj, ar, dk, hL, hM, hN, dl, dm, dn, do, dp, hO, hP int32
	var W, dq, hQ, dr, as, ds, hR, hS, hT, dt, du, dv, dw, dx, hU, D int32
	var dy, dz, bd, dA, at, dB, hV, hW, hX, dC, dD, au, dE, hY, hZ, h0 int32
	var dF, dG, dH, dI, dJ, h1, E, dK, dL, be, dM, av, dN, h2, h3, h4 int32
	var dO, dP, aw, dQ, h5, h6, h7, dR, dS, dT, dU, h8, h9, K, ia, dV int32
	var ib, dW, ic, id, X, dX, dY, ie, ig, aI, ax, dZ, d0, d1, d2, bR int32
	var d3, ih, ii, ij, d4, d5, ik, il, L, im, d6, in, d7, io, ip, Y int32
	var d8, d9, i, ea, eb, ec, bf, f, bS, ed, ee, ef, g, bg, bT, eg int32
	var iq, ir, b, bU, eh, is, it, ei, ej, iu, iv, ek, el, em, iw, ix int32
	var en, eo, iy, iz, ep, eq, er, iA, iB, es, et, iC, iD, eu, ev, ew int32
	var iE, iF, ex, aJ, bh, iG, iH, N, iI, ey, iJ, ez, iK, iL, Z, eA int32
	var eB, iM, iN, eC, iO, iP, eD, aK, aa, eE, eF, eG, eH, iQ, iR, iS int32
	var eI, iT, iU, eJ, eK, eL, eM, iV, iW, eN, eO, eP, iX, iY, eQ, bV int32
	var j, eR, aL, eS, iZ, i0, i1, eT, eU, i2, i3, i4, eV, eW, i5, i6 int32
	var i7, eX, eY, i8, i9, ja, aM, jb, jc, jd, je, k, jf, bi, jg, jh int32
	var eZ, e0, ji, jj, O, jk, e1, jl, e2, jm, jn, bW, e3, e4, jo, jp int32
	var aN, jq, jr, js, e5, jt, ju, e6, e7, e8, e9, ay, h, fa, fb, jv int32
	var jw, jx, fc, fd, jy, jz, jA, fe, ff, jB, jC, jD, bX, fg, jE, jF int32
	var jG, aO, jH, jI, jJ, jK, l, jL, bj, jM, jN, fh, fi, jO, jP, P int32
	var jQ, fj, jR, fk, jS, jT, bY, fl, fm, jU, jV, aP, jW, jX, jY, fn int32
	var jZ, j0, fo, fp, fq, fr, bk, F, bZ, fs, j1, j2, j3, aQ, j4, j5 int32
	var j6, j7, ab, j8, aR, ft, j9, ka, ac, fu, fv, kb, kc, kd, fw, ke int32
	var kf, fx, fy, fz, fA, kg, kh, ad, ki, fB, fC, kj, kk, kl, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, az, fL, fM, km, kn, ko, fN, fO, fP, b0 int32
	var fQ, fR, fS, Q, R, S, fT, b1, G, H, fU, fV, fW, b2, ae, af int32
	var ag, ah, bl, aA, aB, aC, aD, aE, b3, fX, fY, fZ, f0, f1, f2, f3 int32
	var w, o, x, y, z, A, B, C, f4, f5, p, q, r, s, t, u int32
	var v, f6, f7, aS, aT, aU, aV, aW, aX, bm, bn, bo, bp, bq, br, f8 int32
	var f9, aY, aZ, a0, a1, a2, bs, bt, bu, bv, bw, ga, gb, ai, aj, ak int32
	var al, gc, gd, ge, gf, gg, gh, gi, b4, b5, gj, gk, kp, kq, kr, b6 int32
	var b7, gl, gm, c, d, ks, gn, kt, ku, b8, gp, bx, kv, gq, gr, kw int32
	var kx, ky, kz, kA, kB, gs, b9 int32
	var kC, kD int64
	_, _, _, _, _ = gC, jf, jL, j8, ki
	gt = m.G0
	e = gt - 256
	m.G0 = e
	gu = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[92])))
	if ca == 0 {
		goto ap
	}
	if ca != l0 {
		goto aq
	}
	b9 = 0
u:
	m.G0 = e + 256
	return b9
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cb {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cb + 1
ar:
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[92]))) = l0
	a3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[93]))) = a3
	by = 0
	if a3 != 0 {
		goto as
	}
	c = 1
	d = by
a:
	ks = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[92])))
	if gn == 0 {
		goto at
	}
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[93])))
	if d^1|base.B2i32(ku == 0) != 0 {
		bx = gn
		goto au
	}
	b8 = m.G1
	Fn1574(m, b8+5654, c, b8+1087)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[92])))
	if gp == 0 {
		goto f
	}
	bx = gp
au:
	kv = m.G1
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[92]))) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gq {
		goto f
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gr
	if gr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
f:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[92])))
	if kB != 0 {
		goto av
	}
	gs = -1
aw:
	b9 = gs
	goto u
aq:
	gv = m.G1
	gw = m.G6
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetString(m, gx, gv+116107)
	a = m.M
	b9 = -1
	goto u
as:
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cd + 1
ax:
	ce = m.G1
	cf = m.Env.PyImport_AddModuleRef(m, ce+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[94]))) = cf
	if cf == 0 {
		c = 1
		d = by
		goto a
	}
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[95]))) = ch
	if ch == 0 {
		c = 1
		d = by
		goto a
	}
	ci = 0
	bz = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[92])))
	gz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[94])))
	gA = m.Env.PyObject_SetAttrString(m, gy, bz+93996, gz)
	a = m.M
	if !(ci <= gA) {
		c = 1
		d = ci
		goto a
	}
	gB = m.G7
	bA = *(*int32)(unsafe.Add(a, uint32(gB)))
	if bA&-65536 == 51314688 {
		goto ay
	}
	cj = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(bA) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(bA)>>(uint(cj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bB + 5659
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bB + 53884
	ck = e + 48
	gC = m.Env.PyOS_snprintf(m, ck, int32(200), bB+71310, e+cj)
	a = m.M
	cl = 1
	bC = 0
	gD = m.Env.PyErr_WarnEx(m, bC, ck, cl)
	a = m.M
	if gD < bC {
		c = cl
		d = bC
		goto a
	}
ay:
	cm = 0
	gE = m.G1
	cn = m.Env.PyTuple_New(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[96]))) = cn
	if cn == 0 {
		c = 1
		d = cm
		goto a
	}
	co = 0
	cp = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, cp+122704, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[97]))) = cq
	if cq == 0 {
		c = 1
		d = co
		goto a
	}
	cr = 0
	cs = m.G1
	ct = m.Env.PyUnicode_FromStringAndSize(m, cs+122704, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[98]))) = ct
	if ct == 0 {
		c = 1
		d = cr
		goto a
	}
	bD = 0
	n = m.Env.PyBytes_FromStringAndSize(m, bD, int32(2331))
	a = m.M
	if n == bD {
		c = 1
		d = bD
		goto a
	}
	aF = n + 16
	cu = 0
	cv = cu
	bE = cu
az:
	gF = m.G1
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF+194384+bE))))
	am = cv
	a4 = gG | 65280
	T = bE + 1
aA:
	if a4&1 == 0 {
		goto aB
	}
	gH = m.G1
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH+194384+T))))
	*(*uint8)(unsafe.Add(a, uint32(aF+am))) = uint8(gI)
	cw = 1
	a6 = am + cw
	a7 = T + cw
aC:
	if 2331 <= uint32(a6) {
		goto aD
	}
	if a4&512 == 0 {
		cv = a6
		bE = a7
		goto az
	}
	am = a6
	a4 = int32(uint32(a4) >> 1)
	T = a7
	goto aA
aD:
	if a7 != 1520 {
		goto aE
	}
	bJ = 0
	a8 = bJ
	bK = bJ
	bL = bJ
aF:
	gM = m.G1
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM+193904+a8))))
	cA = gN & 127
	cB = 0
	a9 = m.Env.PyUnicode_DecodeUTF8(m, aF+bK, cA, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a9
	if a9 == cB {
		ba = a9
		goto v
	}
	if uint32(bL) < 22 {
		ba = a9
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ba = gO
v:
	if ba != 0 {
		goto aG
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	c = 1
	d = 0
	goto a
aB:
	cx = T + 2
	gJ = m.G1
	cy = gJ + 194384 + T
	cz = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	bF = cz & 255
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(cy+1))))
	if cz <= -1 {
		goto aH
	}
	bG = cx
	a5 = aG
	bH = bF
x:
	bI = a5 + 3
	if bI == 0 {
		goto aI
	}
	base.MemoryCopy(m, aF+am, aF+(am-(bH+a5))+-3, bI)
aI:
	a6 = bI + am
	a7 = bG
	goto aC
aH:
	if !(base.I32_extend8_s(aG) < 0) {
		bG = cx
		a5 = aG & 31
		bH = aG<<2&384 + bF
		goto x
	}
	gK = m.G1
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK+194384+T+2))))
	bG = T + 3
	a5 = gL
	bH = aG<<7&16256 + bF
	goto x
aE:
	kp = m.G1
	kq = m.G6
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	m.Env.PyErr_SetString(m, kr, kp+70322)
	a = m.M
	b6 = 1
	b7 = 0
	gl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gl {
		c = b6
		d = b7
		goto a
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gm
	if gm != 0 {
		c = b6
		d = b7
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = b6
	d = b7
	goto a
aJ:
	gQ = m.G1
	bb = aF + cF
	cH = m.Env.PyBytes_FromStringAndSize(m, bb, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[99]))) = cH
	if cH == 0 {
		goto k
	}
	gR = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, bb+19, int32(409))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[100]))) = cI
	if cI == 0 {
		goto k
	}
	gS = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, bb+428, int32(154))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[101]))) = cJ
	if cJ == 0 {
		goto k
	}
	gT = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, bb+582, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[102]))) = cK
	if cK == 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	bM = 120
aK:
	I = 0
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU+910324+bM)))
	gW = m.Env.PyObject_Hash(m, gV)
	a = m.M
	if gW == -1 {
		goto aL
	}
	cN = bM + 4
	if cN == 616 {
		goto aM
	}
	bM = cN
	goto aK
aG:
	gP = m.G1
	cE = 120
	*(*int32)(unsafe.Add(a, uint32(gP+910324+a8+cE))) = ba
	cF = bK + cA
	cG = bL + 1
	if cG != cE {
		a8 = a8 + 4
		bK = cF
		bL = cG
		goto aF
	}
	goto aJ
k:
	b4 = 1
	b5 = 0
	gj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gj {
		c = b4
		d = b5
		goto a
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gk
	if gk != 0 {
		c = b4
		d = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = b4
	d = b5
	goto a
aM:
	J = 1
	gX = m.G1
	cO = m.Env.PyLong_FromLong(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[103]))) = cO
	if cO == 0 {
		c = J
		d = I
		goto a
	}
	gY = m.G1
	cP = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[104]))) = cP
	if cP == 0 {
		c = J
		d = I
		goto a
	}
	gZ = m.G1
	cQ = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[105]))) = cQ
	if cQ == 0 {
		c = J
		d = I
		goto a
	}
	g0 = m.G1
	cR = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[106]))) = cR
	if cR == 0 {
		c = J
		d = I
		goto a
	}
	g1 = m.G1
	cS = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[107]))) = cS
	if cS == 0 {
		c = J
		d = I
		goto a
	}
	g2 = m.G1
	cT = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[108]))) = cT
	if cT == 0 {
		c = J
		d = I
		goto a
	}
	g3 = m.G1
	cU = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[109]))) = cU
	if cU == 0 {
		c = J
		d = I
		goto a
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 != 0 {
		goto b
	}
	g5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = g5
	cV = 1
	aH = m.Env.PyTuple_Pack(m, cV, e)
	a = m.M
	if aH == 0 {
		goto aN
	}
	cW = m.G1
	cX = Fn1556(m, 0, cW+752960, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[110]))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cY {
		c0 = cX
		goto aO
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cZ
	if cZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aP:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[110])))
	c0 = g7
aO:
	if c0 != 0 {
		goto z
	}
aN:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto z
	}
	c = 1
	d = cV
	goto a
aL:
	c = 1
	d = I
	goto a
b:
	gi = 1
	c = gi
	d = gi
	goto a
z:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		goto b
	}
	bN = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[110])))
	c1 = Fn1556(m, ha, bN+753048, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[111]))) = c1
	if c1 != 0 {
		goto aQ
	}
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb != 0 {
		goto b
	}
aQ:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[112])))
	if hd == 0 {
		goto aR
	}
	bO = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[92])))
	hf = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[113])))
	hg = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[114])))
	hh = m.Env.PyObject_SetAttr(m, he, hf, hg)
	a = m.M
	if hh < 0 {
		goto b
	}
aR:
	bP = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bP == 0 {
		goto b
	}
	hi = m.G1
	hj = m.Env.PyDict_GetItemString(m, bP, hi+5659)
	a = m.M
	if hj != 0 {
		goto aS
	}
	c2 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[92])))
	hl = m.Env.PyDict_SetItemString(m, bP, c2+5659, hk)
	a = m.M
	if hl < 0 {
		goto b
	}
aS:
	hm = Fn1557(m)
	a = m.M
	if hm < 0 {
		goto b
	}
	hn = Fn1558(m)
	a = m.M
	if hn < 0 {
		goto b
	}
	ho = Fn1559(m)
	a = m.M
	if ho < 0 {
		goto b
	}
	hp = Fn1560(m)
	a = m.M
	if hp < 0 {
		goto b
	}
	hq = Fn1561(m)
	a = m.M
	if hq < 0 {
		goto b
	}
	hr = Fn1562(m)
	a = m.M
	if hr < 0 {
		goto b
	}
	an = 1
	bQ = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[115])))
	ao = Fn1563(m, ht, bQ, bQ)
	a = m.M
	if ao == 0 {
		c = 4
		d = an
		goto a
	}
	c3 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[93])))
	hv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[115])))
	hw = m.Env.PyDict_SetItem(m, hu, hv, ao)
	a = m.M
	if 0 <= hw {
		goto aT
	}
	aC = 4
	aD = ao
	aE = bQ
j:
	b3 = 0
	fX = aC
	fY = aD
	fZ = b3
	f0 = b3
	f1 = aE
	f2 = b3
aU:
	f3 = 0
	w = fX
	o = fY
	x = fZ
	y = f3
	z = f0
	A = f1
	B = f2
	C = f3
c:
	f4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f4 {
		goto A
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f5
	if f5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if y == 0 {
		aS = w
		aT = x
		aU = z
		aV = A
		aW = B
		aX = C
		goto l
	}
	p = w
	q = x
	r = y
	s = z
	t = A
	u = B
	v = C
d:
	f6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f6 {
		aS = p
		aT = q
		aU = s
		aV = t
		aW = u
		aX = v
		goto l
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f7
	if f7 != 0 {
		aS = p
		aT = q
		aU = s
		aV = t
		aW = u
		aX = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aS = p
	aT = q
	aU = s
	aV = t
	aW = u
	aX = v
l:
	if aX == 0 {
		aY = aS
		aZ = aT
		a0 = aU
		a1 = aV
		a2 = aW
		goto m
	}
	bm = aS
	bn = aT
	bo = aU
	bp = aV
	bq = aW
	br = aX
aV:
	f8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f8 {
		aY = bm
		aZ = bn
		a0 = bo
		a1 = bp
		a2 = bq
		goto m
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f9
	if f9 != 0 {
		aY = bm
		aZ = bn
		a0 = bo
		a1 = bp
		a2 = bq
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aY = bm
	aZ = bn
	a0 = bo
	a1 = bp
	a2 = bq
m:
	if a2 == 0 {
		ai = aY
		aj = aZ
		ak = a0
		al = a1
		goto n
	}
	bs = aY
	bt = aZ
	bu = a0
	bv = a1
	bw = a2
aW:
	ga = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ga {
		ai = bs
		aj = bt
		ak = bu
		al = bv
		goto n
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gb
	if gb != 0 {
		ai = bs
		aj = bt
		ak = bu
		al = bv
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ai = bs
	aj = bt
	ak = bu
	al = bv
n:
	if ak == 0 {
		goto o
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gc {
		goto o
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gd
	if gd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	if aj == 0 {
		goto p
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ge {
		goto p
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gf
	if gf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	if al == 0 {
		c = ai
		d = an
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gg {
		c = ai
		d = an
		goto a
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gh
	if gh != 0 {
		c = ai
		d = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	c = ai
	d = an
	goto a
aT:
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c5
	if c5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	bc = 0
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[116])))
	ap = Fn1563(m, hy, bc, bc)
	a = m.M
	if ap == 0 {
		c = 5
		d = an
		goto a
	}
	c6 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[93])))
	hA = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[116])))
	hB = m.Env.PyDict_SetItem(m, hz, hA, ap)
	a = m.M
	if !(0 <= hB) {
		aC = 5
		aD = ap
		aE = bc
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
C:
	c9 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[118])))
	U = Fn1563(m, hD, e+48, 1)
	a = m.M
	if U == 0 {
		c = 7
		d = 1
		goto a
	}
	da = 7
	hE = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[117])))
	aq = Fn1564(m, U, db)
	a = m.M
	if aq == 0 {
		aC = da
		aD = U
		aE = bc
		goto j
	}
	dc = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[93])))
	hH = m.Env.PyDict_SetItem(m, hG, db, aq)
	a = m.M
	if hH < dc {
		ae = da
		af = U
		ag = aq
		ah = dc
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dd {
		goto D
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = de
	if de != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
D:
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto E
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dg
	if dg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	dh = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[120])))
	V = Fn1563(m, hJ, e+48, 1)
	a = m.M
	if V != 0 {
		goto aX
	}
	c = 8
	d = 1
	goto a
i:
	aC = aA
	aD = aB
	aE = 0
	goto j
h:
	bl = 0
	w = ae
	o = af
	x = bl
	y = ag
	z = bl
	A = ah
	B = bl
	C = bl
	goto c
aX:
	di = 8
	hK = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[119])))
	ar = Fn1564(m, V, dj)
	a = m.M
	if ar == 0 {
		aA = di
		aB = V
		goto i
	}
	dk = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[93])))
	hN = m.Env.PyDict_SetItem(m, hM, dj, ar)
	a = m.M
	if hN < dk {
		ae = di
		af = V
		ag = ar
		ah = dk
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dl {
		goto F
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dm
	if dm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
F:
	dn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dn {
		goto G
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = do
	if do != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	dp = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[122])))
	W = Fn1563(m, hP, e+48, 1)
	a = m.M
	if W == 0 {
		c = 9
		d = 1
		goto a
	}
	dq = 9
	hQ = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[121])))
	as = Fn1564(m, W, dr)
	a = m.M
	if as == 0 {
		aA = dq
		aB = W
		goto i
	}
	ds = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[93])))
	hT = m.Env.PyDict_SetItem(m, hS, dr, as)
	a = m.M
	if hT < ds {
		ae = dq
		af = W
		ag = as
		ah = ds
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto H
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
H:
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dv {
		goto I
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dw
	if dw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	dx = m.G1
	kC = *(*int64)(unsafe.Add(a, uint32(dx)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = kC
	hU = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[124])))
	D = Fn1563(m, hU, e+48, 2)
	a = m.M
	if D == 0 {
		c = 10
		d = 1
		goto a
	}
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[125])))
	bd = 10
	dA = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[123])))
	at = Fn1564(m, D, dA)
	a = m.M
	if at == 0 {
		aA = bd
		aB = D
		goto i
	}
	dB = 0
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[93])))
	hX = m.Env.PyDict_SetItem(m, hW, dA, at)
	a = m.M
	if hX < dB {
		ae = bd
		af = D
		ag = at
		ah = dB
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dC {
		goto J
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dD
	if dD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
J:
	au = Fn1564(m, D, dz)
	a = m.M
	if au == 0 {
		aA = bd
		aB = D
		goto i
	}
	dE = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[93])))
	h0 = m.Env.PyDict_SetItem(m, hZ, dz, au)
	a = m.M
	if h0 < dE {
		ae = bd
		af = D
		ag = au
		ah = dE
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dF {
		goto K
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dG
	if dG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	dH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dH {
		goto L
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dI
	if dI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	dJ = m.G1
	kD = *(*int64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = base.I64_rotl(kD, int64(32))
	h1 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[127])))
	E = Fn1563(m, h1, e+48, 2)
	a = m.M
	if E == 0 {
		c = 11
		d = 1
		goto a
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[126])))
	be = 11
	dM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[128])))
	av = Fn1564(m, E, dM)
	a = m.M
	if av == 0 {
		aA = be
		aB = E
		goto i
	}
	dN = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[93])))
	h4 = m.Env.PyDict_SetItem(m, h3, dM, av)
	a = m.M
	if h4 < dN {
		ae = be
		af = E
		ag = av
		ah = dN
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
M:
	aw = Fn1564(m, E, dL)
	a = m.M
	if aw == 0 {
		aA = be
		aB = E
		goto i
	}
	dQ = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[93])))
	h7 = m.Env.PyDict_SetItem(m, h6, dL, aw)
	a = m.M
	if h7 < dQ {
		ae = be
		af = E
		ag = aw
		ah = dQ
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dR {
		goto N
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dS
	if dS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dT {
		goto O
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dU
	if dU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[115])))
	K = Fn1565(m, h9)
	a = m.M
	if K == 0 {
		goto P
	}
	ia = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[129])))
	ib = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dW == 0 {
		goto aY
	}
	ic = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, K, dV)
	a = m.M
	X = ic
aZ:
	if X != 0 {
		goto a0
	}
	fN = 16
	fO = 0
	fP = K
a1:
	b0 = 0
	bm = fN
	bn = b0
	bo = b0
	bp = fO
	bq = b0
	br = fP
	goto aV
P:
	c = 16
	d = 1
	goto a
aY:
	id = m.Env.PyObject_GetAttr(m, K, dV)
	a = m.M
	X = id
	goto aZ
Q:
	b2 = 0
	bs = fV
	bt = b2
	bu = b2
	bv = b2
	bw = fW
	goto aW
e:
	fU = 0
	p = G
	q = fU
	r = b
	s = H
	t = fU
	u = g
	v = f
	goto d
q:
	G = b1
	H = 0
	goto e
g:
	fT = 0
	w = Q
	o = R
	x = fT
	y = b
	z = fT
	A = S
	B = g
	C = f
	goto c
R:
	fS = 0
	w = aL
	o = j
	x = eX
	y = b
	z = fS
	A = fS
	B = g
	C = f
	goto c
a2:
	fQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fQ {
		goto f
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fR
	if fR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto f
a0:
	dX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dX {
		goto S
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dY
	if dY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[113])))
	aI = Fn1565(m, ig)
	a = m.M
	if aI == 0 {
		fV = 16
		fW = X
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aI
	ax = Fn1566(m, X, e+52, -2147483647)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dZ {
		goto T
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d0
	if d0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d1 {
		goto U
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d2
	if d2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	if ax == 0 {
		goto P
	}
	bR = 0
	d3 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[93])))
	ii = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[130])))
	ij = m.Env.PyDict_SetItem(m, ih, ii, ax)
	a = m.M
	if !(bR <= ij) {
		aC = 16
		aD = ax
		aE = bR
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d4 {
		goto V
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d5
	if d5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
V:
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[121])))
	L = Fn1565(m, il)
	a = m.M
	if L == 0 {
		c = 19
		d = 1
		goto a
	}
	im = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[131])))
	in = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if d7 == 0 {
		goto a3
	}
	io = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, L, d6)
	a = m.M
	Y = io
a4:
	if Y != 0 {
		goto a5
	}
	aC = 19
	aD = L
	aE = bR
	goto j
a3:
	ip = m.Env.PyObject_GetAttr(m, L, d6)
	a = m.M
	Y = ip
	goto a4
a5:
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto W
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d9
	if d9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Y
	i = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if i == 0 {
		fV = 19
		fW = Y
		goto Q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ea {
		goto X
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eb
	if eb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ec + 1
a6:
	bf = 19
	f = Fn1567(m, i)
	a = m.M
	if f == 0 {
		bS = 0
		fX = bf
		fY = i
		fZ = bS
		f0 = bS
		f1 = bS
		f2 = i
		goto aU
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto Y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	ef = 0
	g = Fn1568(m, f)
	a = m.M
	if g == 0 {
		bg = 0
		w = bf
		o = i
		x = bg
		y = bg
		z = bg
		A = ef
		B = bg
		C = f
		goto c
	}
	bT = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[132])))
	iq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[133])))
	ir = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[134])))
	b = Fn1569(m, g, f, eg, eg, iq, ir)
	a = m.M
	if b == 0 {
		bU = 0
		w = bf
		o = i
		x = bU
		y = bU
		z = bU
		A = ef
		B = g
		C = f
		goto c
	}
	if f == i {
		goto a7
	}
	eh = 0
	is = m.G1
	it = m.Env.PyDict_SetItemString(m, b, is+95045, i)
	a = m.M
	if it < eh {
		Q = bf
		R = i
		S = eh
		goto g
	}
a7:
	ei = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ei {
		goto Z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ej
	if ej != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iv = m.G9
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[135])))
	em = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[136])))
	if iu != iv {
		goto a8
	}
	iw = m.Env.PyDict_SetItem(m, b, em, el)
	a = m.M
	en = iw
a9:
	eo = 0
	if eo <= en {
		goto ba
	}
	G = 22
	H = eo
	goto e
a8:
	ix = m.Env.PyObject_SetItem(m, b, em, el)
	a = m.M
	en = ix
	goto a9
ba:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iz = m.G9
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[137])))
	er = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[138])))
	if iy != iz {
		goto bb
	}
	iA = m.Env.PyDict_SetItem(m, b, er, eq)
	a = m.M
	es = iA
bc:
	et = 0
	if et <= es {
		goto bd
	}
	G = 23
	H = et
	goto e
bb:
	iB = m.Env.PyObject_SetItem(m, b, er, eq)
	a = m.M
	es = iB
	goto bc
bd:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iD = m.G9
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[139])))
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[140])))
	if iC != iD {
		goto be
	}
	iE = m.Env.PyDict_SetItem(m, b, ew, ev)
	a = m.M
	ex = iE
bf:
	aJ = 0
	if aJ <= ex {
		goto bg
	}
	G = 24
	H = aJ
	goto e
be:
	iF = m.Env.PyObject_SetItem(m, b, ew, ev)
	a = m.M
	ex = iF
	goto bf
bg:
	bh = 27
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[116])))
	N = Fn1565(m, iH)
	a = m.M
	if N == 0 {
		G = bh
		H = aJ
		goto e
	}
	iI = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[141])))
	iJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if ez == 0 {
		goto bh
	}
	iK = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, N, ey)
	a = m.M
	Z = iK
bi:
	if Z != 0 {
		goto bj
	}
	p = bh
	q = N
	r = b
	s = aJ
	t = 0
	u = g
	v = f
	goto d
bh:
	iL = m.Env.PyObject_GetAttr(m, N, ey)
	a = m.M
	Z = iL
	goto bi
bj:
	eA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[140])))
	eC = m.Env.PyObject_GetItem(m, b, iN)
	a = m.M
	if eC != 0 {
		aK = eC
		goto ab
	}
	iO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[140])))
	eD = Fn1565(m, iP)
	a = m.M
	if eD != 0 {
		aK = eD
		goto ab
	}
	p = bh
	q = 0
	r = b
	s = aJ
	t = Z
	u = g
	v = f
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aK
	aa = Fn1566(m, Z, e+52, -2147483647)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eE {
		goto ac
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eF
	if eF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ac:
	eG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eG {
		goto ad
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eH
	if eH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ad:
	if aa == 0 {
		b1 = bh
		goto q
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iR = m.G9
	iS = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[142])))
	if iQ != iR {
		goto bk
	}
	iT = m.Env.PyDict_SetItem(m, b, eI, aa)
	a = m.M
	eJ = iT
bl:
	eK = 0
	if eK <= eJ {
		goto bm
	}
	Q = 27
	R = aa
	S = eK
	goto g
bk:
	iU = m.Env.PyObject_SetItem(m, b, eI, aa)
	a = m.M
	eJ = iU
	goto bl
bm:
	eL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eL {
		goto ae
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eM
	if eM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ae:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = m.G9
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[109])))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[143])))
	if iV != iW {
		goto bn
	}
	iX = m.Env.PyDict_SetItem(m, b, eP, eO)
	a = m.M
	eQ = iX
bo:
	bV = 0
	if bV <= eQ {
		goto bp
	}
	G = 28
	H = bV
	goto e
bn:
	iY = m.Env.PyObject_SetItem(m, b, eP, eO)
	a = m.M
	eQ = iY
	goto bo
bp:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		G = 31
		H = bV
		goto e
	}
	eR = 0
	aL = 31
	eS = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[144])))
	i0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[145])))
	i1 = m.Env.PyDict_SetItem(m, j, iZ, i0)
	a = m.M
	if i1 < eR {
		Q = aL
		R = j
		S = eR
		goto g
	}
	eT = 0
	eU = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[146])))
	i3 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[147])))
	i4 = m.Env.PyDict_SetItem(m, j, i2, i3)
	a = m.M
	if i4 < eT {
		Q = aL
		R = j
		S = eT
		goto g
	}
	eV = 0
	eW = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[148])))
	i6 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[149])))
	i7 = m.Env.PyDict_SetItem(m, j, i5, i6)
	a = m.M
	if i7 < eV {
		Q = aL
		R = j
		S = eV
		goto g
	}
	eX = 0
	eY = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[150])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[119])))
	ja = m.Env.PyDict_SetItem(m, j, i8, i9)
	a = m.M
	if ja < eX {
		goto R
	}
	aM = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[151])))
	jc = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[133])))
	jd = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[93])))
	je = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[152])))
	k = Fn1570(m, aM+752912, jb, jc, jd, je)
	a = m.M
	if k == 0 {
		goto R
	}
	jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	bi = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[153])))
	eZ = m.Env.PyObject_CallObject(m, jh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = eZ
	if eZ == 0 {
		w = aL
		o = j
		x = 0
		y = b
		z = bi
		A = k
		B = g
		C = f
		goto c
	}
	e0 = 35
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[121])))
	O = Fn1565(m, jj)
	a = m.M
	if O == 0 {
		w = e0
		o = j
		x = 0
		y = b
		z = bi
		A = k
		B = g
		C = f
		goto c
	}
	jk = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[154])))
	jl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if e2 == 0 {
		goto bq
	}
	jm = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, O, e1)
	a = m.M
	bW = jm
br:
	if bW == 0 {
		w = e0
		o = j
		x = O
		y = b
		z = bi
		A = k
		B = g
		C = f
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e3 {
		goto af
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = j
	jo = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(jo)+8)) = bW
	jp = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = jp + 761
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aN + 1
	if aN == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jr = m.G9
	js = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[155])))
	if jq != jr {
		goto bs
	}
	jt = m.Env.PyDict_SetItem(m, b, e5, k)
	a = m.M
	e6 = jt
bt:
	e7 = 0
	if e7 <= e6 {
		goto bu
	}
	p = 31
	q = 0
	r = b
	s = e7
	t = k
	u = g
	v = f
	goto d
bq:
	jn = m.Env.PyObject_GetAttr(m, O, e1)
	a = m.M
	bW = jn
	goto br
bs:
	ju = m.Env.PyObject_SetItem(m, b, e5, k)
	a = m.M
	e6 = ju
	goto bt
bu:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e8 {
		goto ag
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e9
	if e9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	ay = 99
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b1 = ay
		goto q
	}
	fa = 0
	fb = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[144])))
	jw = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[145])))
	jx = m.Env.PyDict_SetItem(m, h, jv, jw)
	a = m.M
	if !(fa <= jx) {
		p = ay
		q = 0
		r = b
		s = fa
		t = h
		u = g
		v = f
		goto d
	}
	fc = 0
	fd = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[146])))
	jz = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[147])))
	jA = m.Env.PyDict_SetItem(m, h, jy, jz)
	a = m.M
	if !(fc <= jA) {
		p = ay
		q = 0
		r = b
		s = fc
		t = h
		u = g
		v = f
		goto d
	}
	fe = 0
	ff = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[156])))
	jC = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[157])))
	jD = m.Env.PyDict_SetItem(m, h, jB, jC)
	a = m.M
	if !(fe <= jD) {
		p = ay
		q = 0
		r = b
		s = fe
		t = h
		u = g
		v = f
		goto d
	}
	bX = 0
	fg = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[150])))
	jF = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[158])))
	jG = m.Env.PyDict_SetItem(m, h, jE, jF)
	a = m.M
	if !(bX <= jG) {
		p = ay
		q = 0
		r = b
		s = bX
		t = h
		u = g
		v = f
		goto d
	}
	aO = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[159])))
	jI = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[133])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[93])))
	jK = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[160])))
	l = Fn1570(m, aO+752928, jH, jI, jJ, jK)
	a = m.M
	if l == 0 {
		p = ay
		q = 0
		r = b
		s = bX
		t = h
		u = g
		v = f
		goto d
	}
	jL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	bj = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[153])))
	fh = m.Env.PyObject_CallObject(m, jN, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = fh
	fi = 99
	if fh == 0 {
		w = fi
		o = l
		x = bj
		y = b
		z = 0
		A = h
		B = g
		C = f
		goto c
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[121])))
	P = Fn1565(m, jP)
	a = m.M
	if P == 0 {
		w = 103
		o = l
		x = bj
		y = b
		z = 0
		A = h
		B = g
		C = f
		goto c
	}
	jQ = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[161])))
	jR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if fk == 0 {
		goto bv
	}
	jS = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, P, fj)
	a = m.M
	bY = jS
bw:
	if bY != 0 {
		goto bx
	}
	w = 103
	o = l
	x = bj
	y = b
	z = P
	A = h
	B = g
	C = f
	goto c
bv:
	jT = m.Env.PyObject_GetAttr(m, P, fj)
	a = m.M
	bY = jT
	goto bw
bx:
	fl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fl {
		goto ah
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fm
	if fm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = h
	jU = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(jU)+8)) = bY
	jV = m.G2
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = jV + 762
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jX = m.G9
	jY = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[162])))
	if jW != jX {
		goto by
	}
	jZ = m.Env.PyDict_SetItem(m, b, fn, l)
	a = m.M
	fo = jZ
bz:
	fp = 0
	if fo < fp {
		Q = fi
		R = l
		S = fp
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fq {
		goto ai
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fr
	if fr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	bk = 119
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		b1 = bk
		goto q
	}
	bZ = 0
	fs = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[150])))
	j2 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[163])))
	j3 = m.Env.PyDict_SetItem(m, F, j1, j2)
	a = m.M
	if bZ <= j3 {
		goto bA
	}
	p = bk
	q = F
	r = b
	s = bZ
	t = 0
	u = g
	v = f
	goto d
by:
	j0 = m.Env.PyObject_SetItem(m, b, fn, l)
	a = m.M
	fo = j0
	goto bz
bA:
	aQ = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[164])))
	j5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[133])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[93])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[165])))
	ab = Fn1570(m, aQ+752944, j4, j5, j6, j7)
	a = m.M
	if ab == 0 {
		p = bk
		q = F
		r = b
		s = bZ
		t = 0
		u = g
		v = f
		goto d
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = F
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aR + 1
	if aR == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ft
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ab
	ac = Fn1566(m, ka, e+52, -2147483647)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fu {
		goto aj
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fv
	if fv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	if ac == 0 {
		G = bk
		H = ft
		goto e
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kc = m.G9
	kd = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[167])))
	if kb != kc {
		goto bB
	}
	ke = m.Env.PyDict_SetItem(m, b, fw, ac)
	a = m.M
	fx = ke
bC:
	fy = 0
	if fy <= fx {
		goto bD
	}
	Q = 119
	R = ac
	S = fy
	goto g
bB:
	kf = m.Env.PyObject_SetItem(m, b, fw, ac)
	a = m.M
	fx = kf
	goto bC
bD:
	fz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fz {
		goto ak
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fA
	if fA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[132])))
	ad = Fn1573(m, g, kh, f, b)
	a = m.M
	if ad == 0 {
		G = 19
		H = 0
		goto e
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	fB = 0
	fC = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[93])))
	kk = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[132])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, ad)
	a = m.M
	if !(fB <= kl) {
		Q = 19
		R = ad
		S = fB
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fD {
		goto al
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fE
	if fE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	fF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fF {
		goto am
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	if fG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
am:
	fH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fH {
		goto an
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fI
	if fI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	fJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fJ {
		goto ao
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fK
	if fK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		goto b
	}
	fL = 0
	fM = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[93])))
	kn = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[168])))
	ko = m.Env.PyDict_SetItem(m, km, kn, az)
	a = m.M
	if fL <= ko {
		goto a2
	}
	fN = 1
	fO = fL
	fP = az
	goto a1
at:
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw != 0 {
		goto f
	}
	kx = m.G1
	ky = m.G3
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	m.Env.PyErr_SetString(m, kz, kx+5654)
	a = m.M
	goto f
av:
	gs = 0
	goto aw
}
func Fn3010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, gd, b, bW, a9, ba, bX, bb, bY, bc, bZ, bd, ge, gf, b0, gg int32
	var b1, gh, b2, ay, gi, be, gj, az, b3, bf, bg, b4, bh, b5, gk, b6 int32
	var gl, b7, ah, gm, b8, b9, gn, gp, gq, u, ai, bi, bj, ca, gr, bk int32
	var gs, aj, cb, cc, gt, gu, gv, bl, bm, cd, w, gw, gx, aA, bn, ce int32
	var cf, cg, ch, P, ak, ci, cj, ck, al, cl, cm, cn, co, cp, cq, cr int32
	var bo, cs, gy, bp, gz, am, ct, cu, gA, gB, gC, cv, v, gD, gE, aB int32
	var bq, cw, cx, cy, cz, cA, an, cB, cC, gF, gG, cD, gH, aC, cE, cF int32
	var cG, cH, cI, x, gI, cJ, cK, C, gJ, cL, cM, gK, gL, cN, c, cO int32
	var gM, cP, cQ, D, cR, cS, cT, aD, gN, E, cU, gO, aE, aF, cV, cW int32
	var cX, cY, ao, Q, cZ, c0, br, h, c1, c2, c3, c4, c5, c6, c7, bs int32
	var aG, gP, bt, F, gQ, c8, bu, c9, bv, da, gR, G, i, j, bw, gS int32
	var db, aH, bx, gT, gU, gV, dc, dd, gW, gX, r, by, gY, de, df, H int32
	var gZ, dg, dh, di, d, g0, dj, dk, I, dl, dm, dn, aI, g1, J, do int32
	var g2, aJ, bz, dp, dq, dr, ds, ap, dt, R, du, bA, k, dv, dw, dx int32
	var dy, dz, dA, dB, aK, g3, bB, K, g4, dC, bC, dD, bD, dE, g5, L int32
	var s, t, bE, dF, g6, bF, g7, aq, dG, dH, g8, g9, ha, bG, y, hb int32
	var hc, S, T, dI, dJ, bH, bI, dK, dL, N, aL, z, aM, dM, ar, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, hd, d1, he int32
	var d2, hf, aN, d3, d4, aO, d5, d6, d7, bJ, bK, bL, U, hg, d8, hh int32
	var hi, hj, d9, hk, hl, hm, hn, o, ea, eb, ec, ed, ho, hp, hq, hr int32
	var hs, bM, ee, ef, ht, bN, eg, aP, eh, ei, ej, ek, el, em, hu, hv int32
	var en, hw, hx, hy, hz, V, eo, ep, eq, er, hA, hB, bO, es, et, bP int32
	var eu, ev, ew, ex, ey, ez, hC, eA, hD, eB, hE, hF, hG, l, aQ, eC int32
	var eD, n, aR, eE, eF, aS, eG, eH, eI, W, X, Y, Z, hH, eJ, hI int32
	var hJ, hK, eK, hL, hM, hN, hO, p, eL, eM, eN, eO, hP, hQ, hR, hS int32
	var hT, bQ, eP, eQ, hU, bR, eR, aT, eS, eT, eU, eV, aU, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, aV, e7, e8, e9, fa, fb, fc, fd int32
	var hV, hW, fe, hX, hY, hZ, h0, aa, ff, fg, fh, fi, fj, fk, h1, h2 int32
	var fl, fm, q, h3, h4, h5, h6, fn, fo, fp, fq, h7, bS, h8, as, fr int32
	var fs, h9, ia, ib, bT, A, ic, ft, id, fu, ie, ig, ab, fv, ih, ii int32
	var ac, ad, fw, fx, bU, bV, fy, fz, B, O, aW, aX, fA, at, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, e, f, g, aY, fO int32
	var fP, au, av, aw, aZ, fQ, fR, a0, fS, fT, fU, ae, af, ag, fV, fW int32
	var fX, fY, a1, fZ, f0, a2, f1, f2, a3, f3, f4, f5, a4, ij, ik, il int32
	var a5, f6, f7, a6, f8, f9, a7, ga, gb, gc, ax int32
	var im, in int64
	_, _, _ = gm, gq, il
	a8 = 0
	gd = m.G0
	b = gd - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bW = m.G1
	im = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = im
	in = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = in
	if l3 == a8 {
		goto Y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto k
	}
	if a9 == 0 {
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
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 64476
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27185
	gm = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aZ
	}
	b8 = ah + 6388
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	if l2 < 2 {
		goto a1
	}
	b9 = 3
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b9
	gn = m.G10
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, ah+122245, b)
	a = m.M
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 == 0 {
		goto l
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f8 {
		goto l
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f9
	if f9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a7 == 0 {
		goto m
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ga {
		goto m
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gb
	if gb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
m:
	gc = m.G1
	Fn2709(m, gc+64463, 1337, gc+4148)
	a = m.M
	ax = 0
h:
	m.G0 = b + 112
	return ax
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a5 == 0 {
		goto g
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f6 {
		goto g
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f7
	if f7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 64476
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 27185
	ij = m.G10
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, a4+122245, b+32)
	a = m.M
	goto k
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	ca = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[171])))
	bk = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[172])))
	gs = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gr, bk, gs)
	a = m.M
	if aj == bj {
		goto a3
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cb + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	w = aj
a5:
	gw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gx = m.G27
	if gw == gx {
		goto a6
	}
	P = 0
	ak = w
	ci = b + 68
	cj = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	ck = 0
	al = Fn2720(m, ak, ci, cj, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if P == ck {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	cn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ad:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	if al != 0 {
		goto a8
	}
	e = 1338
	f = cp
	g = 0
a:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		au = e
		av = f
		aw = g
		goto i
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fO {
		au = e
		av = f
		aw = g
		goto i
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fP
	if fP != 0 {
		au = e
		av = f
		aw = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	au = e
	av = f
	aw = g
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto o
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto p
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fS {
		goto p
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fT
	if fT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
p:
	fU = m.G1
	Fn2709(m, fU+64463, au, fU+4148)
	a = m.M
	ae = 0
	af = av
	ag = aw
ae:
	if ag == 0 {
		goto q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fV {
		goto q
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fW
	if fW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	if af == 0 {
		goto r
	}
	fX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fX {
		goto r
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fY
	if fY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a1 == 0 {
		goto s
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fZ {
		goto s
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f0
	if f0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a2 == 0 {
		goto t
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f1 {
		goto t
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f2
	if f2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a3 == 0 {
		ax = ae
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f3 {
		ax = ae
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = f4
	if f4 != 0 {
		ax = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ax = ae
	goto h
Y:
	switch l2 + -2 {
	case 0:
		bf = a8
		goto af
	case 1:
		goto a9
	default:
		goto aY
	}
Z:
	bd = 0
	ge = m.G1
	gf = Fn2835(m, l3, l1+l2<<2, b+64, bd, b+88, l2, a9, ge+64476, bd)
	a = m.M
	if gf < bd {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b0 != 0 {
		ay = b0
		goto ba
	}
	gg = m.G21
	b1 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < b1 {
		goto bb
	}
	gh = m.G21
	*(*int32)(unsafe.Add(a, uint32(gh))) = b1 + 1
bb:
	b2 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	ay = b2
ba:
	if 1 < uint32(l2) {
		u = ay
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if gi == 0 {
		f5 = l2
		goto ac
	}
	be = l2 + 1
	if be == 2 {
		u = ay
		goto e
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b+88+be<<2)))
	if gj == 0 {
		f5 = be
		goto ac
	}
	u = ay
	goto e
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bZ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bZ + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bY + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	goto aa
aX:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bX + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	goto ab
af:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b4 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b4 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b5 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b5 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	if bf != 0 {
		u = bf
		goto e
	}
	gk = m.G21
	b6 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < b6 {
		goto bh
	}
	gl = m.G21
	*(*int32)(unsafe.Add(a, uint32(gl))) = b6 + 1
bh:
	b7 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	u = b7
	goto e
a9:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b3 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	bf = az
	goto af
aZ:
	b8 = ah + 6849
	goto a0
a1:
	b9 = 2
	goto a2
a3:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto ag
	}
	gt = m.G13
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, cc, gu)
	a = m.M
	if gv != 0 {
		goto bj
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	e = 1338
	f = bl
	g = bl
	goto a
ag:
	bm = Fn2728(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	if bm != 0 {
		w = bm
		goto a5
	}
	cd = 0
	e = 1338
	f = cd
	g = cd
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
a6:
	aA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ce + 1
bk:
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cf {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cf + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cg {
		goto ah
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ch
	if ch != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	P = bn
	ak = aA
	ci = b + 64
	cj = 3
	goto a7
a8:
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		goto ai
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cr
	if cr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ai:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	cs = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[171])))
	bp = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[173])))
	gz = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bp, gz)
	a = m.M
	if am == bo {
		goto bm
	}
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ct {
		v = am
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ct + 1
	v = am
aj:
	gD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gE = m.G27
	if gD == gE {
		goto bn
	}
	cA = 0
	an = v
	cB = b + 68
	cC = -2147483646
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gG
	cD = 0
	gH = Fn2720(m, an, cB, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gH
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aC == cD {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
u:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ak:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x != 0 {
		goto bp
	}
	au = 1339
	av = 0
	aw = cG
	goto i
j:
	fN = 0
	e = 1339
	f = fN
	g = fN
	goto a
bm:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bq
	}
	gA = m.G13
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, cu, gB)
	a = m.M
	if gC == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cv = Fn2728(m, bp)
	a = m.M
	if cv == 0 {
		goto j
	}
	v = cv
	goto aj
bn:
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cw {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cw + 1
br:
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cx {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cx + 1
bs:
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cy {
		goto al
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cz
	if cz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	cA = aB
	an = bq
	cB = b + 64
	cC = 3
	goto bo
bp:
	gI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[175])))
	C = m.Env.X_PyType_Lookup(m, cJ, cK)
	a = m.M
	if C == 0 {
		goto bt
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gJ)+136))
	if cL != 0 {
		goto bu
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		c = C
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cM + 1
	c = C
am:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cO
	gM = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[176])))
	D = m.Env.X_PyType_Lookup(m, cP, cQ)
	a = m.M
	if D == cO {
		goto bv
	}
	cR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+136))
	if cS != 0 {
		goto bw
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cT + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = D
	cU = cR
by:
	gO = m.G27
	if cU == gO {
		goto bz
	}
	ao = E
	Q = 0
	cZ = b + 68
	c0 = -2147483648
bA:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	h = Fn2720(m, ao, cZ, c0, br)
	a = m.M
	if Q == br {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto v
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
an:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	if h == c5 {
		goto w
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	bs = b + 68
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	bt = gP
bB:
	F = *(*int32)(unsafe.Add(a, uint32(bt)))
	if F == 0 {
		goto bC
	}
	gQ = m.G5
	if F != gQ {
		goto bD
	}
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if c8 != 0 {
		bt = c8
		goto bB
	}
	bu = 0
	G = bu
	i = bu
	j = bu
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bw = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gS
	db = b + 68
	aH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[178])))
	bx = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[179])))
	if bx != gT {
		goto bF
	}
	dc = 24
bG:
	dd = *(*int32)(unsafe.Add(a, uint32(aH+dc)))
	if dd == 0 {
		goto ap
	}
	gW = m.T0[dd].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, db, -2147483646, 0)
	a = m.M
	r = gW
bH:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	if r == by {
		n = by
		goto f
	}
	gY = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(r)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[175])))
	H = m.Env.X_PyType_Lookup(m, de, df)
	a = m.M
	if H == 0 {
		goto bI
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gZ)+136))
	if dg != 0 {
		goto bJ
	}
	dh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dh {
		d = H
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dh + 1
	d = H
aq:
	g0 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[176])))
	I = m.Env.X_PyType_Lookup(m, dj, dk)
	a = m.M
	if I == 0 {
		goto bK
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+136))
	if dm != 0 {
		goto bL
	}
	dn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dn {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dn + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = I
	do = dl
bN:
	g2 = m.G27
	if do == g2 {
		goto bO
	}
	ap = J
	dt = bs
	R = 0
	du = -2147483648
bP:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	k = Fn2720(m, ap, dt, du, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if R == bA {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto x
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dx {
		goto ar
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy
	if dy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dz
	if k == dz {
		goto y
	}
	dA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dA {
		goto as
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bB = g3
bQ:
	K = *(*int32)(unsafe.Add(a, uint32(bB)))
	if K == 0 {
		goto bR
	}
	g4 = m.G5
	if K != g4 {
		goto bS
	}
bR:
	dC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if dC != 0 {
		bB = dC
		goto bQ
	}
	bC = 0
	L = bC
	s = bC
	t = bC
bT:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	dF = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[171])))
	bF = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[180])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, g6, bF, g7)
	a = m.M
	if aq == bE {
		goto bU
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dG {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dG + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	y = aq
bW:
	hb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hc = m.G27
	if hb == hc {
		goto bX
	}
	N = y
	aL = bs
	z = 0
	aM = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	dM = 0
	ar = Fn2720(m, N, aL, aM, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if z == dM {
		goto A
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dN {
		goto A
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dO
	if dO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		goto at
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dR
	if ar == dR {
		goto bY
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dS {
		goto au
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dT
	if dT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	if s == dU {
		goto B
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dV {
		goto B
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dW
	if dW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if L == 0 {
		goto C
	}
	dX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dX {
		goto C
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dY
	if dY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if t == 0 {
		goto D
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dZ {
		goto D
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d0
	if d0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	hd = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[181])))
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if d2 != 0 {
		goto bZ
	}
	hf = m.Env.PyObject_Call(m, d, d1, int32(0))
	a = m.M
	V = hf
av:
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto aw
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ep
	if ep != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	if V == 0 {
		l = k
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eq {
		goto E
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = er
	if er != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eu {
		goto F
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ev
	if ev != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if G == 0 {
		goto G
	}
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ew {
		goto G
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	if ex != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	ey = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ey {
		goto H
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ez
	if ez != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	hC = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[181])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(hD)+64))
	if eB != 0 {
		goto b0
	}
	hE = m.Env.PyObject_Call(m, c, eA, int32(0))
	a = m.M
	aa = hE
ax:
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto ay
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fg
	if fg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	if aa != 0 {
		goto b1
	}
	e = 1339
	f = k
	g = h
	goto a
bu:
	cN = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, C, x, cJ)
	a = m.M
	if cN == 0 {
		goto j
	}
	c = cN
	goto am
bt:
	gK = m.G4
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	m.Env.PyErr_SetObject(m, gL, cK)
	a = m.M
	goto j
c:
	h3 = m.G22
	if u == h3 {
		goto az
	}
	h4 = m.G21
	if u == h4 {
		goto az
	}
	h5 = m.G5
	if u != h5 {
		goto b2
	}
az:
	h6 = m.G22
	fo = base.B2i32(u == h6)
b3:
	if fo == 0 {
		goto b4
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fp
	fq = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[171])))
	bS = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[182])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bS, h8)
	a = m.M
	if as == fp {
		goto b5
	}
	fr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fr {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fr + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	A = as
b7:
	ic = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[183])))
	id = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if fu == 0 {
		goto b8
	}
	ie = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, ai, ft)
	a = m.M
	ab = ie
b9:
	fv = 1343
	if ab == 0 {
		e = fv
		f = q
		g = h
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ii = m.G27
	if ih == ii {
		goto ca
	}
	B = 0
	O = A
	aW = -2147483646
	aX = bs
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	fA = 0
	at = Fn2720(m, O, aX, aW, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	if B == fA {
		goto J
	}
	fB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fB {
		goto J
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fC
	if fC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fD {
		goto aA
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fE
	if fE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	fF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fF {
		goto aB
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fG
	if fG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fH
	if at == fH {
		e = fv
		f = q
		g = h
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fI {
		goto aC
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fJ
	if fJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
b4:
	fK = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < fL {
		ae = fK
		af = q
		ag = h
		goto ae
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(fM))) = fL + 1
	ae = fM
	af = q
	ag = h
	goto ae
w:
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aD
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	e = 1339
	f = 0
	g = 0
	goto a
bv:
	h1 = m.G4
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetObject(m, h2, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto w
bw:
	aD = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, D, x, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	if aD == 0 {
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	E = aD
	cU = gN
	goto by
bz:
	aE = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cV {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cV + 1
cb:
	cW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cW + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto aE
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cY
	if cY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	ao = aF
	Q = aE
	cZ = b + 64
	c0 = 1
	goto bA
bD:
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c9 + 1
cd:
	bv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	da = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < da {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = da + 1
ce:
	gR = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	i = gR
	j = bv
	goto bE
ap:
	gX = m.Env.PyObject_VectorcallDict(m, aH, db, int32(-2147483646), int32(0))
	a = m.M
	r = gX
	goto bH
bF:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+85)))
	if gU&8 == 0 {
		goto ap
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	dc = gV
	goto bG
aF:
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
	q = fj
	goto c
b0:
	hV = m.G1
	hW = m.Env.Py_EnterRecursiveCall(m, hV+12537)
	a = m.M
	if hW != 0 {
		goto aG
	}
	fe = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fe != 0 {
		aa = fe
		goto ax
	}
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX != 0 {
		goto aG
	}
	hY = m.G1
	hZ = m.G16
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	m.Env.PyErr_SetString(m, h0, hY+50997)
	a = m.M
aG:
	aa = 0
	goto ax
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eE {
		goto K
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eF
	if eF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
K:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto L
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eH
	if eH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
L:
	eI = m.G1
	Fn2709(m, eI+64463, 1340, eI+4148)
	a = m.M
	Fn2710(m, aG, b+100, b+108, b+104)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if Z == 0 {
		goto M
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(hH)+64))
	if eJ != 0 {
		goto cf
	}
	hI = m.Env.PyObject_Call(m, c, Z, int32(0))
	a = m.M
	p = hI
aH:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto aI
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	eN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aJ:
	if p == 0 {
		goto M
	}
	hP = m.G22
	if p == hP {
		goto aK
	}
	hQ = m.G21
	if p == hQ {
		goto aK
	}
	hR = m.G5
	if p != hR {
		goto cg
	}
aK:
	hS = m.G22
	bQ = base.B2i32(p == hS)
ch:
	eP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eP {
		goto aL
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eQ
	if eQ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	if bQ < 0 {
		goto M
	}
	if bQ != 0 {
		goto ci
	}
	hU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2748(m, hU, W, X, Y)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
M:
	eR = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = G
	if aT == 0 {
		goto N
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
N:
	if j == 0 {
		goto O
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eU {
		goto O
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eV
	if eV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	aU = 1339
	if i == 0 {
		e = aU
		f = n
		g = h
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eW {
		e = aU
		f = n
		g = h
		goto a
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eX
	if eX != 0 {
		e = aU
		f = n
		g = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = aU
	f = n
	g = h
	goto a
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		n = l
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eC {
		n = l
		goto f
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eD
	if eD != 0 {
		n = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	n = l
	goto f
aM:
	l = 0
	goto b
bI:
	hF = m.G4
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	m.Env.PyErr_SetObject(m, hG, df)
	a = m.M
	goto aM
bJ:
	di = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, H, r, de)
	a = m.M
	if di == 0 {
		goto aM
	}
	d = di
	goto aq
cj:
	Fn2690(m, bJ)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	Fn2690(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	Fn2690(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	Fn2711(m, aK, s, L, t)
	a = m.M
	goto E
y:
	bO = 0
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		l = bO
		goto b
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		l = bO
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = bO
	goto b
bK:
	hA = m.G4
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetObject(m, hB, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto y
bL:
	aI = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, I, r, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	if aI == 0 {
		goto y
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	J = aI
	do = g1
	goto bN
bO:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dp {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dp + 1
ck:
	dq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dq {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dq + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dr {
		goto aN
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ds
	if ds != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	ap = aJ
	dt = b + 64
	R = bz
	du = 1
	goto bP
bS:
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dD + 1
cm:
	bD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dE {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dE + 1
cn:
	g5 = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	L = K
	s = bD
	t = g5
	goto bT
bZ:
	hu = m.G1
	hv = m.Env.Py_EnterRecursiveCall(m, hu+12537)
	a = m.M
	if hv != 0 {
		goto aO
	}
	en = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, d, d1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if en != 0 {
		V = en
		goto av
	}
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw != 0 {
		goto aO
	}
	hx = m.G1
	hy = m.G16
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetString(m, hz, hx+50997)
	a = m.M
aO:
	V = 0
	goto av
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aO == 0 {
		goto P
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d5 {
		goto P
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d6
	if d6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
P:
	d7 = m.G1
	Fn2709(m, d7+64463, 1341, d7+4148)
	a = m.M
	Fn2710(m, aK, b+104, b+108, b+100)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	U = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if U == 0 {
		goto Q
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(hg)+64))
	if d8 != 0 {
		goto co
	}
	hh = m.Env.PyObject_Call(m, d, U, int32(0))
	a = m.M
	o = hh
aP:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		goto aQ
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ec {
		goto aR
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ed
	if ed != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	if o == 0 {
		goto Q
	}
	ho = m.G22
	if o == ho {
		goto aS
	}
	hp = m.G21
	if o == hp {
		goto aS
	}
	hq = m.G5
	if o != hq {
		goto cp
	}
aS:
	hr = m.G22
	bM = base.B2i32(o == hr)
cq:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto aT
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	if bM < 0 {
		goto Q
	}
	if bM != 0 {
		goto cj
	}
	ht = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2748(m, ht, bJ, bK, bL)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
Q:
	eg = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = L
	if aP == 0 {
		goto R
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eh {
		goto R
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ei
	if ei != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
R:
	if s == 0 {
		goto S
	}
	ej = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ej {
		goto S
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ek
	if ek != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	if t == 0 {
		l = k
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		l = k
		goto b
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		l = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = k
	goto b
bU:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto cr
	}
	g8 = m.G13
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, dH, g9)
	a = m.M
	if ha == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	bG = Fn2728(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	if bG == 0 {
		goto d
	}
	y = bG
	goto bW
bX:
	S = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dI {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dI + 1
cs:
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dJ + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	bH = 3
	bI = b + 64
	dK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dK {
		N = T
		aL = bI
		z = S
		aM = bH
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dL
	if dL != 0 {
		N = T
		aL = bI
		z = S
		aM = bH
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	N = T
	aL = bI
	z = S
	aM = bH
	goto z
bY:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN == 0 {
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		goto d
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4
	if d4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto d
co:
	hi = m.G1
	hj = m.Env.Py_EnterRecursiveCall(m, hi+12537)
	a = m.M
	if hj != 0 {
		goto aU
	}
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, d, U, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		o = d9
		goto aP
	}
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk != 0 {
		goto aU
	}
	hl = m.G1
	hm = m.G16
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+50997)
	a = m.M
aU:
	o = 0
	goto aP
cp:
	hs = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bM = hs
	goto cq
ci:
	if W == 0 {
		goto T
	}
	eY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eY {
		goto T
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eZ
	if eZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	if X == e0 {
		goto U
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e1 {
		goto U
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e2
	if e2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e3
	if Y == e3 {
		goto V
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e4 {
		goto V
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e5
	if e5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	e6 = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = G
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e7
	if aV == e7 {
		goto W
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e8 {
		goto W
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e9
	if e9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
W:
	if j == 0 {
		goto X
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fa {
		goto X
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fb
	if fb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	if i == 0 {
		q = n
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fc {
		q = n
		goto c
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fd
	if fd == 0 {
		fj = n
		fk = i
		goto aF
	}
	q = n
	goto c
cf:
	hJ = m.G1
	hK = m.Env.Py_EnterRecursiveCall(m, hJ+12537)
	a = m.M
	if hK != 0 {
		goto aV
	}
	eK = m.T0[eJ].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eK != 0 {
		p = eK
		goto aH
	}
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL != 0 {
		goto aV
	}
	hM = m.G1
	hN = m.G16
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	m.Env.PyErr_SetString(m, hO, hM+50997)
	a = m.M
aV:
	p = 0
	goto aH
cg:
	hT = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bQ = hT
	goto ch
b1:
	fh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fh {
		q = k
		goto c
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fi
	if fi != 0 {
		q = k
		goto c
	}
	fj = k
	fk = aa
	goto aF
b2:
	fn = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= fn {
		fo = fn
		goto b3
	}
	e = 1342
	f = q
	g = h
	goto a
b5:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto aW
	}
	h9 = m.G13
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, fs, ia)
	a = m.M
	if ib != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
cv:
	e = 1343
	f = q
	g = h
	goto a
aW:
	bT = Fn2728(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	if bT != 0 {
		A = bT
		goto b7
	}
	goto cv
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
b8:
	ig = m.Env.PyObject_GetAttr(m, ai, ft)
	a = m.M
	ab = ig
	goto b9
ca:
	ac = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fw {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fw + 1
cw:
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fx {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fx + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	bU = 3
	bV = b + 64
	fy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fy {
		B = ac
		O = ad
		aW = bU
		aX = bV
		goto I
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fz
	if fz != 0 {
		B = ac
		O = ad
		aW = bU
		aX = bV
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = ac
	O = ad
	aW = bU
	aX = bV
	goto I
}
func Fn8325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, iR, b, by, bz, cE, cF, dF, iS, iT, dG, iU, dH, iV, dI, cG int32
	var dJ, iW, dK, iX, dL, cH, dM, iY, dN, iZ, dO, cI, dP, bA, dQ, cJ int32
	var dR, i0, bB, dS, cK, dT, bC, dU, cL, i1, bD, i2, i3, i4, bE, dV int32
	var dW, cM, dX, i5, aq, i6, dY, i7, dZ, i8, i9, bF, d0, ja, bG, d1 int32
	var bH, d2, cN, cO, P, Q, cP, cQ, v, w, d3, jb, jc, d4, d5, d6 int32
	var bI, jd, je, jf, bJ, d7, d8, bK, d9, ea, bL, eb, ec, bM, ed, ee int32
	var bN, ef, eg, bO, eh, ei, ej, bP, ae, jg, ek, el, o, bQ, cR, em int32
	var c, d, J, jh, ji, en, jj, cS, eo, cT, ep, eq, cU, cV, er, es int32
	var jk, jl, jm, et, eu, ev, jn, jo, cW, cX, ew, ex, ey, ez, eA, af int32
	var ar, eB, jp, ag, eC, e, eD, eE, eF, eG, eH, eI, eJ, eK, eL, bR int32
	var eM, f, cY, eN, jq, jr, eO, eP, eQ, cZ, bS, js, eR, eS, c0, p int32
	var eT, eU, x, y, ah, jt, ju, eV, jv, c1, eW, c2, eX, eY, c3, c4 int32
	var eZ, e0, jw, jx, jy, c5, e1, e2, e3, e4, e5, e6, e7, jz, jA, h int32
	var e8, e9, fa, jB, jC, fb, fc, bT, fd, jD, fe, c6, ff, fg, at, jE int32
	var jF, jG, jH, c7, fh, fi, fj, jI, jJ, jK, bU, fk, c8, fl, fm, c9 int32
	var fn, au, av, fo, fp, r, fq, fr, jL, da, ai, aw, fs, jM, jN, ft int32
	var fu, fv, fw, fx, g, i, l, jO, jP, jQ, jR, fy, fz, jS, jT, jU int32
	var jV, jW, jX, jY, fA, fB, jZ, j0, j1, j2, j3, j4, j5, fC, fD, j6 int32
	var j7, j8, bV, fE, fF, fG, fH, fI, j9, fJ, fK, ka, kb, kc, db, dc int32
	var j, fL, fM, kd, ke, fN, fO, bW, fP, kf, fQ, dd, fR, fS, ax, kg int32
	var kh, ki, kj, de, fT, fU, kk, kl, km, bX, fV, df, fW, dg, fX, fY int32
	var ay, az, fZ, f0, s, f1, f2, kn, dh, R, aA, f3, ko, kp, f4, f5 int32
	var f6, f7, f8, K, q, f9, ga, gb, gc, kq, gd, kr, ge, ks, kt, bY int32
	var gf, L, gg, gh, gi, gj, ku, di, kv, dj, gk, gl, bZ, gm, gn, gp int32
	var gq, dk, kw, gr, gs, kx, ky, kz, b0, gt, dl, dm, dn, b1, b2, b3 int32
	var b4, gu, aB, aC, aD, aE, aF, aG, aH, gv, gw, aj, ak, al, am, an int32
	var ao, gx, gy, k, aI, gz, kA, kB, gA, gB, b5, gC, kC, gD, do, gE int32
	var gF, aJ, kD, kE, kF, kG, dp, gG, gH, gI, kH, kI, kJ, b6, gJ, dq int32
	var gK, gL, gM, dr, aK, aL, gN, gO, gP, t, gQ, gR, kK, ds, as, aM int32
	var gS, kL, kM, gT, gU, gV, gW, gX, n, N, gY, gZ, g0, g1, kN, g2 int32
	var kO, g3, kP, kQ, S, dt, g4, g5, kR, du, kS, aN, g6, g7, kT, kU int32
	var kV, g8, O, kW, g9, kX, ha, kY, kZ, ap, hb, hc, hd, he, hf, hg int32
	var hh, hi, k0, hj, k1, hk, k2, k3, z, hl, hm, hn, k4, k5, b7, ho int32
	var dv, hp, hq, hr, hs, ht, hu, hv, hw, dw, b8, dx, dy, dz, dA, dB int32
	var hx, hy, hz, k6, hA, hB, k7, k8, k9, hC, hD, hE, hF, hG, b9, ca int32
	var cb, T, U, V, W, X, Y, Z, aa, ab, ac, dC, hH, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, ia, ib, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, ic, id, aY, aZ, ad, a0 int32
	var a1, a2, a3, a4, a5, a6, ie, ig, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, ih, ii, ij, ik, bg, il, im, bh, bi, bj, bk, bl, bm, bn, in int32
	var A, B, C, D, E, F, G, H, I, io, bo, bp, bq, u, br, bs int32
	var bt, bu, bv, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, cx, iD, iE, cy, iF, iG, cz, iH, iI, cA, iJ, iK, cB, iL, iM int32
	var cC, iN, iO, cD, iP, iQ, bw, bx int32
	var dD, la, lb, lc, ld int64
	_, _, _, _, _, _, _, _, _, _, _ = i4, jf, jH, jK, kc, kj, km, kz, kG, kJ, k9
	dE = 0
	iR = m.G0
	b = iR - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dE
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dD
	by = m.G1
	la = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ld
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == dE {
		goto ac
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cE < 0 {
		goto p
	}
	if cE == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI + 78119
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bI + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bI + 122704
	jd = m.G10
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, bI+122245, b+144)
	a = m.M
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bJ == 0 {
		goto q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d7 {
		goto q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d8
	if d8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
q:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bK == 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d9 {
		goto r
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ea
	if ea != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
r:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bL == 0 {
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eb {
		goto s
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ec
	if ec != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bM == 0 {
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ed {
		goto t
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ee
	if ee != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
t:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bN == 0 {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ef {
		goto u
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eg
	if eg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
u:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bO == 0 {
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eh {
		goto v
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ei
	if ei != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
v:
	ej = m.G1
	Fn8000(m, ej+78098, 2776, ej+3548)
	a = m.M
	bw = 0
	bx = b
f:
	m.G0 = bx + 272
	return bw
ae:
	if bt == 0 {
		goto w
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ip {
		goto w
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iq
	if iq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
w:
	if bo == 0 {
		goto x
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ir {
		goto x
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = is
	if is != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
x:
	if bu == 0 {
		goto y
	}
	it = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < it {
		goto y
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iu
	if iu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
y:
	if bp == 0 {
		goto z
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iv {
		goto z
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iw
	if iw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	if bv == 0 {
		goto A
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ix {
		goto A
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iy
	if iy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
A:
	if bs == 0 {
		goto B
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iz {
		goto B
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iA
	if iA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
B:
	if br == 0 {
		goto C
	}
	iB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iB {
		goto C
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = iC
	if iC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
C:
	cx = *(*int32)(unsafe.Add(a, uint32(u)+240))
	if cx == 0 {
		goto D
	}
	iD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iD {
		goto D
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iE
	if iE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
D:
	cy = *(*int32)(unsafe.Add(a, uint32(u)+244))
	if cy == 0 {
		goto E
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iF {
		goto E
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = iG
	if iG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
E:
	cz = *(*int32)(unsafe.Add(a, uint32(u)+248))
	if cz == 0 {
		goto F
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iH {
		goto F
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iI
	if iI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
F:
	cA = *(*int32)(unsafe.Add(a, uint32(u)+252))
	if cA == 0 {
		goto G
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iJ {
		goto G
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = iK
	if iK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
G:
	cB = *(*int32)(unsafe.Add(a, uint32(u)+256))
	if cB == 0 {
		goto H
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iL {
		goto H
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = iM
	if iM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
H:
	cC = *(*int32)(unsafe.Add(a, uint32(u)+260))
	if cC == 0 {
		goto I
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iN {
		goto I
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iO
	if iO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
I:
	cD = *(*int32)(unsafe.Add(a, uint32(u)+264))
	if cD == 0 {
		bw = bq
		bx = u
		goto f
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iP {
		bw = bq
		bx = u
		goto f
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = iQ
	if iQ != 0 {
		bw = bq
		bx = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	bw = bq
	bx = u
	goto f
a:
	io = m.G1
	Fn8000(m, io+78098, I, io+3548)
	a = m.M
	bo = A
	bp = B
	bq = 0
	u = C
	br = D
	bs = E
	bt = F
	bu = G
	bv = H
	goto ae
c:
	in = 0
	A = bh
	B = bi
	C = bj
	D = bk
	E = in
	F = bl
	G = bm
	H = in
	I = bn
	goto a
af:
	if bd == 0 {
		goto J
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ih {
		goto J
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ii
	if ii != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
J:
	if ba == 0 {
		goto K
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ij {
		goto K
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ik
	if ik != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
K:
	bg = 0
	if bf == bg {
		bh = a7
		bi = a8
		bj = a9
		bk = bg
		bl = bb
		bm = bc
		bn = be
		goto c
	}
	il = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < il {
		bh = a7
		bi = a8
		bj = a9
		bk = bg
		bl = bb
		bm = bc
		bn = be
		goto c
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = im
	if im != 0 {
		bh = a7
		bi = a8
		bj = a9
		bk = bg
		bl = bb
		bm = bc
		bn = be
		goto c
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bh = a7
	bi = a8
	bj = a9
	bk = bg
	bl = bb
	bm = bc
	bn = be
	goto c
d:
	if ad == 0 {
		goto L
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ie {
		goto L
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ig
	if ig != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
	bf = a6
	goto af
ag:
	ic = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ic {
		aY = cn
		aZ = co
		ad = cp
		a0 = b
		a1 = cr
		a2 = cs
		a3 = ct
		a4 = cu
		a5 = cv
		a6 = cw
		goto d
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = id
	if id != 0 {
		aY = cn
		aZ = co
		ad = cp
		a0 = b
		a1 = cr
		a2 = cs
		a3 = ct
		a4 = cu
		a5 = cv
		a6 = cw
		goto d
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	aY = cn
	aZ = co
	ad = cp
	a0 = b
	a1 = cr
	a2 = cs
	a3 = ct
	a4 = cu
	a5 = cv
	a6 = cw
	goto d
g:
	if aR == 0 {
		aY = aO
		aZ = aP
		ad = aQ
		a0 = b
		a1 = aS
		a2 = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		goto d
	}
	cn = aO
	co = aP
	cp = aQ
	cq = aR
	cr = aS
	cs = aT
	ct = aU
	cu = aV
	cv = aW
	cw = aX
	goto ag
ah:
	ia = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ia {
		aO = cc
		aP = cd
		aQ = cf
		aR = cg
		aS = ch
		aT = ci
		aU = cj
		aV = ck
		aW = cl
		aX = cm
		goto g
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ib
	if ib != 0 {
		aO = cc
		aP = cd
		aQ = cf
		aR = cg
		aS = ch
		aT = ci
		aU = cj
		aV = ck
		aW = cl
		aX = cm
		goto g
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	aO = cc
	aP = cd
	aQ = cf
	aR = cg
	aS = ch
	aT = ci
	aU = cj
	aV = ck
	aW = cl
	aX = cm
	goto g
ai:
	h9 = 0
	cc = h0
	cd = h1
	ce = h2
	cf = h3
	cg = h4
	ch = h9
	ci = h5
	cj = h6
	ck = h7
	cl = h8
	cm = h9
	goto ah
aj:
	hZ = 0
	h0 = hS
	h1 = hT
	h2 = hU
	h3 = hZ
	h4 = hV
	h5 = hW
	h6 = hX
	h7 = hZ
	h8 = hY
	goto ai
ak:
	hS = hM
	hT = hN
	hU = hO
	hV = 0
	hW = hP
	hX = hQ
	hY = hR
	goto aj
al:
	hL = 0
	hM = hH
	hN = hL
	hO = hI
	hP = hJ
	hQ = hL
	hR = hK
	goto ak
M:
	em = 0
	c = em
	d = em
	J = cR
h:
	if bQ != 0 {
		goto a9
	}
	jh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ji = m.G28
	en = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jh != ji {
		goto ba
	}
	if en <= J {
		goto i
	}
	jj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(jj+J<<2)))
	eo = *(*int32)(unsafe.Add(a, uint32(cS)))
	if eo < 1073741824 {
		eq = eo
		cU = cS
		goto am
	}
	cV = cS
an:
	k = cV
	aI = J + 1
bb:
	gz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kA = m.G29
	if gz == kA {
		goto bc
	}
	kB = m.G28
	if gz != kB {
		goto bd
	}
	gA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gA != 2 {
		aJ = gA
		goto ao
	}
	gB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gC {
		gD = gB
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gC + 1
	kC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gD = kC
be:
	do = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(do)))
	if gE <= 1073741823 {
		gL = b5
		gM = gE
		dr = do
		goto ap
	}
	aK = b5
	aL = do
aq:
	gN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gN {
		n = aK
		N = aL
		goto j
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gO
	if gO == 0 {
		gV = aK
		gW = k
		gX = aL
		goto ar
	}
	n = aK
	N = aL
j:
	if d == 0 {
		goto N
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gY {
		goto N
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gZ
	if gZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if c == 0 {
		goto O
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g0 {
		goto O
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g1
	if g1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	kN = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[188])))
	kO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if g3 == 0 {
		goto bf
	}
	kP = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, n, g2)
	a = m.M
	S = kP
bg:
	dt = 2815
	g4 = 0
	if S == g4 {
		dw = dt
		goto P
	}
	g5 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[189])))
	du = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[190])))
	kS = *(*int32)(unsafe.Add(a, uint32(du)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kR, du, kS)
	a = m.M
	if aN == 0 {
		goto bh
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g6 {
		O = aN
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = g6 + 1
	O = aN
as:
	kW = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[191])))
	kX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if ha == 0 {
		goto bi
	}
	kY = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, O, g9)
	a = m.M
	ap = kY
bj:
	if ap != 0 {
		goto bk
	}
	hv = 0
	hw = O
bl:
	dx = 0
	dy = S
	dz = hv
	dA = hw
	dB = dt
at:
	T = N
	U = o
	V = dx
	W = dy
	X = dz
	Y = n
	Z = 0
	aa = dA
	ab = dB
	ac = g4
b:
	dC = 0
	if U == dC {
		aO = T
		aP = dC
		aQ = V
		aR = W
		aS = X
		aT = Y
		aU = Z
		aV = aa
		aW = ab
		aX = ac
		goto g
	}
	cc = T
	cd = dC
	ce = U
	cf = V
	cg = W
	ch = X
	ci = Y
	cj = Z
	ck = aa
	cl = ab
	cm = ac
	goto ah
bm:
	bP = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if bP != 0 {
		goto bn
	}
	ae = 0
	A = ae
	B = ae
	C = b
	D = ae
	E = ae
	F = ae
	G = ae
	H = ae
	I = 2814
	goto a
Q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+240))
	d3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jb = m.G28
	if d3 == jb {
		goto bo
	}
	jc = m.G29
	if d3 != jc {
		goto bm
	}
bo:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d5 {
		o = w
		bQ = d4
		cR = d4
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = d5 + 1
	d6 = 0
	o = w
	bQ = d6
	cR = d6
	goto M
ac:
	if l2 != 1 {
		goto a8
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	dX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < dX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = dX + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cM
	i5 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(i5)))
	if aq < 1073741824 {
		goto bq
	}
	i6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i6
br:
	i7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = i7
au:
	i9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = i9
	bF = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d0 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bF
	ja = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[192])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d1 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d2 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = d2 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bH
	cN = m.G5
	cO = cN
	P = cN
	Q = cN
	cP = bF
	cQ = bG
	v = bH
	goto Q
p:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bE == 0 {
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dV {
		goto e
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dW
	if dW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto e
ad:
	iS = m.G1
	iT = Fn8137(m, l3, l1+l2<<2, b+208, b+240, l2, cE, iS+78119)
	a = m.M
	if iT < 0 {
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dG != 0 {
		cG = dG
		goto bv
	}
	iU = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < dH {
		goto bw
	}
	iV = m.G5
	*(*int32)(unsafe.Add(a, uint32(iV))) = dH + 1
bw:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
	cG = dI
bv:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		cH = dJ
		goto bx
	}
	iW = m.G5
	dK = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < dK {
		goto by
	}
	iX = m.G5
	*(*int32)(unsafe.Add(a, uint32(iX))) = dK + 1
by:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dL
	cH = dL
bx:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dM != 0 {
		cI = dM
		goto bz
	}
	iY = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < dN {
		goto bA
	}
	iZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dN + 1
bA:
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dO
	cI = dO
bz:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dP != 0 {
		cJ = dP
		goto bB
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dQ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dQ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bA
	cJ = bA
bB:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dR != 0 {
		cK = dR
		goto bD
	}
	i0 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[192])))
	dS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dS {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dS + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bB
	cK = bB
bD:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dT != 0 {
		cL = dT
		goto bF
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dU {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dU + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bC
	cL = bC
bF:
	if l2 != 0 {
		cO = cG
		P = cH
		Q = cI
		cP = cJ
		cQ = cK
		v = cL
		goto Q
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if i1 != 0 {
		cO = cG
		P = cH
		Q = cI
		cP = cJ
		cQ = cK
		v = cL
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bD + 78119
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bD + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bD + 122704
	i2 = m.G10
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_Format(m, i3, bD+122245, b+176)
	a = m.M
	goto p
a7:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < dF {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = dF + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cF
	goto ad
bI:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aq + 2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dZ
	if 1073741821 < aq {
		goto au
	}
	i8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i8))) = aq + 3
	goto au
bq:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dY
	if aq != 1073741823 {
		goto bI
	}
	goto br
bn:
	jg = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(jg)+112))
	if ek != 0 {
		o = bP
		bQ = ek
		cR = -1
		goto M
	}
	el = 0
	hH = el
	hI = bP
	hJ = el
	hK = 2814
	goto al
k:
	cb = 0
	T = c
	U = o
	V = cb
	W = k
	X = cb
	Y = d
	Z = cb
	aa = cb
	ab = b9
	ac = ca
	goto b
av:
	hG = 0
	T = c
	U = o
	V = as
	W = hG
	X = hD
	Y = d
	Z = hG
	aa = hE
	ab = gP
	ac = hF
	goto b
aw:
	hy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hy {
		goto ax
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hz
	if hz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	k6 = Fn8160(m)
	a = m.M
	if k6 != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hx
	hA = m.G1
	if as != 0 {
		goto bK
	}
	hB = 27185
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hA + hB
	k7 = m.G17
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, hA+52540, b+32)
	a = m.M
bJ:
	hC = 0
	hD = hC
	hE = hC
	hF = 0
	goto av
P:
	b8 = 0
	dx = b8
	dy = b8
	dz = b8
	dA = b8
	dB = dw
	goto at
bM:
	hu = 0
	hv = hu
	hw = hu
	goto bl
i:
	et = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < et {
		goto ay
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eu
	if eu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	ev = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ev {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ev + 1
bN:
	jn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jo = m.G27
	if jn == jo {
		goto bO
	}
	eA = -2147483648
	af = 0
	ar = v
	eB = b + 208 | 4
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = af
	jp = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[193])))
	if ag != 0 {
		goto bQ
	}
	eK = af
	eL = ar
bR:
	bR = 0
	aY = c
	aZ = bR
	ad = eK
	a0 = b
	a1 = bR
	a2 = d
	a3 = bR
	a4 = eL
	a5 = 2818
	a6 = bR
	goto d
a9:
	er = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if er != 0 {
		k = er
		aI = J
		goto bb
	}
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto i
	}
	jk = m.G18
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = Fn8024(m, es, jl)
	a = m.M
	if jm != 0 {
		goto bS
	}
	hH = c
	hI = o
	hJ = d
	hK = 2814
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(cU))) = eq + 1
	cV = cU
	goto an
ba:
	if en <= J {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o+16+J<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ep {
		cV = cT
		goto an
	}
	eq = ep
	cU = cT
	goto am
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bO:
	cW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ew {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ew + 1
bT:
	ex = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ex {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ex + 1
bU:
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ey {
		goto az
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	eA = 1
	af = cX
	ar = cW
	eB = b + 208
	goto bP
bV:
	eM = 0
	f = m.Env.PyList_New(m, eM)
	a = m.M
	if f != 0 {
		goto bW
	}
	cY = 0
	A = c
	B = cY
	C = b
	D = eM
	E = cY
	F = d
	G = e
	H = cY
	I = 2819
	goto a
bQ:
	eC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eC {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = eC + 1
bX:
	e = m.Env.PyObject_Vectorcall(m, ar, eB, eA, ag)
	a = m.M
	if af == 0 {
		goto R
	}
	eD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eD {
		goto R
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eE
	if eE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
R:
	eF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aA:
	eH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eH {
		goto aB
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eI
	if eI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	if e != 0 {
		goto bV
	}
	eJ = 0
	eK = eJ
	eL = eJ
	goto bR
bW:
	eN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jq = m.G28
	if eN == jq {
		goto bY
	}
	jr = m.G29
	if eN != jr {
		goto bZ
	}
bY:
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eO {
		eP = 0
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eO + 1
	eP = 0
b0:
	c0 = eP
	p = w
	eT = 0
b1:
	eU = 0
	x = eU
	y = eU
	ah = eT
b2:
	if c0 != 0 {
		goto b3
	}
	jt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ju = m.G28
	eV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jt != ju {
		goto b4
	}
	if eV <= ah {
		goto l
	}
	jv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(jv+ah<<2)))
	eW = *(*int32)(unsafe.Add(a, uint32(c1)))
	if eW < 1073741824 {
		eY = eW
		c3 = c1
		goto aC
	}
	c4 = c1
aD:
	j = c4
	fL = ah + 1
b5:
	fM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kd = m.G29
	if fM == kd {
		goto b6
	}
	ke = m.G28
	if fM != ke {
		goto b7
	}
	fN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fN != 2 {
		ax = fN
		goto aE
	}
	fO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fP {
		fQ = fO
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fP + 1
	kf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fQ = kf
b8:
	dd = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(dd)))
	if fR <= 1073741823 {
		dg = dd
		fX = bW
		fY = fR
		goto aF
	}
	ay = dd
	az = bW
aG:
	fZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fZ {
		K = ay
		q = az
		goto m
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f0
	if f0 == 0 {
		f6 = ay
		f7 = az
		f8 = j
		goto aH
	}
	K = ay
	q = az
m:
	if y == 0 {
		goto S
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f9 {
		goto S
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ga
	if ga != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if x == 0 {
		goto T
	}
	gb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gb {
		goto T
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gc
	if gc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	kq = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[188])))
	kr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if ge == 0 {
		goto b9
	}
	ks = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, q, gd)
	a = m.M
	bY = ks
ca:
	gf = 0
	if bY != 0 {
		goto cb
	}
	gg = 0
cc:
	gh = 0
	aB = gh
	aC = gg
	aD = gh
	aE = q
	aF = 2820
	aG = gf
	aH = K
aI:
	gv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gv {
		aj = aB
		ak = aC
		al = aD
		am = aF
		an = aG
		ao = aH
		goto U
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gw
	if gw != 0 {
		aj = aB
		ak = aC
		al = aD
		am = aF
		an = aG
		ao = aH
		goto U
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aj = aB
	ak = aC
	al = aD
	am = aF
	an = aG
	ao = aH
U:
	if ao == 0 {
		T = c
		U = f
		V = aj
		W = ak
		X = al
		Y = d
		Z = e
		aa = p
		ab = am
		ac = an
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gx {
		T = c
		U = f
		V = aj
		W = ak
		X = al
		Y = d
		Z = e
		aa = p
		ab = am
		ac = an
		goto b
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gy
	if gy != 0 {
		T = c
		U = f
		V = aj
		W = ak
		X = al
		Y = d
		Z = e
		aa = p
		ab = am
		ac = an
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	T = c
	U = f
	V = aj
	W = ak
	X = al
	Y = d
	Z = e
	aa = p
	ab = am
	ac = an
	goto b
bZ:
	eQ = 2820
	cZ = 0
	bS = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if bS == cZ {
		hM = c
		hN = cZ
		hO = f
		hP = d
		hQ = e
		hR = eQ
		goto ak
	}
	js = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(js)+112))
	if eR != 0 {
		c0 = eR
		p = bS
		eT = -1
		goto b1
	}
	eS = 0
	h0 = c
	h1 = cZ
	h2 = f
	h3 = eS
	h4 = eS
	h5 = d
	h6 = e
	h7 = bS
	h8 = eQ
	goto ai
V:
	gu = 2820
	if y == 0 {
		aj = b1
		ak = b2
		al = b3
		am = gu
		an = b4
		ao = x
		goto U
	}
	aB = b1
	aC = b2
	aD = b3
	aE = y
	aF = gu
	aG = b4
	aH = x
	goto aI
W:
	b1 = dl
	b2 = 0
	b3 = dm
	b4 = dn
	goto V
n:
	gt = 0
	b1 = gt
	b2 = j
	b3 = gt
	b4 = b0
	goto V
aJ:
	gp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gp {
		goto aK
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gq
	if gq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	dk = 0
	kw = Fn8160(m)
	a = m.M
	if kw == dk {
		goto cd
	}
	dl = R
	dm = 0
	dn = dk
	goto W
ce:
	gm = 0
	aB = gm
	aC = gm
	aD = L
	aE = q
	aF = 2819
	aG = gf
	aH = K
	goto aI
l:
	e1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e1 {
		goto aL
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e2
	if e2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	if y == 0 {
		goto X
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	if x == 0 {
		goto Y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		goto Y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e7 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	h = m.Env.PyObject_VectorcallMethod(m, jA, b+208, int32(-2147483646), int32(0))
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e8 {
		goto aM
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e9
	if e9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	if h != 0 {
		goto cg
	}
	bh = c
	bi = f
	bj = b
	bk = 0
	bl = d
	bm = e
	bn = 2822
	goto c
b3:
	eZ = m.T0[c0].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if eZ != 0 {
		j = eZ
		fL = ah
		goto b5
	}
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto l
	}
	jw = m.G18
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = Fn8024(m, e0, jx)
	a = m.M
	if jy != 0 {
		goto ch
	}
	c5 = 0
	dl = c5
	dm = c5
	dn = c5
	goto W
aC:
	*(*int32)(unsafe.Add(a, uint32(c3))) = eY + 1
	c4 = c3
	goto aD
b4:
	if eV <= ah {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(p+16+ah<<2)))
	eX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < eX {
		c4 = c2
		goto aD
	}
	eY = eX
	c3 = c2
	goto aC
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
cg:
	fa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jB = m.G29
	if fa == jB {
		goto ci
	}
	jC = m.G28
	if fa != jC {
		goto cj
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fb != 2 {
		at = fb
		goto aN
	}
	fc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fd {
		fe = fc
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fd + 1
	jD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fe = jD
ck:
	c6 = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(c6)))
	if ff <= 1073741823 {
		fm = ff
		c9 = c6
		fn = bT
		goto aO
	}
	au = c6
	av = bT
aP:
	fo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fo {
		g = au
		i = av
		goto o
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fp
	if fp == 0 {
		fv = h
		fw = au
		fx = av
		goto aQ
	}
	g = au
	i = av
o:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto cl
	}
	A = c
	B = f
	C = b
	D = 0
	E = g
	F = d
	G = e
	H = i
	I = 2824
	goto a
Z:
	hS = c
	hT = f
	hU = h
	hV = db
	hW = d
	hX = e
	hY = dc
	goto aj
aR:
	fH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fH {
		goto aS
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fI
	if fI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aS:
	j9 = Fn8160(m)
	a = m.M
	if j9 != 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fG
	fJ = m.G1
	if ai != 0 {
		goto cn
	}
	fK = 27185
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fJ + fK
	ka = m.G17
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, fJ+52540, b+128)
	a = m.M
cm:
	a7 = c
	a8 = f
	a9 = b
	ba = 0
	bb = d
	bc = e
	bd = ai
	be = 2822
	bf = 0
	goto af
aQ:
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	g = fw
	i = fx
	goto o
cp:
	fq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fq {
		goto aT
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fr
	if fr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	jL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	da = *(*int32)(unsafe.Add(a, uint32(jL)+112))
	ai = m.T0[da].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ai != 0 {
		goto cq
	}
	fG = 0
	goto aR
aU:
	db = 0
	dc = 2822
	goto Z
cj:
	r = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if r != 0 {
		goto cp
	}
	goto aU
aO:
	*(*int32)(unsafe.Add(a, uint32(c9))) = fm + 1
	au = c9
	av = fn
	goto aP
cr:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fk {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fk + 1
cs:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741824 <= fl {
		au = c8
		av = bU
		goto aP
	}
	fm = fl
	c9 = c8
	fn = bU
	goto aO
aN:
	if at < 3 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	jE = m.G1
	jF = m.G17
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+122329, b+96)
	a = m.M
	goto aU
ci:
	fg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fg == 2 {
		goto cr
	}
	at = fg
	goto aN
ct:
	c7 = 0
	fh = 2822
	if at < c7 {
		db = c7
		dc = fh
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	fi = m.G1
	if at == 1 {
		goto cu
	}
	fj = 27185
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fi + fj
	jI = m.G17
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, fi+52540, b+112)
	a = m.M
	db = c7
	dc = fh
	goto Z
cu:
	fj = 122704
	goto cv
cq:
	aw = m.T0[da].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aw == 0 {
		fG = 1
		goto aR
	}
	fs = 0
	jM = m.T0[da].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	jN = Fn8164(m, jM, 2)
	a = m.M
	if !(fs <= jN) {
		cn = c
		co = f
		cp = 0
		cq = r
		cr = aw
		cs = d
		ct = e
		cu = ai
		cv = 2822
		cw = fs
		goto ag
	}
	ft = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ft {
		g = aw
		i = ai
		goto o
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fu
	if fu != 0 {
		g = aw
		i = ai
		goto o
	}
	fv = r
	fw = aw
	fx = ai
	goto aQ
cl:
	jO = m.G22
	if g == jO {
		goto aV
	}
	jP = m.G21
	if g == jP {
		goto aV
	}
	jQ = m.G5
	if g != jQ {
		goto cw
	}
aV:
	jR = m.G22
	fz = base.B2i32(g == jR)
cx:
	if fz == 0 {
		goto aW
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[195])))
	jU = m.Env.PyDict_SetItem(m, l, jT, g)
	a = m.M
	if 0 <= jU {
		goto aW
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2826
	goto a
cw:
	fy = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= fy {
		fz = fy
		goto cx
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2825
	goto a
aW:
	jV = m.G22
	if P == jV {
		goto aX
	}
	jW = m.G21
	if P == jW {
		goto aX
	}
	jX = m.G5
	if P != jX {
		goto cy
	}
aX:
	jY = m.G22
	fB = base.B2i32(P == jY)
cz:
	if fB == 0 {
		goto aY
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[196])))
	j1 = m.Env.PyDict_SetItem(m, l, j0, P)
	a = m.M
	if 0 <= j1 {
		goto aY
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2828
	goto a
cy:
	fA = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if 0 <= fA {
		fB = fA
		goto cz
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2827
	goto a
aY:
	j2 = m.G22
	if Q == j2 {
		goto aZ
	}
	j3 = m.G21
	if Q == j3 {
		goto aZ
	}
	j4 = m.G5
	if Q != j4 {
		goto cA
	}
aZ:
	j5 = m.G22
	fD = base.B2i32(Q == j5)
cB:
	if fD == 0 {
		goto a0
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[197])))
	j8 = m.Env.PyDict_SetItem(m, l, j7, Q)
	a = m.M
	if 0 <= j8 {
		goto a0
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2830
	goto a
cA:
	fC = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if 0 <= fC {
		fD = fC
		goto cB
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2829
	goto a
a0:
	bV = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bV == 0 {
		A = c
		B = f
		C = b
		D = l
		E = g
		F = d
		G = e
		H = i
		I = 2832
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fE {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fE + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = i
	fF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fF {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fF + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(bV)+20)) = l
	bo = c
	bp = f
	bq = bV
	u = b
	br = l
	bs = g
	bt = d
	bu = e
	bv = i
	goto ae
cn:
	fK = 122704
	goto co
aH:
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
	K = f6
	q = f7
	goto m
b7:
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto cE
	}
	b0 = 0
	goto n
aF:
	*(*int32)(unsafe.Add(a, uint32(dg))) = fY + 1
	ay = dg
	az = fX
	goto aG
cF:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fV {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fV + 1
cG:
	df = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741824 <= fW {
		ay = df
		az = bX
		goto aG
	}
	dg = df
	fX = bX
	fY = fW
	goto aF
aE:
	if ax < 3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	kg = m.G1
	kh = m.G17
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, kg+122329, b+48)
	a = m.M
	b0 = 0
	goto n
b6:
	fS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fS == 2 {
		goto cF
	}
	ax = fS
	goto aE
cH:
	de = 0
	if ax < de {
		b0 = de
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	fT = m.G1
	if ax == 1 {
		goto cI
	}
	fU = 27185
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fT + fU
	kk = m.G17
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, fT+52540, b+64)
	a = m.M
	b0 = de
	goto n
cI:
	fU = 122704
	goto cJ
cE:
	f1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f1 {
		goto a1
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f2
	if f2 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a1:
	kn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(kn)+112))
	R = m.T0[dh].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if R == 0 {
		gn = 0
		goto aJ
	}
	aA = m.T0[dh].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aA == 0 {
		gn = 1
		goto aJ
	}
	f3 = 0
	ko = m.T0[dh].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	kp = Fn8164(m, ko, 2)
	a = m.M
	if !(f3 <= kp) {
		b1 = R
		b2 = f3
		b3 = aA
		b4 = s
		goto V
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f4 {
		K = aA
		q = R
		goto m
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f5
	if f5 != 0 {
		K = aA
		q = R
		goto m
	}
	f6 = aA
	f7 = R
	f8 = s
	goto aH
b9:
	kt = m.Env.PyObject_GetAttr(m, q, gd)
	a = m.M
	bY = kt
	goto ca
cK:
	gi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gi {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gi + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = q
	gj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gj {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = gj + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = bY
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = K
	ku = *(*int32)(unsafe.Add(a, uint32(f)+16))
	di = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ku <= di {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = di + 1
	kv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(kv+di<<2))) = L
	bZ = 0
aa:
	if bZ == 0 {
		x = K
		y = q
		ah = fL
		goto b2
	}
	goto ce
cb:
	L = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if L != 0 {
		goto cK
	}
	gg = bY
	goto cc
cN:
	dj = m.Env.PyList_Append(m, f, L)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gk {
		bZ = dj
		goto aa
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gl
	if gl != 0 {
		bZ = dj
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bZ = dj
	goto aa
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gn
	gr = m.G1
	if R != 0 {
		goto cO
	}
	gs = 27185
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gr + gs
	kx = m.G17
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, gr+52540, b+80)
	a = m.M
	dl = R
	dm = 0
	dn = dk
	goto W
cO:
	gs = 122704
	goto cP
ar:
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	n = gV
	N = gX
	goto j
bd:
	gP = 2814
	t = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if t != 0 {
		goto cQ
	}
	b9 = gP
	ca = 0
	goto k
ap:
	*(*int32)(unsafe.Add(a, uint32(dr))) = gM + 1
	aK = gL
	aL = dr
	goto aq
cR:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gJ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gJ + 1
cS:
	dq = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741824 <= gK {
		aK = b6
		aL = dq
		goto aq
	}
	gL = b6
	gM = gK
	dr = dq
	goto ap
ao:
	if aJ < 3 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	kD = m.G1
	kE = m.G17
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, kD+122329, b)
	a = m.M
	b9 = 2814
	ca = 0
	goto k
bc:
	gF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gF == 2 {
		goto cR
	}
	aJ = gF
	goto ao
cT:
	dp = 0
	gG = 2814
	if aJ < dp {
		b9 = gG
		ca = dp
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	gH = m.G1
	if aJ == 1 {
		goto cU
	}
	gI = 27185
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gH + gI
	kH = m.G17
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_Format(m, kI, gH+52540, b+16)
	a = m.M
	b9 = gG
	ca = dp
	goto k
cU:
	gI = 122704
	goto cV
cQ:
	gQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gQ {
		goto a2
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gR
	if gR != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	kK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(kK)+112))
	as = m.T0[ds].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if as == 0 {
		hx = 0
		goto aw
	}
	aM = m.T0[ds].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aM == 0 {
		hx = 1
		goto aw
	}
	gS = 0
	kL = m.T0[ds].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	kM = Fn8164(m, kL, 2)
	a = m.M
	if !(gS <= kM) {
		hD = t
		hE = aM
		hF = gS
		goto av
	}
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		n = as
		N = aM
		goto j
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		n = as
		N = aM
		goto j
	}
	gV = as
	gW = t
	gX = aM
	goto ar
bf:
	kQ = m.Env.PyObject_GetAttr(m, n, g2)
	a = m.M
	S = kQ
	goto bg
a3:
	goto bM
bh:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto cW
	}
	kT = m.G13
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, g7, kU)
	a = m.M
	if kV == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	g8 = Fn8003(m, du)
	a = m.M
	if g8 == 0 {
		goto a3
	}
	O = g8
	goto as
bi:
	kZ = m.Env.PyObject_GetAttr(m, O, g9)
	a = m.M
	ap = kZ
	goto bj
bk:
	hb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hb {
		goto a4
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hc
	if hc != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a4:
	hd = m.Env.PyObject_IsInstance(m, S, ap)
	a = m.M
	if hd == -1 {
		he = 0
		dx = ap
		dy = S
		dz = he
		dA = he
		dB = dt
		goto at
	}
	hf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hf {
		goto a5
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hg
	if hg != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a5:
	hh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hh {
		goto a6
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hi
	if hi != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a6:
	if hd == 0 {
		c = N
		d = n
		J = aI
		goto h
	}
	k0 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[188])))
	k1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if hk == 0 {
		goto cX
	}
	k2 = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, n, hj)
	a = m.M
	z = k2
cY:
	hl = 2816
	if z == 0 {
		dw = hl
		goto P
	}
	hm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hm {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hm + 1
cZ:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hn
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = z
	b7 = m.Env.PyObject_VectorcallMethod(m, k5, b+208, int32(-2147483647), hn)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ho {
		goto ab
	}
	dv = ho + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dv
	if dv != 0 {
		hq = dv
		goto c0
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hp {
		goto ab
	}
	hq = hp
c0:
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hr
	if hr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	if b7 == 0 {
		dw = hl
		goto P
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hs {
		c = N
		d = n
		J = aI
		goto h
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ht
	if ht != 0 {
		c = N
		d = n
		J = aI
		goto h
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	c = N
	d = n
	J = aI
	goto h
cX:
	k3 = m.Env.PyObject_GetAttr(m, n, hj)
	a = m.M
	z = k3
	goto cY
bK:
	hB = 122704
	goto bL
}
func Fn9123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cY, b, aM, cZ, R, aN, aq, aO, ar, aP, c0, c1, as, aQ, at, aR int32
	var S, c2, c3, c4, c5, c6, aS, au, av, aT, c7, aU, aV, aw, v, w int32
	var c8, c9, da, db, aW, dc, B, C, dd, ax, p, de, aX, ay, aY, az int32
	var aZ, df, aA, g, h, a0, a1, dg, aB, dh, D, a2, a3, di, dj, dk int32
	var a4, i, dl, a5, dm, a6, dn, do, e, a7, a8, dp, dq, T, U, a9 int32
	var ba, bb, bc, bd, x, E, be, y, bf, bg, bh, bi, bj, bk, V, bl int32
	var bm, bn, bo, bp, bq, F, W, br, bs, f, bt, X, bu, bv, bw, bx int32
	var by, Y, bz, bA, bB, bC, dr, Z, q, k, ds, bD, dt, du, dv, dw int32
	var dx, aC, bE, aD, bF, dy, bG, aE, bH, dz, dA, aF, bI, d, bJ, bK int32
	var dB, aG, dC, G, bL, bM, dD, dE, dF, bN, c, bO, l, dG, dH, bP int32
	var bQ, r, dI, dJ, dK, bR, bS, dL, dM, aH, aI, bT, bU, bV, bW, H int32
	var z, bX, bY, bZ, dN, dO, I, b0, b1, b2, b3, b4, b5, J, b6, b7 int32
	var aa, b8, s, t, u, K, ab, b9, ca, cb, cc, cd, ce, cf, j, aJ int32
	var dP, cg, ch, aK, ci, L, cj, aL, ck, N, cl, O, cm, cn, co, ac int32
	var cp, cq, cr, cs, ct, cu, A, ad, ae, dQ, dR, af, cv, cw, cx, cy int32
	var ag, cz, cA, n, cB, ah, cC, cD, cE, cF, cG, cH, ai, cI, cJ, aj int32
	var cK, cL, ak, cM, cN, cO, o, al, cP, cQ, am, cR, cS, P, an, dS int32
	var dT, dU, ao, cT, cU, ap, cV, cW, cX, Q int32
	var dV int64
	_, _, _ = c4, dR, dU
	cY = m.G0
	b = cY - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aM = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	dV = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	if l3 == 0 {
		goto L
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto L
	}
	aN = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto M
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 66096
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 27185
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, S+122245, b)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	cX = m.G1
	Fn8890(m, cX+66029, 2442, cX+2197)
	a = m.M
	Q = 0
f:
	m.G0 = b + 112
	return Q
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cT {
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU
	if cU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 66096
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 27185
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, an+122245, b+32)
	a = m.M
	goto d
ag:
	P = v + 2
	goto c
ah:
	P = v + 3
	goto c
g:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ax = dd
ai:
	p = *(*int32)(unsafe.Add(a, uint32(ax)))
	if p == 0 {
		goto aj
	}
	de = m.G5
	if p != de {
		goto ak
	}
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if aX != 0 {
		ax = aX
		goto ai
	}
	ay = 0
	aA = ay
	g = ay
	h = ay
al:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[201])))
	aB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[202])))
	dh = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aB, dh)
	a = m.M
	if D == a0 {
		goto am
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		i = D
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
	i = D
N:
	dl = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[203])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if a6 == 0 {
		goto an
	}
	dn = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, i, a5)
	a = m.M
	e = dn
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	if e == 0 {
		f = i
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto O
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = m.G27
	if dp == dq {
		goto ap
	}
	bd = b + 68
	x = 0
	E = e
	be = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = Fn8876(m, E, bd, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if x == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto P
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	if y == bj {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aA
	if V == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		o = y
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		o = y
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		o = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = y
h:
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if al == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto o
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		Q = o
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cR {
		Q = o
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cS
	if cS != 0 {
		Q = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Q = o
	goto f
Q:
	aS = (2 - l2) & 3
	if aS == 0 {
		aw = l2
		goto as
	}
	au = l2
	av = b + 56 + l2<<2
	aT = aS
at:
	c7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if c7 == 0 {
		P = au
		goto c
	}
	aU = au + 1
	aV = aT + -1
	if aV != 0 {
		au = aU
		av = av + 4
		aT = aV
		goto at
	}
	aw = aU
as:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = aw
	w = b + 56 + aw<<2
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c8 == 0 {
		P = v
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if c9 != 0 {
		goto av
	}
	P = v + 1
	goto c
ad:
	c5 = m.G1
	c6 = Fn8994(m, l3, aN, b+64, b+56, l2, R, c5+66096)
	a = m.M
	if c6 < 0 {
		goto d
	}
	goto Q
L:
	if l2 != 2 {
		goto af
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aR + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto g
M:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aP + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	c0 = m.G1
	c1 = Fn8994(m, l3, aN, b+64, b+56, l2, R, c0+66096)
	a = m.M
	if c1 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto Q
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aO {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aO + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	goto M
av:
	da = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if da == 0 {
		goto ag
	}
	db = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if db == 0 {
		goto ah
	}
	aW = v + 4
	if aW != 2 {
		v = aW
		w = w + 16
		goto au
	}
	goto g
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 1
aA:
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aZ + 1
aB:
	df = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	aA = p
	g = az
	h = df
	goto al
a:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == bt {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	if f == bw {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(C)+88))
	dr = m.G17
	Z = 2453
	if bC == bB {
		n = Z
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	k = *(*int32)(unsafe.Add(a, uint32(dr)))
	if q == k {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(ds)+84))
	if bD&67108864 == 0 {
		goto aC
	}
	dt = Fn9088(m, q, k)
	a = m.M
	aF = dt
R:
	if aF == 0 {
		n = Z
		goto b
	}
s:
	bI = m.G1
	Fn8890(m, bI+66029, 2453, bI+2197)
	a = m.M
	Fn9006(m, C, b+108, b+100, b+104)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
aD:
	bK = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[201])))
	aG = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[204])))
	dC = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aG, dC)
	a = m.M
	if G == 0 {
		goto aE
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bL {
		c = G
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bL + 1
	c = G
S:
	bO = 0
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aF
	}
	s = 0
	t = c
	u = bO
t:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	if t == ab {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if s == 0 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto v
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cc
	if cc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if u == 0 {
		goto w
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto w
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	cf = *(*int32)(unsafe.Add(a, uint32(K)+92))
	j = *(*int32)(unsafe.Add(a, uint32(cf)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(cf))) = aJ
	if j == aJ {
		goto aG
	}
	dP = m.G5
	if j != dP {
		goto aH
	}
aG:
	if j == 0 {
		goto x
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto x
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	ck = 0
	N = ck
	cl = aJ
	O = ck
aI:
	Fn9006(m, K, b+96, b+92, b+88)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	co = *(*int32)(unsafe.Add(a, uint32(K)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cl
	if ac == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	if N == 0 {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto U
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if dQ == A {
		goto U
	}
	dR = m.Env.PyException_SetTraceback(m, ae, A)
	a = m.M
U:
	af = *(*int32)(unsafe.Add(a, uint32(K)+88))
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = ae
	if af == 0 {
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cw
	if cw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	if ad == 0 {
		goto C
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
C:
	ag = 2455
	if A == 0 {
		n = ag
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		n = ag
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		n = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = ag
b:
	cB = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aA
	if ah == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		goto D
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	if g == 0 {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto F
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto G
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		goto G
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto H
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	cO = m.G1
	Fn8890(m, cO+66029, n, cO+2197)
	a = m.M
	o = 0
	goto h
am:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto V
	}
	di = m.G13
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, a3, dj)
	a = m.M
	if dk != 0 {
		goto aJ
	}
	f = 0
	goto a
V:
	a4 = Fn8893(m, aB)
	a = m.M
	if a4 != 0 {
		i = a4
		goto N
	}
	f = 0
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
an:
	do = m.Env.PyObject_GetAttr(m, i, a5)
	a = m.M
	e = do
	goto ao
ap:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a9 + 1
aK:
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ba + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto W
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	bd = b + 64
	x = T
	E = U
	be = 2
	goto aq
ar:
	F = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == F {
		f = F
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < br {
		f = F
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bs
	if bs != 0 {
		f = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	f = F
	goto a
aC:
	du = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+84))
	if -1 < dv {
		goto i
	}
	if -1 < bD {
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if dw&1073741824 == 0 {
		goto i
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if dx&64 == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if aC == 0 {
		goto aM
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if bE < 1 {
		n = Z
		goto b
	}
	aD = aC + 16
	bF = bE
aN:
	dy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dy == k {
		goto s
	}
	bG = bF + -1
	if bG == 0 {
		n = Z
		goto b
	}
	aD = aD + 4
	bF = bG
	goto aN
i:
	dA = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	aF = dA
	goto R
aM:
	aE = q
aO:
	if aE == 0 {
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	if bH != k {
		aE = bH
		goto aO
	}
	goto s
aP:
	dz = m.G15
	aF = base.B2i32(k == dz)
	goto R
j:
	b8 = 0
	s = b8
	t = b8
	u = aa
	goto t
J:
	aa = 0
	goto j
aE:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aQ
	}
	dD = m.G13
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bM, dE)
	a = m.M
	if dF == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bN = Fn8893(m, aG)
	a = m.M
	if bN == 0 {
		goto J
	}
	c = bN
	goto S
aF:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G26
	if dG != dH {
		goto aR
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		r = d
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bP + 1
	r = d
X:
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[205])))
	dK = m.Env.PyDict_SetItem(m, l, dJ, r)
	a = m.M
	if 0 <= dK {
		goto aS
	}
	s = l
	t = c
	u = r
	goto t
aR:
	bQ = m.Env.PyObject_Str(m, d)
	a = m.M
	if bQ == 0 {
		s = l
		t = c
		u = bO
		goto t
	}
	r = bQ
	goto X
aS:
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto Y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = m.G27
	if dL == dM {
		goto aT
	}
	H = c
	z = 0
	bX = b + 64 | 4
	bY = -2147483645
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	bZ = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	I = Fn8876(m, H, bX, bY)
	a = m.M
	if z == 0 {
		goto K
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto Z
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto aa
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aa:
	if I == 0 {
		goto J
	}
	J = 0
	Fn8931(m, I, J, J)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		aa = J
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		aa = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aa = J
	goto j
aT:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bT {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bT + 1
aV:
	bU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bU + 1
aW:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto ab
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	H = aH
	z = aI
	bX = b + 64
	bY = 4
	goto aU
aH:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ci {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ci + 1
aX:
	L = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if L != 0 {
		goto aY
	}
	aL = 0
ac:
	N = aL
	cl = j
	O = aK
	goto aI
aY:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		aL = L
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cj + 1
	aL = L
	goto ac
}
