//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p39"
	"unsafe"
)

func Fn643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, iv, b, cO, bO, bP, cP, bQ, cQ, bR, cR, bS, iw, ix, cS, iy int32
	var cT, iz, cU, bg, iA, bT, iB, bh, cV, bU, bV, cW, bW, cX, iC, cY int32
	var iD, cZ, aO, iE, c0, c1, iF, iG, iH, u, aj, c2, e, c3, c4, iI int32
	var bX, iJ, aP, c5, c6, iK, iL, iM, c7, Q, iN, iO, bY, bZ, c8, c9 int32
	var da, db, aQ, dc, ax, dd, c, de, df, dg, dh, di, dj, iP, iQ, dk int32
	var dl, iR, dm, iS, b0, iT, aR, dn, do, iU, iV, iW, iX, iY, dp, R int32
	var iZ, i0, b1, b2, dq, dr, ds, dt, du, aS, ay, dv, dw, dx, dy, dz int32
	var dA, dB, i1, i2, dC, i3, dD, i4, i, i5, dE, i6, dF, i7, i8, V int32
	var i9, dG, ja, dH, jb, jc, ak, dI, dJ, dK, h, bi, dL, dM, dN, dO int32
	var jd, dP, je, dQ, jf, jg, v, dR, jh, ji, jj, jk, dS, dT, dU, dV int32
	var dW, jl, dX, jm, dY, jn, jo, w, aT, jp, jq, jr, js, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, jt, ju, d7, g, d8, d9, ea, eb, b3, jv, jw int32
	var jx, jy, ec, ed, ee, ef, eg, eh, bj, jz, jA, O, ei, ej, jB, jC int32
	var jD, jE, ek, el, em, en, eo, jF, jG, jH, jI, ep, eq, er, bk, jJ int32
	var jK, P, es, et, jL, jM, jN, jO, eu, ev, ew, ex, ey, jP, jQ, jR int32
	var jS, ez, eA, eB, eC, jT, jU, aU, eD, jV, jW, eE, eF, eG, eH, eI int32
	var b4, eJ, jX, jY, az, eK, eL, eM, eN, eO, eP, eQ, eR, eS, jZ, j0 int32
	var aV, eT, eU, j1, j2, eV, eW, eX, eY, eZ, b5, e0, j3, j4, aA, e1 int32
	var e2, e3, e4, f, j5, e5, j6, e6, j7, j8, W, j9, e7, ka, e8, kb int32
	var kc, al, e9, fa, fb, fc, fd, fe, b6, ff, d, fg, fh, fi, fj, fk int32
	var kd, ke, kf, kg, fl, fm, fn, kh, ki, kj, kk, fo, fp, fq, fr, kl int32
	var b7, km, aW, fs, ft, kn, ko, kp, fu, S, kq, kr, b8, b9, fv, fw int32
	var fx, fy, aX, fz, aB, fA, ks, kt, x, fB, fC, fD, fE, fF, ku, kv int32
	var fG, aY, fH, fI, fJ, fK, fL, fM, kw, fN, kx, fO, ky, kz, j, am int32
	var kA, fP, kB, kC, kD, kE, aZ, ca, fQ, fR, kF, fS, kG, kH, kI, kJ int32
	var kK, fT, kL, fU, kM, a0, fV, kN, fW, bl, fX, fY, kO, kP, T, kQ int32
	var fZ, kR, f0, kS, kT, aC, kU, kV, cb, cc, f1, f2, f3, f4, a1, f5 int32
	var cd, f6, y, f7, f8, f9, ga, gb, kW, kX, gc, a2, gd, ge, gf, gg int32
	var gh, gi, kY, gj, kZ, gk, k0, k1, k, k2, gl, k3, k4, k5, k6, a3 int32
	var ce, gm, gn, k7, gp, k8, k9, la, lb, lc, gq, ld, gr, le, a4, gs int32
	var lf, gt, bm, gu, gv, cf, lg, lh, z, li, gw, lj, gx, lk, ll, aD int32
	var lm, ln, cg, ch, gy, gz, gA, gB, a5, gC, ci, gD, A, gE, gF, gG int32
	var gH, gI, lo, lp, gJ, a6, gK, gL, gM, gN, gO, gP, gQ, lq, lr, X int32
	var ls, lt, cj, ck, gR, gS, gT, gU, a7, cl, gV, gW, l, gX, gY, cm int32
	var gZ, lu, lv, Y, lw, lx, cn, co, g0, g1, g2, g3, a8, cp, g4, g5 int32
	var s, g6, g7, ly, lz, t, lA, g8, lB, g9, lC, lD, Z, ha, lE, hb int32
	var lF, hc, lG, lH, an, hd, he, B, hf, hg, hh, hi, lI, lJ, hj, hk int32
	var hl, lK, cq, bn, hm, ao, lL, lM, cr, cs, hn, ho, hp, hq, hr, ct int32
	var a9, hs, C, ht, hu, hv, hw, hx, lN, lO, ap, hy, hz, hA, hB, hC int32
	var hD, hE, hF, U, aa, ab, hG, bo, bp, bq, br, bs, cu, bt, bu, bv int32
	var bw, bx, by, bz, bA, cv, bB, cw, cx, cy, cz, cA, cB, cC, hH, hI int32
	var cD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, hJ, hK, ba, aq, bb, bc int32
	var bC, bd, be, ar, hL, hM, hN, hO, hP, hQ, ac, ad, ae, hR, af, ag int32
	var ah, ai, hS, hT, hU, hV, hW, hX, hY, cE, cF, cG, D, E, F, G int32
	var n, o, p, q, r, hZ, H, I, J, K, L, N, h0, h1, as, bD int32
	var at, au, av, h2, h3, h4, h5, h6, h7, h8, h9, cH, cI, cJ, cK, ia int32
	var cL, ib, ic, lP, cM, cN, bE, bF, id, aN, aw, ie, ig, bG, ih, ii int32
	var bH, ij, ik, bI, il, im, in, bJ, lQ, lR, lS, bK, io, ip, bL, iq int32
	var ir, bM, is, it, iu, bf int32
	var lT, lU int64
	_, _, _ = iE, iH, lS
	bN = 0
	iv = m.G0
	b = iv - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cO = m.G1
	lT = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lU
	if l3 == bN {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bO < 0 {
		goto l
	}
	if bO == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 112499
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 30796
	iE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bg
	}
	c0 = aO + 6360
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c0
	if l2 < 2 {
		goto bi
	}
	c1 = 3
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	iF = m.G10
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, aO+124823, b)
	a = m.M
h:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bL == 0 {
		goto m
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iq {
		goto m
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ir
	if ir != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
m:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bM == 0 {
		goto n
	}
	is = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < is {
		goto n
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = it
	if it != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
n:
	iu = m.G1
	Fn389(m, iu+112480, 1312, iu+2451)
	a = m.M
	bf = 0
i:
	m.G0 = b + 96
	return bf
l:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bK == 0 {
		goto h
	}
	io = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < io {
		goto h
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ip
	if ip != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = in
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 112499
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 30796
	lQ = m.G10
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, bJ+124823, b+32)
	a = m.M
	goto l
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c2 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2 + 1
bk:
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c3 + 1
bl:
	c4 = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[2])))
	bX = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[3])))
	iJ = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iI, bX, iJ)
	a = m.M
	if aP == 0 {
		goto bm
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c5 {
		Q = aP
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c5 + 1
	Q = aP
S:
	iN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iO = m.G43
	if iN == iO {
		goto bn
	}
	aQ = Q
	dc = b + 84
	ax = 0
	dd = -2147483647
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	c = Fn400(m, aQ, dc, dd)
	a = m.M
	if ax == 0 {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < de {
		goto o
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = df
	if df != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	dg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dg {
		goto T
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dh
	if dh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
T:
	if c == 0 {
		goto p
	}
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		goto U
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dj
	if dj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
U:
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[4])))
	if c != iQ {
		goto bp
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if dk <= 1073741823 {
		goto bq
	}
	aN = u
	aw = c
q:
	ie = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ie {
		goto V
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ig
	if ig != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bG == 0 {
		goto r
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ih {
		goto r
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ii
	if ii != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
r:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bH == 0 {
		goto s
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ij {
		goto s
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ik
	if ik != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bI == 0 {
		bf = aw
		goto i
	}
	il = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < il {
		bf = aw
		goto i
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = im
	if im != 0 {
		bf = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	bf = aw
	goto i
N:
	switch l2 + -2 {
	case 0:
		bU = bN
		goto W
	case 1:
		goto br
	default:
		goto bf
	}
O:
	bS = 0
	iw = m.G1
	ix = Fn526(m, l3, l1+l2<<2, b+80, bS, b+64, l2, bO, iw+112499, bS)
	a = m.M
	if ix < bS {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cS != 0 {
		bg = cS
		goto bs
	}
	iy = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < cT {
		goto bt
	}
	iz = m.G5
	*(*int32)(unsafe.Add(a, uint32(iz))) = cT + 1
bt:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cU
	bg = cU
bs:
	if 1 < uint32(l2) {
		u = bg
		goto g
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if iA == 0 {
		in = l2
		goto R
	}
	bT = l2 + 1
	if bT == 2 {
		u = bg
		goto g
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b+64+bT<<2)))
	if iB == 0 {
		in = bT
		goto R
	}
	u = bg
	goto g
P:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cR + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	goto O
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cQ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cQ + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	goto P
be:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cP {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cP + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	goto Q
W:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cW {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cW + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cX {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cX + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bW
	if bU != 0 {
		u = bU
		goto g
	}
	iC = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < cY {
		goto bz
	}
	iD = m.G5
	*(*int32)(unsafe.Add(a, uint32(iD))) = cY + 1
bz:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	u = cZ
	goto g
br:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cV {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cV + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	bU = bh
	goto W
bg:
	c0 = aO + 7330
	goto bh
bi:
	c1 = 2
	goto bj
X:
	if 1073741823 < cN {
		aN = bE
		aw = bF
		goto q
	}
	id = cN + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = id
	if id != 0 {
		aN = bE
		aw = bF
		goto q
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	aN = bE
	aw = bF
	goto q
Y:
	lP = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = cL
	cN = lP
	bE = ib
	bF = ic
	goto X
t:
	ia = m.G1
	Fn389(m, ia+112480, cJ, ia+2451)
	a = m.M
	cL = cI
	ib = cK
	ic = 0
	goto Y
p:
	cI = aj
	cJ = 1317
	cK = u
	goto t
bm:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bB
	}
	iK = m.G11
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, c6, iL)
	a = m.M
	if iM == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	c7 = Fn411(m, bX)
	a = m.M
	if c7 == 0 {
		goto p
	}
	Q = c7
	goto S
bn:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < c8 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c8 + 1
bC:
	c9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < c9 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = c9 + 1
bD:
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < da {
		goto Z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = db
	if db != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	aQ = bY
	dc = b + 80
	ax = bZ
	dd = 2
	goto bo
bp:
	iR = m.G5
	if u != iR {
		i = u
		goto bE
	}
	dm = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[2])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[5])))
	iT = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, iS, b0, iT)
	a = m.M
	if aR == 0 {
		goto bF
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dn {
		R = aR
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dn + 1
	R = aR
aa:
	iZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i0 = m.G43
	if iZ == i0 {
		goto bG
	}
	du = b + 84
	aS = R
	ay = 0
	dv = -2147483648
bH:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	dx = Fn400(m, aS, du, dv)
	a = m.M
	if ay == dw {
		goto u
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dy {
		goto u
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dz
	if dz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
u:
	dA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dA {
		goto ab
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dB
	if dB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ab:
	i1 = m.G5
	if dx == 0 {
		cH = i1
		goto v
	}
	i2 = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < dC {
		goto ac
	}
	i3 = m.G5
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = dD
	if dD != 0 {
		goto ac
	}
	i4 = m.G5
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
ac:
	i = dx
bE:
	i5 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[6])))
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if dF == 0 {
		goto bI
	}
	i7 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, e, dE)
	a = m.M
	V = i7
bJ:
	if V != 0 {
		goto bK
	}
	cI = c
	cJ = 1324
	cK = i
	goto t
bq:
	dl = dk + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	cM = c
	cN = dl
	bE = u
	bF = c
	goto X
v:
	cI = c
	cJ = 1322
	cK = cH
	goto t
bF:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bL
	}
	iU = m.G11
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.G5
	iX = m.Env.PyErr_GivenExceptionMatches(m, do, iV)
	a = m.M
	if iX == 0 {
		cH = iW
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	iY = m.G5
	dp = Fn411(m, b0)
	a = m.M
	if dp == 0 {
		cH = iY
		goto v
	}
	R = dp
	goto aa
bG:
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dq {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dq + 1
bM:
	dr = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dr + 1
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ds {
		goto ad
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dt
	if dt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ad:
	du = b + 80
	aS = b1
	ay = b2
	dv = 1
	goto bH
bI:
	i8 = m.Env.PyObject_GetAttr(m, e, dE)
	a = m.M
	V = i8
	goto bJ
bK:
	i9 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[6])))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if dH == 0 {
		goto bO
	}
	jb = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, c, dG)
	a = m.M
	ak = jb
bP:
	dI = 1324
	dJ = 0
	if ak != 0 {
		goto bQ
	}
	dK = 0
	bo = dJ
	bp = V
	bq = dK
	br = dI
	bs = dK
w:
	cu = 0
	bt = bo
	bu = bp
	bv = cu
	bw = cu
	bx = bq
	by = br
	bz = bs
	bA = cu
x:
	cv = bt
	bB = bu
	cw = bv
	cx = bw
	cy = bx
	cz = by
	cA = bz
	cB = bA
	cC = 0
bR:
	hH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hH {
		goto ae
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hI
	if hI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ae:
	cD = 0
	if cw == cD {
		ba = cv
		aq = cD
		bb = cx
		bc = cy
		bC = cz
		bd = cA
		be = cB
		ar = cC
		goto y
	}
	aE = cv
	aF = cD
	aG = cw
	aH = cx
	aI = cy
	aJ = cz
	aK = cA
	aL = cB
	aM = cC
z:
	hJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hJ {
		ba = aE
		aq = aF
		bb = aH
		bc = aI
		bC = aJ
		bd = aK
		be = aL
		ar = aM
		goto y
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hK
	if hK != 0 {
		ba = aE
		aq = aF
		bb = aH
		bc = aI
		bC = aJ
		bd = aK
		be = aL
		ar = aM
		goto y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ba = aE
	aq = aF
	bb = aH
	bc = aI
	bC = aJ
	bd = aK
	be = aL
	ar = aM
y:
	if ar == 0 {
		goto A
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hL {
		goto A
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hM
	if hM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	if aq == 0 {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hN {
		goto B
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hO
	if hO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
B:
	hP = m.G1
	Fn389(m, hP+112480, bC, hP+2451)
	a = m.M
	hQ = 0
	if bd != 0 {
		H = ba
		I = hQ
		J = bb
		K = bc
		L = bd
		N = be
		goto c
	}
	as = ba
	bD = hQ
	at = bb
	au = bc
	av = be
C:
	if as == 0 {
		goto D
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h2 {
		goto D
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h3
	if h3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	if au == 0 {
		goto E
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h4 {
		goto E
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h5
	if h5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
E:
	if av == 0 {
		goto F
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h6 {
		goto F
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = h7
	if h7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	if at == 0 {
		goto G
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < h8 {
		goto G
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h9
	if h9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
G:
	cL = c
	ib = i
	ic = bD
	goto Y
bO:
	jc = m.Env.PyObject_GetAttr(m, c, dG)
	a = m.M
	ak = jc
	goto bP
c:
	h0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h0 {
		as = H
		bD = I
		at = J
		au = K
		av = N
		goto C
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h1
	if h1 != 0 {
		as = H
		bD = I
		at = J
		au = K
		av = N
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	as = H
	bD = I
	at = J
	au = K
	av = N
	goto C
a:
	hZ = m.G1
	Fn389(m, hZ+112480, o, hZ+2451)
	a = m.M
	H = n
	I = 0
	J = p
	K = q
	L = h
	N = r
	goto c
b:
	n = D
	o = E
	p = F
	q = G
	r = 0
	goto a
H:
	D = cE
	E = cF
	F = 0
	G = cG
	goto b
af:
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	cE = hV
	cF = hX
	cG = hY
	goto H
f:
	hS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hS {
		cE = af
		cF = ah
		cG = ai
		goto H
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hT
	hU = 0
	if hT != 0 {
		n = af
		o = ah
		p = hU
		q = ai
		r = hU
		goto a
	}
	hV = af
	hW = ag
	hX = ah
	hY = ai
	goto af
d:
	hR = 0
	n = ac
	o = ad
	p = ae
	q = hR
	r = hR
	goto a
bQ:
	h = Fn644(m, V, ak)
	a = m.M
	if h == 0 {
		bi = 0
		bt = dJ
		bu = V
		bv = ak
		bw = bi
		bx = bi
		by = dI
		bz = bi
		bA = bi
		goto x
	}
	dL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dL {
		goto ag
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dM
	if dM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	dN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dN {
		goto ah
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dO
	if dO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	jd = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[7])))
	je = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if dQ == 0 {
		goto bS
	}
	jf = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, e, dP)
	a = m.M
	v = jf
bT:
	dR = 1326
	if v != 0 {
		goto bU
	}
	ea = dR
	eb = 0
bV:
	b3 = 0
	n = b3
	o = ea
	p = eb
	q = b3
	r = b3
	goto a
bS:
	jg = m.Env.PyObject_GetAttr(m, e, dP)
	a = m.M
	v = jg
	goto bT
ai:
	D = f
	E = 1344
	F = hG
	G = d
	goto b
I:
	D = f
	E = 1345
	F = 0
	G = d
	goto b
e:
	H = U
	I = U
	J = 0
	K = aa
	L = h
	N = ab
	goto c
bW:
	ff = 0
	d = Fn592(m, W, al, ff)
	a = m.M
	if d != 0 {
		goto bX
	}
	fg = 0
	bt = f
	bu = al
	bv = W
	bw = fg
	bx = fg
	by = 1341
	bz = h
	bA = ff
	goto x
aj:
	b6 = 0
	aE = fa
	aF = fb
	aG = fc
	aH = b6
	aI = b6
	aJ = fd
	aK = h
	aL = b6
	aM = fe
	goto z
ak:
	j5 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[8])))
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if e6 == 0 {
		goto bY
	}
	j7 = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, e, e5)
	a = m.M
	W = j7
bZ:
	if W != 0 {
		goto b0
	}
	ac = f
	ad = 1341
	ae = 0
	goto d
b1:
	jv = m.G31
	if g == jv {
		goto al
	}
	jw = m.G30
	if g == jw {
		goto al
	}
	jx = m.G5
	if g != jx {
		goto b2
	}
al:
	jy = m.G31
	ee = base.B2i32(g == jy)
b3:
	if ee == 0 {
		goto b4
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if eg <= 1073741823 {
		goto b5
	}
	U = g
	aa = ef
	ab = 0
	goto e
bU:
	jh = m.G31
	if v == jh {
		goto am
	}
	ji = m.G30
	if v == ji {
		goto am
	}
	jj = m.G5
	if v != jj {
		goto b6
	}
am:
	jk = m.G31
	dU = base.B2i32(v == jk)
b7:
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dV {
		goto an
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	if dW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	if dU != 0 {
		goto b8
	}
	jl = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[7])))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if dY == 0 {
		goto b9
	}
	jn = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, c, dX)
	a = m.M
	w = jn
ca:
	aT = 0
	if w == aT {
		n = aT
		o = dR
		p = aT
		q = aT
		r = aT
		goto a
	}
	jp = m.G31
	if w == jp {
		goto ao
	}
	jq = m.G30
	if w == jq {
		goto ao
	}
	jr = m.G5
	if w != jr {
		goto cb
	}
ao:
	js = m.G31
	d1 = base.B2i32(w == js)
cc:
	d2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d2 {
		goto ap
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d3
	if d3 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	if d1 == 0 {
		f = 0
		goto ak
	}
b8:
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d6 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d6 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	d7 = 0
	g = m.Env.PyObject_VectorcallMethod(m, ju, b+80, int32(-2147483645), d7)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	if g != 0 {
		goto b1
	}
	ea = 1327
	eb = d7
	goto bV
ar:
	af = 0
	ag = d4
	ah = 1326
	ai = d5
	goto f
b6:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dT < dS {
		d4 = v
		d5 = dS
		goto ar
	}
	dU = dT
	goto b7
b9:
	jo = m.Env.PyObject_GetAttr(m, c, dX)
	a = m.M
	w = jo
	goto ca
cb:
	dZ = 0
	d0 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if d0 < dZ {
		d4 = w
		d5 = dZ
		goto ar
	}
	d1 = d0
	goto cc
b2:
	ec = 0
	ed = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ec <= ed {
		ee = ed
		goto b3
	}
	ac = g
	ad = 1328
	ae = ec
	goto d
b4:
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eh {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eh + 1
ce:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	O = m.Env.PyObject_VectorcallMethod(m, jA, b+80, int32(-2147483647), bj)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ei {
		goto as
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ej
	if ej != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	if O != 0 {
		goto cf
	}
	ac = g
	ad = 1331
	ae = bj
	goto d
b5:
	*(*int32)(unsafe.Add(a, uint32(g))) = eg + 1
	U = g
	aa = ef
	ab = 0
	goto e
cf:
	jB = m.G31
	if O == jB {
		goto at
	}
	jC = m.G30
	if O == jC {
		goto at
	}
	jD = m.G5
	if O != jD {
		goto cg
	}
at:
	jE = m.G31
	em = base.B2i32(O == jE)
ch:
	en = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < en {
		goto au
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eo
	if eo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
au:
	if em == 0 {
		goto ci
	}
	jF = m.G31
	if c == jF {
		goto av
	}
	jG = m.G30
	if c == jG {
		goto av
	}
	jH = m.G5
	if c != jH {
		goto cj
	}
av:
	jI = m.G31
	eR = base.B2i32(c == jI)
ck:
	if eR != 0 {
		goto cl
	}
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eS {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eS + 1
cm:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[11])))
	aV = Fn383(m, j0)
	a = m.M
	if aV != 0 {
		goto cn
	}
	eT = 0
	fa = g
	fb = eT
	fc = i
	fd = 1333
	fe = eT
	goto aj
cg:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if ek <= el {
		em = el
		goto ch
	}
	af = g
	ag = O
	ah = 1331
	ai = ek
	goto f
aw:
	eQ = 0
	n = g
	o = eO
	p = eQ
	q = eQ
	r = eP
	goto a
ci:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = er + 1
co:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	P = m.Env.PyObject_VectorcallMethod(m, jK, b+80, int32(-2147483647), bk)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < es {
		goto ax
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = et
	if et != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if P != 0 {
		goto cp
	}
	ac = g
	ad = 1336
	ae = bk
	goto d
cj:
	ep = 0
	eq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ep <= eq {
		eR = eq
		goto ck
	}
	eO = 1332
	eP = ep
	goto aw
cp:
	jL = m.G31
	if P == jL {
		goto ay
	}
	jM = m.G30
	if P == jM {
		goto ay
	}
	jN = m.G5
	if P != jN {
		goto cq
	}
ay:
	jO = m.G31
	ew = base.B2i32(P == jO)
cr:
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ex {
		goto az
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ey
	if ey != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	if ew == 0 {
		f = g
		goto ak
	}
	jP = m.G31
	if e == jP {
		goto aA
	}
	jQ = m.G30
	if e == jQ {
		goto aA
	}
	jR = m.G5
	if e != jR {
		goto cs
	}
aA:
	jS = m.G31
	eB = base.B2i32(e == jS)
ct:
	if eB != 0 {
		goto cu
	}
	eC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eC {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eC + 1
cv:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[11])))
	aU = Fn383(m, jU)
	a = m.M
	if aU != 0 {
		goto cw
	}
	af = g
	ag = i
	ah = 1338
	ai = 0
	goto f
cq:
	eu = 0
	ev = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if eu <= ev {
		ew = ev
		goto cr
	}
	bo = g
	bp = P
	bq = eu
	br = 1336
	bs = h
	goto w
cs:
	ez = 0
	eA = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ez <= eA {
		eB = eA
		goto ct
	}
	eO = 1337
	eP = ez
	goto aw
cu:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[12])))
	az = Fn383(m, jY)
	a = m.M
	if az != 0 {
		goto cx
	}
	ac = g
	ad = 1339
	ae = bk
	goto d
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	eD = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	eE = m.Env.PyObject_VectorcallMethod(m, jW, b+80, int32(-2147483645), int32(0))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aC:
	b4 = 0
	if eE != b4 {
		eJ = 0
		H = g
		I = eE
		J = b4
		K = eJ
		L = h
		N = eJ
		goto c
	}
	ac = g
	ad = 1338
	ae = b4
	goto d
cx:
	eK = Fn538(m, az, h)
	a = m.M
	if eK == 0 {
		bo = g
		bp = az
		bq = 0
		br = 1339
		bs = h
		goto w
	}
	eL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eL {
		goto aD
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eM
	if eM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aD:
	eN = 0
	H = g
	I = eK
	J = eN
	K = 0
	L = h
	N = eN
	goto c
cl:
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[12])))
	aA = Fn383(m, j4)
	a = m.M
	if aA != 0 {
		goto cy
	}
	ac = g
	ad = 1334
	ae = bj
	goto d
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	eU = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	eV = m.Env.PyObject_VectorcallMethod(m, j2, b+80, int32(-2147483645), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eW {
		goto aE
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eX
	if eX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	eY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eY {
		goto aF
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eZ
	if eZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aF:
	b5 = 0
	if eV != b5 {
		e0 = 0
		H = g
		I = eV
		J = b5
		K = e0
		L = h
		N = e0
		goto c
	}
	ac = g
	ad = 1333
	ae = b5
	goto d
cy:
	e1 = Fn538(m, aA, h)
	a = m.M
	if e1 == 0 {
		af = g
		ag = aA
		ah = 1334
		ai = 0
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aG:
	e4 = 0
	H = g
	I = e1
	J = e4
	K = 0
	L = h
	N = e4
	goto c
bY:
	j8 = m.Env.PyObject_GetAttr(m, e, e5)
	a = m.M
	W = j8
	goto bZ
b0:
	j9 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[8])))
	ka = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(ka)+72))
	if e8 == 0 {
		goto cz
	}
	kb = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, c, e7)
	a = m.M
	al = kb
cA:
	if al != 0 {
		goto bW
	}
	e9 = 0
	fa = f
	fb = e9
	fc = W
	fd = 1341
	fe = e9
	goto aj
cz:
	kc = m.Env.PyObject_GetAttr(m, c, e7)
	a = m.M
	al = kc
	goto cA
bX:
	fh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fh {
		goto aH
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fi
	if fi != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aH:
	fj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fj {
		goto aI
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fk
	if fk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aI:
	kd = m.G31
	if e == kd {
		goto aJ
	}
	ke = m.G30
	if e == ke {
		goto aJ
	}
	kf = m.G5
	if e != kf {
		goto cB
	}
aJ:
	kg = m.G31
	fn = base.B2i32(e == kg)
cC:
	if fn == 0 {
		goto cD
	}
	kh = m.G31
	if c == kh {
		goto aK
	}
	ki = m.G30
	if c == ki {
		goto aK
	}
	kj = m.G5
	if c != kj {
		goto cE
	}
aK:
	kk = m.G31
	fq = base.B2i32(c == kk)
cF:
	if fq != 0 {
		goto cG
	}
cD:
	fr = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[2])))
	b7 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[16])))
	km = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kl, b7, km)
	a = m.M
	if aW == 0 {
		goto cH
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fs {
		S = aW
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fs + 1
	S = aW
aL:
	kq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kr = m.G43
	if kq == kr {
		goto cI
	}
	aX = S
	fz = b + 80 | 4
	aB = 0
	fA = -2147483645
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kt
	x = Fn400(m, aX, fz, fA)
	a = m.M
	if aB == 0 {
		goto J
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fB {
		goto J
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fC
	if fC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	fD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fD {
		goto aM
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fE
	if fE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aM:
	if x == 0 {
		goto I
	}
	Fn369(m, f)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fF {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = fF + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	fG = 0
	aY = m.Env.PyObject_VectorcallMethod(m, kv, b+80, int32(-2147483646), fG)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fH {
		goto aN
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fI
	if fI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aN:
	if aY != 0 {
		goto cL
	}
	n = x
	o = 1347
	p = fG
	q = d
	r = 0
	goto a
cB:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fm < fl {
		hG = fl
		goto ai
	}
	fn = fm
	goto cC
cG:
	kw = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[19])))
	kx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if fO == 0 {
		goto cM
	}
	ky = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, e, fN)
	a = m.M
	j = ky
cN:
	am = 0
	if j != 0 {
		goto cO
	}
	D = f
	E = 1351
	F = am
	G = d
	goto b
cE:
	fo = 0
	fp = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fp < fo {
		hG = fo
		goto ai
	}
	fq = fp
	goto cF
cH:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto cP
	}
	kn = m.G11
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, ft, ko)
	a = m.M
	if kp == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	fu = Fn411(m, b7)
	a = m.M
	if fu == 0 {
		goto I
	}
	S = fu
	goto aL
cI:
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fv {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fv + 1
cQ:
	fw = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fw {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fw + 1
cR:
	fx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fx {
		goto aO
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fy
	if fy != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	aX = b8
	fz = b + 80
	aB = b9
	fA = 4
	goto cJ
cL:
	fJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fJ {
		goto aP
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fK
	if fK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aP:
	fL = 0
	fM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fM {
		U = aY
		aa = d
		ab = fL
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fM + 1
	U = aY
	aa = d
	ab = fL
	goto e
cM:
	kz = m.Env.PyObject_GetAttr(m, e, fN)
	a = m.M
	j = kz
	goto cN
cO:
	kA = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[20])))
	if j != fP {
		goto cS
	}
	bl = 1
K:
	fX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fX {
		goto aQ
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fY
	if fY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	if bl == 0 {
		goto cT
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[16])))
	T = Fn383(m, kP)
	a = m.M
	if T != 0 {
		goto cU
	}
	D = f
	E = 1352
	F = am
	G = d
	goto b
cS:
	kB = m.G5
	if j == kB {
		bl = 0
		goto K
	}
	kC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kD = m.G17
	if kC != kD {
		goto cV
	}
	kE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kE != 1 {
		goto cW
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ca = aZ & 32
	fQ = int32(uint32(aZ)>>2) & 7
	if fQ == 1 {
		goto cX
	}
	if fQ != 2 {
		goto cY
	}
	if ca == 0 {
		goto cZ
	}
	if aZ&64 != 0 {
		goto c0
	}
	fR = 28
c1:
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(j+fR))))
	a0 = kF
j:
	if a0 == 49 {
		fV = 1
		goto c2
	}
cW:
	fV = 0
c2:
	bl = fV
	goto K
cV:
	kN = m.Env.PyObject_RichCompare(m, j, fP, int32(2))
	a = m.M
	fW = Fn424(m, kN)
	a = m.M
	if 0 <= fW {
		bl = fW
		goto K
	}
	af = f
	ag = j
	ah = 1351
	ai = d
	goto f
cY:
	if ca == 0 {
		goto c3
	}
	if aZ&64 != 0 {
		goto c4
	}
	fT = 28
c5:
	fU = j + fT
c6:
	kM = *(*int32)(unsafe.Add(a, uint32(fU)))
	a0 = kM
	goto j
cZ:
	kJ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(kJ))))
	a0 = kK
	goto j
cX:
	if ca == 0 {
		goto c7
	}
	if aZ&64 != 0 {
		goto c8
	}
	fS = 28
c9:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(j+fS))))
	a0 = kG
	goto j
c0:
	fR = 20
	goto c1
c7:
	kH = *(*int32)(unsafe.Add(a, uint32(j)+28))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	a0 = kI
	goto j
c8:
	fS = 20
	goto c9
c3:
	kL = *(*int32)(unsafe.Add(a, uint32(j)+28))
	fU = kL
	goto c6
c4:
	fT = 20
	goto c5
cT:
	kY = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[19])))
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if gk == 0 {
		goto da
	}
	k0 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, c, gj)
	a = m.M
	k = k0
