//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p28"
	"unsafe"
)

func Fn6718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iQ, b, da, iR, b2, b3, db, b4, dc, iS, iT, dd, iU, de, iV, df int32
	var b5, iW, bo, iX, iY, iZ, bp, dg, dh, bq, di, b6, b7, dj, i0, dk int32
	var i1, dl, j, f, dm, br, d, aF, i2, dn, do, dp, i3, i4, i5, bs int32
	var dq, dr, ds, i6, dt, i7, du, i8, i9, aa, ja, dv, jb, dw, jc, jd int32
	var ab, je, dx, b8, bt, jf, jg, jh, dy, z, dz, dA, ji, dB, jj, dC int32
	var jk, jl, ao, jm, dD, bu, jn, jo, jp, dE, ac, dF, dG, jq, jr, dH int32
	var js, jt, dI, dJ, dK, dL, dM, A, dN, dO, aT, dP, dQ, dR, dS, dT int32
	var bv, dU, ju, jv, dV, dW, jw, jx, dX, jy, dY, jz, jA, b9, jB, jC int32
	var dZ, jD, d0, jE, h, d1, ca, jF, jG, aG, d2, d3, g, d4, d5, d6 int32
	var jH, bw, cb, d7, d8, jI, d9, ea, bx, B, C, cc, eb, jJ, i, ec int32
	var ed, jK, jL, ee, ef, by, eg, jM, eh, cd, ei, ej, aU, jN, jO, jP int32
	var jQ, ek, el, em, jR, jS, jT, bz, en, ce, eo, ep, cf, eq, aV, aW int32
	var er, es, o, et, eu, jU, cg, ap, aX, jV, jW, ev, ew, ex, ey, ez int32
	var c, e, eA, eB, eC, eD, jX, aY, jY, jZ, ch, j0, j1, j2, j3, eE int32
	var D, j4, j5, j6, j7, j8, ci, eF, eG, eH, eI, E, eJ, j9, aZ, ka int32
	var kb, cj, kc, kd, ke, kf, eK, F, kg, kh, ki, kj, kk, ck, eL, eM int32
	var eN, eO, kl, km, kn, eP, ko, eQ, kp, kq, a0, kr, ks, kt, t, eR int32
	var eS, eT, eU, ku, kv, kw, kx, G, eV, eW, ky, cl, eX, bA, kz, kA int32
	var kB, eY, p, eZ, e0, e1, kC, cm, kD, a1, e2, e3, kE, kF, kG, e4 int32
	var aq, cn, co, aH, e5, e6, kH, bB, kI, kJ, kK, e7, ad, e8, e9, kL int32
	var kM, fa, kN, kO, fb, fc, fd, fe, ff, H, fg, fh, fi, fj, fk, bC int32
	var fl, kP, kQ, cp, kR, kS, kT, kU, fm, I, kV, kW, kX, kY, kZ, cq int32
	var fn, fo, fp, fq, k0, k1, k2, fr, k3, fs, k4, k5, u, ft, fu, fv int32
	var fw, k6, k7, k8, k9, J, fx, fy, la, cr, fz, bD, lb, lc, ld, fA int32
	var q, fB, fC, fD, le, fE, fF, fG, bE, lf, lg, fH, fI, fJ, cs, lh int32
	var li, lj, lk, ll, a2, lm, ln, ct, lo, lp, lq, lr, fK, K, ls, lt int32
	var lu, lv, lw, cu, fL, fM, fN, fO, lx, ly, lz, fP, lA, fQ, lB, lC int32
	var v, fR, fS, fT, fU, lD, lE, lF, lG, L, fV, fW, lH, cv, fX, bF int32
	var lI, lJ, lK, fY, r, fZ, f0, f1, lL, cw, lM, a3, f2, f3, lN, lO int32
	var lP, f4, ar, cx, cy, aI, f5, f6, lQ, bG, lR, lS, lT, f7, ae, f8 int32
	var f9, lU, lV, ga, lW, lX, gb, gc, gd, ge, gf, N, gg, gh, gi, gj int32
	var gk, bH, gl, lY, lZ, l4, gm, l5, gn, l6, l7, as, gp, gq, gr, gs int32
	var l8, l9, ma, mb, gt, gu, mc, gv, md, gw, me, mf, w, gx, gy, gz int32
	var gA, mg, mh, mi, mj, O, gB, gC, mk, cz, gD, bI, ml, mm, mn, gE int32
	var P, gF, gG, mo, gH, cA, bJ, mp, mq, mr, gI, af, ms, mt, gJ, mu int32
	var mv, gK, gL, gM, gN, gO, Q, gP, gQ, gR, gS, gT, bK, gU, mw, mx int32
	var gV, gW, gX, my, gY, mz, gZ, mA, mB, x, g0, g1, g2, g3, mC, mD int32
	var mE, mF, k, g4, g5, g6, mG, mH, g7, g8, g9, mI, cB, bL, ha, s int32
	var hb, bM, hc, mJ, mK, hd, he, hf, hg, hh, cC, at, mL, mM, ag, hi int32
	var hj, hk, hl, mN, mO, hm, mP, mQ, hn, ho, hp, hq, hr, R, hs, ht int32
	var hu, hv, hw, bN, hx, mR, mS, hy, hz, hA, hB, hC, bO, bP, hD, hE int32
	var hF, S, T, U, V, hG, hH, a4, hI, hJ, hK, cD, cE, cF, cG, W int32
	var X, Y, cH, hL, hM, hN, cI, cJ, l, n, hO, mT, mU, cK, cL, cM int32
	var hP, hQ, mV, cN, mW, a5, hR, hS, mX, mY, mZ, hT, Z, m0, m1, cO int32
	var cP, hU, hV, hW, hX, a6, aJ, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, m2, h8, h9, m3, m4, m5, cQ, bQ, bR, bS, bT, ia, ib, ic, id int32
	var ie, ig, ih, ii, y, ah, ai, aj, ak, al, am, an, ij, ik, a7, cR int32
	var cS, cT, cU, cV, cW, cX, aK, aL, aM, aN, aO, aP, aQ, aR, aS, il int32
	var im, a8, a9, ba, bb, bc, bd, be, bf, au, av, aw, ax, ay, az, aA int32
	var aB, in, io, bU, bV, bW, bX, bY, aC, aD, ip, iq, ir, is, it, cY int32
	var cZ, c0, iu, iv, iw, ix, iy, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var iz, bg, bh, aE, bi, bZ, bj, bk, bl, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, iJ, iK, iL, b0, iM, iN, b1, iO, iP, bm, bn int32
	var m6 int64
	_, _, _, _, _, _ = iZ, i2, i5, jQ, jT, m5
	iQ = m.G0
	b = iQ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	da = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iR
	m6 = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = m6
	if l3 == 0 {
		goto U
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b2 < 0 {
		goto t
	}
	if b2 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto bI
	default:
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 50361
	i2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bK
	}
	dn = aF + 7248
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	if l2 < 1 {
		goto bM
	}
	do = 2
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	if l2 < 1 {
		goto bO
	}
	dp = aF + 24961
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dp
	i3 = m.G10
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, aF+94797, b)
	a = m.M
g:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs == 0 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dq {
		goto u
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dr
	if dr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
u:
	ds = m.G1
	Fn6578(m, ds+50341, 420, ds+2443)
	a = m.M
	bm = b
	bn = 0
h:
	m.G0 = bm + 144
	return bn
X:
	if bk == 0 {
		goto v
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iA {
		goto v
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iB
	if iB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
v:
	if bl == 0 {
		goto w
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iC {
		goto w
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iD
	if iD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
w:
	if bi == 0 {
		goto x
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iE {
		goto x
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iF
	if iF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
x:
	if bg == 0 {
		goto y
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iG {
		goto y
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iH
	if iH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	if bh == 0 {
		goto z
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iI {
		goto z
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iJ
	if iJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
z:
	iK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iK {
		goto Y
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iL
	if iL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if b0 == 0 {
		goto A
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iM {
		goto A
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iN
	if iN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
A:
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)+116))
	if b1 == 0 {
		bm = aE
		bn = bj
		goto h
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iO {
		bm = aE
		bn = bj
		goto h
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iP
	if iP != 0 {
		bm = aE
		bn = bj
		goto h
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	bm = aE
	bn = bj
	goto h
B:
	iz = m.G1
	Fn6578(m, iz+50341, c8, iz+2443)
	a = m.M
	bg = c1
	bh = c2
	aE = c3
	bi = c4
	bZ = c5
	bj = c6
	bk = c7
	bl = c9
	goto X
Z:
	iy = 0
	c1 = iy
	c2 = iy
	c3 = b
	c4 = iu
	c5 = iv
	c6 = br
	c7 = d
	c8 = iw
	c9 = ix
	goto B
C:
	iu = 0
	iv = cY
	iw = cZ
	ix = c0
	goto Z
aa:
	cY = j
	cZ = it
	c0 = 0
	goto C
bQ:
	i6 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[2])))
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if du == 0 {
		goto bR
	}
	i8 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, d, dt)
	a = m.M
	aa = i8
bS:
	if aa != 0 {
		goto bT
	}
	it = 424
	goto aa
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dm + 1
bU:
	br = 0
	d = m.Env.PyList_New(m, br)
	a = m.M
	if d != 0 {
		goto bQ
	}
	it = 423
	goto aa
U:
	switch l2 + -1 {
	case 0:
		b6 = 0
		goto ab
	case 1:
		goto bV
	default:
		goto bJ
	}
t:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp == 0 {
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dg {
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dh
	if dh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto g
V:
	iS = m.G1
	iT = Fn6669(m, l3, l1+l2<<2, b+120, b+112, l2, b2, iS+50361)
	a = m.M
	if iT < 0 {
		goto t
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dd != 0 {
		b5 = dd
		goto bW
	}
	iU = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < de {
		goto bX
	}
	iV = m.G5
	*(*int32)(unsafe.Add(a, uint32(iV))) = de + 1
bX:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = df
	b5 = df
bW:
	if l2 != 0 {
		j = b5
		goto i
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if iW != 0 {
		j = b5
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo + 50361
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo + 95378
	iX = m.G10
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, bo+94797, b+80)
	a = m.M
	goto t
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dc {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dc + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	goto V
bI:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < db {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = db + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	goto W
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dj {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dj + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	if b6 != 0 {
		j = b6
		goto i
	}
	i0 = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < dk {
		goto b1
	}
	i1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i1))) = dk + 1
b1:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	j = dl
	goto i
bV:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < di {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = di + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	b6 = bq
	goto ab
bK:
	dn = aF + 7675
	goto bL
bM:
	do = 1
	goto bN
bO:
	dp = aF + 95378
	goto bP
bR:
	i9 = m.Env.PyObject_GetAttr(m, d, dt)
	a = m.M
	aa = i9
	goto bS
bT:
	ja = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[3])))
	jb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if dw == 0 {
		goto b3
	}
	jc = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, f, dv)
	a = m.M
	ab = jc
b4:
	if ab != 0 {
		goto b5
	}
	cY = j
	cZ = 427
	c0 = aa
	goto C
b3:
	jd = m.Env.PyObject_GetAttr(m, f, dv)
	a = m.M
	ab = jd
	goto b4
b5:
	je = m.G1
	dx = 427
	b8 = 0
	bt = m.Env.PyObject_Str(m, ab)
	a = m.M
	if bt == b8 {
		bQ = ab
		bR = b8
		bS = j
		bT = dx
		goto j
	}
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[4])))
	jg = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	jh = m.G20
	if jg == jh {
		z = bt
		goto b6
	}
	dy = Fn6687(m, bt, jf)
	a = m.M
	if dy == 0 {
		bQ = ab
		bR = b8
		bS = j
		bT = dx
		goto j
	}
	z = dy
b6:
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dz {
		goto ac
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dA
	if dA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	ji = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[5])))
	jj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if dC == 0 {
		goto b7
	}
	jk = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, f, dB)
	a = m.M
	ao = jk
b8:
	if ao != 0 {
		goto b9
	}
	dN = 0
	dO = 427
ca:
	aT = 0
	aK = aT
	aL = dN
	aM = aT
	aN = aT
	aO = j
	aP = dO
	aQ = z
	aR = aT
	aS = aT
D:
	il = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < il {
		a8 = aK
		a9 = aL
		ba = aM
		bb = aN
		bc = aO
		bd = aP
		be = aR
		bf = aS
		goto E
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = im
	if im != 0 {
		a8 = aK
		a9 = aL
		ba = aM
		bb = aN
		bc = aO
		bd = aP
		be = aR
		bf = aS
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	a8 = aK
	a9 = aL
	ba = aM
	bb = aN
	bc = aO
	bd = aP
	be = aR
	bf = aS
E:
	if a9 == 0 {
		bU = a8
		bV = ba
		bW = bb
		bX = bc
		bY = bd
		aC = be
		aD = bf
		goto F
	}
	au = a8
	av = a9
	aw = ba
	ax = bb
	ay = bc
	az = bd
	aA = be
	aB = bf
k:
	in = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < in {
		bU = au
		bV = aw
		bW = ax
		bX = ay
		bY = az
		aC = aA
		aD = aB
		goto F
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = io
	if io != 0 {
		bU = au
		bV = aw
		bW = ax
		bX = ay
		bY = az
		aC = aA
		aD = aB
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	bU = au
	bV = aw
	bW = ax
	bX = ay
	bY = az
	aC = aA
	aD = aB
F:
	if aC == 0 {
		goto G
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ip {
		goto G
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iq
	if iq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	if aD == 0 {
		goto H
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ir {
		goto H
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = is
	if is != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
H:
	c1 = bV
	c2 = bW
	c3 = b
	c4 = bU
	c5 = bX
	c6 = br
	c7 = d
	c8 = bY
	c9 = aa
	goto B
ad:
	cX = 0
	if cV == cX {
		a8 = a7
		a9 = a7
		ba = cR
		bb = cS
		bc = cT
		bd = cU
		be = cW
		bf = cX
		goto E
	}
	aK = a7
	aL = a7
	aM = cR
	aN = cS
	aO = cT
	aP = cU
	aQ = cV
	aR = cW
	aS = cX
	goto D
e:
	ij = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ij {
		goto ae
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ik
	if ik != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	a7 = ah
	cR = ai
	cS = aj
	cT = ak
	cU = al
	cV = an
	cW = am
	goto ad
af:
	ii = 0
	y = ib
	ah = ic
	ai = id
	aj = ie
	ak = ig
	al = ih
	am = ii
	an = ii
	goto e
j:
	ia = 0
	ib = bQ
	ic = bR
	id = ia
	ie = ia
	ig = bS
	ih = bT
	goto af
b7:
	jl = m.Env.PyObject_GetAttr(m, f, dB)
	a = m.M
	ao = jl
	goto b8
ag:
	cQ = 0
	y = ao
	ah = cQ
	ai = dD
	aj = cQ
	ak = j
	al = 427
	am = cQ
	an = z
	goto e
cb:
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dR {
		goto ai
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dS
	if dS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dT <= bv {
		goto aj
	}
	if bv <= dT>>1 {
		goto aj
	}
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dU + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bv + 1
	ju = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ju+bv<<2))) = A
cd:
	dV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dV {
		goto ak
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dW
	if dW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	jw = m.G5
	if j != jw {
		h = j
		goto al
	}
	jx = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[6])))
	jy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if dY == 0 {
		goto ce
	}
	jz = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, f, dX)
	a = m.M
	b9 = jz
cf:
	jB = m.G5
	if b9 != 0 {
		goto cg
	}
	cY = jB
	cZ = 431
	c0 = aa
	goto C
b9:
	jm = m.G1
	dD = 0
	bu = m.Env.PyObject_Str(m, ao)
	a = m.M
	if bu == dD {
		goto ag
	}
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[4])))
	jo = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	jp = m.G20
	if jo == jp {
		ac = bu
		goto ch
	}
	dE = Fn6687(m, bu, jn)
	a = m.M
	if dE == 0 {
		goto ag
	}
	ac = dE
ch:
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto am
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	dH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	js = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	dJ = 25
	dK = 31
	dL = 2
	dM = 7
	A = Fn6688(m, b+120, 3, js+jt+1, dI<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dI)>>(uint(dL)%32))&dM|(dH<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dH)>>(uint(dL)%32))&dM))
	a = m.M
	if A != 0 {
		goto cb
	}
	dN = ac
	dO = 427
	goto ca
aj:
	jv = m.Env.PyList_Append(m, d, A)
	a = m.M
	if jv != -1 {
		goto cd
	}
	bQ = A
	bR = 0
	bS = j
	bT = 427
	goto j
al:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d1 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d1 + 1
ci:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aG = m.Env.PyObject_VectorcallMethod(m, jG, b+136, int32(-2147483647), ca)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d2 {
		goto an
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	if d3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	if aG != 0 {
		goto cj
	}
	iu = ca
	iv = h
	iw = 432
	ix = aa
	goto Z
ce:
	jA = m.Env.PyObject_GetAttr(m, f, dX)
	a = m.M
	b9 = jA
	goto cf
cg:
	jC = m.G5
	dZ = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < dZ {
		goto ao
	}
	jD = m.G5
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = d0
	if d0 != 0 {
		goto ao
	}
	jE = m.G5
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
ao:
	h = b9
	goto al
cj:
	g = m.Env.PySequence_List(m, aG)
	a = m.M
	if g == 0 {
		bQ = aG
		bR = 0
		bS = h
		bT = 432
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d4 {
		goto ap
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d5
	if d5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ap:
	d6 = 0
	jH = m.Env.PyList_Sort(m, g)
	a = m.M
	if !(d6 <= jH) {
		bw = 0
		au = d6
		av = g
		aw = bw
		ax = bw
		ay = h
		az = 432
		aA = bw
		aB = bw
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		d8 = cb
		goto ck
	}
	d7 = cb + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = d7
	d8 = d7
ck:
	jI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= jI {
		goto cl
	}
	d9 = 0
	cK = d9
	cL = d8
	cM = d9
cm:
	if 1073741823 < cL {
		goto aq
	}
	hP = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hP
	if hP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	hQ = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[9])))
	cN = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[10])))
	mW = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, mV, cN, mW)
	a = m.M
	if a5 == 0 {
		goto cn
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hR {
		Z = a5
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hR + 1
	Z = a5
ar:
	m0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m1 = m.G21
	if m0 == m1 {
		goto co
	}
	a6 = Z
	aJ = 0
	hY = b + 140
	hZ = -2147483647
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	h0 = Fn6570(m, a6, hY, hZ)
	a = m.M
	if aJ == 0 {
		goto I
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h1 {
		goto I
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h2
	if h2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
I:
	h3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h3 {
		goto as
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = h4
	if h4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
as:
	if h0 == 0 {
		goto J
	}
	bg = cK
	bh = cM
	aE = b
	bi = g
	bZ = h
	bj = h0
	bk = d
	bl = aa
	goto X
at:
	h6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < h6 {
		goto au
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = h7
	if h7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
au:
	m2 = Fn6689(m)
	a = m.M
	if m2 != 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h5
	h8 = m.G1
	if ap != 0 {
		goto cr
	}
	h9 = 24961
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h8 + h9
	m3 = m.G24
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, h8+48057, b+64)
	a = m.M
cq:
	a7 = g
	cR = B
	cS = C
	cT = h
	cU = 433
	cV = ap
	cW = 0
	goto ad
cl:
	ea = b + 140
	bx = 0
	B = bx
	C = bx
	cc = bx
	eb = bx
ct:
	jJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(jJ+cc)))
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ec + 1
cu:
	ed = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jK = m.G31
	if ed == jK {
		goto cv
	}
	jL = m.G30
	if ed != jL {
		goto cw
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ee != 2 {
		aU = ee
		goto av
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eg {
		eh = ef
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eg + 1
	jM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eh = jM
cx:
	cd = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ei <= 1073741823 {
		ep = by
		cf = cd
		eq = ei
		goto aw
	}
	aV = by
	aW = cd
ax:
	er = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < er {
		c = aV
		e = aW
		goto l
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = es
	if es == 0 {
		ex = aV
		ey = i
		ez = aW
		goto ay
	}
	c = aV
	e = aW
l:
	if B == 0 {
		goto K
	}
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto K
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eB
	if eB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if C == 0 {
		goto L
	}
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eC {
		goto L
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eD
	if eD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	jX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[11])))
	jY = m.G5
	if aY != jY {
		goto cy
	}
	jZ = m.G5
	if e != jZ {
		goto m
	}
a:
	hO = eb + 1
	mT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hO < mT {
		B = c
		C = e
		cc = cc + 4
		eb = hO
		goto ct
	}
	mU = *(*int32)(unsafe.Add(a, uint32(g)))
	cK = c
	cL = mU
	cM = e
	goto cm
ay:
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	c = ex
	e = ez
	goto l
cz:
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < et {
		goto az
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eu
	if eu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	jU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(jU)+112))
	ap = m.T0[cg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ap != 0 {
		goto cA
	}
	h5 = 0
	goto at
aA:
	ib = i
	ic = g
	id = B
	ie = C
	ig = h
	ih = 433
	goto af
cw:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto cz
	}
	goto aA
aw:
	*(*int32)(unsafe.Add(a, uint32(cf))) = eq + 1
	aV = ep
	aW = cf
	goto ax
cB:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	en = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < en {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = en + 1
cC:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741824 <= eo {
		aV = bz
		aW = ce
		goto ax
	}
	ep = bz
	cf = ce
	eq = eo
	goto aw
av:
	if aU < 3 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jN = m.G1
	jO = m.G24
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, jN+94881, b+32)
	a = m.M
	goto aA
cv:
	ej = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ej == 2 {
		goto cB
	}
	aU = ej
	goto av
cD:
	ek = 0
	if aU < ek {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	el = m.G1
	if aU == 1 {
		goto cF
	}
	em = 24961
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el + em
	jR = m.G24
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_Format(m, jS, el+48057, b+48)
	a = m.M
cE:
	y = i
	ah = g
	ai = B
	aj = C
	ak = h
	al = 433
	am = 0
	an = ek
	goto e
cF:
	em = 95378
	goto cG
cA:
	aX = m.T0[cg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aX == 0 {
		h5 = 1
		goto at
	}
	jV = m.T0[cg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	jW = Fn6684(m, jV, 2)
	a = m.M
	if !(0 <= jW) {
		aK = g
		aL = g
		aM = B
		aN = C
		aO = h
		aP = 433
		aQ = ap
		aR = aX
		aS = o
		goto D
	}
	ev = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ev {
		c = ap
		e = aX
		goto l
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ew
	if ew != 0 {
		c = ap
		e = aX
		goto l
	}
	ex = ap
	ey = o
	ez = aX
	goto ay
b:
	au = g
	av = g
	aw = c
	ax = e
	ay = h
	az = l
	aA = 0
	aB = n
	goto k
aB:
	if eI != 0 {
		goto a
	}
	E = 0
	eJ = m.Env.PySequence_Contains(m, h, c)
	a = m.M
	if E <= eJ {
		goto cH
	}
	l = 436
	n = E
	goto b
m:
	eE = 434
	D = m.Env.PyObject_RichCompare(m, e, aY, int32(2))
	a = m.M
	if D != 0 {
		goto cI
	}
	l = eE
	n = 0
	goto b
cy:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j0 = m.G33
	if ch == j0 {
		goto m
	}
	j1 = m.G34
	if ch != j1 {
		goto cJ
	}
	if e == aY {
		goto a
	}
	goto m
cJ:
	j2 = m.G20
	if ch != j2 {
		goto m
	}
	if e == aY {
		goto a
	}
	j3 = m.Env.PyUnicode_Equal(m, e, aY)
	a = m.M
	eI = base.B2i32(j3 != 0)
	goto aB
cI:
	j4 = m.G12
	if D == j4 {
		goto aC
	}
	j5 = m.G11
	if D == j5 {
		goto aC
	}
	j6 = m.G5
	if D != j6 {
		goto cK
	}
aC:
	j7 = m.G12
	ci = base.B2i32(D == j7)
cL:
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto aD
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eG
	if eG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	eH = 0
	if ci < eH {
		l = eE
		n = eH
		goto b
	}
	eI = ci
	goto aB
cK:
	j8 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	ci = j8
	goto cL
cH:
	if eJ == 0 {
		goto a
	}
	j9 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[12])))
	ka = m.G5
	if aZ != ka {
		goto cM
	}
	kb = m.G5
	if c != kb {
		goto n
	}
M:
	kl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+87)))
	if km&1 == 0 {
		goto aE
	}
	kn = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[6])))
	ko = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if eQ == 0 {
		goto cN
	}
	kp = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, f, eP)
	a = m.M
	t = kp
cO:
	if t != 0 {
		goto cP
	}
	l = 439
	n = E
	goto b
N:
	au = g
	av = g
	aw = c
	ax = e
	ay = h
	az = cI
	aA = cJ
	aB = 0
	goto k
aF:
	hN = 0
	y = hL
	ah = g
	ai = c
	aj = e
	ak = h
	al = hM
	am = hN
	an = hN
	goto e
O:
	hL = cH
	hM = 439
	goto aF
c:
	au = g
	av = g
	aw = c
	ax = e
	ay = h
	az = W
	aA = X
	aB = Y
	goto k
P:
	y = cD
	ah = g
	ai = c
	aj = e
	ak = h
	al = cE
	am = cF
	an = cG
	goto e
aG:
	y = p
	ah = g
	ai = c
	aj = e
	ak = h
	al = co
	am = 0
	an = aH
	goto e
aH:
	cD = hI
	cE = hJ
	cF = hK
	cG = 0
	goto P
f:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto a
aI:
	hG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hG {
		goto a
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hH
	if hH != 0 {
		goto a
	}
	a4 = H
	goto f
d:
	aK = g
	aL = g
	aM = c
	aN = e
	aO = h
	aP = S
	aQ = T
	aR = U
	aS = V
	goto D
aJ:
	S = hD
	T = hE
	U = hF
	V = 0
	goto d
o:
	hD = bO
	hE = bP
	hF = 0
	goto aJ
aK:
	hB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hB {
		goto a
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hC
	if hC != 0 {
		goto a
	}
	a4 = R
	goto f
aL:
	hA = 0
	y = hz
	ah = g
	ai = c
	aj = e
	ak = h
	al = hy
	am = hA
	an = hA
	goto e
p:
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[13])))
	ag = m.Env.PyObject_Format(m, at, mM)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hi {
		goto aM
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hj
	if hj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aM:
	hk = 441
	hl = 0
	if ag != 0 {
		goto cQ
	}
	S = hk
	T = q
	U = 0
	V = hl
	goto d
aN:
	ll = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[14])))
	lm = m.G5
	if a2 != lm {
		goto cR
	}
	ln = m.G5
	if c != ln {
		goto q
	}
Q:
	lx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(lx)+87)))
	if ly&16 == 0 {
		goto aO
	}
	lz = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[6])))
	lA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fQ == 0 {
		goto cS
	}
	lB = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, f, fP)
	a = m.M
	v = lB
cT:
	if v != 0 {
		goto cU
	}
	l = 443
	n = E
	goto b
r:
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(k0)+87)))
	if k1&1 == 0 {
		goto aN
	}
	k2 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[6])))
	k3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fs == 0 {
		goto cV
	}
	k4 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, f, fr)
	a = m.M
	u = k4
cW:
	if u != 0 {
		goto cX
	}
	l = 441
	n = E
	goto b
aP:
	if fq == 0 {
		goto aN
	}
	goto r
s:
	fm = 440
	I = m.Env.PyObject_RichCompare(m, c, a0, int32(2))
	a = m.M
	if I == 0 {
		l = fm
		n = E
		goto b
	}
	kV = m.G12
	if I == kV {
		goto aQ
	}
	kW = m.G11
	if I == kW {
		goto aQ
	}
	kX = m.G5
	if I != kX {
		goto cY
	}
aQ:
	kY = m.G12
	cq = base.B2i32(I == kY)
cZ:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto aR
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aR:
	fp = 0
	if cq < fp {
		cI = fm
		cJ = fp
		goto N
	}
	fq = cq
	goto aP
c0:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kR = m.G33
	if cp == kR {
		goto s
	}
	kS = m.G34
	if cp != kS {
		goto c1
	}
	if c == a0 {
		goto r
	}
	goto s
cN:
	kt = m.Env.PyObject_GetAttr(m, f, eP)
	a = m.M
	t = kt
	goto cO
aE:
	kq = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[15])))
	kr = m.G5
	if a0 != kr {
		goto c0
	}
	ks = m.G5
	if c != ks {
		goto s
	}
	goto r
aS:
	if eO == 0 {
		goto aE
	}
	goto M
n:
	eK = 438
	F = m.Env.PyObject_RichCompare(m, c, aZ, int32(2))
	a = m.M
	if F == 0 {
		l = eK
		n = E
		goto b
	}
	kg = m.G12
	if F == kg {
		goto aT
	}
	kh = m.G11
	if F == kh {
		goto aT
	}
	ki = m.G5
	if F != ki {
		goto c2
	}
aT:
	kj = m.G12
	ck = base.B2i32(F == kj)
c3:
	eL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eL {
		goto aU
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eM
	if eM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aU:
	eN = 0
	if ck < eN {
		cI = eK
		cJ = eN
		goto N
	}
	eO = ck
	goto aS
cM:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kc = m.G33
	if cj == kc {
		goto n
	}
	kd = m.G34
	if cj != kd {
		goto c4
	}
	if c == aZ {
		goto M
	}
	goto n
c4:
	ke = m.G20
	if cj != ke {
		goto n
	}
	if c == aZ {
		goto M
	}
	kf = m.Env.PyUnicode_Equal(m, c, aZ)
	a = m.M
	eO = base.B2i32(kf != 0)
	goto aS
c2:
	kk = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	ck = kk
	goto c3
cP:
	eR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+52))
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+56))
	if eT == 0 {
		goto aV
	}
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if eU == 0 {
		goto aV
	}
	ku = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, t, c)
	a = m.M
	G = ku
aW:
	if G == 0 {
		cH = t
		goto O
	}
	eV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eV {
		goto aX
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eW
	if eW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aX:
	ky = m.G1
	cl = 0
	eX = 439
	bA = m.Env.PyObject_Str(m, G)
	a = m.M
	if bA == cl {
		W = eX
		X = G
		Y = cl
		goto c
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[4])))
	kA = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	kB = m.G20
	if kA == kB {
		p = bA
		goto c5
	}
	eY = Fn6687(m, bA, kz)
	a = m.M
	if eY == 0 {
		W = eX
		X = G
		Y = cl
		goto c
	}
	p = eY
c5:
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto aY
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aY:
	e1 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[9])))
	cm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[16])))
	kD = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cm, kD)
	a = m.M
	if a1 == 0 {
		goto c6
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e2 {
		aq = a1
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = e2 + 1
	aq = a1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cn
	co = 439
	aH = Fn6570(m, aq, ea, -2147483647)
	a = m.M
	if aH == cn {
		cD = p
		cE = co
		cF = aq
		cG = cn
		goto P
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e5 {
		goto a0
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e6
	if e6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a0:
	kH = m.G1
	bB = m.Env.PyObject_Str(m, aH)
	a = m.M
	if bB == 0 {
		goto aG
	}
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[4])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	kK = m.G20
	if kJ == kK {
		ad = bB
		goto c7
	}
	e7 = Fn6687(m, bB, kI)
	a = m.M
	if e7 == 0 {
		goto aG
	}
	ad = e7
c7:
	e8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e8 {
		goto a1
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e9
	if e9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a1:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	fa = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	kN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	fc = 25
	fd = 31
	fe = 2
	ff = 7
	H = Fn6688(m, b+120, 3, kN+kO+1, fb<<(uint(fc)%32)>>(uint(fd)%32)+int32(uint32(fb)>>(uint(fe)%32))&ff|(fa<<(uint(fc)%32)>>(uint(fd)%32)+int32(uint32(fa)>>(uint(fe)%32))&ff))
	a = m.M
	if H == 0 {
		hI = p
		hJ = co
		hK = ad
		goto aH
	}
	fg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fg {
		goto a2
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fh
	if fh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	fi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fi {
		goto a3
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fj
	if fj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a3:
	fk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fk <= bC {
		goto a4
	}
	if bC <= fk>>1 {
		goto a4
	}
	fl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fl + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bC + 1
	kP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kP+bC<<2))) = H
	goto aI
aV:
	if eS == 0 {
		goto c9
	}
	kv = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	if kv != 0 {
		kw = Fn6685(m, t, c)
		a = m.M
		G = kw
		goto aW
	}
c9:
	kx = Fn6686(m, t, c)
	a = m.M
	G = kx
	goto aW
c6:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto da
	}
	kE = m.G15
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, e3, kF)
	a = m.M
	if kG == 0 {
		cH = p
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	e4 = Fn6571(m, cm)
	a = m.M
	if e4 == 0 {
		cH = p
		goto O
	}
	aq = e4
	goto aZ
a4:
	kQ = m.Env.PyList_Append(m, d, H)
	a = m.M
	if kQ != -1 {
		goto aI
	}
	bO = 439
	bP = H
	goto o
c1:
	kT = m.G20
	if cp != kT {
		goto s
	}
	if c == a0 {
		goto r
	}
	kU = m.Env.PyUnicode_Equal(m, c, a0)
	a = m.M
	fq = base.B2i32(kU != 0)
	goto aP
cY:
	kZ = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cq = kZ
	goto cZ
cV:
	k5 = m.Env.PyObject_GetAttr(m, f, fr)
	a = m.M
	u = k5
	goto cW
cX:
	ft = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+52))
	fv = *(*int32)(unsafe.Add(a, uint32(ft)+56))
	if fv == 0 {
		goto a5
	}
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	if fw == 0 {
		goto a5
	}
	k6 = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, u, c)
	a = m.M
	J = k6
a6:
	if J != 0 {
		goto db
	}
	bO = 441
	bP = u
	goto o
a5:
	if fu == 0 {
		goto dc
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	if k7 != 0 {
		k8 = Fn6685(m, u, c)
		a = m.M
		J = k8
		goto a6
	}
dc:
	k9 = Fn6686(m, u, c)
	a = m.M
	J = k9
	goto a6
db:
	fx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fx {
		goto a7
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fy
	if fy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a7:
	la = m.G1
	cr = 0
	fz = 441
	bD = m.Env.PyObject_Str(m, J)
	a = m.M
	if bD == cr {
		W = fz
		X = J
		Y = cr
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[4])))
	lc = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ld = m.G20
	if lc == ld {
		q = bD
		goto dd
	}
	fA = Fn6687(m, bD, lb)
	a = m.M
	if fA == 0 {
		W = fz
		X = J
		Y = cr
		goto c
	}
	q = fA
dd:
	fB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fB {
		goto a8
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fC
	if fC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a8:
	fD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+87)))
	if le&1 == 0 {
		goto de
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fE {
		at = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fE + 1
	at = e
	goto p
de:
	fF = *(*int32)(unsafe.Add(a, uint32(fD)+48))
	if fF == 0 {
		goto R
	}
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+64))
	if fG == 0 {
		goto R
	}
	bE = m.T0[fG].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bE == 0 {
		goto R
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	lg = m.G34
	if lf == lg {
		at = bE
		goto p
	}
	fH = Fn6680(m, bE)
	a = m.M
	if fH != 0 {
		at = fH
		goto p
	}
	fI = 0
	S = 441
	T = q
	U = fI
	V = fI
	goto d
R:
	fJ = 441
	cs = 0
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh != cs {
		S = fJ
		T = q
		U = cs
		V = 0
		goto d
	}
	li = m.G1
	lj = m.G10
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	m.Env.PyErr_SetString(m, lk, li+64035)
	a = m.M
	S = fJ
	T = q
	U = cs
	V = 0
	goto d
S:
	hL = cC
	hM = 443
	goto aF
a9:
	y = r
	ah = g
	ai = c
	aj = e
	ak = h
	al = cy
	am = 0
	an = aI
	goto e
ba:
	hg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hg {
		goto a
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hh
	if hh != 0 {
		goto a
	}
	a4 = N
	goto f
aO:
	l4 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[17])))
	l5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if gn == 0 {
		goto df
	}
	l6 = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, f, gm)
	a = m.M
	as = l6
dg:
	if as != 0 {
		goto dh
	}
	l = 444
	n = E
	goto b
bb:
	if fO == 0 {
		goto aO
	}
	goto Q
q:
	fK = 442
	K = m.Env.PyObject_RichCompare(m, c, a2, int32(2))
	a = m.M
	if K == 0 {
		l = fK
		n = E
		goto b
	}
	ls = m.G12
	if K == ls {
		goto bc
	}
	lt = m.G11
	if K == lt {
		goto bc
	}
	lu = m.G5
	if K != lu {
		goto di
	}
bc:
	lv = m.G12
	cu = base.B2i32(K == lv)
dj:
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto bd
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bd:
	fN = 0
	if cu < fN {
		cI = fK
		cJ = fN
		goto N
	}
	fO = cu
	goto bb
cR:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lo = m.G33
	if ct == lo {
		goto q
	}
	lp = m.G34
	if ct != lp {
		goto dk
	}
	if c == a2 {
		goto Q
	}
	goto q
dk:
	lq = m.G20
	if ct != lq {
		goto q
	}
	if c == a2 {
		goto Q
	}
	lr = m.Env.PyUnicode_Equal(m, c, a2)
	a = m.M
	fO = base.B2i32(lr != 0)
	goto bb
di:
	lw = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	cu = lw
	goto dj
