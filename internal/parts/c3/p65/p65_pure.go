//go:build !arm64 && !amd64

package p65

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p64"
	"unsafe"
)

func Fn3310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, gx, b, bn, b5, bo, bp, b6, bq, b7, br, b8, bs, b9, gy, gz int32
	var ca, gA, cb, gB, cc, aH, cd, aI, ce, aJ, cf, gC, cg, gD, ch, aK int32
	var gE, bt, gF, aL, ci, cj, aM, ck, bu, bv, bw, cl, bx, cm, gG, cn int32
	var gH, co, cp, aN, cq, cr, gI, cs, gJ, ct, al, gK, cu, cv, gL, gM int32
	var gN, am, an, ao, aO, c, cw, cx, gO, by, gP, ap, cy, cz, gQ, gR int32
	var gS, cA, s, gT, cB, gU, cC, gV, gW, q, cD, cE, cF, gX, bz, gY int32
	var aq, cG, cH, gZ, g0, g1, cI, I, g2, g3, bA, bB, cJ, cK, cL, cM int32
	var J, ar, cN, cO, cP, D, cQ, cR, cS, cT, cU, cV, g4, cW, g5, cX int32
	var g6, g7, cY, cZ, c0, c1, g8, c2, g9, c3, ha, hb, c4, c5, hc, c6 int32
	var hd, c7, he, hf, hg, hh, c8, c9, da, db, dc, hi, dd, hj, hk, de int32
	var bC, df, hl, bD, hm, as, dg, dh, hn, ho, hp, di, t, hq, hr, bE int32
	var bF, dj, dk, dl, dm, K, at, dn, do, bG, E, dp, dq, dr, ds, hs int32
	var dt, ht, du, hu, hv, dv, dw, dx, dy, hw, dz, hx, dA, hy, hz, dB int32
	var dC, hA, dD, hB, dE, hC, hD, dF, dG, hE, dH, hF, dI, hG, hH, dJ int32
	var dK, hI, dL, hJ, dM, hK, hL, hM, hN, dN, dO, hO, dP, hP, dQ, hQ int32
	var hR, hS, hT, dR, dS, dT, dU, dV, hU, dW, hV, hW, dX, dY, hX, aP int32
	var hY, hZ, u, h0, dZ, h1, d0, h2, h3, k, d1, d2, d3, h4, h5, bH int32
	var d, d4, bI, d5, d6, d7, h6, h7, v, h8, d8, h9, d9, ia, ib, l int32
	var ea, eb, ec, ed, ee, ef, eg, ic, id, eh, L, ei, bJ, ej, ek, el int32
	var bK, r, em, en, ie, ig, ih, ii, eo, ep, eq, er, es, ij, bL, et int32
	var ik, il, N, eu, ev, bM, bN, im, in, ew, F, f, O, ex, ey, ez int32
	var eA, eB, io, ip, eC, P, Q, eD, eE, eF, eG, eH, iq, ir, eI, eJ int32
	var eK, is, it, aQ, eL, eM, eN, iu, iv, eO, G, aR, eP, eQ, n, g int32
	var iw, ix, w, iy, eR, iz, eS, iA, iB, o, eT, eU, eV, eW, iC, iD int32
	var eX, e, eY, bO, eZ, e0, e1, e2, iE, iF, e3, e4, aS, e5, iG, e6 int32
	var bP, e7, e8, au, iH, iI, iJ, iK, e9, fa, fb, iL, iM, iN, aT, fc int32
	var bQ, fd, fe, bR, ff, av, aw, fg, fh, h, fi, fj, iO, bS, H, ax int32
	var fk, iP, iQ, fl, fm, fn, fo, fp, x, y, iR, fq, iS, fr, iT, iU int32
	var fs, iV, ft, iW, fu, iX, iY, fv, bT, bU, bV, bW, fw, fx, fy, fz int32
	var fA, fB, fC, fD, iZ, fE, fF, i0, i1, i2, bX, bY, bZ, aU, b0, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, fO, b1, aV, aW, aX, ay, aY, aZ, a0 int32
	var fP, fQ, a1, a2, a3, a4, a5, a6, fR, fS, R, S, T, U, V, a7 int32
	var a8, a9, ba, bb, fT, fU, W, X, Y, Z, fV, fW, fX, z, A, B int32
	var C, b2, fY, fZ, az, aA, aB, aC, aD, b3, i, j, b4, aa, ab, ac int32
	var ad, ae, af, f0, ag, ah, ai, p, aj, ak, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, bc, f9, ga, bd, gb, gc, be, gd, ge, bf, gf, gg, bg, gh int32
	var gi, gj, bh, i3, i4, i5, bi, gk, gl, bj, gm, gn, bk, gp, gq, bl int32
	var gr, gs, bm, gt, gu, gv, aE, aF int32
	var gw, i6, i7, i8 int64
	_, _, _, _, _, _ = gK, gN, iK, iN, i2, i5
	aG = 0
	gx = m.G0
	b = gx - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aG
	gw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gw
	bn = m.G1
	i6 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i8
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aG {
		goto I
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto k
	}
	if bo == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 21592
	gK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aK
	}
	cu = al + 4913
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	if l2 < 2 {
		goto aM
	}
	cv = 4
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cv
	gL = m.G15
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, al+102398, b)
	a = m.M
e:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj == 0 {
		goto l
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gm {
		goto l
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gn
	if gn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
l:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bk == 0 {
		goto m
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gp {
		goto m
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gq
	if gq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bl == 0 {
		goto n
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gr {
		goto n
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gs
	if gs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
n:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bm == 0 {
		goto o
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gt {
		goto o
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gu
	if gu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
o:
	gv = m.G1
	Fn3161(m, gv+77770, 419, gv+811)
	a = m.M
	aE = 0
	aF = b
f:
	m.G0 = aF + 176
	return aE
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bi == 0 {
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gk {
		goto e
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gl
	if gl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh + 21592
	i3 = m.G15
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, bh+102398, b+80)
	a = m.M
	goto k
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cw
	cx = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[3])))
	by = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[4])))
	gP = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gO, by, gP)
	a = m.M
	if ap == cw {
		goto aO
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cy {
		s = ap
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cy + 1
	s = ap
O:
	gT = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[5])))
	gU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if cC == 0 {
		goto aP
	}
	gV = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, s, cB)
	a = m.M
	q = gV
aQ:
	if q != 0 {
		goto aR
	}
	ea = 0
	eb = s
	ec = 428
aS:
	ed = 0
	a7 = ea
	a8 = ed
	a9 = eb
	ba = ed
	bb = ec
aT:
	fT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fT {
		W = a7
		X = a8
		Y = ba
		Z = bb
		goto h
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fU
	if fU != 0 {
		W = a7
		X = a8
		Y = ba
		Z = bb
		goto h
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	W = a7
	X = a8
	Y = ba
	Z = bb
h:
	if X != 0 {
		z = W
		A = X
		B = Y
		C = Z
		goto b
	}
	az = W
	aA = b
	aB = 0
	aC = Y
	aD = Z
i:
	aa = az
	ab = 0
	ac = aA
	ad = aC
	ae = aB
	af = aD
c:
	f0 = m.G1
	Fn3161(m, f0+77770, af, f0+811)
	a = m.M
	ag = aa
	ah = 0
	ai = ab
	p = ac
	aj = ad
	ak = ae
P:
	if ag == 0 {
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f1 {
		goto p
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f2
	if f2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f3 {
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f4
	if f4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ai == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
r:
	if ak == 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(p)+144))
	if bc == 0 {
		goto t
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f9 {
		goto t
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ga
	if ga != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
t:
	bd = *(*int32)(unsafe.Add(a, uint32(p)+148))
	if bd == 0 {
		goto u
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gb {
		goto u
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gc
	if gc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
u:
	be = *(*int32)(unsafe.Add(a, uint32(p)+152))
	if be == 0 {
		goto v
	}
	gd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gd {
		goto v
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ge
	if ge != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
v:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+156))
	if bf == 0 {
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gf {
		goto w
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gg
	if gg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
w:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+160))
	if bg == 0 {
		aE = ah
		aF = p
		goto f
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gh {
		aE = ah
		aF = p
		goto f
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gi
	if gi != 0 {
		aE = ah
		aF = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aE = ah
	aF = p
	goto f
I:
	switch l2 + -2 {
	case 0:
		bu = aG
		bv = 0
		goto Q
	case 1:
		cj = aG
		goto R
	case 2:
		goto aU
	default:
		goto aJ
	}
J:
	gy = m.G1
	gz = Fn3268(m, l3, l1+l2<<2, b+112, b+144, l2, bo, gy+78734)
	a = m.M
	if gz < 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca != 0 {
		aH = ca
		goto aV
	}
	gA = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < cb {
		goto aW
	}
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gB))) = cb + 1
aW:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cc
	aH = cc
aV:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cd != 0 {
		aJ = cd
		goto aX
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ce + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	aJ = aI
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cf != 0 {
		aK = cf
		goto aZ
	}
	gC = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < cg {
		goto a0
	}
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(gD))) = cg + 1
a0:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ch
	aK = ch
aZ:
	if 1 < uint32(l2) {
		am = aJ
		an = aH
		ao = aK
		goto g
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if gE == 0 {
		gj = l2
		goto N
	}
	bt = l2 + 1
	if bt == 2 {
		am = aJ
		an = aH
		ao = aK
		goto g
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b+144+bt<<2)))
	if gF == 0 {
		gj = bt
		goto N
	}
	am = aJ
	an = aH
	ao = aK
	goto g
K:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	goto J
L:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b8 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	goto K
M:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b7 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	goto L
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b6 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b6 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	goto M
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cl {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cl + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cm {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cm + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bx
	if bv != 0 {
		cp = bv
		goto a7
	}
	gG = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < cn {
		goto a8
	}
	gH = m.G5
	*(*int32)(unsafe.Add(a, uint32(gH))) = cn + 1
a8:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	cp = co
a7:
	if bu != 0 {
		cr = bu
		goto a9
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cq {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cq + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	cr = aN
a9:
	gI = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < cs {
		goto bb
	}
	gJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cs + 1
bb:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	am = cr
	an = cp
	ao = ct
	goto g
R:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ck {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ck + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aM
	bu = cj
	bv = aM
	goto Q
aU:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ci + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	cj = aL
	goto R
aK:
	cu = al + 5666
	goto aL
aM:
	cv = 2
	goto aN
a:
	b4 = 0
	aa = b4
	ab = b4
	ac = b
	ad = i
	ae = b4
	af = j
	goto c
x:
	i = 0
	j = b3
	goto a
y:
	b3 = 428
	goto x
aO:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto be
	}
	gQ = m.G17
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, cz, gR)
	a = m.M
	if gS == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cA = Fn3164(m, by)
	a = m.M
	if cA == 0 {
		goto y
	}
	s = cA
	goto O
aP:
	gW = m.Env.PyObject_GetAttr(m, s, cB)
	a = m.M
	q = gW
	goto aQ
b:
	b2 = 0
	fY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fY {
		az = z
		aA = b
		aB = b2
		aC = B
		aD = C
		goto i
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fZ
	if fZ != 0 {
		az = z
		aA = b
		aB = b2
		aC = B
		aD = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	az = z
	aA = b
	aB = b2
	aC = B
	aD = C
	goto i
S:
	fX = 0
	z = fX
	A = fV
	B = fX
	C = fW
	goto b
T:
	fV = q
	fW = 428
	goto S
d:
	if T == 0 {
		W = R
		X = S
		Y = U
		Z = V
		goto h
	}
	a7 = R
	a8 = S
	a9 = T
	ba = U
	bb = V
	goto aT
U:
	fR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fR {
		R = a1
		S = a2
		T = a3
		U = a5
		V = a6
		goto d
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fS
	if fS != 0 {
		R = a1
		S = a2
		T = a3
		U = a5
		V = a6
		goto d
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	R = a1
	S = a2
	T = a3
	U = a5
	V = a6
	goto d
z:
	fP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fP {
		goto V
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fQ
	if fQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
V:
	if aY == 0 {
		R = aV
		S = aW
		T = aX
		U = aZ
		V = a0
		goto d
	}
	a1 = aV
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
	a6 = a0
	goto U
W:
	b1 = 0
	aV = fL
	aW = b1
	aX = b1
	ay = fM
	aY = fN
	aZ = b1
	a0 = fO
	goto z
X:
	fL = fI
	fM = fJ
	fN = 0
	fO = fK
	goto W
Y:
	i = bC
	j = 432
	goto a
Z:
	fH = 0
	aa = d
	ab = fH
	ac = b
	ad = fG
	ae = fH
	af = 449
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	aa = d
	ab = 0
	ac = b
	ad = aU
	ae = bN
	af = b0
	goto c
B:
	aa = g
	ab = bX
	ac = b
	ad = n
	ae = bY
	af = bZ
	goto c
aa:
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fC {
		goto ab
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fD
	if fD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	iZ = Fn3283(m)
	a = m.M
	if iZ != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fB
	fE = m.G1
	if H != 0 {
		goto bg
	}
	fF = 21592
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fE + fF
	i0 = m.G35
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, fE+44210, b+64)
	a = m.M
bf:
	R = g
	S = 0
	T = H
	U = n
	V = 455
	goto d
ac:
	bX = x
	bY = y
	bZ = fA
	goto B
bi:
	fA = 457
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	z = d
	A = fz
	B = f
	C = 452
	goto b
ae:
	fw = m.G5
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < fx {
		ag = bT
		ah = fw
		ai = bU
		p = b
		aj = bV
		ak = bW
		goto P
	}
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = fx + 1
	ag = bT
	ah = fy
	ai = bU
	p = b
	aj = bV
	ak = bW
	goto P
bj:
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto af
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ef
	if ef != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	eg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eg {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eg + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	eh = 0
	L = m.Env.PyObject_VectorcallMethod(m, id, b+112, int32(-2147483646), eh)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto C
	}
	bJ = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		ek = bJ
		goto bl
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ej {
		goto C
	}
	ek = ej
bl:
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = el
	if el != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if L == 0 {
		fG = eh
		goto Z
	}
	bK = 0
	r = Fn3274(m, L, bK, bK)
	a = m.M
	if r != 0 {
		goto bm
	}
	fL = d
	fM = L
	fN = bK
	fO = 449
	goto W
aR:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	cF = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[3])))
	bz = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[7])))
	gY = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bz, gY)
	a = m.M
	if aq == 0 {
		goto bn
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cG {
		I = aq
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cG + 1
	I = aq
ah:
	g2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g3 = m.G28
	if g2 == g3 {
		goto bo
	}
	J = 0
	ar = q
	cN = b + 116
	cO = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	cP = 0
	D = Fn3151(m, ar, cN, cO, cP)
	a = m.M
	if J == cP {
		goto D
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cQ {
		goto D
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cR
	if cR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	cS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cS {
		goto ai
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		goto aj
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cV
	if cV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aj:
	if D == 0 {
		goto y
	}
	g4 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[8])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(g5)+76))
	if cX == 0 {
		goto bq
	}
	g6 = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, c, cW, D)
	a = m.M
	cY = g6
br:
	cZ = 0
	if cZ <= cY {
		goto bs
	}
	fI = cZ
	fJ = D
	fK = 428
	goto X
bn:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bt
	}
	gZ = m.G17
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, cH, g0)
	a = m.M
	if g1 == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cI = Fn3164(m, bz)
	a = m.M
	if cI == 0 {
		goto T
	}
	I = cI
	goto ah
bo:
	bA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cJ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cJ + 1
bu:
	cK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cK {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cK + 1
bv:
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		goto ak
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	if cM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	J = bB
	ar = bA
	cN = b + 112
	cO = 2
	goto bp
bq:
	g7 = m.Env.PyObject_SetAttr(m, c, cW, D)
	a = m.M
	cY = g7
	goto br
bs:
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto al
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	g8 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[9])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if c3 == 0 {
		goto bw
	}
	ha = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, c, c2, am)
	a = m.M
	c4 = ha
bx:
	c5 = 0
	if c5 <= c4 {
		goto by
	}
	i = c5
	j = 429
	goto a
bw:
	hb = m.Env.PyObject_SetAttr(m, c, c2, am)
	a = m.M
	c4 = hb
	goto bx
by:
	hc = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[10])))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(hd)+76))
	if c7 == 0 {
		goto bz
	}
	he = m.G23
	hf = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, c, c6, he)
	a = m.M
	c8 = hf
bA:
	c9 = 0
	if c9 <= c8 {
		goto bB
	}
	i = c9
	j = 430
	goto a
bz:
	hg = m.G23
	hh = m.Env.PyObject_SetAttr(m, c, c6, hg)
	a = m.M
	c8 = hh
	goto bA
bB:
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[11])))
	dc = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[12])))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(hi)+76))
	if dd == 0 {
		goto bC
	}
	hj = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, c, dc, db)
	a = m.M
	de = hj
bD:
	bC = 0
	if bC <= de {
		goto bE
	}
	i = bC
	j = 431
	goto a
bC:
	hk = m.Env.PyObject_SetAttr(m, c, dc, db)
	a = m.M
	de = hk
	goto bD
bE:
	df = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[3])))
	bD = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[13])))
	hm = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hl, bD, hm)
	a = m.M
	if as == 0 {
		goto bF
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		t = as
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dg + 1
	t = as
am:
	hq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hr = m.G28
	if hq == hr {
		goto bG
	}
	K = 0
	at = t
	dn = -2147483648
	do = b + 116
bH:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	E = Fn3151(m, at, do, dn, bG)
	a = m.M
	if K == bG {
		goto E
	}
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		goto E
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	if dq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	dr = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dr {
		goto an
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ds
	if ds != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
an:
	if E != 0 {
		goto bI
	}
	b3 = 432
	goto x
bF:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto bJ
	}
	hn = m.G17
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, dh, ho)
	a = m.M
	if hp == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	di = Fn3164(m, bD)
	a = m.M
	if di == 0 {
		goto Y
	}
	t = di
	goto am
bG:
	bE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dj {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dj + 1
bK:
	dk = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dk {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dk + 1
bL:
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	K = bF
	at = bE
	dn = 1
	do = b + 112
	goto bH
bI:
	hs = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[14])))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ht)+76))
	if du == 0 {
		goto bM
	}
	hu = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, c, dt, E)
	a = m.M
	dv = hu
bN:
	dw = 0
	if dw <= dv {
		goto bO
	}
	fI = dw
	fJ = E
	fK = 432
	goto X
bM:
	hv = m.Env.PyObject_SetAttr(m, c, dt, E)
	a = m.M
	dv = hv
	goto bN
bO:
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dx {
		goto ap
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dy
	if dy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	hw = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[15])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hx)+76))
	if dA == 0 {
		goto bP
	}
	hy = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, c, dz, an)
	a = m.M
	dB = hy
bQ:
	dC = 0
	if dC <= dB {
		goto bR
	}
	i = dC
	j = 435
	goto a
bP:
	hz = m.Env.PyObject_SetAttr(m, c, dz, an)
	a = m.M
	dB = hz
	goto bQ
bR:
	hA = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[16])))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hB)+76))
	if dE == 0 {
		goto bS
	}
	hC = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, c, dD, aO)
	a = m.M
	dF = hC
bT:
	dG = 0
	if dG <= dF {
		goto bU
	}
	i = dG
	j = 436
	goto a
bS:
	hD = m.Env.PyObject_SetAttr(m, c, dD, aO)
	a = m.M
	dF = hD
	goto bT
bU:
	hE = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[17])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hF)+76))
	if dI == 0 {
		goto bV
	}
	hG = m.T0[dI].(func(*base.Module, int32, int32, int32) int32)(m, c, dH, ao)
	a = m.M
	dJ = hG
bW:
	dK = 0
	if dK <= dJ {
		goto bX
	}
	i = dK
	j = 437
	goto a
bV:
	hH = m.Env.PyObject_SetAttr(m, c, dH, ao)
	a = m.M
	dJ = hH
	goto bW
bX:
	hI = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[18])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hJ)+76))
	if dM == 0 {
		goto bY
	}
	hK = m.G5
	hL = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, c, dL, hK)
	a = m.M
	dN = hL
bZ:
	dO = 0
	if dO <= dN {
		goto b0
	}
	i = dO
	j = 441
	goto a
bY:
	hM = m.G5
	hN = m.Env.PyObject_SetAttr(m, c, dL, hM)
	a = m.M
	dN = hN
	goto bZ
b0:
	hO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[19])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hP)+76))
	if dQ == 0 {
		goto b1
	}
	hQ = m.G5
	hR = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, hQ)
	a = m.M
	dR = hR
b2:
	dS = 0
	if dS <= dR {
		goto b3
	}
	i = dS
	j = 444
	goto a
b1:
	hS = m.G5
	hT = m.Env.PyObject_SetAttr(m, c, dP, hS)
	a = m.M
	dR = hT
	goto b2
b3:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[20])))
	dV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[21])))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hU)+76))
	if dW == 0 {
		goto b4
	}
	hV = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, c, dV, dU)
	a = m.M
	dX = hV
b5:
	dY = 0
	if dY <= dX {
		goto b6
	}
	i = dY
	j = 445
	goto a
b4:
	hW = m.Env.PyObject_SetAttr(m, c, dV, dU)
	a = m.M
	dX = hW
	goto b5
b6:
	hX = m.G5
	if aO == hX {
		aP = 0
		bT = aP
		bU = aP
		bV = aP
		bW = aP
		goto ae
	}
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[22])))
	u = Fn3143(m, hZ)
	a = m.M
	if u == 0 {
		b3 = 448
		goto x
	}
	h0 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[23])))
	h1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if d0 == 0 {
		goto b7
	}
	h2 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, u, dZ)
	a = m.M
	k = h2
b8:
	if k != 0 {
		goto b9
	}
	fV = u
	fW = 448
	goto S
b7:
	h3 = m.Env.PyObject_GetAttr(m, u, dZ)
	a = m.M
	k = h3
	goto b8
b9:
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	d3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d3 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d3 + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	bH = 0
	d = m.Env.PyObject_VectorcallMethod(m, h5, b+112, int32(-2147483646), bH)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d4 {
		goto F
	}
	bI = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		d6 = bI
		goto cb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d5 {
		goto F
	}
	d6 = d5
cb:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d7
	if d7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if d == 0 {
		i = bH
		j = 448
		goto a
	}
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[22])))
	v = Fn3143(m, h7)
	a = m.M
	if v == 0 {
		fG = bH
		goto Z
	}
	h8 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[23])))
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if d9 == 0 {
		goto cc
	}
	ia = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, v, d8)
	a = m.M
	l = ia
cd:
	if l != 0 {
		goto bj
	}
	ea = d
	eb = v
	ec = 449
	goto aS
cc:
	ib = m.Env.PyObject_GetAttr(m, v, d8)
	a = m.M
	l = ib
	goto cd
bm:
	em = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < em {
		goto ar
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = en
	if en != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	ie = m.G23
	if r == ie {
		goto as
	}
	ig = m.G24
	if r == ig {
		goto as
	}
	ih = m.G5
	if r != ih {
		goto ce
	}
as:
	ii = m.G23
	eq = base.B2i32(r == ii)
cf:
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < er {
		goto at
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = es
	if es != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	if eq != 0 {
		goto cg
	}
	n = 0
	g = d
G:
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[22])))
	w = Fn3143(m, ix)
	a = m.M
	if w != 0 {
		goto ch
	}
	bX = 0
	bY = 0
	bZ = 455
	goto B
ce:
	eo = 0
	ep = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if eo <= ep {
		eq = ep
		goto cf
	}
	W = d
	X = r
	Y = eo
	Z = 449
	goto h
cg:
	ij = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[11])))
	et = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < et {
		N = bL
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = et + 1
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[11])))
	N = il
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	eu = m.Env.PyObject_Size(m, d)
	a = m.M
	if eu == -1 {
		ev = 0
		aa = d
		ab = ev
		ac = b
		ad = N
		ae = ev
		af = 451
		goto c
	}
	bM = 452
	bN = 0
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[25])))
	ew = Fn3285(m, N, in, 1, bN)
	a = m.M
	if ew == bN {
		aU = N
		b0 = bM
		goto A
	}
	F = ew
	f = N
cj:
	O = m.Env.PyLong_FromSsize_t(m, eu)
	a = m.M
	if O == 0 {
		fz = F
		goto ad
	}
	ex = Fn3311(m, F, O)
	a = m.M
	if ex < 0 {
		eD = F
		eE = O
		goto ck
	}
	ey = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ey {
		goto au
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ez
	if ez != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	eA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eA {
		goto av
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eB
	if eB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	if ex == 0 {
		goto aw
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[25])))
	eC = 0
	P = Fn3285(m, f, ip, 1, eC)
	a = m.M
	if P == eC {
		eL = bM
		goto ax
	}
	Q = Fn3150(m, d, P)
	a = m.M
	if Q != 0 {
		goto cl
	}
	eD = 0
	eE = P
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	eF = 0
	aV = d
	aW = eD
	aX = eF
	ay = eE
	aY = eF
	aZ = f
	a0 = 452
	goto z
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	G = 0
	aR = Fn3286(m, d, G, G, b+172, G, G, G, G)
	a = m.M
	if aR != 0 {
		goto cn
	}
	az = d
	aA = b
	aB = G
	aC = f
	aD = 454
	goto i
aw:
	goto cm
co:
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eM {
		goto ay
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eN
	if eN != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ay:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[25])))
	eO = Fn3285(m, aQ, iv, 1, 0)
	a = m.M
	if eO != 0 {
		F = eO
		f = aQ
		goto cj
	}
	aU = aQ
	b0 = bM
	goto A
ax:
	aU = f
	b0 = eL
	goto A
cl:
	eG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eG {
		goto az
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eH
	if eH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[26])))
	eI = Fn3312(m, Q, ir, 58)
	a = m.M
	if eI < 0 {
		fz = Q
		goto ad
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eJ {
		goto aA
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eK
	if eK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	if eI == 0 {
		goto aw
	}
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[27])))
	aQ = Fn3285(m, f, it, 2, 1)
	a = m.M
	if aQ != 0 {
		goto co
	}
	eL = 453
	goto ax
cn:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		n = f
		g = aR
		goto G
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		n = f
		g = aR
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = f
	g = aR
	goto G
ch:
	iy = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[23])))
	iz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if eS == 0 {
		goto cp
	}
	iA = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, w, eR)
	a = m.M
	o = iA
cq:
	if o != 0 {
		goto cr
	}
	eT = 0
	a1 = g
	a2 = eT
	a3 = eT
	a4 = w
	a5 = n
	a6 = 455
	goto U
cp:
	iB = m.Env.PyObject_GetAttr(m, w, eR)
	a = m.M
	o = iB
	goto cq
cr:
	eU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eU {
		goto aB
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eV
	if eV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	eW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eW {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eW + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	eX = 0
	e = m.Env.PyObject_VectorcallMethod(m, iD, b+112, int32(-2147483646), eX)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eY {
		goto H
	}
	bO = eY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bO
	if bO != 0 {
		e0 = bO
		goto ct
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto H
	}
	e0 = eZ
ct:
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e1
	if e1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if e == 0 {
		bX = 0
		bY = eX
		bZ = 455
		goto B
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iE = m.G29
	if e2 == iE {
		goto cu
	}
	iF = m.G12
	if e2 != iF {
		goto cv
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e3 != 2 {
		au = e3
		goto aC
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e5 {
		e6 = e4
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = e5 + 1
	iG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e6 = iG
cw:
	bP = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if e7 <= 1073741823 {
		fe = aS
		bR = bP
		ff = e7
		goto aD
	}
	av = aS
	aw = bP
aE:
	fg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fg {
		x = av
		y = aw
		goto j
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fh
	if fh == 0 {
		fn = e
		fo = av
		fp = aw
		goto aF
	}
	x = av
	y = aw
j:
	iR = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[19])))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(iS)+76))
	if fr == 0 {
		goto cx
	}
	iT = m.T0[fr].(func(*base.Module, int32, int32, int32) int32)(m, c, fq, x)
	a = m.M
	fs = iT
cy:
	if 0 <= fs {
		goto cz
	}
	fA = 456
	goto ac
aF:
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
	x = fo
	y = fp
	goto j
cA:
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto aG
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fj
	if fj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	iO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(iO)+112))
	H = m.T0[bS].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if H != 0 {
		goto cB
	}
	fB = 0
	goto aa
aH:
	z = g
	A = e
	B = n
	C = 455
	goto b
cv:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto cA
	}
	goto aH
aD:
	*(*int32)(unsafe.Add(a, uint32(bR))) = ff + 1
	av = fe
	aw = bR
	goto aE
cC:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fc {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fc + 1
cD:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741824 <= fd {
		av = aT
		aw = bQ
		goto aE
	}
	fe = aT
	bR = bQ
	ff = fd
	goto aD
aC:
	if au < 3 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	iH = m.G1
	iI = m.G35
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, iH+102482, b+32)
	a = m.M
	goto aH
cu:
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e8 == 2 {
		goto cC
	}
	au = e8
	goto aC
cE:
	e9 = 455
	if !(0 <= au) {
		z = g
		A = e
		B = n
		C = e9
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	fa = m.G1
	if au == 1 {
		goto cF
	}
	fb = 21592
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fa + fb
	iL = m.G35
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, fa+44210, b+48)
	a = m.M
	z = g
	A = e
	B = n
	C = e9
	goto b
cF:
	fb = 102944
	goto cG
cB:
	ax = m.T0[bS].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ax == 0 {
		fB = 1
		goto aa
	}
	fk = 0
	iP = m.T0[bS].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	iQ = Fn3281(m, iP, 2)
	a = m.M
	if !(fk <= iQ) {
		aV = g
		aW = fk
		aX = H
		ay = ax
		aY = h
		aZ = n
		a0 = 455
		goto z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		x = H
		y = ax
		goto j
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		x = H
		y = ax
		goto j
	}
	fn = h
	fo = H
	fp = ax
	goto aF
cx:
	iU = m.Env.PyObject_SetAttr(m, c, fq, x)
	a = m.M
	fs = iU
	goto cy
cz:
	iV = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[21])))
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(iW)+76))
	if fu == 0 {
		goto cH
	}
	iX = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, c, ft, y)
	a = m.M
	fv = iX
cI:
	if fv < 0 {
		goto bi
	}
	bT = g
	bU = x
	bV = n
	bW = y
	goto ae
cH:
	iY = m.Env.PyObject_SetAttr(m, c, ft, y)
	a = m.M
	fv = iY
	goto cI