db:
	if k != 0 {
		goto dc
	}
	D = f
	E = 1355
	F = am
	G = d
	goto b
cU:
	kQ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[19])))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if f0 == 0 {
		goto dd
	}
	kS = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, c, fZ)
	a = m.M
	aC = kS
de:
	if aC != 0 {
		goto df
	}
	bo = f
	bp = T
	bq = d
	br = 1352
	bs = h
	goto w
dd:
	kT = m.Env.PyObject_GetAttr(m, c, fZ)
	a = m.M
	aC = kT
	goto de
df:
	kU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kV = m.G43
	if kU == kV {
		goto dg
	}
	a1 = T
	f5 = b + 80 | 4
	cd = 0
	f6 = -2147483645
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	y = Fn400(m, a1, f5, f6)
	a = m.M
	Fn369(m, cd)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f7 {
		goto aR
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f8
	if f8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aR:
	f9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f9 {
		goto aS
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ga
	if ga != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aS:
	if y != 0 {
		goto di
	}
	D = f
	E = 1352
	F = 0
	G = d
	goto b
dg:
	cb = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(T)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < f1 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = f1 + 1
dj:
	f2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < f2 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = f2 + 1
dk:
	f3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f3 {
		goto aT
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f4
	if f4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aT:
	a1 = cb
	f5 = b + 80
	cd = cc
	f6 = 4
	goto dh
di:
	Fn369(m, f)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gb {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gb + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	gc = 0
	a2 = m.Env.PyObject_VectorcallMethod(m, kX, b+80, int32(-2147483646), gc)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gd {
		goto aU
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ge
	if ge != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	if a2 == 0 {
		n = y
		o = 1353
		p = gc
		q = d
		r = 0
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gf {
		goto aV
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gg
	if gg != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aV:
	gh = 0
	gi = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gi {
		U = a2
		aa = d
		ab = gh
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gi + 1
	U = a2
	aa = d
	ab = gh
	goto e
da:
	k1 = m.Env.PyObject_GetAttr(m, c, gj)
	a = m.M
	k = k1
	goto db
dc:
	k2 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[20])))
	if k != gl {
		goto dm
	}
	bm = 1
L:
	gu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gu {
		goto aW
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gv
	if gv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aW:
	if bm == 0 {
		goto dn
	}
	cf = 1356
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[16])))
	z = Fn383(m, lh)
	a = m.M
	if z == 0 {
		D = f
		E = cf
		F = am
		G = d
		goto b
	}
	li = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[19])))
	lj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if gx == 0 {
		goto do
	}
	lk = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, e, gw)
	a = m.M
	aD = lk
dp:
	if aD == 0 {
		goto dq
	}
	lm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ln = m.G43
	if lm == ln {
		goto dr
	}
	a5 = z
	gC = b + 80 | 4
	ci = 0
	gD = -2147483645
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	A = Fn400(m, a5, gC, gD)
	a = m.M
	Fn369(m, ci)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gE {
		goto aX
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gF
	if gF != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aX:
	gG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gG {
		goto aY
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gH
	if gH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aY:
	if A == 0 {
		cE = f
		cF = cf
		cG = d
		goto H
	}
	Fn369(m, f)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gI {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gI + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	gJ = 0
	a6 = m.Env.PyObject_VectorcallMethod(m, lp, b+80, int32(-2147483646), gJ)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gK {
		goto aZ
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gL
	if gL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aZ:
	if a6 != 0 {
		goto du
	}
	n = A
	o = 1357
	p = gJ
	q = d
	r = 0
	goto a
dm:
	k3 = m.G5
	if k == k3 {
		bm = 0
		goto L
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k5 = m.G17
	if k4 != k5 {
		goto dv
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if k6 != 1 {
		goto dw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ce = a3 & 32
	gm = int32(uint32(a3)>>2) & 7
	if gm == 1 {
		goto dx
	}
	if gm != 2 {
		goto dy
	}
	if ce == 0 {
		goto dz
	}
	if a3&64 != 0 {
		goto dA
	}
	gn = 28
dB:
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(k+gn))))
	a4 = k7
k:
	if a4 == 49 {
		gs = 1
		goto dC
	}
dw:
	gs = 0
dC:
	bm = gs
	goto L
dv:
	lf = m.Env.PyObject_RichCompare(m, k, gl, int32(2))
	a = m.M
	gt = Fn424(m, lf)
	a = m.M
	if 0 <= gt {
		bm = gt
		goto L
	}
	af = f
	ag = k
	ah = 1355
	ai = d
	goto f
dy:
	if ce == 0 {
		goto dD
	}
	if a3&64 != 0 {
		goto dE
	}
	gq = 28
dF:
	gr = k + gq
dG:
	le = *(*int32)(unsafe.Add(a, uint32(gr)))
	a4 = le
	goto k
dz:
	lb = *(*int32)(unsafe.Add(a, uint32(k)+28))
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(lb))))
	a4 = lc
	goto k
dx:
	if ce == 0 {
		goto dH
	}
	if a3&64 != 0 {
		goto dI
	}
	gp = 28
dJ:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k+gp))))
	a4 = k8
	goto k
dA:
	gn = 20
	goto dB
dH:
	k9 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(k9))))
	a4 = la
	goto k
dI:
	gp = 20
	goto dJ
dD:
	ld = *(*int32)(unsafe.Add(a, uint32(k)+28))
	gr = ld
	goto dG
dE:
	gq = 20
	goto dF
dq:
	hD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hD {
		D = f
		E = cf
		F = am
		G = d
		goto b
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hE
	hF = 1356
	if hE != 0 {
		n = f
		o = hF
		p = am
		q = d
		r = 0
		goto a
	}
	hV = f
	hW = z
	hX = hF
	hY = d
	goto af
dn:
	gQ = 1360
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[21])))
	X = Fn383(m, lr)
	a = m.M
	if X == 0 {
		D = f
		E = gQ
		F = am
		G = d
		goto b
	}
	ls = *(*int32)(unsafe.Add(a, uint32(X)+4))
	lt = m.G43
	if ls == lt {
		goto dK
	}
	a7 = X
	cl = 0
	gV = -2147483647
	gW = b + 84
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cl
	l = Fn400(m, a7, gW, gV)
	a = m.M
	Fn369(m, cl)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gX {
		goto a0
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gY
	if gY != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a0:
	cm = 0
	if l == cm {
		D = f
		E = gQ
		F = cm
		G = d
		goto b
	}
	gZ = 1361
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[21])))
	Y = Fn383(m, lv)
	a = m.M
	if Y == 0 {
		n = f
		o = gZ
		p = cm
		q = d
		r = l
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lx = m.G43
	if lw == lx {
		goto dM
	}
	a8 = Y
	cp = 0
	g4 = b + 84
	g5 = -2147483647
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	s = Fn400(m, a8, g4, g5)
	a = m.M
	Fn369(m, cp)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g6 {
		goto a1
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = g7
	if g7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a1:
	if s != 0 {
		goto dO
	}
	n = f
	o = gZ
	p = 0
	q = d
	r = l
	goto a
do:
	ll = m.Env.PyObject_GetAttr(m, e, gw)
	a = m.M
	aD = ll
	goto dp
dr:
	cg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gy {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gy + 1
dP:
	gz = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gz {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gz + 1
dQ:
	gA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gA {
		goto a2
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gB
	if gB != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a2:
	a5 = cg
	gC = b + 80
	ci = ch
	gD = 4
	goto ds
du:
	gM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gM {
		goto a3
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gN
	if gN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	gO = 0
	gP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gP {
		U = a6
		aa = d
		ab = gO
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gP + 1
	U = a6
	aa = d
	ab = gO
	goto e
dK:
	cj = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gR {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gR + 1
dR:
	gS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gS {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gS + 1
dS:
	gT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gT {
		goto a4
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gU
	if gU != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	a7 = cj
	cl = ck
	gV = 2
	gW = b + 80
	goto dL
dM:
	cn = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	co = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < g0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = g0 + 1
dT:
	g1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g1 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = g1 + 1
dU:
	g2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g2 {
		goto a5
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g3
	if g3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a5:
	a8 = cn
	cp = co
	g4 = b + 80
	g5 = 2
	goto dN
dO:
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[16])))
	t = Fn383(m, lz)
	a = m.M
	if t == 0 {
		n = f
		o = 1363
		p = s
		q = d
		r = l
		goto a
	}
	lA = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[22])))
	lB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if g9 == 0 {
		goto dV
	}
	lC = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, l, g8)
	a = m.M
	Z = lC
dW:
	if Z != 0 {
		goto dX
	}
	ha = 0
	aE = f
	aF = ha
	aG = t
	aH = s
	aI = d
	aJ = 1363
	aK = h
	aL = l
	aM = ha
	goto z
dV:
	lD = m.Env.PyObject_GetAttr(m, l, g8)
	a = m.M
	Z = lD
	goto dW
dX:
	lE = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[22])))
	lF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if hc == 0 {
		goto dY
	}
	lG = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, s, hb)
	a = m.M
	an = lG