cS:
	lC = m.Env.PyObject_GetAttr(m, f, fP)
	a = m.M
	v = lC
	goto cT
cU:
	fR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+52))
	fT = *(*int32)(unsafe.Add(a, uint32(fR)+56))
	if fT == 0 {
		goto be
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if fU == 0 {
		goto be
	}
	lD = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, v, c)
	a = m.M
	L = lD
bf:
	if L == 0 {
		cC = v
		goto S
	}
	fV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fV {
		goto bg
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fW
	if fW != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bg:
	lH = m.G1
	cv = 0
	fX = 443
	bF = m.Env.PyObject_Str(m, L)
	a = m.M
	if bF == cv {
		W = fX
		X = L
		Y = cv
		goto c
	}
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[4])))
	lJ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	lK = m.G20
	if lJ == lK {
		r = bF
		goto dl
	}
	fY = Fn6687(m, bF, lI)
	a = m.M
	if fY == 0 {
		W = fX
		X = L
		Y = cv
		goto c
	}
	r = fY
dl:
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto bh
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bh:
	f1 = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[9])))
	cw = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[18])))
	lM = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, lL, cw, lM)
	a = m.M
	if a3 == 0 {
		goto dm
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f2 {
		ar = a3
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f2 + 1
	ar = a3
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = 443
	aI = Fn6570(m, ar, ea, -2147483647)
	a = m.M
	if aI == cx {
		cD = r
		cE = cy
		cF = ar
		cG = cx
		goto P
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f5 {
		goto bj
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f6
	if f6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bj:
	lQ = m.G1
	bG = m.Env.PyObject_Str(m, aI)
	a = m.M
	if bG == 0 {
		goto a9
	}
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[4])))
	lS = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	lT = m.G20
	if lS == lT {
		ae = bG
		goto dn
	}
	f7 = Fn6687(m, bG, lR)
	a = m.M
	if f7 == 0 {
		goto a9
	}
	ae = f7
dn:
	f8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f8 {
		goto bk
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f9
	if f9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bk:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	ga = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae
	lW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	gc = 25
	gd = 31
	ge = 2
	gf = 7
	N = Fn6688(m, b+120, 3, lW+lX+1, gb<<(uint(gc)%32)>>(uint(gd)%32)+int32(uint32(gb)>>(uint(ge)%32))&gf|(ga<<(uint(gc)%32)>>(uint(gd)%32)+int32(uint32(ga)>>(uint(ge)%32))&gf))
	a = m.M
	if N == 0 {
		hI = r
		hJ = cy
		hK = ae
		goto aH
	}
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gg {
		goto bl
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	if gh != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bl:
	gi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gi {
		goto bm
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gj
	if gj != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bm:
	gk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gk <= bH {
		goto bn
	}
	if bH <= gk>>1 {
		goto bn
	}
	gl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gl {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gl + 1
do:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bH + 1
	lY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(lY+bH<<2))) = N
	goto ba
be:
	if fS == 0 {
		goto dp
	}
	lE = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	if lE != 0 {
		lF = Fn6685(m, v, c)
		a = m.M
		L = lF
		goto bf
	}
dp:
	lG = Fn6686(m, v, c)
	a = m.M
	L = lG
	goto bf
dm:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto dq
	}
	lN = m.G15
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, f3, lO)
	a = m.M
	if lP == 0 {
		cC = r
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	f4 = Fn6571(m, cw)
	a = m.M
	if f4 == 0 {
		cC = r
		goto S
	}
	ar = f4
	goto bi
bn:
	lZ = m.Env.PyList_Append(m, d, N)
	a = m.M
	if lZ != -1 {
		goto ba
	}
	bO = 443
	bP = N
	goto o
df:
	l7 = m.Env.PyObject_GetAttr(m, f, gm)
	a = m.M
	as = l7
	goto dg
dh:
	gp = 0
	gq = m.Env.PySequence_Contains(m, as, c)
	a = m.M
	if !(gp <= gq) {
		hD = 444
		hE = as
		hF = gp
		goto aJ
	}
	gr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gr {
		goto bo
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gs
	if gs != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bo:
	if gq != 1 {
		goto dr
	}
	l8 = m.G12
	if e == l8 {
		goto bp
	}
	l9 = m.G11
	if e == l9 {
		goto bp
	}
	ma = m.G5
	if e != ma {
		goto ds
	}
bp:
	mb = m.G12
	gX = base.B2i32(e == mb)
dt:
	if gX == 0 {
		goto a
	}
	my = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[6])))
	mz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if gZ == 0 {
		goto du
	}
	mA = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, f, gY)
	a = m.M
	x = mA
dv:
	if x != 0 {
		goto dw
	}
	l = 446
	n = 0
	goto b
dr:
	mc = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[6])))
	md = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if gw == 0 {
		goto dx
	}
	me = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, f, gv)
	a = m.M
	w = me
dy:
	if w != 0 {
		goto dz
	}
	l = 448
	n = 0
	goto b
ds:
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gt <= gu {
		gX = gu
		goto dt
	}
	l = 445
	n = gt
	goto b
dx:
	mf = m.Env.PyObject_GetAttr(m, f, gv)
	a = m.M
	w = mf
	goto dy
dz:
	gx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+52))
	gz = *(*int32)(unsafe.Add(a, uint32(gx)+56))
	if gz == 0 {
		goto bq
	}
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	if gA == 0 {
		goto bq
	}
	mg = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, w, c)
	a = m.M
	O = mg
br:
	if O != 0 {
		goto dA
	}
	bO = 448
	bP = w
	goto o
bq:
	if gy == 0 {
		goto dB
	}
	mh = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	if mh != 0 {
		mi = Fn6685(m, w, c)
		a = m.M
		O = mi
		goto br
	}
dB:
	mj = Fn6686(m, w, c)
	a = m.M
	O = mj
	goto br
dA:
	gB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gB {
		goto bs
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gC
	if gC != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bs:
	mk = m.G1
	cz = 0
	gD = 448
	bI = m.Env.PyObject_Str(m, O)
	a = m.M
	if bI == cz {
		W = gD
		X = O
		Y = cz
		goto c
	}
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[4])))
	mm = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	mn = m.G20
	if mm == mn {
		P = bI
		goto dC
	}
	gE = Fn6687(m, bI, ml)
	a = m.M
	if gE == 0 {
		W = gD
		X = O
		Y = cz
		goto c
	}
	P = gE
dC:
	gF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gF {
		goto bt
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gG
	if gG != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bt:
	mo = m.G1
	gH = 448
	cA = 0
	bJ = m.Env.PyObject_Str(m, e)
	a = m.M
	if bJ == cA {
		goto bu
	}
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[4])))
	mq = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	mr = m.G20
	if mq == mr {
		af = bJ
		goto dD
	}
	gI = Fn6687(m, bJ, mp)
	a = m.M
	if gI == 0 {
		goto bu
	}
	af = gI
dD:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	gJ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	mu = *(*int32)(unsafe.Add(a, uint32(P)+8))
	mv = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(af)+16))
	gL = 25
	gM = 31
	gN = 2
	gO = 7
	Q = Fn6688(m, b+120, 3, mu+mv+1, gK<<(uint(gL)%32)>>(uint(gM)%32)+int32(uint32(gK)>>(uint(gN)%32))&gO|(gJ<<(uint(gL)%32)>>(uint(gM)%32)+int32(uint32(gJ)>>(uint(gN)%32))&gO))
	a = m.M
	if Q != 0 {
		goto dE
	}
	S = gH
	T = P
	U = af
	V = cA
	goto d
bu:
	S = gH
	T = P
	U = 0
	V = cA
	goto d
dE:
	gP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gP {
		goto bv
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gQ
	if gQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bv:
	gR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gR {
		goto bw
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gS
	if gS != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bw:
	gT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gT <= bK {
		goto bx
	}
	if bK <= gT>>1 {
		goto bx
	}
	gU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gU {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = gU + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bK + 1
	mw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mw+bK<<2))) = Q
dG:
	gV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gV {
		goto a
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gW
	if gW != 0 {
		goto a
	}
	a4 = Q
	goto f
bx:
	mx = m.Env.PyList_Append(m, d, Q)
	a = m.M
	if mx != -1 {
		goto dG
	}
	hy = 448
	hz = Q
	goto aL
du:
	mB = m.Env.PyObject_GetAttr(m, f, gY)
	a = m.M
	x = mB
	goto dv
dw:
	g0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+52))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+56))
	if g2 == 0 {
		goto by
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if g3 == 0 {
		goto by
	}
	mC = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, x, c)
	a = m.M
	k = mC
bz:
	g4 = 0
	if k == g4 {
		hf = x
		goto bA
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g5 {
		goto bB
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g6
	if g6 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bB:
	mG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mH = m.G20
	if mG != mH {
		goto dH
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if g7 <= 1073741823 {
		goto dI
	}
	s = k
T:
	hb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hb <= bM {
		goto bC
	}
	if bM <= hb>>1 {
		goto bC
	}
	hc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hc {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hc + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mJ+bM<<2))) = s
dK:
	hd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hd {
		goto a
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = he
	if he != 0 {
		goto a
	}
	a4 = s
	goto f
by:
	if g1 == 0 {
		goto dL
	}
	mD = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	if mD != 0 {
		mE = Fn6685(m, x, c)
		a = m.M
		k = mE
		goto bz
	}
dL:
	mF = Fn6686(m, x, c)
	a = m.M
	k = mF
	goto bz
bA:
	S = 446
	T = hf
	U = 0
	V = g4
	goto d
bD:
	if 1073741823 < cB {
		s = bL
		goto T
	}
	ha = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ha
	if ha != 0 {
		s = bL
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = bL
	goto T
dH:
	g9 = m.Env.PyObject_Str(m, k)
	a = m.M
	if g9 != 0 {
		goto dM
	}
	W = 446
	X = k
	Y = 0
	goto c
dI:
	g8 = g7 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = g8
	cB = g8
	bL = k
	goto bD
dM:
	mI = *(*int32)(unsafe.Add(a, uint32(k)))
	cB = mI
	bL = g9
	goto bD
bC:
	mK = m.Env.PyList_Append(m, d, s)
	a = m.M
	if mK == -1 {
		hf = s
		goto bA
	}
	goto dK
cQ:
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mO
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	hm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	mP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ho = 25
	hp = 31
	hq = 2
	hr = 7
	R = Fn6688(m, b+120, 3, mP+mQ+1, hn<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hn)>>(uint(hq)%32))&hr|(hm<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hm)>>(uint(hq)%32))&hr))
	a = m.M
	if R == 0 {
		S = hk
		T = q
		U = ag
		V = hl
		goto d
	}
	hs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hs {
		goto bE
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ht
	if ht != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bE:
	hu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hu {
		goto bF
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hv
	if hv != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bF:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hw <= bN {
		goto bG
	}
	if bN <= hw>>1 {
		goto bG
	}
	hx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hx {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = hx + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bN + 1
	mR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mR+bN<<2))) = R
	goto aK
bG:
	mS = m.Env.PyList_Append(m, d, R)
	a = m.M
	if mS != -1 {
		goto aK
	}
	hy = 441
	hz = R
	goto aL
J:
	c1 = cK
	c2 = cM
	c3 = b
	c4 = g
	c5 = h
	c6 = br
	c7 = d
	c8 = 451
	c9 = aa
	goto B
cn:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto dO
	}
	mX = m.G15
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_GivenExceptionMatches(m, hS, mY)
	a = m.M
	if mZ == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	hT = Fn6571(m, cN)
	a = m.M
	if hT == 0 {
		goto J
	}
	Z = hT
	goto ar
co:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hU {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hU + 1
dP:
	hV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hV {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = hV + 1
dQ:
	hW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hW {
		goto bH
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hX
	if hX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bH:
	a6 = cO
	aJ = cP
	hY = b + 136
	hZ = 2
	goto cp
cr:
	h9 = 95378
	goto cs
}
func Fn8598(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, iX, b, iY, cP, iZ, i0, i1, cQ, cR, bk, V, cS, cT, cU, cV int32
	var cW, cX, bW, i2, i3, i4, i5, bX, cY, bY, cZ, i6, bZ, i7, c0, b0 int32
	var i8, c1, b1, c2, c3, b2, c4, c5, b3, y, aW, c6, c7, b4, i9, ja int32
	var aA, bl, ao, jb, jc, c8, c9, jd, da, db, b5, aX, je, jf, b6, bm int32
	var b7, b8, bn, bo, b9, bp, ca, cb, jg, jh, dc, dd, bq, ji, br, de int32
	var df, jj, dg, dh, jk, O, di, jl, dj, jm, dk, jn, dl, jo, dm, jp int32
	var dn, jq, do, jr, dp, js, dq, dr, ds, cc, dt, jt, ju, jv, du, cd int32
	var jw, dv, z, jx, dw, jy, dx, jz, dy, jA, dz, jB, dA, jC, dB, jD int32
	var dC, jE, dD, jF, dE, jG, dF, jH, dG, bs, jI, jJ, dH, aY, dI, dJ int32
	var dK, dL, jK, jL, dM, jM, jN, jO, jP, dN, ce, jQ, jR, jS, jT, dO int32
	var cf, jU, jV, dP, dQ, jW, jX, dR, jY, dS, jZ, dT, j0, dU, j1, dV int32
	var j2, dW, dX, j3, cg, j4, j5, W, dY, dZ, j6, j7, j8, d0, d1, d2 int32
	var d3, j9, d4, ka, X, kb, d5, aB, d6, kc, kd, ke, d7, d8, ch, d9 int32
	var ea, aZ, eb, kf, kg, aC, kh, ki, aD, ec, kj, kk, kl, ci, cj, km int32
	var kn, ko, ed, ee, ef, eg, bt, kp, kq, kr, bu, ks, kt, ku, kv, eh int32
	var kw, kx, ky, kz, ei, kA, kB, kC, kD, kE, ej, kF, kG, aE, a0, ek int32
	var a1, el, kH, kI, kJ, em, en, kK, kL, Y, ck, kM, eo, kN, ep, kO int32
	var kP, ap, eq, er, kQ, kR, Z, es, kS, et, kT, eu, kU, kV, aq, ev int32
	var ew, aF, ex, ey, ez, eA, eB, kW, kX, aa, kY, eC, kZ, eD, k0, k1 int32
	var ar, eE, eF, aG, eG, eH, eI, eJ, eK, eL, eM, eN, k2, k3, k4, eO int32
	var eP, eQ, k5, k6, k7, aH, eR, eS, eT, k8, k9, la, eU, eV, eW, lb int32
	var lc, ld, aI, eX, eY, eZ, le, lf, lg, e0, e1, e2, lh, li, lj, aJ int32
	var e3, e4, lk, ll, lm, e5, e6, ln, lo, e7, v, e8, e9, P, bv, bw int32
	var cl, fa, fb, as, cm, fc, lp, lq, n, fd, lr, ls, fe, ff, a2, lt int32
	var lu, lv, lw, ab, lx, ly, lz, lA, fg, lB, lC, fh, fi, fj, fk, a3 int32
	var lD, lE, lF, lG, ac, lH, lI, lJ, lK, fl, lL, lM, fm, fn, fo, fp int32
	var lN, lO, at, lP, fq, fr, fs, lQ, lR, lS, ft, fu, fv, fw, fx, fy int32
	var fz, fA, cn, A, lT, lU, aK, fB, fC, lV, lW, lX, fD, fE, lY, lZ int32
	var aL, fF, l1, l2, l3, fG, fH, l4, l5, aM, fI, bx, l6, l7, l8, fJ int32
	var fK, a4, l9, aN, fL, fM, fN, fO, fP, ma, mb, mc, fQ, fR, fS, md int32
	var me, ad, mf, fT, mg, fU, mh, mi, au, fV, fW, mj, mk, aO, ml, mm int32
	var aP, fX, fY, fZ, f0, f1, f2, f3, mn, mo, mp, f4, f5, co, mq, mr int32
	var ae, ms, f6, mt, f7, mu, mv, av, j, by, f8, f9, ga, mw, mx, aQ int32
	var cp, my, mz, aR, gb, gc, gd, ge, cq, gf, mA, mB, mC, gg, gh, w int32
	var Q, gi, mD, gj, mE, gk, mF, gl, mG, gm, mH, gn, mI, gp, gq, mJ int32
	var mK, mL, gr, gs, mM, mN, mO, gt, gu, mP, mQ, mR, gv, gw, mS, mT int32
	var mU, gx, gy, mV, mW, mX, cr, gz, mY, mZ, m0, gA, gB, a5, m1, m2 int32
	var m3, m4, G, a6, m5, bz, m6, m7, gC, m8, m9, af, na, gD, nb, gE int32
	var nc, nd, bA, gF, gG, ne, nf, bB, gH, ng, nh, ni, gI, gJ, a7, nj int32
	var nk, nl, nm, B, cs, nn, bC, no, np, gK, nq, nr, ct, ns, nt, nu int32
	var ag, nv, gL, nw, gM, nx, ny, cu, gN, gO, nz, nA, cv, gP, nB, nC int32
	var nD, gQ, gR, bD, bE, nE, nF, o, nG, nH, nI, nJ, gS, gT, gU, aw int32
	var gV, nK, nL, H, a8, cw, I, gW, gX, nM, nN, nO, gY, gZ, cx, nP int32
	var nQ, ah, nR, g0, nS, g1, nT, nU, ax, g2, g3, nV, nW, aS, nX, nY int32
	var aT, g4, g5, g6, g7, g8, g9, bF, ha, nZ, n0, n1, hb, hc, bG, cy int32
	var n2, n3, n4, n5, a9, n6, n7, n8, n9, C, hd, oa, he, ob, oc, hf int32
	var od, oe, ai, of, hg, og, hh, oh, oi, bH, aU, hi, hj, hk, oj, hl int32
	var ok, ol, cz, om, on, bI, hm, oo, op, oq, hn, ho, ba, or, os, ot int32
	var ou, D, cA, ov, bJ, ow, ox, hp, oy, oz, aj, hq, oA, hr, oB, hs int32
	var oC, oD, bK, ht, hu, hv, hw, hx, oE, bL, oF, oG, cB, oH, oI, bM int32
	var hy, hz, oJ, oK, oL, hA, hB, oM, oN, R, ay, cC, hC, oO, oP, p int32
	var l, cD, oQ, hD, hE, oR, oS, J, k, hF, oT, oU, oV, oW, hG, oX int32
	var oY, oZ, o0, hH, o1, o2, o3, o4, hI, o5, o6, o7, o8, hJ, o9, pa int32
	var pb, pc, hK, pd, pe, pf, pg, cE, ph, pi, pj, pk, bb, pl, pm, pn int32
	var po, S, pp, bc, pq, pr, ps, hL, pt, pu, hM, hN, hO, hP, bd, be int32
	var pv, pw, px, py, x, pz, bN, pA, pB, hQ, pC, pD, ak, pE, hR, pF int32
	var hS, pG, pH, cF, hT, hU, pI, pJ, pK, pL, pM, hV, pN, pO, hW, hX int32
	var hY, hZ, h0, bf, pP, pQ, pR, pS, T, pT, pU, cG, h1, pV, pW, pX int32
	var h2, pY, pZ, h3, h4, h5, h6, p0, p1, az, p2, h7, h8, p3, p4, p5 int32
	var h9, ia, ib, ic, id, ie, ig, ih, aV, ii, ij, p6, p7, p8, ik, il int32
	var im, in, io, ip, cH, cI, iq, K, L, bg, bh, g, h, i, ir, is int32
	var it, N, cJ, cK, iu, iv, iw, ix, iy, iz, p9, qa, qb, cL, iA, iB int32
	var iC, q, E, F, iD, c, d, e, f, iE, bO, bP, bQ, bR, bS, iF int32
	var iG, r, s, t, u, bT, iH, iI, al, bi, am, bj, bU, iJ, iK, iL int32
	var iM, iN, iO, qc, iP, qd, qe, cM, iQ, bV, qf, iR, iS, qg, qh, qi int32
	var qj, U, qk, ql, iT, cN, cO int32
	var iU, iV, iW float64
	_, _, _, _, _, _, _, _, _, _, _, _ = i6, lx, lH, lP, m5, nn, oa, ov, pp, pz, pT, p2
	an = 0
	iX = m.G0
	b = iX - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	iY = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[19])))
	if cP == an {
		goto aW
	}
	if cP == l0 {
		cN = b
		cO = an
		goto s
	}
	iZ = m.G1
	i0 = m.G6
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	m.Env.PyErr_SetString(m, i1, iZ+91444)
	a = m.M
	cN = b
	cO = -1
s:
	m.G0 = cN + 272
	return cO
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
aX:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[19]))) = l0
	bk = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[20]))) = bk
	V = 1
	if bk == 0 {
		q = V
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cS + 1
aY:
	cT = m.G1
	cU = m.Env.PyImport_AddModuleRef(m, cT+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[21]))) = cU
	if cU == 0 {
		q = V
		goto c
	}
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[22]))) = cW
	if cW == 0 {
		q = V
		goto c
	}
	cX = 0
	bW = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[19])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[21])))
	i4 = m.Env.PyObject_SetAttrString(m, i2, bW+76223, i3)
	a = m.M
	if i4 < cX {
		E = cX
		F = V
		goto d
	}
	i5 = m.G7
	bX = *(*int32)(unsafe.Add(a, uint32(i5)))
	if bX&-65536 == 51314688 {
		goto t
	}
	cY = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bX)>>(uint(cY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY + 37930
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY + 49329
	cZ = b + 64
	i6 = m.Env.PyOS_snprintf(m, cZ, int32(200), bY+66380, b+cY)
	a = m.M
	bZ = 0
	i7 = m.Env.PyErr_WarnEx(m, bZ, cZ, int32(1))
	a = m.M
	if bZ <= i7 {
		goto t
	}
	c0 = 0
	c = bZ
	d = 1
	e = c0
	f = c0
a:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if iE == 0 {
		r = c
		s = d
		t = e
		u = f
		goto e
	}
	bO = c
	bP = d
	bQ = e
	bR = f
	bS = iE
aZ:
	iF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iF {
		r = bO
		s = bP
		t = bQ
		u = bR
		goto e
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iG
	if iG != 0 {
		r = bO
		s = bP
		t = bQ
		u = bR
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	r = bO
	s = bP
	t = bQ
	u = bR
e:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bT == 0 {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iH {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iI
	if iI != 0 {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	al = r
	bi = s
	am = t
	bj = u
l:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bU == 0 {
		goto m
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iJ {
		goto m
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iK
	if iK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
m:
	if al == 0 {
		goto n
	}
	iL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iL {
		goto n
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iM
	if iM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	if am == 0 {
		goto o
	}
	iN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iN {
		goto o
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iO
	if iO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	qc = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[19])))
	if iP == 0 {
		goto a0
	}
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[20])))
	if bj^1|base.B2i32(qe == 0) != 0 {
		bV = iP
		goto a1
	}
	cM = m.G1
	Fn8610(m, cM+37925, bi, cM+2627)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[19])))
	if iQ == 0 {
		U = b
		goto i
	}
	bV = iQ
a1:
	qf = m.G1
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[19]))) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iR {
		U = b
		goto i
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iS
	if iS != 0 {
		U = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	U = b
i:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[19])))
	if ql != 0 {
		goto a2
	}
	iT = -1
a3:
	cN = U
	cO = iT
	goto s
d:
	iD = 0
	c = E
	d = F
	e = iD
	f = iD
	goto a
c:
	E = 0
	F = q
	goto d
t:
	b0 = 0
	i8 = m.G1
	c1 = m.Env.PyTuple_New(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[23]))) = c1
	if c1 == b0 {
		E = b0
		F = V
		goto d
	}
	b1 = 0
	c2 = m.G1
	c3 = m.Env.PyBytes_FromStringAndSize(m, c2+95378, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[24]))) = c3
	if c3 == b1 {
		E = b1
		F = V
		goto d
	}
	b2 = 0
	c4 = m.G1
	c5 = m.Env.PyUnicode_FromStringAndSize(m, c4+95378, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[25]))) = c5
	if c5 == b2 {
		E = b2
		F = V
		goto d
	}
	b3 = 0
	y = m.Env.PyBytes_FromStringAndSize(m, b3, int32(4740))
	a = m.M
	if y == b3 {
		E = b3
		F = V
		goto d
	}
	aW = y + 16
	c6 = 0
	c7 = c6
	b4 = c6
a4:
	i9 = m.G1
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i9+472544+b4))))
	aA = c7
	bl = ja | 65280
	ao = b4 + 1
a5:
	if bl&1 == 0 {
		goto a6
	}
	jb = m.G1
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb+472544+ao))))
	*(*uint8)(unsafe.Add(a, uint32(aW+aA))) = uint8(jc)
	c8 = 1
	bn = aA + c8
	bo = ao + c8
a7:
	if 4740 <= uint32(bn) {
		goto a8
	}
	if bl&512 == 0 {
		c7 = bn
		b4 = bo
		goto a4
	}
	aA = bn
	bl = int32(uint32(bl) >> 1)
	ao = bo
	goto a5
a8:
	if bo != 3123 {
		goto a9
	}
	b9 = 0
	bp = b9
	ca = b9
	cb = b9
ba:
	jg = m.G1
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(jg+471856+bp))))
	dc = jh & 2047
	dd = 0
	bq = m.Env.PyUnicode_DecodeUTF8(m, aW+ca, dc, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	if bq == dd {
		br = bq
		goto u
	}
	if uint32(cb) < 44 {
		br = bq
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+64))
	br = ji
u:
	if br != 0 {
		goto bb
	}
	de = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < de {
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = df
	if df != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	E = 0
	F = 1
	goto d
a6:
	c9 = ao + 2
	jd = m.G1
	da = jd + 472544 + ao
	db = int32(*(*int8)(unsafe.Add(a, uint32(da))))
	b5 = db & 255
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(da+1))))
	if db <= -1 {
		goto bc
	}
	b6 = c9
	bm = aX
	b7 = b5
w:
	b8 = bm + 3
	if b8 == 0 {
		goto bd
	}
	base.MemoryCopy(m, aW+aA, aW+(aA-(b7+bm))+-3, b8)
bd:
	bn = b8 + aA
	bo = b6
	goto a7
bc:
	if !(base.I32_extend8_s(aX) < 0) {
		b6 = c9
		bm = aX & 31
		b7 = aX<<2&384 + b5
		goto w
	}
	je = m.G1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(je+472544+ao+2))))
	b6 = ao + 3
	bm = jf
	b7 = aX<<7&16256 + b5
	goto w
x:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	E = 0
	F = iC
	goto d
a9:
	p9 = m.G1
	qa = m.G6
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	m.Env.PyErr_SetString(m, qb, p9+64509)
	a = m.M
	cL = 1
	iA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iA {
		E = 0
		F = cL
		goto d
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iB
	if iB != 0 {
		E = 0
		F = cL
		goto d
	}
	iC = cL
	goto x
be:
	jk = m.G1
	O = aW + dg
	di = m.Env.PyBytes_FromStringAndSize(m, O, int32(684))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[26]))) = di
	if di == 0 {
		goto h
	}
	jl = m.G1
	dj = m.Env.PyBytes_FromStringAndSize(m, O+684, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[27]))) = dj
	if dj == 0 {
		goto h
	}
	jm = m.G1
	dk = m.Env.PyBytes_FromStringAndSize(m, O+705, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[28]))) = dk
	if dk == 0 {
		goto h
	}
	jn = m.G1
	dl = m.Env.PyBytes_FromStringAndSize(m, O+807, int32(384))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[29]))) = dl
	if dl == 0 {
		goto h
	}
	jo = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, O+1191, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[30]))) = dm
	if dm == 0 {
		goto h
	}
	jp = m.G1
	dn = m.Env.PyBytes_FromStringAndSize(m, O+1261, int32(406))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[31]))) = dn
	if dn == 0 {
		goto h
	}
	jq = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, O+1667, int32(132))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[32]))) = do
	if do == 0 {
		goto h
	}
	jr = m.G1
	dp = m.Env.PyBytes_FromStringAndSize(m, O+1799, int32(82))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[33]))) = dp
	if dp == 0 {
		goto h
	}
	js = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, O+1881, int32(58))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[34]))) = dq
	if dq == 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dr {
		goto y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ds
	if ds != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	cc = 152
bf:
	dt = 1
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt+902756+cc)))
	jv = m.Env.PyObject_Hash(m, ju)
	a = m.M
	if jv == -1 {
		q = dt
		goto c
	}
	du = cc + 4
	if du != 864 {
		cc = du
		goto bf
	}
	cd = 0
	jw = m.G1
	dv = m.Env.PyLong_FromLong(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[35]))) = dv
	if dv == cd {
		E = cd
		F = dt
		goto d
	}
	z = 1
	jx = m.G1
	dw = m.Env.PyLong_FromLong(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[36]))) = dw
	if dw == 0 {
		q = z
		goto c
	}
	jy = m.G1
	dx = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[37]))) = dx
	if dx == 0 {
		q = z
		goto c
	}
	jz = m.G1
	dy = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[38]))) = dy
	if dy == 0 {
		q = z
		goto c
	}
	jA = m.G1
	dz = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[39]))) = dz
	if dz == 0 {
		q = z
		goto c
	}
	jB = m.G1
	dA = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[40]))) = dA
	if dA == 0 {
		q = z
		goto c
	}
	jC = m.G1
	dB = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[41]))) = dB
	if dB == 0 {
		q = z
		goto c
	}
	jD = m.G1
	dC = m.Env.PyLong_FromLong(m, int32(55296))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[42]))) = dC
	if dC == 0 {
		q = z
		goto c
	}
	jE = m.G1
	dD = m.Env.PyLong_FromLong(m, int32(56319))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[43]))) = dD
	if dD == 0 {
		q = z
		goto c
	}
	jF = m.G1
	dE = m.Env.PyLong_FromLong(m, int32(56320))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[44]))) = dE
	if dE == 0 {
		q = z
		goto c
	}
	jG = m.G1
	dF = m.Env.PyLong_FromLong(m, int32(57343))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[45]))) = dF
	if dF == 0 {
		q = z
		goto c
	}
	jH = m.G1
	dG = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[46]))) = dG
	if dG == 0 {
		q = z
		goto c
	}
	bs = 0
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI != 0 {
		N = bs
		goto f
	}
	jJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = jJ
	dH = 1
	aY = m.Env.PyTuple_Pack(m, dH, b)
	a = m.M
	if aY == 0 {
		goto bg
	}
	dI = m.G1
	dJ = Fn8599(m, 0, dI+765728, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[47]))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dK {
		dM = dJ
		goto bh
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dL
	if dL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bi:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[47])))
	dM = jL
bh:
	if dM != 0 {
		goto bj
	}
bg:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM != 0 {
		cJ = bs
		cK = dH
		goto p
	}
bj:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN != 0 {
		N = bs
		goto f
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[48])))
	if jP == 0 {
		goto z
	}
	dN = 0
	ce = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[19])))
	jR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[49])))
	jS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[50])))
	jT = m.Env.PyObject_SetAttr(m, jQ, jR, jS)
	a = m.M
	if dN <= jT {
		goto z
	}
	dO = 1
	c = 0
	d = dO
	e = dN
	f = dO
	goto a
bb:
	jj = m.G1
	*(*int32)(unsafe.Add(a, uint32(jj+902756+bp+152))) = br
	dg = ca + dc
	dh = cb + 1
	if dh != 169 {
		bp = bp + 4
		ca = dg
		cb = dh
		goto ba
	}
	goto be
h:
	iu = 1
	iv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iv {
		iy = 0
		goto bk
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iw
	ix = 0
	if iw == ix {
		iC = iu
		goto x
	}
	iy = ix
bk:
	iz = 0
	c = iz
	d = iu
	e = iy
	f = iz
	goto a
p:
	c = cJ
	d = cK
	e = 0
	f = 1
	goto a
f:
	cJ = N
	cK = 1
	goto p
z:
	cf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cf == 0 {
		N = bs
		goto f
	}
	jU = m.G1
	jV = m.Env.PyDict_GetItemString(m, cf, jU+37930)
	a = m.M
	if jV != 0 {
		goto bl
	}
	dP = 0
	dQ = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[19])))
	jX = m.Env.PyDict_SetItemString(m, cf, dQ+37930, jW)
	a = m.M
	if jX < dP {
		N = dP
		goto f
	}
bl:
	dR = 0
	jY = Fn8600(m)
	a = m.M
	if jY < dR {
		N = dR
		goto f
	}
	dS = 0
	jZ = Fn8601(m)
	a = m.M
	if jZ < dS {
		N = dS
		goto f
	}
	dT = 0
	j0 = Fn8602(m)
	a = m.M
	if j0 < dT {
		N = dT
		goto f
	}
	dU = 0
	j1 = Fn8603(m)
	a = m.M
	if j1 < dU {
		N = dU
		goto f
	}
	dV = 0
	j2 = Fn8604(m)
	a = m.M
	if j2 < dV {
		N = dV
		goto f
	}
	dW = 0
	dX = 1
	j3 = Fn8605(m)
	a = m.M
	if !(dW <= j3) {
		c = dW
		d = 1
		e = 0
		f = dX
		goto a
	}
	cg = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[51])))
	W = Fn8606(m, j5, cg, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	if W != 0 {
		goto bm
	}
	g = cg
	h = 3
	i = dX
b:
	c = g
	d = h
	e = 0
	f = i
	goto a
A:
	bO = 0
	bP = ir
	bQ = is
	bR = 1
	bS = it
	goto aZ
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	dY = 0
	dZ = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[20])))
	j7 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[51])))
	j8 = m.Env.PyDict_SetItem(m, j6, j7, W)
	a = m.M
	if !(dY <= j8) {
		ir = 3
		is = dY
		it = W
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d0 {
		goto B
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d1
	if d1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d2
	d3 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j9
	d4 = 1
	ka = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[53])))
	X = Fn8606(m, ka, b+64, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	if X == 0 {
		g = d2
		h = 5
		i = d4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	kb = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[52])))
	aB = Fn8607(m, X, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	if aB == 0 {
		ir = 5
		is = 0
		it = X
		goto A
	}
	d6 = 0
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[20])))
	ke = m.Env.PyDict_SetItem(m, kd, d5, aB)
	a = m.M
	if !(d6 <= ke) {
		g = d6
		h = 5
		i = 1
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto C
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		goto D
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ea
	if ea != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8608(m, aZ, b+60, b+48, b+44)
	a = m.M
	eb = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[55])))
	aC = Fn8606(m, kg, b+64, 1)
	a = m.M
	if aC == 0 {
		ci = ch
		goto E
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[54])))
	aD = Fn8607(m, aC, ki)
	a = m.M
	if aD == 0 {
		ci = ch
		goto E
	}
	ec = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[20])))
	kk = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[56])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, aD)
	a = m.M
	if 0 <= kl {
		goto bn
	}
	ci = aD
E:
	Fn8597(m, aC)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	Fn8597(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	km = m.G3
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = Fn8609(m, aZ, kn)
	a = m.M
	if ko != 0 {
		goto bo
	}
	eh = 7
bp:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8612(m, aZ, kw, kx, ky)
	a = m.M
	g = cj
	h = eh
	i = 1
	goto b
F:
	ej = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kG
	aE = Fn8613(m, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	a0 = 1
	ek = 11
	if aE == 0 {
		bg = ek
		bh = a0
		goto k
	}
	a1 = 0
	el = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[20])))
	kI = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[59])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, aE)
	a = m.M
	if kJ < a1 {
		g = a1
		h = ek
		i = a0
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < em {
		goto G
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = en
	if en != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[51])))
	Y = Fn8614(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	ck = 13
	if Y == 0 {
		g = a1
		h = ck
		i = a0
		goto b
	}
	kM = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[60])))
	kN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if ep == 0 {
		goto bq
	}
	kO = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, Y, eo)
	a = m.M
	ap = kO
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	if ap == 0 {
		g = a1
		h = ck
		i = a0
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eq {
		goto H
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = er
	if er != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[51])))
	Z = Fn8614(m, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	es = 0
	if Z == es {
		c = a1
		d = ck
		e = es
		f = a0
		goto a
	}
	kS = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[61])))
	kT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if eu == 0 {
		goto bs
	}
	kU = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, Z, et)
	a = m.M
	aq = kU
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	if aq == 0 {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	aF = Fn8615(m, ap, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	if aF == 0 {
		goto K
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ex {
		goto L
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ey
	if ey != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
L:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eA {
		goto M
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eB
	if eB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
M:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[51])))
	aa = Fn8614(m, kX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	if aa == 0 {
		iq = ez
		goto N
	}
	kY = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[62])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if eD == 0 {
		goto bu
	}
	k0 = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, aa, eC)
	a = m.M
	ar = k0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	if ar == 0 {
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eE {
		goto O
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eF
	if eF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	aG = Fn8615(m, aF, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	if aG == 0 {
		goto I
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eG {
		goto P
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eH
	if eH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Q:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	eM = 1
	eN = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[20])))
	k3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[63])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, aG)
	a = m.M
	if eL <= k4 {
		goto bw
	}
	g = eI
	h = 13
	i = eM
	goto b
bx:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8597(m, kz)
	a = m.M
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	kA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8597(m, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	kB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8597(m, kB)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8612(m, aZ, kC, kD, kE)
	a = m.M
	goto F
bo:
	bu = m.G1
	Fn8610(m, bu+37930, 7, bu+2627)
	a = m.M
	Fn8611(m, aZ, b+56, b+52, b+40)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[20])))
	kt = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[56])))
	ku = m.G5
	kv = m.Env.PyDict_SetItem(m, ks, kt, ku)
	a = m.M
	if 0 <= kv {
		goto bx
	}
	eh = 9
	goto bp