bg:
	fF = 102944
	goto bh
}
func Fn3807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, bV, fr, aD, bW, bb, bX, bc, bY, fs, bZ, ft, bd, b0, be int32
	var b1, aE, fu, fv, fw, fx, b2, fy, b3, bf, bg, b4, fz, b5, b6, bh int32
	var F, G, fA, fB, fC, fD, b7, o, e, p, c, b8, fE, b9, ca, fF int32
	var fG, fH, fI, cb, fJ, cc, bi, fK, cd, ce, fL, fM, fN, cf, fO, fP int32
	var cg, ch, aF, ci, fQ, bj, aG, cj, fR, ck, aH, cl, cm, T, fS, fT int32
	var fU, fV, bk, cn, co, cp, fW, fX, fY, U, cq, V, cr, W, cs, f int32
	var fZ, aI, H, f0, bl, f1, bm, f2, ct, f3, f4, cu, cv, q, w, t int32
	var cw, cx, bn, f5, cy, f6, cz, f7, f8, cA, cB, cC, cD, cE, A, f9 int32
	var ga, gb, cF, cG, cH, aJ, bo, gc, gd, ge, cI, cJ, gf, gg, h, cK int32
	var cL, cM, cN, gh, gi, X, cO, bp, cP, cQ, cR, cS, cT, cU, gj, cV int32
	var gk, cW, bq, cX, gl, gm, cY, cZ, aK, c0, gn, br, aL, c1, gp, c2 int32
	var aM, c3, c4, Y, gq, gr, gs, gt, bs, c5, c6, c7, gu, gv, gw, Z int32
	var c8, aa, c9, ab, da, g, gx, aN, bt, gy, db, ac, gz, bu, gA, dc int32
	var gB, gC, dd, de, r, x, s, df, dg, bv, gD, dh, gE, di, gF, gG int32
	var dj, dk, dl, dm, aO, gH, bw, B, gI, dn, bx, do, by, dp, gJ, I int32
	var J, K, dq, aP, dr, gK, ds, dt, C, gL, gM, du, dv, dw, dx, dy int32
	var gN, ad, gO, gP, gQ, bz, dz, dA, D, gR, dB, gS, dC, gT, gU, y int32
	var bA, aQ, bB, bC, gV, aR, gW, gX, gY, dD, z, dE, dF, dG, gZ, g0 int32
	var dH, bD, g1, g2, dI, dJ, dK, dL, dM, ae, dN, dO, dP, dQ, dR, g3 int32
	var g4, L, dS, dT, af, dU, aS, dV, dW, dX, v, dY, ag, aT, aU, aV int32
	var aW, g5, d, g6, dZ, aX, d0, d1, d2, d3, d4, d5, g7, g8, d6, ah int32
	var d7, bE, d8, d9, ea, bF, g9, aY, bG, eb, u, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, E, ha, hb, hc, el, em, en, aZ, bH, hd, he, hf int32
	var eo, ep, hg, hh, i, eq, er, es, et, hi, hj, ai, eu, bI, ev, ew int32
	var ex, bJ, ey, ez, eA, eB, eC, a0, hk, a1, hl, hm, hn, ho, eD, N int32
	var eE, hp, hq, bK, a2, eF, eG, hr, hs, ht, hu, hv, hw, O, hx, eH int32
	var eI, bL, bM, a3, eJ, eK, eL, eM, hy, hz, hA, hB, hC, aj, ak, eN int32
	var eO, eP, eQ, eR, eS, eT, al, am, an, ao, j, k, l, n, bN, bO int32
	var eU, eV, eW, eX, hD, hE, hF, hG, hH, P, Q, R, S, ap, bP, bQ int32
	var bR, bS, aq, bT, eY, eZ, ar, as, at, au, av, a4, e0, e1, aw, e2 int32
	var e3, ax, e4, a5, e5, e6, e7, e8, e9, fa, fb, ay, az, aA, fc, fd int32
	var fe, ff, a6, fg, fh, a7, fi, fj, aB, a8, hI, hJ, hK, a9, fk, fl int32
	var ba, fm, fn, fo, aC int32
	var hL, bU, fp int64
	var hM, hN float64
	_, _, _, _, _, _, _, _, _ = fw, fV, fY, gt, gw, gL, hC, hH, hK
	fq = m.G0
	b = fq - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	bV = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fr
	hL = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hL
	if l3 == 0 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto g
	}
	if aD == 0 {
		goto H
	}
	bW = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto I
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE + 50165
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE + 21592
	fu = m.G15
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aE+102398, b+96)
	a = m.M
h:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fm {
		goto n
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fn
	if fn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
n:
	fo = m.G1
	Fn3701(m, fo+50151, 180, fo+2189)
	a = m.M
	aC = 0
i:
	m.G0 = b + 240
	return aC
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a9 == 0 {
		goto h
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fk {
		goto h
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fl
	if fl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8 + 50165
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a8 + 21592
	hI = m.G15
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, a8+102398, b+128)
	a = m.M
	goto g
ay:
	aB = F + 2
	goto b
az:
	aB = F + 3
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+160))
	e = *(*int32)(unsafe.Add(a, uint32(b)+164))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p
	c = Fn3793(m, e, p, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	if c != 0 {
		goto aA
	}
	b8 = 0
	j = b8
	k = p
	l = b8
	n = 182
a:
	ar = j
	as = k
	at = l
	au = 0
	av = n
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if a4 == 0 {
		goto o
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e0 {
		goto o
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e1
	if e1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
o:
	aw = ar
	e2 = at
	e3 = as
	ax = au
	e4 = av
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if a5 == 0 {
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e5 {
		goto p
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e6
	if e6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
p:
	if aw == 0 {
		goto q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e7 {
		goto q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e8
	if e8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
q:
	if ax == 0 {
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e9 {
		goto r
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fa
	if fa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
r:
	fb = m.G1
	Fn3701(m, fb+50151, e4, fb+2189)
	a = m.M
	ay = 0
	az = e2
	aA = e3
aC:
	if az == 0 {
		goto s
	}
	fc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fc {
		goto s
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fd
	if fd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	if aA == 0 {
		goto t
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fe {
		goto t
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ff
	if ff != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a6 == 0 {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fg {
		goto u
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fh
	if fh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a7 == 0 {
		aC = ay
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fi {
		aC = ay
		goto i
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fj
	if fj != 0 {
		aC = ay
		goto i
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aC = ay
	goto i
J:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bh = l2
		goto aD
	}
	bf = l2
	bg = b + 160 + l2<<2
	b4 = b3
aE:
	fz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fz == 0 {
		aB = bf
		goto b
	}
	b5 = bf + 1
	b6 = b4 + -1
	if b6 != 0 {
		bf = b5
		bg = bg + 4
		b4 = b6
		goto aE
	}
	bh = b5
aD:
	if uint32(l2+1) < 3 {
		goto j
	}
	F = bh
	G = b + 160 + bh<<2
aF:
	fA = *(*int32)(unsafe.Add(a, uint32(G)))
	if fA == 0 {
		aB = F
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if fB != 0 {
		goto aG
	}
	aB = F + 1
	goto b
av:
	fx = m.G1
	b2 = 0
	fy = Fn3786(m, l3, bW, b+176, b+160, l2, aD, fx+50165, b2)
	a = m.M
	if fy < b2 {
		goto g
	}
	goto J
H:
	if l2 != 2 {
		goto ax
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b0 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b1 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = be
	goto j
I:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bY {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bY + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	fs = m.G1
	bZ = 0
	ft = Fn3786(m, l3, bW, b+176, b+160, l2, aD, fs+50165, bZ)
	a = m.M
	if ft < bZ {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto J
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	goto I
aG:
	fC = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if fC == 0 {
		goto ay
	}
	fD = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if fD == 0 {
		goto az
	}
	b7 = F + 4
	if b7 != 2 {
		F = b7
		G = G + 16
		goto aF
	}
	goto j
v:
	eY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eY {
		goto K
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eZ
	if eZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	ar = bP
	as = bQ
	at = bR
	au = bT
	av = bS
	goto k
c:
	ap = 0
	if S == ap {
		ar = ap
		as = P
		at = Q
		au = ap
		av = R
		goto k
	}
	bP = ap
	bQ = P
	bR = Q
	bS = R
	aq = S
	bT = ap
	goto v
w:
	eU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eU {
		goto L
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eV
	if eV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	eW = 0
	eX = 184
	hD = Fn3813(m)
	a = m.M
	if hD != 0 {
		P = eW
		Q = c
		R = eX
		S = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	hE = m.G1
	hF = m.G35
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, hE+44210, b+32)
	a = m.M
	P = eW
	Q = c
	R = eX
	S = H
	goto c
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	fE = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[31])))
	if c == b9 {
		goto M
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fF = m.G25
	if ca != fF {
		goto aL
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fG&-6 != 8 {
		goto aM
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = base.B2i32(fH == 3)
N:
	if bi != 0 {
		goto M
	}
aM:
	fK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[32])))
	if c == cd {
		goto aN
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = m.G25
	if ce != fL {
		goto aO
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fM&-6 != 8 {
		goto O
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = base.B2i32(fN == 2)
P:
	if bq == 0 {
		goto O
	}
aN:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gl = m.G29
	if cX == gl {
		goto aP
	}
	gm = m.G12
	if cX != gm {
		goto aQ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cY != 3 {
		Y = cY
		goto Q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c0 {
		br = cZ
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = c0 + 1
	gn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = gn
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(br)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c1 {
		c2 = br
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = c1 + 1
	gp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c2 = gp
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aM
	r = aL
	x = aM
	s = aK
x:
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bv
	gD = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[33])))
	gE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gE)+76))
	if di == bv {
		goto aU
	}
	gF = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, o, dh, x)
	a = m.M
	dj = gF
aV:
	dk = 0
	if dk <= dj {
		goto aW
	}
	j = dk
	k = r
	l = s
	n = 187
	goto a
d:
	j = al
	k = am
	l = ao
	n = an
	goto a
S:
	al = 0
	am = eR
	an = eS
	ao = eT
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	eN = m.G5
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < eO {
		eQ = eN
		goto aX
	}
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = eO + 1
	eQ = eP
aX:
	ay = eQ
	az = ak
	aA = aj
	goto aC
y:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	eL = 0
	eM = 187
	hy = Fn3813(m)
	a = m.M
	if hy != 0 {
		P = eL
		Q = c
		R = eM
		S = a3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	hz = m.G1
	hA = m.G35
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+44210, b+80)
	a = m.M
	P = eL
	Q = c
	R = eM
	S = a3
	goto c
l:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn3674(m, hk)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a1
	Fn3674(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a1
	hl = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn3674(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a1
	hm = m.G35
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = Fn3803(m, aO, hn)
	a = m.M
	if ho != 0 {
		goto aY
	}
	eH = 193
	eI = a1
aZ:
	Fn3797(m, aO, J, I, K)
	a = m.M
	P = r
	Q = s
	R = eH
	S = eI
	goto c
U:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	aj = eB
	ak = eC
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ec {
		goto V
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ed
	if ed != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ee
	if J == ee {
		goto z
	}
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto z
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	if I == 0 {
		goto A
	}
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto A
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	if K == 0 {
		goto B
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto B
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto a0
	}
	ha = m.G1
	hb = m.G6
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+42410)
	a = m.M
	al = 0
	am = u
	an = 196
	ao = s
	goto d
W:
	if 1073741823 < bG {
		u = aY
		goto m
	}
	eb = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		u = aY
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = aY
	goto m
a1:
	bF = m.Env.PySequence_Tuple(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bF
	if bF == 0 {
		a0 = d
		goto l
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = bF
	bG = g9
	goto W
a2:
	ea = d6 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ea
	aY = d
	bG = ea
	goto W
C:
	d7 = m.G1
	Fn3701(m, d7+25433, 193, d7+2189)
	a = m.M
	bE = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d8 {
		a0 = bE
		goto l
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d9
	if d9 != 0 {
		a0 = bE
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	a0 = bE
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dY {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dY + 1
a3:
	ag = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[34])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	aV = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[36])))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[37])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	d = m.Env.X_PyObject_GC_New(m, g5)
	a = m.M
	if d == 0 {
		ah = v
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	g6 = m.G2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g6 + 1992
	dZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dZ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dZ + 1
a4:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aX
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aX)
	fp = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fp
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fp
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aX
	if aU == aX {
		goto Y
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = d0 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aU
	if aV == 0 {
		goto Z
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = d1 + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aV
	if aT == 0 {
		goto aa
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d2 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d2 + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aT
	if aW == 0 {
		goto ab
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d3 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = d3 + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aW
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d4 {
		goto ac
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d5
	if d5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g8 = m.G29
	if g7 != g8 {
		goto a1
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d6 <= 1073741823 {
		goto a2
	}
	u = d
	goto m
a5:
	aS = 0
	Fn3734(m, L, aS, aS, aS)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dV {
		goto ad
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dW
	if dW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dX
	j = dX
	k = aS
	l = c
	n = bD
	goto a
f:
	dU = 0
	j = dU
	k = dU
	l = c
	n = af
	goto a
a6:
	gV = m.G1
	aR = m.Env.PyObject_Str(m, y)
	a = m.M
	if aR == 0 {
		j = y
		k = aQ
		l = c
		n = bA
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[39])))
	gX = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gY = m.G11
	if gX == gY {
		z = aR
		goto a7
	}
	dD = Fn3809(m, aR, gW)
	a = m.M
	if dD == 0 {
		j = y
		k = aQ
		l = c
		n = bA
		goto a
	}
	z = dD
a7:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	dG = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	dH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = z
	bD = 198
	g1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dJ = 25
	dK = 31
	dL = 2
	dM = 7
	ae = Fn3810(m, b+176, 4, g1+g2+59, dI<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dI)>>(uint(dL)%32))&dM|(dH<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dH)>>(uint(dL)%32))&dM))
	a = m.M
	if ae != 0 {
		goto a8
	}
	ar = 0
	as = aQ
	at = c
	au = z
	av = bD
	goto k
D:
	j = 0
	k = bB
	l = c
	n = bC
	goto a
O:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dy
	gN = m.G1
	ad = m.Env.PyObject_Str(m, c)
	a = m.M
	if ad != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dz = dy
ba:
	dA = 0
	aw = dA
	e2 = c
	e3 = dA
	ax = dz
	e4 = 200
	goto aB
aO:
	gj = m.G22
	if ce != gj {
		goto bb
	}
	hN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bq = base.F64_eq(hN, float64(2))
	goto P
M:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fO = m.G29
	if cf == fO {
		goto bc
	}
	fP = m.G12
	if cf != fP {
		goto bd
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cg != 3 {
		T = cg
		goto af
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ci {
		bj = ch
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ci + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = fQ
be:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cj {
		ck = bj
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cj + 1
	fR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ck = fR
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cl {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cl + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aH
	q = aG
	w = aH
	t = aF
E:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bn
	f5 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[33])))
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(f6)+76))
	if cz == bn {
		goto bh
	}
	f7 = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, o, cy, w)
	a = m.M
	cA = f7
bi:
	cB = 0
	if cB <= cA {
		goto bj
	}
	al = cB
	am = q
	an = 184
	ao = t
	goto d
aL:
	fI = m.G22
	if ca == fI {
		hM = *(*float64)(unsafe.Add(a, uint32(c)+8))
		bi = base.F64_eq(hM, float64(3))
		goto N
	}
	cb = 0
	fJ = m.Env.PyObject_RichCompare(m, c, b9, int32(2))
	a = m.M
	cc = Fn3792(m, fJ)
	a = m.M
	if cb <= cc {
		bi = cc
		goto N
	}
	j = 0
	k = cb
	l = c
	n = 183
	goto a
bd:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto bk
	}
	af = 184
	goto f
bl:
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = U
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cq + 1
bm:
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = V
	cr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cr {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cr + 1
bn:
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = W
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		q = V
		w = W
		t = U
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cs + 1
	q = V
	w = W
	t = U
	goto E
af:
	if T < 4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	fS = m.G1
	fT = m.G35
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, fS+102482, b)
	a = m.M
	af = 184
	goto f
bc:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cm == 3 {
		goto bl
	}
	T = cm
	goto af
bo:
	bk = 0
	cn = 184
	if T < bk {
		bB = bk
		bC = cn
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	co = m.G1
	if T == 1 {
		goto bp
	}
	cp = 21592
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co + cp
	fW = m.G35
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, co+44210, b+16)
	a = m.M
	j = 0
	k = bk
	l = c
	n = cn
	goto a
bp:
	cp = 102944
	goto bq
bk:
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(fZ)+112))
	H = m.T0[aI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = H
	f0 = m.G1
	if H == 0 {
		bN = f0 + 21592
		bO = 0
		goto w
	}
	bl = m.T0[aI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bl
	f1 = m.G1
	if bl == 0 {
		bN = f1 + 102944
		bO = 1
		goto w
	}
	bm = m.T0[aI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bm
	f2 = m.G1
	if bm == 0 {
		bN = f2 + 21592
		bO = 2
		goto w
	}
	ct = 0
	f3 = m.T0[aI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	f4 = Fn3808(m, f3, 3)
	a = m.M
	if !(ct <= f4) {
		bP = f
		bQ = ct
		bR = c
		bS = 184
		aq = H
		bT = 0
		goto v
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto ah
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	q = bl
	w = bm
	t = H
	goto E
bh:
	f8 = m.Env.PyObject_SetAttr(m, o, cy, w)
	a = m.M
	cA = f8
	goto bi
bj:
	cC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cC {
		goto ai
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cD
	if cD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cE
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A == 0 {
		f9 = m.G1
		ga = m.G6
		gb = *(*int32)(unsafe.Add(a, uint32(ga)))
		m.Env.PyErr_SetString(m, gb, f9+42410)
		a = m.M
		al = cE
		am = q
		an = 185
		ao = t
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cF + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	cG = b + 180
	cH = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[42])))
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[43])))
	if bo != gc {
		goto bs
	}
	cI = 24
bt:
	cJ = *(*int32)(unsafe.Add(a, uint32(aJ+cI)))
	if cJ == 0 {
		goto aj
	}
	gf = m.T0[cJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, cG, -2147483646, 0)
	a = m.M
	h = gf
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cK {
		goto ak
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cL
	if cL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	cM = 185
	if h == 0 {
		eR = q
		eS = cM
		eT = t
		goto S
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cN + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = q
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	X = m.Env.PyObject_VectorcallMethod(m, gi, b+176, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = X
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if cO < 1073741824 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
F:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cS
	if X != 0 {
		goto bx
	}
	ar = 0
	as = q
	at = t
	au = cS
	av = cM
	goto k
aj:
	gg = m.Env.PyObject_VectorcallDict(m, aJ, cG, int32(-2147483646), int32(0))
	a = m.M
	h = gg
	goto bu
bs:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+85)))
	if gd&8 == 0 {
		goto aj
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bo)+28))
	cI = ge
	goto bt
bw:
	bp = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	cQ = bp
bz:
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto F
by:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP
	goto bz
bx:
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		aj = q
		ak = t
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU == 0 {
		eA = X
		eB = q
		eC = t
		goto U
	}
	aj = q
	ak = t
	goto e
bb:
	cV = 0
	gk = m.Env.PyObject_RichCompare(m, c, cd, int32(2))
	a = m.M
	cW = Fn3792(m, gk)
	a = m.M
	if cV <= cW {
		bq = cW
		goto P
	}
	j = 0
	k = cV
	l = c
	n = 186
	goto a
aQ:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto bA
	}
	af = 187
	goto f
bB:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c8 + 1
bC:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aa
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c9 + 1
bD:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ab
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		r = aa
		x = ab
		s = Z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = da + 1
	r = aa
	x = ab
	s = Z
	goto x
Q:
	if Y < 4 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	gq = m.G1
	gr = m.G35
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, gq+102482, b+48)
	a = m.M
	af = 187
	goto f
aP:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c4 == 3 {
		goto bB
	}
	Y = c4
	goto Q
bE:
	bs = 0
	c5 = 187
	if Y < bs {
		bB = bs
		bC = c5
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	c6 = m.G1
	if Y == 1 {
		goto bF
	}
	c7 = 21592
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6 + c7
	gu = m.G35
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, c6+44210, b+64)
	a = m.M
	j = 0
	k = bs
	l = c
	n = c5
	goto a
bF:
	c7 = 102944
	goto bG
bA:
	gx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(gx)+112))
	bt = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bt
	gy = m.G1
	if bt == 0 {
		db = 0
		bL = gy + 21592
		bM = db
		a3 = db
		goto y
	}
	ac = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ac
	gz = m.G1
	if ac == 0 {
		bL = gz + 102944
		bM = 1
		a3 = 0
		goto y
	}
	bu = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bu
	gA = m.G1
	if bu == 0 {
		bL = gA + 21592
		bM = 2
		a3 = ac
		goto y
	}
	dc = 0
	gB = m.T0[aN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	gC = Fn3808(m, gB, 3)
	a = m.M
	if !(dc <= gC) {
		bP = 0
		bQ = dc
		bR = c
		bS = 187
		aq = ac
		bT = g
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	r = ac
	x = bu
	s = bt
	goto x
aU:
	gG = m.Env.PyObject_SetAttr(m, o, dh, x)
	a = m.M
	dj = gG
	goto aV
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bw = gH
bH:
	B = *(*int32)(unsafe.Add(a, uint32(bw)))
	if B == 0 {
		goto bI
	}
	gI = m.G5
	if B != gI {
		goto bJ
	}
bI:
	dn = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dn != 0 {
		bw = dn
		goto bH
	}
	bx = 0
	I = bx
	J = bx
	K = bx
bK:
	dq = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[45])))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[46])))
	if dr < 1 {
		goto an
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if gK != 28 {
		goto an
	}
	ds = m.G1
	dt = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[46]))) = dt
	C = *(*int32)(unsafe.Add(a, uint32(ds+895220+dt<<2)+2164))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bU
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(C))) = bU
	gL = m.Env.PyObject_Init(m, C, aP)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	v = C
	goto X
bJ:
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = do + 1
bL:
	by = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dp + 1
bM:
	gJ = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	I = B
	J = by
	K = gJ
	goto bK
an:
	gM = *(*int32)(unsafe.Add(a, uint32(aP)+152))
	du = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, aP, 0)
	a = m.M
	if du != 0 {
		v = du
		goto X
	}
	dv = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < dw {
		ah = dv
		goto C
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = dw + 1
	ah = dx
	goto C
ao:
	gR = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[47])))
	gS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dC == 0 {
		goto bN
	}
	gT = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, o, dB)
	a = m.M
	y = gT
bO:
	bA = 200
	aQ = 0
	if y != 0 {
		goto a6
	}
	bB = aQ
	bC = bA
	goto D
a9:
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[39])))
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gQ = m.G11
	if gP == gQ {
		*(*int32)(unsafe.Add(a, uint32(b)+232)) = ad
		D = ad
		goto ao
	}
	bz = Fn3809(m, ad, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bz
	if bz != 0 {
		D = bz
		goto ao
	}
	dz = 0
	goto ba
bN:
	gU = m.Env.PyObject_GetAttr(m, o, dB)
	a = m.M
	y = gU
	goto bO
a8:
	dN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dN {
		goto ap
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dO
	if dO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	g3 = m.G35
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	L = Fn3687(m, g4, b+172, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = L
	dS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ar:
	if L != 0 {
		goto a5
	}
	af = bD
	goto f
a0:
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < el {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = el + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	em = b + 180
	en = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[42])))
	bH = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[43])))
	if bH != hd {
		goto bQ
	}
	eo = 24