dZ:
	hd = 1363
	if an == 0 {
		bt = f
		bu = Z
		bv = t
		bw = s
		bx = d
		by = hd
		bz = h
		bA = l
		goto x
	}
	he = 0
	B = Fn574(m, Z, an, he)
	a = m.M
	if B == he {
		cv = f
		bB = Z
		cw = t
		cx = s
		cy = d
		cz = hd
		cA = h
		cB = l
		cC = an
		goto bR
	}
	hf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hf {
		goto a6
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hg
	if hg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a6:
	hh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hh {
		goto a7
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hi
	if hi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a7:
	lI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lJ = m.G17
	if lI != lJ {
		goto d0
	}
	hj = *(*int32)(unsafe.Add(a, uint32(B)))
	if hj <= 1073741823 {
		goto d1
	}
	ao = B
M:
	lL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lM = m.G43
	if lL == lM {
		goto d2
	}
	hr = b + 80 | 4
	ct = 0
	a9 = t
	hs = -2147483645
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	C = Fn400(m, a9, hr, hs)
	a = m.M
	Fn369(m, ct)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ht {
		goto a8
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hu
	if hu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a8:
	hv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hv {
		goto a9
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hw
	if hw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a9:
	if C != 0 {
		goto d4
	}
	n = f
	o = 1363
	p = s
	q = d
	r = l
	goto a
dY:
	lH = m.Env.PyObject_GetAttr(m, s, hb)
	a = m.M
	an = lH
	goto dZ
ba:
	if 1073741823 < cq {
		ao = bn
		goto M
	}
	hm = cq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hm
	if hm != 0 {
		ao = bn
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ao = bn
	goto M
d0:
	hl = m.Env.PyObject_Str(m, B)
	a = m.M
	if hl != 0 {
		goto d5
	}
	aE = f
	aF = B
	aG = t
	aH = s
	aI = d
	aJ = 1363
	aK = h
	aL = l
	aM = 0
	goto z
d1:
	hk = hj + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = hk
	cq = hk
	bn = B
	goto ba
d5:
	lK = *(*int32)(unsafe.Add(a, uint32(B)))
	cq = lK
	bn = hl
	goto ba
d2:
	cr = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hn {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hn + 1
d6:
	ho = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ho {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = ho + 1
d7:
	hp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hp {
		goto bb
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hq
	if hq != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bb:
	hr = b + 80
	ct = cs
	a9 = cr
	hs = 4
	goto d3
d4:
	Fn369(m, f)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hx {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hx + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	ap = m.Env.PyObject_VectorcallMethod(m, lO, b+80, int32(-2147483646), int32(0))
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hy {
		goto bc
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hz
	if hz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bc:
	if ap == 0 {
		n = C
		o = 1364
		p = s
		q = d
		r = l
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hA {
		goto bd
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hB
	if hB != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bd:
	hC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if !(hC <= 1073741823) {
		H = ap
		I = ap
		J = s
		K = d
		L = h
		N = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = hC + 1
	H = ap
	I = ap
	J = s
	K = d
	L = h
	N = l
	goto c
}
func Fn2135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, ib, b, cW, cX, x, cY, b8, b9, cZ, c0, c1, ic, id, c2, ie int32
	var a0, c3, a1, c4, ig, c5, ih, c6, a2, c7, ca, cb, c8, ii, c9, da int32
	var cc, Y, Z, ij, ik, il, im, db, cd, dc, in, a3, dd, io, de, ip int32
	var df, d, e, iq, j, dg, dh, ir, ce, is, au, di, a4, it, iu, iv int32
	var dj, iw, ix, iy, cf, cg, dk, y, iz, iA, a5, ch, dl, dm, dn, do int32
	var aa, av, dp, dq, dr, c, ds, dt, du, dv, dw, dx, ci, dy, dz, iB int32
	var iC, iD, iE, dA, dB, iF, dC, cj, dD, ck, iG, dE, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, iR, a6, a7, a8, iS, cl, H, iT, dF, cm int32
	var dG, cn, dH, iU, ab, dI, dJ, iV, co, iW, aw, dK, dL, iX, iY, iZ int32
	var cp, z, i0, i1, a9, ba, dM, dN, dO, dP, ax, dQ, ac, dR, f, dS int32
	var dT, dU, dV, dW, dX, bb, dY, dZ, d0, bc, d1, d2, d3, d4, d5, i2 int32
	var d6, i3, d7, d8, d9, i4, cq, i5, ay, ea, bd, eb, ec, cr, be, ed int32
	var ee, ef, eg, i6, bf, I, A, i7, eh, i8, i9, ja, jb, jc, cs, ei int32
	var ej, ct, jd, ek, cu, el, je, jf, cv, em, J, en, eo, jg, cw, jh int32
	var az, ep, eq, ji, jj, jk, er, K, es, et, eu, ev, ew, jl, bg, ex int32
	var bh, jm, jn, jo, ey, k, cx, jp, ez, jq, jr, js, jt, ju, jv, jw int32
	var jx, jy, jz, jA, bi, cy, jB, eA, jC, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, jL, jM, bj, eB, jN, jO, jP, eC, cz, eD, L, cA, jQ, jR, aA int32
	var eE, eF, eG, eH, jS, jT, aB, eI, eJ, bk, eK, eL, eM, cB, l, cC int32
	var jU, jV, jW, eN, jX, jY, eO, eP, eQ, eR, eS, aC, eT, eU, eV, eW int32
	var eX, jZ, j0, aD, eY, eZ, e0, bl, e1, e2, e3, cD, e4, e5, e6, N int32
	var O, e7, aE, aF, aG, aH, P, Q, R, bm, S, aI, bn, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, n, cE, j1, fh, fi, cF, fj, aJ, fk, cG int32
	var fl, aK, aL, fm, fn, fo, fp, bo, fq, fr, fs, ft, fu, fv, ad, bp int32
	var bq, j2, j3, br, fw, fx, fy, fz, fA, fB, cH, B, fC, bs, j4, bt int32
	var bu, fD, fE, fF, fG, aM, fH, fI, C, j5, j6, bv, bw, fJ, fK, fL int32
	var fM, fN, ae, aN, fO, cI, fP, fQ, fR, fS, fT, j7, fU, j8, fV, j9 int32
	var af, ka, kb, kc, kd, fW, fX, fY, fZ, f0, T, aO, ke, f1, cJ, f2 int32
	var D, f3, ag, f4, kf, kg, cK, f5, f6, f7, f8, cL, cM, f9, kh, cN int32
	var ki, aP, ga, gb, kj, kk, kl, gc, cO, E, km, kn, bx, by, gd, ge int32
	var gf, gg, ah, aQ, gh, gi, aR, gj, gk, gl, gm, gn, gp, gq, gr, aS int32
	var U, bz, ai, bA, gs, gt, gu, bB, gv, gw, bC, gx, gy, gz, o, bD int32
	var ko, gA, gB, cP, gC, aT, gD, cQ, gE, p, cR, q, gF, gG, kp, cS int32
	var kq, aU, gH, gI, kr, ks, kt, cT, F, ku, kv, bE, bF, gJ, gK, gL int32
	var gM, aj, aV, gN, gO, aW, gP, gQ, gR, gS, gT, gU, gV, gW, bG, gX int32
	var gY, gZ, g0, g1, g2, g3, ak, bH, bI, kw, kx, bJ, g4, g5, g6, g7 int32
	var g8, g9, bK, ha, bL, hb, hc, hd, he, hf, hg, bM, hh, hi, hj, bN int32
	var hk, hl, hm, bO, hn, ho, hp, bP, bQ, r, hq, ky, kz, kA, hr, hs int32
	var al, ht, hu, hv, cU, kB, kC, am, hw, hx, hy, bR, hz, hA, hB, g int32
	var h, i, hC, an, ao, ap, aq, ar, as, bS, hD, hE, hF, hG, s, t int32
	var u, v, G, bT, hH, hI, bU, hJ, hK, hL, cV, bV, bW, bX, bY, bZ int32
	var hM, hN, V, W, w, at, X, hO, hP, hQ, hR, hS, hT, b0, hU, hV int32
	var b1, hW, hX, b2, hY, hZ, h0, h1, aX, b3, kD, kE, kF, b4, h2, h3 int32
	var b5, h4, h5, b6, h6, h7, h8, h9, ia, aY, aZ int32
	var kG, kH int64
	_, _, _, _ = iv, j3, kx, kF
	b7 = 0
	ib = m.G0
	b = ib - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cW = 1
	if cW < l2 {
		goto bi
	}
	cX = cW
bj:
	x = m.Env.PyTuple_FromArray(m, l1+4, cX+-1)
	a = m.M
	if x == 0 {
		aY = b
		aZ = b7
		goto g
	}
	cY = m.G1
	kG = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kH
	if l3 == 0 {
		goto as
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b8 < 0 {
		goto at
	}
	if b8 == 0 {
		goto as
	}
	if l2 == 0 {
		goto bk
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < cZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = cZ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
bk:
	c0 = 1
	if l2 < c0 {
		goto bm
	}
	c1 = c0
bn:
	ic = m.G1
	id = Fn2136(m, l3, l1+l2<<2, b+96, b+64, c1, b8, ic+49574)
	a = m.M
	if id < 0 {
		goto at
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c2 != 0 {
		a1 = c2
		goto bo
	}
	ie = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[25])))
	c3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c3 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	a1 = a0
bo:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c4 != 0 {
		a2 = c4
		goto bq
	}
	ig = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < c5 {
		goto br
	}
	ih = m.G5
	*(*int32)(unsafe.Add(a, uint32(ih))) = c5 + 1
br:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c6
	a2 = c6
bq:
	if 0 < l2 {
		d = a2
		e = a1
		goto h
	}
	c7 = (1 - l2) & 3
	if c7 == 0 {
		cc = l2
		goto bs
	}
	ca = l2
	cb = b + 64 + l2<<2
	c8 = c7
bt:
	ii = *(*int32)(unsafe.Add(a, uint32(cb)))
	if ii == 0 {
		aX = ca
		goto i
	}
	c9 = ca + 1
	da = c8 + -1
	if da != 0 {
		ca = c9
		cb = cb + 4
		c8 = da
		goto bt
	}
	cc = c9
bs:
	if uint32(l2+2) < 3 {
		d = a2
		e = a1
		goto h
	}
	Y = cc
	Z = b + 64 + cc<<2
bu:
	ij = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ij == 0 {
		aX = Y
		goto i
	}
	ik = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if ik != 0 {
		goto bv
	}
	aX = Y + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3 + 49574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b3 + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3 + 125401
	kD = m.G10
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_Format(m, kE, b3+124823, b+32)
	a = m.M
at:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b4 == 0 {
		goto j
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < h2 {
		goto j
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = h3
	if h3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b5 == 0 {
		goto o
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h4 {
		goto o
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = h5
	if h5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b6 == 0 {
		goto p
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < h6 {
		goto p
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = h7
	if h7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
p:
	h8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= h8 {
		goto au
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = h9
	if h9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	ia = m.G1
	Fn2025(m, ia+49491, 38, ia+2220)
	a = m.M
	aY = b
	aZ = b7
g:
	m.G0 = aY + 144
	return aZ
bi:
	cX = l2
	goto bj
bw:
	aX = Y + 2
	goto i
bx:
	aX = Y + 3
	goto i
k:
	if V == 0 {
		goto q
	}
	hO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hO {
		goto q
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hP
	if hP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	if W == 0 {
		goto r
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hQ {
		goto r
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hR
	if hR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	if X == 0 {
		goto s
	}
	hS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hS {
		goto s
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hT
	if hT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+64))
	if b0 == 0 {
		goto t
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hU {
		goto t
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hV
	if hV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if b1 == 0 {
		goto u
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hW {
		goto u
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hX
	if hX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if b2 == 0 {
		goto v
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hY {
		goto v
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hZ
	if hZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
v:
	h0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= h0 {
		aY = w
		aZ = at
		goto g
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = h1
	if h1 != 0 {
		aY = w
		aZ = at
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aY = w
	aZ = at
	goto g
av:
	hM = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hM {
		V = bV
		W = bX
		w = b
		at = bY
		X = bZ
		goto k
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hN
	if hN != 0 {
		V = bV
		W = bX
		w = b
		at = bY
		X = bZ
		goto k
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	V = bV
	W = bX
	w = b
	at = bY
	X = bZ
	goto k
b:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bT == 0 {
		goto w
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hH {
		goto w
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hI
	if hI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
w:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bU == 0 {
		goto x
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hJ {
		goto x
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hK
	if hK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
x:
	hL = m.G1
	Fn2025(m, hL+49491, G, hL+2220)
	a = m.M
	cV = 0
	if t == cV {
		V = s
		W = u
		w = b
		at = cV
		X = v
		goto k
	}
	bV = s
	bW = t
	bX = u
	bY = cV
	bZ = v
	goto av
y:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bS == 0 {
		goto z
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hD {
		goto z
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hE
	if hE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
z:
	if ar == 0 {
		s = an
		t = ao
		u = ap
		v = aq
		G = as
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hF {
		s = an
		t = ao
		u = ap
		v = aq
		G = as
		goto b
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hG
	if hG != 0 {
		s = an
		t = ao
		u = ap
		v = aq
		G = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	s = an
	t = ao
	u = ap
	v = aq
	G = as
	goto b
a:
	hC = 0
	an = hC
	ao = hC
	ap = g
	aq = d
	ar = h
	as = i
	goto y
aw:
	iz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iA = m.G43
	if iz == iA {
		goto by
	}
	aa = 0
	av = y
	dp = b + 100
	dq = -2147483648
bz:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	c = Fn2028(m, av, dp, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	if aa == dr {
		goto A
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ds {
		goto A
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dt
	if dt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	du = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < du {
		goto ax
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dv
	if dv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dw
	dx = 61
	if c != 0 {
		goto bA
	}
	g = 0
	h = dw
	i = dx
	goto a
bB:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto ay
	}
	iw = m.G11
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = m.Env.PyErr_GivenExceptionMatches(m, dj, ix)
	a = m.M
	if iy != 0 {
		goto bC
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cf
	g = cf
	h = cf
	i = 61
	goto a
bD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 + 49574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4 + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4 + 125401
	it = m.G10
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, a4+124823, b)
	a = m.M
	goto j
h:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
bE:
	dh = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[26])))
	ce = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[27])))
	is = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, ir, ce, is)
	a = m.M
	if au == 0 {
		goto bB
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = di + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	y = au
	goto aw
as:
	if l2 < 1 {
		goto bD
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dc {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dc + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	in = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[25])))
	dd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dd {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dd + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	io = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < de {
		goto bI
	}
	ip = m.G5
	*(*int32)(unsafe.Add(a, uint32(ip))) = de + 1
bI:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = df
	d = df
	e = a3
	goto h
bm:
	c1 = l2
	goto bn
bv:
	il = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if il == 0 {
		goto bw
	}
	im = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if im == 0 {
		goto bx
	}
	db = Y + 4
	if db != 1 {
		Y = db
		Z = Z + 16
		goto bu
	}
	d = a2
	e = a1
	goto h
ay:
	cg = Fn2032(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cg
	if cg != 0 {
		y = cg
		goto aw
	}
	dk = 0
	g = dk
	h = dk
	i = 61
	goto a
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
by:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dl {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dl + 1
bJ:
	dm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dm {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dm + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dn {
		goto az
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = do
	if do != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
az:
	aa = ch
	av = a5
	dp = b + 96
	dq = 1
	goto bz
bA:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		dz = ci
		goto bL
	}
	dy = ci + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	dz = dy
bL:
	iB = m.G31
	if c == iB {
		goto aA
	}
	iC = m.G30
	if c == iC {
		goto aA
	}
	iD = m.G5
	if c != iD {
		goto bM
	}
aA:
	iE = m.G31
	dC = base.B2i32(c != iE)
	cj = dz
bN:
	if 1073741823 < cj {
		goto aB
	}
	dD = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if dC != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iG = m.G17
	if ck != iG {
		goto bP
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		r = c
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
	r = c
aC:
	hq = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kz
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	kA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hr = 31
	hs = *(*int32)(unsafe.Add(a, uint32(r)+16))
	al = Fn2138(m, b+96, 3, kA+hr, hs<<25>>(uint(hr)%32)+int32(uint32(hs)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
	ht = 62
	if al == 0 {
		g = c
		h = r
		i = ht
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hu {
		goto aD
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hv
	if hv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	kB = m.G6
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	am = Fn2028(m, kC, b+80, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	hw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hw {
		goto aE
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hx
	if hx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aE:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hy
	if am == hy {
		g = c
		h = cU
		i = ht
		goto a
	}
	bR = 0
	Fn2062(m, am, bR, bR, bR)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hz {
		goto aF
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hA
	if hA != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aF:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hB
	s = bR
	t = hB
	u = c
	v = d
	G = 62
	goto b
bM:
	dA = 0
	dB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dB < dA {
		g = c
		h = dA
		i = dx
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)))
	dC = base.B2i32(dB == 0)
	cj = iF
	goto bN
bO:
	a7 = b + 100
	a8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	cl = iS
bQ:
	H = *(*int32)(unsafe.Add(a, uint32(cl)))
	if H == 0 {
		goto bR
	}
	iT = m.G5
	if H != iT {
		goto bS
	}
bR:
	dF = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if dF != 0 {
		cl = dF
		goto bQ
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	ab = cm
bT:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	dJ = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[26])))
	co = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[30])))
	iW = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iV, co, iW)
	a = m.M
	if aw == dI {
		goto bU
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dK {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dK + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	z = aw
bW:
	i0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i1 = m.G43
	if i0 == i1 {
		goto bX
	}
	ax = z
	dQ = -2147483647
	ac = 0
	dR = a7
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	f = Fn2028(m, ax, dR, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	if ac == 0 {
		goto B
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dS {
		goto B
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dT
	if dT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		goto aG
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aG:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dW
	if f == dW {
		goto bZ
	}
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dX
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == dX {
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dY {
		goto C
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dZ
	if dZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
C:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d0
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bc == d0 {
		goto D
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d1 {
		goto D
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = d2
	if d2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
D:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	if ab == d3 {
		goto E
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d4 {
		goto E
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d5
	if d5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	i2 = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < d6 {
		goto b0
	}
	i3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i3))) = d6 + 1
b0:
	d7 = m.G5
	if c != d7 {
		af = d7
		goto aH
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d8
	d9 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[26])))
	cq = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[31])))
	i5 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, i4, cq, i5)
	a = m.M
	if ay == d8 {
		goto b1
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ea {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ea + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	C = ay
b3:
	j5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j6 = m.G43
	if j5 == j6 {
		goto b4
	}
	fN = -2147483647
	ae = 0
	aN = C
	fO = a7
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	cI = Fn2028(m, aN, fO, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cI
	if ae == 0 {
		goto F
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fP {
		goto F
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fQ
	if fQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fR {
		goto aI
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fS
	if fS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fT = m.G5
	if cI != 0 {
		goto b6
	}
	s = fT
	t = f
	u = fT
	v = d
	G = 79
	goto b
bP:
	iH = m.G36
	if ck != iH {
		goto b7
	}
	iI = m.G36
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+44))
	iK = m.T0[iJ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	a6 = iK
aJ:
	if a6 != 0 {
		r = a6
		goto aC
	}
	g = c
	h = 0
	i = 62
	goto a
b7:
	iL = m.G35
	if ck == iL {
		iM = m.G35
		iN = *(*int32)(unsafe.Add(a, uint32(iM)+44))
		iO = m.T0[iN].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		a6 = iO
		goto aJ
	}
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[32])))
	iR = m.Env.PyObject_Format(m, c, iQ)
	a = m.M
	a6 = iR
	goto aJ
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dG {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dG + 1
b8:
	cn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	dH = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dH {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dH + 1
b9:
	iU = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	ab = iU
	goto bT
aH:
	ka = m.G31
	if d == ka {
		goto aK
	}
	kb = m.G30
	if d == kb {
		goto aK
	}
	kc = m.G5
	if d != kc {
		goto ca
	}
aK:
	kd = m.G31
	fY = base.B2i32(d == kd)
cb:
	if fY == 0 {
		goto cc
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fZ {
		D = d
		goto cd
	}
	f0 = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f0
	f1 = d
	cJ = f0
ce:
	if 1073741823 < cJ {
		goto aL
	}
	f2 = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f2
	if f2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	D = f1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f3 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f3 + 1
cf:
	ag = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	f4 = 83
	if ag != 0 {
		goto cg
	}
	aS = D
	U = f
	bz = f4
G:
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	if U == bA {
		goto H
	}
	gs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gs {
		goto H
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gt
	if gt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gu
	bB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bB == gu {
		goto I
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gv {
		goto I
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gw
	if gw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
I:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bC == 0 {
		goto J
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gx {
		goto J
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gy
	if gy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
J:
	gz = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	o = *(*int32)(unsafe.Add(a, uint32(gz)))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(gz))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
	if o == bD {
		goto ch
	}
	ko = m.G5
	if o != ko {
		goto ci
	}
ch:
	if o == 0 {
		goto K
	}
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gA {
		goto K
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gB
	if gB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	gE = 0
	p = gE
	cR = bD
	q = gE
cj:
	Fn2026(m, ai, b+120, b+124, b+128)
	a = m.M
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gF
	gG = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[26])))
	cS = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[33])))
	kq = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cS, kq)
	a = m.M
	if aU == gF {
		goto ck
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gH {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gH + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	F = aU
cm:
	ku = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kv = m.G43
	if ku == kv {
		goto cn
	}
	aj = 0
	aV = F
	gN = a7
	gO = -2147483647
co:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	aW = Fn2028(m, aV, gN, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	if aj == 0 {
		goto L
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto L
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gR {
		goto aM
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gS
	if gS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aM:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gT
	if aW == gT {
		goto M
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gU {
		goto aN
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gV
	if gV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aN:
	gW = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = cR
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gX
	if bG == gX {
		goto N
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gY {
		goto N
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gZ
	if gZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
N:
	if q == 0 {
		goto O
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g0 {
		goto O
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g1
	if g1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	if p == 0 {
		goto P
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g2 {
		goto P
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g3
	if g3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bI == 0 {
		goto aO
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if kw == ak {
		goto aO
	}
	kx = m.Env.PyException_SetTraceback(m, bI, ak)
	a = m.M
aO:
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = bI
	if bJ == 0 {
		goto Q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g4 {
		goto Q
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g5
	if g5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
Q:
	if bH == 0 {
		goto R
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < g6 {
		goto R
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = g7
	if g7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
R:
	if ak == 0 {
		goto S
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < g8 {
		goto S
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = g9
	if g9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
S:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	an = af
	ao = f
	ap = c
	aq = aS
	ar = bK
	as = bz
	goto y
e:
	fC = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(fC)))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(fC))) = j4
	bt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bs == 0 {
		goto T
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fD {
		goto T
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fE
	if fE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
T:
	if bu == 0 {
		goto U
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fF {
		goto U
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fG
	if fG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
U:
	aM = 0
	if bt == aM {
		g = c
		h = aM
		i = B
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fH {
		g = c
		h = aM
		i = B
		goto a
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fI
	if fI != 0 {
		g = c
		h = aM
		i = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	g = c
	h = aM
	i = B
	goto a
l:
	aI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	if S == bn {
		goto V
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e8 {
		goto V
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e9
	if e9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	if R == 0 {
		goto W
	}
	fa = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fa {
		goto W
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fb
	if fb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	if Q == 0 {
		goto X
	}
	fc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fc {
		goto X
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fd
	if fd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	if P == 0 {
		goto Y
	}
	fe = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fe {
		goto Y
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ff
	if ff != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	fg = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	n = *(*int32)(unsafe.Add(a, uint32(fg)))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(fg))) = cE
	if n == cE {
		goto cp
	}
	j1 = m.G5
	if n != j1 {
		goto cq
	}
cp:
	if n == 0 {
		goto Z
	}
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fh {
		goto Z
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fi
	if fi != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	fl = 0
	aK = fl
	aL = fl
	fm = cE
cr:
	Fn2026(m, aI, b+92, b+88, b+84)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fn {
		goto aP
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fo
	if fo != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	fp = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fm
	if bo == 0 {
		goto aa
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fq {
		goto aa
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fr
	if fr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aa:
	if aL == 0 {
		goto ab
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fs {
		goto ab
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ft
	if ft != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ab:
	if aK == 0 {
		goto ac
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fu {
		goto ac
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fv
	if fv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bq == 0 {
		goto aQ
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	if j2 == ad {
		goto aQ
	}
	j3 = m.Env.PyException_SetTraceback(m, bq, ad)
	a = m.M
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	*(*int32)(unsafe.Add(a, uint32(aI)+88)) = bq
	if br == 0 {
		goto ad
	}
	fw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fw {
		goto ad
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fx
	if fx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ad:
	if bp == 0 {
		goto ae
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fy {
		goto ae
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fz
	if fz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ae:
	if ad == 0 {
		goto af
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fA {
		goto af
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fB
	if fB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
af:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH
	B = bm
	goto e
f:
	P = 0
	Q = aE
	R = aF
	bm = aG
	S = aH
	goto l
c:
	e7 = 0
	aE = N
	aF = e7
	aG = O
	aH = e7
	goto f
aR:
	N = 0
	O = 67
	goto c
aS:
	e6 = 0
	aE = e6
	aF = e6
	aG = ex
	aH = bg
	goto f
aT:
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
	N = 0
	O = e5
	goto c
ag:
	cC = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	eN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	jX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eP = 25
	eQ = 31
	eR = 2
	eS = 7
	aC = Fn2138(m, b+96, 5, jX+jY+63, eO<<(uint(eP)%32)>>(uint(eQ)%32)+int32(uint32(eO)>>(uint(eR)%32))&eS|(eN<<(uint(eP)%32)>>(uint(eQ)%32)+int32(uint32(eN)>>(uint(eR)%32))&eS))
	a = m.M
	if aC != 0 {
		goto cs
	}
	aE = l
	aF = k
	aG = ex
	aH = bg
	goto f
ah:
	cA = 73
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[37])))
	aA = m.Env.PyUnicode_Concat(m, jR, L)
	a = m.M
	if aA != 0 {
		goto ct
	}
	eE = 0
	aE = eE
	aF = eE
	aG = cA
	aH = L
	goto f
b1:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aU
	}
	jN = m.G11
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_GivenExceptionMatches(m, eB, jO)
	a = m.M
	if jP != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eC = m.G5
	s = eC
	t = f
	u = eC
	v = d
	G = 79
	goto b
d:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cr
	be = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if be == cr {
		goto ai
	}
	ed = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ed {
		goto ai
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ee
	if ee != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ai:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(a8)+88))
	i6 = m.G3
	bf = 65
	if eg == ef {
		B = bf
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	A = *(*int32)(unsafe.Add(a, uint32(i6)))
	if I == A {
		goto aj
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(i7)+84))
	if eh&67108864 == 0 {
		goto cv
	}
	i8 = Fn2033(m, I, A)
	a = m.M
	cv = i8
aV:
	if cv == 0 {
		B = bf
		goto e
	}
aj:
	em = m.G1
	Fn2025(m, em+49491, 65, em+2220)
	a = m.M
	Fn2026(m, a8, b+140, b+136, b+132)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = en + 1
cw:
	eo = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[26])))
	cw = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[38])))
	jh = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cw, jh)
	a = m.M
	if az == 0 {
		goto cx
	}
	ep = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ep {
		K = az
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ep + 1
	K = az
aW:
	es = 0
	et = m.Env.PySequence_Contains(m, K, e)
	a = m.M
	if es <= et {
		goto cy
	}
	eu = 0
	P = K
	Q = es
	R = eu
	bm = 67
	S = eu
	goto l
bU:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto cz
	}
	iX = m.G11
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_GivenExceptionMatches(m, dL, iY)
	a = m.M
	if iZ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	cp = Fn2032(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	if cp == 0 {
		goto d
	}
	z = cp
	goto bW
bX:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dM {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dM + 1
cA:
	dN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dN {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dN + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dO {
		goto aX
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	if dP != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aX:
	ax = ba
	dQ = 2
	ac = a9
	dR = b + 96
	goto bY
bZ:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bd == 0 {
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eb {
		goto d
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ec
	if ec != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto d
cv:
	i9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+84))
	if -1 < ja {
		goto m
	}
	if -1 < eh {
		goto m
	}
	jb = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if jb&1073741824 == 0 {
		goto m
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if jc&64 == 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if cs == 0 {
		goto cC
	}
	ei = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if ei < 1 {
		B = bf
		goto e
	}
	ej = ei
	ct = cs + 16
cD:
	jd = *(*int32)(unsafe.Add(a, uint32(ct)))
	if jd == A {
		goto aj
	}
	ek = ej + -1
	if ek == 0 {
		B = bf
		goto e
	}
	ej = ek
	ct = ct + 4
	goto cD
m:
	jf = m.Env.PyErr_GivenExceptionMatches(m, I, A)
	a = m.M
	cv = jf
	goto aV
cC:
	cu = I
cE:
	if cu == 0 {
		goto cF
	}
	el = *(*int32)(unsafe.Add(a, uint32(cu)+128))
	if el != A {
		cu = el
		goto cE
	}
	goto aj
cF:
	je = m.G14
	cv = base.B2i32(A == je)
	goto aV
cx:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto cG
	}
	ji = m.G11
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, eq, jj)
	a = m.M
	if jk == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	er = Fn2032(m, cw)
	a = m.M
	if er == 0 {
		goto aR
	}
	K = er
	goto aW
cy:
	ev = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ev {
		goto aY
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ew
	if ew != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aY:
	if et != 1 {
		goto cH
	}
	jl = m.G1
	bg = 0
	ex = 69
	bh = m.Env.PyObject_Repr(m, e)
	a = m.M
	if bh == bg {
		goto aS
	}
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[32])))
	jn = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	jo = m.G17
	if jn == jo {
		k = bh
		goto cI
	}
	ey = Fn2137(m, bh, jm)
	a = m.M
	if ey == 0 {
		goto aS
	}
	k = ey
cI:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jp = m.G17
	if cx != jp {
		goto cJ
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		l = e
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ez + 1
	l = e
	goto ag
cH:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jB = m.G17
	if cy != jB {
		goto cK
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eA {
		L = e
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eA + 1
	L = e
	goto ah
cJ:
	jq = m.G36
	if cx != jq {
		goto cL
	}
	jr = m.G36
	js = *(*int32)(unsafe.Add(a, uint32(jr)+44))
	jt = m.T0[js].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bi = jt
aZ:
	if bi != 0 {
		l = bi
		goto ag
	}
	aE = 0
	aF = k
	aG = 70
	aH = bg
	goto f
cL:
	ju = m.G35
	if cx == ju {
		jv = m.G35
		jw = *(*int32)(unsafe.Add(a, uint32(jv)+44))
		jx = m.T0[jw].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bi = jx
		goto aZ
	}
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[32])))
	jA = m.Env.PyObject_Format(m, e, jz)
	a = m.M
	bi = jA
	goto aZ
cK:
	jC = m.G36
	if cy != jC {
		goto cM
	}
	jD = m.G36
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+44))
	jF = m.T0[jE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bj = jF
a0:
	if bj != 0 {
		L = bj
		goto ah
	}
	N = 0
	O = 73
	goto c
cM:
	jG = m.G35
	if cy == jG {
		jH = m.G35
		jI = *(*int32)(unsafe.Add(a, uint32(jH)+44))
		jJ = m.T0[jI].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bj = jJ
		goto a0
	}
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[32])))
	jM = m.Env.PyObject_Format(m, e, jL)
	a = m.M
	bj = jM
	goto a0
aU:
	cz = Fn2032(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	eD = m.G5
	if cz != 0 {
		C = cz
		goto b3
	}
	s = eD
	t = f
	u = eD
	v = d
	G = 79
	goto b
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
ct:
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eF {
		goto a1
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eG
	if eG != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a1:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	jS = m.G48
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	aB = Fn2028(m, jT, b+100, -2147483647)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eI {
		goto a2
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eJ
	if eJ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a2:
	if aB == 0 {
		N = eH
		O = cA
		goto c
	}
	bk = 0
	Fn2062(m, aB, bk, bk, J)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eK {
		N = bk
		O = cA
		goto c
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eL
	eM = 73
	cB = 0
	if eL != 0 {
		P = cB
		Q = bk
		R = cB
		bm = eM
		S = cB
		goto l
	}
	e4 = aB
	e5 = eM
	goto aT
cs:
	eT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eT {
		goto a3
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eU
	if eU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a3:
	eV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eV {
		goto a4
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eW
	if eW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a4:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	jZ = m.G48
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	aD = Fn2028(m, j0, b+80, -2147483647)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eY {
		goto a5
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eZ
	if eZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a5:
	e0 = 68
	if aD == 0 {
		N = eX
		O = e0
		goto c
	}
	bl = 0
	Fn2062(m, aD, bl, bl, J)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e1 {
		N = bl
		O = e0
		goto c
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e2
	e3 = 68
	cD = 0
	if e2 != 0 {
		P = cD
		Q = bl
		R = cD
		bm = e3
		S = cD
		goto l
	}
	e4 = aD
	e5 = e3
	goto aT
cq:
	cF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fj {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fj + 1
cN:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aJ != 0 {
		goto cO
	}
	cG = 0
a6:
	aK = cG
	aL = cF
	fm = n
	goto cr
cO:
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fk {
		cG = aJ
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fk + 1
	cG = aJ
	goto a6
b4:
	bv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fJ + 1
cP:
	fK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fK {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fK + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bw
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fL {
		goto a7
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fM
	if fM != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a7:
	fN = 2
	ae = bv
	aN = bw
	fO = b + 96
	goto b5
b6:
	j7 = m.G5
	fU = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < fU {
		goto a8
	}
	j8 = m.G5
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = fV
	if fV != 0 {
		goto a8
	}
	j9 = m.G5
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	af = cI
	goto aH
n:
	an = af
	ao = f
	ap = c
	aq = bP
	ar = bQ
	as = 85
	goto y
ca:
	fW = 0
	fX = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if fW <= fX {
		fY = fX
		goto cb
	}
	aS = d
	U = fW
	bz = 82
	goto G
cc:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		aS = d
		U = 0
		bz = 82
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(T)))
	if aO < 1073741824 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
ak:
	ke = *(*int32)(unsafe.Add(a, uint32(d)))
	f1 = T
	cJ = ke
	goto ce
cR:
	*(*int32)(unsafe.Add(a, uint32(T))) = aO + 1
	if aO == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	if aO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto ak
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iq
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	cK = m.Env.PyObject_VectorcallMethod(m, kg, b+96, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto a9
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f6
	if f6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a9:
	f7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f7 {
		goto ba
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f8
	if f8 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ba:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cL
	if cK == cL {
		aS = D
		U = cL
		bz = f4
		goto G
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cM
	f9 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[26])))
	cN = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[33])))
	ki = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, kh, cN, ki)
	a = m.M
	if aP == cM {
		goto cS
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ga {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ga + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	E = aP
cU:
	km = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kn = m.G43
	if km == kn {
		goto cV
	}
	ah = 0
	aQ = E
	gh = -2147483647
	gi = a7
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	aR = Fn2028(m, aQ, gi, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	if ah == 0 {
		goto al
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gj {
		goto al
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gk
	if gk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
al:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gm {
		goto bb
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gn
	if gn != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bb:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gp
	if aR == gp {
		bP = D
		bQ = gl
		goto n
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gq {
		goto bc
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gr
	if gr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	bV = af
	bW = f
	bX = c
	bY = cK
	bZ = D
	goto av
cS:
	gb = m.Env.PyErr_Occurred(m)
	a = m.M
	if gb == 0 {
		goto bd
	}
	kj = m.G11
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, gb, kk)
	a = m.M
	if kl != 0 {
		goto cX
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gc
	bP = D
	bQ = gc
	goto n
bd:
	cO = Fn2032(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cO
	if cO != 0 {
		E = cO
		goto cU
	}
	bP = D
	bQ = 0
	goto n
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
cV:
	bx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gd {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gd + 1
cY:
	ge = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ge {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ge + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = by
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		goto be
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gg
	if gg != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
be:
	ah = bx
	aQ = by
	gh = 2
	gi = b + 96
	goto cW
ci:
	cP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gC {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gC + 1
c0:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aT != 0 {
		goto c1
	}
	cQ = 0
bf:
	p = cQ
	cR = o
	q = cP
	goto cj
c1:
	gD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gD {
		cQ = aT
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gD + 1
	cQ = aT
	goto bf
M:
	ha = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = cR
	if bL == 0 {
		goto am
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hb {
		goto am
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hc
	if hc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
am:
	if q == 0 {
		goto an
	}
	hd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hd {
		goto an
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = he
	if he != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	if p == 0 {
		goto ao
	}
	hf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hf {
		goto ao
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hg
	if hg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bM == 0 {
		goto ap
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hh {
		goto ap
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hi
	if hi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ap:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hj
	bN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bN == hj {
		goto aq
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hk {
		goto aq
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hl
	if hl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aq:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hm
	bO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bO == hm {
		goto ar
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hn {
		goto ar
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ho
	if ho != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ar:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hp
	bP = aS
	bQ = hp
	goto n
ck:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto bg
	}
	kr = m.G11
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, gI, ks)
	a = m.M
	if kt != 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto M
bg:
	cT = Fn2032(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cT
	if cT == 0 {
		goto M
	}
	F = cT
	goto cm
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
cn:
	bE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gJ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gJ + 1
c3:
	gK = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gK {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = gK + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	gL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gL {
		goto bh
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gM
	if gM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bh:
	aj = bE
	aV = bF
	gN = b + 96
	gO = 2
	goto co
}
func Fn5197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bQ, b, ar, as, S, T, at, U, au, V, av, bR, bS, aw, y int32
	var ax, z, bT, W, bU, A, ay, X, Y, az, Z, aA, B, aB, r, bV int32
	var aC, aD, bW, bX, bY, e, aa, ab, aE, s, bZ, ac, i, b0, aF, ad int32
	var aG, ae, aH, b1, j, k, l, b2, aI, b3, aJ, b4, b5, d, aK, aL int32
	var aM, aN, b6, b7, b8, b9, c, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, ca, cb, p, q, aZ, a0, af, ag, a1, a2, f, n, C, D int32
	var a3, ah, a4, a5, a6, a7, ai, cc, cd, ce, aj, cf, t, a8, a9, u int32
	var cg, ch, g, ci, cj, ak, al, ba, bb, bc, bd, v, be, bf, am, ck int32
	var cl, w, bg, bh, cm, bi, bj, o, an, bk, E, bl, bm, F, bn, bo int32
	var G, bp, bq, br, bs, bt, ao, bu, bv, ap, bw, bx, aq, by, bz, H int32
	var I, bA, bB, h, J, bC, bD, K, bE, bF, L, bG, bH, bI, N, cn int32
	var co, cp, O, bJ, bK, P, bL, bM, Q, bN, bO, bP, x int32
	var cq, cr int64
	_, _, _ = bV, bY, cp
	R = 0
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ar = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == R {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 94566
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30796
	bV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	aC = r + 6360
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto O
	}
	aD = 3
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, r+124823, b)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if P == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	bP = m.G1
	Fn5133(m, bP+94520, 67, bP+2109)
	a = m.M
	x = 0
d:
	m.G0 = b + 112
	return x
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 94566
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 30796
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, N+124823, b+32)
	a = m.M
	goto f
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aE = b + 68
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ac = bZ
Q:
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	if i == 0 {
		goto R
	}
	b0 = m.G5
	if i != b0 {
		goto S
	}
R:
	aF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aF != 0 {
		ac = aF
		goto Q
	}
	ad = 0
	j = ad
	k = ad
	l = ad
T:
	b2 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[42])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aJ == 0 {
		goto U
	}
	b4 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, ab, aI)
	a = m.M
	d = b4
V:
	if d == 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	if aM == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN == 0 {
		goto y
	}
	b6 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = b6
z:
	if c == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	if j == aQ {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G43
	if ca != cb {
		f = aX
		n = c
		C = -2147483648
		D = aE
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ + 1
X:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a0 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	af = 1
	ag = b + 64
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		f = p
		n = q
		C = af
		D = ag
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		f = p
		n = q
		C = af
		D = ag
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = p
	n = q
	C = af
	D = ag
l:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ah = Fn5126(m, n, D, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if f == a3 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ah != 0 {
		goto Z
	}
	an = c
	bk = 90
aa:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	br = m.G1
	Fn5133(m, br+94520, bk, br+2109)
	a = m.M
	bs = 0
	if an != 0 {
		H = an
		I = bs
		goto C
	}
	h = bs
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto r
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		x = h
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		x = h
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		x = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = h
	goto d
s:
	switch l2 + -2 {
	case 0:
		X = R
		goto D
	case 1:
		goto ab
	default:
		goto L
	}
t:
	bR = m.G1
	bS = Fn5180(m, l3, l1+l2<<2, b+64, b+88, l2, S, bR+94566)
	a = m.M
	if bS < 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw != 0 {
		z = aw
		goto ac
	}
	y = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = y
ac:
	if 1 < uint32(l2) {
		e = z
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if bT == 0 {
		bI = l2
		goto w
	}
	W = l2 + 1
	if W == 2 {
		e = z
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+88+W<<2)))
	if bU == 0 {
		bI = W
		goto w
	}
	e = z
	goto b
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto t
v:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	goto u
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto v
D:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	if X != 0 {
		e = X
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(as)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	e = B
	goto b
ab:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ay + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	X = A
	goto D
M:
	aC = r + 7330
	goto N
O:
	aD = 2
	goto P
S:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
al:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
am:
	b1 = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = ae
	k = i
	l = b1
	goto T
U:
	b5 = m.Env.PyObject_GetAttr(m, ab, aI)
	a = m.M
	d = b5
	goto V
C:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		h = I
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		h = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	h = I
	goto e
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	H = c
	I = ah
	goto C
an:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
ao:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
E:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
F:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	by = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	Fn5202(m, s, j, k, l)
	a = m.M
	h = e
	goto e
x:
	Fn5114(m, d)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	cc = m.G54
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = Fn5200(m, s, cd)
	a = m.M
	if ce != 0 {
		goto ap
	}
	o = 83
a:
	Fn5202(m, s, j, k, l)
	a = m.M
	an = ai
	bk = o
	goto aa
y:
	if aL == 0 {
		goto aq
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if b7 != 0 {
		b8 = Fn5198(m, d, aa)
		a = m.M
		c = b8
		goto z
	}
aq:
	b9 = Fn5199(m, d, aa)
	a = m.M
	c = b9
	goto z
ap:
	aj = m.G1
	Fn5133(m, aj+94520, 83, aj+2109)
	a = m.M
	Fn5201(m, s, b+104, b+108, b+100)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[43])))
	t = Fn5124(m, cf)
	a = m.M
	if t == 0 {
		o = 85
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if e != t {
		goto an
	}
	u = 86
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[44])))
	g = Fn5124(m, ch)
	a = m.M
	if g == 0 {
		o = u
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = m.G43
	if ci == cj {
		goto ar
	}
	v = g
	be = -2147483647
	bf = aE
	am = 0
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	w = Fn5126(m, v, bf, be)
	a = m.M
	Fn5114(m, am)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if w == 0 {
		o = u
		goto a
	}
	cm = m.G5
	Fn5185(m, w, cm)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		o = u
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		o = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = u
	goto a
ar:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ba + 1
at:
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bb {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bb + 1
au:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	v = ak
	be = 2
	bf = b + 64
	am = al
	goto as
}
func Fn11285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, hg, b, ax, bb, bc, cb, bd, cc, be, cd, bf, ce, bg, cf, bh int32
	var cg, bi, ch, hh, hi, ci, hj, cj, hk, ck, W, cl, hl, cm, hm, cn int32
	var X, co, hn, cp, ho, cq, Y, hp, bj, hq, bk, hr, bl, hs, bm, ay int32
	var cr, cs, az, ct, cu, cv, aA, cw, bn, bo, bp, bq, cx, br, cy, bs int32
	var cz, bt, cA, ht, cB, hu, cC, bu, hv, cD, hw, cE, bv, hx, cF, hy int32
	var cG, aj, hz, cH, cI, hA, hB, hC, C, t, u, hD, g, aB, c, bw int32
	var v, hE, hF, hG, cJ, cK, cL, aC, bx, hH, hI, hJ, cM, cN, hK, hL int32
	var i, cO, cP, cQ, cR, cS, hM, hN, cT, ak, cU, by, cV, cW, cX, bz int32
	var cY, cZ, bA, c0, hO, bB, hP, al, c1, c2, hQ, hR, hS, c3, p, hT int32
	var c4, hU, c5, hV, hW, l, aD, c6, c7, hX, hY, aE, aF, c8, c9, da int32
	var db, Z, am, dc, dd, aa, de, df, bC, dg, dh, hZ, di, h0, dj, h1 int32
	var h2, D, bD, h3, h4, h5, dk, dl, dm, dn, an, h6, bE, E, h7, do int32
	var bF, dp, bG, dq, h8, F, h, j, dr, ds, h9, ia, w, dt, du, dv int32
	var ib, dw, ic, dx, id, ie, n, ig, ih, ii, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, bH, dL, dM, G, dN, ij, aG, H, x int32
	var ik, dO, il, im, in, io, ip, bI, dP, bJ, dQ, iq, dR, bK, dS, ir int32
	var is, bL, bM, dT, it, dU, iu, iv, I, dV, iw, ix, iy, iz, q, r int32
	var dW, aH, dX, dY, dZ, d0, ao, d1, d2, d3, d4, aI, d5, d6, d7, aJ int32
	var d8, d9, ea, aK, eb, ec, ed, aL, ee, ef, eg, eh, ei, ej, ek, iA int32
	var el, iB, em, iC, iD, J, en, bN, iE, iF, eo, ep, eq, K, iG, bO int32
	var L, iH, er, bP, es, bQ, et, iI, N, O, P, eu, aM, iJ, iK, ab int32
	var ev, ew, ex, iL, ey, iM, ez, iN, iO, y, iP, iQ, iR, bR, o, ap int32
	var ac, eA, ad, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, aq int32
	var aN, eN, iS, iT, z, iU, eO, iV, eP, iW, iX, ae, eQ, eR, iY, eS int32
	var eT, ar, bS, eU, iZ, eV, i0, i1, Q, eW, eX, i2, i3, i4, i5, eY int32
	var eZ, i6, bT, i7, i8, i9, e0, ja, e1, jb, jc, e2, e3, e4, bU, jd int32
	var je, R, e5, e6, e7, jf, e8, jg, e9, jh, ji, fa, bV, fb, fc, fd int32
	var jj, fe, jk, ff, jl, jm, fg, fh, jn, fi, jo, fj, jp, jq, jr, js int32
	var fk, fl, fm, jt, ju, fn, as, fo, fp, fq, fr, fs, jv, ft, jw, fu int32
	var jx, jy, fv, fw, fx, jz, jA, A, jB, fy, jC, fz, jD, jE, s, bW int32
	var fA, fB, jF, jG, af, at, fC, fD, bX, bY, fE, fF, S, aO, aP, aQ int32
	var fG, jH, jI, fH, fI, ag, jJ, fJ, jK, fK, jL, jM, fL, bZ, fM, fN int32
	var fO, fP, fQ, fR, jN, fS, jO, jP, fT, fU, fV, fW, fX, jQ, fY, jR int32
	var jS, fZ, f0, jT, f1, jU, f2, jV, jW, jX, jY, f3, f4, jZ, f5, j0 int32
	var f6, j1, j2, j3, j4, f7, b0, j5, f8, j6, f9, j7, j8, T, ga, gb int32
	var j9, ka, gc, kb, gd, kc, kd, k, ge, gf, ke, kf, gg, au, gh, b1 int32
	var gi, gj, gk, b2, gl, gm, kg, gn, kh, gp, ki, kj, U, gq, b3, kk int32
	var gr, kl, gs, km, kn, V, b4, ko, gt, gu, gv, gw, gx, gy, gz, b5 int32
	var b6, b7, b8, b9, aR, gA, gB, d, e, f, aS, gC, gD, gE, gF, av int32
	var B, aT, gG, gH, gI, gJ, aU, gK, gL, gM, ah, aV, gN, gO, aW, gP int32
	var gQ, aX, gR, gS, aY, gT, gU, aZ, gV, gW, a0, gX, gY, a1, gZ, g0 int32
	var a2, a3, kp, kq, kr, a4, g1, g2, a5, g3, g4, a6, g5, g6, a7, g7 int32
	var g8, a8, g9, ha, a9, hb, hc, ba, hd, he, hf, aw int32
	var ca, ks, kt, ku, kv int64
	_, _, _ = hz, hC, kr
	ai = 0
	hg = m.G0
	b = hg - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ca
	ax = m.G1
	ks = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kv
	if l3 == ai {
		goto V
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bb < 0 {
		goto m
	}
	if bb == 0 {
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
		goto ac
	case 7:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 30796
	hz = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aV
	}
	cH = aj + 6360
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 4 {
		goto aX
	}
	cI = 7
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	hA = m.G10
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, aj+124823, b)
	a = m.M
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a5 == 0 {
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g3 {
		goto n
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g4
	if g4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a6 == 0 {
		goto o
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g5 {
		goto o
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = g6
	if g6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a7 == 0 {
		goto p
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g7 {
		goto p
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g8
	if g8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a8 == 0 {
		goto q
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g9 {
		goto q
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ha
	if ha != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a9 == 0 {
		goto r
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hb {
		goto r
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hc
	if hc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ba == 0 {
		goto s
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hd {
		goto s
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = he
	if he != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	hf = m.G1
	Fn11032(m, hf+100448, 778, hf+933)
	a = m.M
	aw = 0
g:
	m.G0 = b + 144
	return aw
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a4 == 0 {
		goto f
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g1 {
		goto f
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g2
	if g2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3 + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3 + 30796
	kp = m.G10
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_Format(m, kq, a3+124823, b+32)
	a = m.M
	goto m
b:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bw
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	if v != 0 {
		goto aZ
	}
	hE = m.G1
	hF = m.G6
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	m.Env.PyErr_SetString(m, hG, hE+55529)
	a = m.M
	d = 779
	e = 0
	f = bw
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS == 0 {
		goto t
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gC {
		goto t
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gD
	if gD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	if e == 0 {
		av = d
		B = f
		goto i
	}
	gE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gE {
		av = d
		B = f
		goto i
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gF
	if gF != 0 {
		av = d
		B = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	av = d
	B = f
i:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT == 0 {
		goto u
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gG {
		goto u
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gH
	if gH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	if B == 0 {
		goto v
	}
	gI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gI {
		goto v
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gJ
	if gJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto w
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gK {
		goto w
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gL
	if gL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
w:
	gM = m.G1
	Fn11032(m, gM+100448, av, gM+933)
	a = m.M
	ah = 0
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aV == 0 {
		goto x
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gN {
		goto x
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gO
	if gO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == 0 {
		goto y
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gP {
		goto y
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gQ
	if gQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
y:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto z
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gR {
		goto z
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gS
	if gS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		goto A
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gT {
		goto A
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gU
	if gU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto B
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gV {
		goto B
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gW
	if gW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		goto C
	}
	gX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gX {
		goto C
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gY
	if gY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a1 == 0 {
		aw = ah
		goto g
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gZ {
		aw = ah
		goto g
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = g0
	if g0 != 0 {
		aw = ah
		goto g
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aw = ah
	goto g
V:
	bm = 0
	switch l2 + -4 {
	case 0:
		bn = bm
		bo = ai
		bp = bm
		goto ae
	case 1:
		cu = ai
		cv = bm
		goto af
	case 2:
		cs = ai
		goto ag
	case 3:
		goto a0
	default:
		goto aU
	}
W:
	hh = m.G1
	hi = Fn11199(m, l3, l1+l2<<2, b+64, b+96, l2, bb, hh+104311)
	a = m.M
	if hi < 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ci != 0 {
		W = ci
		goto a1
	}
	hj = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < cj {
		goto a2
	}
	hk = m.G5
	*(*int32)(unsafe.Add(a, uint32(hk))) = cj + 1
a2:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	W = ck
a1:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cl != 0 {
		X = cl
		goto a3
	}
	hl = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < cm {
		goto a4
	}
	hm = m.G5
	*(*int32)(unsafe.Add(a, uint32(hm))) = cm + 1
a4:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	X = cn
a3:
	co = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if co != 0 {
		Y = co
		goto a5
	}
	hn = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < cp {
		goto a6
	}
	ho = m.G5
	*(*int32)(unsafe.Add(a, uint32(ho))) = cp + 1
a6:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cq
	Y = cq
a5:
	if 3 < uint32(l2) {
		C = W
		t = Y
		u = X
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if hp != 0 {
		goto a7
	}
	a2 = l2
	goto h
X:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ch {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ch + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	goto W
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cg + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	goto X
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cf {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cf + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	goto Y
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ce {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ce + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	goto Z
ab:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cd {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cd + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	goto aa
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cc {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cc + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	goto ab
aT:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cb {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cb + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	goto ac
a7:
	bj = l2 + 1
	if bj == 4 {
		C = W
		t = Y
		u = X
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b+96+bj<<2)))
	if hq == 0 {
		a2 = bj
		goto h
	}
	bk = l2 + 2
	if bk == 4 {
		C = W
		t = Y
		u = X
		goto b
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b+96+bk<<2)))
	if hr == 0 {
		a2 = bk
		goto h
	}
	bl = l2 + 3
	if bl == 4 {
		C = W
		t = Y
		u = X
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b+96+bl<<2)))
	if hs == 0 {
		a2 = bl
		goto h
	}
	C = W
	t = Y
	u = X
	goto b
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cx {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cx + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cy {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cy + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cz {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cz + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cA {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cA + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	if bn != 0 {
		bu = bn
		goto bj
	}
	ht = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < cB {
		goto bk
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = cB + 1
bk:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cC
	bu = cC
bj:
	if bp != 0 {
		bv = bp
		goto bl
	}
	hv = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < cD {
		goto bm
	}
	hw = m.G5
	*(*int32)(unsafe.Add(a, uint32(hw))) = cD + 1
bm:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	bv = cE
bl:
	if bo != 0 {
		C = bu
		t = bo
		u = bv
		goto b
	}
	hx = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < cF {
		goto bn
	}
	hy = m.G5
	*(*int32)(unsafe.Add(a, uint32(hy))) = cF + 1
bn:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
	C = bu
	t = cG
	u = bv
	goto b
af:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cw {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cw + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	bn = aA
	bo = cu
	bp = cv
	goto ae
ag:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ct {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ct + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	cu = cs
	cv = az
	goto af
a0:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cr {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cr + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	cs = ay
	goto ag
aV:
	cH = aj + 7330
	goto aW
aX:
	cI = 4
	goto aY
aZ:
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cJ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cJ + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cK = b + 68
	cL = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[50])))
	bx = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[51])))
	if bx != hH {
		goto bs
	}
	cM = 24
bt:
	cN = *(*int32)(unsafe.Add(a, uint32(aC+cM)))
	if cN == 0 {
		goto ah
	}
	hK = m.T0[cN].(func(*base.Module, int32, int32, int32, int32) int32)(m, aC, cK, -2147483646, 0)
	a = m.M
	i = hK
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	cR = 779
	if i != 0 {
		goto bv
	}
	d = cR
	e = 0
	f = cQ
	goto a
ah:
	hL = m.Env.PyObject_VectorcallDict(m, aC, cK, int32(-2147483646), int32(0))
	a = m.M
	i = hL
	goto bu
bs:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+85)))
	if hI&8 == 0 {
		goto ah
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	cM = hJ
	goto bt
bv:
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cS {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cS + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cT = 0
	ak = m.Env.PyObject_VectorcallMethod(m, hN, b+64, int32(-2147483645), cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto D
	}
	by = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		cW = by
		goto bx
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto D
	}
	cW = cV
bx:
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	if ak == bz {
		d = cR
		e = bz
		f = cT
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		goto aj
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aj:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bA
	c0 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[53])))
	bB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[54])))
	hP = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hO, bB, hP)
	a = m.M
	if al == bA {
		goto by
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c1 {
		p = al
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c1 + 1
	p = al
ak:
	hT = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[55])))
	hU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if c5 == 0 {
		goto bz
	}
	hV = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, p, c4)
	a = m.M
	l = hV
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	aD = 780
	if l != 0 {
		goto bB
	}
	d = aD
	e = p
	f = 0
	goto a
al:
	gB = 0
	d = 780
	e = gB
	f = gB
	goto a
by:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bC
	}
	hQ = m.G11
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, c2, hR)
	a = m.M
	if hS == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	c3 = Fn11053(m, bB)
	a = m.M
	if c3 == 0 {
		goto al
	}
	p = c3
	goto ak
bz:
	hW = m.Env.PyObject_GetAttr(m, p, c4)
	a = m.M
	l = hW
	goto bA
bB:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		goto am
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	hX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hY = m.G43
	if hX == hY {
		goto bD
	}
	Z = 0
	am = l
	dc = -2147483647
	dd = b + 68
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = Fn11037(m, am, dd, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	if Z == 0 {
		goto E
	}
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < de {
		goto E
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = df
	if df != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto an
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if aa != 0 {
		goto bF
	}
	d = aD
	e = 0
	f = bC
	goto a
bD:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c8 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c8 + 1
bG:
	c9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c9 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = c9 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	Z = aE
	am = aF
	dc = 2
	dd = b + 64
	goto bE
bF:
	hZ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[56])))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dj == 0 {
		goto bI
	}
	h1 = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, c, di)
	a = m.M
	D = h1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	if D != 0 {
		goto bK
	}
	d = aD
	e = 0
	f = bC
	goto a
bI:
	h2 = m.Env.PyObject_GetAttr(m, c, di)
	a = m.M
	D = h2
	goto bJ
bK:
	bD = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[57])))
	h5 = m.Env.PyObject_SetItem(m, D, h4, aa)
	a = m.M
	if h5 < bD {
		d = aD
		e = bD
		f = bD
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto ap
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bE = h6
bL:
	E = *(*int32)(unsafe.Add(a, uint32(bE)))
	if E == 0 {
		goto bM
	}
	h7 = m.G5
	if E != h7 {
		goto bN
	}
bM:
	do = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if do != 0 {
		bE = do
		goto bL
	}
	bF = 0
	F = bF
	h = bF
	j = bF
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dr + 1
bP:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	w = m.Env.PyObject_VectorcallMethod(m, ia, b+64, int32(-2147483647), ds)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	if w != 0 {
		goto bQ
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dv
j:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	dN = *(*int32)(unsafe.Add(a, uint32(an)+88))
	ij = m.G67
	aG = 782
	if dN == G {
		q = aG
		r = G
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ij)))
	if H == x {
		goto F
	}
	ik = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(ik)+84))
	if dO&67108864 == 0 {
		goto bR
	}
	il = Fn11051(m, H, x)
	a = m.M
	bL = il
as:
	if bL == 0 {
		q = aG
		r = G
		goto e
	}
F:
	bM = m.G1
	Fn11032(m, bM+100448, 782, bM+933)
	a = m.M
	Fn11033(m, an, b+140, b+132, b+136)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[56])))
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if dU == 0 {
		goto bS
	}
	iu = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, c, dT)
	a = m.M
	I = iu
bT:
	dV = 784
	if I == 0 {
		q = dV
		r = G
		goto e
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[59])))
	iy = m.G5
	iz = m.Env.PyObject_SetItem(m, I, ix, iy)
	a = m.M
	if 0 <= iz {
		goto bU
	}
	q = dV
	r = I
e:
	dW = *(*int32)(unsafe.Add(a, uint32(an)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = F
	if aH == 0 {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
G:
	if h == 0 {
		goto H
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dZ {
		goto H
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d0
	if d0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	ao = 0
	if j == ao {
		d = q
		e = r
		f = ao
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		d = q
		e = r
		f = ao
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d2
	if d2 != 0 {
		d = q
		e = r
		f = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = q
	e = r
	f = ao
	goto a
bN:
	dp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dp {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dp + 1
bV:
	bG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dq {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dq + 1
bW:
	h8 = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	F = E
	h = bG
	j = h8
	goto bO
c:
	iA = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[56])))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if em == 0 {
		goto bX
	}
	iC = m.T0[em].(func(*base.Module, int32, int32) int32)(m, c, el)
	a = m.M
	J = iC
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	en = 785
	if J == 0 {
		aR = en
		goto k
	}
	bN = 0
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[60])))
	eo = m.Env.PySequence_Contains(m, J, iF)
	a = m.M
	if eo < bN {
		d = en
		e = bN
		f = bN
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ep {
		goto at
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eq
	if eq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if eo != 0 {
		goto d
	}
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bO = iG
bZ:
	L = *(*int32)(unsafe.Add(a, uint32(bO)))
	if L == 0 {
		goto b0
	}
	iH = m.G5
	if L != iH {
		goto b1
	}
b0:
	er = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if er != 0 {
		bO = er
		goto bZ
	}
	bP = 0
	N = bP
	O = bP
	P = bP
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eu {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eu + 1
b3:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, iK, b+64, int32(-2147483647), aM)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto au
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ex
	if ab == ex {
		bR = aM
		goto av
	}
	iL = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[56])))
	iM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if ez == 0 {
		goto b4
	}
	iN = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, c, ey)
	a = m.M
	y = iN
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	if y == 0 {
		bR = aM
		goto av
	}
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[60])))
	iR = m.Env.PyObject_SetItem(m, y, iQ, ab)
	a = m.M
	if 0 <= iR {
		goto b6
	}
	bR = y
av:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	Fn11010(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	Fn11010(m, bR)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(K)+88))
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	if ap == o {
		aq = o
		aN = o
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eA + 1
b7:
	ad = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	if ad != 0 {
		goto b8
	}
	aq = ac
	aN = 0
I:
	eN = 788
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[57])))
	z = Fn11036(m, iT)
	a = m.M
	if z == 0 {
		b5 = eN
		b6 = o
		goto aw
	}
	iU = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[62])))
	iV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eP == 0 {
		goto b9
	}
	iW = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, z, eO)
	a = m.M
	ae = iW
ca:
	if ae == 0 {
		b7 = eN
		b8 = z
		b9 = o
		goto ax
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto ay
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eR
	if eR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	iY = Fn11083(m, aq, ae)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eS {
		goto az
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eT
	if eT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
az:
	Fn11078(m, K, aq, ap, aN)
	a = m.M
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	if iY != 0 {
		goto cb
	}
	b5 = 787
	b6 = ar
aw:
	b7 = b5
	b8 = 0
	b9 = b6
ax:
	Fn11034(m, K, O, N, P)
	a = m.M
	d = b7
	e = b8
	f = b9
	goto a
aA:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
bQ:
	ib = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[56])))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if dx == 0 {
		goto cc
	}
	id = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	n = id
cd:
	if n == 0 {
		goto aB
	}
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[59])))
	ii = m.Env.PyObject_SetItem(m, n, ih, w)
	a = m.M
	if ii < 0 {
		goto aB
	}
	dy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dy {
		goto aC
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dz
	if dz != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto aD
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dC
	if h == dC {
		goto J
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dD {
		goto J
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dE
	if dE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if F == 0 {
		goto K
	}
	dF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dF {
		goto K
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dG
	if dG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if j == 0 {
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		goto c
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI == 0 {
		goto aA
	}
	goto c
cc:
	ie = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	n = ie
	goto cd
aB:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		goto aE
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aE:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	if n == bH {
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto j
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto j
bU:
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d3 {
		goto aF
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	if d4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aI == 0 {
		goto L
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d5 {
		goto L
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d6
	if d6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d7
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aJ == d7 {
		goto M
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d8 {
		goto M
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d9
	if d9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
M:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ea
	aK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aK == ea {
		goto N
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eb {
		goto N
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ec
	if ec != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	ed = *(*int32)(unsafe.Add(a, uint32(an)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = F
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ee
	if aL == ee {
		goto O
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ef {
		goto O
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eg
	if eg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
O:
	if h == 0 {
		goto P
	}
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eh {
		goto P
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ei
	if ei != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	if j == 0 {
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto c
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto c
	}
	goto aA
bR:
	im = *(*int32)(unsafe.Add(a, uint32(H)+4))
	in = *(*int32)(unsafe.Add(a, uint32(im)+84))
	if -1 < in {
		goto l
	}
	if -1 < dO {
		goto l
	}
	io = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if io&1073741824 == 0 {
		goto l
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if ip&64 == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if bI == 0 {
		goto ce
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if dP < 1 {
		q = aG
		r = G
		goto e
	}
	bJ = bI + 16
	dQ = dP
cf:
	iq = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if iq == x {
		goto F
	}
	dR = dQ + -1
	if dR == 0 {
		q = aG
		r = G
		goto e
	}
	bJ = bJ + 4
	dQ = dR
	goto cf
l:
	is = m.Env.PyErr_GivenExceptionMatches(m, H, x)
	a = m.M
	bL = is
	goto as
ce:
	bK = H
cg:
	if bK == 0 {
		goto ch
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bK)+128))
	if dS != x {
		bK = dS
		goto cg
	}
	goto F
ch:
	ir = m.G14
	bL = base.B2i32(x == ir)
	goto as
bS:
	iv = m.Env.PyObject_GetAttr(m, c, dT)
	a = m.M
	I = iv
	goto bT
bX:
	iD = m.Env.PyObject_GetAttr(m, c, el)
	a = m.M
	J = iD
	goto bY
k:
	gA = 0
	d = aR
	e = gA
	f = gA
	goto a
d:
	i9 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[63])))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ja)+76))
	if e1 == 0 {
		goto ci
	}
	jb = m.T0[e1].(func(*base.Module, int32, int32, int32) int32)(m, c, e0, g)
	a = m.M
	e2 = jb
cj:
	e3 = 0
	if e3 <= e2 {
		goto ck
	}
	d = 790
	e = 0
	f = e3
	goto a
b1:
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < es {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = es + 1
cl:
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < et {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = et + 1
cm:
	iI = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	N = L
	O = bQ
	P = iI
	goto b2
b8:
	eM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eM {
		aq = ac
		aN = ad
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eM + 1
	aq = ac
	aN = ad
	goto I
b6:
	eB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eB {
		goto aG
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eC
	if eC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eD {
		goto aH
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eE
	if eE != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eF
	if O == eF {
		goto Q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eG {
		goto Q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eH
	if eH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	if N == 0 {
		goto R
	}
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto R
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eJ
	if eJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	if P == 0 {
		goto d
	}
	eK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eK {
		goto d
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eL
	if eL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b4:
	iO = m.Env.PyObject_GetAttr(m, c, ey)
	a = m.M
	y = iO
	goto b5
b9:
	iX = m.Env.PyObject_GetAttr(m, z, eO)
	a = m.M
	ae = iX
	goto ca
cb:
	bS = m.G1
	Fn11032(m, bS+100448, 787, bS+933)
	a = m.M
	Fn11033(m, K, b+140, b+132, b+136)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[56])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eV == 0 {
		goto cn
	}
	i0 = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, c, eU)
	a = m.M
	Q = i0
co:
	eW = 789
	if Q == 0 {
		b5 = eW
		b6 = ar
		goto aw
	}
	eX = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[60])))
	i4 = m.G5
	i5 = m.Env.PyObject_SetItem(m, Q, i3, i4)
	a = m.M
	if eX <= i5 {
		goto cp
	}
	b7 = eW
	b8 = eX
	b9 = Q
	goto ax
cn:
	i1 = m.Env.PyObject_GetAttr(m, c, eU)
	a = m.M
	Q = i1
	goto co
cp:
	eY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eY {
		goto aI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eZ
	if eZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn11010(m, i6)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11010(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11010(m, i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
	Fn11034(m, K, O, N, P)
	a = m.M
	goto d
ci:
	jc = m.Env.PyObject_SetAttr(m, c, e0, g)
	a = m.M
	e2 = jc
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e4 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e4 + 1
cq:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	R = m.Env.PyObject_VectorcallMethod(m, je, b+64, int32(-2147483647), bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	e5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e5 {
		goto aJ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e6
	if e6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	e7 = 791
	if R == 0 {
		d = e7
		e = 0
		f = bU
		goto a
	}
	jf = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[65])))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jg)+76))
	if e9 == 0 {
		goto cr
	}
	jh = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, c, e8, R)
	a = m.M
	fa = jh
cs:
	bV = 0
	if fa < bV {
		d = e7
		e = bV
		f = bV
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fb {
		goto aK
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fc
	if fc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aK:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fd
	jj = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[66])))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(jk)+76))
	if ff == fd {
		goto ct
	}
	jl = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, c, fe, t)
	a = m.M
	fg = jl
cu:
	fh = 0
	if fh <= fg {
		goto cv
	}
	d = 792
	e = 0
	f = fh
	goto a
cr:
	ji = m.Env.PyObject_SetAttr(m, c, e8, R)
	a = m.M
	fa = ji
	goto cs
ct:
	jm = m.Env.PyObject_SetAttr(m, c, fe, t)
	a = m.M
	fg = jm
	goto cu
cv:
	jn = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[67])))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jo)+76))
	if fj == 0 {
		goto cw
	}
	jp = m.G30
	jq = m.T0[fj].(func(*base.Module, int32, int32, int32) int32)(m, c, fi, jp)
	a = m.M
	fk = jq
cx:
	fl = 0
	if fl <= fk {
		goto cy
	}
	d = 793
	e = 0
	f = fl
	goto a
cw:
	jr = m.G30
	js = m.Env.PyObject_SetAttr(m, c, fi, jr)
	a = m.M
	fk = js
	goto cx
cy:
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fm {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fm + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hD
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	fn = 0
	as = m.Env.PyObject_VectorcallMethod(m, ju, b+64, int32(-2147483646), fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = as
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fo {
		goto aL
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fp
	if fp != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if as == 0 {
		d = 794
		e = 0
		f = fn
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fq {
		goto aM
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fr
	if fr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fs
	jv = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[69])))
	jw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(jw)+76))
	if fu == fs {
		goto cA
	}
	jx = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, c, ft, u)
	a = m.M
	fv = jx
cB:
	fw = 0
	if fw <= fv {
		goto cC
	}
	d = 796
	e = 0
	f = fw
	goto a
cA:
	jy = m.Env.PyObject_SetAttr(m, c, ft, u)
	a = m.M
	fv = jy
	goto cB
cC:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fx
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[70])))
	A = Fn11036(m, jA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	if A == 0 {
		av = 797
		B = fx
		goto i
	}
	jB = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[71])))
	jC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fz == 0 {
		goto cD
	}
	jD = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, A, fy)
	a = m.M
	s = jD
cE:
	bW = 797
	if s == 0 {
		aR = bW
		goto k
	}
	fA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fA {
		goto aN
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fB
	if fB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	jF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jG = m.G43
	if jF == jG {
		goto cF
	}
	S = s
	aO = 0
	aP = -2147483648
	aQ = b + 68
S:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	jH = Fn11037(m, S, aQ, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11010(m, jI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fH {
		goto aO
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fI
	if fI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ag == 0 {
		aR = bW
		goto k
	}
	jJ = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[72])))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jK)+76))
	if fK == 0 {
		goto cG
	}
	jL = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, c, fJ, ag)
	a = m.M
	fL = jL
cH:
	bZ = 0
	if fL < bZ {
		d = bW
		e = bZ
		f = bZ
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fM {
		goto aP
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fN
	if fN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fO
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[73])))
	fR = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[74])))
	jN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jN)+76))
	if fS == fO {
		goto cI
	}
	jO = m.T0[fS].(func(*base.Module, int32, int32, int32) int32)(m, c, fR, fQ)
	a = m.M
	fT = jO
cJ:
	fU = 0
	if fU <= fT {
		goto cK
	}
	d = 798
	e = 0
	f = fU
	goto a
cD:
	jE = m.Env.PyObject_GetAttr(m, A, fy)
	a = m.M
	s = jE
	goto cE
cF:
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fC {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fC + 1
cL:
	fD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fD {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fD + 1
cM:
	bX = 1
	bY = b + 64
	fE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fE {
		S = at
		aO = af
		aP = bX
		aQ = bY
		goto S
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fF
	if fF != 0 {
		S = at
		aO = af
		aP = bX
		aQ = bY
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	S = at
	aO = af
	aP = bX
	aQ = bY
	goto S
cG:
	jM = m.Env.PyObject_SetAttr(m, c, fJ, ag)
	a = m.M
	fL = jM
	goto cH
cI:
	jP = m.Env.PyObject_SetAttr(m, c, fR, fQ)
	a = m.M
	fT = jP
	goto cJ
cK:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[73])))
	fX = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[75])))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(jQ)+76))
	if fY == 0 {
		goto cN
	}
	jR = m.T0[fY].(func(*base.Module, int32, int32, int32) int32)(m, c, fX, fW)
	a = m.M
	fZ = jR
cO:
	f0 = 0
	if f0 <= fZ {
		goto cP
	}
	d = 799
	e = 0
	f = f0
	goto a
cN:
	jS = m.Env.PyObject_SetAttr(m, c, fX, fW)
	a = m.M
	fZ = jS
	goto cO
cP:
	jT = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[76])))
	jU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(jU)+76))
	if f2 == 0 {
		goto cQ
	}
	jV = m.G30
	jW = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, c, f1, jV)
	a = m.M
	f3 = jW
cR:
	f4 = 0
	if f4 <= f3 {
		goto cS
	}
	d = 800
	e = 0
	f = f4
	goto a
cQ:
	jX = m.G30
	jY = m.Env.PyObject_SetAttr(m, c, f1, jX)
	a = m.M
	f3 = jY
	goto cR
cS:
	jZ = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[77])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(j0)+76))
	if f6 == 0 {
		goto cT
	}
	j1 = m.G30
	j2 = m.T0[f6].(func(*base.Module, int32, int32, int32) int32)(m, c, f5, j1)
	a = m.M
	f7 = j2
cU:
	b0 = 0
	if b0 <= f7 {
		goto cV
	}
	d = 801
	e = 0
	f = b0
	goto a
cT:
	j3 = m.G30
	j4 = m.Env.PyObject_SetAttr(m, c, f5, j3)
	a = m.M
	f7 = j4
	goto cU
cV:
	j5 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[69])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if f9 == 0 {
		goto cW
	}
	j7 = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, c, f8)
	a = m.M
	T = j7
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	if T != 0 {
		goto cY
	}
	d = 803
	e = 0
	f = b0
	goto a
cW:
	j8 = m.Env.PyObject_GetAttr(m, c, f8)
	a = m.M
	T = j8
	goto cX
cY:
	ga = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ga {
		goto aQ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gb
	if gb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	j9 = m.G5
	if T == j9 {
		goto T
	}
	ka = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[69])))
	kb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if gd == 0 {
		goto cZ
	}
	kc = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, c, gc)
	a = m.M
	k = kc
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	ge = 804
	if k == 0 {
		aR = ge
		goto k
	}
	gf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gf {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gf + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	gg = 0
	au = m.Env.PyObject_VectorcallMethod(m, kf, b+64, int32(-2147483646), gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	gh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gh {
		goto U
	}
	b1 = gh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		gj = b1
		goto c2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gi {
		goto U
	}
	gj = gi
c2:
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gk
	if gk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	if au == b2 {
		d = ge
		e = b2
		f = gg
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gl {
		goto T
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gm
	if gm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
T:
	kg = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[79])))
	kh = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if gp == 0 {
		goto c3
	}
	ki = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, aB, gn)
	a = m.M
	U = ki
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	gq = 0
	b3 = 805
	if U != 0 {
		goto c5
	}
	d = b3
	e = 0
	f = gq
	goto a
cZ:
	kd = m.Env.PyObject_GetAttr(m, c, gc)
	a = m.M
	k = kd
	goto c0
c3:
	kj = m.Env.PyObject_GetAttr(m, aB, gn)
	a = m.M
	U = kj
	goto c4
c5:
	kk = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[65])))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if gs == 0 {
		goto c6
	}
	km = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, c, gr)
	a = m.M
	V = km
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	if V != 0 {
		goto c8
	}
	d = b3
	e = 0
	f = gq
	goto a
c6:
	kn = m.Env.PyObject_GetAttr(m, c, gr)
	a = m.M
	V = kn
	goto c7
c8:
	b4 = 0
	ko = m.Env.PyObject_SetItem(m, U, V, c)
	a = m.M
	if ko < b4 {
		d = b3
		e = b4
		f = b4
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gt {
		goto aR
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gu
	if gu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	gv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gv {
		goto aS
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gw
	if gw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aS:
	gx = m.G5
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < gy {
		ah = gx
		goto ad
	}
	gz = m.G5
	*(*int32)(unsafe.Add(a, uint32(gz))) = gy + 1
	ah = gz
	goto ad
}
func Fn12128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gP, b, at, gQ, bd, be, bT, bf, bU, bg, gR, gS, bV, gT, bW, gU int32
	var bX, au, bY, gV, bZ, gW, b0, av, b1, gX, b2, gY, b3, aw, b4, gZ int32
	var b5, g0, b6, ax, g1, bh, g2, bi, b7, bj, b8, g3, R, g4, b9, g5 int32
	var ca, g6, g7, g8, cb, g9, cc, bk, ay, ha, hb, hc, q, az, y, z int32
	var aA, c, I, J, hd, he, hf, cd, ce, cf, aB, bl, hg, hh, hi, cg int32
	var ch, hj, hk, j, ci, cj, aC, bm, ck, hl, K, cl, hm, hn, ab, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, ho, cv, hp, cw, hq, hr, p, hs int32
	var ht, hu, hv, cx, cy, cz, cA, cB, cC, hw, cD, hx, cE, hy, hz, n int32
	var aD, hA, cF, cG, cH, ac, bn, cI, cJ, aE, hB, cK, cL, cM, cN, hC int32
	var hD, hE, bo, hF, hG, cO, cP, hH, hI, hJ, S, cQ, cR, cS, cT, cU int32
	var hK, bp, hL, ad, cV, cW, hM, hN, hO, cX, v, hP, cY, hQ, cZ, hR int32
	var hS, r, bq, c0, c1, hT, hU, aF, aG, c2, c3, c4, c5, c6, ae, T int32
	var c7, c8, s, c9, da, db, dc, dd, de, hV, hW, hX, hY, br, df, dg int32
	var dh, di, hZ, dj, h0, dk, h1, h2, h3, h4, dl, dm, dn, h5, af, h6 int32
	var h7, h8, bs, h9, do, ia, bt, ib, ag, dp, dq, ic, id, ie, dr, bu int32
	var ig, ih, ds, bv, U, ii, dt, ij, du, ik, il, dv, dw, dx, dy, A int32
	var im, in, aH, bw, dz, dA, dB, dC, dD, V, ah, dE, bx, k, dF, dG int32
	var dH, dI, aI, dJ, by, io, bz, dK, dL, ip, iq, ir, is, it, iu, iv int32
	var iw, ix, iy, iz, ai, dM, iA, aj, bA, dN, dO, iB, iC, L, dP, dQ int32
	var dR, iD, dS, iE, dT, iF, iG, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var iH, d3, iI, iJ, d4, d5, iK, d6, iL, d7, iM, iN, iO, iP, d8, d9 int32
	var iQ, ea, iR, eb, iS, iT, iU, iV, ec, ed, iW, ee, iX, ef, iY, iZ int32
	var eg, i0, bB, aJ, i1, i2, B, i3, eh, i4, ei, i5, i6, t, ej, ek int32
	var i7, i8, aK, aL, el, em, en, eo, ep, eq, bC, ak, bD, N, er, es int32
	var bE, i9, et, ja, eu, jb, jc, ev, bF, ew, ex, jd, je, C, jf, ey int32
	var jg, ez, jh, ji, O, eA, eB, eC, eD, eE, eF, jj, aM, jk, eG, jl int32
	var jm, jn, jo, eH, eI, eJ, jp, eK, bG, jq, eL, jr, js, f, bH, eM int32
	var bI, jt, eN, eO, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, aN int32
	var eP, jF, bJ, aO, eQ, D, eR, jG, jH, W, bK, eS, eT, aP, jI, jJ int32
	var X, eU, eV, eW, aQ, eX, eY, jK, eZ, jL, jM, e0, e1, jN, jO, jP int32
	var jQ, e2, e3, e4, jR, e5, jS, e6, jT, jU, o, e7, e8, e9, jV, jW int32
	var u, fa, bL, fb, fc, fd, aR, jX, jY, jZ, j0, fe, ff, fg, fh, fi int32
	var bM, fj, fk, j1, j2, aS, fl, fm, fn, fo, j3, j4, j5, bN, fp, j6 int32
	var fq, j7, j8, j9, ka, fr, fs, kb, kc, kd, ke, bO, ft, kf, kg, kh int32
	var ki, fu, kj, fv, kk, kl, l, al, fw, km, fx, kn, fy, ko, kp, E int32
	var kq, fz, kr, fA, ks, kt, P, ku, Q, fB, kv, kw, am, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, aT, fM, fN, aU, fO, kx, ky, F, kz int32
	var kA, bP, bQ, fP, fQ, fR, fS, fT, an, fU, bR, fV, ao, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, ap, f4, kB, kC, aq, aV, f5, f6, ar, kD, kE int32
	var Y, f7, f8, f9, aW, ga, gb, G, H, gc, d, e, g, h, i, aX int32
	var gd, ge, Z, w, x, aY, gf, gg, aZ, gh, gi, gj, gk, gl, gm, gn int32
	var aa, a0, gp, gq, a1, gr, gs, a2, gt, gu, a3, gv, gw, a4, gx, gy int32
	var a5, gz, gA, gB, a6, kF, kG, kH, a7, gC, gD, a8, gE, gF, a9, gG int32
	var gH, ba, gI, gJ, bb, gK, gL, bc, gM, gN, gO, as int32
	var bS, kI, kJ, kK int64
	_, _ = hc, kH
	gP = m.G0
	b = gP - 144
	m.G0 = b
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	at = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gQ
	kI = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kK
	if l3 == 0 {
		goto G
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto l
	}
	if bd == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay + 30796
	ha = m.G10
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, ay+124823, b)
	a = m.M
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a8 == 0 {
		goto m
	}
	gE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gE {
		goto m
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gF
	if gF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a9 == 0 {
		goto n
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gG {
		goto n
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gH
	if gH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ba == 0 {
		goto o
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gI {
		goto o
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gJ
	if gJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
o:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bb == 0 {
		goto p
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gK {
		goto p
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gL
	if gL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bc == 0 {
		goto q
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gM {
		goto q
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gN
	if gN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
q:
	gO = m.G1
	Fn11952(m, gO+103148, 84, gO+1743)
	a = m.M
	as = 0
h:
	m.G0 = b + 144
	return as
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a7 == 0 {
		goto g
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gC {
		goto g
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gD
	if gD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6 + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6 + 30796
	kF = m.G10
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, a6+124823, b+32)
	a = m.M
	goto l
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto aU
	}
	hd = m.G1
	he = m.G6
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	m.Env.PyErr_SetString(m, hf, hd+55529)
	a = m.M
	d = 86
	e = I
a:
	g = d
	h = 0
	i = e
b:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aX == 0 {
		Z = g
		w = h
		x = i
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gd {
		Z = g
		w = h
		x = i
		goto e
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ge
	if ge != 0 {
		Z = g
		w = h
		x = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	Z = g
	w = h
	x = i
e:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aY == 0 {
		goto r
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gf {
		goto r
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gg
	if gg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aZ == 0 {
		goto s
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gh {
		goto s
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gi
	if gi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
s:
	if w == 0 {
		goto t
	}
	gj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gj {
		goto t
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gk
	if gk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	if x == 0 {
		goto u
	}
	gl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gl {
		goto u
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gm
	if gm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	gn = m.G1
	Fn11952(m, gn+103148, Z, gn+1743)
	a = m.M
	aa = 0
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a0 == 0 {
		goto v
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gp {
		goto v
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gq
	if gq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a1 == 0 {
		goto w
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gr {
		goto w
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gs
	if gs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a2 == 0 {
		goto x
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gt {
		goto x
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gu
	if gu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a3 == 0 {
		goto y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gv {
		goto y
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gw
	if gw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a4 == 0 {
		goto z
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gx {
		goto z
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gy
	if gy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a5 == 0 {
		as = aa
		goto h
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gz {
		as = aa
		goto h
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gA
	if gA != 0 {
		as = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	as = aa
	goto h
G:
	if l2 != 2 {
		goto aT
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b7 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b7 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b8 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	g3 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(g3)))
	if R < 1073741824 {
		goto aX
	}
	g4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g4
aY:
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g5
L:
	g7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g7
	g8 = m.G30
	cb = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < cb {
		goto aZ
	}
	g9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(g9))) = cb + 1
aZ:
	cc = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cc
	bk = m.G5
	q = bk
	az = bk
	y = bk
	z = cc
	goto i
H:
	bg = 0
	gR = m.G1
	gS = Fn12121(m, l3, l1+l2<<2, b+64, bg, b+96, l2, bd, gR+104311, bg)
	a = m.M
	if gS < bg {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bV != 0 {
		au = bV
		goto a0
	}
	gT = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < bW {
		goto a1
	}
	gU = m.G5
	*(*int32)(unsafe.Add(a, uint32(gU))) = bW + 1
a1:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	au = bX
a0:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY != 0 {
		av = bY
		goto a2
	}
	gV = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < bZ {
		goto a3
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = bZ + 1
a3:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	av = b0
a2:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b1 != 0 {
		aw = b1
		goto a4
	}
	gX = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < b2 {
		goto a5
	}
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(gY))) = b2 + 1
a5:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	aw = b3
a4:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b4 != 0 {
		ax = b4
		goto a6
	}
	gZ = m.G30
	b5 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < b5 {
		goto a7
	}
	g0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(g0))) = b5 + 1
a7:
	b6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	ax = b6
a6:
	if 1 < uint32(l2) {
		q = av
		az = au
		y = aw
		z = ax
		goto i
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if g1 == 0 {
		gB = l2
		goto J
	}
	bh = l2 + 1
	if bh == 2 {
		q = av
		az = au
		y = aw
		z = ax
		goto i
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b+96+bh<<2)))
	if g2 == 0 {
		gB = bh
		goto J
	}
	q = av
	az = au
	y = aw
	z = ax
	goto i
I:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bU {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bU + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	goto H
aS:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bT + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	goto I
ba:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = R + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ca
	if 1073741821 < R {
		goto L
	}
	g6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g6))) = R + 3
	goto L
aX:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	if R != 1073741823 {
		goto ba
	}
	goto aY
aU:
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cd {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cd + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ce = b + 68
	cf = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[84])))
	bl = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[85])))
	if bl != hg {
		goto bc
	}
	cg = 24
bd:
	ch = *(*int32)(unsafe.Add(a, uint32(aB+cg)))
	if ch == 0 {
		goto M
	}
	hj = m.T0[ch].(func(*base.Module, int32, int32, int32, int32) int32)(m, aB, ce, -2147483646, 0)
	a = m.M
	j = hj
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ci {
		goto N
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cj
	if cj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	aC = 0
	bm = 86
	if j == aC {
		d = bm
		e = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ck + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	hl = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[86])))
	if K == 0 {
		d = bm
		e = aC
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cl {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cl + 1
bg:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[87])))
	ab = m.Env.PyObject_VectorcallMethod(m, hn, b+64, int32(-2147483647), K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto O
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto Q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cs
	if ab == cs {
		d = bm
		e = aC
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		goto R
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	ho = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[88])))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if cw == 0 {
		goto bh
	}
	hq = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	p = hq
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	if p != 0 {
		goto bj
	}
	G = 87
	H = 0
c:
	Z = G
	w = H
	x = 0
	goto e
M:
	hk = m.Env.PyObject_VectorcallDict(m, aB, ce, int32(-2147483646), int32(0))
	a = m.M
	j = hk
	goto be
bc:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+85)))
	if hh&8 == 0 {
		goto M
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	cg = hi
	goto bd
bh:
	hr = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	p = hr
	goto bi
S:
	d = 88
	e = gc
	goto a
T:
	d = 89
	e = 0
	goto a
bj:
	hs = m.G31
	if p == hs {
		goto U
	}
	ht = m.G30
	if p == ht {
		goto U
	}
	hu = m.G5
	if p != hu {
		goto bk
	}
U:
	hv = m.G31
	cz = base.B2i32(p == hv)
bl:
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cC
	if cz == cC {
		goto W
	}
	hw = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[88])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if cE == 0 {
		goto bm
	}
	hy = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, c, cD)
	a = m.M
	n = hy
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto bo
	}
	G = 88
	H = 0
	goto c
bk:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cx <= cy {
		cz = cy
		goto bl
	}
	d = 87
	e = cx
	goto a
W:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cT
	cU = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[89])))
	bp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[90])))
	hL = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, hK, bp, hL)
	a = m.M
	if ad == cT {
		goto bp
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		v = ad
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cV + 1
	v = ad
X:
	hP = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[91])))
	hQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if cZ == 0 {
		goto bq
	}
	hR = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, v, cY)
	a = m.M
	r = hR
br:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	bq = 89
	if r == 0 {
		d = bq
		e = v
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto Y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	hT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hU = m.G43
	if hT == hU {
		goto bs
	}
	c6 = b + 68
	ae = r
	T = 0
	c7 = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	c8 = 0
	s = Fn11940(m, ae, c6, c7, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	if T == c8 {
		goto A
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		goto Z
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Z:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = de
	if s == de {
		d = bq
		e = db
		goto a
	}
	hV = m.G31
	if s == hV {
		goto aa
	}
	hW = m.G30
	if s == hW {
		goto aa
	}
	hX = m.G5
	if s != hX {
		goto bu
	}
aa:
	hY = m.G31
	dg = base.B2i32(s == hY)
bv:
	dh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dh {
		goto ab
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = di
	if di != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if dg != 0 {
		goto bw
	}
	hZ = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[92])))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(h0)+76))
	if dk == 0 {
		goto bx
	}
	h1 = m.G30
	h2 = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, c, dj, h1)
	a = m.M
	dl = h2
by:
	dm = 0
	if dm <= dl {
		goto bz
	}
	d = 92
	e = dm
	goto a
bm:
	hz = m.Env.PyObject_GetAttr(m, c, cD)
	a = m.M
	n = hz
	goto bn
bo:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	cF = hA & 96
	if cF == 32 {
		goto B
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if cG == 0 {
		goto B
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if cH == 0 {
		goto B
	}
	ac = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if ac != 0 {
		goto bA
	}
	d = 88
	e = 0
	goto a
d:
	cQ = 0
	if S < cQ {
		gc = cQ
		goto S
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cR {
		goto ac
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cS
	if cS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto W
B:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	if aE == 0 {
		goto ad
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if hB == 0 {
		goto ad
	}
	cK = -1
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cL == 0 {
		bo = cK
		goto ae
	}
	cM = 0
	cN = m.T0[cL].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if cN < cM {
		goto bB
	}
	bo = cN + -1
ae:
	hF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	hG = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, n, bo, 0)
	a = m.M
	S = hG
	goto d
bA:
	bn = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, n, ac, 0)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		S = bn
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ
	if cJ != 0 {
		S = bn
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	S = bn
	goto d
ad:
	if cF != 32 {
		goto C
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if cO == 0 {
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if cP == 0 {
		goto C
	}
	hH = Fn12129(m, n, cP, -1)
	a = m.M
	S = hH
	goto d
bB:
	hC = m.G44
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_ExceptionMatches(m, hD)
	a = m.M
	if hE == 0 {
		gc = cM
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	bo = cK
	goto ae
C:
	hI = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	hJ = Fn12130(m, n, hI)
	a = m.M
	S = hJ
	goto d
bp:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bC
	}
	hM = m.G11
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_GivenExceptionMatches(m, cW, hN)
	a = m.M
	if hO == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	cX = Fn11955(m, bp)
	a = m.M
	if cX == 0 {
		goto T
	}
	v = cX
	goto X
bq:
	hS = m.Env.PyObject_GetAttr(m, v, cY)
	a = m.M
	r = hS
	goto br
bs:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c2 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = c2 + 1
bD:
	c3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = c3 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c4 {
		goto af
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	if c5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	c6 = b + 64
	ae = aG
	T = aF
	c7 = 2
	goto bt
bu:
	br = 0
	df = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if df < br {
		g = bq
		h = br
		i = br
		goto b
	}
	dg = df
	goto bv
bF:
	f5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f5 {
		goto ag
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f6
	if f6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ag:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	kD = m.G10
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	Y = Fn11940(m, kE, b+68, -2147483647, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	f7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f7 {
		goto ah
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f8
	if f8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ah:
	f9 = 0
	if Y == f9 {
		g = f4
		h = f9
		i = ar
		goto b
	}
	aW = 0
	Fn11986(m, Y, aW, aW, aW)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ga {
		goto ai
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gb
	if gb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	G = 93
	H = aW
	goto c
j:
	d = aV
	e = 0
	goto a
aj:
	f4 = 93
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[93])))
	aq = m.Env.PyUnicode_Concat(m, kC, ap)
	a = m.M
	if aq != 0 {
		goto bF
	}
	aV = f4
	goto j
bw:
	h9 = m.G5
	if q != h9 {
		goto bG
	}
	do = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[89])))
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[94])))
	ib = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bt, ib)
	a = m.M
	if ag == 0 {
		goto bH
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	A = ag
bJ:
	im = *(*int32)(unsafe.Add(a, uint32(A)+4))
	in = m.G43
	if im == in {
		goto bK
	}
	dD = b + 68
	V = 0
	ah = A
	dE = -2147483648
bL:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	k = Fn11940(m, ah, dD, dE, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if V == bx {
		goto D
	}
	dF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dF {
		goto D
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dG
	if dG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	dH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dH {
		goto ak
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dI
	if dI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	dJ = 96
	if k == aI {
		d = dJ
		e = aI
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)+4))
	io = m.G17
	if by != io {
		goto bM
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		dL = bz
		goto bN
	}
	dK = bz + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dK
	dL = dK
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	aj = k
	bA = dL
bO:
	if 1073741823 < bA {
		goto al
	}
	dN = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dO
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[95])))
	L = m.Env.PyUnicode_Concat(m, iC, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	if L != 0 {
		goto bP
	}
	G = 96
	H = dO
	goto c
bx:
	h3 = m.G30
	h4 = m.Env.PyObject_SetAttr(m, c, dj, h3)
	a = m.M
	dl = h4
	goto by
bz:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dn
	h5 = m.G1
	af = m.Env.PyObject_Repr(m, aA)
	a = m.M
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
		d = 93
		e = dn
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[96])))
	h7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	h8 = m.G17
	if h7 == h8 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
		ap = af
		goto aj
	}
	bs = Fn12131(m, af, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	if bs != 0 {
		ap = bs
		goto aj
	}
	d = 93
	e = 0
	goto a
f:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dZ
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[97])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[98])))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iH)+76))
	if d3 == dZ {
		goto bQ
	}
	iI = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, c, d2, d1)
	a = m.M
	d4 = iI
bR:
	d5 = 0
	if d5 <= d4 {
		goto bS
	}
	d = 100
	e = d5
	goto a
am:
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	goto f
bG:
	ig = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ih = m.G17
	if ig != ih {
		goto bT
	}
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ds + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	U = q
bV:
	ii = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[99])))
	ij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ij)+76))
	if du == 0 {
		goto bW
	}
	ik = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, c, dt, U)
	a = m.M
	dv = ik
bX:
	dw = 0
	if dw <= dv {
		goto bY
	}
	d = 98
	e = dw
	goto a
bH:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto an
	}
	ic = m.G11
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, dq, id)
	a = m.M
	if ie != 0 {
		goto bZ
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dr
	d = 96
	e = dr
	goto a
an:
	bu = Fn11955(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	if bu != 0 {
		A = bu
		goto bJ
	}
	d = 96
	e = 0
	goto a
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bT:
	bv = m.Env.PyObject_Str(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	if bv != 0 {
		U = bv
		goto bV
	}
	G = 98
	H = 0
	goto c
bW:
	il = m.Env.PyObject_SetAttr(m, c, dt, U)
	a = m.M
	dv = il
	goto bX
bY:
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dx {
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dy
	if dy != 0 {
		goto f
	}
	dY = U
	goto am
bK:
	aH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dz {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dz + 1
b0:
	dA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dA {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dA + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dB {
		goto ao
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dC
	if dC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ao:
	dD = b + 64
	V = bw
	ah = aH
	dE = 1
	goto bL
bM:
	ip = m.G36
	if by != ip {
		goto b2
	}
	iq = m.G36
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+44))
	is = m.T0[ir].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ai = is
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	dM = 0
	if ai == dM {
		g = dJ
		h = dM
		i = aI
		goto b
	}
	iA = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = ai
	bA = iA
	goto bO
b2:
	it = m.G35
	if by == it {
		iu = m.G35
		iv = *(*int32)(unsafe.Add(a, uint32(iu)+44))
		iw = m.T0[iv].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ai = iw
		goto ap
	}
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[96])))
	iz = m.Env.PyObject_Format(m, k, iy)
	a = m.M
	ai = iz
	goto ap
bP:
	dP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aq:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dR
	iD = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[99])))
	iE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(iE)+76))
	if dT == dR {
		goto b3
	}
	iF = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, c, dS, L)
	a = m.M
	dU = iF
b4:
	dV = 0
	if dV <= dU {
		goto b5
	}
	d = 96
	e = dV
	goto a
b3:
	iG = m.Env.PyObject_SetAttr(m, c, dS, L)
	a = m.M
	dU = iG
	goto b4
b5:
	dW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dW {
		goto f
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dX
	if dX != 0 {
		goto f
	}
	dY = L
	goto am
bQ:
	iJ = m.Env.PyObject_SetAttr(m, c, d2, d1)
	a = m.M
	d4 = iJ
	goto bR
bS:
	iK = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[100])))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iL)+76))
	if d7 == 0 {
		goto b6
	}
	iM = m.G30
	iN = m.T0[d7].(func(*base.Module, int32, int32, int32) int32)(m, c, d6, iM)
	a = m.M
	d8 = iN
b7:
	d9 = 0
	if d9 <= d8 {
		goto b8
	}
	d = 101
	e = d9
	goto a
b6:
	iO = m.G30
	iP = m.Env.PyObject_SetAttr(m, c, d6, iO)
	a = m.M
	d8 = iP
	goto b7
b8:
	iQ = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[101])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iR)+76))
	if eb == 0 {
		goto b9
	}
	iS = m.G5
	iT = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, c, ea, iS)
	a = m.M
	ec = iT
ca:
	ed = 0
	if ed <= ec {
		goto cb
	}
	d = 102
	e = ed
	goto a
b9:
	iU = m.G5
	iV = m.Env.PyObject_SetAttr(m, c, ea, iU)
	a = m.M
	ec = iV
	goto ca
cb:
	iW = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[102])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iX)+76))
	if ef == 0 {
		goto cc
	}
	iY = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, ee, aA)
	a = m.M
	eg = iY
cd:
	if 0 <= eg {
		goto ce
	}
	d = 103
	e = 0
	goto a
cc:
	iZ = m.Env.PyObject_SetAttr(m, c, ee, aA)
	a = m.M
	eg = iZ
	goto cd
ce:
	i0 = m.G5
	if y != i0 {
		goto cf
	}
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
	aJ = 105
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[103])))
	B = Fn11939(m, i2)
	a = m.M
	if B != 0 {
		goto cg
	}
	g = aJ
	h = bB
	i = 0
	goto b
ar:
	jN = m.G31
	if z == jN {
		goto as
	}
	jO = m.G30
	if z == jO {
		goto as
	}
	jP = m.G5
	if z != jP {
		goto ch
	}
as:
	jQ = m.G31
	e4 = base.B2i32(z == jQ)
ci:
	if e4 == 0 {
		goto at
	}
	jR = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[104])))
	jS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if e6 == 0 {
		goto cj
	}
	jT = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, c, e5)
	a = m.M
	o = jT
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	e7 = 114
	if o != 0 {
		goto cl
	}
	G = e7
	H = 0
	goto c
cf:
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[103])))
	C = Fn11939(m, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	if C != 0 {
		goto cm
	}
	G = 106
	H = 0
	goto c
cg:
	i3 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[105])))
	i4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if ei == 0 {
		goto cn
	}
	i5 = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, B, eh)
	a = m.M
	t = i5
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	if t == 0 {
		g = aJ
		h = bB
		i = B
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	i7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i8 = m.G43
	if i7 == i8 {
		goto cp
	}
	ep = -2147483648
	eq = b + 68
	bC = 0
	ak = t
cq:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	N = Fn11940(m, ak, eq, ep, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	Fn11915(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bD
	er = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < er {
		goto av
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = es
	if es != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	if N == bE {
		d = aJ
		e = bE
		goto a
	}
	i9 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[106])))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(ja)+76))
	if eu == 0 {
		goto cr
	}
	jb = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, c, et, N)
	a = m.M
	ev = jb
cs:
	bF = 0
	if ev < bF {
		g = aJ
		h = bF
		i = bF
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ew {
		goto aw
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ex
	if ex != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto ar
cn:
	i6 = m.Env.PyObject_GetAttr(m, B, eh)
	a = m.M
	t = i6
	goto co
cp:
	aK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	el = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < el {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = el + 1
ct:
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = em + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < en {
		goto ax
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eo
	if eo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	ep = 1
	eq = b + 64
	bC = aK
	ak = aL
	goto cq
cr:
	jc = m.Env.PyObject_SetAttr(m, c, et, N)
	a = m.M
	ev = jc
	goto cs
cm:
	jf = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[107])))
	jg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if ez == 0 {
		goto cv
	}
	jh = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, C, ey)
	a = m.M
	O = jh
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	if O != 0 {
		goto cx
	}
	d = 106
	e = 0
	goto a
cv:
	ji = m.Env.PyObject_GetAttr(m, C, ey)
	a = m.M
	O = ji
	goto cw
cx:
	eA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eA {
		goto ay
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eB
	if eB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ay:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eC
	eD = m.Env.PyObject_IsInstance(m, y, O)
	a = m.M
	if eD == -1 {
		G = 106
		H = eC
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eE {
		goto az
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eF
	if eF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	jj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(jj)+76))
	if eD != 0 {
		goto cy
	}
	jk = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[92])))
	if aM == 0 {
		goto cz
	}
	jl = m.G30
	jm = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, jl)
	a = m.M
	eH = jm