bn:
	ed = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ed {
		goto R
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ee
	if ee != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto S
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
S:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	kp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8597(m, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	kq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8597(m, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	kr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8597(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt
	goto F
k:
	g = 0
	h = bg
	i = bh
	goto b
bq:
	kP = m.Env.PyObject_GetAttr(m, Y, eo)
	a = m.M
	ap = kP
	goto br
bs:
	kV = m.Env.PyObject_GetAttr(m, Z, et)
	a = m.M
	aq = kV
	goto bt
g:
	r = 0
	s = K
	t = L
	u = 1
	goto e
N:
	K = 13
	L = iq
	goto g
I:
	iq = 0
	goto N
K:
	g = 0
	h = 13
	i = 1
	goto b
bu:
	k1 = m.Env.PyObject_GetAttr(m, aa, eC)
	a = m.M
	ar = k1
	goto bv
bw:
	eO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eO {
		goto T
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eP
	if eP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
T:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[64])))
	iU = Fn8616(m, k6)
	a = m.M
	if base.F64_ne(iU, float64(-1)) != 0 {
		goto by
	}
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 != 0 {
		g = 0
		h = 15
		i = eM
		goto b
	}
by:
	aH = m.Env.PyFloat_FromDouble(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	if aH == 0 {
		K = 15
		L = eQ
		goto g
	}
	eR = 0
	eS = 1
	eT = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[20])))
	k9 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[65])))
	la = m.Env.PyDict_SetItem(m, k8, k9, aH)
	a = m.M
	if !(eR <= la) {
		g = eR
		h = 15
		i = eS
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto U
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
U:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[66])))
	iV = Fn8616(m, lc)
	a = m.M
	if base.F64_ne(iV, float64(-1)) != 0 {
		goto bz
	}
	ld = m.Env.PyErr_Occurred(m)
	a = m.M
	if ld != 0 {
		g = 0
		h = 16
		i = eS
		goto b
	}
bz:
	aI = m.Env.PyFloat_FromDouble(m, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	if aI == 0 {
		K = 16
		L = eW
		goto g
	}
	eX = 0
	eY = 1
	eZ = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[20])))
	lf = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[67])))
	lg = m.Env.PyDict_SetItem(m, le, lf, aI)
	a = m.M
	if !(eX <= lg) {
		g = eX
		h = 16
		i = eY
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e0 {
		goto V
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e1
	if e1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
V:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[68])))
	iW = Fn8616(m, li)
	a = m.M
	if base.F64_ne(iW, float64(-1)) != 0 {
		goto bA
	}
	lj = m.Env.PyErr_Occurred(m)
	a = m.M
	if lj != 0 {
		g = 0
		h = 17
		i = eY
		goto b
	}
bA:
	aJ = m.Env.PyFloat_FromDouble(m, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	if aJ == 0 {
		K = 17
		L = e2
		goto g
	}
	e3 = 0
	e4 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[20])))
	ll = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[69])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, aJ)
	a = m.M
	if !(e3 <= lm) {
		g = e3
		h = 17
		i = 1
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e5 {
		goto W
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e6
	if e6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	ln = m.G24
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lo
	e7 = 1
	v = m.Env.PyTuple_FromArray(m, b+64, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	if v == 0 {
		e8 = 0
		r = e8
		s = 20
		t = e8
		u = e7
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e9 + 1
bB:
	P = Fn8617(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	bv = 1
	bw = 20
	cl = 0
	if P == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fa {
		goto X
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fb
	if fb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	as = Fn8618(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	if as == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	cm = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[58])))
	lp = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[70])))
	lq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[71])))
	n = Fn8619(m, as, P, fc, fc, lp, lq)
	a = m.M
	if n == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	if P == v {
		goto bC
	}
	fd = 0
	lr = m.G1
	ls = m.Env.PyDict_SetItemString(m, n, lr+76538, v)
	a = m.M
	if ls < fd {
		c = n
		d = bw
		e = fd
		f = bv
		goto a
	}
bC:
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fe {
		goto Y
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ff
	if ff != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	a2 = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[72])))
	lu = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[70])))
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[20])))
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[73])))
	ab = Fn8620(m, a2+765584, lt, lu, lv, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	if ab == 0 {
		r = n
		s = 31
		t = 0
		u = 1
		goto e
	}
	lx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lz = m.G9
	lA = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[74])))
	if ly != lz {
		goto bD
	}
	lB = m.Env.PyDict_SetItem(m, n, fg, ab)
	a = m.M
	fh = lB
bE:
	fi = 0
	if fi <= fh {
		goto bF
	}
	c = n
	d = 31
	e = fi
	f = 1
	goto a
bD:
	lC = m.Env.PyObject_SetItem(m, n, fg, ab)
	a = m.M
	fh = lC
	goto bE
bF:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fj {
		goto Z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fk
	if fk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	a3 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[75])))
	lE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[70])))
	lF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[20])))
	lG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[76])))
	ac = Fn8620(m, a3+765600, lD, lE, lF, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ac == 0 {
		r = n
		s = 42
		t = 0
		u = 1
		goto e
	}
	lH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lJ = m.G9
	lK = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[77])))
	if lI != lJ {
		goto bG
	}
	lL = m.Env.PyDict_SetItem(m, n, fl, ac)
	a = m.M
	fm = lL
bH:
	fn = 0
	if fn <= fm {
		goto bI
	}
	c = n
	d = 42
	e = fn
	f = 1
	goto a
bG:
	lM = m.Env.PyObject_SetItem(m, n, fl, ac)
	a = m.M
	fm = lM
	goto bH
bI:
	fo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[58])))
	at = Fn8621(m, as, lO, P, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	if at == 0 {
		r = n
		s = 20
		t = 0
		u = 1
		goto e
	}
	lP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	fq = 0
	fr = 1
	fs = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[20])))
	lR = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[58])))
	lS = m.Env.PyDict_SetItem(m, lQ, lR, at)
	a = m.M
	if !(fq <= lS) {
		c = n
		d = 20
		e = fq
		f = fr
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ft {
		goto ab
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fu
	if fu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		goto ac
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fw
	if fw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	fx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fx {
		goto ad
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fy
	if fy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	fz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fz {
		goto ae
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fA
	if fA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		g = cn
		h = 47
		i = fr
		goto b
	}
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[69])))
	aK = Fn8614(m, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	if aK != 0 {
		goto bJ
	}
	cH = 47
	cI = 0
af:
	r = A
	s = cH
	t = cI
	u = 1
	goto e
bJ:
	fB = 0
	fC = 47
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[78])))
	lX = m.Env.PyDict_SetItem(m, A, lW, aK)
	a = m.M
	if lX < fB {
		ip = fB
		goto ag
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fD {
		goto ah
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fE
	if fE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ah:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[67])))
	aL = Fn8614(m, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	if aL != 0 {
		goto bK
	}
	cH = 48
	cI = 0
	goto af
ag:
	c = A
	d = fC
	e = ip
	f = 1
	goto a
bK:
	fF = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[79])))
	l3 = m.Env.PyDict_SetItem(m, A, l2, aL)
	a = m.M
	if l3 < fF {
		ip = fF
		goto ag
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		goto ai
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fH
	if fH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ai:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[65])))
	aM = Fn8614(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if aM == 0 {
		cH = 49
		cI = 0
		goto af
	}
	fI = 0
	bx = 1
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[65])))
	l8 = m.Env.PyDict_SetItem(m, A, l7, aM)
	a = m.M
	if !(fI <= l8) {
		c = A
		d = fC
		e = fI
		f = bx
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fJ {
		goto aj
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fK
	if fK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aj:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	l9 = m.G32
	aN = Fn8622(m, l9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn8597(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	fL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fL {
		goto ak
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fM
	if fM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	fN = 46
	if aN == 0 {
		g = a4
		h = fN
		i = bx
		goto b
	}
	fO = 0
	fP = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[20])))
	mb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[80])))
	mc = m.Env.PyDict_SetItem(m, ma, mb, aN)
	a = m.M
	if !(fO <= mc) {
		c = 0
		d = fN
		e = fO
		f = bx
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fQ {
		goto al
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fR
	if fR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fS
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[51])))
	ad = Fn8614(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	if ad == 0 {
		g = fS
		h = 53
		i = bx
		goto b
	}
	mf = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[81])))
	mg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if fU == 0 {
		goto bL
	}
	mh = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, ad, fT)
	a = m.M
	au = mh
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	if au != 0 {
		goto bN
	}
	K = 53
	L = 0
	goto g
bL:
	mi = m.Env.PyObject_GetAttr(m, ad, fT)
	a = m.M
	au = mi
	goto bM
bN:
	fV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fV {
		goto am
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fW
	if fW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[63])))
	aO = Fn8614(m, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	if aO == 0 {
		g = 0
		h = 53
		i = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = Fn8622(m, au, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	fX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fX {
		goto an
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fY
	if fY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fZ {
		goto ao
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f0
	if f0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	if aP == 0 {
		K = 53
		L = f1
		goto g
	}
	f2 = 0
	f3 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[20])))
	mo = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[83])))
	mp = m.Env.PyDict_SetItem(m, mn, mo, aP)
	a = m.M
	if !(f2 <= mp) {
		g = f2
		h = 53
		i = 1
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f4 {
		goto ap
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f5
	if f5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ap:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[51])))
	ae = Fn8614(m, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	if ae == 0 {
		al = co
		bi = 54
		am = 0
		bj = 1
		goto l
	}
	ms = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[81])))
	mt = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if f7 == 0 {
		goto bO
	}
	mu = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, ae, f6)
	a = m.M
	av = mu
bP:
	j = 1
	by = 54
	f8 = 0
	if av != 0 {
		goto bQ
	}
	c = 0
	d = by
	e = f8
	f = j
	goto a
bO:
	mv = m.Env.PyObject_GetAttr(m, ae, f6)
	a = m.M
	av = mv
	goto bP
bQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f9 {
		goto aq
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ga
	if ga != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[63])))
	aQ = Fn8614(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	if aQ == 0 {
		c = av
		d = by
		e = f8
		f = j
		goto a
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = Fn8622(m, av, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn8597(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	gb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gb {
		goto ar
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gc
	if gc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gd {
		goto as
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ge
	if ge != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	if aR == 0 {
		bg = by
		bh = j
		goto k
	}
	cq = 0
	gf = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[20])))
	mB = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[85])))
	mC = m.Env.PyDict_SetItem(m, mA, mB, aR)
	a = m.M
	if mC < cq {
		g = cq
		h = by
		i = j
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gg {
		goto at
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gh
	if gh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
at:
	w = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	Q = 56
	if w == 0 {
		g = cq
		h = Q
		i = j
		goto b
	}
	gi = 0
	mD = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[86])))
	mE = m.Env.PyDict_SetItem(m, w, gj, gj)
	a = m.M
	if mE < gi {
		g = gi
		h = Q
		i = j
		goto b
	}
	gk = 0
	mF = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[87])))
	mG = m.Env.PyDict_SetItem(m, w, gl, gl)
	a = m.M
	if mG < gk {
		g = gk
		h = Q
		i = j
		goto b
	}
	gm = 0
	mH = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[88])))
	mI = m.Env.PyDict_SetItem(m, w, gn, gn)
	a = m.M
	if mI < gm {
		g = gm
		h = Q
		i = j
		goto b
	}
	gp = 0
	gq = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[89])))
	mK = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[90])))
	mL = m.Env.PyDict_SetItem(m, w, mJ, mK)
	a = m.M
	if mL < gp {
		g = gp
		h = Q
		i = j
		goto b
	}
	gr = 0
	gs = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[91])))
	mN = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[92])))
	mO = m.Env.PyDict_SetItem(m, w, mM, mN)
	a = m.M
	if mO < gr {
		g = gr
		h = Q
		i = j
		goto b
	}
	gt = 0
	gu = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[93])))
	mQ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[94])))
	mR = m.Env.PyDict_SetItem(m, w, mP, mQ)
	a = m.M
	if mR < gt {
		g = gt
		h = Q
		i = j
		goto b
	}
	gv = 0
	gw = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[95])))
	mT = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[96])))
	mU = m.Env.PyDict_SetItem(m, w, mS, mT)
	a = m.M
	if mU < gv {
		g = gv
		h = Q
		i = j
		goto b
	}
	gx = 0
	gy = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[97])))
	mW = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[98])))
	mX = m.Env.PyDict_SetItem(m, w, mV, mW)
	a = m.M
	if !(gx <= mX) {
		c = 0
		d = Q
		e = gx
		f = j
		goto a
	}
	cr = 0
	gz = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[20])))
	mZ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[99])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, w)
	a = m.M
	if !(cr <= m0) {
		g = cr
		h = 55
		i = j
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	a5 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[100])))
	m2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[70])))
	m3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[20])))
	m4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[101])))
	G = Fn8620(m, a5+765616, m1, m2, m3, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	a6 = 60
	if G == 0 {
		g = cr
		h = a6
		i = j
		goto b
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	bz = 0
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[102])))
	gC = m.Env.PyObject_CallObject(m, m7, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = gC
	if gC == 0 {
		c = 0
		d = a6
		e = bz
		f = j
		goto a
	}
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[83])))
	af = Fn8614(m, m9)
	a = m.M
	if af == 0 {
		c = 0
		d = a6
		e = bz
		f = j
		goto a
	}
	na = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[103])))
	nb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if gE == 0 {
		goto bR
	}
	nc = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, af, gD)
	a = m.M
	bA = nc
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	if bA == 0 {
		c = af
		d = a6
		e = bz
		f = j
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gF {
		goto av
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gG
	if gG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
av:
	ne = *(*int32)(unsafe.Add(a, uint32(G)+56))
	*(*int32)(unsafe.Add(a, uint32(ne)+8)) = bA
	nf = m.G2
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = nf + 4754
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	gH = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[20])))
	nh = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[100])))
	ni = m.Env.PyDict_SetItem(m, ng, nh, G)
	a = m.M
	if ni < bB {
		g = bB
		h = a6
		i = j
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gI {
		goto aw
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gJ
	if gJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	a7 = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[104])))
	nk = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[70])))
	nl = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[20])))
	nm = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[105])))
	B = Fn8620(m, a7+765632, nj, nk, nl, nm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	cs = 70
	if B == 0 {
		g = bB
		h = cs
		i = j
		goto b
	}
	nn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	bC = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[106])))
	gK = m.Env.PyObject_CallObject(m, np, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = gK
	if gK == bC {
		g = bC
		h = cs
		i = j
		goto b
	}
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[99])))
	ct = Fn8614(m, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct
	if ct == 0 {
		goto q
	}
	ns = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(ns)+8)) = ct
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[85])))
	ag = Fn8614(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	if ag == 0 {
		goto q
	}
	nv = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[103])))
	nw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if gM == 0 {
		goto bT
	}
	nx = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, ag, gL)
	a = m.M
	cu = nx
bU:
	if cu == 0 {
		goto q
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gN {
		goto ax
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gO
	if gO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ax:
	nz = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(nz)+12)) = cu
	nA = m.G2
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = nA + 4755
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	gP = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[20])))
	nC = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[104])))
	nD = m.Env.PyDict_SetItem(m, nB, nC, B)
	a = m.M
	if cv <= nD {
		goto bV
	}
	c = 0
	d = cs
	e = cv
	f = j
	goto a
bR:
	nd = m.Env.PyObject_GetAttr(m, af, gD)
	a = m.M
	bA = nd
	goto bS
q:
	c = bC
	d = 71
	e = 0
	f = j
	goto a
bT:
	ny = m.Env.PyObject_GetAttr(m, ag, gL)
	a = m.M
	cu = ny
	goto bU
bV:
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto ay
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gR
	if gR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = 131
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[56])))
	o = Fn8614(m, nF)
	a = m.M
	if o == bD {
		g = bD
		h = bE
		i = j
		goto b
	}
	nG = m.G12
	if o == nG {
		goto az
	}
	nH = m.G11
	if o == nH {
		goto az
	}
	nI = m.G5
	if o != nI {
		goto bW
	}
az:
	nJ = m.G12
	gU = base.B2i32(o == nJ)
bX:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if gU != 0 {
		goto bY
	}
	if 1073741823 < aw {
		goto aA
	}
	gV = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gV
	if gV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aA:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[104])))
	H = Fn8614(m, nL)
	a = m.M
	if H == 0 {
		g = bD
		h = bE
		i = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a8 < 1073741824 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	I = H
j:
	gW = 0
	gX = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[20])))
	nN = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[54])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, I)
	a = m.M
	if gW <= nO {
		goto b0
	}
	c = 0
	d = bE
	e = gW
	f = j
	goto a
bW:
	gS = 0
	gT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if gS <= gT {
		gU = gT
		goto bX
	}
	c = o
	d = bE
	e = gS
	f = j
	goto a
aB:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	I = cw
	goto j
bZ:
	*(*int32)(unsafe.Add(a, uint32(H))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	if a8 == 1073741823 {
		I = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		I = H
		goto j
	}
	cw = H
	goto aB
bY:
	if !(aw < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
		I = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if aw == 1073741823 {
		I = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw == 0 {
		cw = o
		goto aB
	}
	I = o
	goto j
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gY {
		goto aC
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gZ
	if gZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cx
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[51])))
	ah = Fn8614(m, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if ah == cx {
		in = cx
		io = j
		goto aD
	}
	nR = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[81])))
	nS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if g1 == 0 {
		goto b1
	}
	nT = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, ah, g0)
	a = m.M
	ax = nT
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	if ax != 0 {
		goto b3
	}
	K = 133
	L = 0
	goto g
aD:
	g = in
	h = 133
	i = io
	goto b
b1:
	nU = m.Env.PyObject_GetAttr(m, ah, g0)
	a = m.M
	ax = nU
	goto b2
b3:
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g2 {
		goto aE
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g3
	if g3 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aE:
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[63])))
	aS = Fn8614(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	if aS == 0 {
		g = 0
		h = 133
		i = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = Fn8622(m, ax, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	g4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g4 {
		goto aF
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g5
	if g5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < g6 {
		goto aG
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g7
	if g7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aG:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	if aT == 0 {
		K = 133
		L = g8
		goto g
	}
	g9 = 0
	bF = 1
	ha = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[20])))
	n0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[108])))
	n1 = m.Env.PyDict_SetItem(m, nZ, n0, aT)
	a = m.M
	if n1 < g9 {
		in = g9
		io = bF
		goto aD
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hb {
		goto aH
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hc
	if hc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aH:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG
	cy = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[20])))
	n3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[109])))
	n4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[110])))
	n5 = m.Env.PyDict_SetItem(m, n2, n3, n4)
	a = m.M
	if !(bG <= n5) {
		g = bG
		h = 134
		i = bF
		goto b
	}
	a9 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[111])))
	n7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[70])))
	n8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[20])))
	n9 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[112])))
	C = Fn8620(m, a9+765648, n6, n7, n8, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	hd = 137
	if C == 0 {
		g = bG
		h = hd
		i = bF
		goto b
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	he = 0
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[106])))
	hf = m.Env.PyObject_CallObject(m, oc, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = hf
	if hf == 0 {
		c = 0
		d = hd
		e = he
		f = bF
		goto a
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[108])))
	ai = Fn8614(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	if ai == 0 {
		K = 138
		L = 0
		goto g
	}
	of = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[103])))
	og = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if hh == 0 {
		goto b4
	}
	oh = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, ai, hg)
	a = m.M
	bH = oh
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	aU = 1
	hi = 138
	if bH == 0 {
		bg = hi
		bh = aU
		goto k
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hj {
		goto aI
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hk
	if hk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	oj = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(oj)+8)) = bH
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hl
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[109])))
	cz = Fn8614(m, ol)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	if cz != 0 {
		goto b6
	}
	c = 0
	d = hi
	e = hl
	f = aU
	goto a
b4:
	oi = m.Env.PyObject_GetAttr(m, ai, hg)
	a = m.M
	bH = oi
	goto b5
b6:
	om = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(om)+12)) = cz
	on = m.G2
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = on + 4756
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	hm = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[20])))
	op = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[111])))
	oq = m.Env.PyDict_SetItem(m, oo, op, C)
	a = m.M
	if !(bI <= oq) {
		c = bI
		d = 137
		e = 0
		f = aU
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hn {
		goto aJ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ho
	if ho != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	ba = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[113])))
	os = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[70])))
	ot = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[20])))
	ou = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[114])))
	D = Fn8620(m, ba+765664, or, os, ot, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	cA = 221
	if D == 0 {
		g = bI
		h = cA
		i = aU
		goto b
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	bJ = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[106])))
	hp = m.Env.PyObject_CallObject(m, ox, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = hp
	if hp == bJ {
		g = bJ
		h = cA
		i = aU
		goto b
	}
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[108])))
	aj = Fn8614(m, oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	hq = 0
	if aj == hq {
		c = bJ
		d = cA
		e = hq
		f = aU
		goto a
	}
	oA = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[103])))
	oB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(oB)+72))
	if hs == 0 {
		goto b7
	}
	oC = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, aj, hr)
	a = m.M
	bK = oC
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	ht = 221
	hu = 1
	if bK != 0 {
		goto b9
	}
	hv = 0
	r = hv
	s = ht
	t = hv
	u = hu
	goto e
b7:
	oD = m.Env.PyObject_GetAttr(m, aj, hr)
	a = m.M
	bK = oD
	goto b8
b9:
	hw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hw {
		goto aK
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hx
	if hx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aK:
	oE = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(oE)+8)) = bK
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[109])))
	cB = Fn8614(m, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	if cB == bL {
		r = bL
		s = ht
		t = bL
		u = hu
		goto e
	}
	oH = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(oH)+12)) = cB
	oI = m.G2
	*(*int32)(unsafe.Add(a, uint32(D)+72)) = oI + 4757
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	hy = 1
	hz = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[20])))
	oK = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[113])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, D)
	a = m.M
	if !(bM <= oL) {
		g = bM
		h = 221
		i = hy
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hA {
		goto aL
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hB
	if hB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aL:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[115])))
	R = Fn8617(m, oN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	if R == 0 {
		g = bM
		h = 266
		i = hy
		goto b
	}
	ay = Fn8618(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	if ay == 0 {
		K = 266
		L = 0
		goto g
	}
	cC = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[57])))
	oO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[70])))
	oP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[116])))
	p = Fn8619(m, ay, R, hC, hC, oO, oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	l = 1
	cD = 0
	if p == cD {
		im = cD
		goto aM
	}
	oQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[115])))
	if R == hD {
		goto aN
	}
	hE = 0
	oR = m.G1
	oS = m.Env.PyDict_SetItemString(m, p, oR+76538, hD)
	a = m.M
	if hE <= oS {
		goto aN
	}
	c = 0
	d = 266
	e = hE
	f = l
	goto a
aM:
	c = im
	d = 266
	e = 0
	f = l
	goto a
aN:
	J = 296
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		g = cD
		h = J
		i = l
		goto b
	}
	hF = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[117])))
	oV = m.G5
	oW = m.Env.PyDict_SetItem(m, k, oU, oV)
	a = m.M
	if !(hF <= oW) {
		c = k
		d = J
		e = hF
		f = l
		goto a
	}
	hG = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[118])))
	oZ = m.G5
	o0 = m.Env.PyDict_SetItem(m, k, oY, oZ)
	a = m.M
	if !(hG <= o0) {
		c = k
		d = J
		e = hG
		f = l
		goto a
	}
	hH = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[119])))
	o3 = m.G5
	o4 = m.Env.PyDict_SetItem(m, k, o2, o3)
	a = m.M
	if !(hH <= o4) {
		c = k
		d = J
		e = hH
		f = l
		goto a
	}
	hI = 0
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[120])))
	o7 = m.G5
	o8 = m.Env.PyDict_SetItem(m, k, o6, o7)
	a = m.M
	if !(hI <= o8) {
		c = k
		d = J
		e = hI
		f = l
		goto a
	}
	hJ = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[121])))
	pb = m.G12
	pc = m.Env.PyDict_SetItem(m, k, pa, pb)
	a = m.M
	if !(hJ <= pc) {
		c = k
		d = J
		e = hJ
		f = l
		goto a
	}
	hK = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[122])))
	pf = m.G5
	pg = m.Env.PyDict_SetItem(m, k, pe, pf)
	a = m.M
	if !(hK <= pg) {
		c = k
		d = J
		e = hK
		f = l
		goto a
	}
	cE = 0
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[123])))
	pj = m.G5
	pk = m.Env.PyDict_SetItem(m, k, pi, pj)
	a = m.M
	if !(cE <= pk) {
		c = k
		d = J
		e = cE
		f = l
		goto a
	}
	bb = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[124])))
	pm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[70])))
	pn = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[20])))
	po = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[125])))
	S = Fn8620(m, bb+765680, pl, pm, pn, po)
	a = m.M
	if S == 0 {
		c = k
		d = J
		e = cE
		f = l
		goto a
	}
	pp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = k
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bc + 1
	if bc == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	pq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pr = m.G9
	ps = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[74])))
	if pq != pr {
		goto ca
	}
	pt = m.Env.PyDict_SetItem(m, p, hL, S)
	a = m.M
	hM = pt
cb:
	hN = 0
	if hN <= hM {
		goto cc
	}
	c = hN
	d = J
	e = S
	f = l
	goto a
ca:
	pu = m.Env.PyObject_SetItem(m, p, hL, S)
	a = m.M
	hM = pu
	goto cb
cc:
	hO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hO {
		goto aO
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hP
	if hP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	bd = 353
	be = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[126])))
	pw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[70])))
	px = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[20])))
	py = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[127])))
	x = Fn8620(m, be+765696, pv, pw, px, py)
	a = m.M
	if x == 0 {
		bg = bd
		bh = l
		goto k
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	bN = 0
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[102])))
	hQ = m.Env.PyObject_CallObject(m, pB, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = hQ
	if hQ == bN {
		c = bN
		d = bd
		e = x
		f = l
		goto a
	}
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[108])))
	ak = Fn8614(m, pD)
	a = m.M
	if ak == 0 {
		c = bN
		d = bd
		e = x
		f = l
		goto a
	}
	pE = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[103])))
	pF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(pF)+72))
	if hS == 0 {
		goto cd
	}
	pG = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, ak, hR)
	a = m.M
	cF = pG
ce:
	if cF != 0 {
		goto cf
	}
	c = ak
	d = bd
	e = x
	f = l
	goto a
cd:
	pH = m.Env.PyObject_GetAttr(m, ak, hR)
	a = m.M
	cF = pH
	goto ce
cf:
	hT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hT {
		goto aP
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hU
	if hU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	pI = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(pI)+8)) = cF
	pJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = pJ + 4758
	pK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pL = m.G9
	pM = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[128])))
	if pK != pL {
		goto cg
	}
	pN = m.Env.PyDict_SetItem(m, p, hV, x)
	a = m.M
	hW = pN
ch:
	hX = 0
	if hW < hX {
		c = hX
		d = bd
		e = x
		f = l
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto aQ
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hZ
	if hZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aQ:
	h0 = 364
	bf = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[129])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[70])))
	pR = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[20])))
	pS = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[130])))
	T = Fn8620(m, bf+765712, pP, pQ, pR, pS)
	a = m.M
	if T == 0 {
		bg = h0
		bh = l
		goto k
	}
	pT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	pU = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cG
	h1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < h1 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = h1 + 1
ci:
	pV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pW = m.G9
	pX = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[132])))
	if pV != pW {
		goto cj
	}
	pY = m.Env.PyDict_SetItem(m, p, h2, T)
	a = m.M
	h3 = pY
ck:
	h4 = 0
	if h3 < h4 {
		c = h4
		d = h0
		e = T
		f = l
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aR:
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[57])))
	az = Fn8621(m, ay, p1, R, p)
	a = m.M
	if az != 0 {
		goto cl
	}
	im = 0
	goto aM
cg:
	pO = m.Env.PyObject_SetItem(m, p, hV, x)
	a = m.M
	hW = pO
	goto ch
cj:
	pZ = m.Env.PyObject_SetItem(m, p, h2, T)
	a = m.M
	h3 = pZ
	goto ck