bR:
	ep = *(*int32)(unsafe.Add(a, uint32(aZ+eo)))
	if ep == 0 {
		goto as
	}
	hg = m.T0[ep].(func(*base.Module, int32, int32, int32, int32) int32)(m, aZ, em, -2147483646, 0)
	a = m.M
	i = hg
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = i
	eq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eq {
		goto at
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = er
	if er != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
at:
	es = 196
	if i == 0 {
		eR = u
		eS = es
		eT = s
		goto S
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < et {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = et + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = u
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i
	ai = m.Env.PyObject_VectorcallMethod(m, hj, b+176, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ai
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if eu < 1073741824 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
G:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bJ
	if ai == bJ {
		al = bJ
		am = u
		an = es
		ao = s
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ey {
		aj = u
		ak = s
		goto e
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ez
	if ez != 0 {
		aj = u
		ak = s
		goto e
	}
	eA = ai
	eB = u
	eC = s
	goto U
as:
	hh = m.Env.PyObject_VectorcallDict(m, aZ, em, int32(-2147483646), int32(0))
	a = m.M
	i = hh
	goto bS
bQ:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+85)))
	if he&8 == 0 {
		goto as
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bH)+28))
	eo = hf
	goto bR
bU:
	bI = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	ew = bI
bW:
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ex
	if ex != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto G
bV:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	ev = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ev {
		goto G
	}
	ew = ev
	goto bW
aY:
	eD = m.G1
	Fn3701(m, eD+50151, 193, eD+2189)
	a = m.M
	Fn3796(m, aO, b+236, b+232, b+228)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eE {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eE + 1
bX:
	hp = m.G15
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	bK = 0
	Fn3734(m, hq, bK, bK, N)
	a = m.M
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bK
	Fn3812(m, a2, b+212, b+208, b+204)
	a = m.M
	Fn3796(m, a2, b+224, b+220, b+216)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eF {
		goto au
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eG
	if eG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn3797(m, a2, hr, hs, ht)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn3724(m, a2, hu, hv, hw)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = O
	hx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eH = 195
	eI = hx
	goto aZ
}
func Fn4247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var he, b, c1, hf, b3, b4, c2, b5, c3, hg, hh, c4, hi, c5, hj, c6 int32
	var b6, hk, bn, hl, hm, hn, bo, c7, c8, bp, c9, b7, b8, da, ho, db int32
	var hp, dc, e, G, b9, dd, ca, hq, de, df, dg, dh, aI, hr, di, dj int32
	var dk, hs, ht, hu, bq, dl, dm, dn, do, aJ, dp, dq, dr, ds, dt, du int32
	var hv, dv, dw, cb, aK, dx, a9, hw, cc, br, dy, i, hx, dz, hy, dA int32
	var hz, hA, r, dB, hB, hC, hD, hE, dC, dD, C, dE, au, dF, dG, j int32
	var cd, c, dH, av, hF, ce, aw, hG, dI, cf, dJ, cg, dK, hH, ax, u int32
	var v, hI, dL, hJ, dM, hK, hL, z, dN, hM, hN, hO, k, dO, ch, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, hP, dY, hQ, dZ, hR, ba, hS, ay int32
	var L, hT, d0, hU, hV, hW, hX, hY, ci, d1, d2, cj, hZ, d3, ck, d4 int32
	var h0, h1, cl, h2, bs, d5, bt, d6, d7, d8, d9, bu, ea, eb, ec, ed int32
	var ee, ef, eg, eh, bv, ei, ej, ek, el, em, en, eo, s, h3, H, h4 int32
	var ep, h5, eq, h6, h7, h, I, er, es, et, h8, h9, eu, ev, ew, bw int32
	var ia, ex, N, f, cm, bx, bb, D, A, l, w, x, E, ib, ic, ey int32
	var id, cn, ez, co, eA, cp, eB, cq, eC, eD, ie, ig, ih, cr, eE, eF int32
	var eG, g, bc, eH, eI, ii, eJ, ij, eK, ik, il, t, eL, eM, eN, eO int32
	var im, eP, in, eQ, io, ip, n, eR, eS, eT, eU, iq, ir, bd, be, eV int32
	var eW, cs, ct, eX, eY, by, az, O, bz, eZ, d, e0, e1, e2, e3, bf int32
	var e4, e5, e6, is, it, iu, iv, e7, e8, e9, fa, iw, cu, ix, bg, fb int32
	var fc, iy, iz, iA, fd, J, iB, fe, iC, ff, iD, iE, aA, bA, fg, fh int32
	var o, fi, fj, iF, iG, iH, iI, fk, fl, fm, aB, fn, fo, iJ, cv, iK int32
	var bh, fp, fq, fr, iL, iM, iN, cw, iO, aC, aL, cx, p, fs, iP, cy int32
	var iQ, bi, ft, fu, iR, iS, iT, fv, K, iU, fw, iV, fx, iW, iX, aD int32
	var aM, fy, fz, fA, q, fB, fC, fD, iY, iZ, i0, i1, fE, fF, fG, aE int32
	var fH, fI, i2, cz, i3, bj, fJ, fK, fL, i4, i5, i6, cA, i7, aN, aF int32
	var cB, y, aG, fM, fN, fO, fP, fQ, fR, fS, i8, fT, i9, fU, ja, jb int32
	var aH, fV, fW, cC, fX, fY, B, fZ, f0, bB, f1, jc, jd, f2, f3, f4 int32
	var f5, cD, cE, bC, bD, bE, cF, cG, cH, cI, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, aO, aP, P, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var gh, gi, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, aY, gj, gk, gl int32
	var gm, gn, cJ, cK, cL, cM, cN, gp, gq, gr, gs, gt, gu, bP, cO, cP int32
	var F, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var gv, gw, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, gP, aZ, a0, at, a1, bk, a2, a3 int32
	var a4, a5, a6, a7, a8, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, b1, ha, hb, b2, hc, hd, bl int32
	var bm int32
	var je int64
	_, _, _ = hn, hr, hu
	he = m.G0
	b = he - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	c1 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hf
	je = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = je
	if l3 == 0 {
		goto ab
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b3 < 0 {
		goto q
	}
	if b3 == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 10505
	hr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a1
	}
	di = aI + 4913
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = di
	if l2 < 1 {
		goto a3
	}
	dj = 2
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	if l2 < 1 {
		goto a5
	}
	dk = aI + 21592
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dk
	hs = m.G15
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, aI+102398, b)
	a = m.M
g:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bq == 0 {
		goto r
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dl {
		goto r
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dm
	if dm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
r:
	dn = m.G1
	Fn4131(m, dn+10415, 540, dn+1148)
	a = m.M
	bl = b
	bm = 0
h:
	m.G0 = bl + 80
	return bm
s:
	if a5 == 0 {
		goto t
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gQ {
		goto t
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gR
	if gR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	if a3 == 0 {
		goto u
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gS {
		goto u
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gT
	if gT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
u:
	if a4 == 0 {
		goto v
	}
	gU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gU {
		goto v
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gV
	if gV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	if a1 == 0 {
		goto w
	}
	gW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gW {
		goto w
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gX
	if gX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
w:
	if a8 == 0 {
		goto x
	}
	gY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gY {
		goto x
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gZ
	if gZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	if a7 == 0 {
		goto y
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g0 {
		goto y
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g1
	if g1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	if a6 == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g2 {
		goto z
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = g3
	if g3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	if a0 == 0 {
		goto A
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g4 {
		goto A
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g5
	if g5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < g6 {
		goto B
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g7
	if g7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	g8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g8 {
		goto ae
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g9
	if g9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ae:
	b1 = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if b1 == 0 {
		goto C
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ha {
		goto C
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hb
	if hb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
C:
	b2 = *(*int32)(unsafe.Add(a, uint32(at)+60))
	if b2 == 0 {
		bl = at
		bm = a2
		goto h
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hc {
		bl = at
		bm = a2
		goto h
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hd
	if hd != 0 {
		bl = at
		bm = a2
		goto h
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	bl = at
	bm = a2
	goto h
i:
	gP = m.G1
	Fn4131(m, gP+10415, bU, gP+1148)
	a = m.M
	aZ = bQ
	a0 = bR
	at = b
	a1 = bS
	bk = bT
	a2 = 0
	a3 = bV
	a4 = bW
	a5 = bX
	a6 = bY
	a7 = bZ
	a8 = b0
	goto s
D:
	bQ = cW
	bR = cX
	bS = cQ
	bT = cT
	bU = cU
	bV = cV
	bW = cZ
	bX = c0
	bY = cY
	bZ = cS
	b0 = cR
	goto i
af:
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
	cQ = gD
	cR = gE
	cS = gF
	cT = gG
	cU = gH
	cV = gJ
	cW = gK
	cX = gL
	cY = gM
	cZ = gN
	c0 = gO
	goto D
d:
	if am == 0 {
		goto E
	}
	gx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gx {
		goto E
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gy
	if gy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
E:
	if aj == 0 {
		goto F
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gz {
		goto F
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gA
	if gA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if al == 0 {
		cQ = af
		cR = ag
		cS = ah
		cT = ai
		cU = ak
		cV = an
		cW = ao
		cX = ap
		cY = aq
		cZ = ar
		c0 = as
		goto D
	}
	gB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gB {
		cQ = af
		cR = ag
		cS = ah
		cT = ai
		cU = ak
		cV = an
		cW = ao
		cX = ap
		cY = aq
		cZ = ar
		c0 = as
		goto D
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gC
	if gC != 0 {
		bQ = ao
		bR = ap
		bS = af
		bT = ai
		bU = ak
		bV = an
		bW = ar
		bX = as
		bY = aq
		bZ = ah
		b0 = ag
		goto i
	}
	gD = af
	gE = ag
	gF = ah
	gG = ai
	gH = ak
	gI = al
	gJ = an
	gK = ao
	gL = ap
	gM = aq
	gN = ar
	gO = as
	goto af
c:
	gv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gv {
		af = Q
		ag = R
		ah = S
		ai = U
		aj = V
		ak = W
		al = X
		am = Y
		an = Z
		ao = aa
		ap = ab
		aq = ac
		ar = ad
		as = ae
		goto d
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gw
	if gw != 0 {
		af = Q
		ag = R
		ah = S
		ai = U
		aj = V
		ak = W
		al = X
		am = Y
		an = Z
		ao = aa
		ap = ab
		aq = ac
		ar = ad
		as = ae
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	af = Q
	ag = R
	ah = S
	ai = U
	aj = V
	ak = W
	al = X
	am = Y
	an = Z
	ao = aa
	ap = ab
	aq = ac
	ar = ad
	as = ae
	goto d
G:
	F = 0
	Q = F
	R = F
	S = F
	T = e
	U = e
	V = cO
	W = 541
	X = cP
	Y = F
	Z = F
	aa = F
	ab = F
	ac = F
	ad = F
	ae = F
	goto c
e:
	hx = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[50])))
	hy = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if dA == 0 {
		goto a7
	}
	hz = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, G, dz)
	a = m.M
	r = hz
a8:
	dB = 0
	if r == dB {
		goto ag
	}
	hB = m.G23
	if r == hB {
		goto ah
	}
	hC = m.G24
	if r == hC {
		goto ah
	}
	hD = m.G5
	if r != hD {
		goto a9
	}
ah:
	hE = m.G23
	dE = base.B2i32(r == hE)
ba:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if dE != 0 {
		goto bb
	}
	if 1073741823 < au {
		goto ai
	}
	dF = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	dG = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if dG == 0 {
		goto ag
	}
	j = dG
bc:
	cd = 0
	c = m.Env.PyList_New(m, cd)
	a = m.M
	if c != 0 {
		goto bd
	}
	dH = 0
	cJ = cd
	cK = 546
	cL = dH
	cM = dH
	cN = j
aj:
	gp = cJ
	gq = cK
	gr = cL
	gs = cM
	gt = cN
	gu = 0
be:
	bP = 0
	bQ = bP
	bR = bP
	bS = gp
	bT = i
	bU = gq
	bV = gr
	bW = gs
	bX = gt
	bY = bP
	bZ = bP
	b0 = gu
	goto i
ak:
	if 1073741823 < cc {
		i = br
		goto e
	}
	dy = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		i = br
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = br
	goto e
bf:
	if 1073741823 < ca {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ca + 1
bg:
	do = 0
	aJ = m.Env.PyLong_FromLong(m, do)
	a = m.M
	if aJ != 0 {
		goto bh
	}
	cO = 0
	cP = do
	goto G
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		ca = b9
		goto bi
	}
	dd = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	ca = dd
bi:
	hq = m.G5
	if e != hq {
		goto bf
	}
	de = m.G5
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < df {
		i = de
		goto e
	}
	dg = m.G5
	dh = df + 1
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	cc = dh
	br = dg
	goto ak
ab:
	switch l2 + -1 {
	case 0:
		b7 = 0
		goto al
	case 1:
		goto bj
	default:
		goto a0
	}
q:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bo == 0 {
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < c7 {
		goto g
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = c8
	if c8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	goto g
ac:
	hg = m.G1
	hh = Fn4171(m, l3, l1+l2<<2, b+64, b+56, l2, b3, hg+10505)
	a = m.M
	if hh < 0 {
		goto q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c4 != 0 {
		b6 = c4
		goto bk
	}
	hi = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < c5 {
		goto bl
	}
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(hj))) = c5 + 1
bl:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c6
	b6 = c6
bk:
	if l2 != 0 {
		e = b6
		goto j
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if hk != 0 {
		e = b6
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn + 10505
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn + 102944
	hl = m.G15
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, bn+102398, b+32)
	a = m.M
	goto q
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c3 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c3 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5
	goto ac
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c2 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c2 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	goto ad
al:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < da {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = da + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8
	if b7 != 0 {
		e = b7
		goto j
	}
	ho = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < db {
		goto bp
	}
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(hp))) = db + 1
bp:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dc
	e = dc
	goto j
bj:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < c9 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = c9 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	b7 = bp
	goto al
a1:
	di = aI + 5666
	goto a2
a3:
	dj = 1
	goto a4
a5:
	dk = aI + 102944
	goto a6
bh:
	dp = 0
	dq = Fn4227(m, aJ, e)
	a = m.M
	if dq < dp {
		cO = aJ
		cP = dp
		goto G
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dr {
		goto am
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ds
	if ds != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	if dq == 0 {
		goto br
	}
	dt = 0
	du = m.Env.PyLong_FromLong(m, dt)
	a = m.M
	if du != 0 {
		goto bs
	}
	cO = dt
	cP = 0
	goto G
an:
	if 1073741823 < cb {
		goto ao
	}
	dx = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a9 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a9 + 1
	if a9 == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
H:
	hw = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = hw
	br = aK
	goto ak
br:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if dv <= 1073741823 {
		goto bt
	}
	i = e
	goto e
bs:
	hv = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = hv
	aK = du
	goto an
bt:
	dw = dv + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	cb = dw
	aK = e
	goto an
a7:
	hA = m.Env.PyObject_GetAttr(m, G, dz)
	a = m.M
	r = hA
	goto a8
ap:
	cJ = 0
	cK = gk
	cL = gl
	cM = gm
	cN = gn
	goto aj
ag:
	gj = 0
	gk = 545
	gl = dB
	gm = gj
	gn = gj
	goto ap
a9:
	dC = 0
	dD = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if dC <= dD {
		dE = dD
		goto ba
	}
	C = 0
	af = C
	ag = C
	ah = C
	ai = i
	aj = dC
	ak = 545
	al = C
	am = r
	an = C
	ao = C
	ap = C
	aq = C
	ar = C
	as = C
	goto d
bb:
	if 1073741823 < au {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au + 1
	if au == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	j = r
	goto bc
bd:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(av)+92))
	ce = hF
bu:
	aw = *(*int32)(unsafe.Add(a, uint32(ce)))
	if aw == 0 {
		goto bv
	}
	hG = m.G5
	if aw != hG {
		goto bw
	}
bv:
	dI = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if dI != 0 {
		ce = dI
		goto bu
	}
	cf = 0
	ax = cf
	u = cf
	v = cf
bx:
	hI = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[51])))
	hJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if dM == 0 {
		goto by
	}
	hK = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, G, dL)
	a = m.M
	z = hK
bz:
	if z == 0 {
		goto aq
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dN {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dN + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	hM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hM
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	k = m.Env.PyObject_VectorcallMethod(m, hO, b+64, int32(-2147483644), int32(0))
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dO {
		goto J
	}
	ch = dO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		dQ = ch
		goto bB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto J
	}
	dQ = dP
bB:
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dR
	if dR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if k == 0 {
		goto aq
	}
	if u == 0 {
		goto K
	}
	dS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dS {
		goto K
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if ax == 0 {
		goto L
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		goto L
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
L:
	if v == 0 {
		goto M
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto M
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	hP = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[53])))
	hQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if dZ == 0 {
		goto bC
	}
	hR = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, G, dY)
	a = m.M
	H = hR
bD:
	if H != 0 {
		goto bE
	}
	gk = 552
	gl = c
	gm = k
	gn = j
	goto ap
bw:
	dJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dJ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dJ + 1
bF:
	cg = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dK {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dK + 1
bG:
	hH = m.Env.PyException_GetTraceback(m, aw)
	a = m.M
	ax = aw
	u = cg
	v = hH
	goto bx
by:
	hL = m.Env.PyObject_GetAttr(m, G, dL)
	a = m.M
	z = hL
	goto bz
k:
	aY = 0
	aZ = ee
	a0 = aY
	at = b
	a1 = aY
	bk = i
	a2 = c
	a3 = c
	a4 = aY
	a5 = j
	a6 = aY
	a7 = aY
	a8 = aY
	goto s
ar:
	cJ = cd
	cK = 548
	cL = c
	cM = 0
	cN = j
	goto aj
bC:
	h3 = m.Env.PyObject_GetAttr(m, G, dY)
	a = m.M
	H = h3
	goto bD
aq:
	ba = *(*int32)(unsafe.Add(a, uint32(av)+88))
	hS = m.G61
	if ba == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	L = *(*int32)(unsafe.Add(a, uint32(hS)))
	if ay != L {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = 0
	bt = ba
bI:
	d6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < d6 {
		goto N
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = d7
	if d7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
N:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d8 + 1
bJ:
	d9 = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bu = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ax
	if bu == 0 {
		goto O
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ea {
		goto O
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eb
	if eb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
O:
	if u == 0 {
		goto P
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ec {
		goto P
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ed
	if ed != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	ee = 0
	if v == ee {
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto k
l:
	eh = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ax
	if bv == 0 {
		goto Q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ei {
		goto Q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ej
	if ej != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
Q:
	if u == 0 {
		goto R
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto R
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	if el != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	if v == 0 {
		goto ar
	}
	em = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < em {
		goto ar
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = en
	eo = 548
	s = 0
	if en == s {
		gD = s
		gE = s
		gF = s
		gG = i
		gH = eo
		gI = v
		gJ = c
		gK = s
		gL = s
		gM = s
		gN = s
		gO = j
		goto af
	}
	bQ = s
	bR = s
	bS = s
	bT = i
	bU = eo
	bV = c
	bW = s
	bX = j
	bY = s
	bZ = s
	b0 = s
	goto i
bH:
	hT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(hT)+84))
	if d0&67108864 == 0 {
		goto bK
	}
	hU = Fn4172(m, ay, L)
	a = m.M
	cl = hU
as:
	if cl == 0 {
		goto l
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	bs = h2
at:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = d5
	if bs == d5 {
		goto N
	}
	bt = bs
	goto bI
bK:
	hV = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+84))
	if -1 < hW {
		goto m
	}
	if -1 < d0 {
		goto m
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if hX&1073741824 == 0 {
		goto m
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if hY&64 == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ay)+172))
	if ci == 0 {
		goto bL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if d1 < 1 {
		goto l
	}
	d2 = d1
	cj = ci + 16
bM:
	hZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if hZ == L {
		bs = ba
		goto at
	}
	d3 = d2 + -1
	if d3 == 0 {
		goto l
	}
	d2 = d3
	cj = cj + 4
	goto bM
m:
	h1 = m.Env.PyErr_GivenExceptionMatches(m, ay, L)
	a = m.M
	cl = h1
	goto as
bL:
	ck = ay
bN:
	if ck == 0 {
		goto bO
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ck)+128))
	if d4 != L {
		ck = d4
		goto bN
	}
	bs = ba
	goto at
bO:
	h0 = m.G20
	cl = base.B2i32(L == h0)
	goto as
bE:
	h4 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[54])))
	h5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if eq == 0 {
		goto bP
	}
	h6 = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, H, ep)
	a = m.M
	h = h6
bQ:
	if h != 0 {
		goto bR
	}
	I = 0
	aO = I
	aP = I
	P = H
	aQ = I
	aR = I
	aS = 552
	aT = I
	aU = I
	aV = I
	aW = I
	aX = I
f:
	gh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gh {
		goto au
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gi
	if gi != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	bF = aO
	bG = aW
	bH = aQ
	bI = aR
	bJ = aS
	bK = aT
	bL = aU
	bM = aV
	bN = aP
	bO = aX
av:
	if bH == 0 {
		af = h
		ag = bF
		ah = bG
		ai = i
		aj = bI
		ak = bJ
		al = bK
		am = bL
		an = c
		ao = bM
		ap = bN
		aq = bO
		ar = k
		as = j
		goto d
	}
	Q = h
	R = bF
	S = bG
	T = bH
	U = i
	V = bI
	W = bJ
	X = bK
	Y = bL
	Z = c
	aa = bM
	ab = bN
	ac = bO
	ad = k
	ae = j
	goto c
bP:
	h7 = m.Env.PyObject_GetAttr(m, H, ep)
	a = m.M
	h = h7
	goto bQ
bR:
	er = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	et = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h8 = m.G12
	if et == h8 {
		goto bS
	}
	h9 = m.G29
	if et != h9 {
		goto bT
	}
bS:
	eu = 0
	ev = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ev {
		f = k
		cm = eu
		bx = eu
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ev + 1
	ew = 0
	f = k
	cm = ew
	bx = ew
ax:
	bb = 0
	D = bb
	A = bb
	l = bb
	w = bb
	x = bb
	E = cm
n:
	if bx != 0 {
		goto bU
	}
	ib = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ic = m.G12
	ey = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ib != ic {
		goto bV
	}
	if ey <= E {
		goto o
	}
	id = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(id+E<<2)))
	ez = *(*int32)(unsafe.Add(a, uint32(cn)))
	if ez < 1073741824 {
		cp = cn
		eB = ez
		goto ay
	}
	cq = cn
az:
	g = cq
	bc = E + 1
bW:
	if D == 0 {
		goto S
	}
	eH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eH {
		goto S
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eI
	if eI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	ii = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[55])))
	ij = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if eK == 0 {
		goto bX
	}
	ik = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, g, eJ)
	a = m.M
	t = ik
bY:
	eL = 0
	if t != 0 {
		goto bZ
	}
	eM = 0
	Q = h
	R = g
	S = A
	T = f
	U = i
	V = eL
	W = 554
	X = eM
	Y = eM
	Z = c
	aa = l
	ab = w
	ac = x
	ad = k
	ae = j
	goto c
bT:
	bw = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if bw == 0 {
		gp = h
		gq = 553
		gr = c
		gs = k
		gt = j
		gu = 0
		goto be
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ia)+112))
	if ex != 0 {
		f = bw
		cm = -1
		bx = ex
		goto ax
	}
	N = 0
	Q = h
	R = N
	S = N
	T = bw
	U = i
	V = N
	W = 553
	X = N
	Y = N
	Z = c
	aa = N
	ab = N
	ac = N
	ad = k
	ae = j
	goto c
aA:
	Q = h
	R = g
	S = t
	T = f
	U = i
	V = gb
	W = gc
	X = gd
	Y = ge
	Z = c
	aa = l
	ab = gf
	ac = gg
	ad = k
	ae = j
	goto c
aB:
	gb = f6
	gc = f7
	gd = f8
	ge = f9
	gf = ga
	gg = n
	goto aA
T:
	f6 = cF
	f7 = cG
	f8 = cH
	f9 = cI
	ga = d
	goto aB
p:
	cF = bC
	cG = bD
	cH = bE
	cI = 0
	goto T
aC:
	bC = 0
	bD = 558
	bE = bf
	goto p
U:
	cE = 0
	aO = g
	aP = d
	P = p
	aQ = f
	aR = cE
	aS = cD
	aT = cE
	aU = cE
	aV = l
	aW = t
	aX = n
	goto f
aD:
	cD = 559
	goto U
aE:
	bF = g
	bG = t
	bH = f
	bI = 0
	bJ = fW
	bK = fV
	bL = f5
	bM = aG
	bN = d
	bO = n
	goto av
b0:
	f5 = f4
	goto aE
o:
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eE {
		goto aF
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eF
	if eF != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eG + 1
b1:
	aZ = l
	a0 = w
	at = b
	a1 = h
	bk = i
	a2 = c
	a3 = c
	a4 = k
	a5 = j
	a6 = x
	a7 = A
	a8 = D
	goto s
bU:
	eC = m.T0[bx].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if eC != 0 {
		g = eC
		bc = E
		goto bW
	}
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto o
	}
	ie = m.G30
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = Fn4184(m, eD, ig)
	a = m.M
	if ih != 0 {
		goto b2
	}
	cr = 0
	Q = h
	R = D
	S = A
	T = f
	U = i
	V = cr
	W = 553
	X = cr
	Y = cr
	Z = c
	aa = l
	ab = w
	ac = x
	ad = k
	ae = j
	goto c
ay:
	*(*int32)(unsafe.Add(a, uint32(cp))) = eB + 1
	cq = cp
	goto az
bV:
	if ey <= E {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(f+16+E<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eA {
		cq = co
		goto az
	}
	cp = co
	eB = eA
	goto ay
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bX:
	il = m.Env.PyObject_GetAttr(m, g, eJ)
	a = m.M
	t = il
	goto bY
bZ:
	if A == 0 {
		goto V
	}
	eN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eN {
		goto V
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eO
	if eO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	im = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[56])))
	in = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if eQ == 0 {
		goto b3
	}
	io = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, g, eP)
	a = m.M
	n = io
b4:
	if n != 0 {
		goto b5
	}
	eR = 0
	gb = eL
	gc = 555
	gd = eR
	ge = eR
	gf = w
	gg = x
	goto aA
b3:
	ip = m.Env.PyObject_GetAttr(m, g, eP)
	a = m.M
	n = ip
	goto b4
b5:
	if x == 0 {
		goto W
	}
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eS {
		goto W
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eT
	if eT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	eU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eU {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eU + 1
b6:
	iq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ir = m.G28
	if iq == ir {
		goto b7
	}
	by = -2147483647
	az = h
	O = 0
	bz = b + 68
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	eZ = 0
	d = Fn4124(m, az, bz, by, eZ)
	a = m.M
	if O == eZ {
		goto Y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e0 {
		goto Y
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e1
	if e1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	e2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aG:
	bf = 0
	if d != 0 {
		goto b8
	}
	e4 = 0
	f6 = e4
	f7 = 556
	f8 = bf
	f9 = e4
	ga = w
	goto aB
b7:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eV {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eV + 1
b9:
	eW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eW {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eW + 1
ca:
	cs = 2
	ct = b + 64
	eX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eX {
		by = cs
		az = bd
		O = be
		bz = ct
		goto X
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eY
	if eY != 0 {
		by = cs
		az = bd
		O = be
		bz = ct
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	by = cs
	az = bd
	O = be
	bz = ct
	goto X
b8:
	if w == 0 {
		goto Z
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e5 {
		goto Z
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e6
	if e6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	is = m.G23
	if d == is {
		goto aH
	}
	it = m.G24
	if d == it {
		goto aH
	}
	iu = m.G5
	if d != iu {
		goto cb
	}
aH:
	iv = m.G23
	e9 = base.B2i32(d == iv)
cc:
	if e9 == 0 {
		D = g
		A = t
		w = d
		x = n
		E = bc
		goto n
	}
	fa = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[57])))
	cu = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[58])))
	ix = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, iw, cu, ix)
	a = m.M
	if bg == 0 {
		goto cd
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fb {
		J = bg
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fb + 1
	J = bg
aI:
	iB = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[59])))
	iC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if ff == 0 {
		goto ce
	}
	iD = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, J, fe)
	a = m.M
	aA = iD
cf:
	bA = 558
	if aA == 0 {
		bC = J
		bD = bA
		bE = bf
		goto p
	}
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fg {
		goto aJ
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fh
	if fh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	o = Fn4248(m, n, aA)
	a = m.M
	if o != 0 {
		goto cg
	}
	cF = 0
	cG = bA
	cH = bf
	cI = aA
	goto T
cb:
	e7 = 0
	e8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if e7 <= e8 {
		e9 = e8
		goto cc
	}
	bC = e7
	bD = 557
	bE = 0
	goto p
cd:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto ch
	}
	iy = m.G17
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, fc, iz)
	a = m.M
	if iA == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	fd = Fn4137(m, cu)
	a = m.M
	if fd == 0 {
		goto aC
	}
	J = fd
	goto aI
ce:
	iE = m.Env.PyObject_GetAttr(m, J, fe)
	a = m.M
	aA = iE
	goto cf
cg:
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		goto aK
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fj
	if fj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aK:
	iF = m.G23
	if o == iF {
		goto aL
	}
	iG = m.G24
	if o == iG {
		goto aL
	}
	iH = m.G5
	if o != iH {
		goto ci
	}
aL:
	iI = m.G23
	fm = base.B2i32(o == iI)
cj:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if fm == 0 {
		goto ck
	}
	if 1073741823 < aB {
		goto aM
	}
	fn = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fn
	if fn != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	fo = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[57])))
	cv = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[60])))
	iK = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, cv, iK)
	a = m.M
	if bh == 0 {
		goto cl
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fp {
		p = bh
		goto a
	}
	fq = fp + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fq
	aC = bh
	aL = fq
cm:
	if 1073741823 < aL {
		p = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aL + 1
	if aL == 1073741823 {
		p = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aL
	if aL != 0 {
		p = aC
		goto a
	}
	cx = aC
cn:
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	p = cx
a:
	fs = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[57])))
	cy = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[58])))
	iQ = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, iP, cy, iQ)
	a = m.M
	if bi == 0 {
		goto co
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ft {
		K = bi
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ft + 1
	K = bi
aN:
	iU = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[61])))
	iV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if fx == 0 {
		goto cp
	}
	iW = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, K, fw)
	a = m.M
	aD = iW
cq:
	aM = 559
	if aD != 0 {
		goto cr
	}
	fy = 0
	aO = g
	aP = d
	P = p
	aQ = f
	aR = fy
	aS = aM
	aT = fy
	aU = K
	aV = l
	aW = t
	aX = n
	goto f
ci:
	fk = 0
	fl = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if fk <= fl {
		fm = fl
		goto cj
	}
	cF = o
	cG = bA
	cH = 0
	cI = fk
	goto T
aO:
	bC = 0
	bD = bA
	bE = bf
	goto p
ck:
	if 1073741823 < aB {
		p = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
	if aB == 1073741823 {
		p = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		p = o
		goto a
	}
	cx = o
	goto cn
cl:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto cs
	}
	iL = m.G17
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, fr, iM)
	a = m.M
	if iN == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	cw = Fn4137(m, cv)
	a = m.M
	if cw == 0 {
		goto aO
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cw)))
	aC = cw
	aL = iO
	goto cm
co:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto ct
	}
	iR = m.G17
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, fu, iS)
	a = m.M
	if iT == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	fv = Fn4137(m, cy)
	a = m.M
	if fv == 0 {
		goto aD
	}
	K = fv
	goto aN
cp:
	iX = m.Env.PyObject_GetAttr(m, K, fw)
	a = m.M
	aD = iX
	goto cq
cr:
	fz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fz {
		goto aP
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fA
	if fA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aP:
	q = Fn4248(m, n, aD)
	a = m.M
	if q == 0 {
		fB = 0
		aO = g
		aP = d
		P = p
		aQ = f
		aR = fB
		aS = aM
		aT = aD
		aU = fB
		aV = l
		aW = t
		aX = n
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fC {
		goto aQ
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fD
	if fD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aQ:
	iY = m.G23
	if q == iY {
		goto aR
	}
	iZ = m.G24
	if q == iZ {
		goto aR
	}
	i0 = m.G5
	if q != i0 {
		goto cu
	}
aR:
	i1 = m.G23
	fG = base.B2i32(q == i1)
cv:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if fG == 0 {
		goto cw
	}
	if 1073741823 < aE {
		goto aS
	}
	fH = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fH
	if fH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	fI = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[57])))
	cz = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[62])))
	i3 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, i2, cz, i3)
	a = m.M
	if bj == 0 {
		goto cx
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fJ {
		y = bj
		goto b
	}
	fK = fJ + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fK
	aN = fK
	aF = bj
cy:
	if 1073741823 < aN {
		y = aF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aN + 1
	if aN == 1073741823 {
		y = aF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aN
	if aN != 0 {
		y = aF
		goto b
	}
	cB = aF
cz:
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	y = cB
b:
	aG = Fn4210(m, p, y)
	a = m.M
	if aG != 0 {
		goto cA
	}
	fM = 0
	aO = g
	aP = d
	P = p
	aQ = f
	aR = y
	aS = aM
	aT = fM
	aU = fM
	aV = l
	aW = t
	aX = n
	goto f
cu:
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if fE <= fF {
		fG = fF
		goto cv
	}
	aO = g
	aP = d
	P = p
	aQ = f
	aR = fE
	aS = aM
	aT = 0
	aU = q
	aV = l
	aW = t
	aX = n
	goto f
cw:
	if 1073741823 < aE {
		y = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
	if aE == 1073741823 {
		y = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		y = q
		goto b
	}
	cB = q
	goto cz
cx:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto cB
	}
	i4 = m.G17
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, fL, i5)
	a = m.M
	if i6 == 0 {
		cD = aM
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	cA = Fn4137(m, cz)
	a = m.M
	if cA == 0 {
		cD = aM
		goto U
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cA)))
	aN = i7
	aF = cA
	goto cy
cA:
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fN {
		goto aT
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fO
	if fO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aT:
	fP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fP {
		goto aU
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fQ
	if fQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	if l == 0 {
		goto aa
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fR {
		goto aa
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fS
	if fS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	i8 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[63])))
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if fU == 0 {
		goto cC
	}
	ja = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, d, fT)
	a = m.M
	aH = ja
cD:
	fV = 0
	fW = 560
	if aH != 0 {
		goto cE
	}
	f5 = 0
	goto aE
cC:
	jb = m.Env.PyObject_GetAttr(m, d, fT)
	a = m.M
	aH = jb
	goto cD
cE:
	cC = Fn4211(m, aG, aH)
	a = m.M
	if cC == 0 {
		f4 = aH
		goto aV
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fX {
		goto aW
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fY
	if fY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aW:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B != 0 {
		goto cF
	}
	bF = g
	bG = t
	bH = f
	bI = cC
	bJ = fW
	bK = fV
	bL = 0
	bM = aG
	bN = d
	bO = n
	goto av
aV:
	goto b0
cF:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fZ {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fZ + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = d
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f0 <= bB {
		goto aX
	}
	if bB <= f0>>1 {
		goto aX
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f1 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = f1 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB + 1
	jc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(jc+bB<<2))) = B
aY:
	f2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f2 {
		D = g
		A = t
		l = aG
		w = d
		x = n
		E = bc
		goto n
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f3
	if f3 != 0 {
		D = g
		A = t
		l = aG
		w = d
		x = n
		E = bc
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	D = g
	A = t
	l = aG
	w = d
	x = n
	E = bc
	goto n
aX:
	jd = m.Env.PyList_Append(m, c, B)
	a = m.M
	if jd == -1 {
		f4 = B
		goto aV
	}
	goto aY
	goto aY
}
func Fn5015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, f6, b, bH, f7, aW, f8, ad, bI, bJ, f9, ga, gb, bK, aX, o int32
	var gc, gd, ge, gf, bL, bM, bN, bO, bP, bQ, gg, aY, gh, ae, bR, bS int32
	var gi, gj, gk, bT, aZ, N, bU, gl, gm, bV, bW, bX, bY, gn, a0, gp int32
	var af, bZ, b0, gq, gr, gs, b1, a1, O, gt, gu, b2, b3, b4, b5, b6 int32
	var b7, b8, p, gv, a2, D, gw, b9, a3, ca, a4, cb, gx, w, f, g int32
	var cc, gy, a5, gz, ag, cd, ce, gA, gB, gC, cf, a6, x, cg, gD, a7 int32
	var gE, ah, ch, ci, gF, gG, gH, cj, a8, ck, ai, cl, gI, a9, gJ, aj int32
	var cm, cn, gK, gL, gM, co, P, gN, gO, aA, ba, cp, cq, cr, cs, ak int32
	var ct, cu, Q, t, cv, cw, cx, cy, cz, cA, cB, cC, y, gP, cD, cE int32
	var E, gQ, cF, cG, cH, h, gR, cI, cJ, F, cK, cL, cM, aB, gS, G int32
	var cN, gT, aC, bb, cO, cP, cQ, cR, al, R, cS, cT, cU, c, cV, cW int32
	var cX, cY, cZ, c0, c1, am, gU, bc, H, gV, c2, bd, c3, be, c4, gW int32
	var aD, j, k, c5, c6, gX, bf, gY, an, c7, c8, gZ, g0, g1, c9, bg int32
	var da, I, db, g2, bh, g3, ao, dc, dd, g4, g5, g6, de, g7, g8, df int32
	var dg, g9, ha, S, dh, hb, hc, ap, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, hd, bi, he, aq, ds, dt, hf, hg, hh, bj, du, J, dv, hi int32
	var bk, hj, ar, dw, dx, hk, hl, hm, bl, as, hn, ho, l, dy, dz, dA int32
	var dB, dC, dD, dE, hp, dF, hq, dG, hr, hs, ht, hu, dH, hv, hw, hx int32
	var dI, dJ, K, dK, dL, dM, aE, bm, dN, dO, dP, dQ, dR, dS, hy, dT int32
	var hz, dU, hA, dV, dW, dX, hB, hC, dY, hD, hE, hF, hG, T, dZ, d0 int32
	var d1, d2, d3, aF, d4, d5, d6, d7, d8, d9, ea, eb, at, ec, ed, ee int32
	var U, ef, eg, eh, ei, ej, z, A, ek, el, em, en, eo, B, ep, V int32
	var W, X, Y, hH, eq, hI, hJ, hK, er, hL, hM, hN, hO, n, es, et int32
	var eu, ev, hP, hQ, hR, hS, hT, bn, ew, ex, hU, bo, ey, aG, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aH, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, d, aI int32
	var e4, e5, L, aJ, e6, e7, aK, e8, e9, C, bp, fa, Z, fb, aa, fc int32
	var q, e, fd, hV, bq, hW, au, fe, ff, hX, hY, hZ, fg, i, h0, h1 int32
	var h2, h3, fh, h4, fi, br, fj, bs, bt, fk, fl, bu, fm, h5, av, fn int32
	var bv, bw, fo, h6, fp, bx, ab, h7, h8, h9, aL, by, fq, bz, fr, ia int32
	var fs, bA, ft, ib, fu, aw, bB, ic, aM, fv, fw, id, ie, aN, fx, fy int32
	var fz, fA, fB, fC, aO, aP, fD, fE, fF, ig, fG, ih, fH, aQ, fI, fJ int32
	var fK, fL, ii, fM, ij, fN, ik, il, aR, fO, fP, fQ, aS, fR, fS, fT int32
	var fU, fV, fW, bC, bD, bE, ax, ay, az, fX, fY, r, s, aT, fZ, f0 int32
	var aU, f1, f2, f3, bF, bG, u, v, f4, f5, ac int32
	var im float64
	_ = ie
	aV = 0
	f6 = m.G0
	b = f6 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	bH = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[64])))
	aW = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[65])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f7, aW, f8)
	a = m.M
	if ad == aV {
		goto aZ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bI + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	o = ad
a1:
	gc = m.G23
	if o == gc {
		goto Z
	}
	gd = m.G24
	if o == gd {
		goto Z
	}
	ge = m.G5
	if o != ge {
		goto a2
	}
Z:
	gf = m.G23
	bN = base.B2i32(o == gf)
a3:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto aa
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if bN == 0 {
		goto l
	}
	bQ = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[64])))
	aY = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[66])))
	gh = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gg, aY, gh)
	a = m.M
	if ae == 0 {
		goto a4
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bR + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	N = ae
a6:
	bU = 0
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[67])))
	bV = m.Env.PyObject_HasAttrWithError(m, N, gm)
	a = m.M
	if bV != -1 {
		goto a7
	}
	ax = N
	ay = bU
	az = 897