cA:
	eI = 0
	if eI <= eH {
		goto cB
	}
	d = 108
	e = eI
	goto a
cy:
	jK = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[106])))
	if aM == 0 {
		goto cC
	}
	jL = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, eZ, y)
	a = m.M
	e0 = jL
cD:
	e1 = 0
	if e1 <= e0 {
		goto ar
	}
	d = 112
	e = e1
	goto a
cz:
	jn = m.G30
	jo = m.Env.PyObject_SetAttr(m, c, eG, jn)
	a = m.M
	eH = jo
	goto cA
cB:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eJ
	jp = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[108])))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if eL == eJ {
		goto cE
	}
	jr = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, bG, eK)
	a = m.M
	f = jr
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	bH = 0
	eM = 110
	if f == bH {
		d = eM
		e = bH
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jt = m.G17
	if bI != jt {
		goto cG
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if eN <= 1073741823 {
		goto cH
	}
	D = f
E:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eR
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[109])))
	W = m.Env.PyUnicode_Concat(m, jH, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	bK = 109
	if W != 0 {
		goto cI
	}
	g = bK
	h = eR
	i = D
	goto b
cE:
	js = m.Env.PyObject_GetAttr(m, bG, eK)
	a = m.M
	f = js
	goto cF
aA:
	if 1073741823 < bJ {
		D = aO
		goto E
	}
	eQ = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ
	if eQ != 0 {
		D = aO
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = aO
	goto E
cG:
	ju = m.G36
	if bI != ju {
		goto cJ
	}
	jv = m.G36
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+44))
	jx = m.T0[jw].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aN = jx