cl:
	p2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	h7 = 0
	h8 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[20])))
	p4 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[57])))
	p5 = m.Env.PyDict_SetItem(m, p3, p4, az)
	a = m.M
	if !(h7 <= p5) {
		c = h7
		d = 266
		e = az
		f = l
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h9 {
		goto aS
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ia
	if ia != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aS:
	ib = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ib {
		goto aT
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ic
	if ic != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < id {
		goto aU
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ie
	if ie != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ig {
		goto aV
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ih
	if ih != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	aV = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	if aV == 0 {
		cJ = 0
		cK = 1
		goto p
	}
	ii = 0
	ij = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[20])))
	p7 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[133])))
	p8 = m.Env.PyDict_SetItem(m, p6, p7, aV)
	a = m.M
	if p8 < ii {
		N = ii
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ik {
		U = b
		goto i
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = il
	if il != 0 {
		U = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	U = b
	goto i
a0:
	qg = m.Env.PyErr_Occurred(m)
	a = m.M
	if qg != 0 {
		U = b
		goto i
	}
	qh = m.G1
	qi = m.G3
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	m.Env.PyErr_SetString(m, qj, qh+37925)
	a = m.M
	U = b
	goto i
a2:
	iT = 0
	goto a3
}
func Fn8699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bV, kt, b, dZ, n, ku, d0, kv, d1, kw, kx, o, d2, ky, kz, d3 int32
	var cD, kA, d4, d5, kB, kC, kD, kE, kF, kG, kH, kI, d6, d7, kJ, l int32
	var ab, cE, bW, kK, kL, kM, d8, aw, i, j, f, S, q, ac, ad, am int32
	var d9, kN, kO, aU, bn, ea, eb, cF, cG, ec, ed, bX, bY, an, ax, e int32
	var ee, ef, eg, eh, ei, ej, ek, kP, kQ, kR, ae, kS, el, kT, kU, bZ int32
	var cH, em, en, eo, ep, cI, bo, eq, er, kV, kW, aV, es, et, cJ, kX int32
	var eu, ev, ew, kY, ex, ey, kZ, k0, c, ez, eA, eB, eC, eD, eE, eF int32
	var k1, k2, F, eG, eH, I, ao, eI, k3, k4, eJ, eK, bp, eL, k5, eM int32
	var cK, eN, eO, bq, k6, k7, k8, k9, cL, eP, eQ, la, lb, lc, br, eR int32
	var cM, eS, cN, eT, eU, bs, bt, eV, J, eW, eX, cO, ld, cP, aW, bu int32
	var eY, eZ, e0, cQ, le, e1, e2, lf, lg, lh, e3, li, lj, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, d, k, bv, fd, fe, ff, fg, fh, fi, lk int32
	var ll, lm, ln, fj, fk, fl, fm, b0, fn, lo, lp, lq, fo, lr, ls, lt int32
	var lu, bw, cR, fp, fq, lv, fr, lw, lx, ly, lz, lA, fs, lB, ft, lC int32
	var bx, fu, lD, fv, lE, fw, lF, lG, lH, by, cS, fx, fy, lI, fz, lJ int32
	var lK, lL, lM, lN, fA, lO, fB, lP, bz, fC, lQ, fD, lR, lS, lT, b1 int32
	var lU, cT, ay, lV, fE, cU, fF, cV, fG, lW, aX, aY, aZ, fH, fI, fJ int32
	var fK, lX, lY, lZ, l5, g, bA, l6, l7, l8, l9, ma, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, mb, fU, mc, md, me, mf, bB, cW, fV, fW, mg int32
	var cX, bC, mh, ap, mi, mj, cY, cZ, fX, fY, fZ, f0, bD, c0, f1, f2 int32
	var mk, ml, bE, f3, f4, mm, f5, f6, a0, f7, mn, mo, mp, mq, mr, f8 int32
	var ms, f9, mt, bF, ga, mu, gb, az, mv, c1, aA, mw, gc, c2, gd, c3 int32
	var ge, mx, af, ag, ah, gf, gg, gh, gi, my, mz, mA, mB, aq, ai, mC int32
	var mD, mE, mF, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, mG, mH, a1 int32
	var c4, gu, c5, b2, gv, c6, mI, mJ, a2, gw, gx, mK, mL, gy, mM, mN int32
	var mO, mP, mQ, mR, ar, mS, mT, c7, c8, gz, gA, gB, gC, bG, c9, gD int32
	var gE, bH, gF, gG, b3, gH, gI, b4, gJ, gK, mU, mV, mW, mX, mY, mZ int32
	var m0, m1, gL, gM, m2, aB, bI, gN, gO, gP, gQ, gR, m3, da, m4, bJ int32
	var gS, gT, m5, m6, m7, gU, db, as, m8, m9, b5, b6, gV, gW, gX, gY int32
	var bK, gZ, g0, a3, r, g1, g2, g3, g4, dc, g5, g6, g7, na, nb, a4 int32
	var dd, g8, g9, ha, nc, nd, ne, nf, ng, nh, ni, nj, hb, hc, nk, aC int32
	var h, hd, he, de, df, nl, nm, hf, aD, nn, no, hg, hh, np, nq, a5 int32
	var dg, hi, hj, hk, nr, ns, nt, nu, nv, nw, nx, ny, hl, hm, nz, aE int32
	var bL, hn, dh, nA, nB, bM, nC, T, ho, hp, hq, hr, nD, bN, nE, nF int32
	var nG, nH, nI, nJ, nK, hs, di, nL, nM, nN, aj, nO, nP, nQ, nR, nS int32
	var dj, ht, hu, nT, bO, hv, hw, hx, hy, hz, nU, dk, nV, bP, hA, hB int32
	var nW, nX, nY, hC, dl, aF, hD, nZ, n0, a6, dm, hE, hF, hG, n1, n2 int32
	var n3, n4, n5, n6, n7, n8, hH, hI, n9, a7, a8, oa, ob, oc, od, a9 int32
	var ba, hJ, hK, dn, do, hL, hM, aG, b7, at, b8, G, hN, hO, hP, hQ int32
	var hR, hS, dp, hT, hU, dq, hV, oe, of, hW, au, og, oh, hX, hY, oi int32
	var oj, hZ, dr, ok, h0, h1, ol, om, on, oo, op, oq, or, os, h2, h3 int32
	var ot, s, bQ, ou, ov, ow, h4, ds, dt, h5, h6, h7, h8, h9, bR, ox int32
	var oy, oz, oA, oB, oC, oD, bb, oE, ia, du, ib, ic, oF, oG, id, dv int32
	var oH, ie, ig, oI, oJ, oK, oL, oM, oN, oO, oP, ih, ii, oQ, av, H int32
	var dw, ij, ik, dx, il, im, in, oR, oS, bc, dy, io, ip, iq, oT, oU int32
	var oV, oW, oX, oY, oZ, o0, ir, is, o1, aH, b9, it, iu, iv, iw, ix int32
	var o2, o3, bd, dz, iy, iz, iA, o4, o5, o6, o7, o8, o9, pa, pb, iB int32
	var iC, pc, aI, iD, iE, iF, be, bf, iG, iH, iI, dA, iJ, iK, U, bg int32
	var bh, pd, pe, iL, pf, pg, ph, ca, pi, bS, iM, iN, iO, iP, iQ, iR int32
	var iS, iT, iU, dB, dC, dD, dE, dF, bi, bj, V, bk, dG, iV, cb, iW int32
	var pj, bT, dH, dI, dJ, iX, iY, iZ, pk, cc, i0, cd, pl, pm, ak, i1 int32
	var i2, pn, po, i3, pp, pq, pr, ps, dK, pt, pu, al, ce, pv, pw, bl int32
	var px, py, cf, dL, i4, i5, i6, i7, dM, i8, bU, i9, bm, ja, jb, jc int32
	var jd, je, jf, jg, jh, ji, cg, jj, jk, dN, jl, jm, jn, jo, jp, jq int32
	var pz, dO, dP, dQ, dR, dS, dT, ch, pA, ci, cj, pB, pC, dU, jr, ck int32
	var js, jt, dV, dW, K, L, N, O, P, Q, R, ju, jv, W, X, Y int32
	var Z, jw, jx, jy, jz, jA, jB, aa, t, p, u, E, v, w, x, y int32
	var z, A, B, C, D, cl, jC, jD, cm, jE, jF, jG, jH, cn, jI, jJ int32
	var jK, dX, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, jL int32
	var jM, aJ, cB, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, cC, jN, jO int32
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var j5, j6, j7, j8 int32
	var pD, pE, j9, ka, pF, pG, kb, kc, pH, pI, kd, ke, pJ, pK, kf, kg int64
	var pL, pM, kh, ki, pN, pO, kj, kk, pP, pQ, kl, km, dY, pR, pS, kn int64
	var ko, pT, pU, kp, kq, pV, pW, kr, ks int64
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5 float64
	_, _, _, _, _, _ = k9, lc, lh, mP, nK, ps
	bV = 0
	kt = m.G0
	b = kt - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bV
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dZ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dZ + 1
bA:
	n = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto bB
	}
	jB = 80
bC:
	aa = 0
	t = l1
	p = bV
	u = aa
	E = jB
	v = aa
	w = aa
	x = aa
	y = aa
	z = aa
	A = aa
	B = aa
	C = aa
	D = aa
a:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cl == 0 {
		goto z
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jC {
		goto z
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jD
	if jD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cm == 0 {
		goto A
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jE {
		goto A
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jF
	if jF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
A:
	if p == 0 {
		goto B
	}
	jG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jG {
		goto B
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jH
	if jH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cn == 0 {
		goto C
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jI {
		goto C
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jJ
	if jJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
C:
	jK = m.G1
	Fn8610(m, jK+49840, E, jK+2627)
	a = m.M
	dX = 0
	if n == dX {
		aJ = t
		cB = b
		aK = u
		aL = v
		aM = w
		aN = x
		aO = y
		aP = z
		aQ = A
		aR = B
		aS = C
		aT = D
		cC = dX
		goto D
	}
	co = t
	cp = b
	cq = u
	cr = v
	cs = w
	ct = x
	cu = y
	cv = z
	cw = A
	cx = B
	cy = C
	cz = D
	cA = dX
bD:
	jL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jL {
		aJ = co
		cB = cp
		aK = cq
		aL = cr
		aM = cs
		aN = ct
		aO = cu
		aP = cv
		aQ = cw
		aR = cx
		aS = cy
		aT = cz
		cC = cA
		goto D
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jM
	if jM != 0 {
		aJ = co
		cB = cp
		aK = cq
		aL = cr
		aM = cs
		aN = ct
		aO = cu
		aP = cv
		aQ = cw
		aR = cx
		aS = cy
		aT = cz
		cC = cA
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aJ = co
	cB = cp
	aK = cq
	aL = cr
	aM = cs
	aN = ct
	aO = cu
	aP = cv
	aQ = cw
	aR = cx
	aS = cy
	aT = cz
	cC = cA
D:
	if aM == 0 {
		goto E
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jN {
		goto E
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jO
	if jO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
E:
	if aO == 0 {
		goto F
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jP {
		goto F
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jQ
	if jQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	if aK == 0 {
		goto G
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jR {
		goto G
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jS
	if jS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
G:
	if aN == 0 {
		goto H
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jT {
		goto H
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jU
	if jU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	if aL == 0 {
		goto I
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jV {
		goto I
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jW
	if jW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	if aT == 0 {
		goto J
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jX {
		goto J
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jY
	if jY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
J:
	if aS == 0 {
		goto K
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jZ {
		goto K
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j0
	if j0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
K:
	if aR == 0 {
		goto L
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < j1 {
		goto L
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = j2
	if j2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	if aQ == 0 {
		goto M
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j3 {
		goto M
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j4
	if j4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
M:
	if aP == 0 {
		goto N
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j5 {
		goto N
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j6
	if j6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
N:
	if aJ == 0 {
		goto O
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < j7 {
		goto O
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j8
	if j8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
O:
	m.G0 = cB + 128
	return cC
bB:
	ku = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[134])))
	kv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if d1 == 0 {
		goto bE
	}
	kw = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, n, d0)
	a = m.M
	o = kw
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	if o != 0 {
		goto bG
	}
	jB = 81
	goto bC
bE:
	kx = m.Env.PyObject_GetAttr(m, n, d0)
	a = m.M
	o = kx
	goto bF
bG:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ky = m.G34
	kz = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[36])))
	if d2 != ky {
		goto bH
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cD&1 == 0 {
		goto bI
	}
	kA = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = kA
e:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if l != 0 {
		goto bJ
	}
	ab = 0
	t = l1
	p = bV
	u = ab
	E = 82
	v = ab
	w = o
	x = ab
	y = ab
	z = ab
	A = ab
	B = ab
	C = ab
	D = ab
	goto a
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d4 != 0 {
		goto bL
	}
	d7 = d6
bM:
	kJ = m.Env.PyLong_FromLong(m, d7+-1)
	a = m.M
	l = kJ
	goto e
bH:
	kG = m.G33
	if d2 != kG {
		goto bN
	}
	pX = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	kH = m.Env.PyFloat_FromDouble(m, base.F64_add(pX, float64(-1)))
	a = m.M
	l = kH
	goto e
bI:
	d4 = cD & 2
	d5 = int32(uint32(cD) >> 3)
	if d5 == 1 {
		goto bK
	}
	if d5 != 2 {
		goto bO
	}
	pD = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	j9 = pD<<30 | pE
	if d4 != 0 {
		goto bP
	}
	ka = j9
bQ:
	kB = m.Env.PyLong_FromLongLong(m, ka+-1)
	a = m.M
	l = kB
	goto e
bO:
	kC = m.G34
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+48))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+4))
	kF = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, l1, d3)
	a = m.M
	l = kF
	goto e
bP:
	ka = 0 - j9
	goto bQ
bN:
	kI = m.Env.PyNumber_Subtract(m, l1, d3)
	a = m.M
	l = kI
	goto e
bL:
	d7 = 0 - d6
	goto bM
bJ:
	cE = b + 100
	bW = b + 96 | 4
	kK = m.G5
	kL = m.G11
	kM = m.G12
	d8 = base.B2i32(l2 == kM)
	aw = 0
	i = aw
	j = aw
	f = aw
	S = l1
	q = aw
	ac = aw
	ad = aw
	am = aw
P:
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < d9 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = d9 + 1
bR:
	kN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	kO = m.G21
	if kN == kO {
		goto bS
	}
	bX = cE
	bY = -2147483646
	an = 0
	ax = l4
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	e = Fn8622(m, ax, bX, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if an == 0 {
		goto R
	}
	ee = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ee {
		goto R
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ef
	if ef != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eg {
		goto av
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eh
	if eh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
av:
	ei = 0
	if e != 0 {
		goto bT
	}
	t = S
	p = ei
	u = am
	E = 84
	v = ac
	w = o
	x = ad
	y = l
	z = i
	A = j
	B = f
	C = q
	D = 0
	goto a
aw:
	t = jw
	p = jx
	u = jy
	E = jz
	v = ac
	w = o
	x = ad
	y = l
	z = i
	A = j
	B = f
	C = q
	D = jA
	goto a
c:
	jw = W
	jx = X
	jy = Y
	jz = Z
	jA = 0
	goto aw
ax:
	W = S
	X = ju
	Y = jv
	Z = el
	goto c
b:
	t = K
	p = L
	u = e
	E = N
	v = d
	w = o
	x = k
	y = l
	z = O
	A = P
	B = Q
	C = R
	D = 0
	goto a
S:
	K = c
	L = dV
	N = dW
	O = i
	P = j
	Q = f
	R = q
	goto b
T:
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[135])))
	dU = m.Env.PyUnicode_Join(m, pC, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dU
	jr = 127
	if dU == 0 {
		dV = I
		dW = jr
		goto S
	}
	ck = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ck == 0 {
		dV = I
		dW = jr
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = dU
	js = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < js {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = js + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(ck)+20)) = c
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jt
	co = c
	cp = b
	cq = e
	cr = d
	cs = o
	ct = k
	cu = l
	cv = i
	cw = j
	cx = f
	cy = q
	cz = jt
	cA = ck
	goto bD
bV:
	t = c
	p = 0
	u = e
	E = ci
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = q
	D = cj
	goto a
bS:
	aU = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	bn = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ea {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ea + 1
bW:
	eb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eb {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eb + 1
bX:
	cF = 3
	cG = b + 96
	ec = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ec {
		bX = cG
		bY = cF
		an = aU
		ax = bn
		goto Q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ed
	if ed != 0 {
		bX = cG
		bY = cF
		an = aU
		ax = bn
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	bX = cG
	bY = cF
	an = aU
	ax = bn
	goto Q
bT:
	if am == 0 {
		goto U
	}
	ej = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ej {
		goto U
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ek
	if ek != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kP = m.G5
	if e != kP {
		goto bY
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[58])))
	ae = Fn8614(m, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	kS = m.G5
	el = 86
	if ae == 0 {
		ju = ei
		jv = kS
		goto ax
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kU = m.G21
	if kT == kU {
		goto bZ
	}
	cI = 0
	bo = ae
	eq = -2147483645
	er = bW
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kW
	aV = Fn8622(m, bo, er, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	Fn8597(m, cI)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ay:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	kX = m.G5
	if aV == cJ {
		ju = cJ
		jv = kX
		goto ax
	}
	eu = 0
	Fn8697(m, aV, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ev {
		goto az
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ew
	if ew != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kY = m.G5
	W = S
	X = eu
	Y = kY
	Z = el
	goto c
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ex + 1
b1:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	c = m.Env.PyObject_VectorcallMethod(m, k0, b+96, int32(-2147483647), ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		goto aA
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eA
	if eA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eB
	if c != 0 {
		goto b2
	}
	W = S
	X = eB
	Y = e
	Z = 87
	goto c
bZ:
	bZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	em = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < em {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = em + 1
b3:
	en = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < en {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = en + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	eo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	cI = cH
	bo = bZ
	eq = 4
	er = b + 96
	goto b0
b2:
	eC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eE + 1
b5:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eF
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	F = m.Env.PyObject_VectorcallMethod(m, k2, b+96, int32(-2147483647), eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eG {
		goto aD
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eH
	if eH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	ao = 88
	if F == I {
		W = c
		X = I
		Y = e
		Z = ao
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k3 = m.G31
	if eI == k3 {
		goto b6
	}
	k4 = m.G30
	if eI != k4 {
		goto b7
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eJ != 2 {
		bq = eJ
		goto aE
	}
	eK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eL {
		eM = eK
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = eL + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eM = k5
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	cK = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if eN <= 1073741823 {
		cN = cK
		eT = bp
		eU = eN
		goto aF
	}
	bs = cK
	bt = bp
aG:
	eV = *(*int32)(unsafe.Add(a, uint32(F)))
	if eV <= 1073741823 {
		goto b9
	}
	d = bs
	k = bt
	bv = b + 124
q:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(bv))) = fd
	if ad == fd {
		goto V
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fe {
		goto V
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ff
	if ff != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fg
	if ac == fg {
		goto W
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fh {
		goto W
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fi
	if fi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
W:
	lk = m.G12
	if k == lk {
		goto aH
	}
	ll = m.G11
	if k == ll {
		goto aH
	}
	lm = m.G5
	if k != lm {
		goto ca
	}
aH:
	ln = m.G12
	fl = base.B2i32(k == ln)
cb:
	if fl == 0 {
		goto aI
	}
	fm = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fm <= b0 {
		goto aJ
	}
	if b0 <= fm>>1 {
		goto aJ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fn {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fn + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b0 + 1
	lo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(lo+b0<<2))) = k
aI:
	lq = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[86])))
	if d == fo {
		goto T
	}
	lr = m.G5
	if d == lr {
		goto cd
	}
	ls = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lt = m.G20
	if ls != lt {
		goto ce
	}
	lu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lu != 1 {
		goto aK
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cR = bw & 32
	fp = int32(uint32(bw)>>2) & 7
	if fp == 1 {
		goto cf
	}
	if fp != 2 {
		goto cg
	}
	if cR == 0 {
		goto ch
	}
	if bw&64 != 0 {
		goto ci
	}
	fq = 28
cj:
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(d+fq))))
	bx = lv
r:
	if bx == 34 {
		goto T
	}
aK:
	lE = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[87])))
	if d == fw {
		goto X
	}
	lF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lG = m.G20
	if lF != lG {
		goto ck
	}
	lH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lH != 1 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cS = by & 32
	fx = int32(uint32(by)>>2) & 7
	if fx == 1 {
		goto cl
	}
	if fx != 2 {
		goto cm
	}
	if cS == 0 {
		goto cn
	}
	if by&64 != 0 {
		goto co
	}
	fy = 28
cp:
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(d+fy))))
	bz = lI
t:
	if bz != 92 {
		goto s
	}
X:
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(b1)+92))
	cT = lU
cq:
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if ay == 0 {
		goto cr
	}
	lV = m.G5
	if ay != lV {
		goto cs
	}
cr:
	fE = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if fE != 0 {
		cT = fE
		goto cq
	}
	cU = 0
	aX = cU
	aY = cU
	aZ = cU
ct:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+52))
	fJ = *(*int32)(unsafe.Add(a, uint32(fH)+56))
	if fJ == 0 {
		goto aL
	}
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	if fK == 0 {
		goto aL
	}
	lX = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	g = lX
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	if g != 0 {
		goto cu
	}
	bA = 0
	Fn8597(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8597(m, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8597(m, l7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	l8 = m.G29
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = Fn8609(m, b1, l9)
	a = m.M
	if ma != 0 {
		goto cv
	}
	a0 = 105
f:
	Fn8612(m, b1, aX, aZ, aY)
	a = m.M
	K = c
	L = bA
	N = a0
	O = i
	P = j
	Q = f
	R = q
	goto b
aN:
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	d = e9
	k = fa
	bv = fc
	goto q
b9:
	e7 = eV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e7
	e8 = b + 124
	if e7 != 0 {
		d = bs
		k = bt
		bv = e8
		goto q
	}
	e9 = bs
	fa = bt
	fb = F
	fc = e8
	goto aN
b7:
	J = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	if J == 0 {
		W = c
		X = I
		Y = e
		Z = ao
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eW {
		goto aO
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eX
	if eX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aO:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	ld = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(ld)+112))
	aW = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	if aW == cO {
		eY = cO
		goto cw
	}
	bu = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bu != 0 {
		goto cx
	}
	eY = 1
cw:
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto aP
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cQ
	le = Fn8700(m)
	a = m.M
	if le != 0 {
		W = c
		X = cQ
		Y = e
		Z = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	e1 = m.G1
	if aW != 0 {
		goto cy
	}
	e2 = 24961
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e1 + e2
	lf = m.G24
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, e1+48057, b+80)
	a = m.M
	W = c
	X = cQ
	Y = e
	Z = ao
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(cN))) = eU + 1
	bs = cN
	bt = eT
	goto aG
cA:
	br = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	eR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eR {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = eR + 1
cB:
	cM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741824 <= eS {
		bs = cM
		bt = br
		goto aG
	}
	cN = cM
	eT = br
	eU = eS
	goto aF
aE:
	if bq < 3 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	k6 = m.G1
	k7 = m.G24
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, k6+94881, b+48)
	a = m.M
	W = c
	X = I
	Y = e
	Z = ao
	goto c
b6:
	eO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eO == 2 {
		goto cA
	}
	bq = eO
	goto aE
cC:
	cL = 0
	if bq < cL {
		W = c
		X = cL
		Y = e
		Z = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	eP = m.G1
	if bq != 0 {
		goto cD
	}
	eQ = 24961
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP + eQ
	la = m.G24
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, eP+48057, b+64)
	a = m.M
	W = c
	X = cL
	Y = e
	Z = ao
	goto c
cD:
	eQ = 95378
	goto cE
cx:
	e3 = 0
	li = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	lj = Fn8701(m, li)
	a = m.M
	if e3 <= lj {
		goto cF
	}
	jw = c
	jx = bu
	jy = e
	jz = ao
	jA = e3
	goto aw
cy:
	e2 = 95378
	goto cz
cF:
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(e4 <= 1073741823) {
		d = bu
		k = aW
		bv = b + 116
		goto q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e5
	e6 = b + 116
	if e5 == 0 {
		e9 = bu
		fa = aW
		fb = J
		fc = e6
		goto aN
	}
	d = bu
	k = aW
	bv = e6
	goto q
u:
	goto bV
ca:
	fj = 0
	fk = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if fj <= fk {
		fl = fk
		goto cb
	}
	ci = 90
	cj = fj
	goto u
aJ:
	lp = m.Env.PyList_Append(m, n, k)
	a = m.M
	if lp != -1 {
		goto aI
	}
	K = c
	L = I
	N = 91
	O = i
	P = j
	Q = f
	R = q
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ch + 1
	pA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(pA+ch<<2))) = dO
	i = dP
	j = dQ
	f = dR
	S = dS
	q = dT
	ac = d
	ad = k
	am = e
	goto P
aQ:
	pz = m.Env.PyList_Append(m, n, d)
	a = m.M
	if pz != -1 {
		S = c
		ac = d
		ad = k
		am = e
		goto P
	}
	K = c
	L = I
	N = 102
	O = i
	P = j
	Q = f
	R = q
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(dN))) = jp + 1
	dO = dN
	dP = jl
	dQ = jm
	dR = jn
	dS = jk
	dT = jo
	ch = jq
	goto Y
s:
	if d8|(base.B2i32(l2 == kL)|base.B2i32(l2 == kK)) != 0 {
		iZ = d8
		goto aS
	}
	iX = 0
	iY = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if iX <= iY {
		iZ = iY
		goto aS
	}
	ci = 97
	cj = iX
	goto u
cd:
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[87])))
	lT = m.G5
	if lS != lT {
		goto s
	}
	goto X
ce:
	fu = 0
	lD = m.Env.PyObject_RichCompare(m, d, fo, int32(2))
	a = m.M
	fv = Fn8702(m, lD)
	a = m.M
	if fu <= fv {
		goto cG
	}
	ci = 94
	cj = fu
	goto u
cg:
	if cR == 0 {
		goto cH
	}
	if bw&64 != 0 {
		goto cI
	}
	fs = 28
cJ:
	ft = d + fs
cK:
	lC = *(*int32)(unsafe.Add(a, uint32(ft)))
	bx = lC
	goto r
ch:
	lz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(lz))))
	bx = lA
	goto r
cf:
	if cR == 0 {
		goto cL
	}
	if bw&64 != 0 {
		goto cM
	}
	fr = 28
cN:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(d+fr))))
	bx = lw
	goto r
ci:
	fq = 20
	goto cj
cL:
	lx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(lx))))
	bx = ly
	goto r
cM:
	fr = 20
	goto cN
cH:
	lB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ft = lB
	goto cK
cI:
	fs = 20
	goto cJ
cG:
	if fv != 0 {
		goto T
	}
	goto aK
ck:
	fC = 0
	lQ = m.Env.PyObject_RichCompare(m, d, fw, int32(3))
	a = m.M
	fD = Fn8702(m, lQ)
	a = m.M
	if fC <= fD {
		goto cO
	}
	ci = 96
	cj = fC
	goto u
cm:
	if cS == 0 {
		goto cP
	}
	if by&64 != 0 {
		goto cQ
	}
	fA = 28
cR:
	fB = d + fA
cS:
	lP = *(*int32)(unsafe.Add(a, uint32(fB)))
	bz = lP
	goto t
cn:
	lM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(lM))))
	bz = lN
	goto t
cl:
	if cS == 0 {
		goto cT
	}
	if by&64 != 0 {
		goto cU
	}
	fz = 28
cV:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+fz))))
	bz = lJ
	goto t
co:
	fy = 20
	goto cp
cT:
	lK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	bz = lL
	goto t
cU:
	fz = 20
	goto cV
cP:
	lO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fB = lO
	goto cS
cQ:
	fA = 20
	goto cR
cO:
	if fD == 0 {
		goto X
	}
	goto s
cs:
	fF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fF {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fF + 1
cW:
	cV = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fG {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fG + 1
cX:
	lW = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	aX = cV
	aY = lW
	aZ = ay
	goto ct
aL:
	if fI == 0 {
		goto cY
	}
	lY = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	if lY != 0 {
		lZ = Fn8703(m, l0, c)
		a = m.M
		g = lZ
		goto aM
	}
cY:
	l5 = Fn8704(m, l0, c)
	a = m.M
	g = l5
	goto aM
Z:
	t = dH
	p = 0
	u = e
	E = dI
	v = d
	w = o
	x = k
	y = l
	z = i
	A = r
	B = f
	C = g
	D = dJ
	goto a
g:
	dH = h
	dI = df
	dJ = bT
	goto Z
aT:
	K = bg
	L = 0
	N = 125
	O = bh
	P = U
	Q = f
	R = g
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	iV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iV <= cb {
		goto aU
	}
	if cb <= iV>>1 {
		goto aU
	}
	iW = *(*int32)(unsafe.Add(a, uint32(V)))
	if iW < 1073741824 {
		jk = bk
		dN = V
		jl = bi
		jm = bj
		jn = V
		jo = g
		jp = iW
		jq = cb
		goto aR
	}
	dO = V
	dP = bi
	dQ = bj
	dR = V
	dS = bk
	dT = g
	ch = cb
	goto Y
ab:
	bi = dB
	bj = dC
	V = dE
	bk = dD
	dG = dF
	goto aa
aV:
	dB = bh
	dC = U
	dD = bg
	dE = bS
	dF = b + 116
	goto ab
aW:
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
	dB = iQ
	dC = iR
	dD = iS
	dE = iT
	dF = iU
	goto ab
ac:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gQ
	gR = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[20])))
	da = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[100])))
	m4 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, m3, da, m4)
	a = m.M
	if bJ == gQ {
		goto cZ
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gS {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gS + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	as = bJ
c1:
	m8 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m9 = m.G21
	if m8 == m9 {
		goto c2
	}
	bK = as
	gZ = -2147483646
	g0 = cE
	a3 = 0
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	r = Fn8622(m, bK, g0, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	if a3 == 0 {
		goto ad
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g1 {
		goto ad
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = g2
	if g2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto aX
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aX:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	if r != 0 {
		goto c4
	}
	t = c
	p = 0
	u = e
	E = 118
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = dc
	goto a
v:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, uint32(az)+92))
	c1 = mv
c5:
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if aA == 0 {
		goto c6
	}
	mw = m.G5
	if aA != mw {
		goto c7
	}
c6:
	gc = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if gc != 0 {
		c1 = gc
		goto c5
	}
	c2 = 0
	af = c2
	ag = c2
	ah = c2
c8:
	gf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+52))
	gh = *(*int32)(unsafe.Add(a, uint32(gf)+56))
	if gh == 0 {
		goto aY
	}
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if gi == 0 {
		goto aY
	}
	my = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, l3, g)
	a = m.M
	aq = my
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	if aq != 0 {
		goto c9
	}
	ai = 0
	Fn8597(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	Fn8597(m, ai)
	a = m.M
	Fn8597(m, ai)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8597(m, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn8597(m, ai)
	a = m.M
	Fn8597(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	mD = m.G46
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = Fn8609(m, az, mE)
	a = m.M
	if mF != 0 {
		goto da
	}
	Fn8612(m, az, af, ah, ag)
	a = m.M
	t = c
	p = ai
	u = e
	E = 112
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = 0
	goto a
db:
	ga = 0
	mu = m.Env.PyObject_RichCompare(m, g, fU, int32(3))
	a = m.M
	gb = Fn8702(m, mu)
	a = m.M
	if ga <= gb {
		goto dc
	}
	t = c
	p = 0
	u = e
	E = 110
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = ga
	goto a
h:
	if bF != 117 {
		goto v
	}
	goto ac
dd:
	if cW == 0 {
		goto de
	}
	if bB&64 != 0 {
		goto df
	}
	f8 = 28
dg:
	f9 = g + f8
dh:
	mt = *(*int32)(unsafe.Add(a, uint32(f9)))
	bF = mt
	goto h
di:
	mq = *(*int32)(unsafe.Add(a, uint32(g)+28))
	mr = int32(*(*uint16)(unsafe.Add(a, uint32(mq))))
	bF = mr
	goto h
dj:
	if cW == 0 {
		goto dk
	}
	if bB&64 != 0 {
		goto dl
	}
	f7 = 28
dm:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(g+f7))))
	bF = mn
	goto h
cv:
	cX = m.G1
	Fn8610(m, cX+49840, 105, cX+2627)
	a = m.M
	Fn8611(m, b1, b+124, b+120, b+116)
	a = m.M
	bC = 107
	mh = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[58])))
	ap = Fn8614(m, mh)
	a = m.M
	if ap == 0 {
		a0 = bC
		goto f
	}
	mi = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	mj = m.G21
	if mi == mj {
		goto dn
	}
	bD = ap
	c0 = 0
	f1 = bW
	f2 = -2147483645
do:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ml
	bE = Fn8622(m, bD, f1, f2)
	a = m.M
	Fn8597(m, c0)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f3 {
		goto a0
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f4
	if f4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
a0:
	if bE == 0 {
		a0 = bC
		goto f
	}
	mm = m.G5
	Fn8697(m, bE, mm)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f5 {
		a0 = bC
		goto f
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f6
	if f6 != 0 {
		a0 = bC
		goto f
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	a0 = bC
	goto f
cu:
	if q == 0 {
		goto ae
	}
	fL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fL {
		goto ae
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fM
	if fM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fN
	if aX == fN {
		goto af
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fO {
		goto af
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fP
	if fP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
af:
	if aZ == 0 {
		goto ag
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto ag
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ag:
	if aY == 0 {
		goto ah
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fS {
		goto ah
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fT
	if fT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ah:
	mb = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[139])))
	if g == fU {
		goto ac
	}
	mc = m.G5
	if g == mc {
		goto v
	}
	md = *(*int32)(unsafe.Add(a, uint32(g)+4))
	me = m.G20
	if md != me {
		goto db
	}
	mf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if mf != 1 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cW = bB & 32
	fV = int32(uint32(bB)>>2) & 7
	if fV == 1 {
		goto dj
	}
	if fV != 2 {
		goto dd
	}
	if cW == 0 {
		goto di
	}
	if bB&64 != 0 {
		goto dp
	}
	fW = 28
dq:
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(g+fW))))
	bF = mg
	goto h
dp:
	fW = 20
	goto dq
dn:
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fX {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fX + 1
dr:
	fY = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fY {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fY + 1
ds:
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fZ {
		goto a1
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f0
	if f0 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a1:
	bD = cY
	c0 = cZ
	f1 = b + 96
	f2 = 4
	goto do
dk:
	mo = *(*int32)(unsafe.Add(a, uint32(g)+28))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(mo))))
	bF = mp
	goto h
dl:
	f7 = 20
	goto dm
de:
	ms = *(*int32)(unsafe.Add(a, uint32(g)+28))
	f9 = ms
	goto dh
df:
	f8 = 20
	goto dg
dc:
	if gb == 0 {
		goto ac
	}
	goto v
c7:
	gd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gd {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gd + 1
dt:
	c3 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ge {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ge + 1
du:
	mx = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	af = c3
	ag = mx
	ah = aA
	goto c8
aY:
	if gg == 0 {
		goto dv
	}
	mz = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	if mz != 0 {
		mA = Fn8703(m, l3, g)
		a = m.M
		aq = mA
		goto aZ
	}
dv:
	mB = Fn8704(m, l3, g)
	a = m.M
	aq = mB
	goto aZ
ai:
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gN {
		dB = i
		dC = j
		dD = bI
		dE = aq
		dF = b + 124
		goto ab
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gO
	gP = b + 124
	if gO == 0 {
		iP = c
		iQ = i
		iR = j
		iS = bI
		iT = aq
		iU = gP
		goto aW
	}
	bi = i
	bj = j
	V = aq
	bk = bI
	dG = gP
	goto aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	if aB != 0 {
		bI = aB
		goto ai
	}
	K = c
	L = I
	N = 116
	O = i
	P = j
	Q = aq
	R = g
	goto b
dw:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gJ != 0 {
		goto dx
	}
	gM = gL
dy:
	m2 = m.Env.PyLong_FromLong(m, gM+1)
	a = m.M
	aB = m2
	goto i
dz:
	mZ = m.G33
	if gt != mZ {
		goto dA
	}
	pY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m0 = m.Env.PyFloat_FromDouble(m, base.F64_add(pY, float64(1)))
	a = m.M
	aB = m0
	goto i
dB:
	gJ = c4 & 2
	gK = int32(uint32(c4) >> 3)
	if gK == 1 {
		goto dw
	}
	if gK != 2 {
		goto dC
	}
	pF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kb = pF<<30 | pG
	if gJ != 0 {
		goto dD
	}
	kc = kb
dE:
	mU = m.Env.PyLong_FromLongLong(m, kc+1)
	a = m.M
	aB = mU
	goto i
da:
	c5 = m.G1
	Fn8610(m, c5+49840, 112, c5+2627)
	a = m.M
	Fn8611(m, az, b+116, b+120, b+124)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[140])))
	gv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gv {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gv + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	c6 = 0
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[141])))
	a2 = m.Env.PyObject_VectorcallMethod(m, mJ, b+96, int32(-2147483646), c6)
	a = m.M
	Fn8597(m, b2)
	a = m.M
	gw = 114
	if a2 != 0 {
		goto dG
	}
	Fn8612(m, az, af, ah, ag)
	a = m.M
	t = c
	p = 0
	u = e
	E = gw
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = c6
	goto a
c9:
	if f == 0 {
		goto aj
	}
	gj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gj {
		goto aj
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gk
	if gk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gl
	if af == gl {
		goto ak
	}
	gm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gm {
		goto ak
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gn
	if gn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	if ah == 0 {
		goto al
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gp {
		goto al
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gq
	if gq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
al:
	if ag == 0 {
		goto am
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gr {
		goto am
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gs
	if gs != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
am:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mG = m.G34
	mH = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[36])))
	if gt != mG {
		goto dz
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c4&1 == 0 {
		goto dB
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gu {
		bI = a1
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu + 1
	bI = a1
	goto ai
dG:
	gx = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	mK = m.G20
	if gx == mK {
		goto dH
	}
	mL = m.G5
	if a2 != mL {
		gy = m.G1
		mM = *(*int32)(unsafe.Add(a, uint32(gx)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = gy + 25192
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = mM
		mN = m.G10
		mO = *(*int32)(unsafe.Add(a, uint32(mN)))
		mP = m.Env.PyErr_Format(m, mO, gy+24732, b+16)
		a = m.M
		Fn8612(m, az, af, ah, ag)
		a = m.M
		t = c
		p = a2
		u = e
		E = gw
		v = d
		w = o
		x = k
		y = l
		z = i
		A = j
		B = f
		C = g
		D = c6
		goto a
	}
dH:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[58])))
	ar = Fn8614(m, mR)
	a = m.M
	if ar == 0 {
		goto dI
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	mT = m.G21
	if mS == mT {
		goto dJ
	}
	bG = ar
	c9 = 0
	gD = bW
	gE = -2147483645
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c9
	bH = Fn8622(m, bG, gD, gE)
	a = m.M
	Fn8597(m, c9)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gF {
		goto a2
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gG
	if gG != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
a2:
	if bH != 0 {
		goto dL
	}
dI:
	b4 = 0
an:
	Fn8612(m, az, af, ah, ag)
	a = m.M
	t = c
	p = b4
	u = e
	E = 115
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = a2
	goto a
dL:
	b3 = 0
	Fn8697(m, bH, b3)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gH {
		b4 = b3
		goto an
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gI
	if gI != 0 {
		b4 = b3
		goto an
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	b4 = b3
	goto an
dJ:
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gz {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gz + 1
dM:
	gA = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gA {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gA + 1
dN:
	gB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gB {
		goto a3
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gC
	if gC != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	bG = c7
	c9 = c8
	gD = b + 96
	gE = 4
	goto dK
dC:
	mV = m.G34
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+48))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.T0[mX].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	aB = mY
	goto i
dD:
	kc = 0 - kb
	goto dE
dA:
	m1 = m.Env.PyNumber_InPlaceAdd(m, c, a1)
	a = m.M
	aB = m1
	goto i
dx:
	gM = 0 - gL
	goto dy
cZ:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto a4
	}
	m5 = m.G15
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_GivenExceptionMatches(m, gT, m6)
	a = m.M
	if m7 != 0 {
		goto dO
	}
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gU
	K = c
	L = gU
	N = 118
	O = i
	P = j
	Q = f
	R = g
	goto b
a4:
	db = Fn8632(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = db
	if db != 0 {
		as = db
		goto c1
	}
	K = c
	L = I
	N = 118
	O = i
	P = j
	Q = f
	R = g
	goto b
dO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
c2:
	b5 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gV {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gV + 1
dP:
	gW = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gW {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gW + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	gX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gX {
		goto a5
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gY
	if gY != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a5:
	bK = b6
	gZ = 3
	g0 = b + 96
	a3 = b5
	goto c3
c4:
	if j == 0 {
		goto ao
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g5 {
		goto ao
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g6
	if g6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	na = m.G34
	nb = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[38])))
	if g7 != na {
		goto dR
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dd&1 == 0 {
		goto dS
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g8 {
		h = a4
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = g8 + 1
	h = a4
a6:
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hd {
		goto a7
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = he
	if he != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = de
	df = 120
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[42])))
	hf = Fn8705(m, nm, r)
	a = m.M
	if hf < de {
		bT = de
		goto g
	}
	if hf == 0 {
		goto ap
	}
	aD = 0
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[43])))
	hg = Fn8706(m, r, no)
	a = m.M
	if hg < aD {
		bT = aD
		goto g
	}
	if hg == 0 {
		goto ap
	}
	hh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	np = m.G34
	nq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[37])))
	if hh != np {
		goto dT
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dg&1 == 0 {
		goto dU
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hi {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hi + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	bL = a5
dW:
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hn)+56))
	if dh == 0 {
		goto a8
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if nA == 0 {
		goto a8
	}
	nB = m.G5
	bM = m.Env.PySlice_New(m, h, bL, nB)
	a = m.M
	if bM == 0 {
		goto a9
	}
	nC = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	T = m.T0[nC].(func(*base.Module, int32, int32) int32)(m, l0, bM)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ho {
		goto ba
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hp
	if hp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	if T == 0 {
		bT = aD
		goto g
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hq {
		goto bb
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hr
	if hr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	nD = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[142])))
	nE = m.G5
	if bN != nE {
		goto dX
	}
	nF = m.G5
	if T != nF {
		goto w
	}
	bO = 1
x:
	hv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hv {
		goto bc
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hw
	if hw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bc:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hx
	if bO == hx {
		goto ap
	}
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hy
	hz = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[20])))
	dk = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[100])))
	nV = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, nU, dk, nV)
	a = m.M
	if bP == hy {
		goto dY
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hA {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hA + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	aF = bP
d0:
	hD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nZ = m.G34
	n0 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[36])))
	if hD != nZ {
		goto d1
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dm&1 == 0 {
		goto d2
	}
	hE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hE {
		a8 = a6
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hE + 1
	a8 = a6
bd:
	oa = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ob = m.G21
	if oa == ob {
		goto d3
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	od = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aG = oc
	b7 = cE
	at = od
	b8 = -2147483646
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	G = Fn8622(m, aG, b7, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	if at == 0 {
		goto ar
	}
	hN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hN {
		goto ar
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hO
	if hO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hP {
		goto be
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hQ
	if hQ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
be:
	hR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hR {
		goto bf
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hS
	if hS != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bf:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	if G == dp {
		dA = dp
		goto as
	}
	if i == 0 {
		goto at
	}
	hT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hT {
		goto at
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hU
	if hU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dq
	hV = 122
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[44])))
	hW = Fn8705(m, of, G)
	a = m.M
	if hW < dq {
		be = hV
		bf = dq
		goto d
	}
	if hW == 0 {
		goto bg
	}
	au = 0
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[45])))
	hX = Fn8706(m, G, oh)
	a = m.M
	if hX < au {
		be = hV
		bf = au
		goto d
	}
	if hX == 0 {
		goto bg
	}
	hY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	oi = m.G34
	oj = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[42])))
	if hY != oi {
		goto d4
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dr&1 == 0 {
		goto d5
	}
	ok = m.Env.PyLong_FromLong(m, int32(-55296))
	a = m.M
	s = ok
j:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	bQ = 123
	if s == 0 {
		be = bQ
		bf = au
		goto d
	}
	ou = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ov = m.G34
	ow = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[40])))
	if ou != ov {
		goto au
	}
	ds = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ds&1 == 0 {
		goto d6
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		h6 = dt
		goto d7
	}
	h5 = dt + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = h5
	h6 = h5
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	ia = s
	du = h6
d8:
	if 1073741823 < du {
		goto bh
	}
	ib = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ib
	if ib != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bh:
	ic = *(*int32)(unsafe.Add(a, uint32(G)+4))
	oF = m.G34
	oG = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[44])))
	if ic != oF {
		goto d9
	}
	dv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if dv&1 == 0 {
		goto ea
	}
	oH = m.Env.PyLong_FromLong(m, int32(-56320))
	a = m.M
	av = oH
k:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	if av == 0 {
		be = bQ
		bf = au
		goto d
	}
	H = Fn8615(m, ia, av)
	a = m.M
	if H == 0 {
		be = bQ
		bf = au
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ij = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ij {
		goto bi
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = ik
	if ik != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	il = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < il {
		goto bj
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = im
	if im != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bj:
	in = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oR = m.G34
	oS = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[46])))
	if in != oR {
		goto eb
	}
	dy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if dy&1 == 0 {
		goto ec
	}
	io = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < io {
		b9 = bc
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = io + 1
	b9 = bc
bk:
	it = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < it {
		goto bl
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iu
	if iu != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bl:
	iv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iv {
		goto bm
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iw
	if iw != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o2 = m.G34
	o3 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[39])))
	if ix != o2 {
		goto ed
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dz&1 == 0 {
		goto ee
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iy {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = iy + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	iD = bd
eg:
	iE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iE {
		goto bn
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iF
	if iF != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	U = b9
	bg = iD
	bh = G
bo:
	pd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+87)))
	if pe&1 == 0 {
		goto eh
	}
	iL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if 15 < uint32(iL) {
		goto ei
	}
	pf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ca = pf * (1 - iL&3)
bp:
	if ca != -1 {
		goto ej
	}
	pi = m.Env.PyErr_Occurred(m)
	a = m.M
	if pi != 0 {
		goto aT
	}
ej:
	bS = m.Env.PyUnicode_FromOrdinal(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	if bS == 0 {
		goto aT
	}
	if f == 0 {
		goto aV
	}
	iM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iM {
		goto aV
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iN
	iO = b + 116
	if iN != 0 {
		bi = bh
		bj = U
		V = bS
		bk = bg
		dG = iO
		goto aa
	}
	iP = f
	iQ = bh
	iR = U
	iS = bg
	iT = bS
	iU = iO
	goto aW
l:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	if aC != 0 {
		h = aC
		goto a6
	}
	dH = c
	dI = 119
	dJ = dc
	goto Z
ek:
	hb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g9 != 0 {
		goto el
	}
	hc = hb
em:
	nk = m.Env.PyLong_FromLong(m, hc+5)
	a = m.M
	aC = nk
	goto l
dR:
	nh = m.G33
	if g7 != nh {
		goto en
	}
	pZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ni = m.Env.PyFloat_FromDouble(m, base.F64_add(pZ, float64(5)))
	a = m.M
	aC = ni
	goto l
dS:
	g9 = dd & 2
	ha = int32(uint32(dd) >> 3)
	if ha == 1 {
		goto ek
	}
	if ha != 2 {
		goto eo
	}
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kd = pH<<30 | pI
	if g9 != 0 {
		goto ep
	}
	ke = kd
eq:
	nc = m.Env.PyLong_FromLongLong(m, ke+5)
	a = m.M
	aC = nc
	goto l
eo:
	nd = m.G34
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+48))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.T0[nf].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	aC = ng
	goto l
ep:
	ke = 0 - kd
	goto eq
en:
	nj = m.Env.PyNumber_InPlaceAdd(m, c, a4)
	a = m.M
	aC = nj
	goto l
el:
	hc = 0 - hb
	goto em
ap:
	U = r
	bg = h
	bh = i
	goto bo
m:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	if aE == 0 {
		bT = aD
		goto g
	}
	bL = aE
	goto dW
er:
	hl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hj != 0 {
		goto es
	}
	hm = hl
et:
	nz = m.Env.PyLong_FromLong(m, hm+2)
	a = m.M
	aE = nz
	goto m
dT:
	nw = m.G33
	if hh != nw {
		goto eu
	}
	p0 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	nx = m.Env.PyFloat_FromDouble(m, base.F64_add(p0, float64(2)))
	a = m.M
	aE = nx
	goto m
dU:
	hj = dg & 2
	hk = int32(uint32(dg) >> 3)
	if hk == 1 {
		goto er
	}
	if hk != 2 {
		goto ev
	}
	pJ = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	pK = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	kf = pJ<<30 | pK
	if hj != 0 {
		goto ew
	}
	kg = kf
ex:
	nr = m.Env.PyLong_FromLongLong(m, kg+2)
	a = m.M
	aE = nr
	goto m
ev:
	ns = m.G34
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+48))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	aE = nv
	goto m
ew:
	kg = 0 - kf
	goto ex
eu:
	ny = m.Env.PyNumber_Add(m, h, a5)
	a = m.M
	aE = ny
	goto m
es:
	hm = 0 - hl
	goto et
bq:
	K = h
	L = iJ
	N = iK
	O = i
	P = r
	Q = f
	R = g
	goto b
ey:
	nT = m.Env.PyUnicode_Equal(m, T, bN)
	a = m.M
	bO = base.B2i32(nT != 0)
	goto x
w:
	aj = m.Env.PyObject_RichCompare(m, T, bN, int32(2))
	a = m.M
	if aj == 0 {
		bT = aD
		goto g
	}
	nO = m.G12
	if aj == nO {
		goto br
	}
	nP = m.G11
	if aj == nP {
		goto br
	}
	nQ = m.G5
	if aj != nQ {
		goto ez
	}
br:
	nR = m.G12
	dj = base.B2i32(aj == nR)
eA:
	ht = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ht {
		goto bs
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hu
	if hu != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bs:
	if 0 <= dj {
		bO = dj
		goto x
	}
	K = h
	L = 0
	N = df
	O = i
	P = r
	Q = f
	R = g
	goto b
dX:
	di = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nL = m.G33
	if di == nL {
		goto w
	}
	nM = m.G34
	if di != nM {
		goto eB
	}
	if T != bN {
		goto w
	}
	bO = 1
	goto x
a9:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hs
	iJ = hs
	iK = df
	goto bq
a8:
	nG = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nG
	nH = m.G1
	nI = m.G10
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, nH+58379, b)
	a = m.M
	goto a9
eB:
	nN = m.G20
	if di != nN {
		goto w
	}
	if T != bN {
		goto ey
	}
	bO = 1
	goto x
ez:
	nS = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	dj = nS
	goto eA
as:
	dH = h
	dI = 121
	dJ = dA
	goto Z
dY:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto bt
	}
	nW = m.G15
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_GivenExceptionMatches(m, hB, nX)
	a = m.M
	if nY != 0 {
		goto eC
	}
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hC
	iJ = hC
	iK = 121
	goto bq
bt:
	dl = Fn8632(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dl
	if dl == 0 {
		dA = aD
		goto as
	}
	aF = dl
	goto d0
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
n:
	if a7 == 0 {
		dA = aD
		goto as
	}
	a8 = a7
	goto bd
eD:
	hH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hF != 0 {
		goto eE
	}
	hI = hH
eF:
	n9 = m.Env.PyLong_FromLong(m, hI+1)
	a = m.M
	a7 = n9
	goto n
d1:
	n6 = m.G33
	if hD != n6 {
		goto eG
	}
	p1 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	n7 = m.Env.PyFloat_FromDouble(m, base.F64_add(p1, float64(1)))
	a = m.M
	a7 = n7
	goto n
d2:
	hF = dm & 2
	hG = int32(uint32(dm) >> 3)
	if hG == 1 {
		goto eD
	}
	if hG != 2 {
		goto eH
	}
	pL = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	pM = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	kh = pL<<30 | pM
	if hF != 0 {
		goto eI
	}
	ki = kh
eJ:
	n1 = m.Env.PyLong_FromLongLong(m, ki+1)
	a = m.M
	a7 = n1
	goto n
eH:
	n2 = m.G34
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+48))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, h, a6)
	a = m.M
	a7 = n5
	goto n
eI:
	ki = 0 - kh
	goto eJ
eG:
	n8 = m.Env.PyNumber_Add(m, h, a6)
	a = m.M
	a7 = n8
	goto n
eE:
	hI = 0 - hH
	goto eF
d3:
	a9 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hJ {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hJ + 1
eK:
	hK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hK {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hK + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	dn = 3
	do = b + 96
	hL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hL {
		aG = ba
		b7 = do
		at = a9
		b8 = dn
		goto aq
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hM
	if hM != 0 {
		aG = ba
		b7 = do
		at = a9
		b8 = dn
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aG = ba
	b7 = do
	at = a9
	b8 = dn
	goto aq
bu:
	t = h
	p = iG
	u = e
	E = iH
	v = d
	w = o
	x = k
	y = l
	z = G
	A = r
	B = f
	C = g
	D = iI
	goto a
d:
	iG = 0
	iH = be
	iI = bf
	goto bu
bg:
	U = r
	bg = h
	bh = G
	goto bo
eM:
	h2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if h0 != 0 {
		goto eN
	}
	h3 = h2
eO:
	ot = m.Env.PyLong_FromLong(m, h3+-55296)
	a = m.M
	s = ot
	goto j
d4:
	oq = m.G33
	if hY != oq {
		goto eP
	}
	p2 = *(*float64)(unsafe.Add(a, uint32(r)+8))
	or = m.Env.PyFloat_FromDouble(m, base.F64_add(p2, float64(-55296)))
	a = m.M
	s = or
	goto j
d5:
	h0 = dr & 2
	h1 = int32(uint32(dr) >> 3)
	if h1 == 1 {
		goto eM
	}
	if h1 != 2 {
		goto eQ
	}
	pN = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	pO = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	kj = pN<<30 | pO
	if h0 != 0 {
		goto eR
	}
	kk = kj
eS:
	ol = m.Env.PyLong_FromLongLong(m, kk+-55296)
	a = m.M
	s = ol
	goto j
eQ:
	om = m.G34
	on = *(*int32)(unsafe.Add(a, uint32(om)+48))
	oo = *(*int32)(unsafe.Add(a, uint32(on)+4))
	op = m.T0[oo].(func(*base.Module, int32, int32) int32)(m, r, hZ)
	a = m.M
	s = op
	goto j
eR:
	kk = 0 - kj
	goto eS
eP:
	os = m.Env.PyNumber_Subtract(m, r, hZ)
	a = m.M
	s = os
	goto j
eN:
	h3 = 0 - h2
	goto eO
y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	if bb == 0 {
		be = bQ
		bf = au
		goto d
	}
	oE = *(*int32)(unsafe.Add(a, uint32(s)))
	ia = bb
	du = oE
	goto d8
eT:
	oD = m.Env.PyLong_FromLong(m, bR<<10)
	a = m.M
	bb = oD
	goto y
au:
	oC = m.Env.PyNumber_Lshift(m, s, h4)
	a = m.M
	bb = oC
	goto y
d6:
	h7 = ds & 2
	h8 = int32(uint32(ds) >> 3)
	if h8 == 1 {
		goto eU
	}
	if h8 != 2 {
		goto eV
	}
	pP = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	pQ = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	kl = pP<<30 | pQ
	if h7 != 0 {
		goto eW
	}
	km = kl
eX:
	dY = km
eY:
	if uint64(dY+-9007199254740992) < 18428729675200069632 {
		goto au
	}
	oB = m.Env.PyLong_FromLongLong(m, dY<<10)
	a = m.M
	bb = oB
	goto y
eZ:
	if uint32(bR) < 2097152 {
		goto eT
	}
	dY = base.I64_extend_i32_u(bR)
	goto eY
eV:
	ox = m.G34
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+48))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+44))
	oA = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, s, h4)
	a = m.M
	bb = oA
	goto y
eU:
	h9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if h7 != 0 {
		goto e0
	}
	bR = h9
e1:
	if 0 <= bR {
		goto eZ
	}
	goto au
eW:
	km = 0 - kl
	goto eX
e0:
	bR = 0 - h9
	goto e1
e2:
	ih = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ie != 0 {
		goto e3
	}
	ii = ih
e4:
	oQ = m.Env.PyLong_FromLong(m, ii+-56320)
	a = m.M
	av = oQ
	goto k
d9:
	oN = m.G33
	if ic != oN {
		goto e5
	}
	p3 = *(*float64)(unsafe.Add(a, uint32(G)+8))
	oO = m.Env.PyFloat_FromDouble(m, base.F64_add(p3, float64(-56320)))
	a = m.M
	av = oO
	goto k
ea:
	ie = dv & 2
	ig = int32(uint32(dv) >> 3)
	if ig == 1 {
		goto e2
	}
	if ig != 2 {
		goto e6
	}
	pR = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	pS = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	kn = pR<<30 | pS
	if ie != 0 {
		goto e7
	}
	ko = kn
e8:
	oI = m.Env.PyLong_FromLongLong(m, ko+-56320)
	a = m.M
	av = oI
	goto k
e6:
	oJ = m.G34
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+48))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+4))
	oM = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, G, id)
	a = m.M
	av = oM
	goto k
e7:
	ko = 0 - kn
	goto e8
e5:
	oP = m.Env.PyNumber_Subtract(m, G, id)
	a = m.M
	av = oP
	goto k
e3:
	ii = 0 - ih
	goto e4
o:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	if aH != 0 {
		b9 = aH
		goto bk
	}
	iG = H
	iH = bQ
	iI = au
	goto bu
e9:
	ir = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ip != 0 {
		goto fa
	}
	is = ir
fb:
	o1 = m.Env.PyLong_FromLong(m, is+65536)
	a = m.M
	aH = o1
	goto o
eb:
	oY = m.G33
	if in != oY {
		goto fc
	}
	p4 = *(*float64)(unsafe.Add(a, uint32(H)+8))
	oZ = m.Env.PyFloat_FromDouble(m, base.F64_add(p4, float64(65536)))
	a = m.M
	aH = oZ
	goto o
ec:
	ip = dy & 2
	iq = int32(uint32(dy) >> 3)
	if iq == 1 {
		goto e9
	}
	if iq != 2 {
		goto fd
	}
	pT = int64(*(*uint32)(unsafe.Add(a, uint32(H)+16)))
	pU = int64(*(*uint32)(unsafe.Add(a, uint32(H)+12)))
	kp = pT<<30 | pU
	if ip != 0 {
		goto fe
	}
	kq = kp
ff:
	oT = m.Env.PyLong_FromLongLong(m, kq+65536)
	a = m.M
	aH = oT
	goto o
fd:
	oU = m.G34
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+48))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = m.T0[oW].(func(*base.Module, int32, int32) int32)(m, bc, H)
	a = m.M
	aH = oX
	goto o
fe:
	kq = 0 - kp
	goto ff
fc:
	o0 = m.Env.PyNumber_Add(m, bc, H)
	a = m.M
	aH = o0
	goto o
fa:
	is = 0 - ir
	goto fb
p:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	if aI != 0 {
		iD = aI
		goto eg
	}
	t = h
	p = 0
	u = e
	E = 124
	v = d
	w = o
	x = k
	y = l
	z = G
	A = b9
	B = f
	C = g
	D = au
	goto a
fg:
	iB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if iz != 0 {
		goto fh
	}
	iC = iB
fi:
	pc = m.Env.PyLong_FromLong(m, iC+6)
	a = m.M
	aI = pc
	goto p
ed:
	o9 = m.G33
	if ix != o9 {
		goto fj
	}
	p5 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	pa = m.Env.PyFloat_FromDouble(m, base.F64_add(p5, float64(6)))
	a = m.M
	aI = pa
	goto p
ee:
	iz = dz & 2
	iA = int32(uint32(dz) >> 3)
	if iA == 1 {
		goto fg
	}
	if iA != 2 {
		goto fk
	}
	pV = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	pW = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	kr = pV<<30 | pW
	if iz != 0 {
		goto fl
	}
	ks = kr
fm:
	o4 = m.Env.PyLong_FromLongLong(m, ks+6)
	a = m.M
	aI = o4
	goto p
fk:
	o5 = m.G34
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+48))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = m.T0[o7].(func(*base.Module, int32, int32) int32)(m, h, bd)
	a = m.M
	aI = o8
	goto p
fl:
	ks = 0 - kr
	goto fm
fj:
	pb = m.Env.PyNumber_InPlaceAdd(m, h, bd)
	a = m.M
	aI = pb
	goto p
fh:
	iC = 0 - iB
	goto fi
eh:
	ph = Fn8707(m, U)
	a = m.M
	ca = ph
	goto bp
ei:
	pg = m.Env.PyLong_AsLong(m, U)
	a = m.M
	ca = pg
	goto bp
aU:
	pj = m.Env.PyList_Append(m, n, V)
	a = m.M
	if pj != -1 {
		i = bi
		j = bj
		f = V
		S = bk
		q = g
		ac = d
		ad = k
		am = e
		goto P
	}
	K = bk
	L = I
	N = 126
	O = bi
	P = bj
	Q = V
	R = g
	goto b
aS:
	if iZ == 0 {
		goto fn
	}
	pk = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[143])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < i0 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = i0 + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[141])))
	ak = m.Env.PyObject_VectorcallMethod(m, pm, b+96, int32(-2147483646), cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	Fn8597(m, cc)
	a = m.M
	i1 = 99
	if ak == cd {
		dV = cd
		dW = i1
		goto S
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	pn = m.G20
	if i2 == pn {
		goto bv
	}
	po = m.G5
	if ak == po {
		goto bv
	}
	i3 = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(i2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i3 + 25192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pp
	pq = m.G10
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_Format(m, pr, i3+24732, b+32)
	a = m.M
	K = c
	L = cd
	N = i1
	O = i
	P = j
	Q = f
	R = q
	goto b
fn:
	ji = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ji <= cg {
		goto aQ
	}
	if cg <= ji>>1 {
		goto aQ
	}
	jj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= jj {
		dO = d
		dP = i
		dQ = j
		dR = f
		dS = c
		dT = q
		ch = cg
		goto Y
	}
	jk = c
	dN = d
	jl = i
	jm = j
	jn = f
	jo = q
	jp = jj
	jq = cg
	goto aR
bv:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dK
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[58])))
	al = Fn8614(m, pu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	ce = 100
	if al == 0 {
		t = c
		p = dK
		u = e
		E = ce
		v = d
		w = o
		x = k
		y = l
		z = i
		A = j
		B = f
		C = q
		D = ak
		goto a
	}
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[36])))
	bl = Fn8708(m, c, pw, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	if bl == 0 {
		t = c
		p = dK
		u = e
		E = ce
		v = d
		w = o
		x = k
		y = l
		z = i
		A = j
		B = f
		C = q
		D = ak
		goto a
	}
	px = *(*int32)(unsafe.Add(a, uint32(al)+4))
	py = m.G21
	if px == py {
		goto fp
	}
	dM = 0
	i8 = bW
	bU = al
	i9 = -2147483645
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	bm = Fn8622(m, bU, i8, i9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	Fn8597(m, dM)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ja {
		goto bw
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jb
	if jb != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bw:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jd {
		goto bx
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = je
	if je != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if bm != 0 {
		goto fr
	}
	t = c
	p = jc
	u = e
	E = ce
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = q
	D = ak
	goto a
fp:
	cf = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(al)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < i4 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = i4 + 1
fs:
	i5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < i5 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = i5 + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf
	i6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i6 {
		goto by
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i7
	if i7 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
by:
	dM = dL
	i8 = b + 96
	bU = cf
	i9 = 4
	goto fq
fr:
	jf = 0
	Fn8697(m, bm, jf)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jg {
		goto bz
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jh
	if jh != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	t = c
	p = jf
	u = e
	E = ce
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = q
	D = ak
	goto a
}
func Fn8796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cD, kH, b, d, cE, al, aS, kI, cF, P, kJ, d8, cG, d9, cH, ea int32
	var kK, Q, R, S, eb, ec, ed, ee, kL, kM, kN, kO, c, bO, kP, kQ int32
	var kR, ef, eg, eh, ei, ej, ek, el, kS, em, kT, kU, kV, kW, aT, cI int32
	var en, eo, kX, ep, eq, kY, kZ, aU, k0, er, es, et, k1, k2, k3, k4 int32
	var k5, eu, k6, ev, k7, aV, ew, k8, ex, ey, bP, ez, k9, la, lb, eA int32
	var lc, z, eB, ld, le, am, cJ, eC, eD, eE, lf, lg, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, eF, eG, ly int32
	var an, T, lz, eH, lA, lB, lC, lD, lE, bQ, bR, eI, eJ, eK, eL, ao int32
	var eM, aW, eN, lF, cK, eO, eP, eQ, eR, eS, eT, bS, lG, eU, lH, lI int32
	var lJ, aX, cL, eV, eW, lK, eX, lL, lM, lN, lO, lP, eY, lQ, eZ, lR int32
	var aY, e0, lS, e1, e2, bT, e3, lT, lU, lV, e4, lW, p, e5, lX, lY int32
	var ap, cM, e6, e7, e8, lZ, l3, l4, l5, l6, l7, l8, l9, e9, fa, ma int32
	var U, fb, cN, A, fc, fd, mb, fe, mc, md, me, cO, cP, ff, mf, fg int32
	var mg, mh, mi, mj, fh, mk, ml, mm, mn, fi, mo, mp, mq, mr, fj, ms int32
	var mt, mu, mv, mw, bU, cQ, fk, fl, fm, fn, fo, aq, fp, aZ, mx, my int32
	var mz, cR, fq, fr, fs, ft, fu, fv, cS, mA, fw, mB, mC, mD, a0, cT int32
	var fx, fy, mE, fz, mF, mG, mH, mI, mJ, fA, mK, fB, mL, a1, fC, mM int32
	var fD, bV, fE, mN, mO, mP, fF, mQ, u, fG, mR, mS, ar, cU, fH, fI int32
	var fJ, mT, mU, mV, mW, mX, mY, mZ, m0, fK, fL, m1, V, fM, K, bW int32
	var fN, fO, m2, fP, m3, m4, m5, fQ, m6, fR, m7, m8, m9, na, nb, cV int32
	var cW, fS, fT, fU, fV, fW, as, fX, a2, nc, nd, cX, fY, fZ, f0, f1 int32
	var cY, f2, f3, f4, f5, ne, f6, nf, ng, nh, a3, cZ, f7, f8, ni, f9 int32
	var nj, nk, nl, nm, nn, ga, no, gb, np, a4, gc, gd, nq, ge, gf, nr int32
	var gg, ns, nt, a5, c0, c1, at, gh, gi, c2, nu, nv, gj, gk, gl, gm int32
	var c3, nw, nx, c4, a6, ny, gn, nz, nA, nB, gp, nC, gq, nD, nE, nF int32
	var a7, c5, gr, gs, nG, gt, nH, nI, nJ, nK, nL, gu, nM, gv, nN, a8 int32
	var gw, gx, nO, gy, gz, nP, gA, nQ, nR, a9, c6, c7, au, gB, gC, c8 int32
	var nS, nT, gD, gE, gF, gG, c9, nU, nV, da, ba, nW, gH, nX, nY, nZ int32
	var gI, n0, gJ, n1, n2, n3, bb, db, gK, gL, n4, gM, n5, n6, n7, n8 int32
	var n9, gN, oa, gO, ob, bc, gP, gQ, oc, gR, gS, od, oe, of, og, bd int32
	var dc, dd, av, gT, gU, de, oh, oi, gV, gW, gX, gY, df, oj, ok, dg int32
	var be, ol, gZ, om, on, bX, g0, oo, op, oq, g1, or, B, os, ot, bY int32
	var dh, g2, g3, g4, g5, g6, bf, di, g7, g, g8, g9, ha, ou, hb, W int32
	var ov, ow, l, L, hc, ox, oy, hd, he, bg, hf, oz, dj, bZ, hg, oA int32
	var hh, dk, hi, hj, bh, oB, oC, oD, oE, dl, hk, hl, oF, oG, oH, bi int32
	var hm, b0, hn, dm, ho, hp, hq, dn, hr, bj, bk, bl, hs, o, ht, hu int32
	var do, oI, b1, bm, oJ, oK, aw, oL, bn, hv, oM, oN, hw, hx, hy, hz int32
	var hA, hB, hC, hD, hE, hF, bo, n, h, C, ax, oO, oP, oQ, hG, oR int32
	var hH, hI, oS, hJ, oT, oU, oV, oW, bp, dp, hK, hL, oX, hM, oY, oZ int32
	var o0, o1, o2, hN, o3, hO, o4, bq, hP, hQ, o5, hR, o6, o7, o8, o9 int32
	var hS, pa, pb, ay, pc, dq, dr, az, pd, hT, hU, D, pe, pf, hV, pg int32
	var hW, hX, hY, b2, hZ, ph, pi, pj, pk, h0, pl, N, pm, pn, aA, br int32
	var h1, h2, ds, dt, h3, h4, bs, X, b3, b4, po, pp, du, h5, h6, pq int32
	var dv, b5, pr, ps, pt, dw, bt, pu, h7, pv, pw, h8, px, h9, py, ia int32
	var pz, pA, pB, bu, dx, ib, ic, pC, id, pD, pE, pF, pG, pH, ie, pI int32
	var ig, pJ, bv, ih, ii, pK, ij, pL, pM, pN, ik, pO, il, pP, pQ, aB int32
	var pR, dy, dz, pS, aC, im, in, dA, pT, pU, io, pV, ip, iq, ir, b6 int32
	var is, pW, pX, pY, pZ, it, p0, E, p1, p2, aD, aE, iu, iv, dB, dC int32
	var iw, ix, bw, Y, b7, b8, p3, p4, b9, iy, iz, bx, p5, dD, p6, p7 int32
	var dE, p8, by, p9, iA, qa, qb, iB, qc, iC, qd, qe, qf, bz, dF, iD int32
	var iE, qg, iF, qh, qi, qj, qk, ql, iG, qm, iH, qn, bA, iI, iJ, qo int32
	var iK, qp, iL, qq, qr, aF, qs, dG, dH, aG, qt, iM, iN, F, qu, qv int32
	var iO, qw, iP, iQ, iR, ca, iS, qx, qy, qz, qA, dI, qB, qC, aH, qD int32
	var iT, iU, iV, iW, qE, iX, qF, O, qG, qH, aI, bB, iY, iZ, dJ, dK int32
	var i0, i1, bC, Z, cb, cc, qI, qJ, dL, i2, i3, qK, dM, cd, qL, qM int32
	var qN, dN, bD, qO, i4, qP, i, j, k, dO, dP, dQ, i5, qQ, qR, qS int32
	var qT, i6, i7, i8, ce, i9, qU, qV, qW, ja, jb, qX, v, qY, jc, jd int32
	var cf, je, qZ, q0, q1, jf, q2, G, q3, q4, cg, dR, jg, jh, ji, jj int32
	var jk, dS, jl, bE, jm, jn, jo, jp, jq, jr, js, jt, q5, dT, ju, q6 int32
	var q7, bF, jv, dU, dV, jw, jx, q8, q9, ra, rb, jy, jz, jA, jB, rc int32
	var dW, jC, rd, re, bG, rf, aJ, dX, jD, jE, jF, dY, jG, jH, rg, rh int32
	var bH, bI, jI, jJ, dZ, d0, jK, jL, ch, bJ, aa, ci, jM, jN, jO, jP int32
	var jQ, jR, jS, bK, bL, ri, rj, d1, bM, jT, jU, d2, d3, jV, jW, aK int32
	var aL, aM, aN, d4, d5, cj, jX, jY, d6, rk, rl, rm, rn, ro, q, r int32
	var s, t, jZ, j0, j1, j2, j3, ck, e, f, w, x, y, cl, cm, cn int32
	var co, bN, ab, ac, ad, ae, H, I, af, J, aO, cp, j4, j5, cq, j6 int32
	var j7, cr, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, aP, aQ, aR, cs int32
	var ct, cu, cv, d7, ki, kj, kk, kl, km, kn, ko, cw, cx, cy, cz, cA int32
	var cB, kp, kq, cC, ag, ah, ai, aj, ak, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA int32
	var rp, rq, kB, kC, rr, rs, kD, kE, rt, ru, rv, kF, kG int64
	var rw, rx, ry float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lb, lC, lV, me, mi, mm, mq, mu, mP, m5, m9, oq, oE, oH, pj, pY
	_, _, _, _ = qz, qW, q1, ro
	cD = 0
	kH = m.G0
	b = kH - 368
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cD
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cE = b + 320 | 4
	al = b + 324
	aS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	cF = kI
bn:
	P = *(*int32)(unsafe.Add(a, uint32(cF)))
	if P == 0 {
		goto bo
	}
	kJ = m.G5
	if P != kJ {
		goto bp
	}
bo:
	d8 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if d8 != 0 {
		cF = d8
		goto bn
	}
	cG = 0
	Q = cG
	R = cG
	S = cG
bq:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	if ed == 0 {
		goto ao
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if ee == 0 {
		goto ao
	}
	kL = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = kL
ap:
	if c != 0 {
		goto br
	}
	bO = 0
	Fn8723(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bO
	kP = m.G29
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn8732(m, aS, kQ)
	a = m.M
	if kR != 0 {
		goto bs
	}
	Fn8735(m, aS, R, Q, S)
	a = m.M
	e = bO
	f = 31
a:
	w = 0
	x = e
	y = f
d:
	cl = 0
	cm = w
	cn = x
	co = y
D:
	bN = 0
	ab = bN
	ac = bN
	ad = bN
	ae = bN
	H = cl
	I = cm
	af = bN
	J = cn
	aO = co
g:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cp == 0 {
		goto E
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < j4 {
		goto E
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = j5
	if j5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
E:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if cq == 0 {
		goto F
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j6 {
		goto F
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j7
	if j7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
F:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if cr == 0 {
		goto G
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j8 {
		goto G
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j9
	if j9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
G:
	if H == 0 {
		goto H
	}
	ka = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ka {
		goto H
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kb
	if kb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	if I == 0 {
		goto I
	}
	kc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kc {
		goto I
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kd
	if kd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	if J == 0 {
		goto J
	}
	ke = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ke {
		goto J
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kf
	if kf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	kg = m.G1
	Fn8733(m, kg+60643, aO, kg+2579)
	a = m.M
	kh = 0
	if c != 0 {
		cw = kh
		cx = ab
		cy = ac
		cz = ad
		cA = ae
		cB = af
		goto aq
	}
	cC = kh
	ag = ab
	ah = ac
	ai = ad
	aj = ae
	ak = af
K:
	if ak == 0 {
		goto L
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kr {
		goto L
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ks
	if ks != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	if ai == 0 {
		goto M
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kt {
		goto M
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ku
	if ku != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
M:
	if ag == 0 {
		goto N
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kv {
		goto N
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kw
	if kw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	if ah == 0 {
		goto O
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kx {
		goto O
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ky
	if ky != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	if aj == 0 {
		goto P
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kz {
		goto P
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kA
	if kA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
P:
	m.G0 = b + 368
	return cC
bp:
	d9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d9 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = d9 + 1
bt:
	cH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ea {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ea + 1
bu:
	kK = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Q = P
	R = cH
	S = kK
	goto bq
ao:
	if ec == 0 {
		goto bv
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if kM != 0 {
		kN = Fn8797(m, l1, l2)
		a = m.M
		c = kN
		goto ap
	}
bv:
	kO = Fn8798(m, l1, l2)
	a = m.M
	c = kO
	goto ap
aq:
	kp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kp {
		cC = cw
		ag = cx
		ah = cy
		ai = cz
		aj = cA
		ak = cB
		goto K
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kq
	if kq != 0 {
		cC = cw
		ag = cx
		ah = cy
		ai = cz
		aj = cA
		ak = cB
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cC = cw
	ag = cx
	ah = cy
	ai = cz
	aj = cA
	ak = cB
	goto K
ar:
	*(*int32)(unsafe.Add(a, uint32(kn))) = 0
	cw = ki
	cx = kj
	cy = kk
	cz = kl
	cA = km
	cB = ko
	goto aq
l:
	d7 = 0
	ki = cs
	kj = d7
	kk = d7
	kl = ct
	km = d7
	kn = cu
	ko = cv
	goto ar
e:
	cs = aP
	ct = 0
	cu = aQ
	cv = aR
	goto l
as:
	ck = 0
	ab = ck
	ac = ck
	ad = ck
	ae = ck
	H = jZ
	I = j0
	af = j1
	J = j2
	aO = j3
	goto g
c:
	jZ = 0
	j0 = q
	j1 = r
	j2 = s
	j3 = t
	goto as
Q:
	jX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jX {
		goto at
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jY
	if jY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d6
	rk = Fn8807(m)
	a = m.M
	if rk != 0 {
		q = cj
		r = g
		s = d6
		t = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d5
	rl = m.G1
	rm = m.G24
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = m.Env.PyErr_Format(m, rn, rl+48057, b+304)
	a = m.M
	q = cj
	r = g
	s = d6
	t = L
	goto c
f:
	ab = n
	ac = h
	ad = C
	ae = 0
	H = aK
	I = aL
	af = g
	J = aM
	aO = aN
	goto g
au:
	if i5 != 0 {
		goto bw
	}
	qQ = m.G12
	if h == qQ {
		goto av
	}
	qR = m.G11
	if h == qR {
		goto av
	}
	qS = m.G5
	if h != qS {
		goto bx
	}
av:
	qT = m.G12
	i8 = base.B2i32(h == qT)
by:
	if i8 == 0 {
		goto bz
	}
bw:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ce != 0 {
		goto bA
	}
	i9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = i9 + 13290
	qU = m.G16
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = m.Env.PyErr_Format(m, qV, i9+55760, b+256)
	a = m.M
	ja = 0
	aK = ja
	aL = ja
	aM = ax
	aN = 53
	goto f
R:
	q = dO
	r = dP
	s = 0
	t = dQ
	goto c
b:
	q = 0
	r = i
	s = j
	t = k
	goto c
m:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bX != 0 {
		goto bB
	}
	g0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g0 + 39339
	oo = m.G16
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, g0+55760, b+176)
	a = m.M
	e = 0
	f = 49
	goto a
n:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[144])))
	bd = Fn8802(m, l2, og, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bd
	dc = 46
	dd = 0
	if bd == dd {
		e = dd
		f = dc
		goto a
	}
	av = Fn8803(m, l1, b+364, b+352)
	a = m.M
	if av == 0 {
		e = dd
		f = dc
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gT {
		goto aw
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gU
	if gU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aw:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = de
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[145])))
	gV = Fn8804(m, av, oi)
	a = m.M
	if gV < de {
		w = av
		x = de
		y = dc
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gW {
		goto ax
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gX
	if gX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	if gV == 0 {
		goto m
	}
	gY = 47
	df = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[144])))
	dg = Fn8802(m, l2, ok, 5)
	a = m.M
	if dg == df {
		e = df
		f = gY
		goto a
	}
	be = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = be
	if be == 0 {
		w = dg
		x = df
		y = gY
		goto d
	}
	ol = m.G11
	gZ = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < gZ {
		goto bC
	}
	om = m.G11
	*(*int32)(unsafe.Add(a, uint32(om))) = gZ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = dg
	on = m.G11
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = on
	aP = be
	aQ = b + 352
	aR = 0
	goto e
ay:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[146])))
	if c != oe {
		goto m
	}
	goto n
az:
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n2 = m.G20
	if n1 != n2 {
		goto bD
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n3 != 1 {
		goto bE
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	db = bb & 32
	gK = int32(uint32(bb)>>2) & 7
	if gK == 1 {
		goto bF
	}
	if gK != 2 {
		goto bG
	}
	if db == 0 {
		goto bH
	}
	if bb&64 != 0 {
		goto bI
	}
	gL = 28
bJ:
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+gL))))
	bc = n4
o:
	if bc == 102 {
		gP = 1
		goto bK
	}
bE:
	gP = 0
bK:
	gS = gP
bL:
	if gS == 0 {
		goto m
	}
	goto n
p:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[147])))
	a9 = Fn8802(m, l2, nR, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a9
	c6 = 44
	c7 = 0
	if a9 == c7 {
		e = c7
		f = c6
		goto a
	}
	au = Fn8803(m, l1, b+364, b+352)
	a = m.M
	if au == 0 {
		e = c7
		f = c6
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gB {
		goto aA
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gC
	if gC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aA:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c8
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[148])))
	gD = Fn8804(m, au, nT)
	a = m.M
	if gD < c8 {
		w = au
		x = c8
		y = c6
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gE {
		goto aB
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gF
	if gF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aB:
	if gD == 0 {
		goto bM
	}
	gG = 45
	c9 = 0
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[147])))
	da = Fn8802(m, l2, nV, 4)
	a = m.M
	if da == c9 {
		e = c9
		f = gG
		goto a
	}
	ba = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ba
	if ba == 0 {
		w = da
		x = c9
		y = gG
		goto d
	}
	nW = m.G12
	gH = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < gH {
		goto bN
	}
	nX = m.G12
	*(*int32)(unsafe.Add(a, uint32(nX))) = gH + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = da
	nY = m.G12
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = nY
	aP = ba
	aQ = b + 352
	aR = 0
	goto e
aC:
	nD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nE = m.G20
	if nD != nE {
		goto bO
	}
	nF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nF != 1 {
		goto bP
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c5 = a7 & 32
	gr = int32(uint32(a7)>>2) & 7
	if gr == 1 {
		goto bQ
	}
	if gr != 2 {
		goto bR
	}
	if c5 == 0 {
		goto bS
	}
	if a7&64 != 0 {
		goto bT
	}
	gs = 28
bU:
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(c+gs))))
	a8 = nG
q:
	if a8 == 116 {
		gw = 1
		goto bV
	}
bP:
	gw = 0
bV:
	gz = gw
bW:
	if gz != 0 {
		goto p
	}
	nP = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[146])))
	if c != gA {
		gJ = gA
		goto az
	}
	goto n
S:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[147])))
	a5 = Fn8802(m, l2, nt, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a5
	c0 = 42
	c1 = 0
	if a5 == c1 {
		e = c1
		f = c0
		goto a
	}
	at = Fn8803(m, l1, b+364, b+352)
	a = m.M
	if at == 0 {
		e = c1
		f = c0
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gh {
		goto aD
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gi
	if gi != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aD:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c2
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[149])))
	gj = Fn8804(m, at, nv)
	a = m.M
	if gj < c2 {
		w = at
		x = c2
		y = c0
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gk {
		goto aE
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gl
	if gl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aE:
	if gj == 0 {
		goto bX
	}
	gm = 43
	c3 = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[147])))
	c4 = Fn8802(m, l2, nx, 4)
	a = m.M
	if c4 == c3 {
		e = c3
		f = gm
		goto a
	}
	a6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a6
	if a6 == 0 {
		w = c4
		x = c3
		y = gm
		goto d
	}
	ny = m.G5
	gn = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < gn {
		goto bY
	}
	nz = m.G5
	*(*int32)(unsafe.Add(a, uint32(nz))) = gn + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = c4
	nA = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = nA
	aP = a6
	aQ = b + 352
	aR = 0
	goto e
T:
	ne = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[150])))
	if c == f6 {
		goto S
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ng = m.G20
	if nf != ng {
		goto bZ
	}
	nh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nh != 1 {
		goto b0
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cZ = a3 & 32
	f7 = int32(uint32(a3)>>2) & 7
	if f7 == 1 {
		goto b1
	}
	if f7 != 2 {
		goto b2
	}
	if cZ == 0 {
		goto b3
	}
	if a3&64 != 0 {
		goto b4
	}
	f8 = 28
b5:
	ni = int32(*(*uint16)(unsafe.Add(a, uint32(c+f8))))
	a4 = ni
r:
	if a4 == 110 {
		gc = 1
		goto b6
	}
b0:
	gc = 0
b6:
	gf = gc
b7:
	if gf != 0 {
		goto S
	}
	nr = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[151])))
	if c != gg {
		gq = gg
		goto aC
	}
	goto p
b8:
	aP = cX
	aQ = b + 352
	aR = cY
	goto e
aF:
	i = f4
	j = 0
	k = f5
	goto b
s:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bV != 0 {
		goto b9
	}
	fE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fE + 5304
	mN = m.G16
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, fE+55760, b+128)
	a = m.M
	e = 0
	f = 41
	goto a
U:
	mA = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[152])))
	if c == fw {
		goto s
	}
	mB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mC = m.G20
	if mB != mC {
		goto ca
	}
	mD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mD != 1 {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cT = a0 & 32
	fx = int32(uint32(a0)>>2) & 7
	if fx == 1 {
		goto cb
	}
	if fx != 2 {
		goto cc
	}
	if cT == 0 {
		goto cd
	}
	if a0&64 != 0 {
		goto ce
	}
	fy = 28
cf:
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(c+fy))))
	a1 = mE