ab:
	fX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fX {
		r = ay
		s = az
		goto b
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fY
	if fY != 0 {
		r = ay
		s = az
		goto b
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	r = ay
	s = az
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aT == 0 {
		goto m
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fZ {
		goto m
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = f0
	if f0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
m:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aU == 0 {
		goto n
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < f1 {
		goto n
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = f2
	if f2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	f3 = m.G1
	Fn4841(m, f3+94563, s, f3+890)
	a = m.M
	bF = 0
	bG = r
a8:
	if bG == 0 {
		ac = bF
		goto e
	}
	u = bF
	v = bG
d:
	f4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f4 {
		ac = u
		goto e
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f5
	if f5 != 0 {
		ac = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ac = u
e:
	m.G0 = b + 32
	return ac
aZ:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto ac
	}
	f9 = m.G17
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, bJ, ga)
	a = m.M
	if gb != 0 {
		goto a9
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	r = bK
	s = 896
	goto b
ac:
	aX = Fn4865(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	if aX != 0 {
		o = aX
		goto a1
	}
	r = 0
	s = 896
	goto b
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
ad:
	if bC == 0 {
		r = bD
		s = bE
		goto b
	}
	ax = bC
	ay = bD
	az = bE
	goto ab
a2:
	bL = 0
	bM = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bL <= bM {
		bN = bM
		goto a3
	}
	bC = o
	bD = bL
	bE = 896
	goto ad
ba:
	b8 = b + 4
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(p)+92))
	a2 = gv
bb:
	D = *(*int32)(unsafe.Add(a, uint32(a2)))
	if D == 0 {
		goto bc
	}
	gw = m.G5
	if D != gw {
		goto bd
	}
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if b9 != 0 {
		a2 = b9
		goto bb
	}
	a3 = 0
	w = a3
	f = a3
	g = a3
be:
	cc = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[64])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[68])))
	gz = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gy, a5, gz)
	a = m.M
	if ag == 0 {
		goto bf
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cd {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cd + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	x = ag
bh:
	cg = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[64])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[69])))
	gE = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gD, a7, gE)
	a = m.M
	if ah == 0 {
		goto bi
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ch {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ch + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	ai = ah
bk:
	cl = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[64])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[70])))
	gJ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gI, a9, gJ)
	a = m.M
	if aj == 0 {
		goto bl
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cm {
		P = aj
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cm + 1
	P = aj
ae:
	gN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gO = m.G28
	if gN == gO {
		goto bm
	}
	ak = x
	ct = b8
	cu = -2147483646
	Q = 0
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	t = Fn4847(m, ak, ct, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	if Q == 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto o
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		goto ag
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cA
	if cA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		goto ah
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cC
	if cC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	if t == y {
		d = y
		goto a
	}
	gP = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[71])))
	E = m.Env.X_PyType_Lookup(m, cD, cE)
	a = m.M
	if E == 0 {
		goto bo
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gQ)+136))
	if cF != 0 {
		goto bp
	}
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cG {
		h = E
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cG + 1
	h = E
ai:
	gR = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[72])))
	F = m.Env.X_PyType_Lookup(m, cI, cJ)
	a = m.M
	if F == 0 {
		goto bq
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+136))
	if cL != 0 {
		goto br
	}
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cM {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cM + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	G = F
	cN = cK
bt:
	gT = m.G28
	if cN == gT {
		goto bu
	}
	al = G
	R = 0
	cS = b8
	cT = -2147483648
bv:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	c = Fn4847(m, al, cS, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if R == cU {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aj:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ
	if c == cZ {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto ak
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(am)+92))
	bc = gU
bw:
	H = *(*int32)(unsafe.Add(a, uint32(bc)))
	if H == 0 {
		goto bx
	}
	gV = m.G5
	if H != gV {
		goto by
	}
bx:
	c2 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if c2 != 0 {
		bc = c2
		goto bw
	}
	bd = 0
	aD = bd
	j = bd
	k = bd
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c5 + 1
bA:
	c6 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[64])))
	bf = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[67])))
	gY = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bf, gY)
	a = m.M
	if an == 0 {
		goto bB
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c7 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c7 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	I = an
bD:
	db = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[64])))
	bh = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[73])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bh, g3)
	a = m.M
	if ao == 0 {
		goto bE
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dc {
		S = ao
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dc + 1
	S = ao
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	dh = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	ap = m.Env.PyObject_VectorcallMethod(m, hc, b, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto am
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dk {
		goto an
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dl
	if dl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dm {
		goto ao
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dn
	if dn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	if ap != 0 {
		goto bF
	}
	B = 902
c:
	ep = m.G1
	Fn4841(m, ep+94563, B, ep+890)
	a = m.M
	Fn4842(m, am, b+28, b+20, b+24)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	Y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if Y == 0 {
		goto r
	}
	hH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(hH)+64))
	if eq != 0 {
		goto bG
	}
	hI = m.Env.PyObject_Call(m, h, Y, int32(0))
	a = m.M
	n = hI
ap:
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < es {
		goto aq
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = et
	if et != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	eu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eu {
		goto ar
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ev
	if ev != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	if n == 0 {
		goto r
	}
	hP = m.G23
	if n == hP {
		goto as
	}
	hQ = m.G24
	if n == hQ {
		goto as
	}
	hR = m.G5
	if n != hR {
		goto bH
	}
as:
	hS = m.G23
	bn = base.B2i32(n == hS)
bI:
	ew = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ew {
		goto at
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ex
	if ex != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	if bn < 0 {
		goto r
	}
	if bn != 0 {
		goto bJ
	}
	hU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4918(m, hU, V, W, X)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
r:
	ey = *(*int32)(unsafe.Add(a, uint32(am)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = aD
	if aG == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if k != 0 {
		goto bK
	}
	d = c
a:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aI == 0 {
		L = d
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e4 {
		L = d
		goto f
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e5
	if e5 != 0 {
		L = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	L = d
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aJ == 0 {
		goto u
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e6 {
		goto u
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e7
	if e7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aK == 0 {
		goto v
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e8 {
		goto v
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e9
	if e9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	C = *(*int32)(unsafe.Add(a, uint32(p)+88))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if C != 0 {
		goto bL
	}
	fa = 0
	q = fa
	e = fa
w:
	fd = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[64])))
	bq = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[76])))
	hW = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hV, bq, hW)
	a = m.M
	if au == 0 {
		goto bM
	}
	fe = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fe {
		i = au
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fe + 1
	i = au
au:
	if e == i {
		aM = 1
		goto x
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+84))
	if -1 < h1 {
		goto y
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if h2&64 == 0 {
		goto y
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(h3)+84))
	if -1 < fh {
		goto av
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if h4&64 == 0 {
		goto av
	}
	fi = 1
	if e == i {
		av = fi
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if br == 0 {
		goto bN
	}
	fj = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if 1 <= fj {
		goto bO
	}
	fn = 0
bP:
	aM = fn
x:
	fv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fv {
		goto aw
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fw
	if fw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	if C == 0 {
		goto ax
	}
	id = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if id == q {
		goto ax
	}
	ie = m.Env.PyException_SetTraceback(m, C, q)
	a = m.M
ax:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = C
	if aN == 0 {
		goto z
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fx {
		goto z
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fy
	if fy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fz {
		goto A
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fA
	if fA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if q == 0 {
		goto B
	}
	fB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fB {
		goto B
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fC
	if fC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	if aM != 0 {
		goto bQ
	}
	fO = aO
	fP = 901
bR:
	fQ = *(*int32)(unsafe.Add(a, uint32(p)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = w
	if aS == 0 {
		goto C
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fR {
		goto C
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fS
	if fS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fT {
		goto D
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fU
	if fU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if g == 0 {
		goto E
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto E
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	bC = fO
	bD = L
	bE = fP
	goto ad
l:
	b5 = m.G24
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
		ac = b5
		goto e
	}
	b7 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6 + 1
	ac = b7
	goto e
a4:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto ay
	}
	gi = m.G17
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, bS, gj)
	a = m.M
	if gk != 0 {
		goto bS
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bT
	r = bT
	s = 897
	goto b
ay:
	aZ = Fn4865(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	if aZ != 0 {
		N = aZ
		goto a6
	}
	r = 0
	s = 897
	goto b
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
a7:
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto az
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	if bV == 0 {
		goto l
	}
	bY = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[64])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[66])))
	gp = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gn, a0, gp)
	a = m.M
	if af == 0 {
		goto bT
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bZ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	O = af
bV:
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[73])))
	b2 = m.Env.PyObject_HasAttrWithError(m, O, gu)
	a = m.M
	if b2 != -1 {
		goto bW
	}
	ax = O
	ay = bU
	az = 898
	goto ab
bT:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aA
	}
	gq = m.G17
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, b0, gr)
	a = m.M
	if gs != 0 {
		goto bX
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1
	r = b1
	s = 898
	goto b
aA:
	a1 = Fn4865(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1
	if a1 != 0 {
		O = a1
		goto bV
	}
	r = 0
	s = 898
	goto b
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bW:
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto aB
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if b2 != 0 {
		goto ba
	}
	goto l
bd:
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ca {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ca + 1
bY:
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cb {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cb + 1
bZ:
	gx = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	w = D
	f = a4
	g = gx
	goto be
bf:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto aC
	}
	gA = m.G17
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, ce, gB)
	a = m.M
	if gC != 0 {
		goto b0
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cf
	d = cf
	goto a
aC:
	a6 = Fn4865(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	if a6 != 0 {
		x = a6
		goto bh
	}
	d = 0
	goto a
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
bi:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto aD
	}
	gF = m.G17
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, ci, gG)
	a = m.M
	if gH != 0 {
		goto b1
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj
	L = cj
	goto f
aD:
	a8 = Fn4865(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	ck = 0
	if a8 == ck {
		L = ck
		goto f
	}
	ai = a8
	goto bk
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bl:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto aE
	}
	gK = m.G17
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cn, gL)
	a = m.M
	if gM != 0 {
		goto b2
	}
	d = 0
	goto a
aE:
	co = Fn4865(m, a9)
	a = m.M
	if co != 0 {
		P = co
		goto ae
	}
	d = 0
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bm:
	aA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cp {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cp + 1
b3:
	cq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cq {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cq + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cr {
		goto aF
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cs
	if cs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	ak = aA
	ct = b
	cu = 3
	Q = ba
	goto bn
aG:
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	B = en
	goto c
h:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ek
	if A == ek {
		B = z
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < el {
		B = z
		goto c
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = em
	if em != 0 {
		B = z
		goto c
	}
	en = z
	eo = A
	goto aG
aH:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = ei
	A = ej
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if ef <= 1073741823 {
		goto b5
	}
	z = 902
	A = U
	goto h
bo:
	g9 = m.G4
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	m.Env.PyErr_SetObject(m, ha, cE)
	a = m.M
	d = y
	goto a
bp:
	cH = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, E, t, cD)
	a = m.M
	if cH == 0 {
		d = y
		goto a
	}
	h = cH
	goto ai
q:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		d = y
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		d = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = y
	goto a
bq:
	g7 = m.G4
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetObject(m, g8, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto q
br:
	aB = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, F, t, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	if aB == 0 {
		goto q
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	G = aB
	cN = gS
	goto bt
bu:
	aC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cO {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cO + 1
b6:
	cP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cP {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cP + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto aI
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	al = aC
	R = bb
	cS = b
	cT = 1
	goto bv
by:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = c3 + 1
b8:
	be = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c4 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c4 + 1
b9:
	gW = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	aD = H
	j = be
	k = gW
	goto bz
bB:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto aJ
	}
	gZ = m.G17
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, c8, g0)
	a = m.M
	if g1 != 0 {
		goto ca
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c9
	U = c9
	goto k
aJ:
	bg = Fn4865(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	da = 0
	if bg == da {
		U = da
		goto k
	}
	I = bg
	goto bD
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bE:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto aK
	}
	g4 = m.G17
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, dd, g5)
	a = m.M
	if g6 != 0 {
		goto cb
	}
	U = I
	goto k
aK:
	de = Fn4865(m, bh)
	a = m.M
	if de != 0 {
		S = de
		goto al
	}
	U = I
	goto k
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
bF:
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		goto aL
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	if dp != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
cc:
	dr = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[64])))
	bi = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[67])))
	he = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hd, bi, he)
	a = m.M
	if aq == 0 {
		goto cd
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ds {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ds + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	J = aq
cf:
	dv = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[64])))
	bk = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[73])))
	hj = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hi, bk, hj)
	a = m.M
	if ar == 0 {
		goto cg
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dw {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dw + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	as = ar
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	l = m.Env.PyObject_VectorcallMethod(m, ho, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto aM
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	dA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dA {
		goto aN
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dB
	if dB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dC {
		goto aO
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dD
	if dD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aO:
	dE = 905
	if l == 0 {
		B = dE
		goto c
	}
	hp = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[74])))
	hq = m.G23
	if l == dF {
		K = hq
		goto F
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hr = m.G25
	if dG != hr {
		goto cj
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	ht = m.G24
	hu = m.G23
	if hs&1 != 0 {
		goto ck
	}
	dH = ht
cl:
	K = dH
F:
	dK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dK {
		goto aP
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dL
	if dL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aP:
	dM = *(*int32)(unsafe.Add(a, uint32(am)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aD
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm
	if aE == bm {
		goto G
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		goto G
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dO
	if dO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	if j == 0 {
		goto H
	}
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dP {
		goto H
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	if dQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if k == 0 {
		goto I
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dR {
		goto I
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dS
	if dS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	hy = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[78])))
	hz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hz)+64))
	if dU != 0 {
		goto cm
	}
	hA = m.Env.PyObject_Call(m, h, dT, int32(0))
	a = m.M
	T = hA
aQ:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dZ {
		goto aR
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d0
	if d0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	if T != 0 {
		goto cn
	}
	d = c
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if ec <= 1073741823 {
		goto co
	}
	z = 905
	A = at
	goto h
aS:
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	at = eb
	goto J
cd:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto aT
	}
	hf = m.G17
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_GivenExceptionMatches(m, dt, hg)
	a = m.M
	if hh != 0 {
		goto cp
	}
	ea = b + 24
	eb = 0
	goto aS
aT:
	bj = Fn4865(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj
	du = 0
	if bj == du {
		at = du
		goto J
	}
	J = bj
	goto cf
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cg:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto aU
	}
	hk = m.G17
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, dx, hl)
	a = m.M
	if hm != 0 {
		goto cq
	}
	ea = b + 28
	eb = J
	goto aS
aU:
	bl = Fn4865(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bl
	if bl != 0 {
		as = bl
		goto ci
	}
	at = J
	goto J
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
cm:
	hB = m.G1
	hC = m.Env.Py_EnterRecursiveCall(m, hB+10679)
	a = m.M
	if hC != 0 {
		goto aV
	}
	dY = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, h, dT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dY != 0 {
		T = dY
		goto aQ
	}
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD != 0 {
		goto aV
	}
	hE = m.G1
	hF = m.G16
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	m.Env.PyErr_SetString(m, hG, hE+42561)
	a = m.M
aV:
	T = 0
	goto aQ
cr:
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		B = dE
		goto c
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	dX = 905
	if dW == 0 {
		en = dX
		eo = l
		goto aG
	}
	B = dX
	goto c
cj:
	hv = m.G22
	if dG != hv {
		goto cs
	}
	im = *(*float64)(unsafe.Add(a, uint32(l)+8))
	hw = m.G24
	hx = m.G23
	if base.F64_eq(im, float64(0)) != 0 {
		goto ct
	}
	dI = hw
cu:
	K = dI
	goto F
ck:
	dH = hu
	goto cl
cs:
	dJ = m.Env.PyObject_RichCompare(m, l, dF, int32(2))
	a = m.M
	if dJ == 0 {
		goto cr
	}
	K = dJ
	goto F
ct:
	dI = hx
	goto cu
cn:
	d1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d1 {
		goto aW
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d2
	if d2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aW:
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = w
	if aF == 0 {
		goto K
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d4 {
		goto K
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d5
	if d5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	if f == 0 {
		goto L
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto L
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if g == 0 {
		u = K
		v = c
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		u = K
		v = c
		goto d
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d9
	if d9 != 0 {
		u = K
		v = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = K
	v = c
	goto d
co:
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ed
	ee = 905
	if ed == 0 {
		ei = ee
		ej = at
		goto aH
	}
	z = ee
	A = at
	goto h
b5:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	eh = 902
	if eg != 0 {
		z = eh
		A = U
		goto h
	}
	ei = eh
	ej = U
	goto aH
bK:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if e2 <= 1073741823 {
		goto cv
	}
	d = c
	goto a
bJ:
	if V == 0 {
		goto M
	}
	eD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eD {
		goto M
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eE
	if eE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eF
	if W == eF {
		goto N
	}
	eG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eG {
		goto N
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eH
	if eH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eI
	if X == eI {
		goto O
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eJ {
		goto O
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eK
	if eK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	eL = *(*int32)(unsafe.Add(a, uint32(am)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aD
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eM
	if aH == eM {
		goto P
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eN {
		goto P
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eO
	if eO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	if j == 0 {
		goto Q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eP {
		goto Q
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eQ
	if eQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	if k == 0 {
		goto R
	}
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eR {
		goto R
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eS
	if eS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if f == 0 {
		goto S
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eT {
		goto S
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eU
	if eU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	if w == 0 {
		goto T
	}
	eV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eV {
		goto T
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eW
	if eW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	if g == 0 {
		goto U
	}
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eX {
		goto U
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eY
	if eY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	eZ = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < e0 {
		u = eZ
		v = c
		goto d
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = e0 + 1
	u = e1
	v = c
	goto d
bG:
	hJ = m.G1
	hK = m.Env.Py_EnterRecursiveCall(m, hJ+10679)
	a = m.M
	if hK != 0 {
		goto aX
	}
	er = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, h, Y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if er != 0 {
		n = er
		goto ap
	}
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL != 0 {
		goto aX
	}
	hM = m.G1
	hN = m.G16
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	m.Env.PyErr_SetString(m, hO, hM+42561)
	a = m.M
aX:
	n = 0
	goto ap
bH:
	hT = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bn = hT
	goto bI
cv:
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e3
	if e3 != 0 {
		d = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = c
	goto a
bL:
	Z = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	fb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fb {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fb + 1
cw:
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	if aa == 0 {
		q = 0
		e = Z
		goto w
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fc {
		q = aa
		e = Z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fc + 1
	q = aa
	e = Z
	goto w
bM:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto cx
	}
	hX = m.G17
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, ff, hY)
	a = m.M
	if hZ == 0 {
		goto cy
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	fg = Fn4865(m, bq)
	a = m.M
	if fg != 0 {
		i = fg
		goto au
	}
cy:
	fO = q
	fP = 906
	goto bR
y:
	ic = m.Env.PyErr_GivenExceptionMatches(m, e, i)
	a = m.M
	aM = ic
	goto x
av:
	if fh&67108864 == 0 {
		goto y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= bv {
		goto cz
	}
	bB = 0
aY:
	aM = bB
	goto x
g:
	fn = av
	goto bP
bN:
	bu = e
cA:
	if bu == 0 {
		goto cB
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if fm != i {
		bu = fm
		goto cA
	}
	av = fi
	goto g
bO:
	bs = br + 16
	bt = fj + -1
cC:
	fk = *(*int32)(unsafe.Add(a, uint32(bs)))
	fl = base.B2i32(fk == i)
	if fk == i {
		av = fl
		goto g
	}
	if bt != 0 {
		bs = bs + 4
		bt = bt + -1
		goto cC
	}
	av = fl
	goto g
cB:
	h5 = m.G20
	av = base.B2i32(i == h5)
	goto g
cz:
	bw = i + 16
	fo = bv
cD:
	h6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if e == h6 {
		goto cE
	}
	fp = fo + -1
	if fp != 0 {
		bw = bw + 4
		fo = fp
		goto cD
	}
	bx = 0
cF:
	ab = *(*int32)(unsafe.Add(a, uint32(i+16+bx<<2)))
	h7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+84))
	if -1 < h8 {
		goto i
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if h9&64 == 0 {
		goto i
	}
	aL = 1
	if e == ab {
		aw = aL
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if by == 0 {
		goto cG
	}
	fq = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if fq < 1 {
		goto i
	}
	bz = by + 16
	fr = fq
cH:
	ia = *(*int32)(unsafe.Add(a, uint32(bz)))
	if ia == ab {
		aw = aL
		goto j
	}
	fs = fr + -1
	if fs == 0 {
		goto i
	}
	bz = bz + 4
	fr = fs
	goto cH
cE:
	bB = 1
	goto aY
j:
	bB = aw
	goto aY
cI:
	aw = 0
	goto j
i:
	fu = bx + 1
	if fu != bv {
		bx = fu
		goto cF
	}
	goto cI
cG:
	bA = e
cJ:
	if bA == 0 {
		goto cK
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if ft != ab {
		bA = ft
		goto cJ
	}
	aw = aL
	goto j
cK:
	ib = m.G20
	if ab == ib {
		aw = aL
		goto j
	}
	goto i
bQ:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+88))
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = fD
	if aP == fD {
		goto V
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fE {
		goto V
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fF
	if fF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
V:
	ig = m.G24
	fG = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < fG {
		goto cL
	}
	ih = m.G24
	*(*int32)(unsafe.Add(a, uint32(ih))) = fG + 1
cL:
	fH = *(*int32)(unsafe.Add(a, uint32(p)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = w
	if aQ == 0 {
		goto W
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fI {
		goto W
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fJ
	if fJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fK {
		goto X
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fL
	if fL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	ii = m.G24
	if g == 0 {
		aR = ii
		goto Y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	ij = m.G24
	if 1073741823 < fM {
		aR = ij
		goto Y
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	ik = m.G24
	if fN != 0 {
		aR = ik
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	il = m.G24
	aR = il
Y:
	bF = aR
	bG = L
	goto a8
}
func Fn8603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, fJ, b, b1, aG, b2, bd, b3, be, b4, bf, b5, fK, fL, bg, b6 int32
	var bh, b7, bi, b8, aH, fM, fN, fO, fP, fQ, b9, ca, bj, bk, fR, bl int32
	var bm, W, X, fS, fT, fU, fV, cb, x, cc, Y, cd, fW, fX, ce, e int32
	var cf, cg, bn, ch, ci, fY, fZ, f0, f1, cj, ck, f2, bo, cl, cm, cn int32
	var aI, f3, f4, h, co, cp, f5, cq, bp, f6, f7, f8, f9, ai, bq, cr int32
	var cs, ga, ct, gb, gc, gd, ge, gf, cu, gg, cv, gh, aj, cw, gi, cx int32
	var cy, B, gj, br, L, gk, cz, bs, cA, bt, cB, gl, C, i, j, cC int32
	var gm, bu, gn, ak, cD, cE, gp, gq, gr, cF, o, cG, gs, gt, cH, gu int32
	var gv, gw, Z, gx, gy, bv, bw, cI, cJ, cK, cL, aa, cM, al, cN, c int32
	var cO, cP, cQ, cR, cS, cT, ab, cU, gz, bx, gA, am, cV, cW, gB, gC int32
	var gD, cX, cY, cZ, aJ, c0, p, c1, gE, gF, c2, gG, gH, gI, ac, gJ int32
	var gK, by, bz, c3, c4, c5, c6, c7, an, ad, c8, d, c9, da, db, dc int32
	var dd, de, gL, gM, ao, gN, df, gO, gP, bA, gQ, dg, y, gR, gS, gT int32
	var gU, gV, aK, dh, di, gW, dj, gX, ap, bB, dk, bC, dl, dm, dn, do int32
	var aq, dp, bD, bE, bF, gY, gZ, bG, dq, g0, bH, g1, dr, z, g2, g3 int32
	var g4, g5, g6, aL, ds, dt, g7, g8, g9, du, ha, hb, dv, hc, hd, he int32
	var hf, hg, dw, hh, hi, hj, hk, A, hl, hm, hn, ho, hp, aM, dx, dy int32
	var bI, bJ, D, dz, dA, dB, dC, dD, dE, hq, hr, ar, dF, aN, N, hs int32
	var dG, ht, dH, aO, dI, dJ, dK, dL, hu, dM, hv, dN, hw, hx, dO, dP int32
	var dQ, dR, dS, dT, dU, f, g, k, as, hy, O, E, hz, dV, hA, hB int32
	var hC, hD, hE, bK, dW, bL, dX, hF, dY, bM, dZ, hG, hH, bN, hI, aP int32
	var d0, aQ, d1, d2, d3, aR, d4, d5, d6, d7, d8, d9, ea, aS, eb, ec int32
	var ed, ee, ef, eg, eh, ei, F, G, ej, ek, el, at, em, en, eo, ep int32
	var eq, er, hJ, hK, es, hL, hM, hN, P, et, n, eu, ev, ew, hO, hP int32
	var q, ex, ey, bO, ez, hQ, hR, eA, eB, eC, aT, hS, eD, hT, bP, aU int32
	var aV, aW, eE, aX, l, au, H, Q, hU, hV, eF, hW, bQ, eG, bR, eH int32
	var bS, eI, bT, eJ, eK, hX, hY, hZ, eL, eM, eN, eO, eP, eQ, h0, h1 int32
	var av, eR, eS, r, eT, eU, eV, eW, eX, h2, h3, s, eY, eZ, e0, e1 int32
	var h4, h5, R, e2, bU, e3, e4, e5, h6, bV, h7, bW, e6, e7, aY, ae int32
	var af, e8, e9, aw, ax, S, T, U, fa, t, u, v, fb, fc, fd, fe int32
	var bX, ff, aZ, a0, a1, a2, bY, a3, ay, az, fg, fh, fi, fj, fk, fl int32
	var fm, fn, bZ, a4, a5, fo, fp, fq, fr, fs, ft, I, J, K, aA, aB int32
	var aC, fu, fv, w, V, a6, fw, fx, a7, fy, fz, a8, fA, fB, aD, a9 int32
	var h8, h9, ia, ba, fC, fD, bb, fE, fF, bc, fG, fH, fI, aE, aF int32
	var ib, ic int64
	var id, ie, ag, ah float64
	_, _ = fO, ia
	b0 = 0
	fJ = m.G0
	b = fJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b1 = m.G1
	ib = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ic
	if l3 == b0 {
		goto Z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto m
	}
	if aG == 0 {
		goto Z
	}
	b2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aN
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 66176
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH + 21592
	fM = m.G15
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, aH+102398, b)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bb == 0 {
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fE {
		goto x
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fF
	if fF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
x:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc == 0 {
		goto y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fG {
		goto y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fH
	if fH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
y:
	fI = m.G1
	Fn8462(m, fI+66142, 211, fI+1802)
	a = m.M
	aE = b
	aF = 0
o:
	m.G0 = aE + 96
	return aF
m:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ba == 0 {
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fC {
		goto n
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fD
	if fD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9 + 66176
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9 + 21592
	h8 = m.G15
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, a9+102398, b+32)
	a = m.M
	goto m
aQ:
	aD = X + 2
	goto k
aR:
	aD = X + 3
	goto k
aS:
	aD = l2 + bk
	goto k
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cc + 1
aT:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cd = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	ce = 0
	e = m.Env.PyObject_VectorcallMethod(m, fX, b+64, int32(-2147483646), ce)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto ac
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	if e != 0 {
		goto aU
	}
	S = ce
	T = 0
	U = 216
f:
	fa = m.G1
	Fn8462(m, fa+66142, U, fa+1802)
	a = m.M
	t = S
	u = 0
	v = T
g:
	if v == 0 {
		goto z
	}
	fb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fb {
		goto z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fc
	if fc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if t == 0 {
		I = e
		J = b
		K = u
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fd {
		I = e
		J = b
		K = u
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fe
	if fe != 0 {
		I = e
		J = b
		K = u
		goto h
	}
	fq = t
	fr = e
	fs = b
	ft = u
aV:
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	I = fr
	J = fs
	K = ft
h:
	if I == 0 {
		w = J
		V = K
		goto A
	}
	aA = I
	aB = J
	aC = K
ad:
	fu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fu {
		w = aB
		V = aC
		goto A
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fv
	if fv != 0 {
		w = aB
		V = aC
		goto A
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	w = aB
	V = aC
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+80))
	if a6 == 0 {
		goto B
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fw {
		goto B
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fx
	if fx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if a7 == 0 {
		goto C
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fy {
		goto C
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fz
	if fz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if a8 == 0 {
		aE = w
		aF = V
		goto o
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fA {
		aE = w
		aF = V
		goto o
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fB
	if fB != 0 {
		aE = w
		aF = V
		goto o
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aE = w
	aF = V
	goto o
ae:
	b9 = 3
	ca = l2 & b9
	if ca == b9 {
		bm = l2
		goto aW
	}
	bj = b + 80 + l2<<2
	bk = 0
aX:
	fR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fR == 0 {
		goto aS
	}
	bl = bk + 1
	if ca^bl != 3 {
		bj = bj + 4
		bk = bl
		goto aX
	}
	bm = l2 + bl
aW:
	if uint32(l2) < 3 {
		goto p
	}
	W = b + 80 + bm<<2
	X = bm
aY:
	fS = *(*int32)(unsafe.Add(a, uint32(W)))
	if fS == 0 {
		aD = X
		goto k
	}
	fT = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if fT != 0 {
		goto aZ
	}
	aD = X + 1
	goto k
aN:
	fP = m.G1
	fQ = Fn8569(m, l3, b2, b+64, b+80, l2, aG, fP+66176)
	a = m.M
	if fQ < 0 {
		goto m
	}
	goto ae
Z:
	if l2 != 3 {
		goto aP
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b6 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b6 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b7 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b8 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	goto p
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b5 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b5 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	fK = m.G1
	fL = Fn8569(m, l3, b2, b+64, b+80, l2, aG, fK+66176)
	a = m.M
	if fL < 0 {
		goto m
	}
	if 2 < uint32(l2) {
		goto p
	}
	goto ae
ab:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b4 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b4 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	goto aa
aO:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b3 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b3 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	goto ab
aZ:
	fU = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if fU == 0 {
		goto aQ
	}
	fV = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if fV == 0 {
		goto aR
	}
	cb = X + 4
	if cb != 3 {
		W = W + 16
		X = cb
		goto aY
	}
	goto p
af:
	fo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fo {
		I = e
		J = b
		K = a5
		goto h
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fp
	if fp != 0 {
		I = e
		J = b
		K = a5
		goto h
	}
	fq = a4
	fr = e
	fs = b
	ft = a5
	goto aV
ag:
	fh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fh {
		goto ah
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fi
	if fi != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ah:
	if ay == 0 {
		goto D
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fj {
		goto D
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fk
	if fk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	if az == 0 {
		goto E
	}
	fl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fl {
		goto E
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fm
	if fm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	fn = m.G1
	Fn8462(m, fn+66142, fg, fn+1802)
	a = m.M
	bZ = 0
	if bY == bZ {
		I = e
		J = b
		K = bZ
		goto h
	}
	a4 = bY
	a5 = bZ
	goto af
q:
	bY = aZ
	a3 = a0
	ay = a1
	az = 0
	fg = a2
	goto ag
ai:
	aZ = P
	a0 = n
	a1 = ff
	a2 = bO
	goto q
F:
	a4 = P
	a5 = bX
	goto af
aU:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		ci = bn
		goto a6
	}
	ch = bn + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	ci = ch
a6:
	fY = m.G23
	if e == fY {
		goto aj
	}
	fZ = m.G24
	if e == fZ {
		goto aj
	}
	f0 = m.G5
	if e != f0 {
		goto a7
	}
aj:
	f1 = m.G23
	bo = ci
	cl = base.B2i32(e != f1)
a8:
	if 1073741823 < bo {
		goto ak
	}
	cm = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	if cl != 0 {
		goto a9
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cn + 1
ba:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	h = m.Env.PyObject_VectorcallMethod(m, f4, b+64, int32(-2147483647), aI)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < co {
		goto al
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	if cp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	if h != 0 {
		goto bb
	}
	S = aI
	T = 0
	U = 217
	goto f
a7:
	cj = 0
	ck = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if !(cj <= ck) {
		aZ = cj
		a0 = e
		a1 = 0
		a2 = 216
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = f2
	cl = base.B2i32(ck == 0)
	goto a8
l:
	em = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < em {
		goto am
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = en
	if en != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	if at == 0 {
		goto bc
	}
	eo = m.G23
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ep {
		aA = e
		aB = b
		aC = eo
		goto ad
	}
	eq = m.G23
	*(*int32)(unsafe.Add(a, uint32(eq))) = ep + 1
	aA = e
	aB = b
	aC = eq
	goto ad
an:
	at = 1
	goto l
a9:
	cy = b + 68
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(B)+92))
	br = gj
bd:
	L = *(*int32)(unsafe.Add(a, uint32(br)))
	if L == 0 {
		goto be
	}
	gk = m.G5
	if L != gk {
		goto bf
	}
be:
	cz = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if cz != 0 {
		br = cz
		goto bd
	}
	bs = 0
	C = bs
	i = bs
	j = bs
bg:
	cC = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[84])))
	bu = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[85])))
	gn = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bu, gn)
	a = m.M
	if ak == 0 {
		goto bh
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		o = ak
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cD + 1
	o = ak
ao:
	cG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gs = m.G9
	gt = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[86])))
	if cG == gs {
		goto bi
	}
	gu = m.G33
	if cG != gu {
		goto bj
	}
bi:
	gv = Fn8584(m, x, cH)
	a = m.M
	Z = gv
bk:
	if Z == 0 {
		goto bl
	}
	gx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gy = m.G28
	if gx == gy {
		goto bm
	}
	aa = 0
	cM = cy
	al = o
	cN = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	c = Fn8468(m, al, cM, cN)
	a = m.M
	if aa == 0 {
		goto G
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cO {
		goto G
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cP
	if cP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cQ {
		goto ap
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cR
	if cR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ap:
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto aq
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aq:
	ab = 0
	if c == ab {
		dU = ab
		goto ar
	}
	cU = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[84])))
	bx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[85])))
	gA = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bx, gA)
	a = m.M
	if am == 0 {
		goto bo
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cV {
		p = am
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cV + 1
	p = am
as:
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gE = m.G9
	gF = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[87])))
	if c1 == gE {
		goto bp
	}
	gG = m.G33
	if c1 != gG {
		goto bq
	}
bp:
	gH = Fn8584(m, Y, c2)
	a = m.M
	ac = gH
br:
	if ac == 0 {
		goto bs
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gK = m.G28
	if gJ == gK {
		goto bt
	}
	c7 = -2147483647
	an = p
	ad = 0
	c8 = cy
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	d = Fn8468(m, an, c8, c7)
	a = m.M
	if ad == 0 {
		goto H
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c9 {
		goto H
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = da
	if da != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
H:
	db = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < db {
		goto at
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dc
	if dc != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
at:
	dd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dd {
		goto au
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = de
	if de != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
au:
	if d != 0 {
		goto bv
	}
	f = 0
	g = c
	k = 225
b:
	as = *(*int32)(unsafe.Add(a, uint32(B)+88))
	hy = m.G31
	if as == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(as)+4))
	E = *(*int32)(unsafe.Add(a, uint32(hy)))
	if O != E {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = 0
	aQ = as
bx:
	d1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
I:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = C
	if aR == 0 {
		goto J
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d4 {
		goto J
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d5
	if d5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
J:
	if i == 0 {
		goto K
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto K
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if j == 0 {
		F = f
		G = g
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d8 {
		F = f
		G = g
		goto i
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d9
	if d9 == 0 {
		eh = f
		ei = g
		goto av
	}
	F = f
	G = g
i:
	ej = m.G24
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ek {
		t = F
		u = ej
		v = G
		goto g
	}
	el = m.G24
	*(*int32)(unsafe.Add(a, uint32(el))) = ek + 1
	t = F
	u = el
	v = G
	goto g
bb:
	f5 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[88])))
	if h == cq {
		goto an
	}
	bp = 0
	f6 = m.G5
	if h == f6 {
		at = bp
		goto l
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f8 = m.G11
	if f7 != f8 {
		goto by
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if f9 != 1 {
		at = bp
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bq = ai & 32
	cr = int32(uint32(ai)>>2) & 7
	if cr == 1 {
		goto bz
	}
	if cr != 2 {
		goto bA
	}
	if bq == 0 {
		goto bB
	}
	if ai&64 != 0 {
		goto bC
	}
	cs = 28
bD:
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(h+cs))))
	aj = ga
s:
	if aj == 42 {
		goto an
	}
	at = bp
	goto l
by:
	cw = 0
	gi = m.Env.PyObject_RichCompare(m, h, cq, int32(2))
	a = m.M
	cx = Fn8590(m, gi)
	a = m.M
	if cw <= cx {
		at = cx
		goto l
	}
	aZ = 0
	a0 = h
	a1 = cw
	a2 = 217
	goto q
bA:
	if bq == 0 {
		goto bE
	}
	if ai&64 != 0 {
		goto bF
	}
	cu = 28
bG:
	cv = h + cu
bH:
	gh = *(*int32)(unsafe.Add(a, uint32(cv)))
	aj = gh
	goto s
bB:
	ge = *(*int32)(unsafe.Add(a, uint32(h)+28))
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(ge))))
	aj = gf
	goto s
bz:
	if bq == 0 {
		goto bI
	}
	if ai&64 != 0 {
		goto bJ
	}
	ct = 28
bK:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(h+ct))))
	aj = gb
	goto s
bC:
	cs = 20
	goto bD
bI:
	gc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	aj = gd
	goto s
bJ:
	ct = 20
	goto bK
bE:
	gg = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cv = gg
	goto bH
bF:
	cu = 20
	goto bG
bf:
	cA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cA + 1
bL:
	bt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cB {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cB + 1
bM:
	gl = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	C = L
	i = bt
	j = gl
	goto bg
av:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	F = eh
	G = ei
	goto i
ar:
	f = dU
	g = 0
	k = 224
	goto b
L:
	dU = 0
	goto ar
bh:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bN
	}
	gp = m.G17
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cE, gq)
	a = m.M
	if gr == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	cF = Fn8465(m, bu)
	a = m.M
	if cF == 0 {
		goto L
	}
	o = cF
	goto ao
bj:
	gw = m.Env.PyObject_GetItem(m, x, cH)
	a = m.M
	Z = gw
	goto bk
c:
	if i == 0 {
		goto M
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if C == 0 {
		goto N
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dR
	if dR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if j == 0 {
		F = d
		G = c
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dS {
		F = d
		G = c
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dT
	if dT != 0 {
		F = d
		G = c
		goto i
	}
	eh = d
	ei = c
	goto av
a:
	hs = m.G23
	dG = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < dG {
		goto bO
	}
	ht = m.G23
	*(*int32)(unsafe.Add(a, uint32(ht))) = dG + 1
bO:
	dH = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = C
	if aO == 0 {
		goto O
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dI {
		goto O
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dJ
	if dJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	if i == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	hu = m.G23
	if j == 0 {
		t = d
		u = hu
		v = c
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(j)))
	hv = m.G23
	if 1073741823 < dM {
		t = d
		u = hv
		v = c
		goto g
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dN
	hw = m.G23
	if dN != 0 {
		t = d
		u = hw
		v = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	hx = m.G23
	t = d
	u = hx
	v = c
	goto g
d:
	if N == 0 {
		goto c
	}
	goto a
t:
	N = int32(uint32(aN^-1) >> 31)
	goto d
Q:
	if ar == 0 {
		goto a
	}
	if ap&2 != 0 {
		goto bP
	}
	dF = ar
bQ:
	aN = dF
	goto t
bR:
	hq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = hq - hr
	goto Q
aw:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	f = 0
	g = dC
	k = dE
	goto b
bl:
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cY {
		goto L
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cZ
	aJ = 0
	c0 = 224
	if cZ == aJ {
		dC = aJ
		dD = o
		dE = c0
		goto aw
	}
	f = aJ
	g = aJ
	k = c0
	goto b
bm:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cI {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cI + 1
bS:
	cJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cJ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cJ + 1
bT:
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cK {
		goto ax
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cL
	if cL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	aa = bw
	cM = b + 64
	al = bv
	cN = 2
	goto bn
bo:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto ay
	}
	gB = m.G17
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, cW, gC)
	a = m.M
	if gD != 0 {
		goto bU
	}
	f = ab
	g = c
	k = 225
	goto b
ay:
	cX = Fn8465(m, bx)
	a = m.M
	if cX != 0 {
		p = cX
		goto as
	}
	f = ab
	g = c
	k = 225
	goto b
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bq:
	gI = m.Env.PyObject_GetItem(m, Y, c2)
	a = m.M
	ac = gI
	goto br
bs:
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	if dz <= 1073741823 {
		goto bV
	}
	f = ab
	g = c
	k = 225
	goto b
bt:
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < c3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = c3 + 1
bW:
	c4 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < c4 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = c4 + 1
bX:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto az
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	c7 = 2
	an = by
	ad = bz
	c8 = b + 64
	goto bu
bv:
	gL = m.G5
	if c == gL {
		goto c
	}
	gM = m.G5
	if d == gM {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = m.G22
	if ao != gN {
		goto bY
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gO = m.G22
	if df != gO {
		goto bZ
	}
	id = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ie = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(id, ie) == 0 {
		goto c
	}
	goto a
aA:
	N = int32(uint32(du^-1) >> 31)
	goto d
e:
	if 0 <= D {
		N = D
		goto d
	}
	f = d
	g = c
	k = 226
	goto b
R:
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	D = bJ
	goto e
j:
	A = m.Env.PyObject_RichCompare(m, c, d, int32(5))
	a = m.M
	if A != 0 {
		goto b0
	}
	f = d
	g = c
	k = 226
	goto b
bY:
	gW = m.G25
	if ao != gW {
		goto b1
	}
	if c == d {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = m.G25
	if dj != gX {
		goto b2
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap != bB {
		goto b3
	}
	aq = int32(uint32(ap) >> 3)
b4:
	if aq == 0 {
		goto a
	}
	if aq == 1 {
		goto bR
	}
	dp = aq<<2 + 8
	bD = aq
	bE = c + dp
	bF = d + dp
b5:
	gY = *(*int32)(unsafe.Add(a, uint32(bE)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = gY - gZ
	if uint32(bD) < 2 {
		ar = bG
		goto Q
	}
	dq = -4
	if bG == 0 {
		bD = bD + -1
		bE = bE + dq
		bF = bF + dq
		goto b5
	}
	ar = bG
	goto Q
bZ:
	gP = m.G25
	if df != gP {
		goto j
	}
	ag = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bA) {
		goto b6
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ge(ag, base.F64_convert_i32_s(gQ*(1-bA&3))) == 0 {
		goto c
	}
	goto a
b6:
	if uint64(base.I64_reinterpret_f64(ag)<<1) < 18437736874454810624 {
		goto b7
	}
	if base.F64_ge(ag, float64(0)) == 0 {
		goto c
	}
	goto a
b7:
	dg = bA & 3
	if base.F64_ge(ag, float64(0)) == 0 {
		goto b8
	}
	if 1 < uint32(dg) {
		goto a
	}
	if base.F64_lt(ag, float64(1.073741824e+09)) != 0 {
		goto c
	}
b9:
	y = m.Env.PyObject_RichCompare(m, c, d, int32(5))
	a = m.M
	if y != 0 {
		goto ca
	}
	f = d
	g = c
	k = 226
	goto b
b8:
	if dg == 0 {
		goto c
	}
	if base.F64_gt(ag, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto b9
ca:
	gR = m.G23
	if y == gR {
		goto aB
	}
	gS = m.G24
	if y == gS {
		goto aB
	}
	gT = m.G5
	if y != gT {
		goto cb
	}
aB:
	gU = m.G23
	aK = base.B2i32(y == gU)
cc:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		D = aK
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di == 0 {
		bI = y
		bJ = aK
		goto R
	}
	D = aK
	goto e
cb:
	gV = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	aK = gV
	goto cc
b1:
	g7 = m.G11
	if ao != g7 {
		goto cd
	}
	if c == d {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g9 = m.G11
	if g8 != g9 {
		goto j
	}
	du = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if du != -1 {
		goto aA
	}
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto aA
	}
	f = d
	g = c
	k = 226
	goto b
b2:
	g0 = m.G22
	if dj != g0 {
		goto j
	}
	ah = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bH) {
		goto ce
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(ah, base.F64_convert_i32_s(g1*(1-bH&3))) != 0 {
		goto a
	}
	goto c
b3:
	dk = 3
	bC = ap & dk
	dl = bB & dk
	if !(uint32(bC) <= uint32(dl)) {
		aN = -1
		goto t
	}
	if !(uint32(dl) <= uint32(bC)) {
		aN = 1
		goto t
	}
	dm = 3
	dn = int32(uint32(ap) >> (uint(dm) % 32))
	do = (dn - int32(uint32(bB)>>(uint(dm)%32))) * (1 - bC)
	if do != 0 {
		aN = do
		goto t
	}
	aq = dn
	goto b4
ce:
	if uint64(base.I64_reinterpret_f64(ah)<<1) < 18437736874454810624 {
		goto cf
	}
	if base.F64_le(ah, float64(0)) == 0 {
		goto c
	}
	goto a
cf:
	dr = bH & 3
	if base.F64_ge(ah, float64(0)) == 0 {
		goto cg
	}
	if 1 < uint32(dr) {
		goto c
	}
	if base.F64_lt(ah, float64(1.073741824e+09)) != 0 {
		goto a
	}
ch:
	z = m.Env.PyObject_RichCompare(m, c, d, int32(5))
	a = m.M
	if z != 0 {
		goto ci
	}
	f = d
	g = c
	k = 226
	goto b
cg:
	if dr == 0 {
		goto a
	}
	if base.F64_gt(ah, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto ch
ci:
	g2 = m.G23
	if z == g2 {
		goto aC
	}
	g3 = m.G24
	if z == g3 {
		goto aC
	}
	g4 = m.G5
	if z != g4 {
		goto cj
	}
aC:
	g5 = m.G23
	aL = base.B2i32(z == g5)
ck:
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		D = aL
		goto e
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt == 0 {
		bI = z
		bJ = aL
		goto R
	}
	D = aL
	goto e
cj:
	g6 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	aL = g6
	goto ck
cd:
	hb = m.G10
	if ao != hb {
		goto cl
	}
	if c == d {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hc = m.G10
	if dv != hc {
		goto cm
	}
	hd = Fn8604(m, c, d)
	a = m.M
	N = hd
	goto d
cl:
	hg = m.G26
	if ao != hg {
		goto j
	}
	if c == d {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hh = m.G26
	if dw != hh {
		goto cn
	}
	hi = Fn8606(m, c, d)
	a = m.M
	N = hi
	goto d
cm:
	he = m.G26
	if dv != he {
		goto j
	}
	hf = Fn8605(m, c, d)
	a = m.M
	N = hf
	goto d
cn:
	hj = m.G10
	if dw != hj {
		goto j
	}
	hk = Fn8607(m, c, d)
	a = m.M
	N = hk
	goto d
b0:
	hl = m.G23
	if A == hl {
		goto aD
	}
	hm = m.G24
	if A == hm {
		goto aD
	}
	hn = m.G5
	if A != hn {
		goto co
	}
aD:
	ho = m.G23
	aM = base.B2i32(A == ho)
cp:
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dx {
		D = aM
		goto e
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dy
	if dy != 0 {
		D = aM
		goto e
	}
	bI = A
	bJ = aM
	goto R
co:
	hp = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	aM = hp
	goto cp
bV:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dA
	dB = 225
	if dA != 0 {
		f = ab
		g = c
		k = dB
		goto b
	}
	dC = c
	dD = p
	dE = dB
	goto aw
bP:
	dF = 0 - ar
	goto bQ
r:
	ea = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = C
	if aS == 0 {
		goto S
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eb {
		goto S
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ec
	if ec != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
S:
	if i == 0 {
		goto T
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto T
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	if j == 0 {
		S = f
		T = g
		U = k
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ef {
		S = f
		T = g
		U = k
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eg
	if eg != 0 {
		S = f
		T = g
		U = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	S = f
	T = g
	U = k
	goto f
bw:
	hz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hz)+84))
	if dV&67108864 == 0 {
		goto cq
	}
	hA = Fn8594(m, O, E)
	a = m.M
	bN = hA
aE:
	if bN == 0 {
		goto r
	}
	hI = *(*int32)(unsafe.Add(a, uint32(B)+88))
	aP = hI
aF:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = d0
	if aP == d0 {
		goto I
	}
	aQ = aP
	goto bx
cq:
	hB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+84))
	if -1 < hC {
		goto u
	}
	if -1 < dV {
		goto u
	}
	hD = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if hD&1073741824 == 0 {
		goto u
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if hE&64 == 0 {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)+172))
	if bK == 0 {
		goto cr
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if dW < 1 {
		goto r
	}
	bL = bK + 16
	dX = dW
cs:
	hF = *(*int32)(unsafe.Add(a, uint32(bL)))
	if hF == E {
		aP = as
		goto aF
	}
	dY = dX + -1
	if dY == 0 {
		goto r
	}
	bL = bL + 4
	dX = dY
	goto cs
u:
	hH = m.Env.PyErr_GivenExceptionMatches(m, O, E)
	a = m.M
	bN = hH
	goto aE
cr:
	bM = O
ct:
	if bM == 0 {
		goto cu
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bM)+128))
	if dZ != E {
		bM = dZ
		goto ct
	}
	aP = as
	goto aF
cu:
	hG = m.G20
	bN = base.B2i32(E == hG)
	goto aE
bc:
	er = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hJ = m.G9
	hK = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[89])))
	if er == hJ {
		goto cv
	}
	hL = m.G33
	if er != hL {
		goto cw
	}
cv:
	hM = Fn8584(m, Y, es)
	a = m.M
	P = hM
cx:
	if P != 0 {
		goto cy
	}
	S = aI
	T = 0
	U = 220
	goto f
cw:
	hN = m.Env.PyObject_GetItem(m, Y, es)
	a = m.M
	P = hN
	goto cx
cy:
	et = 0
	n = m.Env.PyList_New(m, et)
	a = m.M
	if n == 0 {
		eu = m.G1
		Fn8462(m, eu+66142, 221, eu+1802)
		a = m.M
		bX = et
		goto F
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ev {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ev + 1
cz:
	ew = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	q = m.Env.PyObject_VectorcallMethod(m, hP, b+64, int32(-2147483646), int32(0))
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		goto aG
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ey
	if ey != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	bO = 221
	if q == 0 {
		aZ = P
		a0 = n
		a1 = 0
		a2 = bO
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hQ = m.G12
	if ez == hQ {
		goto cA
	}
	hR = m.G29
	if ez != hR {
		goto cB
	}
cA:
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	if eA <= 1073741823 {
		goto cC
	}
	aX = 0
	l = q
	au = 0
U:
	H = 0
	Q = aX
cD:
	if au != 0 {
		goto cE
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hV = m.G12
	eF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hU != hV {
		goto cF
	}
	if eF <= Q {
		goto v
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(hW+Q<<2)))
	eG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if eG < 1073741824 {
		bS = bQ
		eI = eG
		goto aH
	}
	bT = bQ
aI:
	r = bT
	eT = Q + 1
cG:
	if H == 0 {
		goto V
	}
	eU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eU {
		goto V
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eV
	if eV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	eW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eW {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eW + 1
cH:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eX
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483647), eX)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eY {
		goto aJ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eZ
	if eZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	if s != 0 {
		goto cI
	}
	ae = r
	af = 0
W:
	e8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e8 {
		aw = af
		ax = l
		goto w
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e9
	if e9 != 0 {
		aw = af
		ax = l
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aw = af
	ax = l
w:
	bY = P
	a3 = n
	ay = aw
	az = ax
	fg = bO
	goto ag
aK:
	if 1073741823 < bP {
		aX = aU
		l = aV
		au = aW
		goto U
	}
	eE = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eE
	if eE != 0 {
		aX = aU
		l = aV
		au = aW
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aX = aU
	l = aV
	au = aW
	goto U
cB:
	aT = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if aT == 0 {
		ff = q
		goto ai
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hS)+112))
	if eD == 0 {
		aw = q
		ax = aT
		goto w
	}
	hT = *(*int32)(unsafe.Add(a, uint32(q)))
	bP = hT
	aU = -1
	aV = aT
	aW = eD
	goto aK
cC:
	eB = eA + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = eB
	eC = 0
	bP = eB
	aU = eC
	aV = q
	aW = eC
	goto aK
cJ:
	ae = r
	af = R
	goto W
cK:
	eS = 0
	if H != 0 {
		ae = H
		af = eS
		goto W
	}
	aw = eS
	ax = l
	goto w
v:
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto aL
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eM
	if eM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	Fn8442(m, H)
	a = m.M
	eN = 0
	eO = m.Env.PySequence_Contains(m, n, P)
	a = m.M
	if eO < eN {
		ff = eN
		goto ai
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		goto aM
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	if eQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aM:
	h0 = m.G24
	h1 = m.G23
	if eO == 1 {
		goto cL
	}
	av = h0
cM:
	eR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eR {
		bX = av
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eR + 1
	bX = av
	goto F
cE:
	eJ = m.T0[au].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if eJ != 0 {
		r = eJ
		eT = Q
		goto cG
	}
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto v
	}
	hX = m.G30
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = Fn8499(m, eK, hY)
	a = m.M
	if hZ == 0 {
		goto cK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
aH:
	*(*int32)(unsafe.Add(a, uint32(bS))) = eI + 1
	bT = bS
	goto aI
cF:
	if eF <= Q {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l+16+Q<<2)))
	eH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eH {
		bT = bR
		goto aI
	}
	bS = bR
	eI = eH
	goto aH
cL:
	av = h1
	goto cM
cI:
	e0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e0 + 1
cN:
	e1 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	R = m.Env.PyObject_VectorcallMethod(m, h5, b+64, int32(-2147483646), int32(0))
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto X
	}
	bU = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		e4 = bU
		goto cO
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3
cO:
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e5
	if e5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	if R == 0 {
		ae = r
		af = 0
		goto W
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if h6 <= bV {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bV + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(h7+bV<<2))) = R
	aY = 0
Y:
	if aY == 0 {
		H = r
		Q = eT
		goto cD
	}
	goto cJ
cP:
	bW = m.Env.PyList_Append(m, n, R)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e6 {
		aY = bW
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e7
	if e7 != 0 {
		aY = bW
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aY = bW
	goto Y
}
func Fn9881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, be, b, bf, X, Y, al, Z, bg, bh, v, I, bi, bj, bk, J int32
	var am, i, bl, an, bm, ao, bn, K, bo, bp, bq, ap, aq, br, k, bs int32
	var ar, bt, as, bu, bv, e, x, y, aa, bw, at, au, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, L, B, bI, ab, N, av, c, bJ, aw int32
	var bK, ax, bL, bM, f, C, ac, bN, ay, az, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, O, bZ, ad, P, aA, d, b0, b1, Q, z, aB int32
	var aC, ae, b2, b3, l, af, aD, aE, b4, aF, b5, aG, b6, b7, g, ag int32
	var b8, aH, aI, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, R, aJ int32
	var ck, S, ah, aK, j, cl, aL, cm, aM, cn, co, h, aN, ai, cp, aO int32
	var aP, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, T, cB, aj, U int32
	var aQ, n, A, cC, cD, cE, cF, cG, cH, aR, cI, cJ, cK, cL, cM, aS int32
	var D, E, F, G, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, o, p, q, r, s, t, u, a8, V, a9, ba, w, W int32
	var bb, bc, bd, H int32
	var cN int64
	_, _ = bk, bq
	ak = 0
	be = m.G0
	b = be - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	bf = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	if l3 == ak {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto b
	}
	if X == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 102944
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, K+102398, b)
	a = m.M
b:
	bd = m.G1
	Fn9710(m, bd+85838, 562, bd+2355)
	a = m.M
	H = 0
c:
	m.G0 = b + 112
	return H
l:
	if k == 0 {
		goto C
	}
	bs = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[96])))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if as == 0 {
		goto D
	}
	bu = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, ar)
	a = m.M
	e = bu
E:
	x = 564
	if e != 0 {
		goto F
	}
	y = 0
	o = y
	p = y
	q = y
	r = x
	s = y
	t = y
	u = y
a:
	Fn9694(m, o)
	a = m.M
	Fn9694(m, p)
	a = m.M
	Fn9694(m, q)
	a = m.M
	Fn9694(m, s)
	a = m.M
	Fn9694(m, t)
	a = m.M
	Fn9694(m, u)
	a = m.M
	a8 = m.G1
	Fn9710(m, a8+85838, r, a8+2355)
	a = m.M
	V = 0
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		w = V
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		w = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	w = V
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		H = w
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		H = w
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bc
	if bc != 0 {
		H = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	H = w
	goto c
H:
	br = m.Env.PyObject_GetAttr(m, i, an)
	a = m.M
	k = br
	goto l
I:
	if v == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
e:
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[95])))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ao == 0 {
		goto H
	}
	bn = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, i, an)
	a = m.M
	k = bn
	goto l
j:
	if l2 != 1 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	i = J
	goto e
k:
	Z = 0
	bg = m.G1
	bh = Fn9802(m, l3, l1+l2<<2, b+64, Z, b+60, l2, X, bg+86199, Z)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bh < Z {
		goto I
	}
	if l2 != 0 {
		i = v
		goto e
	}
	if v != 0 {
		i = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 102944
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, I+102398, b+32)
	a = m.M
	goto b
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = al + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto k
C:
	a7 = m.G1
	Fn9710(m, a7+85838, 563, a7+2355)
	a = m.M
	w = 0
	goto d
D:
	bv = m.Env.PyObject_GetAttr(m, k, ar)
	a = m.M
	e = bv
	goto E
F:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = m.G11
	if aa != bw {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at <= 1073741823 {
		goto M
	}
	c = e
f:
	bJ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[98])))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ax == 0 {
		goto N
	}
	bL = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, k, aw)
	a = m.M
	f = bL
O:
	if f != 0 {
		goto P
	}
	C = 0
	o = C
	p = c
	q = C
	r = x
	s = C
	t = C
	u = C
	goto a
m:
	if 1073741823 < ab {
		c = N
		goto f
	}
	av = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		c = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = N
	goto f
L:
	bx = m.G25
	if aa != bx {
		goto Q
	}
	by = m.G25
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	L = bA
n:
	if L != 0 {
		goto R
	}
	B = 0
	o = e
	p = B
	q = B
	r = x
	s = B
	t = B
	u = B
	goto a
M:
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	ab = au
	N = e
	goto m
Q:
	bB = m.G22
	if aa == bB {
		bC = m.G22
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
		bE = m.T0[bD].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		L = bE
		goto n
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[97])))
	bH = m.Env.PyObject_Format(m, e, bG)
	a = m.M
	L = bH
	goto n
R:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = bI
	N = L
	goto m
N:
	bM = m.Env.PyObject_GetAttr(m, k, aw)
	a = m.M
	f = bM
	goto O
P:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = m.G11
	if ac != bN {
		goto S
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if ay <= 1073741823 {
		goto T
	}
	d = f
g:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	z = Fn9722(m, b1, b+68, -2147483647)
	a = m.M
	if z != 0 {
		goto U
	}
	aB = Q
	aC = d
V:
	ae = 0
	o = aB
	p = c
	q = aC
	r = x
	s = ae
	t = ae
	u = ae
	goto a
U:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[100])))
	l = m.Env.PyObject_Format(m, z, b3)
	a = m.M
	if l != 0 {
		goto W
	}
	af = 0
	o = z
	p = c
	q = d
	r = x
	s = af
	t = af
	u = af
	goto a
o:
	if 1073741823 < ad {
		d = P
		goto g
	}
	aA = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		d = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = P
	goto g
S:
	bO = m.G25
	if ac != bO {
		goto X
	}
	bP = m.G25
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	O = bR
p:
	if O != 0 {
		goto Y
	}
	aB = f
	aC = 0
	goto V
T:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	ad = az
	P = f
	goto o
X:
	bS = m.G22
	if ac == bS {
		bT = m.G22
		bU = *(*int32)(unsafe.Add(a, uint32(bT)+44))
		bV = m.T0[bU].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		O = bV
		goto p
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[97])))
	bY = m.Env.PyObject_Format(m, f, bX)
	a = m.M
	O = bY
	goto p
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = bZ
	P = O
	goto o
W:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	b4 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[101])))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aG == 0 {
		goto Z
	}
	b6 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, i, aF)
	a = m.M
	g = b6
aa:
	if g != 0 {
		goto ab
	}
	aN = 0
ac:
	o = Q
	p = c
	q = d
	r = 565
	s = l
	t = aN
	u = 0
	goto a
Z:
	b7 = m.Env.PyObject_GetAttr(m, i, aF)
	a = m.M
	g = b7
	goto aa
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = m.G11
	if ai != cp {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO <= 1073741823 {
		goto af
	}
	n = h
h:
	A = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = 25
	E = 31
	F = 2
	G = 7
	aT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aW = Fn9820(m, b+64, 11, cI+cJ+cK+cL+cM+16, aS<<(uint(D)%32)>>(uint(E)%32)+int32(uint32(aS)>>(uint(F)%32))&G|(aR<<(uint(D)%32)>>(uint(E)%32)+int32(uint32(aR)>>(uint(F)%32))&G)|(aT<<(uint(D)%32)>>(uint(E)%32)+int32(uint32(aT)>>(uint(F)%32))&G)|(aU<<(uint(D)%32)>>(uint(E)%32)+int32(uint32(aU)>>(uint(F)%32))&G)|(aV<<(uint(D)%32)>>(uint(E)%32)+int32(uint32(aV)>>(uint(F)%32))&G))
	a = m.M
	if aW == 0 {
		o = Q
		p = c
		q = d
		r = x
		s = l
		t = j
		u = n
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	V = aW
	goto G
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = m.G11
	if ag != b8 {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH <= 1073741823 {
		goto ah
	}
	j = g
i:
	cl = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[102])))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aM == 0 {
		goto ai
	}
	cn = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	h = cn
aj:
	if h != 0 {
		goto ad
	}
	aN = j
	goto ac
w:
	if 1073741823 < ah {
		j = S
		goto i
	}
	aK = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		j = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = S
	goto i
ag:
	b9 = m.G25
	if ag != b9 {
		goto ak
	}
	ca = m.G25
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+44))
	cc = m.T0[cb].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	R = cc
x:
	if R != 0 {
		goto al
	}
	aJ = 0
	o = g
	p = c
	q = d
	r = 565
	s = l
	t = aJ
	u = aJ
	goto a
ah:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	S = g
	ah = aI
	goto w
ak:
	cd = m.G22
	if ag == cd {
		ce = m.G22
		cf = *(*int32)(unsafe.Add(a, uint32(ce)+44))
		cg = m.T0[cf].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		R = cg
		goto x
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[97])))
	cj = m.Env.PyObject_Format(m, g, ci)
	a = m.M
	R = cj
	goto x
al:
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	S = R
	ah = ck
	goto w
ai:
	co = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	h = co
	goto aj
y:
	if 1073741823 < aj {
		n = U
		goto h
	}
	aQ = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		n = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = U
	goto h
ae:
	cq = m.G25
	if ai != cq {
		goto am
	}
	cr = m.G25
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+44))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	T = ct
z:
	if T != 0 {
		goto an
	}
	o = h
	p = c
	q = d
	r = 565
	s = l
	t = j
	u = 0
	goto a
af:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	aj = aP
	U = h
	goto y
am:
	cu = m.G22
	if ai == cu {
		cv = m.G22
		cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
		cx = m.T0[cw].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		T = cx
		goto z
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[97])))
	cA = m.Env.PyObject_Format(m, h, cz)
	a = m.M
	T = cA
	goto z
an:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = cB
	U = T
	goto y
}
func Fn10507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, hb, b, hc, bX, bY, cW, bZ, hd, he, J, br, hf, hg, hh, bs int32
	var cX, aJ, hi, cY, hj, cZ, hk, bt, hl, hm, hn, c0, c1, ho, u, hp int32
	var hq, b0, c2, hr, hs, c3, c4, ht, hu, c5, g, c6, c7, c8, c9, hv int32
	var hw, da, db, bu, dc, hx, b1, bv, dd, hy, de, b2, df, dg, aK, hz int32
	var hA, hB, hC, b3, dh, di, dj, dk, hD, hE, hF, dl, bw, dm, bx, dn int32
	var b4, do, b5, dp, dq, dr, aL, aM, aN, ds, dt, o, b6, du, dv, hG int32
	var dw, hH, by, X, hI, Y, hJ, aO, dx, hK, hL, aP, dy, dz, dA, dB int32
	var dC, dD, c, p, K, dE, dF, dG, dH, hM, hN, dI, h, dJ, dK, dL int32
	var dM, dN, dO, b7, dP, hO, hP, dQ, dR, bz, dS, hQ, b8, bA, dT, hR int32
	var dU, b9, dV, dW, aQ, hS, hT, hU, hV, ca, dX, dY, dZ, hW, hX, hY int32
	var bB, d0, bC, d1, cb, d2, d3, d4, cc, d5, aR, aS, aT, d6, d7, q int32
	var d8, d9, hZ, ea, h0, bD, Z, h1, aa, h2, aU, eb, h3, h4, cd, ec int32
	var ed, ee, ef, eg, eh, e, d, k, ei, ej, h5, h6, h7, h8, ek, el int32
	var em, en, eo, ep, h9, ia, eq, i, er, es, et, ib, ic, eu, ev, bE int32
	var ew, id, ce, bF, ex, ie, ey, cf, ez, eA, aV, ig, ih, ii, ij, cg int32
	var eB, eC, eD, ik, il, im, bG, eE, bH, eF, ch, eG, eH, ci, eI, eJ int32
	var aW, aX, aY, eK, eL, r, eM, eN, in, io, bI, ab, eO, ip, ac, iq int32
	var aZ, eP, ir, is, eQ, eR, eS, eT, eU, eV, l, v, w, eW, eX, eY int32
	var eZ, it, iu, j, e0, e1, e2, iv, iw, e3, e4, bJ, e5, ix, cj, bK int32
	var e6, iy, e7, ck, e8, e9, a0, iz, iA, iB, iC, fa, fb, iD, iE, iF int32
	var bL, fc, bM, fd, cl, fe, ff, fg, fh, cm, a1, a2, a3, fi, fj, s int32
	var fk, fl, iG, iH, bN, ad, fm, iI, ae, iJ, a4, iK, iL, fn, fo, fp int32
	var fq, fr, fs, L, N, O, ft, fu, fv, fw, fx, fy, fz, fA, iM, iN int32
	var fB, f, fC, fD, fE, iO, iP, fF, fG, bO, fH, iQ, cn, bP, fI, iR int32
	var fJ, co, fK, fL, a5, iS, iT, iU, iV, cp, fM, fN, fO, iW, iX, iY int32
	var bQ, fP, bR, fQ, cq, fR, fS, fT, fU, cr, a6, a7, a8, fV, fW, t int32
	var fX, fY, iZ, i0, bS, P, fZ, i1, af, i2, a9, f0, i3, i4, f1, f2 int32
	var f3, f4, f5, f6, Q, R, S, f7, f8, f9, ga, gb, gc, T, x, n int32
	var i5, i6, i7, i8, gd, ge, i9, gf, ja, gg, jb, gh, jc, jd, G, bT int32
	var gi, gj, bU, cs, ct, gk, gl, gm, je, jf, jg, jh, ji, cu, cv, cw int32
	var gn, gp, jj, jk, jl, jm, jn, cx, cy, cz, gq, gr, jo, jp, jq, jr int32
	var js, cA, cB, cC, cD, cE, gs, gt, gu, cF, cG, cH, cI, cJ, gv, gw int32
	var jt, ju, jv, jw, jx, bV, ag, ah, ai, aj, ak, gx, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, gy, gz, cK, cL, cM int32
	var gA, gB, jy, jz, jA, jB, jC, cN, cO, cP, cQ, cR, cS, cT, cU, F int32
	var al, am, an, H, ao, ap, aq, ar, as, at, au, gC, gD, U, av, aw int32
	var V, ax, ay, az, aA, aB, W, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, y, z, A, B, C, D, E, gS, gT, bp, aC int32
	var aD, aE, aF, aG, aH, aI, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, I, bW, g8, g9, ha, bq int32
	var jD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hh, hn, hC, hF, hV, hY, ij, im, iC, iF, iV, iY, ji, jn, js, jx
	_ = jC
	cV = 0
	hb = m.G0
	b = hb - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cV
	hc = m.G1
	jD = *(*int64)(unsafe.Add(a, uint32(hc)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jD
	if l3 == cV {
		goto G
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bX < 0 {
		goto b
	}
	if bX == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bt + 35766
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bt + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bt + 102944
	hl = m.G15
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, bt+102398, b+240)
	a = m.M
b:
	ha = m.G1
	Fn10340(m, ha+35731, 229, ha+2409)
	a = m.M
	bq = 0
g:
	m.G0 = b + 304
	return bq
I:
	if u == 0 {
		goto aO
	}
	hp = m.G5
	if u != hp {
		goto aP
	}
	hq = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[116])))
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		gT = b0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[116])))
	gT = hs
aQ:
	bp = 0
	aC = bp
	aD = gT
	aE = 0
	aF = bp
	aG = bp
	aH = bp
	aI = bp
J:
	gU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gU {
		goto K
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gV
	if gV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if aE == 0 {
		goto o
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gW {
		goto o
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gX
	if gX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	if aC == 0 {
		goto p
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gY {
		goto p
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gZ
	if gZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	if aF == 0 {
		goto q
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g0 {
		goto q
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g1
	if g1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	if aH == 0 {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g2 {
		goto r
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g3
	if g3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aI == 0 {
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g4 {
		goto s
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g5
	if g5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aG == 0 {
		I = aD
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		I = aD
		goto h
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g7
	if g7 != 0 {
		I = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	I = aD
h:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bW == 0 {
		bq = I
		goto g
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < g8 {
		bq = I
		goto g
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = g9
	if g9 != 0 {
		bq = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	bq = I
	goto g
aR:
	ho = m.Env.PyObject_GetAttr(m, aJ, cY)
	a = m.M
	u = ho
	goto I
aS:
	if J == 0 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
t:
	hi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[110])))
	hj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if cZ == 0 {
		goto aR
	}
	hk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, aJ, cY)
	a = m.M
	u = hk
	goto I
G:
	if l2 != 1 {
		goto aN
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bs
	aJ = bs
	goto t
H:
	bZ = 0
	hd = m.G1
	he = Fn10470(m, l3, l1+l2<<2, b+296, bZ, b+292, l2, bX, hd+35766, bZ)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if he < bZ {
		goto aS
	}
	if l2 != 0 {
		aJ = J
		goto t
	}
	if J != 0 {
		aJ = J
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+288))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = br + 35766
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = br + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = br + 102944
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, br+102398, b+272)
	a = m.M
	goto b
aM:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cW + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bY
	goto H
a:
	gS = m.G1
	Fn10340(m, gS+35731, C, gS+2409)
	a = m.M
	aC = y
	aD = 0
	aE = z
	aF = A
	aG = B
	aH = D
	aI = E
	goto J
L:
	y = ay
	z = ax
	A = az
	B = av
	C = aw
	D = aA
	E = aB
	goto a
M:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	y = gK
	z = gM
	A = gN
	B = gO
	C = gP
	D = gQ
	E = gR
	goto a
i:
	if V == 0 {
		goto u
	}
	gE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gE {
		goto u
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gF
	if gF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	if W == 0 {
		goto v
	}
	gG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gG {
		goto v
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gH
	if gH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if U == 0 {
		goto L
	}
	gI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gI {
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gJ
	if gJ != 0 {
		y = ay
		z = ax
		A = az
		B = av
		C = aw
		D = aA
		E = aB
		goto a
	}
	gK = ay
	gL = U
	gM = ax
	gN = az
	gO = av
	gP = aw
	gQ = aA
	gR = aB
	goto M
c:
	gC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	U = ao
	av = au
	aw = an
	V = ap
	ax = aq
	ay = ar
	az = as
	aA = at
	aB = am
	W = al
	goto i
O:
	F = 0
	if cP == F {
		U = F
		av = F
		aw = cO
		V = cQ
		ax = cR
		ay = cS
		az = cT
		aA = cU
		aB = F
		W = F
		goto i
	}
	al = F
	am = F
	an = cO
	H = cP
	ao = F
	ap = cQ
	aq = cR
	ar = cS
	as = cT
	at = cU
	au = F
	goto c
w:
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gA {
		goto P
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gB
	if gB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	jy = Fn10502(m)
	a = m.M
	if jy != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cK
	jz = m.G1
	jA = m.G35
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, jz+44210, b+224)
	a = m.M
aV:
	cN = 0
	cO = 234
	cP = X
	cQ = cM
	cR = cN
	cS = cN
	cT = cN
	cU = 0
	goto O
x:
	gy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gy {
		y = bh
		z = bj
		A = bk
		B = bl
		C = bm
		D = bn
		E = bo
		goto a
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gz
	if gz == 0 {
		gK = bh
		gL = bi
		gM = bj
		gN = bk
		gO = bl
		gP = bm
		gQ = bn
		gR = bo
		goto M
	}
	y = bh
	z = bj
	A = bk
	B = bl
	C = bm
	D = bn
	E = bo
	goto a
e:
	bh = ba
	bi = bb
	bj = bc
	bk = bd
	bl = 0
	bm = be
	bn = bf
	bo = bg
	goto x
d:
	gx = 0
	ba = ag
	bb = ah
	bc = ai
	bd = aj
	be = ak
	bf = gx
	bg = gx
	goto e
y:
	gv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gv {
		goto Q
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gw
	if gw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	jt = Fn10502(m)
	a = m.M
	if jt != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cH
	ju = m.G1
	jv = m.G35
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, ju+44210, b+176)
	a = m.M
aW:
	bV = 0
	U = 0
	av = bV
	aw = 235
	V = cI
	ax = p
	ay = c
	az = bV
	aA = bV
	aB = bV
	W = Z
	goto i
z:
	y = c
	z = k
	A = e
	B = 0
	C = cF
	D = d
	E = cG
	goto a
R:
	if en == 0 {
		goto aX
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eo + 1
aY:
	ep = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	eq = 0
	i = m.Env.PyObject_VectorcallMethod(m, ia, b+296, int32(-2147483646), eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto S
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = es
	if es != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if i != 0 {
		goto aZ
	}
	cF = 237
	cG = eq
	goto z
aO:
	em = m.G1
	Fn10340(m, em+35731, 231, em+2409)
	a = m.M
	I = 0
	goto h
aP:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c3 + 1
a0:
	c4 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = u
	c5 = 0
	g = m.Env.PyObject_VectorcallMethod(m, hu, b+296, int32(-2147483646), c5)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto T
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if g != 0 {
		goto a1
	}
	c8 = 0
	dL = c8
	dM = c5
	dN = c8
	dO = 234
a2:
	b7 = 0
	y = dL
	z = dM
	A = dN
	B = b7
	C = dO
	D = b7
	E = b7
	goto a
a3:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hO = m.G29
	if dP == hO {
		goto a4
	}
	hP = m.G12
	if dP != hP {
		goto a5
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dQ != 3 {
		aQ = dQ
		goto U
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dS {
		b8 = dR
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dS + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = hQ
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dT {
		dU = b8
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dT + 1
	hR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dU = hR
a7:
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if dV <= 1073741823 {
		d3 = bA
		d4 = dV
		cc = b9
		d5 = bz
		goto V
	}
	aR = bA
	aS = b9
	aT = bz
W:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		e = aR
		d = aS
		k = aT
		goto j
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 == 0 {
		ee = h
		ef = aR
		eg = aS
		eh = aT
		goto X
	}
	e = aR
	d = aS
	k = aT
j:
	ei = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ei {
		goto Y
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ej
	if ej != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	h5 = m.G23
	if e == h5 {
		goto Z
	}
	h6 = m.G24
	if e == h6 {
		goto Z
	}
	h7 = m.G5
	if e != h7 {
		goto a8
	}
Z:
	h8 = m.G23
	en = base.B2i32(e == h8)
	goto R
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hv = m.G29
	if c9 == hv {
		goto a9
	}
	hw = m.G12
	if c9 != hw {
		goto ba
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if da != 3 {
		aK = da
		goto aa
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dc {
		b1 = db
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dc + 1
	hx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = hx
bb:
	bv = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dd {
		de = b1
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dd + 1
	hy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	de = hy
bc:
	b2 = *(*int32)(unsafe.Add(a, uint32(de)+8))
	df = *(*int32)(unsafe.Add(a, uint32(b2)))
	if df <= 1073741823 {
		b5 = b2
		dp = bv
		dq = df
		dr = bu
		goto ab
	}
	aL = b2
	aM = bv
	aN = bu
ac:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		c = aL
		p = aM
		K = aN
		goto k
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt == 0 {
		dA = aL
		dB = g
		dC = aM
		dD = aN
		goto ad
	}
	c = aL
	p = aM
	K = aN
k:
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dG + 1
bd:
	dH = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	dI = 0
	h = m.Env.PyObject_VectorcallMethod(m, hN, b+296, int32(-2147483646), dI)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto af
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if h != 0 {
		goto a3
	}
	dL = c
	dM = p
	dN = dI
	dO = 235
	goto a2
ad:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	c = dA
	p = dC
	K = dD
	goto k
be:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto ag
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	hG = m.G1
	dw = 0
	hH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = *(*int32)(unsafe.Add(a, uint32(hH)+112))
	X = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if X != 0 {
		goto bf
	}
	cK = hG + 21592
	cL = 0
	cM = dw
	goto w
ah:
	b6 = 0
	ag = b6
	ah = g
	ai = b6
	aj = b6
	ak = 234
	goto d
ba:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto be
	}
	goto ah
ab:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dq + 1
	aL = b5
	aM = dp
	aN = dr
	goto ac
bg:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dm {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dm + 1
bh:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dn {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dn + 1
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	do = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= do {
		aL = b4
		aM = bx
		aN = bw
		goto ac
	}
	b5 = b4
	dp = bx
	dq = do
	dr = bw
	goto ab
aa:
	if aK < 4 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 3
	hz = m.G1
	hA = m.G35
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+102482, b+192)
	a = m.M
	goto ah
a9:
	dg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dg == 3 {
		goto bg
	}
	aK = dg
	goto aa
bj:
	b3 = 0
	dh = 234
	if !(b3 <= aK) {
		di = 0
		ag = di
		ah = g
		ai = b3
		aj = di
		ak = dh
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aK
	dj = m.G1
	if aK == 1 {
		goto bk
	}
	dk = 21592
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dj + dk
	hD = m.G35
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, dj+44210, b+208)
	a = m.M
	dl = 0
	ag = dl
	ah = g
	ai = b3
	aj = dl
	ak = dh
	goto d
bk:
	dk = 102944
	goto bl
bf:
	hI = m.G1
	Y = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Y == 0 {
		cK = hI + 102944
		cL = 1
		cM = dw
		goto w
	}
	hJ = m.G1
	aO = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aO == 0 {
		cK = hJ + 21592
		cL = 2
		cM = Y
		goto w
	}
	dx = 0
	hK = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hL = Fn10500(m, hK, 3)
	a = m.M
	if !(dx <= hL) {
		aP = 0
		al = aO
		am = aP
		an = 234
		H = X
		ao = o
		ap = Y
		aq = dx
		ar = aP
		as = aP
		at = aP
		au = aP
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		c = aO
		p = Y
		K = X
		goto k
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dz
	if dz != 0 {
		c = aO
		p = Y
		K = X
		goto k
	}
	dA = aO
	dB = o
	dC = Y
	dD = X
	goto ad
X:
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	e = ef
	d = eg
	k = eh
	goto j
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d8 {
		goto ai
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d9
	if d9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	hZ = m.G1
	ea = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(h0)+112))
	Z = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if Z != 0 {
		goto bn
	}
	cH = hZ + 21592
	cI = ea
	cJ = 0
	goto y
aj:
	ag = c
	ah = h
	ai = p
	aj = 0
	ak = 235
	goto d
a5:
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if q != 0 {
		goto bm
	}
	goto aj
V:
	*(*int32)(unsafe.Add(a, uint32(cc))) = d4 + 1
	aR = d3
	aS = cc
	aT = d5
	goto W
bo:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < d0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = d0 + 1
bp:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d1 + 1
bq:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741824 <= d2 {
		aR = bC
		aS = cb
		aT = bB
		goto W
	}
	d3 = bC
	d4 = d2
	cc = cb
	d5 = bB
	goto V
U:
	if aQ < 4 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	hS = m.G1
	hT = m.G35
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, hS+102482, b+144)
	a = m.M
	goto aj
a4:
	dW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dW == 3 {
		goto bo
	}
	aQ = dW
	goto U
br:
	ca = 0
	dX = 235
	if aQ < ca {
		ag = c
		ah = h
		ai = p
		aj = ca
		ak = dX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aQ
	dY = m.G1
	if aQ == 1 {
		goto bs
	}
	dZ = 21592
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY + dZ
	hW = m.G35
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, dY+44210, b+160)
	a = m.M
	ag = c
	ah = h
	ai = p
	aj = ca
	ak = dX
	goto d
bs:
	dZ = 102944
	goto bt
bn:
	h1 = m.G1
	aa = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aa == 0 {
		cH = h1 + 102944
		cI = ea
		cJ = 1
		goto y
	}
	h2 = m.G1
	aU = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aU == 0 {
		cH = h2 + 21592
		cI = aa
		cJ = 2
		goto y
	}
	eb = 0
	h3 = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	h4 = Fn10500(m, h3, 3)
	a = m.M
	if !(eb <= h4) {
		cd = 0
		al = Z
		am = cd
		an = 235
		H = aU
		ao = q
		ap = aa
		aq = p
		ar = c
		as = eb
		at = cd
		au = cd
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ec {
		e = aa
		d = aU
		k = Z
		goto j
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ed
	if ed != 0 {
		e = aa
		d = aU
		k = Z
		goto j
	}
	ee = q
	ef = aa
	eg = aU
	eh = Z
	goto X
a8:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ek <= el {
		en = el
		goto R
	}
	cF = 236
	cG = ek
	goto z
ak:
	ba = c
	bb = gs
	bc = k
	bd = e
	be = gt
	bf = d
	bg = gu
	goto e
A:
	ba = c
	bb = cD
	bc = k
	bd = e
	be = cE
	bf = d
	bg = 0
	goto e
B:
	cO = cA
	cP = cC
	cQ = cB
	cR = k
	cS = c
	cT = e
	cU = d
	goto O
C:
	gq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gq {
		goto al
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gr
	if gr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	jo = Fn10502(m)
	a = m.M
	if jo != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	jp = m.G1
	jq = m.G35
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, jp+44210, b+128)
	a = m.M
bu:
	cA = 237
	cB = cz
	cC = ab
	goto B
D:
	gn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gn {
		goto am
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gp
	if gp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	jj = Fn10502(m)
	a = m.M
	if jj != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	jk = m.G1
	jl = m.G35
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, jk+44210, b+80)
	a = m.M
bv:
	U = 0
	av = l
	aw = 238
	V = cu
	ax = w
	ay = c
	az = e
	aA = d
	aB = v
	W = ad
	goto i
E:
	gk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gk {
		goto an
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gl
	if gl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	gm = 240
	je = Fn10502(m)
	a = m.M
	if je == 0 {
		goto bw
	}
	cA = gm
	cB = bU
	cC = P
	goto B
f:
	i5 = m.G23
	if n == i5 {
		goto ao
	}
	i6 = m.G24
	if n == i6 {
		goto ao
	}
	i7 = m.G5
	if n != i7 {
		goto bx
	}
ao:
	i8 = m.G23
	ge = base.B2i32(n == i8)
by:
	if ge == 0 {
		goto bz
	}
	G = n
F:
	bT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bT != 0 {
		goto bA
	}
	y = c
	z = T
	A = e
	B = G
	C = 243
	D = d
	E = x
	goto a
ap:
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	T = f9
	x = gb
	n = gc
	goto f
aX:
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fz {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fz + 1
bB:
	fA = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	fB = 0
	f = m.Env.PyObject_VectorcallMethod(m, iN, b+296, int32(-2147483646), fB)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto aq
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if f != 0 {
		goto bC
	}
	cF = 240
	cG = fB
	goto z
aZ:
	et = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ib = m.G29
	if et == ib {
		goto bD
	}
	ic = m.G12
	if et != ic {
		goto bE
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eu != 3 {
		aV = eu
		goto ar
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ew {
		ce = ev
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ew + 1
	id = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = id
bF:
	bF = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ex {
		ey = ce
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ex + 1
	ie = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ey = ie
bG:
	cf = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ez <= 1073741823 {
		eH = ez
		ci = cf
		eI = bE
		eJ = bF
		goto as
	}
	aW = cf
	aX = bE
	aY = bF
at:
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eK {
		l = aW
		v = aX
		w = aY
		goto l
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eL
	if eL == 0 {
		eS = i
		eT = aW
		eU = aX
		eV = aY
		goto au
	}
	l = aW
	v = aX
	w = aY
l:
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eW {
		goto av
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eX
	if eX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eY + 1
bH:
	eZ = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	j = m.Env.PyObject_VectorcallMethod(m, iu, b+296, int32(-2147483646), int32(0))
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e0 {
		goto aw
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e1
	if e1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	if j != 0 {
		goto bI
	}
	y = c
	z = w
	A = e
	B = l
	C = 238
	D = d
	E = v
	goto a
au:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	l = eT
	v = eU
	w = eV
	goto l
bJ:
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eM {
		goto ax
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eN
	if eN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(io)+112))
	ab = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ab != 0 {
		goto bK
	}
	eO = 0
	cx = in + 21592
	cy = eO
	cz = eO
	goto C
ay:
	cD = i
	cE = 237
	goto A
bE:
	r = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if r != 0 {
		goto bJ
	}
	goto ay
as:
	*(*int32)(unsafe.Add(a, uint32(ci))) = eH + 1
	aW = ci
	aX = eI
	aY = eJ
	goto at
bL:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eE {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eE + 1
bM:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eF {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eF + 1
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= eG {
		aW = ch
		aX = bG
		aY = bH
		goto at
	}
	eH = eG
	ci = ch
	eI = bG
	eJ = bH
	goto as
ar:
	if aV < 4 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	ig = m.G1
	ih = m.G35
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, ig+102482, b+96)
	a = m.M
	goto ay
bD:
	eA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eA == 3 {
		goto bL
	}
	aV = eA
	goto ar
bO:
	cg = 0
	eB = 237
	if aV < cg {
		gs = i
		gt = eB
		gu = cg
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	eC = m.G1
	if aV == 1 {
		goto bP
	}
	eD = 21592
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eC + eD
	ik = m.G35
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, eC+44210, b+112)
	a = m.M
	ba = c
	bb = i
	bc = k
	bd = e
	be = eB
	bf = d
	bg = cg
	goto e
bP:
	eD = 102944
	goto bQ
bK:
	ip = m.G1
	ac = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ac == 0 {
		cx = ip + 102944
		cy = 1
		cz = 0
		goto C
	}
	iq = m.G1
	aZ = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aZ == 0 {
		cx = iq + 21592
		cy = 2
		cz = ac
		goto C
	}
	eP = 0
	ir = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	is = Fn10500(m, ir, 3)
	a = m.M
	if !(eP <= is) {
		al = aZ
		am = eP
		an = 237
		H = ab
		ao = r
		ap = ac
		aq = k
		ar = c
		as = e
		at = d
		au = 0
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eQ {
		l = aZ
		v = ab
		w = ac
		goto l
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eR
	if eR != 0 {
		l = aZ
		v = ab
		w = ac
		goto l
	}
	eS = r
	eT = aZ
	eU = ab
	eV = ac
	goto au
bI:
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iv = m.G29
	if e2 == iv {
		goto bR
	}
	iw = m.G12
	if e2 != iw {
		goto bS
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e3 != 3 {
		a0 = e3
		goto az
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e5 {
		cj = e4
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e5 + 1
	ix = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = ix
bT:
	bK = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e6 {
		e7 = cj
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e6 + 1
	iy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e7 = iy
bU:
	ck = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if e8 <= 1073741823 {
		ff = bK
		fg = e8
		fh = bJ
		cm = ck
		goto aA
	}
	a1 = bK
	a2 = bJ
	a3 = ck
aB:
	fi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fi {
		L = a1
		N = a2
		O = a3
		goto m
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fj
	if fj == 0 {
		fp = j
		fq = a1
		fr = a2
		fs = a3
		goto aC
	}
	L = a1
	N = a2
	O = a3
m:
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ft {
		goto aD
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fu
	if fu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	fv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fv {
		goto aE
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fw
	if fw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aE:
	fx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fx {
		T = L
		x = v
		n = O
		goto f
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fy
	if fy == 0 {
		f9 = L
		ga = l
		gb = v
		gc = O
		goto ap
	}
	T = L
	x = v
	n = O
	goto f
aC:
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
	L = fq
	N = fr
	O = fs
	goto m
bV:
	fk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fk {
		goto aF
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fl
	if fl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(iH)+112))
	ad = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ad != 0 {
		goto bW
	}
	fm = 0
	cu = fm
	cv = iG + 21592
	cw = fm
	goto D
aG:
	bh = c
	bi = j
	bj = w
	bk = e
	bl = l
	bm = 238
	bn = d
	bo = v
	goto x
bS:
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto bV
	}
	goto aG
aA:
	*(*int32)(unsafe.Add(a, uint32(cm))) = fg + 1
	a1 = ff
	a2 = fh
	a3 = cm
	goto aB
bX:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fc {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fc + 1
bY:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fd {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fd + 1
bZ:
	cl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	fe = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= fe {
		a1 = bM
		a2 = bL
		a3 = cl
		goto aB
	}
	ff = bM
	fg = fe
	fh = bL
	cm = cl
	goto aA
az:
	if a0 < 4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	iz = m.G1
	iA = m.G35
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+102482, b+48)
	a = m.M
	goto aG
bR:
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e9 == 3 {
		goto bX
	}
	a0 = e9
	goto az
b0:
	if a0 < 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fa = m.G1
	if a0 == 1 {
		goto b2
	}
	fb = 21592
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fa + fb
	iD = m.G35
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, fa+44210, b+64)
	a = m.M
b1:
	bh = c
	bi = j
	bj = w
	bk = e
	bl = l
	bm = 238
	bn = d
	bo = v
	goto x
b2:
	fb = 102944
	goto b3
bW:
	iI = m.G1
	ae = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ae == 0 {
		cu = 0
		cv = iI + 102944
		cw = 1
		goto D
	}
	iJ = m.G1
	a4 = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if a4 == 0 {
		cu = ae
		cv = iJ + 21592
		cw = 2
		goto D
	}
	iK = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	iL = Fn10500(m, iK, 3)
	a = m.M
	if !(0 <= iL) {
		al = ad
		am = v
		an = 238
		H = a4
		ao = s
		ap = ae
		aq = w
		ar = c
		as = e
		at = d
		au = l
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fn {
		L = ae
		N = ad
		O = a4
		goto m
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fo
	if fo != 0 {
		L = ae
		N = ad
		O = a4
		goto m
	}
	fp = s
	fq = ae
	fr = ad
	fs = a4
	goto aC
bC:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iO = m.G29
	if fE == iO {
		goto b4
	}
	iP = m.G12
	if fE != iP {
		goto b5
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fF != 3 {
		a5 = fF
		goto aH
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fH {
		cn = fG
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fH + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cn = iQ
b6:
	bP = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fI {
		fJ = cn
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fI + 1
	iR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fJ = iR
b7:
	co = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(co)))
	if fK <= 1073741823 {
		fS = bP
		fT = fK
		fU = bO
		cr = co
		goto aI
	}
	a6 = bP
	a7 = bO
	a8 = co
aJ:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fV {
		Q = a6
		R = a7
		S = a8
		goto n
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fW
	if fW == 0 {
		f3 = f
		f4 = a6
		f5 = a7
		f6 = a8
		goto aK
	}
	Q = a6
	R = a7
	S = a8
n:
	f7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f7 {
		T = Q
		x = R
		n = S
		goto f
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f8
	if f8 != 0 {
		T = Q
		x = R
		n = S
		goto f
	}
	f9 = Q
	ga = k
	gb = R
	gc = S
	goto ap
aK:
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
	Q = f4
	R = f5
	S = f6
	goto n
b5:
	t = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if t != 0 {
		goto b8
	}
	cD = f
	cE = 240
	goto A
aI:
	*(*int32)(unsafe.Add(a, uint32(cr))) = fT + 1
	a6 = fS
	a7 = fU
	a8 = cr
	goto aJ
b9:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fP + 1
ca:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fQ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fQ + 1
cb:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741824 <= fR {
		a6 = bR
		a7 = bQ
		a8 = cq
		goto aJ
	}
	fS = bR
	fT = fR
	fU = bQ
	cr = cq
	goto aI
aH:
	if a5 < 4 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iS = m.G1
	iT = m.G35
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+102482, b)
	a = m.M
	cD = f
	cE = 240
	goto A
b4:
	fL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fL == 3 {
		goto b9
	}
	a5 = fL
	goto aH
cc:
	cp = 0
	fM = 240
	if a5 < cp {
		gs = f
		gt = fM
		gu = cp
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	fN = m.G1
	if a5 == 1 {
		goto cd
	}
	fO = 21592
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fN + fO
	iW = m.G35
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fN+44210, b+16)
	a = m.M
	ba = c
	bb = f
	bc = k
	bd = e
	be = fM
	bf = d
	bg = cp
	goto e
cd:
	fO = 102944
	goto ce
b8:
	fX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fX {
		goto aL
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fY
	if fY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aL:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(i0)+112))
	P = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if P == 0 {
		fZ = 0
		bU = fZ
		cs = iZ + 21592
		ct = fZ
		goto E
	}
	i1 = m.G1
	af = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if af == 0 {
		bU = 0
		cs = i1 + 102944
		ct = 1
		goto E
	}
	i2 = m.G1
	a9 = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if a9 == 0 {
		bU = af
		cs = i2 + 21592
		ct = 2
		goto E
	}
	f0 = 0
	i3 = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	i4 = Fn10500(m, i3, 3)
	a = m.M
	if !(f0 <= i4) {
		al = a9
		am = f0
		an = 240
		H = P
		ao = t
		ap = af
		aq = k
		ar = c
		as = e
		at = d
		au = 0
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f1 {
		Q = af
		R = P
		S = a9
		goto n
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f2
	if f2 != 0 {
		Q = af
		R = P
		S = a9
		goto n
	}
	f3 = t
	f4 = af
	f5 = P
	f6 = a9
	goto aK
bx:
	gd = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= gd {
		ge = gd
		goto by
	}
	y = c
	z = T
	A = e
	B = n
	C = 241
	D = d
	E = x
	goto a
bz:
	i9 = m.G5
	gf = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < gf {
		goto cf
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = gf + 1
cf:
	gg = *(*int32)(unsafe.Add(a, uint32(n)))
	jb = m.G5
	if 1073741823 < gg {
		G = jb
		goto F
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gh
	jc = m.G5
	if gh != 0 {
		G = jc
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	jd = m.G5
	G = jd
	goto F
bA:
	gi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gi {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gi + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = x
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gj + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = G
	aC = c
	aD = bT
	aE = T
	aF = e
	aG = G
	aH = d
	aI = x
	goto J
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	jf = m.G1
	jg = m.G35
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, jf+44210, b+32)
	a = m.M
	cA = gm
	cB = bU
	cC = P
	goto B
}
func Fn10509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, hb, b, hc, bX, bY, cW, bZ, hd, he, J, br, hf, hg, hh, bs int32
	var cX, aJ, hi, cY, hj, cZ, hk, bt, hl, hm, hn, c0, c1, ho, u, hp int32
	var hq, b0, c2, hr, hs, c3, c4, ht, hu, c5, g, c6, c7, c8, c9, hv int32
	var hw, da, db, bu, dc, hx, b1, bv, dd, hy, de, b2, df, dg, aK, hz int32
	var hA, hB, hC, b3, dh, di, dj, dk, hD, hE, hF, dl, bw, dm, bx, dn int32
	var b4, do, b5, dp, dq, dr, aL, aM, aN, ds, dt, o, b6, du, dv, hG int32
	var dw, hH, by, X, hI, Y, hJ, aO, dx, hK, hL, aP, dy, dz, dA, dB int32
	var dC, dD, c, p, K, dE, dF, dG, dH, hM, hN, dI, h, dJ, dK, dL int32
	var dM, dN, dO, b7, dP, hO, hP, dQ, dR, bz, dS, hQ, b8, bA, dT, hR int32
	var dU, b9, dV, dW, aQ, hS, hT, hU, hV, ca, dX, dY, dZ, hW, hX, hY int32
	var bB, d0, bC, d1, cb, d2, d3, d4, cc, d5, aR, aS, aT, d6, d7, q int32
	var d8, d9, hZ, ea, h0, bD, Z, h1, aa, h2, aU, eb, h3, h4, cd, ec int32
	var ed, ee, ef, eg, eh, e, d, k, ei, ej, h5, h6, h7, h8, ek, el int32
	var em, en, eo, ep, h9, ia, eq, i, er, es, et, ib, ic, eu, ev, bE int32
	var ew, id, ce, bF, ex, ie, ey, cf, ez, eA, aV, ig, ih, ii, ij, cg int32
	var eB, eC, eD, ik, il, im, bG, eE, bH, eF, ch, eG, eH, ci, eI, eJ int32
	var aW, aX, aY, eK, eL, r, eM, eN, in, io, bI, ab, eO, ip, ac, iq int32
	var aZ, eP, ir, is, eQ, eR, eS, eT, eU, eV, l, v, w, eW, eX, eY int32
	var eZ, it, iu, j, e0, e1, e2, iv, iw, e3, e4, bJ, e5, ix, cj, bK int32
	var e6, iy, e7, ck, e8, e9, a0, iz, iA, iB, iC, fa, fb, iD, iE, iF int32
	var bL, fc, bM, fd, cl, fe, ff, fg, fh, cm, a1, a2, a3, fi, fj, s int32
	var fk, fl, iG, iH, bN, ad, fm, iI, ae, iJ, a4, iK, iL, fn, fo, fp int32
	var fq, fr, fs, L, N, O, ft, fu, fv, fw, fx, fy, fz, fA, iM, iN int32
	var fB, f, fC, fD, fE, iO, iP, fF, fG, bO, fH, iQ, cn, bP, fI, iR int32
	var fJ, co, fK, fL, a5, iS, iT, iU, iV, cp, fM, fN, fO, iW, iX, iY int32
	var bQ, fP, bR, fQ, cq, fR, fS, fT, fU, cr, a6, a7, a8, fV, fW, t int32
	var fX, fY, iZ, i0, bS, P, fZ, i1, af, i2, a9, f0, i3, i4, f1, f2 int32
	var f3, f4, f5, f6, Q, R, S, f7, f8, f9, ga, gb, gc, T, x, n int32
	var i5, i6, i7, i8, gd, ge, i9, gf, ja, gg, jb, gh, jc, jd, G, bT int32
	var gi, gj, bU, cs, ct, gk, gl, gm, je, jf, jg, jh, ji, cu, cv, cw int32
	var gn, gp, jj, jk, jl, jm, jn, cx, cy, cz, gq, gr, jo, jp, jq, jr int32
	var js, cA, cB, cC, cD, cE, gs, gt, gu, cF, cG, cH, cI, cJ, gv, gw int32
	var jt, ju, jv, jw, jx, bV, ag, ah, ai, aj, ak, gx, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, gy, gz, cK, cL, cM int32
	var gA, gB, jy, jz, jA, jB, jC, cN, cO, cP, cQ, cR, cS, cT, cU, F int32
	var al, am, an, H, ao, ap, aq, ar, as, at, au, gC, gD, U, av, aw int32
	var V, ax, ay, az, aA, aB, W, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, y, z, A, B, C, D, E, gS, gT, bp, aC int32
	var aD, aE, aF, aG, aH, aI, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, I, bW, g8, g9, ha, bq int32
	var jD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hh, hn, hC, hF, hV, hY, ij, im, iC, iF, iV, iY, ji, jn, js, jx
	_ = jC
	cV = 0
	hb = m.G0
	b = hb - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cV
	hc = m.G1
	jD = *(*int64)(unsafe.Add(a, uint32(hc)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jD
	if l3 == cV {
		goto G
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bX < 0 {
		goto b
	}
	if bX == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bt + 35766
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bt + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bt + 102944
	hl = m.G15
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, bt+102398, b+240)
	a = m.M
b:
	ha = m.G1
	Fn10340(m, ha+35684, 263, ha+2409)
	a = m.M
	bq = 0
g:
	m.G0 = b + 304
	return bq
I:
	if u == 0 {
		goto aO
	}
	hp = m.G5
	if u != hp {
		goto aP
	}
	hq = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[116])))
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		gT = b0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[116])))
	gT = hs
aQ:
	bp = 0
	aC = bp
	aD = gT
	aE = 0
	aF = bp
	aG = bp
	aH = bp
	aI = bp
J:
	gU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gU {
		goto K
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gV
	if gV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if aE == 0 {
		goto o
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gW {
		goto o
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gX
	if gX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	if aC == 0 {
		goto p
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gY {
		goto p
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gZ
	if gZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	if aF == 0 {
		goto q
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g0 {
		goto q
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g1
	if g1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	if aH == 0 {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g2 {
		goto r
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g3
	if g3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aI == 0 {
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g4 {
		goto s
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g5
	if g5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aG == 0 {
		I = aD
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		I = aD
		goto h
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g7
	if g7 != 0 {
		I = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	I = aD
h:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bW == 0 {
		bq = I
		goto g
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < g8 {
		bq = I
		goto g
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = g9
	if g9 != 0 {
		bq = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	bq = I
	goto g
aR:
	ho = m.Env.PyObject_GetAttr(m, aJ, cY)
	a = m.M
	u = ho
	goto I
aS:
	if J == 0 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
t:
	hi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[110])))
	hj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if cZ == 0 {
		goto aR
	}
	hk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, aJ, cY)
	a = m.M
	u = hk
	goto I
G:
	if l2 != 1 {
		goto aN
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bs
	aJ = bs
	goto t
H:
	bZ = 0
	hd = m.G1
	he = Fn10470(m, l3, l1+l2<<2, b+296, bZ, b+292, l2, bX, hd+35766, bZ)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if he < bZ {
		goto aS
	}
	if l2 != 0 {
		aJ = J
		goto t
	}
	if J != 0 {
		aJ = J
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+288))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = br + 35766
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = br + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = br + 102944
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, br+102398, b+272)
	a = m.M
	goto b
aM:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cW + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bY
	goto H
a:
	gS = m.G1
	Fn10340(m, gS+35684, C, gS+2409)
	a = m.M
	aC = y
	aD = 0
	aE = z
	aF = A
	aG = B
	aH = D
	aI = E
	goto J
L:
	y = ay
	z = ax
	A = az
	B = av
	C = aw
	D = aA
	E = aB
	goto a
M:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	y = gK
	z = gM
	A = gN
	B = gO
	C = gP
	D = gQ
	E = gR
	goto a
i:
	if V == 0 {
		goto u
	}
	gE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gE {
		goto u
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gF
	if gF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	if W == 0 {
		goto v
	}
	gG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gG {
		goto v
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gH
	if gH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if U == 0 {
		goto L
	}
	gI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gI {
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gJ
	if gJ != 0 {
		y = ay
		z = ax
		A = az
		B = av
		C = aw
		D = aA
		E = aB
		goto a
	}
	gK = ay
	gL = U
	gM = ax
	gN = az
	gO = av
	gP = aw
	gQ = aA
	gR = aB
	goto M
c:
	gC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	U = ao
	av = au
	aw = an
	V = ap
	ax = aq
	ay = ar
	az = as
	aA = at
	aB = am
	W = al
	goto i
O:
	F = 0
	if cP == F {
		U = F
		av = F
		aw = cO
		V = cQ
		ax = cR
		ay = cS
		az = cT
		aA = cU
		aB = F
		W = F
		goto i
	}
	al = F
	am = F
	an = cO
	H = cP
	ao = F
	ap = cQ
	aq = cR
	ar = cS
	as = cT
	at = cU
	au = F
	goto c
w:
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gA {
		goto P
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gB
	if gB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	jy = Fn10502(m)
	a = m.M
	if jy != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cK
	jz = m.G1
	jA = m.G35
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, jz+44210, b+224)
	a = m.M
aV:
	cN = 0
	cO = 268
	cP = X
	cQ = cM
	cR = cN
	cS = cN
	cT = cN
	cU = 0
	goto O
x:
	gy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gy {
		y = bh
		z = bj
		A = bk
		B = bl
		C = bm
		D = bn
		E = bo
		goto a
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gz
	if gz == 0 {
		gK = bh
		gL = bi
		gM = bj
		gN = bk
		gO = bl
		gP = bm
		gQ = bn
		gR = bo
		goto M
	}
	y = bh
	z = bj
	A = bk
	B = bl
	C = bm
	D = bn
	E = bo
	goto a
e:
	bh = ba
	bi = bb
	bj = bc
	bk = bd
	bl = 0
	bm = be
	bn = bf
	bo = bg
	goto x
d:
	gx = 0
	ba = ag
	bb = ah
	bc = ai
	bd = aj
	be = ak
	bf = gx
	bg = gx
	goto e
y:
	gv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gv {
		goto Q
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gw
	if gw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	jt = Fn10502(m)
	a = m.M
	if jt != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cH
	ju = m.G1
	jv = m.G35
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, ju+44210, b+176)
	a = m.M
aW:
	bV = 0
	U = 0
	av = bV
	aw = 269
	V = cI
	ax = p
	ay = c
	az = bV
	aA = bV
	aB = bV
	W = Z
	goto i
z:
	y = c
	z = k
	A = e
	B = 0
	C = cF
	D = d
	E = cG
	goto a
R:
	if en == 0 {
		goto aX
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eo + 1
aY:
	ep = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	eq = 0
	i = m.Env.PyObject_VectorcallMethod(m, ia, b+296, int32(-2147483646), eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto S
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = es
	if es != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if i != 0 {
		goto aZ
	}
	cF = 271
	cG = eq
	goto z
aO:
	em = m.G1
	Fn10340(m, em+35684, 265, em+2409)
	a = m.M
	I = 0
	goto h
aP:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c3 + 1
a0:
	c4 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = u
	c5 = 0
	g = m.Env.PyObject_VectorcallMethod(m, hu, b+296, int32(-2147483646), c5)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto T
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if g != 0 {
		goto a1
	}
	c8 = 0
	dL = c8
	dM = c5
	dN = c8
	dO = 268
a2:
	b7 = 0
	y = dL
	z = dM
	A = dN
	B = b7
	C = dO
	D = b7
	E = b7
	goto a
a3:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hO = m.G29
	if dP == hO {
		goto a4
	}
	hP = m.G12
	if dP != hP {
		goto a5
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dQ != 3 {
		aQ = dQ
		goto U
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dS {
		b8 = dR
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dS + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = hQ
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dT {
		dU = b8
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dT + 1
	hR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dU = hR
a7:
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if dV <= 1073741823 {
		d3 = bA
		d4 = dV
		cc = b9
		d5 = bz
		goto V
	}
	aR = bA
	aS = b9
	aT = bz
W:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		e = aR
		d = aS
		k = aT
		goto j
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 == 0 {
		ee = h
		ef = aR
		eg = aS
		eh = aT
		goto X
	}
	e = aR
	d = aS
	k = aT
j:
	ei = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ei {
		goto Y
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ej
	if ej != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	h5 = m.G23
	if e == h5 {
		goto Z
	}
	h6 = m.G24
	if e == h6 {
		goto Z
	}
	h7 = m.G5
	if e != h7 {
		goto a8
	}
Z:
	h8 = m.G23
	en = base.B2i32(e == h8)
	goto R
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hv = m.G29
	if c9 == hv {
		goto a9
	}
	hw = m.G12
	if c9 != hw {
		goto ba
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if da != 3 {
		aK = da
		goto aa
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dc {
		b1 = db
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dc + 1
	hx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = hx
bb:
	bv = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dd {
		de = b1
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dd + 1
	hy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	de = hy
bc:
	b2 = *(*int32)(unsafe.Add(a, uint32(de)+8))
	df = *(*int32)(unsafe.Add(a, uint32(b2)))
	if df <= 1073741823 {
		b5 = b2
		dp = bv
		dq = df
		dr = bu
		goto ab
	}
	aL = b2
	aM = bv
	aN = bu
ac:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		c = aL
		p = aM
		K = aN
		goto k
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt == 0 {
		dA = aL
		dB = g
		dC = aM
		dD = aN
		goto ad
	}
	c = aL
	p = aM
	K = aN
k:
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dG + 1
bd:
	dH = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	dI = 0
	h = m.Env.PyObject_VectorcallMethod(m, hN, b+296, int32(-2147483646), dI)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto af
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if h != 0 {
		goto a3
	}
	dL = c
	dM = p
	dN = dI
	dO = 269
	goto a2
ad:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	c = dA
	p = dC
	K = dD
	goto k
be:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto ag
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	hG = m.G1
	dw = 0
	hH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = *(*int32)(unsafe.Add(a, uint32(hH)+112))
	X = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if X != 0 {
		goto bf
	}
	cK = hG + 21592
	cL = 0
	cM = dw
	goto w
ah:
	b6 = 0
	ag = b6
	ah = g
	ai = b6
	aj = b6
	ak = 268
	goto d
ba:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto be
	}
	goto ah
ab:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dq + 1
	aL = b5
	aM = dp
	aN = dr
	goto ac
bg:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dm {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dm + 1
bh:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dn {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dn + 1
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	do = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= do {
		aL = b4
		aM = bx
		aN = bw
		goto ac
	}
	b5 = b4
	dp = bx
	dq = do
	dr = bw
	goto ab
aa:
	if aK < 4 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 3
	hz = m.G1
	hA = m.G35
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+102482, b+192)
	a = m.M
	goto ah
a9:
	dg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dg == 3 {
		goto bg
	}
	aK = dg
	goto aa
bj:
	b3 = 0
	dh = 268
	if !(b3 <= aK) {
		di = 0
		ag = di
		ah = g
		ai = b3
		aj = di
		ak = dh
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aK
	dj = m.G1
	if aK == 1 {
		goto bk
	}
	dk = 21592
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dj + dk
	hD = m.G35
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, dj+44210, b+208)
	a = m.M
	dl = 0
	ag = dl
	ah = g
	ai = b3
	aj = dl
	ak = dh
	goto d
bk:
	dk = 102944
	goto bl
bf:
	hI = m.G1
	Y = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Y == 0 {
		cK = hI + 102944
		cL = 1
		cM = dw
		goto w
	}
	hJ = m.G1
	aO = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aO == 0 {
		cK = hJ + 21592
		cL = 2
		cM = Y
		goto w
	}
	dx = 0
	hK = m.T0[by].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hL = Fn10500(m, hK, 3)
	a = m.M
	if !(dx <= hL) {
		aP = 0
		al = aO
		am = aP
		an = 268
		H = X
		ao = o
		ap = Y
		aq = dx
		ar = aP
		as = aP
		at = aP
		au = aP
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		c = aO
		p = Y
		K = X
		goto k
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dz
	if dz != 0 {
		c = aO
		p = Y
		K = X
		goto k
	}
	dA = aO
	dB = o
	dC = Y
	dD = X
	goto ad
X:
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	e = ef
	d = eg
	k = eh
	goto j
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d8 {
		goto ai
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d9
	if d9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	hZ = m.G1
	ea = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(h0)+112))
	Z = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if Z != 0 {
		goto bn
	}
	cH = hZ + 21592
	cI = ea
	cJ = 0
	goto y
aj:
	ag = c
	ah = h
	ai = p
	aj = 0
	ak = 269
	goto d
a5:
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if q != 0 {
		goto bm
	}
	goto aj
V:
	*(*int32)(unsafe.Add(a, uint32(cc))) = d4 + 1
	aR = d3
	aS = cc
	aT = d5
	goto W
bo:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < d0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = d0 + 1
bp:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d1 + 1
bq:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741824 <= d2 {
		aR = bC
		aS = cb
		aT = bB
		goto W
	}
	d3 = bC
	d4 = d2
	cc = cb
	d5 = bB
	goto V
U:
	if aQ < 4 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	hS = m.G1
	hT = m.G35
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, hS+102482, b+144)
	a = m.M
	goto aj
a4:
	dW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dW == 3 {
		goto bo
	}
	aQ = dW
	goto U
br:
	ca = 0
	dX = 269
	if aQ < ca {
		ag = c
		ah = h
		ai = p
		aj = ca
		ak = dX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aQ
	dY = m.G1
	if aQ == 1 {
		goto bs
	}
	dZ = 21592
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY + dZ
	hW = m.G35
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, dY+44210, b+160)
	a = m.M
	ag = c
	ah = h
	ai = p
	aj = ca
	ak = dX
	goto d
bs:
	dZ = 102944
	goto bt
bn:
	h1 = m.G1
	aa = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aa == 0 {
		cH = h1 + 102944
		cI = ea
		cJ = 1
		goto y
	}
	h2 = m.G1
	aU = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aU == 0 {
		cH = h2 + 21592
		cI = aa
		cJ = 2
		goto y
	}
	eb = 0
	h3 = m.T0[bD].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	h4 = Fn10500(m, h3, 3)
	a = m.M
	if !(eb <= h4) {
		cd = 0
		al = Z
		am = cd
		an = 269
		H = aU
		ao = q
		ap = aa
		aq = p
		ar = c
		as = eb
		at = cd
		au = cd
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ec {
		e = aa
		d = aU
		k = Z
		goto j
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ed
	if ed != 0 {
		e = aa
		d = aU
		k = Z
		goto j
	}
	ee = q
	ef = aa
	eg = aU
	eh = Z
	goto X
a8:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ek <= el {
		en = el
		goto R
	}
	cF = 270
	cG = ek
	goto z
ak:
	ba = c
	bb = gs
	bc = k
	bd = e
	be = gt
	bf = d
	bg = gu
	goto e
A:
	ba = c
	bb = cD
	bc = k
	bd = e
	be = cE
	bf = d
	bg = 0
	goto e
B:
	cO = cA
	cP = cC
	cQ = cB
	cR = k
	cS = c
	cT = e
	cU = d
	goto O
C:
	gq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gq {
		goto al
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gr
	if gr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	jo = Fn10502(m)
	a = m.M
	if jo != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	jp = m.G1
	jq = m.G35
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, jp+44210, b+128)
	a = m.M
bu:
	cA = 271
	cB = cz
	cC = ab
	goto B
D:
	gn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gn {
		goto am
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gp
	if gp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	jj = Fn10502(m)
	a = m.M
	if jj != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	jk = m.G1
	jl = m.G35
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, jk+44210, b+80)
	a = m.M
bv:
	U = 0
	av = l
	aw = 272
	V = cu
	ax = w
	ay = c
	az = e
	aA = d
	aB = v
	W = ad
	goto i
E:
	gk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gk {
		goto an
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gl
	if gl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	gm = 274
	je = Fn10502(m)
	a = m.M
	if je == 0 {
		goto bw
	}
	cA = gm
	cB = bU
	cC = P
	goto B
f:
	i5 = m.G23
	if n == i5 {
		goto ao
	}
	i6 = m.G24
	if n == i6 {
		goto ao
	}
	i7 = m.G5
	if n != i7 {
		goto bx
	}
ao:
	i8 = m.G23
	ge = base.B2i32(n == i8)
by:
	if ge == 0 {
		goto bz
	}
	G = n
F:
	bT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bT != 0 {
		goto bA
	}
	y = c
	z = T
	A = e
	B = G
	C = 277
	D = d
	E = x
	goto a
ap:
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	T = f9
	x = gb
	n = gc
	goto f
aX:
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fz {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fz + 1
bB:
	fA = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	fB = 0
	f = m.Env.PyObject_VectorcallMethod(m, iN, b+296, int32(-2147483646), fB)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto aq
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if f != 0 {
		goto bC
	}
	cF = 274
	cG = fB
	goto z
aZ:
	et = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ib = m.G29
	if et == ib {
		goto bD
	}
	ic = m.G12
	if et != ic {
		goto bE
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eu != 3 {
		aV = eu
		goto ar
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ew {
		ce = ev
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ew + 1
	id = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = id
bF:
	bF = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ex {
		ey = ce
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ex + 1
	ie = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ey = ie
bG:
	cf = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ez <= 1073741823 {
		eH = ez
		ci = cf
		eI = bE
		eJ = bF
		goto as
	}
	aW = cf
	aX = bE
	aY = bF
at:
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eK {
		l = aW
		v = aX
		w = aY
		goto l
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eL
	if eL == 0 {
		eS = i
		eT = aW
		eU = aX
		eV = aY
		goto au
	}
	l = aW
	v = aX
	w = aY
l:
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eW {
		goto av
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eX
	if eX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eY + 1
bH:
	eZ = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l
	j = m.Env.PyObject_VectorcallMethod(m, iu, b+296, int32(-2147483646), int32(0))
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e0 {
		goto aw
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e1
	if e1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	if j != 0 {
		goto bI
	}
	y = c
	z = w
	A = e
	B = l
	C = 272
	D = d
	E = v
	goto a
au:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	l = eT
	v = eU
	w = eV
	goto l
bJ:
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eM {
		goto ax
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eN
	if eN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(io)+112))
	ab = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ab != 0 {
		goto bK
	}
	eO = 0
	cx = in + 21592
	cy = eO
	cz = eO
	goto C
ay:
	cD = i
	cE = 271
	goto A
bE:
	r = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if r != 0 {
		goto bJ
	}
	goto ay
as:
	*(*int32)(unsafe.Add(a, uint32(ci))) = eH + 1
	aW = ci
	aX = eI
	aY = eJ
	goto at
bL:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eE {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eE + 1
bM:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eF {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eF + 1
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= eG {
		aW = ch
		aX = bG
		aY = bH
		goto at
	}
	eH = eG
	ci = ch
	eI = bG
	eJ = bH
	goto as
ar:
	if aV < 4 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	ig = m.G1
	ih = m.G35
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, ig+102482, b+96)
	a = m.M
	goto ay
bD:
	eA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eA == 3 {
		goto bL
	}
	aV = eA
	goto ar
bO:
	cg = 0
	eB = 271
	if aV < cg {
		gs = i
		gt = eB
		gu = cg
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	eC = m.G1
	if aV == 1 {
		goto bP
	}
	eD = 21592
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eC + eD
	ik = m.G35
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, eC+44210, b+112)
	a = m.M
	ba = c
	bb = i
	bc = k
	bd = e
	be = eB
	bf = d
	bg = cg
	goto e
bP:
	eD = 102944
	goto bQ
bK:
	ip = m.G1
	ac = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ac == 0 {
		cx = ip + 102944
		cy = 1
		cz = 0
		goto C
	}
	iq = m.G1
	aZ = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aZ == 0 {
		cx = iq + 21592
		cy = 2
		cz = ac
		goto C
	}
	eP = 0
	ir = m.T0[bI].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	is = Fn10500(m, ir, 3)
	a = m.M
	if !(eP <= is) {
		al = aZ
		am = eP
		an = 271
		H = ab
		ao = r
		ap = ac
		aq = k
		ar = c
		as = e
		at = d
		au = 0
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eQ {
		l = aZ
		v = ab
		w = ac
		goto l
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eR
	if eR != 0 {
		l = aZ
		v = ab
		w = ac
		goto l
	}
	eS = r
	eT = aZ
	eU = ab
	eV = ac
	goto au
bI:
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iv = m.G29
	if e2 == iv {
		goto bR
	}
	iw = m.G12
	if e2 != iw {
		goto bS
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e3 != 3 {
		a0 = e3
		goto az
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e5 {
		cj = e4
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e5 + 1
	ix = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = ix
bT:
	bK = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e6 {
		e7 = cj
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e6 + 1
	iy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e7 = iy
bU:
	ck = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if e8 <= 1073741823 {
		ff = bK
		fg = e8
		fh = bJ
		cm = ck
		goto aA
	}
	a1 = bK
	a2 = bJ
	a3 = ck
aB:
	fi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fi {
		L = a1
		N = a2
		O = a3
		goto m
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fj
	if fj == 0 {
		fp = j
		fq = a1
		fr = a2
		fs = a3
		goto aC
	}
	L = a1
	N = a2
	O = a3
m:
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ft {
		goto aD
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fu
	if fu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	fv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fv {
		goto aE
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fw
	if fw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aE:
	fx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fx {
		T = L
		x = v
		n = O
		goto f
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fy
	if fy == 0 {
		f9 = L
		ga = l
		gb = v
		gc = O
		goto ap
	}
	T = L
	x = v
	n = O
	goto f
aC:
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
	L = fq
	N = fr
	O = fs
	goto m
bV:
	fk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fk {
		goto aF
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fl
	if fl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(iH)+112))
	ad = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ad != 0 {
		goto bW
	}
	fm = 0
	cu = fm
	cv = iG + 21592
	cw = fm
	goto D
aG:
	bh = c
	bi = j
	bj = w
	bk = e
	bl = l
	bm = 272
	bn = d
	bo = v
	goto x
bS:
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto bV
	}
	goto aG
aA:
	*(*int32)(unsafe.Add(a, uint32(cm))) = fg + 1
	a1 = ff
	a2 = fh
	a3 = cm
	goto aB
bX:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fc {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fc + 1
bY:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fd {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fd + 1
bZ:
	cl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	fe = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= fe {
		a1 = bM
		a2 = bL
		a3 = cl
		goto aB
	}
	ff = bM
	fg = fe
	fh = bL
	cm = cl
	goto aA
az:
	if a0 < 4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	iz = m.G1
	iA = m.G35
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+102482, b+48)
	a = m.M
	goto aG
bR:
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e9 == 3 {
		goto bX
	}
	a0 = e9
	goto az
b0:
	if a0 < 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fa = m.G1
	if a0 == 1 {
		goto b2
	}
	fb = 21592
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fa + fb
	iD = m.G35
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, fa+44210, b+64)
	a = m.M
b1:
	bh = c
	bi = j
	bj = w
	bk = e
	bl = l
	bm = 272
	bn = d
	bo = v
	goto x
b2:
	fb = 102944
	goto b3
bW:
	iI = m.G1
	ae = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ae == 0 {
		cu = 0
		cv = iI + 102944
		cw = 1
		goto D
	}
	iJ = m.G1
	a4 = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if a4 == 0 {
		cu = ae
		cv = iJ + 21592
		cw = 2
		goto D
	}
	iK = m.T0[bN].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	iL = Fn10500(m, iK, 3)
	a = m.M
	if !(0 <= iL) {
		al = ad
		am = v
		an = 272
		H = a4
		ao = s
		ap = ae
		aq = w
		ar = c
		as = e
		at = d
		au = l
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fn {
		L = ae
		N = ad
		O = a4
		goto m
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fo
	if fo != 0 {
		L = ae
		N = ad
		O = a4
		goto m
	}
	fp = s
	fq = ae
	fr = ad
	fs = a4
	goto aC
bC:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iO = m.G29
	if fE == iO {
		goto b4
	}
	iP = m.G12
	if fE != iP {
		goto b5
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fF != 3 {
		a5 = fF
		goto aH
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fH {
		cn = fG
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fH + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cn = iQ
b6:
	bP = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fI {
		fJ = cn
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fI + 1
	iR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fJ = iR
b7:
	co = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(co)))
	if fK <= 1073741823 {
		fS = bP
		fT = fK
		fU = bO
		cr = co
		goto aI
	}
	a6 = bP
	a7 = bO
	a8 = co
aJ:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fV {
		Q = a6
		R = a7
		S = a8
		goto n
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fW
	if fW == 0 {
		f3 = f
		f4 = a6
		f5 = a7
		f6 = a8
		goto aK
	}
	Q = a6
	R = a7
	S = a8
n:
	f7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f7 {
		T = Q
		x = R
		n = S
		goto f
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f8
	if f8 != 0 {
		T = Q
		x = R
		n = S
		goto f
	}
	f9 = Q
	ga = k
	gb = R
	gc = S
	goto ap
aK:
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
	Q = f4
	R = f5
	S = f6
	goto n
b5:
	t = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if t != 0 {
		goto b8
	}
	cD = f
	cE = 274
	goto A
aI:
	*(*int32)(unsafe.Add(a, uint32(cr))) = fT + 1
	a6 = fS
	a7 = fU
	a8 = cr
	goto aJ
b9:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fP + 1
ca:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fQ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fQ + 1
cb:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741824 <= fR {
		a6 = bR
		a7 = bQ
		a8 = cq
		goto aJ
	}
	fS = bR
	fT = fR
	fU = bQ
	cr = cq
	goto aI
aH:
	if a5 < 4 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iS = m.G1
	iT = m.G35
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+102482, b)
	a = m.M
	cD = f
	cE = 274
	goto A
b4:
	fL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fL == 3 {
		goto b9
	}
	a5 = fL
	goto aH
cc:
	cp = 0
	fM = 274
	if a5 < cp {
		gs = f
		gt = fM
		gu = cp
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	fN = m.G1
	if a5 == 1 {
		goto cd
	}
	fO = 21592
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fN + fO
	iW = m.G35
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fN+44210, b+16)
	a = m.M
	ba = c
	bb = f
	bc = k
	bd = e
	be = fM
	bf = d
	bg = cp
	goto e
cd:
	fO = 102944
	goto ce
b8:
	fX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fX {
		goto aL
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fY
	if fY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aL:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(i0)+112))
	P = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if P == 0 {
		fZ = 0
		bU = fZ
		cs = iZ + 21592
		ct = fZ
		goto E
	}
	i1 = m.G1
	af = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if af == 0 {
		bU = 0
		cs = i1 + 102944
		ct = 1
		goto E
	}
	i2 = m.G1
	a9 = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if a9 == 0 {
		bU = af
		cs = i2 + 21592
		ct = 2
		goto E
	}
	f0 = 0
	i3 = m.T0[bS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	i4 = Fn10500(m, i3, 3)
	a = m.M
	if !(f0 <= i4) {
		al = a9
		am = f0
		an = 274
		H = P
		ao = t
		ap = af
		aq = k
		ar = c
		as = e
		at = d
		au = 0
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f1 {
		Q = af
		R = P
		S = a9
		goto n
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f2
	if f2 != 0 {
		Q = af
		R = P
		S = a9
		goto n
	}
	f3 = t
	f4 = af
	f5 = P
	f6 = a9
	goto aK
bx:
	gd = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= gd {
		ge = gd
		goto by
	}
	y = c
	z = T
	A = e
	B = n
	C = 275
	D = d
	E = x
	goto a
bz:
	i9 = m.G5
	gf = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < gf {
		goto cf
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = gf + 1
cf:
	gg = *(*int32)(unsafe.Add(a, uint32(n)))
	jb = m.G5
	if 1073741823 < gg {
		G = jb
		goto F
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gh
	jc = m.G5
	if gh != 0 {
		G = jc
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	jd = m.G5
	G = jd
	goto F
bA:
	gi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gi {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gi + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = x
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gj + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = G
	aC = c
	aD = bT
	aE = T
	aF = e
	aG = G
	aH = d
	aI = x
	goto J
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	jf = m.G1
	jg = m.G35
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, jf+44210, b+32)
	a = m.M
	cA = gm
	cB = bU
	cC = P
	goto B
}
func Fn10525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hd, b, bR, he, c4, bS, bT, c5, bU, c6, bV, c7, bW, hf, hg, c8 int32
	var hh, c9, hi, da, bX, db, hj, dc, hk, dd, bY, de, a4, df, bZ, hl int32
	var a5, hm, hn, ho, a6, dg, dh, b0, a7, di, dj, a8, dk, b1, b2, b3 int32
	var dl, hp, dm, hq, dn, do, hr, dp, hs, dq, dr, a9, ds, g, l, b4 int32
	var i, dt, du, dv, ht, b5, hu, ao, dw, T, hv, dx, dy, dz, hw, hx int32
	var hy, ba, dA, dB, bb, dC, dD, bc, dE, dF, dG, dH, hz, hA, hB, dI int32
	var n, hC, hD, b6, b7, dJ, dK, dL, dM, U, dN, ap, dO, d, dP, dQ int32
	var dR, dS, dT, hE, hF, dU, dV, bd, dW, hG, b8, be, dX, hH, dY, b9 int32
	var dZ, d0, aq, hI, hJ, hK, hL, ca, d1, d2, d3, hM, hN, hO, bf, d4 int32
	var bg, d5, cb, d6, d7, d8, cc, d9, ar, as, at, ea, eb, h, ec, ed int32
	var hP, hQ, bh, V, ee, hR, W, hS, au, ef, hT, hU, cd, eg, eh, ei int32
	var ej, ek, el, X, e, j, em, en, eo, ep, hV, hW, ce, eq, hX, hY int32
	var bi, hZ, er, h0, es, h1, k, et, h2, cf, h3, av, eu, ev, h4, h5 int32
	var h6, ew, o, h7, h8, cg, ch, ex, ey, ez, eA, eB, eC, Y, aw, c int32
	var eD, eE, eF, eG, bj, eH, h9, ia, eI, eJ, bk, eK, ib, ci, bl, eL int32
	var ic, cj, bm, eM, id, ck, bn, eN, ie, cl, bo, eO, ig, eP, cm, eQ int32
	var eR, ax, ih, ii, ij, ik, eS, eT, eU, il, im, in, bp, eV, bq, eW int32
	var br, eX, bs, eY, bt, eZ, cn, e0, e1, e2, e3, e4, co, e5, e6, ay int32
	var az, aA, aB, aC, aD, e7, e8, f, e9, fa, io, ip, F, Z, aE, iq int32
	var cp, p, ir, x, fb, fc, fd, fe, is, G, it, aa, iu, aF, iv, iw int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, y, z, A, B, H, C, fo int32
	var fp, fq, fr, ix, iy, iz, iA, fs, ft, fu, iB, iC, cq, fv, iD, iE int32
	var bu, iF, fw, iG, fx, iH, I, iI, iJ, cr, fy, iK, iL, bv, iM, fz int32
	var iN, fA, iO, J, iP, iQ, cs, fB, iR, iS, bw, iT, fC, iU, fD, iV int32
	var K, iW, iX, ct, fE, iY, iZ, bx, i0, fF, i1, fG, i2, L, i3, i4 int32
	var cu, fH, i5, i6, by, i7, fI, i8, fJ, i9, q, r, s, t, u, fK int32
	var ja, cv, jb, aG, fL, fM, jc, jd, je, fN, v, jf, jg, cw, cx, fO int32
	var fP, fQ, fR, fS, fT, aH, ab, ac, fU, fV, fW, fX, fY, jh, ji, aI int32
	var aJ, fZ, f0, cy, cz, f1, f2, bz, N, bA, D, w, f3, f4, f5, f6 int32
	var f7, f8, jj, f9, jk, ga, jl, jm, gb, gc, cA, bB, bC, bD, bE, bF int32
	var bG, bH, aK, aL, aM, aN, aO, aP, gd, ge, jn, jo, jp, jq, jr, bI int32
	var gf, bJ, gg, gh, gi, gj, gk, gl, gm, gn, gp, cB, cC, cD, gq, gr int32
	var js, jt, ju, jv, jw, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, aQ int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aR, gs, gt, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, ad, ae, af, ag, ah, gG, gH, gI, gJ, gK, gL, gM, O int32
	var P, ai, Q, gN, E, cY, cZ, aj, c0, ak, a2, al, am, an, gO, gP int32
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, c1, c2, c3, bK, bL, bM int32
	var g0, g1, R, S, g2, g3, bN, g4, g5, bO, g6, g7, bP, g8, g9, bQ int32
	var ha, hb, a3 int32
	var hc, jx, jy int64
	_, _, _, _, _, _, _, _, _ = ho, hv, hy, hL, hO, ik, in, jr, jw
	hd = m.G0
	b = hd - 208
	m.G0 = b
	hc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hc
	bR = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = he
	jx = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jy
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS < 0 {
		goto l
	}
	if bS == 0 {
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
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 51692
	hv = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aP
	}
	dx = T + 4913
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dx
	if l2 < 1 {
		goto aR
	}
	dy = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dy
	if l2 < 1 {
		goto aT
	}
	dz = T + 21592
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dz
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, T+102398, b)
	a = m.M
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto m
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dA {
		goto m
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dB
	if dB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bb == 0 {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dC {
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dD
	if dD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bc == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dE {
		goto o
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dF
	if dF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
o:
	dG = m.G1
	Fn10340(m, dG+51679, 447, dG+2409)
	a = m.M
	a3 = 0
d:
	m.G0 = b + 208
	return a3
e:
	if S == 0 {
		goto p
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g2 {
		goto p
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g3
	if g3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bN == 0 {
		goto q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g4 {
		goto q
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g5
	if g5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
q:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bO == 0 {
		goto r
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g6 {
		goto r
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g7
	if g7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bP == 0 {
		goto s
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < g8 {
		goto s
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = g9
	if g9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bQ == 0 {
		a3 = R
		goto d
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ha {
		a3 = R
		goto d
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hb
	if hb != 0 {
		a3 = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	a3 = R
	goto d
X:
	g0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g0 {
		R = bL
		S = bM
		goto e
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g1
	if g1 != 0 {
		R = bL
		S = bM
		goto e
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	R = bL
	S = bM
	goto e
Y:
	if c1 == 0 {
		R = c2
		S = c3
		goto e
	}
	bK = c1
	bL = c2
	bM = c3
	goto X
t:
	gO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gO {
		goto Z
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gP
	if gP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Z:
	if aj == 0 {
		goto u
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gQ {
		goto u
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gR
	if gR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
u:
	if al == 0 {
		goto v
	}
	gS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gS {
		goto v
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gT
	if gT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	if am == 0 {
		goto w
	}
	gU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gU {
		goto w
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gV
	if gV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	if an == 0 {
		goto x
	}
	gW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gW {
		goto x
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gX
	if gX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gY {
		goto y
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gZ
	if gZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	c1 = cY
	c2 = cZ
	c3 = c0
	goto Y
a:
	gN = m.G1
	Fn10340(m, gN+51679, ai, gN+2409)
	a = m.M
	E = 0
	if Q == E {
		c1 = O
		c2 = E
		c3 = P
		goto Y
	}
	cY = O
	cZ = E
	aj = E
	c0 = P
	ak = E
	a2 = Q
	al = E
	am = E
	an = E
	goto t
aa:
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	O = gI
	P = gK
	ai = gL
	Q = gM
	goto a
f:
	gG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gG {
		O = ad
		P = af
		ai = ag
		Q = ah
		goto a
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gH
	if gH != 0 {
		O = ad
		P = af
		ai = ag
		Q = ah
		goto a
	}
	gI = ad
	gJ = ae
	gK = af
	gL = ag
	gM = ah
	goto aa
ab:
	if a1 == 0 {
		goto z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gu {
		goto z
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gv
	if gv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
z:
	if aV == 0 {
		goto A
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gw {
		goto A
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gx
	if gx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gy {
		goto B
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gz
	if gz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	if a0 == 0 {
		goto C
	}
	gA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gA {
		goto C
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gB
	if gB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	if aS == 0 {
		goto D
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gC {
		goto D
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gD
	if gD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
D:
	if aU != 0 {
		goto aV
	}
	O = aT
	P = aW
	ai = aX
	Q = aY
	goto a
E:
	gs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gs {
		goto ac
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gt
	if gt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ac:
	aS = cW
	aT = cO
	aU = cP
	aV = cQ
	aW = cR
	aX = cS
	aY = cT
	aZ = cU
	a0 = cV
	a1 = cX
	goto ab
ad:
	aQ = 0
	if cN == aQ {
		aS = aQ
		aT = cF
		aU = aQ
		aV = cG
		aW = cH
		aX = cI
		aY = cJ
		aZ = cK
		a0 = cL
		a1 = cM
		goto ab
	}
	cO = cF
	cP = aQ
	cQ = cG
	cR = cH
	cS = cI
	cT = cJ
	cU = cK
	cV = cL
	cW = aQ
	cX = cM
	aR = cN
	goto E
F:
	gq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gq {
		goto ae
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gr
	if gr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	js = Fn10502(m)
	a = m.M
	if js != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cB
	jt = m.G1
	ju = m.G35
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, jt+44210, b+112)
	a = m.M
aW:
	cE = 0
	cF = i
	cG = 0
	cH = g
	cI = 469
	cJ = cE
	cK = cE
	cL = cE
	cM = V
	cN = cD
	goto ad
af:
	gp = m.G1
	Fn10340(m, gp+51679, gj, gp+2409)
	a = m.M
	cY = gg
	cZ = 0
	aj = gh
	c0 = gi
	ak = gk
	a2 = e
	al = gl
	am = gm
	an = gn
	goto t
ag:
	bJ = 0
	gg = k
	gh = bJ
	gi = j
	gj = 472
	gk = gf
	gl = bJ
	gm = bJ
	gn = bJ
	goto af
ah:
	gf = 0
	goto ag
g:
	ad = k
	ae = c
	af = j
	ag = bI
	ah = e
	goto f
b:
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gd {
		goto ai
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ge
	if ge != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	jn = Fn10502(m)
	a = m.M
	if jn != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	jo = m.G1
	jp = m.G35
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, jo+44210, b+64)
	a = m.M
aX:
	cF = k
	cG = aL
	cH = j
	cI = 472
	cJ = e
	cK = aN
	cL = aK
	cM = aP
	cN = Z
	goto ad
h:
	gg = H
	gh = bB
	gi = bH
	gj = bC
	gk = bD
	gl = bE
	gm = bF
	gn = bG
	goto af
aj:
	if fu != 0 {
		q = y
		r = z
		s = A
		t = B
		u = C
		goto i
	}
	iB = m.G5
	if C != iB {
		I = C
		goto G
	}
	iC = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[127])))
	fv = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fv {
		bu = cq
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fv + 1
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[127])))
	bu = iE
aY:
	iF = m.G5
	fw = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < fw {
		I = bu
		goto G
	}
	iG = m.G5
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = fx
	if fx != 0 {
		I = bu
		goto G
	}
	iH = m.G5
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
	I = bu
G:
	iI = m.G5
	if y != iI {
		J = y
		goto H
	}
	iJ = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[127])))
	fy = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fy {
		bv = cr
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fy + 1
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[127])))
	bv = iL
aZ:
	iM = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < fz {
		J = bv
		goto H
	}
	iN = m.G5
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = fA
	if fA != 0 {
		J = bv
		goto H
	}
	iO = m.G5
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
	J = bv
H:
	iP = m.G5
	if z != iP {
		K = z
		goto I
	}
	iQ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[127])))
	fB = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fB {
		bw = cs
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fB + 1
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[127])))
	bw = iS
a0:
	iT = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < fC {
		K = bw
		goto I
	}
	iU = m.G5
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = fD
	if fD != 0 {
		K = bw
		goto I
	}
	iV = m.G5
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
	K = bw
I:
	iW = m.G5
	if A != iW {
		L = A
		goto J
	}
	iX = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[127])))
	fE = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fE {
		bx = ct
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fE + 1
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[127])))
	bx = iZ
a1:
	i0 = m.G5
	fF = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < fF {
		L = bx
		goto J
	}
	i1 = m.G5
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = fG
	if fG != 0 {
		L = bx
		goto J
	}
	i2 = m.G5
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
	L = bx
J:
	i3 = m.G5
	if B != i3 {
		q = J
		r = K
		s = L
		t = B
		u = I
		goto i
	}
	i4 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[127])))
	fH = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fH {
		by = cu
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fH + 1
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[127])))
	by = i6
a2:
	i7 = m.G5
	fI = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < fI {
		q = J
		r = K
		s = L
		t = by
		u = I
		goto i
	}
	i8 = m.G5
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = fJ
	if fJ != 0 {
		q = J
		r = K
		s = L
		t = by
		u = I
		goto i
	}
	i9 = m.G5
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
	q = J
	r = K
	s = L
	t = by
	u = I
i:
	fK = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[125])))
	cv = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[128])))
	jb = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, ja, cv, jb)
	a = m.M
	if aG == 0 {
		goto a3
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fL {
		v = aG
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fL + 1
	v = aG
ak:
	jf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jg = m.G28
	if jf == jg {
		goto a4
	}
	fS = -2147483642
	fT = b + 176 | 4
	aH = v
	ab = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = Fn10330(m, aH, fT, fS)
	a = m.M
	if ab == 0 {
		goto K
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fU {
		goto K
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fV
	if fV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	fW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fW {
		goto al
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fX
	if fX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
al:
	if ac != 0 {
		goto a6
	}
	cA = 0
am:
	bB = q
	bC = 479
	bD = cA
	bE = r
	bF = s
	bG = t
	bH = u
	goto h
L:
	ft = m.G1
	Fn10340(m, ft+51679, 469, ft+2409)
	a = m.M
	bK = i
	bL = 0
	bM = g
	goto X
M:
	hC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hD = m.G28
	if hC == hD {
		goto a7
	}
	U = 0
	dN = b + 180
	ap = n
	dO = -2147483646
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	d = Fn10330(m, ap, dN, dO)
	a = m.M
	if U == 0 {
		goto N
	}
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dP {
		goto N
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ
	if dQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	dR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dR {
		goto an
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dS
	if dS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	if d == 0 {
		goto L
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hE = m.G29
	if dT == hE {
		goto a9
	}
	hF = m.G12
	if dT != hF {
		goto ba
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dU != 3 {
		aq = dU
		goto ao
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dW {
		b8 = dV
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dW + 1
	hG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = hG
bb:
	be = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dX {
		dY = b8
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dX + 1
	hH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dY = hH
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if dZ <= 1073741823 {
		d7 = bd
		d8 = dZ
		cc = b9
		d9 = be
		goto ap
	}
	ar = bd
	as = b9
	at = be
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		X = ar
		e = as
		j = at
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb == 0 {
		ei = ar
		ej = d
		ek = as
		el = at
		goto ar
	}
	X = ar
	e = as
	j = at
j:
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < em {
		goto as
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = en
	if en != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
as:
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eo {
		goto at
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ep
	if ep != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	hV = m.G5
	if X != hV {
		k = X
		goto O
	}
	hW = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[127])))
	eq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eq {
		bi = ce
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = eq + 1
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[127])))
	bi = hY
bd:
	hZ = m.G5
	er = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < er {
		k = bi
		goto O
	}
	h0 = m.G5
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = es
	if es != 0 {
		k = bi
		goto O
	}
	h1 = m.G5
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
	k = bi
O:
	et = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[125])))
	cf = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[129])))
	h3 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, h2, cf, h3)
	a = m.M
	if av == 0 {
		goto be
	}
	eu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eu {
		o = av
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eu + 1
	o = av
au:
	h7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h8 = m.G28
	if h7 == h8 {
		goto bf
	}
	eB = -2147483645
	eC = b + 176 | 4
	Y = 0
	aw = o
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Y
	c = Fn10330(m, aw, eC, eB)
	a = m.M
	if Y == 0 {
		goto P
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eD {
		goto P
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eE
	if eE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	eF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eF {
		goto av
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eG
	if eG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	bj = 0
	if c == bj {
		gf = bj
		goto ag
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h9 = m.G29
	if eH == h9 {
		goto bh
	}
	ia = m.G12
	if eH != ia {
		goto bi
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eI != 6 {
		ax = eI
		goto aw
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eK {
		ci = eJ
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eK + 1
	ib = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = ib
bj:
	bl = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eL {
		cj = ci
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eL + 1
	ic = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cj = ic
bk:
	bm = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eM {
		ck = cj
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eM + 1
	id = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = id
bl:
	bn = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eN {
		cl = ck
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eN + 1
	ie = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cl = ie
bm:
	bo = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eO {
		eP = cl
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = eO + 1
	ig = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eP = ig
bn:
	cm = *(*int32)(unsafe.Add(a, uint32(eP)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if eQ <= 1073741823 {
		e1 = bl
		e2 = eQ
		e3 = bn
		e4 = bo
		co = cm
		e5 = bm
		e6 = bk
		goto ax
	}
	ay = bl
	az = bn
	aA = bo
	aB = cm
	aC = bm
	aD = bk
ay:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		y = ay
		z = az
		A = aA
		B = aB
		H = aC
		C = aD
		goto k
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e8
	if e8 == 0 {
		fh = c
		fi = ay
		fj = az
		fk = aA
		fl = aB
		fm = aC
		fn = aD
		goto az
	}
	y = ay
	z = az
	A = aA
	B = aB
	H = aC
	C = aD
k:
	fo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	fq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fq {
		goto aB
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fr
	if fr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	ix = m.G23
	if l == ix {
		goto aC
	}
	iy = m.G24
	if l == iy {
		goto aC
	}
	iz = m.G5
	if l != iz {
		goto bo
	}
aC:
	iA = m.G23
	fu = base.B2i32(l == iA)
	goto aj
bp:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bq
	}
	hz = m.G17
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, dH, hA)
	a = m.M
	if hB == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dI = Fn10347(m, b5)
	a = m.M
	if dI == 0 {
		goto L
	}
	n = dI
	goto M
Q:
	i = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dt + 1
br:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = du + 1
bs:
	dv = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[125])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[126])))
	hu = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ht, b5, hu)
	a = m.M
	if ao == 0 {
		goto bp
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		n = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dw + 1
	n = ao
	goto M
T:
	b0 = 0
	switch l2 + -1 {
	case 0:
		b1 = b0
		b2 = b0
		goto aD
	case 1:
		dj = b0
		goto aE
	case 2:
		goto bt
	default:
		goto aO
	}
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a6 == 0 {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dg {
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dh
	if dh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto c
U:
	bW = 0
	hf = m.G1
	hg = Fn10470(m, l3, l1+l2<<2, b+176, bW, b+160, l2, bS, hf+51692, bW)
	a = m.M
	if hg < bW {
		goto l
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c8 != 0 {
		bX = c8
		goto bu
	}
	hh = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < c9 {
		goto bv
	}
	hi = m.G5
	*(*int32)(unsafe.Add(a, uint32(hi))) = c9 + 1
bv:
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = da
	bX = da
bu:
	db = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if db != 0 {
		bY = db
		goto bw
	}
	hj = m.G23
	dc = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < dc {
		goto bx
	}
	hk = m.G23
	*(*int32)(unsafe.Add(a, uint32(hk))) = dc + 1
bx:
	dd = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	bY = dd
bw:
	de = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if de != 0 {
		bZ = de
		goto by
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	df = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < df {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = df + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	bZ = a4
by:
	if l2 != 0 {
		g = bX
		l = bZ
		b4 = bY
		goto Q
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hl != 0 {
		g = bX
		l = bZ
		b4 = bY
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5 + 51692
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5 + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5 + 102944
	hm = m.G15
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, a5+102398, b+128)
	a = m.M
	goto l
V:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < c7 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = c7 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bV
	goto U
W:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c6 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c6 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU
	goto V
aN:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c5 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c5 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bT
	goto W
aD:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dl {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dl + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	if b1 != 0 {
		do = b1
		goto bE
	}
	hp = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < dm {
		goto bF
	}
	hq = m.G5
	*(*int32)(unsafe.Add(a, uint32(hq))) = dm + 1
bF:
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dn
	do = dn
bE:
	if b2 != 0 {
		dr = b2
		goto bG
	}
	hr = m.G23
	dp = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < dp {
		goto bH
	}
	hs = m.G23
	*(*int32)(unsafe.Add(a, uint32(hs))) = dp + 1
bH:
	dq = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dq
	dr = dq
bG:
	a9 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ds {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ds + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	g = do
	l = a9
	b4 = dr
	goto Q
aE:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dk {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dk + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a8
	b1 = a8
	b2 = dj
	goto aD
bt:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	di = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < di {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = di + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	dj = a7
	goto aE
aP:
	dx = T + 5666
	goto aQ
aR:
	dy = 1
	goto aS
aT:
	dz = T + 102944
	goto aU
a7:
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dJ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dJ + 1
bL:
	dK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dK {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dK + 1
bM:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto aF
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aF:
	U = b7
	dN = b + 176
	ap = b6
	dO = 3
	goto a8
ar:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	X = ei
	e = ek
	j = el
	goto j
bN:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto aG
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(hQ)+112))
	V = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if V != 0 {
		goto bO
	}
	ee = 0
	cB = hP + 21592
	cC = ee
	cD = ee
	goto F
aH:
	ad = i
	ae = d
	af = g
	ag = 469
	ah = 0
	goto f
ba:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto bN
	}
	goto aH
ap:
	*(*int32)(unsafe.Add(a, uint32(cc))) = d8 + 1
	ar = d7
	as = cc
	at = d9
	goto aq
bP:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d4 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = d4 + 1
bQ:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d5 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = d5 + 1
bR:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741824 <= d6 {
		ar = bf
		as = cb
		at = bg
		goto aq
	}
	d7 = bf
	d8 = d6
	cc = cb
	d9 = bg
	goto ap
ao:
	if aq < 4 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	hI = m.G1
	hJ = m.G35
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, hI+102482, b+80)
	a = m.M
	goto aH
a9:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d0 == 3 {
		goto bP
	}
	aq = d0
	goto ao
bS:
	ca = 0
	d1 = 469
	if aq < ca {
		ad = i
		ae = d
		af = g
		ag = d1
		ah = ca
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	d2 = m.G1
	if aq == 1 {
		goto bT
	}
	d3 = 21592
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d2 + d3
	hM = m.G35
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, d2+44210, b+96)
	a = m.M
	ad = i
	ae = d
	af = g
	ag = d1
	ah = ca
	goto f
bT:
	d3 = 102944
	goto bU
bO:
	hR = m.G1
	W = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W == 0 {
		cB = hR + 102944
		cC = 1
		cD = 0
		goto F
	}
	hS = m.G1
	au = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if au == 0 {
		cB = hS + 21592
		cC = 2
		cD = W
		goto F
	}
	ef = 0
	hT = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	hU = Fn10500(m, hT, 3)
	a = m.M
	if !(ef <= hU) {
		cd = 0
		cO = i
		cP = ef
		cQ = au
		cR = g
		cS = 469
		cT = cd
		cU = h
		cV = cd
		cW = cd
		cX = V
		aR = W
		goto E
	}
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		X = V
		e = au
		j = W
		goto j
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eh
	if eh != 0 {
		X = V
		e = au
		j = W
		goto j
	}
	ei = V
	ej = h
	ek = au
	el = W
	goto ar
be:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto bV
	}
	h4 = m.G17
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, ev, h5)
	a = m.M
	if h6 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	ew = Fn10347(m, cf)
	a = m.M
	if ew == 0 {
		goto ah
	}
	o = ew
	goto au
bf:
	cg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ex {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = ex + 1
bW:
	ey = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ey {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ey + 1
bX:
	ez = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ez {
		goto aI
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eA
	if eA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aI:
	eB = 4
	eC = b + 176
	Y = ch
	aw = cg
	goto bg
az:
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
	y = fi
	z = fj
	A = fk
	B = fl
	H = fm
	C = fn
	goto k
bi:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto bY
	}
	bI = 472
	goto g
ax:
	*(*int32)(unsafe.Add(a, uint32(co))) = e2 + 1
	ay = e1
	az = e3
	aA = e4
	aB = co
	aC = e5
	aD = e6
	goto ay
bZ:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = eV + 1
b0:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = eW + 1
b1:
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eX {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = eX + 1
b2:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = eY + 1
b3:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eZ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eZ + 1
b4:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741824 <= e0 {
		ay = bq
		az = bs
		aA = bt
		aB = cn
		aC = br
		aD = bp
		goto ay
	}
	e1 = bq
	e2 = e0
	e3 = bs
	e4 = bt
	co = cn
	e5 = br
	e6 = bp
	goto ax
aw:
	if ax < 7 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 6
	ih = m.G1
	ii = m.G35
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, ih+102482, b+32)
	a = m.M
	bI = 472
	goto g
bh:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eR == 6 {
		goto bZ
	}
	ax = eR
	goto aw
b5:
	eS = 472
	if ax < 0 {
		bI = eS
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	eT = m.G1
	if ax == 1 {
		goto b6
	}
	eU = 21592
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT + eU
	il = m.G35
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, eT+44210, b+48)
	a = m.M
	bI = eS
	goto g
b6:
	eU = 102944
	goto b7
bY:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto aJ
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ip)+112))
	Z = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if Z == 0 {
		aE = 0
		aK = aE
		aL = aE
		aM = io + 21592
		aN = aE
		aO = aE
		aP = aE
		goto b
	}
	iq = m.G1
	cp = 0
	p = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if p != 0 {
		goto b8
	}
	fb = 0
	fc = iq + 102944
	fd = 1
b9:
	fe = 0
	aK = cp
	aL = fb
	aM = fc
	aN = fe
	aO = fd
	aP = fe
	goto b
ca:
	is = m.G1
	G = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if G != 0 {
		goto cb
	}
	aK = cp
	aL = p
	aM = is + 21592
	aN = 0
	aO = 3
	aP = x
	goto b
b8:
	ir = m.G1
	x = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x != 0 {
		goto ca
	}
	fb = p
	fc = ir + 21592
	fd = 2
	goto b9
cb:
	it = m.G1
	aa = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aa == 0 {
		aK = cp
		aL = p
		aM = it + 21592
		aN = G
		aO = 4
		aP = x
		goto b
	}
	iu = m.G1
	aF = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aF == 0 {
		aK = aa
		aL = p
		aM = iu + 21592
		aN = G
		aO = 5
		aP = x
		goto b
	}
	iv = m.T0[F].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	iw = Fn10500(m, iv, 6)
	a = m.M
	if !(0 <= iw) {
		cO = k
		cP = f
		cQ = p
		cR = j
		cS = 472
		cT = e
		cU = G
		cV = aa
		cW = aF
		cX = x
		aR = Z
		goto E
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ff {
		y = p
		z = G
		A = aa
		B = aF
		H = x
		C = Z
		goto k
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fg
	if fg != 0 {
		y = p
		z = G
		A = aa
		B = aF
		H = x
		C = Z
		goto k
	}
	fh = f
	fi = p
	fj = G
	fk = aa
	fl = aF
	fm = x
	fn = Z
	goto az
bo:
	fs = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= fs {
		fu = fs
		goto aj
	}
	bB = y
	bC = 473
	bD = 0
	bE = z
	bF = A
	bG = B
	bH = C
	goto h
a3:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto cc
	}
	jc = m.G17
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, fM, jd)
	a = m.M
	if je == 0 {
		cA = bj
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	fN = Fn10347(m, cv)
	a = m.M
	if fN == 0 {
		cA = bj
		goto am
	}
	v = fN
	goto ak
a4:
	cw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fO {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fO + 1
cd:
	fP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fP {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fP + 1
ce:
	fQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fQ {
		goto aK
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fR
	if fR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aK:
	fS = 7
	fT = b + 176
	aH = cw
	ab = cx
	goto a5
a6:
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fY {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fY + 1
cf:
	jh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ji = m.G28
	if jh == ji {
		goto cg
	}
	bz = -2147483647
	N = e
	bA = b + 180
	D = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	w = Fn10330(m, N, bA, bz)
	a = m.M
	if D == 0 {
		goto S
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f3 {
		goto S
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f4
	if f4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	f5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f5 {
		goto aL
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f6
	if f6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	if w != 0 {
		goto ch
	}
	bB = q
	bC = 480
	bD = ac
	bE = r
	bF = s
	bG = t
	bH = u
	goto h
cg:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fZ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fZ + 1
ci:
	f0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = f0 + 1
cj:
	cy = 2
	cz = b + 176
	f1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f1 {
		bz = cy
		N = aI
		bA = cz
		D = aJ
		goto R
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f2
	if f2 != 0 {
		bz = cy
		N = aI
		bA = cz
		D = aJ
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bz = cy
	N = aI
	bA = cz
	D = aJ
	goto R
ch:
	f7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f7 {
		goto aM
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f8
	if f8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	jj = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[130])))
	jk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(jk)+76))
	if ga == 0 {
		goto ck
	}
	jl = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, w, f9, l)
	a = m.M
	gb = jl
cl:
	if 0 <= gb {
		goto cm
	}
	bB = q
	bC = 481
	bD = w
	bE = r
	bF = s
	bG = t
	bH = u
	goto h
ck:
	jm = m.Env.PyObject_SetAttr(m, w, f9, l)
	a = m.M
	gb = jm
	goto cl
cm:
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gc + 1
cn:
	cY = H
	cZ = w
	aj = q
	c0 = u
	ak = w
	a2 = e
	al = r
	am = s
	an = t
	goto t
aV:
	gE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if !(gE <= 1073741823) {
		O = aT
		P = aW
		ai = aX
		Q = aY
		goto a
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gF
	if gF != 0 {
		O = aT
		P = aW
		ai = aX
		Q = aY
		goto a
	}
	gI = aT
	gJ = aU
	gK = aW
	gL = aX
	gM = aY
	goto aa
}