aB:
	eP = 0
	if aN == eP {
		g = eM
		h = eP
		i = bH
		goto b
	}
	jF = *(*int32)(unsafe.Add(a, uint32(f)))
	bJ = jF
	aO = aN
	goto aA
cH:
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = eO
	bJ = eO
	aO = f
	goto aA
cJ:
	jy = m.G35
	if bI == jy {
		jz = m.G35
		jA = *(*int32)(unsafe.Add(a, uint32(jz)+44))
		jB = m.T0[jA].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aN = jB
		goto aB
	}
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[96])))
	jE = m.Env.PyObject_Format(m, f, jD)
	a = m.M
	aN = jE
	goto aB
cI:
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eS {
		goto aC
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	jI = m.G10
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	X = Fn11940(m, jJ, b+68, -2147483647, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	eU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eU {
		goto aD
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eV
	if eV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aD:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eW
	if X == eW {
		d = bK
		e = aP
		goto a
	}
	aQ = 0
	Fn11986(m, X, aQ, aQ, aQ)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eX {
		goto aE
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eY
	if eY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d = bK
	e = aQ
	goto a
cC:
	jM = m.Env.PyObject_SetAttr(m, c, eZ, y)
	a = m.M
	e0 = jM
	goto cD
aF:
	d = 114
	e = f3
	goto a
ch:
	e2 = 0
	e3 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if e3 < e2 {
		f3 = e2
		goto aF
	}
	e4 = e3
	goto ci
k:
	f0 = m.G5
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < f1 {
		aa = f0
		goto K
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = f1 + 1
	aa = f2
	goto K
at:
	ki = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[104])))
	kj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if fv == 0 {
		goto cK
	}
	kk = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, c, fu)
	a = m.M
	l = kk
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	al = 121
	if l == 0 {
		aV = al
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	fw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fw {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fw + 1
cM:
	km = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[110])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fy == 0 {
		goto cN
	}
	ko = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	E = ko
cO:
	if E == 0 {
		aV = al
		goto j
	}
	kq = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[106])))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if fA == 0 {
		goto cP
	}
	ks = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, c, fz)
	a = m.M
	P = ks