t:
	if a1 == 91 {
		goto s
	}
	goto T
cg:
	mf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mf != 0 {
		goto ch
	}
	fg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fg + 60672
	mg = m.G16
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, fg+55760, b+64)
	a = m.M
V:
	cl = p
	cm = A
	cn = 0
	co = 39
	goto D
W:
	ff = 0
	cl = cO
	cm = ff
	cn = ff
	co = cP
	goto D
u:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e2
	bT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bT != 0 {
		goto ci
	}
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e3 + 12544
	lT = m.G16
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, e3+55760, b+32)
	a = m.M
	e = e2
	f = 38
	goto a
X:
	lG = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[153])))
	if c == eU {
		goto u
	}
	lH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lI = m.G20
	if lH != lI {
		goto cj
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lJ != 1 {
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = aX & 32
	eV = int32(uint32(aX)>>2) & 7
	if eV == 1 {
		goto ck
	}
	if eV != 2 {
		goto cl
	}
	if cL == 0 {
		goto cm
	}
	if aX&64 != 0 {
		goto cn
	}
	eW = 28
co:
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(c+eW))))
	aY = lK
v:
	if aY == 123 {
		goto u
	}
	goto U
Y:
	lz = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if lz != 0 {
		goto cp
	}
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eH + 11813
	lA = m.G16
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, eH+55760, b+16)
	a = m.M
	cO = T
	cP = 36
	goto W
h:
	if an != 0 {
		T = an
		goto Y
	}
	e = 0
	f = 36
	goto a
cq:
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if eD != 0 {
		goto cr
	}
	eG = eF
cs:
	ly = m.Env.PyLong_FromLong(m, eG+1)
	a = m.M
	an = ly
	goto h
ct:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[153])))
	lp = m.G5
	if lo == lp {
		goto u
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[152])))
	if c == lr {
		goto s
	}
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[150])))
	lu = m.G5
	if lt == lu {
		goto S
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[151])))
	lx = m.G5
	if lw == lx {
		goto p
	}
	goto ay
Z:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ey
	bP = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bP != 0 {
		goto cu
	}
	ez = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ez + 50282
	k9 = m.G16
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, ez+55760, b)
	a = m.M
	e = ey
	f = 36
	goto a
cv:
	ew = 0
	k8 = m.Env.PyObject_RichCompare(m, c, em, int32(2))
	a = m.M
	ex = Fn8800(m, k8)
	a = m.M
	if ew <= ex {
		goto cw
	}
	e = ew
	f = 35
	goto a
i:
	if aV == 34 {
		goto Z
	}
	goto X
cx:
	if cI == 0 {
		goto cy
	}
	if aT&64 != 0 {
		goto cz
	}
	eu = 28
cA:
	ev = c + eu
cB:
	k7 = *(*int32)(unsafe.Add(a, uint32(ev)))
	aV = k7
	goto i
cC:
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(k4))))
	aV = k5
	goto i
cD:
	if cI == 0 {
		goto cE
	}
	if aT&64 != 0 {
		goto cF
	}
	et = 28
cG:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+et))))
	aV = k1
	goto i
bs:
	ep = m.G1
	Fn8733(m, ep+60643, 31, ep+2579)
	a = m.M
	Fn8734(m, aS, b+360, b+356, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l2
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eq
	kY = m.G25
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	aU = Fn8738(m, kZ, b+324, -2147483647)
	a = m.M
	if aU == eq {
		goto aa
	}
	k0 = m.G5
	Fn8799(m, aU, k0)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < er {
		goto aa
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = es
	if es != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aa:
	Fn8735(m, aS, R, Q, S)
	a = m.M
	e = bO
	f = 33
	goto a
br:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ef
	if R == ef {
		goto ab
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto ab
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	if Q == 0 {
		goto ac
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto ac
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	if S == 0 {
		goto ad
	}
	ek = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ek {
		goto ad
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = el
	if el != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	kS = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[154])))
	if c == em {
		goto Z
	}
	kT = m.G5
	if c == kT {
		goto ct
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kV = m.G20
	if kU != kV {
		goto cv
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kW != 1 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = aT & 32
	en = int32(uint32(aT)>>2) & 7
	if en == 1 {
		goto cD
	}
	if en != 2 {
		goto cx
	}
	if cI == 0 {
		goto cC
	}
	if aT&64 != 0 {
		goto cH
	}
	eo = 28
cI:
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(c+eo))))
	aV = kX
	goto i
cH:
	eo = 20
	goto cI
cE:
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	aV = k3
	goto i
cF:
	et = 20
	goto cG
cy:
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ev = k6
	goto cB
cz:
	eu = 20
	goto cA
cw:
	if ex == 0 {
		goto X
	}
	goto Z
cu:
	eA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eA {
		z = bP
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eA + 1
	lc = *(*int32)(unsafe.Add(a, uint32(d)+52))
	z = lc
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = z
	eB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ld = m.G34
	le = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[155])))
	if eB != ld {
		goto cK
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cJ&1 == 0 {
		goto cL
	}
	eC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eC {
		T = am
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eC + 1
	T = am
	goto Y
cK:
	lk = m.G33
	if eB != lk {
		goto cM
	}
	rw = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	ll = m.Env.PyFloat_FromDouble(m, base.F64_add(rw, float64(1)))
	a = m.M
	an = ll
	goto h
cL:
	eD = cJ & 2
	eE = int32(uint32(cJ) >> 3)
	if eE == 1 {
		goto cq
	}
	if eE != 2 {
		goto cN
	}
	rp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	rq = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	kB = rp<<30 | rq
	if eD != 0 {
		goto cO
	}
	kC = kB
cP:
	lf = m.Env.PyLong_FromLongLong(m, kC+1)
	a = m.M
	an = lf
	goto h
cN:
	lg = m.G34
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+48))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.T0[li].(func(*base.Module, int32, int32) int32)(m, l2, am)
	a = m.M
	an = lj
	goto h
cO:
	kC = 0 - kB
	goto cP
cM:
	lm = m.Env.PyNumber_Add(m, l2, am)
	a = m.M
	an = lm
	goto h
cr:
	eG = 0 - eF
	goto cs
cp:
	lD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lE = m.G21
	if lD == lE {
		goto cQ
	}
	ao = 0
	eM = cE
	aW = z
	eN = -2147483645
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ao
	lF = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lF
	cK = Fn8738(m, aW, eM, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cK
	if ao == 0 {
		goto ae
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eO {
		goto ae
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eP
	if eP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eQ {
		goto aG
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eR
	if eR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aG:
	eS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eS {
		goto aH
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eT
	if eT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aH:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bS
	if cK == bS {
		goto cS
	}
	aP = cK
	aQ = b + 352
	aR = bS
	goto e
cQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eI {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eI + 1
cT:
	eJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eJ {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eJ + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bR
	eK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eK {
		goto aI
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eL
	if eL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	ao = bQ
	eM = b + 320
	aW = bR
	eN = 4
	goto cR
cS:
	i = bS
	j = 0
	k = 36
	goto b
cj:
	e0 = 0
	lS = m.Env.PyObject_RichCompare(m, c, eU, int32(2))
	a = m.M
	e1 = Fn8800(m, lS)
	a = m.M
	if e0 <= e1 {
		goto cV
	}
	e = e0
	f = 37
	goto a
cl:
	if cL == 0 {
		goto cW
	}
	if aX&64 != 0 {
		goto cX
	}
	eY = 28
cY:
	eZ = c + eY
cZ:
	lR = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aY = lR
	goto v
cm:
	lO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(lO))))
	aY = lP
	goto v
ck:
	if cL == 0 {
		goto c0
	}
	if aX&64 != 0 {
		goto c1
	}
	eX = 28
c2:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(c+eX))))
	aY = lL
	goto v
cn:
	eW = 20
	goto co
c0:
	lM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(lM))))
	aY = lN
	goto v
c1:
	eX = 20
	goto c2
cW:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eZ = lQ
	goto cZ
cX:
	eY = 20
	goto cY
cV:
	if e1 == 0 {
		goto U
	}
	goto u
ci:
	e4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < e4 {
		p = bT
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = e4 + 1
	lW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	p = lW
c3:
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lX = m.G34
	lY = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[155])))
	if e5 != lX {
		goto c4
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cM&1 == 0 {
		goto c5
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e6 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = e6 + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ap
	fb = ap
c7:
	cN = 38
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		cO = p
		cP = cN
		goto W
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fc {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fc + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = fb
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l1
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fd
	mb = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if mb != 0 {
		goto cg
	}
	fe = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fe + 11813
	mc = m.G16
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, fe+55760, b+48)
	a = m.M
	cl = p
	cm = A
	cn = fd
	co = cN
	goto D
j:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = U
	if U != 0 {
		fb = U
		goto c7
	}
	cO = p
	cP = 38
	goto W
c9:
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if e7 != 0 {
		goto da
	}
	fa = e9
db:
	ma = m.Env.PyLong_FromLong(m, fa+1)
	a = m.M
	U = ma
	goto j
c4:
	l7 = m.G33
	if e5 != l7 {
		goto dc
	}
	rx = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	l8 = m.Env.PyFloat_FromDouble(m, base.F64_add(rx, float64(1)))
	a = m.M
	U = l8
	goto j
c5:
	e7 = cM & 2
	e8 = int32(uint32(cM) >> 3)
	if e8 == 1 {
		goto c9
	}
	if e8 != 2 {
		goto dd
	}
	rr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	rs = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	kD = rr<<30 | rs
	if e7 != 0 {
		goto de
	}
	kE = kD
df:
	lZ = m.Env.PyLong_FromLongLong(m, kE+1)
	a = m.M
	U = lZ
	goto j
dd:
	l3 = m.G34
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l2, ap)
	a = m.M
	U = l6
	goto j
de:
	kE = 0 - kD
	goto df
dc:
	l9 = m.Env.PyNumber_Add(m, l2, ap)
	a = m.M
	U = l9
	goto j
da:
	fa = 0 - e9
	goto db
ch:
	mj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if mj == 0 {
		fh = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = fh + 47735
		mk = m.G16
		ml = *(*int32)(unsafe.Add(a, uint32(mk)))
		mm = m.Env.PyErr_Format(m, ml, fh+55760, b+80)
		a = m.M
		goto V
	}
	mn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if mn == 0 {
		fi = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = fi + 47747
		mo = m.G16
		mp = *(*int32)(unsafe.Add(a, uint32(mo)))
		mq = m.Env.PyErr_Format(m, mp, fi+55760, b+96)
		a = m.M
		goto V
	}
	mr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mr == 0 {
		fj = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = fj + 40599
		ms = m.G16
		mt = *(*int32)(unsafe.Add(a, uint32(ms)))
		mu = m.Env.PyErr_Format(m, mt, fj+55760, b+112)
		a = m.M
		goto V
	}
	mv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mw = m.G21
	if mv == mw {
		goto dg
	}
	fo = -2147483642
	aq = 0
	fp = cE
	aZ = p
dh:
	mx = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(d)+8))
	rt = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rt
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = mz
	cR = Fn8738(m, aZ, fp, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cR
	if aq == 0 {
		goto af
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fs {
		goto aJ
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ft
	if ft != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aK:
	cS = 0
	if cR == cS {
		f4 = cS
		f5 = cN
		goto aF
	}
	aP = cR
	aQ = b + 352
	aR = cS
	goto e
dg:
	bU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bU
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fk {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fk + 1
di:
	fl = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fl {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fl + 1
dj:
	fm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fm {
		goto aL
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fn
	if fn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	fo = 7
	aq = bU
	fp = b + 320
	aZ = cQ
	goto dh
ca:
	fC = 0
	mM = m.Env.PyObject_RichCompare(m, c, fw, int32(2))
	a = m.M
	fD = Fn8800(m, mM)
	a = m.M
	if fC <= fD {
		goto dk
	}
	e = fC
	f = 40
	goto a
cc:
	if cT == 0 {
		goto dl
	}
	if a0&64 != 0 {
		goto dm
	}
	fA = 28
dn:
	fB = c + fA
do:
	mL = *(*int32)(unsafe.Add(a, uint32(fB)))
	a1 = mL
	goto t
cd:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(mI))))
	a1 = mJ
	goto t
cb:
	if cT == 0 {
		goto dp
	}
	if a0&64 != 0 {
		goto dq
	}
	fz = 28
dr:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(c+fz))))
	a1 = mF
	goto t
ce:
	fy = 20
	goto cf
dp:
	mG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	a1 = mH
	goto t
dq:
	fz = 20
	goto dr
dl:
	mK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fB = mK
	goto do
dm:
	fA = 20
	goto dn
dk:
	if fD == 0 {
		goto T
	}
	goto s
b9:
	fF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fF {
		u = bV
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fF + 1
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	u = mQ
ds:
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mR = m.G34
	mS = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[155])))
	if fG != mR {
		goto dt
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cU&1 == 0 {
		goto du
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fH {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fH + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ar
	fM = ar
dw:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = K
	bW = 41
	if K == 0 {
		fQ = bW
		goto aM
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fN {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fN + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = fM
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = l1
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fO
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if m2 == 0 {
		fP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = fP + 60672
		m3 = m.G16
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
		m5 = m.Env.PyErr_Format(m, m4, fP+55760, b+144)
		a = m.M
		w = u
		x = fO
		y = bW
		goto d
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if m6 != 0 {
		goto dy
	}
	fR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fR + 47724
	m7 = m.G16
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, fR+55760, b+160)
	a = m.M
	w = u
	x = 0
	y = bW
	goto d
aM:
	w = u
	x = 0
	y = fQ
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = V
	if V != 0 {
		fM = V
		goto dw
	}
	fQ = 41
	goto aM
dz:
	fK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if fI != 0 {
		goto dA
	}
	fL = fK
dB:
	m1 = m.Env.PyLong_FromLong(m, fL+1)
	a = m.M
	V = m1
	goto k
dt:
	mY = m.G33
	if fG != mY {
		goto dC
	}
	ry = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	mZ = m.Env.PyFloat_FromDouble(m, base.F64_add(ry, float64(1)))
	a = m.M
	V = mZ
	goto k
du:
	fI = cU & 2
	fJ = int32(uint32(cU) >> 3)
	if fJ == 1 {
		goto dz
	}
	if fJ != 2 {
		goto dD
	}
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	rv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	kF = ru<<30 | rv
	if fI != 0 {
		goto dE
	}
	kG = kF
dF:
	mT = m.Env.PyLong_FromLongLong(m, kG+1)
	a = m.M
	V = mT
	goto k
dD:
	mU = m.G34
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+48))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.T0[mW].(func(*base.Module, int32, int32) int32)(m, l2, ar)
	a = m.M
	V = mX
	goto k
dE:
	kG = 0 - kF
	goto dF
dC:
	m0 = m.Env.PyNumber_Add(m, l2, ar)
	a = m.M
	V = m0
	goto k
dA:
	fL = 0 - fK
	goto dB
dy:
	na = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nb = m.G21
	if na == nb {
		goto dG
	}
	fW = -2147483645
	as = 0
	fX = cE
	a2 = u
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = as
	nc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nd
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nc
	cX = Fn8738(m, a2, fX, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cX
	if as == 0 {
		goto ag
	}
	fY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fY {
		goto ag
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fZ
	if fZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f0 {
		goto aN
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f1
	if f1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aN:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cY
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f2 {
		goto aO
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f3
	if f3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aO:
	if cX != 0 {
		goto b8
	}
	f4 = cY
	f5 = bW
	goto aF
dG:
	cV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fS {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fS + 1
dI:
	fT = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fT {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fT + 1
dJ:
	fU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fU {
		goto aP
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fV
	if fV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	fW = 4
	as = cW
	fX = b + 320
	a2 = cV
	goto dH
bZ:
	gd = 0
	nq = m.Env.PyObject_RichCompare(m, c, f6, int32(2))
	a = m.M
	ge = Fn8800(m, nq)
	a = m.M
	if gd <= ge {
		gf = ge
		goto b7
	}
	e = gd
	f = 42
	goto a
b2:
	if cZ == 0 {
		goto dK
	}
	if a3&64 != 0 {
		goto dL
	}
	ga = 28
dM:
	gb = c + ga
dN:
	np = *(*int32)(unsafe.Add(a, uint32(gb)))
	a4 = np
	goto r
b3:
	nm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(nm))))
	a4 = nn
	goto r
b1:
	if cZ == 0 {
		goto dO
	}
	if a3&64 != 0 {
		goto dP
	}
	f9 = 28
dQ:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(c+f9))))
	a4 = nj
	goto r
b4:
	f8 = 20
	goto b5
dO:
	nk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk))))
	a4 = nl
	goto r
dP:
	f9 = 20
	goto dQ
dK:
	no = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gb = no
	goto dN
dL:
	ga = 20
	goto dM
bX:
	nB = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[151])))
	if c == gp {
		goto p
	}
	nC = m.G5
	if c == nC {
		goto ay
	}
	gq = gp
	goto aC
bO:
	gx = 0
	nO = m.Env.PyObject_RichCompare(m, c, gq, int32(2))
	a = m.M
	gy = Fn8800(m, nO)
	a = m.M
	if gx <= gy {
		gz = gy
		goto bW
	}
	e = gx
	f = 44
	goto a
bR:
	if c5 == 0 {
		goto dR
	}
	if a7&64 != 0 {
		goto dS
	}
	gu = 28
dT:
	gv = c + gu
dU:
	nN = *(*int32)(unsafe.Add(a, uint32(gv)))
	a8 = nN
	goto q
bS:
	nK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(nK))))
	a8 = nL
	goto q
bQ:
	if c5 == 0 {
		goto dV
	}
	if a7&64 != 0 {
		goto dW
	}
	gt = 28
dX:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(c+gt))))
	a8 = nH
	goto q
bT:
	gs = 20
	goto bU
dV:
	nI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(nI))))
	a8 = nJ
	goto q
dW:
	gt = 20
	goto dX
dR:
	nM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gv = nM
	goto dU
dS:
	gu = 20
	goto dT
bM:
	nZ = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[146])))
	if c == gI {
		goto n
	}
	n0 = m.G5
	if c == n0 {
		goto m
	}
	gJ = gI
	goto az
bD:
	gQ = 0
	oc = m.Env.PyObject_RichCompare(m, c, gJ, int32(2))
	a = m.M
	gR = Fn8800(m, oc)
	a = m.M
	if gQ <= gR {
		gS = gR
		goto bL
	}
	e = gQ
	f = 46
	goto a
bG:
	if db == 0 {
		goto dY
	}
	if bb&64 != 0 {
		goto dZ
	}
	gN = 28
d0:
	gO = c + gN
d1:
	ob = *(*int32)(unsafe.Add(a, uint32(gO)))
	bc = ob
	goto o
bH:
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(n8))))
	bc = n9
	goto o
bF:
	if db == 0 {
		goto d2
	}
	if bb&64 != 0 {
		goto d3
	}
	gM = 28
d4:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+gM))))
	bc = n5
	goto o
bI:
	gL = 20
	goto bJ
d2:
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(n6))))
	bc = n7
	goto o
d3:
	gM = 20
	goto d4
dY:
	oa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gO = oa
	goto d1
dZ:
	gN = 20
	goto d0
bB:
	g1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g1 {
		B = bX
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = g1 + 1
	or = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = or
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = B
	os = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ot = m.G21
	if os == ot {
		goto d6
	}
	g6 = al
	bf = B
	di = 0
	g7 = -2147483646
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = di
	g = Fn8738(m, bf, g6, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g
	Fn8723(m, di)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g8 {
		goto aQ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g9
	if g9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aQ:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ha
	if g != 0 {
		goto d8
	}
	e = ha
	f = 49
	goto a
d6:
	bY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < g2 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = g2 + 1
d9:
	g3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < g3 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = g3 + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bY
	g4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g4 {
		goto aR
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g5
	if g5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aR:
	g6 = b + 320
	bf = bY
	di = dh
	g7 = 3
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	ou = m.G5
	if g == ou {
		goto eb
	}
	hb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hb {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hb + 1
ec:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = g
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[156])))
	l = m.Env.PyObject_VectorcallMethod(m, ow, b+320, int32(-2147483647), W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l
	Fn8723(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = W
	L = 51
	if l == W {
		i = g
		j = W
		k = L
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ox = m.G31
	if hc == ox {
		goto ed
	}
	oy = m.G30
	if hc != oy {
		goto ee
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hd != 3 {
		bh = hd
		goto aS
	}
	he = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hf {
		dj = he
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hf + 1
	oz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dj = oz
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bg
	bZ = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hg {
		hh = dj
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hg + 1
	oA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hh = oA
eg:
	dk = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(dk)))
	if hi <= 1073741823 {
		hp = hi
		hq = bZ
		dn = dk
		hr = bg
		goto aT
	}
	bj = bZ
	bk = dk
	bl = bg
aU:
	hs = *(*int32)(unsafe.Add(a, uint32(l)))
	if hs <= 1073741823 {
		goto eh
	}
	bo = b + 352
	n = bj
	h = bk
	C = bl
w:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ax
	oO = m.G5
	oP = m.G11
	oQ = m.G12
	hG = base.B2i32(n == oQ) | (base.B2i32(n == oP) | base.B2i32(n == oO))
	if hG != 1 {
		goto ei
	}
	oR = m.G12
	i5 = base.B2i32(n == oR)
	goto au
eb:
	oS = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[157])))
	if c == hJ {
		goto ej
	}
	oT = m.G5
	if c == oT {
		goto ek
	}
	oU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oV = m.G20
	if oU != oV {
		goto el
	}
	oW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oW != 1 {
		goto em
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dp = bp & 32
	hK = int32(uint32(bp)>>2) & 7
	if hK == 1 {
		goto en
	}
	if hK != 2 {
		goto eo
	}
	if dp == 0 {
		goto ep
	}
	if bp&64 != 0 {
		goto eq
	}
	hL = 28
er:
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(c+hL))))
	bq = oX
x:
	if bq == 78 {
		hP = 1
		goto es
	}
em:
	hP = 0
es:
	hS = hP
et:
	if hS == 0 {
		goto eu
	}
ej:
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[158])))
	ay = Fn8802(m, l2, pb, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ay
	pc = m.G5
	dq = 57
	dr = 0
	if ay == dr {
		dO = dr
		dP = pc
		dQ = dq
		goto R
	}
	az = Fn8803(m, l1, b+364, b+348)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = az
	pd = m.G5
	if az == 0 {
		q = dr
		r = pd
		s = ay
		t = dq
		goto c
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hT {
		goto aV
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hU
	if hU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aV:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = D
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[159])))
	hV = Fn8804(m, az, pf)
	a = m.M
	pg = m.G5
	if hV < D {
		ab = D
		ac = D
		ad = D
		ae = D
		H = D
		I = D
		af = pg
		J = D
		aO = dq
		goto g
	}
	hW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hW {
		goto aW
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hX
	if hX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aW:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hY
	if hV == hY {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if b2 != 0 {
		goto ew
	}
	hZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hZ + 9633
	ph = m.G16
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_Format(m, pi, hZ+55760, b+224)
	a = m.M
	pk = m.G5
	i = pk
	j = 0
	k = 58
	goto b
aX:
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
	bo = hB
	n = hC
	h = hD
	C = hE
	goto w
eh:
	hz = hs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hz
	hA = b + 352
	if hz != 0 {
		bo = hA
		n = bj
		h = bk
		C = bl
		goto w
	}
	hB = hA
	hC = bj
	hD = bk
	hE = bl
	hF = l
	goto aX
ee:
	o = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = o
	if o == 0 {
		i = g
		j = W
		k = L
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ht {
		goto aY
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hu
	if hu != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aY:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = do
	oI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(oI)+112))
	bm = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bm
	oJ = m.G1
	if bm != 0 {
		goto ex
	}
	d4 = 0
	d5 = oJ + 24961
	cj = do
	goto Q
aT:
	*(*int32)(unsafe.Add(a, uint32(dn))) = hp + 1
	bj = hq
	bk = dn
	bl = hr
	goto aU
ey:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bi
	hm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hm {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hm + 1
ez:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hn {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = hn + 1
eA:
	dm = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741824 <= ho {
		bj = b0
		bk = dm
		bl = bi
		goto aU
	}
	hp = ho
	hq = b0
	dn = dm
	hr = bi
	goto aT
aS:
	if bh < 4 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 3
	oB = m.G1
	oC = m.G24
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, oB+94881, b+272)
	a = m.M
	i = g
	j = W
	k = L
	goto b
ed:
	hj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hj == 3 {
		goto ey
	}
	bh = hj
	goto aS
eB:
	dl = 0
	if bh < dl {
		i = g
		j = dl
		k = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bh
	hk = m.G1
	if bh == 1 {
		goto eC
	}
	hl = 24961
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hk + hl
	oF = m.G24
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, hk+48057, b+288)
	a = m.M
	i = g
	j = dl
	k = L
	goto b
eC:
	hl = 95378
	goto eD
ex:
	oK = m.G1
	aw = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aw == 0 {
		d4 = 1
		d5 = oK + 95378
		cj = do
		goto Q
	}
	oL = m.G1
	bn = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if bn == 0 {
		d4 = 2
		d5 = oL + 24961
		cj = aw
		goto Q
	}
	hv = 0
	oM = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	oN = Fn8805(m, oM)
	a = m.M
	if !(hv <= oN) {
		jZ = bn
		j0 = aw
		j1 = g
		j2 = hv
		j3 = L
		goto as
	}
	hw = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(hw <= 1073741823) {
		bo = b + 360
		n = aw
		h = bn
		C = bm
		goto w
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hx
	hy = b + 360
	if hx == 0 {
		hB = hy
		hC = aw
		hD = bn
		hE = bm
		hF = o
		goto aX
	}
	bo = hy
	n = aw
	h = bn
	C = bm
	goto w
ei:
	hH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= hH {
		i5 = hH
		goto au
	}
	hI = 0
	aK = hI
	aL = hI
	aM = ax
	aN = 52
	goto f
eE:
	iX = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iX {
		O = ca
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = iX + 1
	qF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	O = qF
eF:
	qG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	qH = m.G21
	if qG == qH {
		goto eG
	}
	bC = 0
	Z = O
	cb = al
	cc = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bC
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = qJ
	dL = Fn8738(m, Z, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dL
	Fn8723(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i2 {
		goto aZ
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i3
	if i3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aZ:
	qK = m.G5
	dM = 62
	cd = 0
	if dL == cd {
		i = qK
		j = cd
		k = dM
		goto b
	}
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[161])))
	qN = m.G5
	dN = Fn8802(m, l2, qM, 9)
	a = m.M
	if dN == 0 {
		i = qN
		j = cd
		k = dM
		goto b
	}
	bD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bD
	qO = m.G5
	if bD == 0 {
		q = dN
		r = qO
		s = cd
		t = dM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+20)) = dN
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = dL
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = i4
	qP = m.G5
	cs = bD
	ct = i4
	cu = b + 348
	cv = qP
	goto l
y:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l2
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dI
	qB = m.G25
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	aH = Fn8738(m, qC, b+324, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aH
	qD = m.G5
	iT = 64
	if aH == dI {
		i = qD
		j = dI
		k = iT
		goto b
	}
	iU = 0
	Fn8799(m, aH, iU)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iV {
		goto a0
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iW
	if iW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	qE = m.G5
	i = qE
	j = iU
	k = iT
	goto b
z:
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[161])))
	aF = Fn8802(m, l2, qr, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aF
	qs = m.G5
	dG = 61
	dH = 0
	if aF == dH {
		dO = dH
		dP = qs
		dQ = dG
		goto R
	}
	aG = Fn8803(m, l1, b+364, b+348)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aG
	qt = m.G5
	if aG == 0 {
		q = dH
		r = qt
		s = aF
		t = dG
		goto c
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iM {
		goto a1
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iN
	if iN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a1:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[160])))
	iO = Fn8804(m, aG, qv)
	a = m.M
	qw = m.G5
	if iO < F {
		ab = F
		ac = F
		ad = F
		ae = F
		H = F
		I = F
		af = qw
		J = F
		aO = dG
		goto g
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iP {
		goto a2
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iQ
	if iQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a2:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iR
	if iO == iR {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ca != 0 {
		goto eE
	}
	iS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iS + 9633
	qx = m.G16
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_Format(m, qy, iS+55760, b+192)
	a = m.M
	qA = m.G5
	i = qA
	j = 0
	k = 62
	goto b
a3:
	qd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qe = m.G20
	if qd != qe {
		goto eH
	}
	qf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qf != 1 {
		goto eI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dF = bz & 32
	iD = int32(uint32(bz)>>2) & 7
	if iD == 1 {
		goto eJ
	}
	if iD != 2 {
		goto eK
	}
	if dF == 0 {
		goto eL
	}
	if bz&64 != 0 {
		goto eM
	}
	iE = 28
eN:
	qg = int32(*(*uint16)(unsafe.Add(a, uint32(c+iE))))
	bA = qg
A:
	if bA == 45 {
		iI = 1
		goto eO
	}
eI:
	iI = 0
eO:
	iL = iI
eP:
	if iL == 0 {
		goto y
	}
	goto z
B:
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[162])))
	aB = Fn8802(m, l2, pQ, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aB
	pR = m.G5
	dy = 59
	dz = 0
	if aB == dz {
		dO = dz
		dP = pR
		dQ = dy
		goto R
	}
	pS = m.G5
	aC = Fn8803(m, l1, b+364, b+348)
	a = m.M
	if aC == 0 {
		q = dz
		r = pS
		s = aB
		t = dy
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < im {
		goto a4
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = in
	if in != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a4:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dA
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[163])))
	io = Fn8804(m, aC, pU)
	a = m.M
	pV = m.G5
	if dA <= io {
		goto eQ
	}
	q = aC
	r = pV
	s = dA
	t = dy
	goto c
a5:
	if ik != 0 {
		goto B
	}
	pO = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[164])))
	if c != il {
		iC = il
		goto a3
	}
	goto z
a6:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[164])))
	if c == pN {
		goto z
	}
	goto y
a7:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pA = m.G20
	if pz != pA {
		goto eR
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pB != 1 {
		goto eS
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dx = bu & 32
	ib = int32(uint32(bu)>>2) & 7
	if ib == 1 {
		goto eT
	}
	if ib != 2 {
		goto eU
	}
	if dx == 0 {
		goto eV
	}
	if bu&64 != 0 {
		goto eW
	}
	ic = 28
eX:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(c+ic))))
	bv = pC
C:
	if bv == 73 {
		ih = 1
		goto eY
	}
eS:
	ih = 0
eY:
	ik = ih
	goto a5
ev:
	px = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[165])))
	if c == h9 {
		goto B
	}
	py = m.G5
	if c == py {
		goto a6
	}
	ia = h9
	goto a7
eu:
	pw = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[165])))
	if c != h8 {
		ia = h8
		goto a7
	}
	goto B
ek:
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[165])))
	o9 = m.G5
	if o8 == o9 {
		goto B
	}
	goto a6
el:
	hQ = 0
	o5 = m.Env.PyObject_RichCompare(m, c, hJ, int32(2))
	a = m.M
	hR = Fn8800(m, o5)
	a = m.M
	o6 = m.G5
	if hQ <= hR {
		hS = hR
		goto et
	}
	i = o6
	j = hQ
	k = 57
	goto b
eo:
	if dp == 0 {
		goto eZ
	}
	if bp&64 != 0 {
		goto e0
	}
	hN = 28
e1:
	hO = c + hN
e2:
	o4 = *(*int32)(unsafe.Add(a, uint32(hO)))
	bq = o4
	goto x
ep:
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(o1))))
	bq = o2
	goto x
en:
	if dp == 0 {
		goto e3
	}
	if bp&64 != 0 {
		goto e4
	}
	hM = 28
e5:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(c+hM))))
	bq = oY
	goto x
eq:
	hL = 20
	goto er
e3:
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(oZ))))
	bq = o0
	goto x
e4:
	hM = 20
	goto e5
eZ:
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hO = o3
	goto e2
e0:
	hN = 20
	goto e1
ew:
	h0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h0 {
		N = b2
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = h0 + 1
	pl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	N = pl
e6:
	pm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	pn = m.G21
	if pm == pn {
		goto e7
	}
	bs = 0
	X = N
	b3 = al
	b4 = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bs
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = pp
	du = Fn8738(m, X, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = du
	Fn8723(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h5 {
		goto a8
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h6
	if h6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a8:
	pq = m.G5
	dv = 58
	b5 = 0
	if du == b5 {
		i = pq
		j = b5
		k = dv
		goto b
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[158])))
	pt = m.G5
	dw = Fn8802(m, l2, ps, 3)
	a = m.M
	if dw == 0 {
		i = pt
		j = b5
		k = dv
		goto b
	}
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bt
	pu = m.G5
	if bt == 0 {
		q = dw
		r = pu
		s = b5
		t = dv
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = dw
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = du
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = h7
	pv = m.G5
	cs = bt
	ct = h7
	cu = b + 348
	cv = pv
	goto l
e7:
	aA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aA
	br = *(*int32)(unsafe.Add(a, uint32(N)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h1 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = h1 + 1
e8:
	h2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h2 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = h2 + 1
e9:
	ds = 2
	dt = b + 320
	h3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < h3 {
		bs = aA
		X = br
		b3 = dt
		b4 = ds
		goto ai
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = h4
	if h4 != 0 {
		bs = aA
		X = br
		b3 = dt
		b4 = ds
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	bs = aA
	X = br
	b3 = dt
	b4 = ds
	goto ai
eR:
	ii = 0
	pK = m.Env.PyObject_RichCompare(m, c, ia, int32(2))
	a = m.M
	ij = Fn8800(m, pK)
	a = m.M
	pL = m.G5
	if ii <= ij {
		ik = ij
		goto a5
	}
	i = pL
	j = ii
	k = 59
	goto b
eU:
	if dx == 0 {
		goto fa
	}
	if bu&64 != 0 {
		goto fb
	}
	ie = 28
fc:
	ig = c + ie
fd:
	pJ = *(*int32)(unsafe.Add(a, uint32(ig)))
	bv = pJ
	goto C
eV:
	pG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(pG))))
	bv = pH
	goto C
eT:
	if dx == 0 {
		goto fe
	}
	if bu&64 != 0 {
		goto ff
	}
	id = 28
fg:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(c+id))))
	bv = pD
	goto C
eW:
	ic = 20
	goto eX
fe:
	pE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(pE))))
	bv = pF
	goto C
ff:
	id = 20
	goto fg
fa:
	pI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ig = pI
	goto fd
fb:
	ie = 20
	goto fc
eQ:
	ip = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ip {
		goto a9
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iq
	if iq != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a9:
	if io == 0 {
		goto fh
	}
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ir
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if b6 != 0 {
		goto fi
	}
	is = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = is + 9633
	pW = m.G16
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, is+55760, b+208)
	a = m.M
	pZ = m.G5
	i = pZ
	j = ir
	k = 60
	goto b
fh:
	qb = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[164])))
	if c == iB {
		goto z
	}
	qc = m.G5
	if c == qc {
		goto y
	}
	iC = iB
	goto a3
fi:
	it = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < it {
		E = b6
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = it + 1
	p0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	E = p0
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = E
	p1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p2 = m.G21
	if p1 == p2 {
		goto fk
	}
	bw = 0
	Y = E
	b7 = al
	b8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bw
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = p4
	b9 = Fn8738(m, Y, b7, b8)
	a = m.M
	Fn8723(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iy {
		goto ba
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iz
	if iz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ba:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bx
	p5 = m.G5
	dD = 60
	if b9 == bx {
		i = p5
		j = bx
		k = dD
		goto b
	}
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[162])))
	dE = Fn8802(m, l2, p7, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dE
	p8 = m.G5
	if dE == 0 {
		q = b9
		r = p8
		s = bx
		t = dD
		goto c
	}
	by = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = by
	p9 = m.G5
	if by == 0 {
		q = b9
		r = p9
		s = bx
		t = dD
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = b9
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iA
	qa = m.G5
	cs = by
	ct = iA
	cu = b + 348
	cv = qa
	goto l
fk:
	aD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iu {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iu + 1
fl:
	iv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iv {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = iv + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aE
	dB = 2
	dC = b + 320
	iw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iw {
		bw = aD
		Y = aE
		b7 = dC
		b8 = dB
		goto aj
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ix
	if ix != 0 {
		bw = aD
		Y = aE
		b7 = dC
		b8 = dB
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bw = aD
	Y = aE
	b7 = dC
	b8 = dB
	goto aj
eH:
	iJ = 0
	qo = m.Env.PyObject_RichCompare(m, c, iC, int32(2))
	a = m.M
	iK = Fn8800(m, qo)
	a = m.M
	qp = m.G5
	if iJ <= iK {
		iL = iK
		goto eP
	}
	i = qp
	j = iJ
	k = 61
	goto b
eK:
	if dF == 0 {
		goto fn
	}
	if bz&64 != 0 {
		goto fo
	}
	iG = 28
fp:
	iH = c + iG
fq:
	qn = *(*int32)(unsafe.Add(a, uint32(iH)))
	bA = qn
	goto A
eL:
	qk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(qk))))
	bA = ql
	goto A
eJ:
	if dF == 0 {
		goto fr
	}
	if bz&64 != 0 {
		goto fs
	}
	iF = 28
ft:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(c+iF))))
	bA = qh
	goto A
eM:
	iE = 20
	goto eN
fr:
	qi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(qi))))
	bA = qj
	goto A
fs:
	iF = 20
	goto ft
fn:
	qm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iH = qm
	goto fq
fo:
	iG = 20
	goto fp
eG:
	aI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aI
	bB = *(*int32)(unsafe.Add(a, uint32(O)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iY {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = iY + 1
fu:
	iZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iZ {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iZ + 1
fv:
	dJ = 2
	dK = b + 320
	i0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i0 {
		bC = aI
		Z = bB
		cb = dK
		cc = dJ
		goto ah
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i1
	if i1 != 0 {
		bC = aI
		Z = bB
		cb = dK
		cc = dJ
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	bC = aI
	Z = bB
	cb = dK
	cc = dJ
	goto ah
bb:
	aK = 0
	aL = v
	aM = jW
	aN = dU
	goto f
ak:
	jV = 0
	aK = jV
	aL = d2
	aM = jV
	aN = d3
	goto f
bc:
	jS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jS {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jS + 1
fw:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = g
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[166])))
	d1 = m.Env.PyObject_VectorcallMethod(m, rj, b+320, int32(-2147483647), bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d1
	Fn8723(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bL
	if d1 == bL {
		goto bd
	}
	bM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bM
	if bM == 0 {
		goto bd
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jT {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jT + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = d1
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	ki = bM
	kj = n
	kk = h
	kl = C
	km = bK
	kn = b + 348
	ko = g
	goto ar
be:
	if js == 0 {
		goto fy
	}
	jt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jt {
		bF = n
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = jt + 1
	bF = n
al:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bF
	jv = Fn8806(m, C, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jv
	dU = 53
	if jv == 0 {
		jW = ax
		goto bb
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+356))
	jw = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < jw {
		goto bf
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = jx
	if jx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	q8 = m.G12
	if h == q8 {
		goto bg
	}
	q9 = m.G11
	if h == q9 {
		goto bg
	}
	ra = m.G5
	if h != ra {
		goto fz
	}
bg:
	rb = m.G12
	jA = base.B2i32(h == rb)
fA:
	if jA == 0 {
		goto fB
	}
	jB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jB {
		bG = h
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jB + 1
	bG = h
am:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bG
	rf = *(*int32)(unsafe.Add(a, uint32(b)+360))
	aJ = Fn8806(m, rf, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aJ
	if aJ == 0 {
		d2 = v
		d3 = dU
		goto ak
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+360))
	jD = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < jD {
		goto bh
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = jE
	if jE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bh:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jF
	dY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	jG = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jG {
		goto bi
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = jH
	if jH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	rg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	rh = m.G21
	if rg == rh {
		goto fC
	}
	ch = -2147483647
	bJ = jF
	aa = v
	ci = al
an:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aJ
	jM = Fn8738(m, aa, ci, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jM
	Fn8723(m, bJ)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jN {
		goto bj
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jO
	if jO != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bj:
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jQ {
		goto bk
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jR
	if jR != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bk:
	if jM == 0 {
		d2 = jP
		d3 = dU
		goto ak
	}
	goto bc
bz:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cf != 0 {
		goto fD
	}
	je = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = je + 8088
	qZ = m.G16
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = m.Env.PyErr_Format(m, q0, je+55760, b+240)
	a = m.M
	jq = ax
fE:
	jr = 0
	aK = jr
	aL = jr
	aM = jq
	aN = 55
	goto f
bx:
	i6 = 0
	i7 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if i6 <= i7 {
		i8 = i7
		goto by
	}
	d2 = i6
	d3 = 52
	goto ak
bA:
	jb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jb {
		v = ce
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jb + 1
	qX = *(*int32)(unsafe.Add(a, uint32(d)+40))
	v = qX
fF:
	if hG != 0 {
		qY = m.G12
		js = base.B2i32(n == qY)
		goto be
	}
	jc = 0
	jd = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if jc <= jd {
		js = jd
		goto be
	}
	aK = jc
	aL = v
	aM = 0
	aN = 53
	goto f
fD:
	jf = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jf {
		G = cf
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = jf + 1
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	G = q2
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = G
	q3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q4 = m.G21
	if q3 == q4 {
		goto fH
	}
	jk = -2147483647
	dS = 0
	jl = al
	bE = G
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dS
	jm = Fn8738(m, bE, jl, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jm
	Fn8723(m, dS)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jn {
		goto bl
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jo
	if jo != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bl:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jp
	if jm != 0 {
		goto bc
	}
	jq = jp
	goto fE
fH:
	cg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(G)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jg {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jg + 1
fJ:
	jh = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jh {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = jh + 1
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cg
	ji = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ji {
		goto bm
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jj
	if jj != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bm:
	jk = 2
	dS = dR
	jl = b + 320
	bE = cg
	goto fI
fy:
	q5 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[167])))
	ju = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ju {
		bF = dT
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = ju + 1
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[167])))
	bF = q7
	goto al
fz:
	jy = 0
	jz = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if jz < jy {
		jW = jy
		goto bb
	}
	jA = jz
	goto fA
fB:
	rc = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[167])))
	jC = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < jC {
		bG = dW
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = jC + 1
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[167])))
	bG = re
	goto am
fC:
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	jI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jI {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = jI + 1
fL:
	jJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jJ {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jJ + 1
fM:
	dZ = 2
	d0 = b + 320
	jK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jK {
		ch = dZ
		bJ = bI
		aa = bH
		ci = d0
		goto an
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jL
	if jL != 0 {
		ch = dZ
		bJ = bI
		aa = bH
		ci = d0
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ch = dZ
	bJ = bI
	aa = bH
	ci = d0
	goto an
bd:
	jU = 0
	ab = n
	ac = h
	ad = C
	ae = bK
	H = jU
	I = jU
	af = g
	J = bL
	aO = 56
	goto g
}
func Fn8991(m *base.Module, l0 int32) int32 {
	a := m.M
	var m1, e, fb, dD, m2, m3, D, fc, fd, a4, dE, m4, m5, fe, m6, ff int32
	var m7, fg, m8, m9, F, na, fh, nb, fi, dF, nc, nd, dG, fj, ne, nf int32
	var ng, nh, fk, fl, fm, fn, fo, fp, fq, x, dH, ni, nj, fr, nk, fs int32
	var nl, ft, nm, nn, W, no, fu, np, fv, nq, nr, dI, fw, fx, an, ns int32
	var fy, fz, fA, fB, A, fC, fD, fE, nt, nu, fF, fG, cY, fH, nv, fI int32
	var dJ, fJ, fK, bU, nw, nx, ny, nz, dK, fL, fM, fN, nA, nB, nC, cZ int32
	var fO, dL, fP, fQ, fR, dM, bV, bW, fS, fT, G, fU, fV, nD, dN, a5 int32
	var bX, fW, nE, nF, fX, fY, fZ, f0, f1, bY, f2, f3, f4, f5, f6, bZ int32
	var b0, f7, f8, nG, dO, f9, nH, nI, s, c, ga, nJ, nK, gb, c0, gc int32
	var nL, nM, gd, aK, ge, gf, gg, gh, gi, nN, nO, nP, nQ, nR, nS, nT int32
	var C, gj, gk, gl, nU, nV, gm, gn, c1, gp, nW, gq, dP, gr, gs, b1 int32
	var nX, nY, nZ, n0, dQ, gt, gu, gv, n1, n2, n3, c2, gw, dR, gx, gy int32
	var dS, gz, b2, b3, gA, gB, H, gC, gD, n4, dT, bv, dU, gE, n5, n6 int32
	var b4, gF, gG, n7, dV, gH, n8, n9, gI, d, b, gJ, oa, ob, oc, gK int32
	var od, gL, gM, gN, oe, gO, of, gP, og, oh, ao, dW, oi, gQ, oj, gR int32
	var dX, ok, ol, dY, gS, om, on, oo, op, gT, gU, X, gV, gW, oq, gX int32
	var or, gY, os, ot, Y, ou, gZ, ov, g0, ow, ox, g1, g2, g3, dZ, oy int32
	var g4, g5, g6, g7, b5, g8, g9, ha, hb, oz, oA, bw, hc, hd, he, hf int32
	var hg, g, f, hh, oB, oC, oD, c3, oE, hi, hj, hk, oF, oG, bx, c4 int32
	var hl, hm, hn, ho, hp, t, hq, oH, d0, oI, b6, hr, hs, oJ, oK, oL int32
	var ht, aq, oM, hu, oN, hv, oO, oP, ar, hw, hx, oQ, oR, d1, d2, hy int32
	var hz, hA, hB, b7, by, hC, hD, oS, aL, hE, hF, hG, hH, d3, hI, hJ int32
	var oT, hK, hL, oU, hM, oV, hN, oW, hO, oX, d4, oY, b8, hP, hQ, oZ int32
	var o0, o1, o2, o3, hR, as, o4, hS, o5, hT, o6, o7, at, o8, hU, hV int32
	var hW, o9, pa, d5, d6, hX, hY, hZ, h0, h1, bz, b9, h2, pb, u, h3 int32
	var h4, h5, h6, pc, pd, h7, pe, h8, pf, h9, c5, pg, ph, ia, c6, pi int32
	var pj, aM, pk, pl, d7, d8, ib, ic, id, ie, d9, ca, ig, ih, ea, ii int32
	var ij, pm, ik, pn, il, po, pp, a6, pq, pr, bA, im, in, io, ap, ip int32
	var iq, ir, eb, ps, pt, bB, is, ec, it, iu, iv, iw, ix, iy, iz, Z int32
	var pu, iA, iB, iC, iD, iE, iF, iG, iH, pv, iI, iJ, iK, pw, px, bC int32
	var iL, iM, c7, iN, iO, iP, iQ, iR, h, py, pz, aN, pA, iS, pB, iT int32
	var pC, pD, au, iU, iV, pE, pF, ed, ee, iW, iX, iY, iZ, i0, ef, cb int32
	var i1, pG, v, i2, i3, i4, i5, pH, c8, pI, pJ, i6, c9, pK, pL, aO int32
	var pM, pN, eg, eh, i7, i8, i9, ja, ei, cc, jb, jc, ej, jd, je, pO int32
	var jf, pP, jg, pQ, pR, a7, pS, pT, y, jh, ji, jj, pU, pV, jk, jl int32
	var da, jm, pW, jn, ek, jo, jp, cd, pX, pY, pZ, p0, el, jq, jr, js int32
	var p1, p2, p3, db, jt, em, ju, en, jv, jw, ce, cf, jx, jy, I, jz int32
	var jA, p4, eo, aP, cg, jB, p5, p6, jC, jD, jE, jF, jG, aa, ab, jH int32
	var jI, jJ, jK, p7, p8, aQ, p9, qa, ep, eq, jL, jM, jN, jO, ch, jP int32
	var er, jQ, bD, jR, jS, qb, qc, bE, jT, jU, jV, jW, dc, jX, jY, jZ int32
	var qd, j0, j1, qe, j2, qf, qg, qh, qi, aR, qj, j3, qk, j4, ql, qm int32
	var av, qn, j5, j6, j7, qo, qp, es, et, j8, j9, ka, kb, eu, kc, ci int32
	var kd, qq, w, ke, kf, qr, qs, kg, qt, kh, qu, ki, dd, qv, qw, kj int32
	var kk, qx, qy, aS, qz, qA, ev, ew, kl, km, kn, ko, kp, ex, cj, kq int32
	var ck, kr, ks, kt, ku, kv, kw, qB, qC, aT, qD, qE, ey, ez, kx, ky int32
	var kz, kA, eA, cl, kB, kC, kD, kE, kF, eB, qF, kG, qG, kH, qH, qI int32
	var a8, qJ, qK, B, kI, kJ, kK, kL, qL, qM, kM, kN, de, kO, qN, kP int32
	var eC, kQ, kR, cm, qO, qP, qQ, qR, eD, kS, kT, kU, qS, qT, qU, df int32
	var kV, eE, kW, kX, eF, kY, cn, co, kZ, k0, J, k1, k2, qV, eG, a9 int32
	var cp, k3, qW, qX, k4, k5, k6, k7, k8, z, E, k9, la, lb, lc, qY int32
	var qZ, bF, ld, le, lf, lg, q0, q1, aU, q2, q3, eH, eI, lh, li, lj int32
	var lk, cq, eJ, ll, lm, bG, ln, lo, q4, q5, bH, lp, lq, lr, dg, ls int32
	var lt, lu, lv, lw, q6, lx, ly, q7, q8, q9, lz, lA, lB, lC, lD, lE int32
	var eK, eL, eM, eN, lF, lG, lH, lI, ra, eO, eP, lJ, lK, lL, lM, ba int32
	var bI, bb, bc, eQ, eR, eS, lN, lO, lP, lQ, lR, lS, eT, lT, rb, dh int32
	var cr, lU, lV, lW, lX, lY, lZ, l1, l2, l3, l4, l5, l6, rc, rd, re int32
	var di, dj, dk, dl, dm, dn, do, dp, cs, eU, eV, eW, l7, l8, l9, ma int32
	var mb, mc, ct, cu, cv, cw, cx, cy, cz, cA, md, me, mf, cB, mg, mh int32
	var mi, rf, mj, mk, rg, rh, ri, bd, ml, mm, mn, eX, mo, mp, mq, rj int32
	var rk, rl, eY, aw, ax, ay, az, cC, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, cD, cE, be, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, mC, mD, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, K, L, N, O, P, Q, R, S, T, U, V int32
	var mE, mF, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, fa, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, mG, mH, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, mI, mJ int32
	var dz, dA, dB, bT, i, j, k, l, n, o, p, q, r, mK, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var mL, mM, bo, bp, bq, br, bs, bt, bu, dC, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, mV, mW, mX, mY, mZ, m0 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = nz, nC, nR, n0, n3, p0, p3, qR, qU, q9, re, ri
	m1 = m.G0
	e = m1 - 208
	m.G0 = e
	fb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fb {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fb + 1
bE:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = dD
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = l0
	D = m.Env.PyObject_VectorcallMethod(m, m3, e+196, int32(-2147483647), dD)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fc {
		goto O
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fd
	if fd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
O:
	if D != 0 {
		goto bF
	}
	a4 = 0
	i = a4
	j = dD
	k = 405
	l = a4
	n = a4
	o = a4
	p = a4
	q = a4
	r = a4
a:
	mK = m.G1
	Fn8838(m, mK+51321, k, mK+3178)
	a = m.M
	aV = i
	aW = j
	aX = l
	aY = n
	aZ = o
	a0 = p
	a1 = q
	a2 = r
	a3 = 0
f:
	if aV == 0 {
		bo = aW
		bp = aX
		bq = aY
		br = aZ
		bs = a0
		bt = a1
		bu = a2
		dC = a3
		goto t
	}
	bf = aV
	bg = aW
	bh = aX
	bi = aY
	bj = aZ
	bk = a0
	bl = a1
	bm = a2
	bn = a3
m:
	mL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mL {
		bo = bg
		bp = bh
		bq = bi
		br = bj
		bs = bk
		bt = bl
		bu = bm
		dC = bn
		goto t
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mM
	if mM != 0 {
		bo = bg
		bp = bh
		bq = bi
		br = bj
		bs = bk
		bt = bl
		bu = bm
		dC = bn
		goto t
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bo = bg
	bp = bh
	bq = bi
	br = bj
	bs = bk
	bt = bl
	bu = bm
	dC = bn
t:
	if bu == 0 {
		goto u
	}
	mN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mN {
		goto u
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mO
	if mO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
u:
	if bt == 0 {
		goto v
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mP {
		goto v
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mQ
	if mQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
v:
	if bs == 0 {
		goto w
	}
	mR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mR {
		goto w
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mS
	if mS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
w:
	if br == 0 {
		goto x
	}
	mT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mT {
		goto x
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mU
	if mU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
x:
	if bq == 0 {
		goto y
	}
	mV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mV {
		goto y
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mW
	if mW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
y:
	if bp == 0 {
		goto z
	}
	mX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mX {
		goto z
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mY
	if mY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	if bo == 0 {
		goto A
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mZ {
		goto A
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = m0
	if m0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
A:
	m.G0 = e + 208
	return dC
bF:
	dE = 0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[169])))
	fe = m.Env.PySequence_Contains(m, D, m5)
	a = m.M
	if dE <= fe {
		goto bG
	}
	dz = D
	dA = dE
	dB = 406
B:
	bT = 0
	i = dz
	j = dA
	k = dB
	l = bT
	n = bT
	o = bT
	p = bT
	q = bT
	r = bT
	goto a
bG:
	if fe != 1 {
		x = D
		goto P
	}
	m6 = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[173])))
	m7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if fg == 0 {
		goto bH
	}
	m8 = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, D, ff)
	a = m.M
	F = m8
bI:
	if F != 0 {
		goto bJ
	}
	dz = D
	dA = dE
	dB = 408
	goto B
e:
	mI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mI {
		i = aA
		j = aB
		k = aC
		l = aD
		n = aE
		o = aF
		p = aG
		q = aH
		r = aI
		goto a
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mJ
	if mJ != 0 {
		i = aA
		j = aB
		k = aC
		l = aD
		n = aE
		o = aF
		p = aG
		q = aH
		r = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	i = aA
	j = aB
	k = aC
	l = aD
	n = aE
	o = aF
	p = aG
	q = aH
	r = aI
	goto a
n:
	if cX == 0 {
		i = cO
		j = cP
		k = cQ
		l = cR
		n = cS
		o = cT
		p = cU
		q = cV
		r = cW
		goto a
	}
	aA = cO
	aB = cP
	aC = cQ
	aD = cR
	aE = cS
	aF = cT
	aG = cU
	aH = cV
	aI = cW
	aJ = cX
	goto e
c:
	mG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mG {
		cO = ac
		cP = ad
		cQ = ae
		cR = af
		cS = ag
		cT = ah
		cU = ai
		cV = aj
		cW = ak
		cX = al
		goto n
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = mH
	if mH != 0 {
		cO = ac
		cP = ad
		cQ = ae
		cR = af
		cS = ag
		cT = ah
		cU = ai
		cV = aj
		cW = ak
		cX = al
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	cO = ac
	cP = ad
	cQ = ae
	cR = af
	cS = ag
	cT = ah
	cU = ai
	cV = aj
	cW = ak
	cX = al
	goto n
h:
	fa = 0
	if bS == fa {
		cO = bJ
		cP = fa
		cQ = bK
		cR = bL
		cS = bM
		cT = bN
		cU = bO
		cV = bP
		cW = bQ
		cX = bR
		goto n
	}
	ac = bJ
	ad = fa
	ae = bK
	af = bL
	ag = bM
	ah = bN
	ai = bO
	aj = bP
	ak = bQ
	al = bR
	am = bS
	goto c
b:
	mE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mE {
		bJ = K
		bK = L
		bL = N
		bM = O
		bN = P
		bO = Q
		bP = R
		bQ = S
		bR = U
		bS = V
		goto h
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mF
	if mF != 0 {
		bJ = K
		bK = L
		bL = N
		bM = O
		bN = P
		bO = Q
		bP = R
		bQ = S
		bR = U
		bS = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	bJ = K
	bK = L
	bL = N
	bM = O
	bN = P
	bO = Q
	bP = R
	bQ = S
	bR = U
	bS = V
	goto h
Q:
	if e7 == 0 {
		bJ = eZ
		bK = e0
		bL = e1
		bM = e2
		bN = e3
		bO = e4
		bP = e5
		bQ = e6
		bR = e8
		bS = e9
		goto h
	}
	K = eZ
	L = e0
	N = e1
	O = e2
	P = e3
	Q = e4
	R = e5
	S = e6
	T = e7
	U = e8
	V = e9
	goto b
i:
	mC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mC {
		goto R
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = mD
	if mD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
R:
	eZ = cD
	e0 = cF
	e1 = cG
	e2 = cH
	e3 = cI
	e4 = cJ
	e5 = cK
	e6 = cL
	e7 = cE
	e8 = cM
	e9 = cN
	goto Q
S:
	mB = 0
	cD = mr
	cE = ms
	be = mt
	cF = mu
	cG = mv
	cH = mw
	cI = mx
	cJ = my
	cK = mz
	cL = mA
	cM = mB
	cN = mB
	goto i
o:
	mr = dq
	ms = 0
	mt = dr
	mu = ds
	mv = dt
	mw = du
	mx = dv
	my = dw
	mz = dx
	mA = dy
	goto S
d:
	cC = 0
	dq = aw
	dr = ax
	ds = ay
	dt = cC
	du = cC
	dv = cC
	dw = cC
	dx = cC
	dy = az
	goto o
P:
	dH = 0
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[170])))
	fr = m.Env.PySequence_Contains(m, x, nj)
	a = m.M
	if dH <= fr {
		goto bK
	}
	dz = x
	dA = dH
	dB = 409
	goto B
bH:
	m9 = m.Env.PyObject_GetAttr(m, D, ff)
	a = m.M
	F = m9
	goto bI
bJ:
	na = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[179])))
	nb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(nb)+64))
	if fi == 0 {
		goto bL
	}
	dF = 408
	nc = m.G1
	nd = m.Env.Py_EnterRecursiveCall(m, nc+12646)
	a = m.M
	if nd == 0 {
		goto bM
	}
	aw = D
	ax = F
	ay = dF
	az = 0
	goto d
T:
	fn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fn {
		goto U
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fo
	if fo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	fp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fp {
		goto V
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fq
	if fq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	x = fm
	goto P
bL:
	fk = 0
	fl = m.Env.PyObject_Call(m, F, fh, fk)
	a = m.M
	if fl != 0 {
		fm = fl
		goto T
	}
	aw = D
	ax = F
	ay = 408
	az = fk
	goto d
bM:
	dG = 0
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, F, fh, dG)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fj != 0 {
		fm = fj
		goto T
	}
	ne = m.Env.PyErr_Occurred(m)
	a = m.M
	if ne != 0 {
		aw = D
		ax = F
		ay = dF
		az = dG
		goto d
	}
	nf = m.G1
	ng = m.G14
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	m.Env.PyErr_SetString(m, nh, nf+45831)
	a = m.M
	aw = D
	ax = F
	ay = dF
	az = dG
	goto d
bK:
	if fr != 1 {
		goto bN
	}
	nk = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[180])))
	nl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if ft == 0 {
		goto bO
	}
	nm = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, x, fs)
	a = m.M
	W = nm
bP:
	if W != 0 {
		goto bQ
	}
	dz = x
	dA = dH
	dB = 410
	goto B
W:
	rj = m.G1
	rk = m.G14
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	m.Env.PyErr_SetString(m, rl, rj+45831)
	a = m.M
	eY = 0
	K = mm
	L = mo
	N = eY
	O = mp
	P = eX
	Q = mn
	R = eX
	S = ml
	T = mq
	U = eY
	V = eY
	goto b
X:
	mh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mh {
		goto Y
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mi
	if mi != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	rf = Fn8845(m)
	a = m.M
	if rf != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = mg
	mj = m.G1
	if a5 != 0 {
		goto bS
	}
	mk = 24961
bT:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = mj + mk
	rg = m.G24
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = m.Env.PyErr_Format(m, rh, mj+48057, e+176)
	a = m.M
bR:
	bd = 0
	eZ = x
	e0 = 410
	e1 = bd
	e2 = bd
	e3 = bd
	e4 = bd
	e5 = bd
	e6 = 0
	e7 = a5
	e8 = bd
	e9 = bd
	goto Q
C:
	ga = 0
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[172])))
	gb = m.Env.PySequence_Contains(m, s, nK)
	a = m.M
	if ga <= gb {
		goto bU
	}
	me = ga
	mf = 413
bV:
	cB = 0
	i = s
	j = me
	k = mf
	l = cB
	n = cB
	o = cB
	p = cB
	q = cB
	r = c
	goto a
D:
	s = bZ
	c = b0
	goto C
bN:
	nG = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[171])))
	f9 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < f9 {
		s = x
		c = dO
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = f9 + 1
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[171])))
	s = x
	c = nI
	goto C
bO:
	nn = m.Env.PyObject_GetAttr(m, x, fs)
	a = m.M
	W = nn
	goto bP
bQ:
	no = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[181])))
	np = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(np)+64))
	if fv == 0 {
		goto bW
	}
	nq = m.G1
	nr = m.Env.Py_EnterRecursiveCall(m, nq+12646)
	a = m.M
	if nr == 0 {
		goto bX
	}
	fA = 0
bY:
	fB = 0
	fX = 410
	fY = fB
	fZ = W
	f0 = fA
	f1 = fB
bZ:
	bY = 0
	K = x
	L = fX
	N = fY
	O = bY
	P = bY
	Q = bY
	R = bY
	S = bY
	T = fZ
	U = f0
	V = f1
	goto b
j:
	f7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f7 {
		goto D
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f8
	if f8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto D
Z:
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
	bZ = f5
	b0 = f6
	goto j
b0:
	f2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f2 {
		bZ = a5
		b0 = bX
		goto j
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f3
	if f3 != 0 {
		bZ = a5
		b0 = bX
		goto j
	}
	f4 = G
	f5 = a5
	f6 = bX
	goto Z
aa:
	fC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fC {
		goto ab
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fD
	if fD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	fE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nt = m.G31
	if fE == nt {
		goto b1
	}
	nu = m.G30
	if fE != nu {
		goto b2
	}
	fF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if fF != 2 {
		bU = fF
		goto ac
	}
	fG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fH {
		fI = fG
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fH + 1
	nv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fI = nv
b3:
	dJ = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if fJ <= 1073741823 {
		fQ = fJ
		fR = cY
		dM = dJ
		goto ad
	}
	bV = cY
	bW = dJ
ae:
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fS {
		bZ = bV
		b0 = bW
		goto j
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fT
	if fT == 0 {
		f4 = A
		f5 = bV
		f6 = bW
		goto Z
	}
	bZ = bV
	b0 = bW
	goto j
bW:
	fy = 0
	fz = m.Env.PyObject_Call(m, W, fu, fy)
	a = m.M
	if fz != 0 {
		A = fz
		goto aa
	}
	fA = fy
	goto bY
bX:
	dI = 0
	fw = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, W, fu, dI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fw != 0 {
		A = fw
		goto aa
	}
	fx = 410
	an = 0
	ns = m.Env.PyErr_Occurred(m)
	a = m.M
	if ns != 0 {
		K = x
		L = fx
		N = an
		O = dI
		P = an
		Q = an
		R = an
		S = an
		T = W
		U = an
		V = an
		goto b
	}
	ml = an
	mm = x
	mn = an
	eX = an
	mo = fx
	mp = dI
	mq = W
	goto W
b4:
	fU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fU {
		goto af
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fV
	if fV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	nD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(nD)+112))
	a5 = m.T0[dN].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if a5 != 0 {
		goto b5
	}
	mg = 0
	goto X
ag:
	aw = x
	ax = A
	ay = 410
	az = 0
	goto d
b2:
	G = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if G != 0 {
		goto b4
	}
	goto ag
ad:
	*(*int32)(unsafe.Add(a, uint32(dM))) = fQ + 1
	bV = fR
	bW = dM
	goto ae
b6:
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fO {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fO + 1
b7:
	dL = *(*int32)(unsafe.Add(a, uint32(A)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741824 <= fP {
		bV = cZ
		bW = dL
		goto ae
	}
	fQ = fP
	fR = cZ
	dM = dL
	goto ad
ac:
	if bU < 3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 2
	nw = m.G1
	nx = m.G24
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_Format(m, ny, nw+94881, e+144)
	a = m.M
	goto ag
b1:
	fK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if fK == 2 {
		goto b6
	}
	bU = fK
	goto ac
b8:
	dK = 0
	fL = 410
	if bU < dK {
		aw = x
		ax = A
		ay = fL
		az = dK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = bU
	fM = m.G1
	if bU == 1 {
		goto b9
	}
	fN = 24961
ca:
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = fM + fN
	nA = m.G24
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_Format(m, nB, fM+48057, e+160)
	a = m.M
	aw = x
	ax = A
	ay = fL
	az = dK
	goto d
b9:
	fN = 95378
	goto ca
b5:
	bX = m.T0[dN].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bX == 0 {
		mg = 1
		goto X
	}
	fW = 0
	nE = m.T0[dN].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	nF = Fn8846(m, nE, 2)
	a = m.M
	if fW <= nF {
		goto b0
	}
	fX = 410
	fY = fW
	fZ = a5
	f0 = G
	f1 = bX
	goto bZ
bU:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if gb != 1 {
		goto cb
	}
	if 1073741823 < c0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + 1
cc:
	gc = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = s
	gd = 0
	aK = m.Env.PyObject_VectorcallMethod(m, nM, e+196, int32(-2147483646), gd)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ge {
		goto ah
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gf
	if gf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	if aK != 0 {
		goto cd
	}
	me = gd
	mf = 414
	goto bV
k:
	md = 0
	ac = ct
	ad = md
	ae = cu
	af = cv
	ag = cw
	ah = cx
	ai = cy
	aj = cz
	ak = c
	al = md
	am = cA
	goto c
ai:
	ct = s
	cu = l7
	cv = 0
	cw = l8
	cx = l9
	cy = ma
	cz = mb
	cA = mc
	goto k
E:
	eW = 0
	l7 = eU
	l8 = eW
	l9 = eW
	ma = eW
	mb = eV
	mc = C
	goto ai
F:
	cs = 0
	if dj == cs {
		i = di
		j = cs
		k = dk
		l = dl
		n = dm
		o = dn
		p = do
		q = dp
		r = c
		goto a
	}
	cD = di
	cE = cs
	be = dj
	cF = dk
	cG = dl
	cH = dm
	cI = dn
	cJ = do
	cK = dp
	cL = c
	cM = cs
	cN = cs
	goto i
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = l4
	l5 = m.G1
	if lV != 0 {
		goto ce
	}
	l6 = 95378
cf:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = l5 + l6
	rc = m.G24
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = m.Env.PyErr_Format(m, rd, l5+48057, e+96)
	a = m.M
	di = lU
	dj = lW
	dk = lX
	dl = lY
	dm = lZ
	dn = l1
	do = l2
	dp = l3
	goto F
ak:
	lR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lR {
		goto al
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lS
	if lS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	eT = 0
	lT = 414
	rb = Fn8845(m)
	a = m.M
	if rb == eT {
		goto cg
	}
	dh = 0
	di = s
	dj = bv
	dk = lT
	dl = eT
	dm = dh
	dn = dh
	do = dh
	dp = dh
	goto F
l:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gJ {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = gJ + 1
ch:
	oa = m.G5
	ob = m.G11
	oc = m.G12
	gK = base.B2i32(d == oc) | (base.B2i32(d == ob) | base.B2i32(d == oa))
	if gK != 1 {
		goto ci
	}
	od = m.G12
	gN = base.B2i32(d == od)
cj:
	if gN != 0 {
		goto ck
	}
	g = 0
	f = b
cl:
	hh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hh {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hh + 1
cm:
	oB = m.G5
	oC = m.G11
	oD = m.G12
	c3 = base.B2i32(c == oD) | (base.B2i32(c == oC) | base.B2i32(c == oB))
	if c3 != 1 {
		goto cn
	}
	oE = m.G12
	hk = base.B2i32(c == oE)
co:
	if hk == 0 {
		t = f
		goto p
	}
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[170])))
	bx = m.Env.PyNumber_Add(m, oG, c)
	a = m.M
	if bx != 0 {
		goto cp
	}
	i = s
	j = 0
	k = 427
	l = f
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
G:
	d = dU
	b = bv
	goto l
cb:
	if 1073741823 < c0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + 1
cq:
	n7 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[171])))
	gH = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < gH {
		gI = dV
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = gH + 1
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[171])))
	gI = n9
cr:
	d = gI
	b = s
	goto l
cd:
	gg = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+56))
	if gh == 0 {
		goto cs
	}
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if gi != 0 {
		goto ct
	}
cs:
	nN = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = nN
	nO = m.G1
	nP = m.G10
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, nO+58379, e)
	a = m.M
	aw = s
	ax = aK
	ay = 414
	az = c
	goto d
ct:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[182])))
	C = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, aK, nT)
	a = m.M
	if C == 0 {
		aw = s
		ax = aK
		ay = 414
		az = c
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gj {
		goto am
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gk
	if gk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
am:
	gl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	nU = m.G31
	if gl == nU {
		goto cu
	}
	nV = m.G30
	if gl != nV {
		goto cv
	}
	gm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if gm != 2 {
		b1 = gm
		goto an
	}
	gn = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gp {
		gq = gn
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = gp + 1
	nW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gq = nW
cw:
	dP = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(dP)))
	if gr <= 1073741823 {
		gy = gr
		dS = dP
		gz = c1
		goto ao
	}
	b2 = dP
	b3 = c1
ap:
	gA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gA {
		d = b2
		b = b3
		goto l
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gB
	if gB != 0 {
		d = b2
		b = b3
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = b2
	b = b3
	goto l
cx:
	gC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gC {
		goto aq
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gD
	if gD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	n4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(n4)+112))
	bv = m.T0[dT].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if bv != 0 {
		goto cy
	}
	lQ = 0
	goto ak
ar:
	eU = 414
	eV = 0
	goto E
cv:
	H = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if H != 0 {
		goto cx
	}
	goto ar
ao:
	*(*int32)(unsafe.Add(a, uint32(dS))) = gy + 1
	b2 = dS
	b3 = gz
	goto ap
cz:
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gw {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gw + 1
cA:
	dR = *(*int32)(unsafe.Add(a, uint32(C)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741824 <= gx {
		b2 = dR
		b3 = c2
		goto ap
	}
	gy = gx
	dS = dR
	gz = c2
	goto ao
an:
	if b1 < 3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 2
	nX = m.G1
	nY = m.G24
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_Format(m, nZ, nX+94881, e+112)
	a = m.M
	goto ar
cu:
	gs = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if gs == 2 {
		goto cz
	}
	b1 = gs
	goto an
cB:
	dQ = 0
	gt = 414
	if b1 < dQ {
		eU = gt
		eV = dQ
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = b1
	gu = m.G1
	if b1 == 1 {
		goto cC
	}
	gv = 24961
cD:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = gu + gv
	n1 = m.G24
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.Env.PyErr_Format(m, n2, gu+48057, e+128)
	a = m.M
	eU = gt
	eV = dQ
	goto E
cC:
	gv = 95378
	goto cD
cy:
	dU = m.T0[dT].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if dU == 0 {
		lQ = 1
		goto ak
	}
	gE = 0
	n5 = m.T0[dT].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	n6 = Fn8846(m, n5, 2)
	a = m.M
	if !(gE <= n6) {
		b4 = 0
		cD = s
		cE = dU
		be = bv
		cF = 414
		cG = b4
		cH = b4
		cI = b4
		cJ = b4
		cK = gE
		cL = c
		cM = H
		cN = b4
		goto i
	}
	gF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gF {
		goto G
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gG
	if gG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto G
as:
	lP = 0
	i = s
	j = lN
	k = lO
	l = lP
	n = lP
	o = b
	p = d
	q = b
	r = c
	goto a
ci:
	gL = 0
	gM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if gL <= gM {
		gN = gM
		goto cj
	}
	lN = gL
	lO = 421
	goto as
H:
	ct = s
	cu = eR
	cv = eS
	cw = 0
	cx = b
	cy = d
	cz = b
	cA = ao
	goto k
ck:
	oe = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[173])))
	of = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if gP == 0 {
		goto cE
	}
	og = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, d, gO)
	a = m.M
	ao = og
cF:
	dW = 0
	if ao != 0 {
		goto cG
	}
	lN = dW
	lO = 422
	goto as
cE:
	oh = m.Env.PyObject_GetAttr(m, d, gO)
	a = m.M
	ao = oh
	goto cF
cG:
	oi = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[174])))
	oj = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(oj)+64))
	if gR == 0 {
		goto cH
	}
	dX = 422
	ok = m.G1
	ol = m.Env.Py_EnterRecursiveCall(m, ok+12646)
	a = m.M
	if ol == 0 {
		goto cI
	}
	l7 = dX
	l8 = 0
	l9 = b
	ma = d
	mb = b
	mc = ao
	goto ai
at:
	gV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gV {
		goto au
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gW
	if gW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	oq = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[173])))
	or = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gY == 0 {
		goto cJ
	}
	os = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, X, gX)
	a = m.M
	Y = os