cQ:
	if P == 0 {
		d = al
		e = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	ku = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[111])))
	if Q == 0 {
		g = al
		h = P
		i = E
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fB {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fB + 1
cR:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[112])))
	am = m.Env.PyObject_VectorcallMethod(m, kw, b+64, int32(-2147483646), Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = am
	fC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fC {
		goto aG
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fD
	if fD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fE {
		goto aH
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fF
	if fF != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	fG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fG {
		goto aI
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fH
	if fH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aI:
	fI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fI {
		goto aJ
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fJ
	if fJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	fK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fK {
		goto aK
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fL
	if fL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	if am == aT {
		g = al
		h = aT
		i = aT
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fM {
		goto aL
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fN
	if fN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	fO = 122
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[113])))
	F = Fn11939(m, ky)
	a = m.M
	if F == aU {
		d = fO
		e = aU
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kA = m.G43
	if kz == kA {
		goto cS
	}
	fT = -2147483647
	an = F
	fU = b + 68
	bR = 0
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	fV = 0
	ao = Fn11940(m, an, fU, fT, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn11915(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fW {
		goto aM
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fX
	if fX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aM:
	if ao == 0 {
		aV = fO
		goto j
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fY {
		goto k
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fZ
	if fZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto k
cj:
	jU = m.Env.PyObject_GetAttr(m, c, e5)
	a = m.M
	o = jU
	goto ck
cl:
	e8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e8 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e8 + 1
cU:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e9
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	u = m.Env.PyObject_VectorcallMethod(m, jW, b+64, int32(-2147483647), e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	fa = *(*int32)(unsafe.Add(a, uint32(o)))
	if fa < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
F:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	if u == aR {
		Z = e7
		w = aR
		x = aR
		goto e
	}
	jX = m.G31
	if u == jX {
		goto aN
	}
	jY = m.G30
	if u == jY {
		goto aN
	}
	jZ = m.G5
	if u != jZ {
		goto cW
	}
aN:
	j0 = m.G31
	fg = base.B2i32(u == j0)
cX:
	fh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fh {
		goto aO
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fi
	if fi != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aO:
	if fg == 0 {
		goto at
	}
	bM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11948(m, bM, b+128, b+124, b+120)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fj + 1
cY:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fk
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aS = m.Env.PyObject_VectorcallMethod(m, j2, b+64, int32(-2147483647), fk)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aP
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	if aS == 0 {
		goto cZ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fn {
		goto aQ
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fo
	if fo != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aQ:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11915(m, j3)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11915(m, j4)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11915(m, j5)
	a = m.M
	goto k
cV:
	bL = fa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL == 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fc = bL
c1:
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fd
	if fd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto F
c0:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fb {
		goto F
	}
	fc = fb
	goto c1
cW:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if ff < fe {
		f3 = fe
		goto aF
	}
	fg = ff
	goto cX
cZ:
	bN = m.G1
	Fn11952(m, bN+103148, 116, bN+1743)
	a = m.M
	Fn12132(m, bM, b+132, b+140, b+136)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[92])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(j6)+76))
	if fq == 0 {
		goto c2
	}
	j7 = m.G30
	j8 = m.T0[fq].(func(*base.Module, int32, int32, int32) int32)(m, c, fp, j7)
	a = m.M
	fr = j8
c3:
	fs = 0
	if fs <= fr {
		goto c4
	}
	ft = 118
c5:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11950(m, bM, kf, kg, kh)
	a = m.M
	d = ft
	e = fs
	goto a
c2:
	j9 = m.G30
	ka = m.Env.PyObject_SetAttr(m, c, fp, j9)
	a = m.M
	fr = ka
	goto c3
c4:
	kb = m.Env.PyThreadState_Get(m)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11962(m, kb, kc, kd, ke)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	ft = 119
	goto c5
cK:
	kl = m.Env.PyObject_GetAttr(m, c, fu)
	a = m.M
	l = kl
	goto cL
cN:
	kp = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	E = kp
	goto cO
cP:
	kt = m.Env.PyObject_GetAttr(m, c, fz)
	a = m.M
	P = kt
	goto cQ
cS:
	bP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fP {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fP + 1
c6:
	fQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fQ {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fQ + 1
c7:
	fR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fR {
		goto aR
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fS
	if fS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aR:
	fT = 2
	an = bP
	fU = b + 64
	bR = bQ
	goto cT
}
func Fn12920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hc, b, cb, hd, aR, cc, bh, cd, bi, ce, bj, he, hf, bk, cf, bl int32
	var cg, aS, hg, hh, hi, bm, hj, hk, ch, bn, bo, ci, hl, cj, ck, bp int32
	var ad, ae, hm, hn, ho, hp, cl, c, j, C, cm, hq, hr, bq, hs, ht int32
	var hu, hv, hw, hx, af, cn, br, hy, hz, co, cp, cq, cr, hA, hB, hC int32
	var bs, cs, ct, e, hD, hE, hF, hG, cu, cv, cw, cx, cy, cz, hH, cA int32
	var hI, cB, hJ, hK, q, cC, cD, hL, hM, hN, hO, cE, cF, cG, cH, cI int32
	var hP, cJ, hQ, cK, hR, hS, r, hT, hU, hV, hW, cL, cM, cN, cO, cP int32
	var cQ, hX, cR, hY, cS, hZ, h0, g, cT, h1, bt, h2, aw, cU, cV, h3 int32
	var h4, h5, bu, bv, cW, h6, cX, h7, cY, h8, h9, s, cZ, ia, ib, ic int32
	var id, c0, c1, c2, c3, c4, bw, u, ie, bx, S, ig, c5, by, c6, bz int32
	var c7, ih, I, J, K, c8, ii, bA, ij, ax, c9, da, ik, il, im, db int32
	var bB, L, in, dc, io, dd, ip, iq, v, de, df, ir, dg, is, dh, it int32
	var iu, T, iv, iw, ag, ay, di, dj, bC, bD, dk, dl, N, U, aT, aU int32
	var dm, ah, dn, do, dp, dq, dr, ds, ix, dt, du, dv, dw, dx, dy, dz int32
	var az, aA, iy, iz, dA, iA, dB, iB, iC, iD, iE, iF, ai, dC, dD, dE int32
	var iG, bE, dF, iH, iI, dG, f, dH, bF, dI, iJ, dJ, iK, iL, iM, iN int32
	var iO, dK, dL, dM, dN, iP, iQ, iR, iS, iT, iU, iV, dO, l, dP, iW int32
	var dQ, iX, dR, iY, iZ, V, bG, i0, i1, W, dS, dT, i2, dU, i3, dV int32
	var i4, i5, dW, dX, dY, dZ, d0, d1, i6, i7, d2, aV, d3, d4, d5, d6 int32
	var bH, bI, bJ, aW, aj, d7, d8, i8, i9, ja, jb, jc, jd, bK, d9, ea int32
	var je, eb, jf, bL, ec, ed, ee, ef, bM, eg, eh, ei, ej, jg, ak, ek int32
	var el, em, en, aX, eo, ep, eq, jh, ji, er, al, es, et, jj, eu, jk int32
	var bN, ev, ew, bO, ex, ey, ez, eA, O, jl, eB, jm, eC, jn, eD, jo int32
	var k, eE, jp, eF, jq, eG, jr, js, X, eH, eI, jt, eJ, ju, eK, jv int32
	var jw, am, jx, jy, aB, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var P, Y, jz, eW, jA, eX, jB, jC, aY, Z, bP, eY, eZ, e0, jD, e1 int32
	var jE, e2, jF, jG, e3, e4, e5, e6, e7, e8, bQ, jH, jI, aC, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, bR, fm, fn, aa, jJ int32
	var fo, jK, fp, jL, jM, d, bS, fq, fr, aD, jN, fs, jO, jP, bT, ft int32
	var jQ, fu, fv, jR, aZ, fw, jS, aE, bU, fx, bV, fy, fz, fA, fB, aF int32
	var fC, bW, bX, bY, jT, jU, bZ, fD, jV, b0, fE, jW, fF, fG, D, jX int32
	var jY, jZ, j0, j1, a0, fH, fI, j2, j3, j4, fJ, j5, j6, fK, j7, j8 int32
	var j9, ka, kb, fL, kc, kd, ke, kf, E, kg, kh, ki, kj, kk, a1, fM int32
	var fN, kl, km, aG, fO, a2, F, kn, ko, kp, kq, kr, a3, fP, fQ, b1 int32
	var b2, Q, fR, h, fS, fT, fU, fV, fW, fX, ks, b3, kt, aH, fY, fZ int32
	var ku, kv, kw, b4, b5, f0, ab, kx, f1, ky, f2, kz, kA, w, f3, f4 int32
	var f5, kB, kC, a4, a5, f6, f7, f8, f9, an, aI, ga, gb, kD, kE, gc int32
	var a6, gd, ge, gf, gg, gh, gi, gj, gk, kF, gl, kG, gm, kH, kI, i int32
	var b6, b7, gn, kJ, kK, ao, b8, gp, gq, gr, kL, kM, kN, kO, kP, kQ int32
	var kR, kS, gs, gt, kT, ac, ap, gu, gv, kU, gw, kV, gx, kW, kX, gy int32
	var gz, gA, gB, gC, gD, gE, a7, a8, b9, gF, gG, n, o, p, x, y int32
	var z, A, B, a9, gH, gI, ca, gJ, gK, aq, ar, as, at, aJ, gL, aK int32
	var gM, gN, ba, gO, gP, gQ, gR, bb, gS, gT, gU, gV, gW, aL, aM, aN int32
	var R, gX, gY, G, H, t, gZ, g0, bc, g1, g2, bd, g3, g4, aO, be int32
	var kY, kZ, k0, bf, g5, g6, bg, g7, g8, g9, aP, aQ int32
	var k1, k2, k3, ha, hb int64
	var k4, k5, au, av, k6 float64
	_, _ = hi, k0
	hc = m.G0
	b = hc - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cb = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hd
	k1 = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k1
	if l3 == 0 {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto l
	}
	if aR == 0 {
		goto Q
	}
	cc = l1 + l2<<2
	switch l2 {
	case 0:
		goto aY
	case 1:
		goto R
	case 2:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 71449
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS + 30796
	hg = m.G10
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, aS+124823, b)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto v
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < g7 {
		goto v
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g8
	if g8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
v:
	g9 = m.G1
	Fn12702(m, g9+71320, 718, g9+903)
	a = m.M
	aP = 0
	aQ = b
n:
	m.G0 = aQ + 112
	return aP
l:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bf == 0 {
		goto m
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g5 {
		goto m
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g6
	if g6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be + 71449
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be + 30796
	kY = m.G10
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, be+124823, b+32)
	a = m.M
	goto l
a1:
	aO = ad + 2
	goto g
a2:
	aO = ad + 3
	goto g
o:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cm + 1
a3:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[118])))
	if hr == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(bq)+84))
	ht = m.G38
	if bq == ht {
		goto h
	}
	if hs&134217728 != 0 {
		goto h
	}
	hu = m.G38
	hv = m.Env.PyType_IsSubtype(m, bq, hu)
	a = m.M
	if hv != 0 {
		goto h
	}
	hw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hx = m.G82
	if hw == hx {
		goto h
	}
	af = m.Env.PyObject_Repr(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	cn = 719
	if af == 0 {
		gJ = cn
		goto S
	}
	br = 0
	hy = m.G23
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	Fn12692(m, hz, af, br, br)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
T:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	aq = cq
	ar = j
	as = cn
	at = br
i:
	aJ = aq
	gL = ar
	aK = 0
	gM = as
	gN = at
a4:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto w
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gO {
		goto w
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gP
	if gP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gQ {
		goto x
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gR
	if gR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bb == 0 {
		goto y
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gS {
		goto y
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gT
	if gT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gU {
		goto z
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gV
	if gV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	gW = m.G1
	Fn12702(m, gW+71320, gM, gW+903)
	a = m.M
	aL = 0
	aM = b
	aN = gL
	R = gN
p:
	if R == 0 {
		goto A
	}
	gX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gX {
		goto A
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gY
	if gY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	G = aL
	H = aN
	t = aM
j:
	if H == 0 {
		goto B
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gZ {
		goto B
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g0
	if g0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	bc = *(*int32)(unsafe.Add(a, uint32(t)+56))
	if bc == 0 {
		goto C
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g1 {
		goto C
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g2
	if g2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
C:
	bd = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if bd == 0 {
		aP = G
		aQ = t
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g3 {
		aP = G
		aQ = t
		goto n
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = g4
	if g4 != 0 {
		aP = G
		aQ = t
		goto n
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aP = G
	aQ = t
	goto n
U:
	ch = (2 - l2) & 3
	if ch == 0 {
		bp = l2
		goto a5
	}
	bn = l2
	bo = b + 56 + l2<<2
	ci = ch
a6:
	hl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if hl == 0 {
		aO = bn
		goto g
	}
	cj = bn + 1
	ck = ci + -1
	if ck != 0 {
		bn = cj
		bo = bo + 4
		ci = ck
		goto a6
	}
	bp = cj
a5:
	if uint32(l2+1) < 3 {
		goto o
	}
	ad = bp
	ae = b + 56 + bp<<2
a7:
	hm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if hm == 0 {
		aO = ad
		goto g
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if hn != 0 {
		goto a8
	}
	aO = ad + 1
	goto g
aY:
	bm = 0
	hj = m.G1
	hk = Fn12822(m, l3, cc, b+64, bm, b+56, l2, aR, hj+71449, bm)
	a = m.M
	if hk < bm {
		goto l
	}
	goto U
Q:
	if l2 != 2 {
		goto a0
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cf + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cg {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cg + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	goto o
R:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ce {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ce + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = 0
	he = m.G1
	hf = Fn12822(m, l3, cc, b+64, bj, b+56, l2, aR, he+71449, bj)
	a = m.M
	if hf < bj {
		goto l
	}
	if 1 < uint32(l2) {
		goto o
	}
	goto U
aZ:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cd {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cd + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	goto R
a8:
	ho = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if ho == 0 {
		goto a1
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if hp == 0 {
		goto a2
	}
	cl = ad + 4
	if cl != 2 {
		ad = cl
		ae = ae + 16
		goto a7
	}
	goto o
S:
	gK = 0
	aq = gK
	ar = j
	as = gJ
	at = gK
	goto i
h:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hA = m.G38
	if cr == hA {
		goto V
	}
	hB = m.G38
	hC = m.Env.PyType_IsSubtype(m, cr, hB)
	a = m.M
	if hC != 0 {
		goto V
	}
	e = j
bd:
	hD = m.G31
	if e == hD {
		goto W
	}
	hE = m.G30
	if e == hE {
		goto W
	}
	hF = m.G5
	if e != hF {
		goto be
	}
W:
	hG = m.G31
	cw = base.B2i32(e == hG)
bf:
	if cw != 0 {
		goto bg
	}
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		G = cx
		H = e
		t = b
		goto j
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	G = cz
	H = e
	t = b
	goto j
V:
	bs = m.Env.PyMemoryView_FromObject(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	if bs == 0 {
		gJ = 721
		goto S
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto X
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e = bs
	goto bd
D:
	aq = 0
	ar = e
	as = ca
	at = cD
	goto i
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a9 == 0 {
		goto E
	}
	gH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gH {
		goto E
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gI
	if gI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
E:
	aJ = x
	gL = y
	aK = z
	gM = A
	gN = B
	goto a4
b:
	x = n
	y = e
	z = o
	A = p
	B = 0
	goto c
be:
	cu = 0
	cv = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cu <= cv {
		cw = cv
		goto bf
	}
	n = 0
	o = cu
	p = 722
	goto b
bg:
	hH = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[119])))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if cB == 0 {
		goto bh
	}
	hJ = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, cA)
	a = m.M
	q = hJ
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	cC = 725
	cD = 0
	if q == cD {
		ca = cC
		goto D
	}
	hL = m.G31
	if q == hL {
		goto Y
	}
	hM = m.G30
	if q == hM {
		goto Y
	}
	hN = m.G5
	if q != hN {
		goto bj
	}
Y:
	hO = m.G31
	cG = base.B2i32(q == hO)
bk:
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	if cG != 0 {
		goto bl
	}
	hP = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[120])))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if cK == 0 {
		goto bm
	}
	hR = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	r = hR
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	if r == 0 {
		ca = cC
		goto D
	}
	hT = m.G31
	if r == hT {
		goto aa
	}
	hU = m.G30
	if r == hU {
		goto aa
	}
	hV = m.G5
	if r != hV {
		goto bo
	}
aa:
	hW = m.G31
	cN = base.B2i32(r == hW)
bp:
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	if cN == cQ {
		goto bq
	}
bl:
	hX = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[119])))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if cS == 0 {
		goto br
	}
	hZ = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	g = hZ
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	if g != 0 {
		goto bt
	}
	ca = 726
	goto D
bh:
	hK = m.Env.PyObject_GetAttr(m, c, cA)
	a = m.M
	q = hK
	goto bi
ac:
	n = 0
	o = gG
	p = 725
	goto b
bj:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cF < cE {
		gG = cE
		goto ac
	}
	cG = cF
	goto bk
F:
	gF = 0
	n = gF
	o = gF
	p = b9
	goto b
q:
	n = 0
	o = a7
	p = a8
	goto b
ad:
	jJ = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[121])))
	jK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if fp == 0 {
		goto bu
	}
	jL = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, aa, fo)
	a = m.M
	d = jL
bv:
	bS = 726
	if d == 0 {
		b9 = bS
		goto F
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fq {
		goto ae
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fr
	if fr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jN = m.G35
	if aD != jN {
		goto bw
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = m.G35
	if fs != jO {
		goto bx
	}
	k4 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	k5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(k4, k5) == 0 {
		goto d
	}
	h = 1
a:
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fS {
		goto af
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fT
	if fT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fU {
		goto ag
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fV
	if fV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	if h == 0 {
		goto G
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fW
	fX = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[122])))
	b3 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[123])))
	kt = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, ks, b3, kt)
	a = m.M
	if aH == fW {
		goto by
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fY + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	ab = aH
bA:
	kx = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[124])))
	ky = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(ky)+72))
	if f2 == 0 {
		goto bB
	}
	kz = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, ab, f1)
	a = m.M
	w = kz
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	f3 = 727
	if w == 0 {
		b9 = f3
		goto F
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f4 {
		goto ah
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f5
	if f5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	kB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kC = m.G43
	if kB == kC {
		goto bD
	}
	an = 0
	aI = w
	ga = b + 68
	gb = -2147483647
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kE
	gc = 0
	a6 = Fn12691(m, aI, ga, gb, gc)
	a = m.M
	if an == gc {
		goto H
	}
	gd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gd {
		goto H
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ge
	if ge != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
H:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gg {
		goto ai
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gh
	if gh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ai:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gi
	if a6 == gi {
		a7 = gf
		a8 = f3
		goto q
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gj {
		goto G
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gk
	if gk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
G:
	kF = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[119])))
	kG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(kG)+72))
	if gm == 0 {
		goto bF
	}
	kH = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, c, gl)
	a = m.M
	i = kH
bG:
	b6 = 0
	b7 = 729
	if i == b6 {
		a7 = b6
		a8 = b7
		goto q
	}
	gn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kJ = m.G36
	kK = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[126])))
	if gn != kJ {
		goto bH
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b8&1 == 0 {
		goto bI
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gp {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gp + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = ao
bK:
	gu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gu {
		goto aj
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gv
	if gv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	kU = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[119])))
	kV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(kV)+76))
	if gx == 0 {
		goto bL
	}
	kW = m.T0[gx].(func(*base.Module, int32, int32, int32) int32)(m, c, gw, ap)
	a = m.M
	gy = kW
bM:
	gz = 0
	if gy < gz {
		a7 = gz
		a8 = b7
		goto q
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gA {
		goto ak
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gB
	if gB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gC = m.G5
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < gD {
		G = gC
		H = e
		t = b
		goto j
	}
	gE = m.G5
	*(*int32)(unsafe.Add(a, uint32(gE))) = gD + 1
	G = gE
	H = e
	t = b
	goto j
bq:
	h6 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[127])))
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if cY == 0 {
		goto bN
	}
	h8 = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	s = h8
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	cZ = 732
	if s == 0 {
		b9 = cZ
		goto F
	}
	ia = m.G31
	if s == ia {
		goto al
	}
	ib = m.G30
	if s == ib {
		goto al
	}
	ic = m.G5
	if s != ic {
		goto bP
	}
al:
	id = m.G31
	c2 = base.B2i32(s == id)
bQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto am
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	if c2 == bw {
		goto bR
	}
	P = e
	Y = bw
I:
	jz = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[127])))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if eX == 0 {
		goto bS
	}
	jB = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, c, eW)
	a = m.M
	aY = jB
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	if aY != 0 {
		goto bU
	}
	e5 = 0
bV:
	fg = e5
	fh = 750
bW:
	x = 0
	y = P
	z = fg
	A = fh
	B = Y
	goto c
bm:
	hS = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	r = hS
	goto bn
bo:
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cM < cL {
		gG = cL
		goto ac
	}
	cN = cM
	goto bp
br:
	h0 = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	g = h0
	goto bs
bt:
	cT = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[122])))
	bt = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[128])))
	h2 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, h1, bt, h2)
	a = m.M
	if aw == 0 {
		goto bX
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cU {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cU + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	aa = aw
	goto ad
bX:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto an
	}
	h3 = m.G11
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, cV, h4)
	a = m.M
	if h5 != 0 {
		goto bZ
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	n = bu
	o = bu
	p = 726
	goto b
an:
	bv = Fn12705(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	if bv != 0 {
		aa = bv
		goto ad
	}
	cW = 0
	n = cW
	o = cW
	p = 726
	goto b
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bN:
	h9 = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	s = h9
	goto bO
bP:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if c1 < c0 {
		a7 = c0
		a8 = cZ
		goto q
	}
	c2 = c1
	goto bQ
ao:
	Fn12832(m, u, J, I, K)
	a = m.M
	fn = 0
	n = fn
	o = fn
	p = fm
	goto b
ap:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(fj))) = bR
	*(*int32)(unsafe.Add(a, uint32(fk))) = bR
	*(*int32)(unsafe.Add(a, uint32(fi))) = bR
	fm = fl
	goto ao
bR:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(u)+92))
	bx = ie
b0:
	S = *(*int32)(unsafe.Add(a, uint32(bx)))
	if S == 0 {
		goto b1
	}
	ig = m.G5
	if S != ig {
		goto b2
	}
b1:
	c5 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if c5 != 0 {
		bx = c5
		goto b0
	}
	by = 0
	I = by
	J = by
	K = by
b3:
	c8 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[122])))
	bA = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[129])))
	ij = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ii, bA, ij)
	a = m.M
	if ax == 0 {
		goto b4
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c9 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = c9 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	L = ax
b6:
	in = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[130])))
	io = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if dd == 0 {
		goto b7
	}
	ip = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, L, dc)
	a = m.M
	v = ip
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	if v == 0 {
		az = L
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < de {
		goto aq
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = df
	if df != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	ir = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[131])))
	is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if dh == 0 {
		goto b9
	}
	it = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	T = it
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	if T != 0 {
		goto cb
	}
	az = 0
r:
	Fn12674(m, az)
	a = m.M
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	iy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12674(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	iz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn12674(m, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	dA = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if dA == aA {
		dB = aA
		goto cc
	}
	iA = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	dB = iA
cc:
	iB = m.G79
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.G80
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = Fn12738(m, dB, iE, iC)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if iF == 0 {
		goto cd
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = dC
	if ai == dC {
		goto J
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dD {
		goto J
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dE
	if dE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	iG = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[132])))
	dF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dF {
		dG = bE
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dF + 1
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[132])))
	dG = iI
ce:
	Fn12832(m, u, J, I, K)
	a = m.M
	f = dG
s:
	dH = 0
	bF = 744
	dI = m.Env.PyObject_Size(m, e)
	a = m.M
	if dI != -1 {
		goto cf
	}
	x = 0
	y = e
	z = dH
	A = bF
	B = f
	goto c
b2:
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c6 + 1
cg:
	bz = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < c7 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = c7 + 1
ch:
	ih = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	I = S
	J = bz
	K = ih
	goto b3
cf:
	ak = m.Env.PyLong_FromSsize_t(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	if ak != 0 {
		goto ci
	}
	x = 0
	y = e
	z = dH
	A = bF
	B = f
	goto c
cd:
	if ai != 0 {
		goto cj
	}
	dJ = 0
ck:
	iK = m.G76
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.G75
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = Fn12738(m, dJ, iN, iL)
	a = m.M
	if iO == 0 {
		goto cl
	}
	dK = m.G1
	Fn12702(m, dK+71320, 735, dK+903)
	a = m.M
	dL = b + 100
	dM = b + 104
	dN = b + 108
	Fn12840(m, u, dL, dM, dN)
	a = m.M
	iP = m.Env.PyThreadState_Get(m)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	iR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn12730(m, iP, iQ, iR, iS)
	a = m.M
	fi = dN
	fj = dM
	fk = dL
	fl = 739
	goto ap
b4:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto ar
	}
	ik = m.G11
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_GivenExceptionMatches(m, da, il)
	a = m.M
	if im != 0 {
		goto cm
	}
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	az = db
	goto r