cK:
	if Y != 0 {
		goto cL
	}
	i = s
	j = dW
	k = 423
	l = 0
	n = X
	o = b
	p = d
	q = b
	r = c
	goto a
cH:
	gT = 0
	gU = m.Env.PyObject_Call(m, ao, gQ, gT)
	a = m.M
	if gU != 0 {
		X = gU
		goto at
	}
	eR = 422
	eS = gT
	goto H
cI:
	dY = 0
	gS = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, ao, gQ, dY)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gS != 0 {
		X = gS
		goto at
	}
	om = m.Env.PyErr_Occurred(m)
	a = m.M
	if om != 0 {
		eR = dX
		eS = dY
		goto H
	}
	on = m.G1
	oo = m.G14
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	m.Env.PyErr_SetString(m, op, on+45831)
	a = m.M
	eR = dX
	eS = dY
	goto H
cJ:
	ot = m.Env.PyObject_GetAttr(m, X, gX)
	a = m.M
	Y = ot
	goto cK
cL:
	ou = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[175])))
	ov = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(ov)+64))
	if g0 == 0 {
		goto cM
	}
	ow = m.G1
	ox = m.Env.Py_EnterRecursiveCall(m, ow+12646)
	a = m.M
	if ox == 0 {
		goto cN
	}
	g6 = 0
cO:
	g7 = 0
	K = s
	L = 423
	N = g7
	O = X
	P = b
	Q = d
	R = b
	S = c
	T = Y
	U = g6
	V = g7
	goto b
av:
	g8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g8 {
		goto aw
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g9
	if g9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aw:
	ha = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ha {
		goto ax
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hb
	if hb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[172])))
	bw = m.Env.PyNumber_Add(m, oA, b5)
	a = m.M
	if bw != 0 {
		goto cP
	}
	i = s
	j = dW
	k = 424
	l = 0
	n = b5
	o = b
	p = d
	q = b
	r = c
	goto a
cM:
	g4 = 0
	g5 = m.Env.PyObject_Call(m, Y, gZ, g4)
	a = m.M
	if g5 != 0 {
		b5 = g5
		goto av
	}
	g6 = g4
	goto cO
cN:
	g1 = 0
	g2 = m.T0[g0].(func(*base.Module, int32, int32, int32) int32)(m, Y, gZ, g1)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g2 != 0 {
		b5 = g2
		goto av
	}
	g3 = 423
	dZ = 0
	oy = m.Env.PyErr_Occurred(m)
	a = m.M
	if oy == dZ {
		ml = c
		mm = s
		mn = d
		eX = b
		mo = g3
		mp = X
		mq = Y
		goto W
	}
	K = s
	L = g3
	N = dZ
	O = X
	P = b
	Q = d
	R = b
	S = c
	T = Y
	U = g1
	V = dZ
	goto b
cP:
	hc = Fn8967(m, b, bw, 1)
	a = m.M
	if hc == 0 {
		ct = s
		cu = 424
		cv = 0
		cw = b5
		cx = b
		cy = d
		cz = b
		cA = bw
		goto k
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hd {
		goto ay
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = he
	if he != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ay:
	hf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hf {
		goto az
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hg
	if hg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
az:
	g = b5
	f = hc
	goto cl
cn:
	hi = 0
	hj = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if hi <= hj {
		hk = hj
		goto co
	}
	i = s
	j = hi
	k = 426
	l = f
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
p:
	hq = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[176])))
	d0 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[177])))
	oI = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, oH, d0, oI)
	a = m.M
	if b6 == 0 {
		goto cQ
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hr {
		aq = b6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = hr + 1
	aq = b6
aA:
	oM = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[178])))
	oN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if hv == 0 {
		goto cR
	}
	oO = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, aq, hu)
	a = m.M
	ar = oO
cS:
	if ar != 0 {
		goto cT
	}
	dq = s
	dr = aq
	ds = 428
	dt = t
	du = g
	dv = f
	dw = d
	dx = b
	dy = c
	goto o
cp:
	c4 = Fn8967(m, f, bx, 1)
	a = m.M
	if c4 == 0 {
		hl = 0
		K = s
		L = 427
		N = f
		O = g
		P = f
		Q = d
		R = b
		S = c
		T = bx
		U = hl
		V = hl
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hm {
		goto aB
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hn
	if hn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aB:
	ho = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ho {
		t = c4
		goto p
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hp
	if hp != 0 {
		t = c4
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = c4
	goto p
aC:
	i = s
	j = 0
	k = 428
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
cQ:
	hs = m.Env.PyErr_Occurred(m)
	a = m.M
	if hs == 0 {
		goto cU
	}
	oJ = m.G15
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_GivenExceptionMatches(m, hs, oK)
	a = m.M
	if oL == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	ht = Fn8858(m, d0)
	a = m.M
	if ht == 0 {
		goto aC
	}
	aq = ht
	goto aA
cR:
	oP = m.Env.PyObject_GetAttr(m, aq, hu)
	a = m.M
	ar = oP
	goto cS
cT:
	hw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hw {
		goto aD
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hx
	if hx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	oQ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	oR = m.G21
	if oQ == oR {
		goto cV
	}
	b7 = ar
	by = 0
	hC = e + 200
	hD = -2147483646
cW:
	oS = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = oS
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = by
	aL = Fn8842(m, b7, hC, hD)
	a = m.M
	if by == 0 {
		goto I
	}
	hE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hE {
		goto I
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hF
	if hF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
I:
	hG = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hG {
		goto aE
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hH
	if hH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aE:
	d3 = 0
	if aL != 0 {
		goto cX
	}
	i = s
	j = d3
	k = 428
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
cV:
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < hy {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = hy + 1
cY:
	hz = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hz {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hz + 1
cZ:
	hA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hA {
		goto aF
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hB
	if hB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	b7 = d1
	by = d2
	hC = e + 196
	hD = 3
	goto cW
cX:
	hI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hI {
		goto aG
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hJ
	if hJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	oT = m.G5
	if aL == oT {
		goto c0
	}
	hK = 0
	hL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if hL <= 1073741823 {
		goto c1
	}
	aV = aL
	aW = hK
	aX = t
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = aL
	goto f
c0:
	if c3 == 0 {
		goto c2
	}
	oU = m.G12
	hN = base.B2i32(c == oU)
c3:
	oW = m.G5
	if hN == 0 {
		Z = oW
		goto J
	}
	hO = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[176])))
	d4 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[177])))
	oY = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, oX, d4, oY)
	a = m.M
	if b8 == 0 {
		goto c4
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hP {
		as = b8
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hP + 1
	as = b8
aH:
	o4 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[178])))
	o5 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if hT == 0 {
		goto c5
	}
	o6 = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, as, hS)
	a = m.M
	at = o6
c6:
	o8 = m.G5
	if at != 0 {
		goto c7
	}
	hU = 0
	K = o8
	L = 435
	N = t
	O = g
	P = f
	Q = d
	R = b
	S = c
	T = as
	U = hU
	V = hU
	goto b
c1:
	*(*int32)(unsafe.Add(a, uint32(aL))) = hL + 1
	aV = aL
	aW = hK
	aX = t
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = aL
	goto f
c2:
	hM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	oV = m.G5
	if 0 <= hM {
		hN = hM
		goto c3
	}
	i = oV
	j = 0
	k = 433
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
g:
	eQ = 0
	if bc == eQ {
		i = ba
		j = eQ
		k = bI
		l = bb
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	aV = ba
	aW = eQ
	aX = bb
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = bc
	goto f
aI:
	if iE == 0 {
		eO = t
		eP = Z
		goto K
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iF {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = iF + 1
c8:
	iG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iG {
		goto aJ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iH
	if iH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aJ:
	if c3 == 0 {
		goto c9
	}
	pv = m.G12
	iK = base.B2i32(c == pv)
da:
	if iK == 0 {
		h = b
		goto q
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[170])))
	bC = m.Env.PyNumber_Add(m, px, c)
	a = m.M
	if bC != 0 {
		goto db
	}
	iL = 0
	iM = 448
dc:
	i = Z
	j = iL
	k = iM
	l = b
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dd:
	iC = 0
	iD = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if iC <= iD {
		iE = iD
		goto aI
	}
	i = Z
	j = iC
	k = 444
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
de:
	iA = 0
	iB = *(*int32)(unsafe.Add(a, uint32(u)))
	if iB <= 1073741823 {
		goto df
	}
	aV = u
	aW = iA
	aX = t
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = u
	goto f
J:
	if gK == 0 {
		goto dd
	}
	pu = m.G12
	iE = base.B2i32(d == pu)
	goto aI
c4:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto aK
	}
	oZ = m.G15
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.G5
	o2 = m.Env.PyErr_GivenExceptionMatches(m, hQ, o0)
	a = m.M
	if o2 != 0 {
		goto dg
	}
	i = o1
	j = d3
	k = 435
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
aK:
	o3 = m.G5
	hR = Fn8858(m, d4)
	a = m.M
	if hR != 0 {
		as = hR
		goto aH
	}
	i = o3
	j = d3
	k = 435
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
c5:
	o7 = m.Env.PyObject_GetAttr(m, as, hS)
	a = m.M
	at = o7
	goto c6
c7:
	hV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hV {
		goto aL
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hW
	if hW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	o9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	pa = m.G21
	if o9 == pa {
		goto dh
	}
	h1 = e + 200
	bz = 0
	b9 = at
	h2 = -2147483646
di:
	pb = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = pb
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bz
	u = Fn8842(m, b9, h1, h2)
	a = m.M
	if bz == 0 {
		goto L
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h3 {
		goto L
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h4
	if h4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
L:
	h5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h5 {
		goto aM
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = h6
	if h6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aM:
	pc = m.G5
	if u != 0 {
		goto dj
	}
	i = pc
	j = 0
	k = 435
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dh:
	d5 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < hX {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = hX + 1
dk:
	hY = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < hY {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = hY + 1
dl:
	hZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hZ {
		goto aN
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h0
	if h0 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	h1 = e + 196
	bz = d6
	b9 = d5
	h2 = 3
	goto di
dj:
	pd = m.G5
	h7 = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741823 < h7 {
		goto aO
	}
	pe = m.G5
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = h8
	if h8 != 0 {
		goto aO
	}
	pf = m.G5
	m.Env.X_Py_Dealloc(m, pf)
	a = m.M
aO:
	h9 = m.G5
	if u == h9 {
		Z = h9
		goto J
	}
	c5 = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[170])))
	ia = m.Env.PySequence_Contains(m, u, ph)
	a = m.M
	if !(c5 <= ia) {
		i = u
		j = c5
		k = 438
		l = t
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	if ia != 0 {
		goto dm
	}
	c6 = 439
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[183])))
	aM = Fn8841(m, pj)
	a = m.M
	if aM == 0 {
		i = u
		j = c5
		k = c6
		l = t
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	pk = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	pl = m.G21
	if pk == pl {
		goto dn
	}
	d9 = 0
	ca = aM
	ig = e + 200
	ih = -2147483646
do:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = d9
	ea = Fn8842(m, ca, ig, ih)
	a = m.M
	Fn8822(m, d9)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ii {
		ba = u
		bI = c6
		bb = t
		bc = ea
		goto g
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ij
	if ij != 0 {
		ba = u
		bI = c6
		bb = t
		bc = ea
		goto g
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	ba = u
	bI = c6
	bb = t
	bc = ea
	goto g
dm:
	pm = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[180])))
	pn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	il = *(*int32)(unsafe.Add(a, uint32(pn)+72))
	if il == 0 {
		goto dp
	}
	po = m.T0[il].(func(*base.Module, int32, int32) int32)(m, u, ik)
	a = m.M
	a6 = po
dq:
	if a6 != 0 {
		goto dr
	}
	i = u
	j = c5
	k = 440
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dn:
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < ib {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = ib + 1
ds:
	ic = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ic {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = ic + 1
dt:
	id = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < id {
		goto aP
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ie
	if ie != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aP:
	d9 = d8
	ca = d7
	ig = e + 196
	ih = 3
	goto do
dp:
	pp = m.Env.PyObject_GetAttr(m, u, ik)
	a = m.M
	a6 = pp
	goto dq
dr:
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[181])))
	bA = Fn8847(m, a6, pr)
	a = m.M
	if bA == 0 {
		dq = u
		dr = a6
		ds = 440
		dt = t
		du = g
		dv = f
		dw = d
		dx = b
		dy = c
		goto o
	}
	im = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < im {
		goto aQ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = in
	if in != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aQ:
	io = 0
	ap = Fn8966(m, bA, 1, io)
	a = m.M
	if ap == 0 {
		K = u
		L = 440
		N = t
		O = g
		P = f
		Q = d
		R = b
		S = c
		T = bA
		U = io
		V = 0
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ip {
		goto aR
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iq
	if iq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aR:
	ir = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ir {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ir + 1
du:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = eb
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ap
	bB = m.Env.PyObject_VectorcallMethod(m, pt, e+196, int32(-2147483647), eb)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < is {
		goto M
	}
	ec = is + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ec
	if ec != 0 {
		iu = ec
		goto dv
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < it {
		goto M
	}
	iu = it
dv:
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iv
	if iv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	if bB == 0 {
		i = u
		j = eb
		k = 440
		l = t
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	iw = 0
	ix = Fn8956(m, bB, c)
	a = m.M
	if !(iw <= ix) {
		ac = u
		ad = iw
		ae = 440
		af = t
		ag = g
		ah = f
		ai = d
		aj = b
		ak = c
		al = 0
		am = bB
		goto c
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iy {
		goto aS
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iz
	if iz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aS:
	if ix != 0 {
		goto de
	}
	Z = u
	goto J
df:
	*(*int32)(unsafe.Add(a, uint32(u))) = iB + 1
	aV = u
	aW = iA
	aX = t
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = u
	goto f
aT:
	lM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lM {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lM + 1
dw:
	aV = lL
	aW = lJ
	aX = lK
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = l0
	goto f
K:
	lJ = 0
	lK = eO
	lL = eP
	goto aT
q:
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[177])))
	aN = Fn8841(m, pz)
	a = m.M
	if aN == 0 {
		goto aU
	}
	pA = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[178])))
	pB = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(pB)+72))
	if iT == 0 {
		goto dx
	}
	pC = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, aN, iS)
	a = m.M
	au = pC
dy:
	if au != 0 {
		goto dz
	}
	aA = Z
	aB = 0
	aC = 449
	aD = h
	aE = g
	aF = f
	aG = d
	aH = b
	aI = c
	aJ = aN
	goto e
db:
	c7 = Fn8967(m, b, bC, 1)
	a = m.M
	if c7 != 0 {
		goto dA
	}
	iN = 0
	ac = Z
	ad = iN
	ae = 448
	af = b
	ag = g
	ah = f
	ai = d
	aj = b
	ak = c
	al = iN
	am = bC
	goto c
c9:
	iI = 0
	iJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if iI <= iJ {
		iK = iJ
		goto da
	}
	iL = iI
	iM = 447
	goto dc
dA:
	iO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iO {
		goto aV
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iP
	if iP != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aV:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iQ {
		h = c7
		goto q
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iR
	if iR != 0 {
		h = c7
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = c7
	goto q
aU:
	i = Z
	j = 0
	k = 449
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dx:
	pD = m.Env.PyObject_GetAttr(m, aN, iS)
	a = m.M
	au = pD
	goto dy
dz:
	iU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iU {
		goto aW
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iV
	if iV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aW:
	pE = *(*int32)(unsafe.Add(a, uint32(au)+4))
	pF = m.G21
	if pE == pF {
		goto dB
	}
	i0 = e + 200
	ef = 0
	cb = au
	i1 = -2147483646
dC:
	pG = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = pG
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ef
	v = Fn8842(m, cb, i0, i1)
	a = m.M
	Fn8822(m, ef)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < i2 {
		goto aX
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = i3
	if i3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aX:
	if v == 0 {
		goto aU
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i4 {
		goto aY
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i5
	if i5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aY:
	pH = m.G5
	if v == pH {
		goto dD
	}
	c8 = 0
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[170])))
	i6 = m.Env.PySequence_Contains(m, v, pJ)
	a = m.M
	if c8 <= i6 {
		goto dE
	}
	i = v
	j = c8
	k = 452
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dB:
	ed = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < iW {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = iW + 1
dF:
	iX = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < iX {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = iX + 1
dG:
	iY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iY {
		goto aZ
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iZ
	if iZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aZ:
	i0 = e + 196
	ef = ee
	cb = ed
	i1 = 3
	goto dC
a0:
	lG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lG {
		goto a1
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lH
	if lH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a1:
	lI = 454
	ra = Fn8845(m)
	a = m.M
	if ra == 0 {
		goto dH
	}
	di = v
	dj = aP
	dk = lI
	dl = h
	dm = g
	dn = f
	do = d
	dp = b
	goto F
a2:
	i = ab
	j = 0
	k = 455
	l = h
	n = g
	o = f
	p = d
	q = b
	r = aa
	goto a
N:
	bf = eN
	bg = eL
	bh = h
	bi = g
	bj = f
	bk = d
	bl = b
	bm = eK
	bn = eM
	goto m
a3:
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
	eK = lA
	eL = lB
	eM = lD
	eN = lE
	goto N
dD:
	if c3 == 0 {
		goto dI
	}
	qd = m.G12
	j2 = base.B2i32(c == qd)
dJ:
	qf = m.G5
	if j2 == 0 {
		eO = h
		eP = qf
		goto K
	}
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[177])))
	qi = m.G5
	aR = Fn8841(m, qh)
	a = m.M
	if aR == 0 {
		lz = qi
		goto a4
	}
	qj = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[178])))
	qk = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(qk)+72))
	if j4 == 0 {
		goto dK
	}
	ql = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, aR, j3)
	a = m.M
	av = ql
dL:
	qn = m.G5
	if av != 0 {
		goto dM
	}
	j5 = 0
	K = qn
	L = 459
	N = h
	O = g
	P = f
	Q = d
	R = b
	S = c
	T = aR
	U = j5
	V = j5
	goto b
dE:
	if i6 != 0 {
		goto dN
	}
	c9 = 453
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[184])))
	aO = Fn8841(m, pL)
	a = m.M
	if aO == 0 {
		i = v
		j = c8
		k = c9
		l = h
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	pM = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	pN = m.G21
	if pM == pN {
		goto dO
	}
	ei = 0
	cc = aO
	jb = e + 200
	jc = -2147483646
dP:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ei
	ej = Fn8842(m, cc, jb, jc)
	a = m.M
	Fn8822(m, ei)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jd {
		ba = v
		bI = c9
		bb = h
		bc = ej
		goto g
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = je
	if je != 0 {
		ba = v
		bI = c9
		bb = h
		bc = ej
		goto g
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	ba = v
	bI = c9
	bb = h
	bc = ej
	goto g
dN:
	pO = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[180])))
	pP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(pP)+72))
	if jg == 0 {
		goto dQ
	}
	pQ = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, v, jf)
	a = m.M
	a7 = pQ
dR:
	if a7 != 0 {
		goto dS
	}
	i = v
	j = c8
	k = 454
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dO:
	eg = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < i7 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = i7 + 1
dT:
	i8 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < i8 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = i8 + 1
dU:
	i9 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < i9 {
		goto a5
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ja
	if ja != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a5:
	ei = eh
	cc = eg
	jb = e + 196
	jc = 3
	goto dP
dQ:
	pR = m.Env.PyObject_GetAttr(m, v, jf)
	a = m.M
	a7 = pR
	goto dR
dS:
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[181])))
	y = Fn8847(m, a7, pT)
	a = m.M
	if y == 0 {
		dq = v
		dr = a7
		ds = 454
		dt = h
		du = g
		dv = f
		dw = d
		dx = b
		dy = c
		goto o
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jh {
		goto a6
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ji
	if ji != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a6:
	jj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	pU = m.G31
	if jj == pU {
		goto dV
	}
	pV = m.G30
	if jj != pV {
		goto dW
	}
	jk = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if jk != 2 {
		cd = jk
		goto a7
	}
	jl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	da = *(*int32)(unsafe.Add(a, uint32(jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < jm {
		jn = jl
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = jm + 1
	pW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jn = pW
dX:
	ek = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(ek)))
	if jo <= 1073741823 {
		en = ek
		jv = jo
		jw = da
		goto a8
	}
	ce = ek
	cf = da
a9:
	jx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jx {
		aa = ce
		ab = cf
		goto r
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jy
	if jy == 0 {
		jE = ce
		jF = y
		jG = cf
		goto ba
	}
	aa = ce
	ab = cf
r:
	jH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jH {
		goto bb
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jI
	if jI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bb:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jJ {
		goto bc
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jK
	if jK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bc:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[184])))
	aQ = Fn8841(m, p8)
	a = m.M
	if aQ == 0 {
		goto a2
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	qa = m.G21
	if p9 == qa {
		goto dY
	}
	ch = aQ
	jP = e + 200
	er = 0
	jQ = -2147483646
dZ:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = er
	bD = Fn8842(m, ch, jP, jQ)
	a = m.M
	Fn8822(m, er)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jR {
		goto bd
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jS
	if jS != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bd:
	if bD == 0 {
		goto a2
	}
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[170])))
	bE = m.Env.PyNumber_Add(m, bD, qc)
	a = m.M
	if bE != 0 {
		goto d0
	}
	jT = 0
	ac = ab
	ad = jT
	ae = 455
	af = h
	ag = g
	ah = f
	ai = d
	aj = b
	ak = aa
	al = jT
	am = bD
	goto c
ba:
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
	aa = jE
	ab = jG
	goto r
dW:
	I = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if I != 0 {
		goto d1
	}
	ct = v
	cu = 454
	cv = h
	cw = g
	cx = f
	cy = d
	cz = b
	cA = y
	goto k
a8:
	*(*int32)(unsafe.Add(a, uint32(en))) = jv + 1
	ce = en
	cf = jw
	goto a9
d2:
	db = *(*int32)(unsafe.Add(a, uint32(y)+16))
	jt = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < jt {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = jt + 1
d3:
	em = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ju = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741824 <= ju {
		ce = em
		cf = db
		goto a9
	}
	en = em
	jv = ju
	jw = db
	goto a8
a7:
	if cd < 3 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 2
	pX = m.G1
	pY = m.G24
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	p0 = m.Env.PyErr_Format(m, pZ, pX+94881, e+64)
	a = m.M
	ct = v
	cu = 454
	cv = h
	cw = g
	cx = f
	cy = d
	cz = b
	cA = y
	goto k
dV:
	jp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if jp == 2 {
		goto d2
	}
	cd = jp
	goto a7
d4:
	el = 0
	jq = 454
	if !(el <= cd) {
		ac = v
		ad = el
		ae = jq
		af = h
		ag = g
		ah = f
		ai = d
		aj = b
		ak = c
		al = 0
		am = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cd
	jr = m.G1
	if cd == 1 {
		goto d5
	}
	js = 24961
d6:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = jr + js
	p1 = m.G24
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = m.Env.PyErr_Format(m, p2, jr+48057, e+80)
	a = m.M
	ac = v
	ad = el
	ae = jq
	af = h
	ag = g
	ah = f
	ai = d
	aj = b
	ak = c
	al = 0
	am = y
	goto c
d5:
	js = 95378
	goto d6
d1:
	jz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jz {
		goto be
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jA
	if jA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
be:
	p4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(p4)+112))
	aP = m.T0[eo].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if aP == 0 {
		lF = 0
		goto a0
	}
	cg = m.T0[eo].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if cg == 0 {
		lF = 1
		goto a0
	}
	jB = 0
	p5 = m.T0[eo].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	p6 = Fn8846(m, p5, 2)
	a = m.M
	if !(jB <= p6) {
		cD = v
		cE = cg
		be = aP
		cF = 454
		cG = h
		cH = g
		cI = f
		cJ = d
		cK = b
		cL = c
		cM = I
		cN = jB
		goto i
	}
	jC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jC {
		aa = cg
		ab = aP
		goto r
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jD
	if jD != 0 {
		aa = cg
		ab = aP
		goto r
	}
	jE = cg
	jF = I
	jG = aP
	goto ba
dY:
	ep = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jL {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jL + 1
d7:
	jM = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jM {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = jM + 1
d8:
	jN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jN {
		goto bf
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jO
	if jO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bf:
	ch = ep
	jP = e + 196
	er = eq
	jQ = 3
	goto dZ
d0:
	jU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jU {
		goto bg
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jV
	if jV != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bg:
	jW = 0
	dc = Fn8967(m, bE, aa, jW)
	a = m.M
	if dc == 0 {
		mr = ab
		ms = jW
		mt = bE
		mu = 455
		mv = h
		mw = g
		mx = f
		my = d
		mz = b
		mA = aa
		goto S
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jX {
		eK = aa
		eL = 0
		eM = dc
		eN = ab
		goto N
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jY
	jZ = 0
	if jY != 0 {
		eK = aa
		eL = jZ
		eM = dc
		eN = ab
		goto N
	}
	lA = aa
	lB = jZ
	lC = bE
	lD = dc
	lE = ab
	goto a3
dI:
	j0 = 0
	j1 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	qe = m.G5
	if j0 <= j1 {
		j2 = j1
		goto dJ
	}
	i = qe
	j = j0
	k = 457
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
a4:
	i = lz
	j = 0
	k = 459
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dK:
	qm = m.Env.PyObject_GetAttr(m, aR, j3)
	a = m.M
	av = qm
	goto dL
dM:
	j6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < j6 {
		goto bh
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = j7
	if j7 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bh:
	qo = *(*int32)(unsafe.Add(a, uint32(av)+4))
	qp = m.G21
	if qo == qp {
		goto d9
	}
	eu = 0
	kc = e + 200
	ci = av
	kd = -2147483646
ea:
	qq = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = qq
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = eu
	w = Fn8842(m, ci, kc, kd)
	a = m.M
	Fn8822(m, eu)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ke {
		goto bi
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kf
	if kf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bi:
	qr = m.G5
	if w == 0 {
		lz = qr
		goto a4
	}
	qs = m.G5
	kg = *(*int32)(unsafe.Add(a, uint32(qs)))
	if 1073741823 < kg {
		goto bj
	}
	qt = m.G5
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(qt))) = kh
	if kh != 0 {
		goto bj
	}
	qu = m.G5
	m.Env.X_Py_Dealloc(m, qu)
	a = m.M
bj:
	ki = m.G5
	if w == ki {
		eO = h
		eP = ki
		goto K
	}
	dd = 0
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[170])))
	kj = m.Env.PySequence_Contains(m, w, qw)
	a = m.M
	if dd <= kj {
		goto eb
	}
	i = w
	j = dd
	k = 462
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
d9:
	es = *(*int32)(unsafe.Add(a, uint32(av)+8))
	et = *(*int32)(unsafe.Add(a, uint32(av)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j8 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = j8 + 1
ec:
	j9 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < j9 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = j9 + 1
ed:
	ka = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ka {
		goto bk
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kb
	if kb != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bk:
	eu = et
	kc = e + 196
	ci = es
	kd = 3
	goto ea
eb:
	if kj != 0 {
		goto ee
	}
	kk = 463
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[184])))
	aS = Fn8841(m, qy)
	a = m.M
	if aS != 0 {
		goto ef
	}
	i = w
	j = dd
	k = kk
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
ee:
	qF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[180])))
	qG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(qG)+72))
	if kH == 0 {
		goto eg
	}
	qH = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, w, kG)
	a = m.M
	a8 = qH
eh:
	if a8 != 0 {
		goto ei
	}
	i = w
	j = dd
	k = 465
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
ef:
	qz = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	qA = m.G21
	if qz == qA {
		goto ej
	}
	kp = e + 200
	ex = 0
	cj = aS
	kq = -2147483646
ek:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ex
	ck = Fn8842(m, cj, kp, kq)
	a = m.M
	Fn8822(m, ex)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kr {
		goto bl
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ks
	if ks != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bl:
	kt = 0
	if ck != 0 {
		goto el
	}
	i = w
	j = kt
	k = kk
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
ej:
	ev = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kl {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = kl + 1
em:
	km = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < km {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = km + 1
en:
	kn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kn {
		goto bm
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ko
	if ko != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bm:
	kp = e + 196
	ex = ew
	cj = ev
	kq = 3
	goto ek
el:
	ku = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ku {
		goto bn
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kv
	if kv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bn:
	kw = 464
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[183])))
	aT = Fn8841(m, qC)
	a = m.M
	if aT == 0 {
		i = ck
		j = kt
		k = kw
		l = h
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	qE = m.G21
	if qD == qE {
		goto eo
	}
	eA = 0
	cl = aT
	kB = e + 200
	kC = -2147483646
ep:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ck
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = eA
	kD = Fn8842(m, cl, kB, kC)
	a = m.M
	Fn8822(m, eA)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kE {
		goto bo
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kF
	if kF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bo:
	eB = 0
	if kD == eB {
		i = ck
		j = eB
		k = kw
		l = h
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	bf = ck
	bg = eB
	bh = h
	bi = g
	bj = f
	bk = d
	bl = b
	bm = c
	bn = kD
	goto m
eo:
	ey = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kx {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = kx + 1
eq:
	ky = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ky {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ky + 1
er:
	kz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kz {
		goto bp
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kA
	if kA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bp:
	eA = ez
	cl = ey
	kB = e + 196
	kC = 3
	goto ep
eg:
	qI = m.Env.PyObject_GetAttr(m, w, kG)
	a = m.M
	a8 = qI
	goto eh
ei:
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[181])))
	B = Fn8847(m, a8, qK)
	a = m.M
	if B == 0 {
		kI = 0
		ac = w
		ad = kI
		ae = 465
		af = h
		ag = g
		ah = f
		ai = d
		aj = b
		ak = c
		al = kI
		am = a8
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kJ {
		goto bq
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kK
	if kK != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bq:
	kL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qL = m.G31
	if kL == qL {
		goto es
	}
	qM = m.G30
	if kL != qM {
		goto et
	}
	kM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if kM != 2 {
		cm = kM
		goto br
	}
	kN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	de = *(*int32)(unsafe.Add(a, uint32(kN)))
	kO = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kO {
		kP = kN
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = kO + 1
	qN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	kP = qN
eu:
	eC = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(eC)))
	if kQ <= 1073741823 {
		kX = kQ
		eF = eC
		kY = de
		goto bs
	}
	cn = eC
	co = de
bt:
	kZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kZ {
		z = cn
		E = co
		goto s
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = k0
	if k0 == 0 {
		k6 = cn
		k7 = B
		k8 = co
		goto bu
	}
	z = cn
	E = co
s:
	k9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < k9 {
		goto bv
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = la
	if la != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bv:
	lb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lb {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = lb + 1
ev:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = lc
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = z
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[168])))
	bF = m.Env.PyObject_VectorcallMethod(m, qZ, e+196, int32(-2147483647), lc)
	a = m.M
	Fn8822(m, z)
	a = m.M
	if bF != 0 {
		goto ew
	}
	i = E
	j = z
	k = 466
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
bw:
	lv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lv {
		goto bx
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lw
	if lw != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bx:
	q6 = Fn8845(m)
	a = m.M
	if q6 != 0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lu
	lx = m.G1
	if a9 != 0 {
		goto ey
	}
	ly = 24961
ez:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lx + ly
	q7 = m.G24
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q9 = m.Env.PyErr_Format(m, q8, lx+48057, e+48)
	a = m.M
ex:
	bJ = w
	bK = 465
	bL = h
	bM = g
	bN = f
	bO = d
	bP = b
	bQ = c
	bR = 0
	bS = a9
	goto h
bu:
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
	z = k6
	E = k8
	goto s
eA:
	k1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < k1 {
		goto by
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = k2
	if k2 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
by:
	qV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(qV)+112))
	a9 = m.T0[eG].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if a9 != 0 {
		goto eB
	}
	lu = 0
	goto bw
bz:
	aA = w
	aB = 0
	aC = 465
	aD = h
	aE = g
	aF = f
	aG = d
	aH = b
	aI = c
	aJ = B
	goto e
et:
	J = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if J != 0 {
		goto eA
	}
	goto bz
bs:
	*(*int32)(unsafe.Add(a, uint32(eF))) = kX + 1
	cn = eF
	co = kY
	goto bt
eC:
	df = *(*int32)(unsafe.Add(a, uint32(B)+16))
	kV = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kV {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = kV + 1
eD:
	eE = *(*int32)(unsafe.Add(a, uint32(B)+20))
	kW = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741824 <= kW {
		cn = eE
		co = df
		goto bt
	}
	kX = kW
	eF = eE
	kY = df
	goto bs
br:
	if cm < 3 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 2
	qO = m.G1
	qP = m.G24
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = m.Env.PyErr_Format(m, qQ, qO+94881, e+16)
	a = m.M
	goto bz
es:
	kR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if kR == 2 {
		goto eC
	}
	cm = kR
	goto br
eE:
	eD = 0
	kS = 465
	if !(eD <= cm) {
		aA = w
		aB = eD
		aC = kS
		aD = h
		aE = g
		aF = f
		aG = d
		aH = b
		aI = c
		aJ = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cm
	kT = m.G1
	if cm == 1 {
		goto eF
	}
	kU = 24961
eG:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = kT + kU
	qS = m.G24
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, kT+48057, e+32)
	a = m.M
	aA = w
	aB = eD
	aC = kS
	aD = h
	aE = g
	aF = f
	aG = d
	aH = b
	aI = c
	aJ = B
	goto e
eF:
	kU = 95378
	goto eG
eB:
	cp = m.T0[eG].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if cp == 0 {
		lu = 1
		goto bw
	}
	k3 = 0
	qW = m.T0[eG].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	qX = Fn8846(m, qW, 2)
	a = m.M
	if !(k3 <= qX) {
		cD = w
		cE = J
		be = cp
		cF = 465
		cG = h
		cH = g
		cI = f
		cJ = d
		cK = b
		cL = c
		cM = k3
		cN = a9
		goto i
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < k4 {
		z = cp
		E = a9
		goto s
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = k5
	if k5 != 0 {
		z = cp
		E = a9
		goto s
	}
	k6 = cp
	k7 = J
	k8 = a9
	goto bu
ew:
	ld = Fn8956(m, bF, c)
	a = m.M
	if !(0 <= ld) {
		aA = E
		aB = z
		aC = 466
		aD = h
		aE = g
		aF = f
		aG = d
		aH = b
		aI = c
		aJ = bF
		goto e
	}
	le = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < le {
		goto bA
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = lf
	if lf != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bA:
	if ld == 0 {
		lJ = z
		lK = h
		lL = E
		goto aT
	}
	lg = 467
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[184])))
	aU = Fn8841(m, q1)
	a = m.M
	if aU == 0 {
		i = E
		j = z
		k = lg
		l = h
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	q3 = m.G21
	if q2 == q3 {
		goto eH
	}
	cq = aU
	eJ = 0
	ll = e + 200
	lm = -2147483646
eI:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = eJ
	bG = Fn8842(m, cq, ll, lm)
	a = m.M
	Fn8822(m, eJ)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ln {
		goto bB
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lo
	if lo != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bB:
	if bG != 0 {
		goto eJ
	}
	i = E
	j = z
	k = lg
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
eH:
	eH = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	lh = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < lh {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = lh + 1
eK:
	li = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < li {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = li + 1
eL:
	lj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lj {
		goto bC
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lk
	if lk != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bC:
	cq = eH
	eJ = eI
	ll = e + 196
	lm = 3
	goto eI
eJ:
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[170])))
	bH = m.Env.PyNumber_Add(m, bG, q5)
	a = m.M
	if bH == 0 {
		aA = E
		aB = z
		aC = 467
		aD = h
		aE = g
		aF = f
		aG = d
		aH = b
		aI = c
		aJ = bG
		goto e
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lp {
		goto bD
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = lq
	if lq != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bD:
	lr = 0
	dg = Fn8967(m, bH, z, lr)
	a = m.M
	if dg == 0 {
		ac = E
		ad = z
		ae = 467
		af = h
		ag = g
		ah = f
		ai = d
		aj = b
		ak = c
		al = lr
		am = bH
		goto c
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bH)))
	if !(ls <= 1073741823) {
		bf = E
		bg = z
		bh = h
		bi = g
		bj = f
		bk = d
		bl = b
		bm = c
		bn = dg
		goto m
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = lt
	if lt == 0 {
		lA = c
		lB = z
		lC = bH
		lD = dg
		lE = E
		goto a3
	}
	bf = E
	bg = z
	bh = h
	bi = g
	bj = f
	bk = d
	bl = b
	bm = c
	bn = dg
	goto m
ey:
	ly = 95378
	goto ez
dH:
	lU = v
	lV = base.B2i32(aP == 0)
	lW = aP
	lX = lI
	lY = h
	lZ = g
	l1 = f
	l2 = d
	l3 = b
	l4 = lF
	goto aj
cg:
	cr = 0
	lU = s
	lV = base.B2i32(bv == cr)
	lW = bv
	lX = lT
	lY = eT
	lZ = cr
	l1 = cr
	l2 = cr
	l3 = cr
	l4 = lQ
	goto aj
ce:
	l6 = 24961
	goto cf
bS:
	mk = 95378
	goto bT
}
func Fn9804(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, d, e, g, h, i, j, k int32
	f = m.G9
	b = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		g = m.G9
		h = m.T0[e].(func(*base.Module, int32, int32) int32)(m, g, l0)
		a = m.M
		return h
	}
a:
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		j = Fn9815(m, l0)
		a = m.M
		return j
	}
b:
	k = Fn9816(m, l0)
	a = m.M
	return k
}