ar:
	bB = Fn12705(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	if bB != 0 {
		L = bB
		goto b6
	}
	az = 0
	goto r
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
b7:
	iq = m.Env.PyObject_GetAttr(m, L, dc)
	a = m.M
	v = iq
	goto b8
b9:
	iu = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	T = iu
	goto ca
cb:
	iv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iw = m.G43
	if iv == iw {
		goto cn
	}
	N = 0
	U = v
	aT = b + 68
	aU = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	dm = 0
	ah = Fn12691(m, U, aT, aU, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if N == dm {
		goto L
	}
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dn {
		goto L
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = do
	if do != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	dp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dp {
		goto as
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dq
	if dq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dr {
		goto at
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ds
	if ds != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ah != 0 {
		goto co
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+108))
	az = ix
	goto r
cn:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+12))
	di = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < di {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = di + 1
cp:
	dj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dj {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dj + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	bC = 3
	bD = b + 64
	dk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dk {
		N = ay
		U = ag
		aT = bD
		aU = bC
		goto K
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dl
	if dl != 0 {
		N = ay
		U = ag
		aT = bD
		aU = bC
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	N = ay
	U = ag
	aT = bD
	aU = bC
	goto K
co:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dt
	if J == dt {
		goto M
	}
	du = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < du {
		goto M
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dv
	if dv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if I == 0 {
		goto N
	}
	dw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dw {
		goto N
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dx
	if dx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if K == 0 {
		f = ah
		goto s
	}
	dy = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dy {
		f = ah
		goto s
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dz
	if dz != 0 {
		f = ah
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	f = ah
	goto s
cj:
	iJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dJ = iJ
	goto ck
cl:
	iT = m.G70
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = Fn12831(m, u, iU)
	a = m.M
	if iV == 0 {
		fm = 735
		goto ao
	}
	dO = m.G1
	Fn12702(m, dO+71320, 735, dO+903)
	a = m.M
	Fn12840(m, u, b+108, b+104, b+100)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dP + 1
cr:
	iW = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[119])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if dR == 0 {
		goto cs
	}
	iY = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	V = iY
ct:
	bG = 741
	if V != 0 {
		goto cu
	}
	d5 = 0
	d6 = bG
cv:
	bH = 0
	bI = d5
	bJ = d6
au:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	Fn12674(m, bI)
	a = m.M
	Fn12674(m, bH)
	a = m.M
	Fn12841(m, aW, b+84, b+80, b+76)
	a = m.M
	Fn12840(m, aW, b+96, b+92, b+88)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d7 {
		goto av
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d8
	if d8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12832(m, aW, i8, i9, ja)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12730(m, aW, jb, jc, jd)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	fi = b + 76
	fj = b + 80
	fk = b + 84
	fl = bJ
	goto ap
cs:
	iZ = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	V = iZ
	goto ct
cw:
	d9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d9 {
		goto aw
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ea
	if ea != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aw:
	je = m.G5
	eb = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < eb {
		goto cx
	}
	jf = m.G5
	*(*int32)(unsafe.Add(a, uint32(jf))) = eb + 1
cx:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ec = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ec {
		goto ax
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ed
	if ed != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto ay
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ef
	if ef != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eg = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eg {
		goto az
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eh
	if eh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto aA
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn12832(m, u, J, I, K)
	a = m.M
	jg = m.G5
	G = jg
	H = e
	t = b
	goto j
cu:
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[126])))
	W = Fn12891(m, V, i1, 1)
	a = m.M
	if W == 0 {
		bH = V
		bI = 0
		bJ = bG
		goto au
	}
	dS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dS {
		goto aB
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dT
	if dT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aB:
	i2 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[119])))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(i3)+76))
	if dV == 0 {
		goto cy
	}
	i4 = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, c, dU, W)
	a = m.M
	dW = i4
cz:
	dX = 0
	if dW < dX {
		bH = dX
		bI = W
		bJ = bG
		goto au
	}
	dY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dY {
		goto aC
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dZ
	if dZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d0 + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	d1 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d2 = 0
	aV = m.Env.PyObject_VectorcallMethod(m, i7, b+64, int32(-2147483645), d2)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto aD
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if aV != 0 {
		goto cw
	}
	d5 = d2
	d6 = 742
	goto cv
cy:
	i5 = m.Env.PyObject_SetAttr(m, c, dU, W)
	a = m.M
	dW = i5
	goto cz
ci:
	ek = 0
	el = Fn12921(m, f, ak)
	a = m.M
	if !(ek <= el) {
		x = 0
		y = e
		z = ek
		A = bF
		B = f
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < em {
		goto aE
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = en
	if en != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	if el == aX {
		goto cB
	}
	eo = m.G5
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if ep <= 1073741823 {
		goto cC
	}
	aL = eo
	aM = b
	aN = e
	R = f
	goto p
cB:
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[132])))
	er = Fn12922(m, f, ji)
	a = m.M
	if 0 <= er {
		goto cD
	}
	x = 0
	y = e
	z = aX
	A = 746
	B = f
	goto c
cC:
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = ep + 1
	aL = eq
	aM = b
	aN = e
	R = f
	goto p
cD:
	if er != 0 {
		goto cE
	}
	O = e
cF:
	jl = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[135])))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if eC == 0 {
		goto cG
	}
	jn = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, c, eB)
	a = m.M
	k = jn
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if k != 0 {
		goto cI
	}
	aq = 0
	ar = O
	as = 748
	at = f
	goto i
cG:
	jo = m.Env.PyObject_GetAttr(m, c, eB)
	a = m.M
	k = jo
	goto cH
aF:
	eD = 0
	x = eD
	y = e
	z = eD
	A = es
	B = f
	goto c
cE:
	al = m.Env.PyMemoryView_FromObject(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	es = 747
	if al == 0 {
		x = 0
		y = e
		z = aX
		A = es
		B = f
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < et {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = et + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	jj = m.G5
	if f != jj {
		goto cK
	}
	bN = 0
aG:
	ev = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ev {
		goto aH
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ew
	if ew != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aH:
	bO = m.Env.PySequence_GetSlice(m, al, bN, int32(2147483647))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	if bO == 0 {
		goto aF
	}
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		goto aI
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ey
	if ey != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		goto aJ
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eA
	if eA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	O = bO
	goto cF
cK:
	eu = Fn12899(m, f)
	a = m.M
	if eu != -1 {
		bN = eu
		goto aG
	}
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk != 0 {
		goto aF
	}
	bN = -1
	goto aG
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	eE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eE {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eE + 1
cL:
	jp = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[131])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if eG == 0 {
		goto cM
	}
	jr = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, c, eF)
	a = m.M
	X = jr
cN:
	eH = 0
	eI = 748
	if X != 0 {
		goto cO
	}
	x = eH
	y = O
	z = 0
	A = eI
	B = f
	goto c
cM:
	js = m.Env.PyObject_GetAttr(m, c, eF)
	a = m.M
	X = js
	goto cN
cO:
	jt = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[136])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if eK == 0 {
		goto cP
	}
	jv = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, c, eJ)
	a = m.M
	am = jv
cQ:
	if am != 0 {
		goto cR
	}
	x = eH
	y = O
	z = X
	A = eI
	B = f
	goto c
cP:
	jw = m.Env.PyObject_GetAttr(m, c, eJ)
	a = m.M
	am = jw
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aB = m.Env.PyObject_VectorcallMethod(m, jy, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eL {
		goto aK
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eM
	if eM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eN {
		goto aL
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eO
	if eO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aL:
	eP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eP {
		goto aM
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eQ
	if eQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aM:
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eR {
		goto aN
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eS
	if eS != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aN:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eT
	if aB == 0 {
		aq = eT
		ar = O
		as = 748
		at = f
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eU {
		P = O
		Y = f
		goto I
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eV
	if eV != 0 {
		P = O
		Y = f
		goto I
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	P = O
	Y = f
	goto I
bS:
	jC = m.Env.PyObject_GetAttr(m, c, eW)
	a = m.M
	aY = jC
	goto bT
cS:
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e6 {
		goto aO
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e7
	if e7 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e8 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e8 + 1
cT:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, jI, b+64, int32(-2147483647), bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto aP
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aC != 0 {
		goto cU
	}
	fg = bQ
	fh = 751
	goto bW
bU:
	Z = Fn12890(m, aY, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	if Z == 0 {
		aq = 0
		ar = P
		as = 750
		at = Y
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eY {
		goto aQ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = eZ
	if eZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aQ:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e0
	jD = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[127])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(jE)+76))
	if e2 == e0 {
		goto cV
	}
	jF = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, c, e1, Z)
	a = m.M
	e3 = jF
cW:
	e4 = 0
	if e4 <= e3 {
		goto cS
	}
	e5 = e4
	goto bV
cV:
	jG = m.Env.PyObject_SetAttr(m, c, e1, Z)
	a = m.M
	e3 = jG
	goto cW
cU:
	fb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fb {
		goto aR
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fc
	if fc != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fd = m.G5
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < fe {
		aL = fd
		aM = b
		aN = P
		R = Y
		goto p
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = fe + 1
	aL = ff
	aM = b
	aN = P
	R = Y
	goto p
bu:
	jM = m.Env.PyObject_GetAttr(m, aa, fo)
	a = m.M
	d = jM
	goto bv
e:
	fR = 0
	if Q < fR {
		n = d
		o = fR
		p = bS
		goto b
	}
	h = Q
	goto a
O:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	Q = b1
	goto e
cX:
	kn = m.G31
	if F == kn {
		goto aS
	}
	ko = m.G30
	if F == ko {
		goto aS
	}
	kp = m.G5
	if F != kp {
		goto cY
	}
aS:
	kq = m.G31
	a3 = base.B2i32(F == kq)
cZ:
	fP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fP {
		Q = a3
		goto e
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fQ
	if fQ != 0 {
		Q = a3
		goto e
	}
	b1 = a3
	b2 = F
	goto O
t:
	n = d
	o = 0
	p = bS
	goto b
aT:
	F = m.Env.PyObject_RichCompare(m, g, d, int32(5))
	a = m.M
	if F != 0 {
		goto cX
	}
	goto t
u:
	h = int32(uint32(a2^-1) >> 31)
	goto a
P:
	if aG != 0 {
		goto c0
	}
	h = 1
	goto a
d:
	h = 0
	goto a
c1:
	kl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	km = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = kl - km
	goto P
f:
	E = m.Env.PyObject_RichCompare(m, g, d, int32(5))
	a = m.M
	if E == 0 {
		goto t
	}
	kg = m.G31
	if E == kg {
		goto aU
	}
	kh = m.G30
	if E == kh {
		goto aU
	}
	ki = m.G5
	if E != ki {
		goto c2
	}
aU:
	kj = m.G31
	a1 = base.B2i32(E == kj)
c3:
	fM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fM {
		Q = a1
		goto e
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fN
	if fN != 0 {
		Q = a1
		goto e
	}
	b1 = a1
	b2 = E
	goto O
bw:
	jR = m.G36
	if aD != jR {
		goto c4
	}
	aZ = 1
	if g == d {
		h = aZ
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jS = m.G36
	if fw != jS {
		goto c5
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE != bU {
		goto c6
	}
	aF = int32(uint32(aE) >> 3)
c7:
	if aF == 0 {
		h = aZ
		goto a
	}
	if aF == 1 {
		goto c1
	}
	fC = aF<<2 + 8
	bW = g + fC
	bX = aF
	bY = d + fC
c8:
	jT = *(*int32)(unsafe.Add(a, uint32(bW)))
	jU = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = jT - jU
	if uint32(bX) < 2 {
		aG = bZ
		goto P
	}
	fD = -4
	if bZ == 0 {
		bW = bW + fD
		bX = bX + -1
		bY = bY + fD
		goto c8
	}
	aG = bZ
	goto P
bx:
	jP = m.G36
	if fs != jP {
		goto f
	}
	au = *(*float64)(unsafe.Add(a, uint32(g)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bT) {
		goto c9
	}
	ft = 1
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ge(au, base.F64_convert_i32_s(jQ*(ft-bT&3))) == 0 {
		goto d
	}
	h = ft
	goto a
c9:
	if uint64(base.I64_reinterpret_f64(au)<<1) < 18437736874454810624 {
		goto da
	}
	if base.F64_ge(au, float64(0)) == 0 {
		goto d
	}
	h = 1
	goto a
da:
	fu = bT & 3
	if base.F64_ge(au, float64(0)) == 0 {
		goto db
	}
	fv = 1
	if uint32(fv) < uint32(fu) {
		h = fv
		goto a
	}
	if base.F64_lt(au, float64(1.073741824e+09)) != 0 {
		goto d
	}
	goto aT
db:
	if fu == 0 {
		goto d
	}
	if base.F64_gt(au, float64(-1.073741824e+09)) == 0 {
		goto aT
	}
	h = 1
	goto a
c4:
	j2 = m.G17
	if aD != j2 {
		goto dc
	}
	if g != d {
		goto dd
	}
	h = 1
	goto a
c5:
	jV = m.G35
	if fw != jV {
		goto f
	}
	av = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(b0) {
		goto de
	}
	fE = 1
	jW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_le(av, base.F64_convert_i32_s(jW*(fE-b0&3))) != 0 {
		h = fE
		goto a
	}
	goto d
c6:
	fx = 3
	bV = aE & fx
	fy = bU & fx
	if !(uint32(bV) <= uint32(fy)) {
		a2 = -1
		goto u
	}
	if !(uint32(fy) <= uint32(bV)) {
		a2 = 1
		goto u
	}
	fz = 3
	fA = int32(uint32(aE) >> (uint(fz) % 32))
	fB = (fA - int32(uint32(bU)>>(uint(fz)%32))) * (1 - bV)
	if fB != 0 {
		a2 = fB
		goto u
	}
	aF = fA
	goto c7
de:
	if uint64(base.I64_reinterpret_f64(av)<<1) < 18437736874454810624 {
		goto df
	}
	if base.F64_le(av, float64(0)) == 0 {
		goto d
	}
	h = aZ
	goto a
df:
	fF = b0 & 3
	if base.F64_ge(av, float64(0)) == 0 {
		goto dg
	}
	fG = 1
	if uint32(fG) < uint32(fF) {
		goto d
	}
	if base.F64_lt(av, float64(1.073741824e+09)) != 0 {
		h = fG
		goto a
	}
dh:
	D = m.Env.PyObject_RichCompare(m, g, d, int32(5))
	a = m.M
	if D == 0 {
		goto t
	}
	jX = m.G31
	if D == jX {
		goto aV
	}
	jY = m.G30
	if D == jY {
		goto aV
	}
	jZ = m.G5
	if D != jZ {
		goto di
	}
aV:
	j0 = m.G31
	a0 = base.B2i32(D == j0)
dj:
	fH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fH {
		Q = a0
		goto e
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fI
	if fI == 0 {
		b1 = a0
		b2 = D
		goto O
	}
	Q = a0
	goto e
dg:
	if fF == 0 {
		h = aZ
		goto a
	}
	if base.F64_gt(av, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto dh
di:
	j1 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	a0 = j1
	goto dj
dc:
	j6 = m.G37
	if aD != j6 {
		goto dk
	}
	if g != d {
		goto dl
	}
	h = 1
	goto a
dd:
	j3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j4 = m.G17
	if j3 != j4 {
		goto f
	}
	fJ = m.Env.PyUnicode_Compare(m, g, d)
	a = m.M
	if fJ != -1 {
		goto dm
	}
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 != 0 {
		goto t
	}
dm:
	h = int32(uint32(fJ^-1) >> 31)
	goto a
dk:
	kb = m.G38
	if aD != kb {
		goto f
	}
	if g != d {
		goto dn
	}
	h = 1
	goto a
dl:
	fK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j7 = m.G37
	if fK == j7 {
		j8 = Fn12923(m, g, d)
		a = m.M
		h = j8
		goto a
	}
	j9 = m.G38
	if fK != j9 {
		goto f
	}
	ka = Fn12924(m, g, d)
	a = m.M
	h = ka
	goto a
dn:
	fL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kc = m.G38
	if fL == kc {
		kd = Fn12925(m, g, d)
		a = m.M
		h = kd
		goto a
	}
	ke = m.G37
	if fL != ke {
		goto f
	}
	kf = Fn12926(m, g, d)
	a = m.M
	h = kf
	goto a
c2:
	kk = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	a1 = kk
	goto c3
c0:
	if aE&2 != 0 {
		goto do
	}
	fO = aG
dp:
	a2 = fO
	goto u
do:
	fO = 0 - aG
	goto dp
cY:
	kr = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	a3 = kr
	goto cZ
by:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto aW
	}
	ku = m.G11
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_GivenExceptionMatches(m, fZ, kv)
	a = m.M
	if kw != 0 {
		goto dq
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	n = b4
	o = b4
	p = 727
	goto b
aW:
	b5 = Fn12705(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	if b5 != 0 {
		ab = b5
		goto bA
	}
	f0 = 0
	n = f0
	o = f0
	p = 727
	goto b
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
bB:
	kA = m.Env.PyObject_GetAttr(m, ab, f1)
	a = m.M
	w = kA
	goto bC
bD:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f6 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = f6 + 1
dr:
	f7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f7 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = f7 + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	f8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f8 {
		goto aX
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f9
	if f9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aX:
	an = a4
	aI = a5
	ga = b + 64
	gb = 2
	goto bE
bF:
	kI = m.Env.PyObject_GetAttr(m, c, gl)
	a = m.M
	i = kI
	goto bG
k:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	if ac == 0 {
		n = i
		o = b6
		p = b7
		goto b
	}
	ap = ac
	goto bK
dt:
	gs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gq != 0 {
		goto du
	}
	gt = gs
dv:
	kT = m.Env.PyLong_FromLong(m, gt+1)
	a = m.M
	ac = kT
	goto k
bH:
	kQ = m.G35
	if gn != kQ {
		goto dw
	}
	k6 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	kR = m.Env.PyFloat_FromDouble(m, base.F64_add(k6, float64(1)))
	a = m.M
	ac = kR
	goto k
bI:
	gq = b8 & 2
	gr = int32(uint32(b8) >> 3)
	if gr == 1 {
		goto dt
	}
	if gr != 2 {
		goto dx
	}
	k2 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	k3 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	ha = k2<<30 | k3
	if gq != 0 {
		goto dy
	}
	hb = ha
dz:
	kL = m.Env.PyLong_FromLongLong(m, hb+1)
	a = m.M
	ac = kL
	goto k
dx:
	kM = m.G36
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+48))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	ac = kP
	goto k
dy:
	hb = 0 - ha
	goto dz
dw:
	kS = m.Env.PyNumber_InPlaceAdd(m, i, ao)
	a = m.M
	ac = kS
	goto k
du:
	gt = 0 - gs
	goto dv
bL:
	kX = m.Env.PyObject_SetAttr(m, c, gw, ap)
	a = m.M
	gy = kX
	goto bM
}
func Fn14376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, hF, b, c, hG, hH, hI, cH, cI, hJ, hK, aH, hL, hM, bv, r int32
	var hN, cJ, af, cK, aI, cL, hO, bw, bx, aJ, cM, hP, by, hQ, ag, cN int32
	var cO, hR, hS, hT, bz, s, hU, cP, bA, hV, cQ, hW, hX, z, P, cR int32
	var cS, cT, cU, cV, cW, cX, cY, bB, cZ, c0, aK, c1, c2, hY, ah, hZ int32
	var h0, h1, h2, h3, h4, h5, bC, bD, bE, c3, c4, c5, c6, c7, c8, aL int32
	var c9, da, h6, bF, h7, db, t, i, h8, dc, h9, ia, ib, ic, id, dd int32
	var bG, de, bH, bI, df, dg, bJ, dh, ie, ai, di, ig, bK, ih, dj, dk int32
	var aM, dl, dm, ii, ij, dn, ik, il, im, in, io, ip, iq, do, dp, ir int32
	var n, is, it, aN, aO, dq, dr, ds, dt, du, aj, Q, dv, dw, bL, dx int32
	var dy, dz, dA, iu, bM, dB, dC, iv, bN, u, iw, dD, ak, dE, aP, dF int32
	var ix, R, al, S, iy, dG, bO, iz, dH, iA, iB, h, dI, iC, iD, iE int32
	var T, dJ, bP, dK, dL, dM, dN, dO, dP, dQ, bQ, dR, dS, aQ, dT, dU int32
	var dV, bR, dW, v, am, w, aR, dX, iF, A, x, iG, dY, iH, iI, iJ int32
	var iK, iL, bS, dZ, bT, d0, iM, d1, bU, d2, iN, iO, bV, d3, B, d4 int32
	var iP, iQ, iR, an, d5, aS, d6, d7, bW, d8, d9, bX, ea, eb, ec, ed int32
	var bY, ee, ef, iS, iT, iU, eg, e, eh, ei, iV, iW, iX, iY, ej, iZ int32
	var i0, bZ, ek, el, b0, em, en, eo, ep, U, i1, aT, eq, b1, er, es int32
	var b2, et, i2, eu, b3, ev, i3, ao, ew, i4, aU, ex, b4, ey, ez, b5 int32
	var eA, i5, eB, b6, eC, i6, ap, eD, aq, i7, eE, eF, i8, eG, eH, b7 int32
	var i9, eI, ja, jb, eJ, jc, jd, eK, je, jf, b8, eL, eM, b9, eN, eO int32
	var eP, eQ, jg, jh, ji, ca, aV, cb, eR, cc, eS, eT, jj, jk, jl, eU int32
	var o, eV, jm, jn, jo, jp, cd, jq, jr, js, jt, eW, ju, jv, ce, eX int32
	var eY, cf, eZ, e0, e1, e2, cg, e3, e4, jw, e5, jx, jy, ch, ci, cj int32
	var jz, jA, e6, ck, cl, e7, e8, aW, cm, cn, e9, co, cp, cq, cr, jB int32
	var jC, jD, jE, jF, jG, V, cs, fa, jH, ct, fb, fc, fd, jI, fe, ff int32
	var fg, fh, aX, fi, fj, fk, fl, fm, fn, ar, fo, fp, fq, aY, fr, fs int32
	var aZ, ft, fu, cu, jJ, jK, jL, jM, as, cv, fv, fw, W, C, a0, fx int32
	var fy, fz, p, at, jN, fA, fB, cw, fC, au, fD, cx, fE, D, E, F int32
	var jO, fF, cy, jP, fG, jQ, jR, f, fH, fI, jS, jT, X, fJ, cz, fK int32
	var fL, fM, fN, fO, fP, fQ, cA, fR, fS, jU, av, aw, fT, fU, ax, fV int32
	var fW, a1, fX, fY, fZ, f0, f1, f2, Y, a2, a3, jV, jW, a4, f3, f4 int32
	var f5, f6, f7, f8, Z, jX, jY, jZ, j0, a5, f9, ga, ay, G, H, a6 int32
	var gb, a7, gc, gd, ge, gf, gg, gh, a8, gi, gj, gk, a9, gl, gm, gn int32
	var ba, gp, gq, bb, j1, gr, gs, gt, gu, j2, j3, j4, j5, az, cB, gv int32
	var gw, aa, gx, q, bc, j6, gy, gz, gA, cC, gB, aA, gC, cD, gD, I int32
	var J, K, j7, gE, cE, j8, gF, j9, ka, g, gG, gH, kb, kc, ab, gI int32
	var cF, gJ, gK, gL, gM, gN, gO, gP, cG, gQ, gR, kd, aB, aC, gS, gT int32
	var aD, gU, gV, bd, gW, gX, gY, gZ, g0, g1, ac, be, bf, ke, kf, bg int32
	var g2, g3, g4, g5, g6, g7, g8, kg, kh, ki, kj, bh, g9, ha, y, L int32
	var N, bi, hb, bj, hc, hd, he, hf, hg, hh, bk, hi, hj, hk, bl, hl int32
	var hm, kk, bm, bn, kl, hn, ho, km, kn, aE, aF, aG, bo, O, ad, ae int32
	var hp, bp, ko, bq, br, hq, hr, hs, ht, hu, hv, j, k, l, bs, hw int32
	var hx, bt, hy, hz, bu, hA, hB, kp, kq, kr, hC int32
	var hD, hE int64
	_, _ = jW, kf
	d = 0
	hF = m.G0
	b = hF - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hG {
	case 0:
		goto bf
	case 1:
		goto bg
	case 2:
		goto bh
	case 3:
		goto bi
	case 4:
		goto bj
	default:
		hC = d
	}
bk:
	m.G0 = b + 64
	return hC
c:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hC = kr
	goto bk
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn14076(m, l0)
	a = m.M
	goto c
a:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bs == 0 {
		goto q
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hw {
		goto q
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hx
	if hx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bt == 0 {
		goto r
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hy {
		goto r
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hz
	if hz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bu == 0 {
		goto s
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hA {
		goto s
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hB
	if hB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	kp = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if kp == 0 {
		goto b
	}
	Fn14333(m, 0)
	a = m.M
	kq = m.G1
	Fn14065(m, kq+98952, k, l)
	a = m.M
	goto b
t:
	hp = *(*int32)(unsafe.Add(a, uint32(O)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(hp)))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(hp))) = ko
	bq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bp == 0 {
		goto u
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hq {
		goto u
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hr
	if hr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
u:
	if br == 0 {
		goto v
	}
	hs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hs {
		goto v
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ht
	if ht != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	if bq == 0 {
		j = O
		k = ad
		l = ae
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hu {
		j = O
		k = ad
		l = ae
		goto a
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hv
	if hv != 0 {
		j = O
		k = ad
		l = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	j = O
	k = ad
	l = ae
	goto a
d:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	O = aE
	ad = aF
	ae = aG
	goto t
j:
	hb = *(*int32)(unsafe.Add(a, uint32(y)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = bi
	if bj == 0 {
		goto w
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hc {
		goto w
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hd
	if hd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	he = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < he {
		goto x
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hf
	if hf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if L == 0 {
		goto y
	}
	hg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hg {
		goto y
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hh
	if hh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bk == 0 {
		goto z
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hi {
		goto z
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hj
	if hj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
z:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bl == hk {
		goto A
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hl {
		goto A
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hm
	if hm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	kk = m.G1
	bm = 290
	bn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bn != 0 {
		goto bl
	}
	aE = y
	aF = bm
	aG = kk + 2827
	goto d
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	kg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = kg
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 288
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gt
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gr
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gs
	kh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ki
	kj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kj + 2827
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bh == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < g9 {
		goto B
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ha
	if ha != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
ap:
	gV = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gU
	if bd == 0 {
		goto C
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gW {
		goto C
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gX
	if gX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
C:
	if aD == 0 {
		goto D
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gY {
		goto D
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gZ
	if gZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	if aC == 0 {
		goto E
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g0 {
		goto E
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g1
	if g1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
E:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bf == 0 {
		goto aq
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if ke == ac {
		goto aq
	}
	kf = m.Env.PyException_SetTraceback(m, bf, ac)
	a = m.M
aq:
	bg = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = bf
	if bg == 0 {
		goto F
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < g2 {
		goto F
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g3
	if g3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
F:
	if be == 0 {
		goto G
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g4 {
		goto G
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g5
	if g5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
G:
	if ac == 0 {
		goto H
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g6 {
		goto H
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g7
	if g7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g8
	aE = aB
	aF = gS
	aG = gT
	goto d
ar:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gu
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j3
	j4 = m.G6
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	az = Fn14063(m, j5, b+8, -2147483647)
	a = m.M
	if az == gu {
		goto I
	}
	cB = 0
	Fn14098(m, az, cB, cB, cB)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gv {
		goto I
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gw
	if gw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
I:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	q = *(*int32)(unsafe.Add(a, uint32(gx)))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(gx))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	if q == bc {
		goto bn
	}
	j6 = m.G5
	if q != j6 {
		goto bo
	}
bn:
	gy = 0
	if q == gy {
		goto J
	}
	gz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gz {
		goto J
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gA
	if gA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	gD = 0
	I = gD
	J = gD
	K = gy
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	Fn14334(m, aa, b+32, b+28, b+24)
	a = m.M
	j7 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[140])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gF == 0 {
		goto bq
	}
	j9 = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, cE, gE)
	a = m.M
	g = j9
br:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		y = aa
		L = I
		N = J
		bi = K
		goto j
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gG {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gG + 1
bs:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gH
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, kc, b+4, int32(-2147483647), gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	if gI < 1073741824 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
K:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gM
	if ab == gM {
		y = aa
		L = I
		N = J
		bi = K
		goto j
	}
	gN = Fn14343(m, l0, ab, b+60)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gO {
		goto as
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gP
	if gP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if gN == 1 {
		goto bm
	}
	if gN != 0 {
		y = aa
		L = I
		N = J
		bi = K
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gQ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gQ {
		goto at
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gR
	if gR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	kd = m.G1
	aB = aa
	aC = I
	gS = 288
	gT = kd + 2827
	aD = J
	gU = K
	goto ap
k:
	gb = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = a6
	if a7 == 0 {
		goto L
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gc {
		goto L
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gd
	if gd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
L:
	if H == 0 {
		goto M
	}
	ge = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ge {
		goto M
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gf
	if gf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if G == 0 {
		goto N
	}
	gg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gg {
		goto N
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gh
	if gh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a8 == 0 {
		goto O
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gi {
		goto O
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gj
	if gj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
O:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gk
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 == gk {
		goto P
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gl {
		goto P
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gm
	if gm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
P:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gn
	ba = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ba == gn {
		goto Q
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gp {
		goto Q
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gq
	if gq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Q:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bb
	j1 = m.G1
	j = ay
	k = 335
	l = j1 + 2827
	goto a
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = E
	jX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jZ
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 333
	j0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j0 + 2827
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a5 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f9 {
		goto R
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ga
	if ga != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
au:
	fW = *(*int32)(unsafe.Add(a, uint32(av)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fV
	if a1 == 0 {
		goto S
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fX {
		goto S
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fY
	if fY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
S:
	if ax == 0 {
		goto T
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fZ {
		goto T
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = f0
	if f0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	if aw == 0 {
		goto U
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f1 {
		goto U
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f2
	if f2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
U:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 == 0 {
		goto av
	}
	jV = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if jV == Y {
		goto av
	}
	jW = m.Env.PyException_SetTraceback(m, a3, Y)
	a = m.M
av:
	a4 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = a3
	if a4 == 0 {
		goto V
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f3 {
		goto V
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f4
	if f4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
V:
	if a2 == 0 {
		goto W
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f5 {
		goto W
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f6
	if f6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	if Y == 0 {
		goto X
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f7 {
		goto X
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f8
	if f8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	j = av
	k = fT
	l = fU
	goto a
aw:
	if ar == 0 {
		goto Y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fo {
		goto Y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fp
	if fp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fq
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY == fq {
		goto Z
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fr {
		goto Z
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fs
	if fs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aZ == 0 {
		goto aa
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ft {
		goto aa
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fu
	if fu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aa:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jK
	jL = m.G6
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	as = Fn14063(m, jM, b+8, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu
	if as == cu {
		goto bv
	}
	cv = 0
	Fn14098(m, as, cv, cv, cv)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fv {
		goto ax
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fw
	if fw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
bv:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a0 == C {
		goto ab
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fx {
		goto ab
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fy
	if fy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ab:
	fz = *(*int32)(unsafe.Add(a, uint32(W)+92))
	p = *(*int32)(unsafe.Add(a, uint32(fz)))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(fz))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	if p == at {
		goto bw
	}
	jN = m.G5
	if p != jN {
		goto bx
	}
bw:
	if p == 0 {
		goto ac
	}
	fA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fA {
		goto ac
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fB
	if fB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	fE = 0
	D = fE
	E = fE
	F = at
by:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	Fn14334(m, W, b+56, b+52, b+48)
	a = m.M
	jO = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[140])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if fG == 0 {
		goto bz
	}
	jQ = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, cy, fF)
	a = m.M
	f = jQ
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		ay = W
		G = D
		H = E
		a6 = F
		goto k
	}
	fH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fH + 1
bB:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fI
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	X = m.Env.PyObject_VectorcallMethod(m, jT, b+4, int32(-2147483647), fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	fJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if fJ < 1073741824 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
ad:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fN
	if X == fN {
		ay = W
		G = D
		H = E
		a6 = F
		goto k
	}
	fO = Fn14343(m, l0, X, b+60)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fP {
		goto ay
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fQ
	if fQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if fO == 1 {
		goto bu
	}
	if fO != 0 {
		ay = W
		G = D
		H = E
		a6 = F
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fR {
		goto az
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = fS
	if fS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	jU = m.G1
	av = W
	aw = D
	fT = 333
	fU = jU + 2827
	ax = E
	fV = F
	goto au
aA:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	if aX == fg {
		goto ae
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fi {
		goto ae
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fj
	if fj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ae:
	if v == 0 {
		goto af
	}
	fk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fk {
		goto af
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fl
	if fl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	if w == 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fm {
		goto b
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fn
	if fn != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
aB:
	jI = m.G30
	fe = fd
	ff = jI
	goto aA
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fb {
		goto aC
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = fc
	if fc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	fd = b + 12
	goto aB
aD:
	Fn14346(m, cs, v, am, w)
	a = m.M
	jH = m.G1
	j = cs
	k = fa
	l = jH + 2827
	goto a
aE:
	jB = *(*int32)(unsafe.Add(a, uint32(cr)))
	jC = *(*int32)(unsafe.Add(a, uint32(co)))
	jD = *(*int32)(unsafe.Add(a, uint32(cp)))
	Fn14346(m, aW, jB, jC, jD)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(cq)))
	jF = *(*int32)(unsafe.Add(a, uint32(cm)))
	jG = *(*int32)(unsafe.Add(a, uint32(cn)))
	Fn14093(m, aW, jE, jF, jG)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(cm))) = V
	*(*int32)(unsafe.Add(a, uint32(cq))) = V
	*(*int32)(unsafe.Add(a, uint32(cn))) = V
	*(*int32)(unsafe.Add(a, uint32(cr))) = V
	*(*int32)(unsafe.Add(a, uint32(co))) = V
	*(*int32)(unsafe.Add(a, uint32(cp))) = V
	cs = aW
	fa = e9
	goto aD
aF:
	ck = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn14371(m, ck, b+24, b+28, b+32)
	a = m.M
	Fn14334(m, ck, b+12, b+16, b+20)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < e7 {
		goto aG
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = e8
	if e8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aW = ck
	cm = b + 16
	cn = b + 20
	e9 = e6
	co = b + 28
	cp = b + 32
	cq = b + 12
	cr = b + 24
	goto aE
bj:
	jw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e5
	jx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hE
	ch = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e5
	ci = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cj
	jz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ci
	if l2 != 0 {
		av = l1
		aw = ci
		fT = jz
		fU = jA
		ax = ch
		fV = cj
		goto au
	}
	ay = l1
	G = ci
	H = ch
	a6 = cj
	goto k
l:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	iF = m.G63
	if dX == aR {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	x = *(*int32)(unsafe.Add(a, uint32(iF)))
	if A == x {
		goto ag
	}
	iG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(iG)+84))
	if dY&67108864 == 0 {
		goto bD
	}
	iH = Fn14368(m, A, x)
	a = m.M
	bV = iH
aH:
	if bV == 0 {
		goto m
	}
ag:
	d3 = m.G1
	Fn14065(m, d3+98284, 297, d3+2827)
	a = m.M
	Fn14334(m, l1, b+44, b+36, b+40)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d4 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	iP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iQ = m.G31
	iR = m.G30
	if B == iP {
		goto bF
	}
	an = iQ
bG:
	d5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d5 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d5 + 1
bH:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	if aS == 0 {
		goto ah
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d6 {
		goto ah
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d7
	if d7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ah:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d8 {
		goto aI
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = d9
	if d9 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ea = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ea {
		goto aJ
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eb
	if eb != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ec {
		goto aK
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ed
	if ed != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ee {
		goto aL
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ef
	if ef != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	fe = b + 32
	ff = an
	goto aA
bi:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR
	if l2 != 0 {
		ar = bR
		goto aw
	}
	v = bR
	am = dW
	w = dV
	goto l
bI:
	ip = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iq = m.G5
	if ip != iq {
		goto aM
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dp {
		n = aH
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dp + 1
	ir = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = ir
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	is = *(*int32)(unsafe.Add(a, uint32(n)+4))
	it = m.G43
	if is == it {
		goto bK
	}
	du = b + 8
	aj = n
	Q = do
	dv = -2147483648
bL:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	bL = Fn14063(m, aj, du, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL
	if Q == dw {
		goto ai
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dx {
		goto ai
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dy
	if dy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dz {
		goto aN
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dA
	if dA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	iu = m.G1
	if bL != 0 {
		goto bM
	}
	j = l1
	k = 295
	l = iu + 2827
	goto a
n:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c8
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aL == c8 {
		goto aj
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c9 {
		goto aj
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = da
	if da != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	h6 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	h7 = m.G63
	db = 283
	if bF != 0 {
		goto bN
	}
	O = l1
	ad = db
	ae = h6 + 2827
	goto t
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c6 {
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c7
	if c7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto n
bg:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	if l2 != 0 {
		gr = c5
		gs = c3
		gt = c4
		goto ar
	}
	goto f
bh:
	hY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hD
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h2
	bC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	if l2 != 0 {
		aB = l1
		aC = bE
		gS = h4
		gT = h5
		aD = bC
		gU = bD
		goto ap
	}
	y = l1
	L = bE
	N = bC
	bi = bD
	goto j
bf:
	hH = m.G5
	if l2 == hH {
		goto bP
	}
	hI = m.G1
	cH = 280
	if l2 != 0 {
		goto bQ
	}
	j = l1
	k = cH
	l = hI + 2827
	goto a
bP:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hL = m.G5
	if aH != hL {
		goto bI
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bv = hM
bR:
	r = *(*int32)(unsafe.Add(a, uint32(bv)))
	if r == 0 {
		goto bS
	}
	hN = m.G5
	if r != hN {
		goto bT
	}
bS:
	cJ = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if cJ != 0 {
		bv = cJ
		goto bR
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bw = af
	bx = af
	aJ = af
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	cM = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[143])))
	by = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[144])))
	hQ = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, hP, by, hQ)
	a = m.M
	if ag == 0 {
		goto bV
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cN {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cN + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	s = ag
bX:
	hU = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[140])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if cQ == 0 {
		goto bY
	}
	hW = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, bA, cP)
	a = m.M
	z = hW
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if z == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	P = Fn14063(m, s, b+8, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto aO
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cT {
		goto aP
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cU
	if cU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aP:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	if P == cV {
		goto f
	}
	cW = Fn14343(m, l0, P, b+60)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto aQ
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	if cW == 1 {
		goto b0
	}
	if cW != 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cZ {
		goto aR
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = c0
	if c0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gr = bw
	gs = bx
	gt = aJ
	goto ar
bQ:
	cI = m.G1
	hJ = m.G10
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	m.Env.PyErr_SetString(m, hK, cI+79133)
	a = m.M
	j = l1
	k = cH
	l = cI + 2827
	goto a
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cK + 1
b1:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	cL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cL {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cL + 1
b2:
	hO = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	bw = r
	bx = aI
	aJ = hO
	goto bU
bV:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto aS
	}
	hR = m.G11
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_GivenExceptionMatches(m, cO, hS)
	a = m.M
	if hT != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto f
aS:
	bz = Fn14068(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bz
	if bz == 0 {
		goto f
	}
	s = bz
	goto bX
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
bY:
	hX = m.Env.PyObject_GetAttr(m, bA, cP)
	a = m.M
	z = hX
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bx
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aK == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c1 {
		goto ak
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = c2
	if c2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
bN:
	t = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h7)))
	if t != i {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	aM = bF
b5:
	dl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dl {
		goto al
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dm
	if dm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
al:
	ii = m.G30
	ij = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dn = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < dn {
		goto b6
	}
	ik = m.G30
	*(*int32)(unsafe.Add(a, uint32(ik))) = dn + 1
b6:
	il = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = il
	Fn14020(m, ij)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+56))
	in = *(*int32)(unsafe.Add(a, uint32(b)+52))
	io = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn14346(m, l1, im, in, io)
	a = m.M
	goto b
b4:
	h8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(h8)+84))
	if dc&67108864 == 0 {
		goto b7
	}
	h9 = Fn14368(m, t, i)
	a = m.M
	bK = h9
aT:
	ih = m.G1
	if bK != 0 {
		goto b8
	}
	O = l1
	ad = db
	ae = ih + 2827
	goto t
b7:
	ia = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+84))
	if -1 < ib {
		goto o
	}
	if -1 < dc {
		goto o
	}
	ic = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if ic&1073741824 == 0 {
		goto o
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if id&64 == 0 {
		goto o
	}
	dd = 1
	if t == i {
		ai = dd
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if bG == 0 {
		goto b9
	}
	de = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if 1 <= de {
		goto ca
	}
	di = 0
cb:
	bK = di
	goto aT
o:
	ig = m.Env.PyErr_GivenExceptionMatches(m, t, i)
	a = m.M
	bK = ig
	goto aT
g:
	di = ai
	goto cb
b9:
	bJ = t
cc:
	if bJ == 0 {
		goto cd
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if dh != i {
		bJ = dh
		goto cc
	}
	ai = dd
	goto g
ca:
	bH = bG + 16
	bI = de + -1
ce:
	df = *(*int32)(unsafe.Add(a, uint32(bH)))
	dg = base.B2i32(df == i)
	if df == i {
		ai = dg
		goto g
	}
	if bI != 0 {
		bH = bH + 4
		bI = bI + -1
		goto ce
	}
	ai = dg
	goto g
cd:
	ie = m.G14
	ai = base.B2i32(i == ie)
	goto g
b8:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = dk
	if dj == dk {
		goto al
	}
	aM = dj
	goto b5
aM:
	iv = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bN = iv
cf:
	u = *(*int32)(unsafe.Add(a, uint32(bN)))
	if u == 0 {
		goto cg
	}
	iw = m.G5
	if u != iw {
		goto ch
	}
cg:
	dD = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if dD != 0 {
		bN = dD
		goto cf
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	R = ak
	al = ak
	S = ak
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	iy = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[140])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if dH == 0 {
		goto cj
	}
	iA = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, bO, dG)
	a = m.M
	h = iA
ck:
	if h == 0 {
		v = R
		am = al
		w = S
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dI {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dI + 1
cl:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iC
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	T = m.Env.PyObject_VectorcallMethod(m, iE, b+4, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if dJ < 1073741824 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
am:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dN
	if T == dN {
		v = R
		am = al
		w = S
		goto l
	}
	dO = Fn14343(m, l0, T, b+60)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dP {
		goto aU
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dQ
	if dQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if dO == 1 {
		goto cn
	}
	if dO != 0 {
		v = R
		am = al
		w = S
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dR {
		goto aV
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dS
	if dS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ar = R
	goto aw
bK:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dq {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dq + 1
co:
	dr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dr {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dr + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto aW
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aW:
	du = b + 4
	aj = aO
	Q = aN
	dv = 1
	goto bL
bM:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bL
	dB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dB {
		goto aX
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = dC
	if dC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto aM
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dE {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dE + 1
cq:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	dF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dF {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF + 1
cr:
	ix = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	R = aP
	al = u
	S = ix
	goto ci
cj:
	iB = m.Env.PyObject_GetAttr(m, bO, dG)
	a = m.M
	h = iB
	goto ck
cm:
	bP = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dL = bP
ct:
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dM
	if dM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto am
cs:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dK {
		goto am
	}
	dL = dK
	goto ct
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dT {
		goto an
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dU
	if dU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
m:
	iS = m.G6
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = Fn14367(m, l1, iT)
	a = m.M
	if iU == 0 {
		goto cu
	}
	eg = m.G1
	Fn14065(m, eg+98284, 297, eg+2827)
	a = m.M
	Fn14334(m, l1, b+40, b+36, b+44)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eh {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eh + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ei = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e != ei {
		goto cw
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iW = Fn14370(m, e, iV)
	a = m.M
	if iW != -1 {
		goto cx
	}
	aV = 306
ao:
	cb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eR
	Fn14020(m, eR)
	a = m.M
	Fn14371(m, cb, b+20, b+16, b+12)
	a = m.M
	Fn14334(m, cb, b+32, b+28, b+24)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eS {
		goto aY
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = eT
	if eT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aW = cb
	cm = b + 28
	cn = b + 24
	e9 = aV
	co = b + 16
	cp = b + 12
	cq = b + 32
	cr = b + 20
	goto aE
bD:
	iI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+84))
	if -1 < iJ {
		goto p
	}
	if -1 < dY {
		goto p
	}
	iK = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if iK&1073741824 == 0 {
		goto p
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if iL&64 == 0 {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if bS == 0 {
		goto cy
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if dZ < 1 {
		goto m
	}
	bT = bS + 16
	d0 = dZ
cz:
	iM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if iM == x {
		goto ag
	}
	d1 = d0 + -1
	if d1 == 0 {
		goto m
	}
	bT = bT + 4
	d0 = d1
	goto cz
p:
	iO = m.Env.PyErr_GivenExceptionMatches(m, A, x)
	a = m.M
	bV = iO
	goto aH
cy:
	bU = A
cA:
	if bU == 0 {
		goto cB
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	if d2 != x {
		bU = d2
		goto cA
	}
	goto ag
cB:
	iN = m.G14
	bV = base.B2i32(x == iN)
	goto aH
bF:
	an = iR
	goto bG
cu:
	jj = m.G70
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = Fn14367(m, l1, jk)
	a = m.M
	if jl != 0 {
		goto cC
	}
	cs = l1
	fa = 297
	goto aD
aZ:
	jg = m.Env.PyThreadState_Get(m)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn14093(m, jg, jh, e, ji)
	a = m.M
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ca
	aV = 320
	goto ao
a0:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
cw:
	U = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	i1 = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(i1)))
	eq = 1
	if U == aT {
		ao = eq
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+172))
	if b1 == 0 {
		goto cD
	}
	er = 0
	es = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if es < 1 {
		ao = er
		goto h
	}
	b2 = b1 + 16
	et = es
cE:
	i2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if i2 == aT {
		goto cF
	}
	eu = et + -1
	if eu == 0 {
		ao = er
		goto h
	}
	b2 = b2 + 4
	et = eu
	goto cE
cx:
	iX = m.G30
	iY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ej = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < ej {
		goto cG
	}
	iZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ej + 1
cG:
	i0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i0
	Fn14020(m, iY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ek = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ek {
		goto a1
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = el
	if el != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	em = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < em {
		goto a2
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = en
	if en != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eo {
		goto e
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ep
	if ep == 0 {
		goto a0
	}
	goto e
a3:
	aq = Fn14372(m, e)
	a = m.M
	if aq != 0 {
		goto cH
	}
	aV = 316
	goto ao
a4:
	if ew != 0 {
		goto a3
	}
	i4 = m.G63
	aU = *(*int32)(unsafe.Add(a, uint32(i4)))
	ex = 1
	if U == aU {
		ap = ex
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+172))
	if b4 == 0 {
		goto cI
	}
	ey = 0
	ez = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if ez < 1 {
		ap = ey
		goto i
	}
	b5 = b4 + 16
	eA = ez
cJ:
	i5 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if i5 == aU {
		goto cK
	}
	eB = eA + -1
	if eB == 0 {
		ap = ey
		goto i
	}
	b5 = b5 + 4
	eA = eB
	goto cJ
h:
	ew = ao
	goto a4
cD:
	b3 = U
cL:
	if b3 == 0 {
		goto cM
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b3)+128))
	if ev != aT {
		b3 = ev
		goto cL
	}
	ao = eq
	goto h
cF:
	ew = 1
	goto a4
cM:
	i3 = m.G14
	ao = base.B2i32(aT == i3)
	goto h
a5:
	if eD == 0 {
		goto aZ
	}
	goto a3
i:
	eD = ap
	goto a5
cI:
	b6 = U
cN:
	if b6 == 0 {
		goto cO
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b6)+128))
	if eC != aU {
		b6 = eC
		goto cN
	}
	ap = ex
	goto i
cK:
	eD = 1
	goto a5
cO:
	i6 = m.G14
	ap = base.B2i32(aU == i6)
	goto i
cH:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eE {
		goto a6
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eF
	if eF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a6:
	if aq != i7 {
		goto aZ
	}
	i8 = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[146])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i9 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(i9)+76))
	if eI == 0 {
		goto cP
	}
	ja = m.T0[eI].(func(*base.Module, int32, int32, int32) int32)(m, b7, eG, eH)
	a = m.M
	eJ = ja
cQ:
	if 0 <= eJ {
		goto cR
	}
	aV = 318
	goto ao
cP:
	jb = m.Env.PyObject_SetAttr(m, b7, eG, eH)
	a = m.M
	eJ = jb
	goto cQ
cR:
	jc = m.G30
	jd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eK = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < eK {
		goto cS
	}
	je = m.G30
	*(*int32)(unsafe.Add(a, uint32(je))) = eK + 1
cS:
	jf = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jf
	Fn14020(m, jd)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eL = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eL {
		goto a7
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = eM
	if eM != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eN {
		goto a8
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = eO
	if eO != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		goto e
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	if eQ != 0 {
		goto e
	}
	goto a0
cC:
	eU = m.G1
	Fn14065(m, eU+98284, 297, eU+2827)
	a = m.M
	Fn14334(m, l1, b+44, b+36, b+40)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eV {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eV + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	jm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o != jm {
		jn = m.Env.PyThreadState_Get(m)
		a = m.M
		jo = *(*int32)(unsafe.Add(a, uint32(b)+44))
		jp = *(*int32)(unsafe.Add(a, uint32(b)+40))
		Fn14093(m, jn, jo, o, jp)
		a = m.M
		cd = 0
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = cd
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = cd
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
		e6 = 329
		goto aF
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jr = Fn14370(m, o, jq)
	a = m.M
	if jr == -1 {
		e6 = 330
		goto aF
	}
	js = m.G30
	jt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eW = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < eW {
		goto cU
	}
	ju = m.G30
	*(*int32)(unsafe.Add(a, uint32(ju))) = eW + 1
cU:
	jv = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jv
	Fn14020(m, jt)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eX {
		goto a9
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = eY
	if eY != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eZ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eZ {
		goto ba
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = e0
	if e0 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e1 {
		goto bb
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e2
	if e2 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < e3 {
		goto bc
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = e4
	if e4 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	fd = b + 32
	goto aB
bx:
	cw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fC {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fC + 1
cV:
	au = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if au != 0 {
		goto cW
	}
	cx = 0
bd:
	D = cx
	E = cw
	F = p
	goto by
cW:
	fD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fD {
		cx = au
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fD + 1
	cx = au
	goto bd
bz:
	jR = m.Env.PyObject_GetAttr(m, cy, fF)
	a = m.M
	f = jR
	goto bA
bC:
	cz = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fL = cz
cY:
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fM
	if fM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto ad
cX:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fK {
		goto ad
	}
	fL = fK
	goto cY
bo:
	cC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gB {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gB + 1
cZ:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aA != 0 {
		goto c0
	}
	cD = 0
be:
	I = cD
	J = cC
	K = q
	goto bp
c0:
	gC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gC {
		cD = aA
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gC + 1
	cD = aA
	goto be
bq:
	ka = m.Env.PyObject_GetAttr(m, cE, gE)
	a = m.M
	g = ka
	goto br
bt:
	cF = gI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF == 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gK = cF
c2:
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gL
	if gL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto K
c1:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gJ {
		goto K
	}
	gK = gJ
	goto c2
bl:
	kl = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if !(hn <= 1073741823) {
		aE = y
		aF = bm
		aG = kl + 2827
		goto d
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ho
	km = m.G1
	if ho != 0 {
		aE = y
		aF = bm
		aG = km + 2827
		goto d
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	kn = m.G1
	aE = y
	aF = bm
	aG = kn + 2827
	goto d
}
