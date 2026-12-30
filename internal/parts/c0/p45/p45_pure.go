//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p44"
	"unsafe"
)

func Fn1580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eT, kY, b, kZ, dp, dq, eU, dr, k0, k1, K, ck, k2, k3, k4, cl int32
	var eV, L, h, e, cm, k5, k6, k7, eW, eX, eY, k8, k9, eZ, e0, cn int32
	var la, e1, ds, f, dt, e2, H, e3, j, t, d, lb, lc, e4, ld, du int32
	var e5, dv, e6, dw, e7, dx, e8, e9, le, lf, lg, fa, fb, fc, lh, dy int32
	var li, bf, fd, fe, lj, lk, ll, ff, u, lm, fg, ln, fh, lo, lp, l int32
	var fi, fj, fk, fl, lq, dz, lr, bg, fm, fn, ls, lt, lu, fo, v, lv int32
	var fp, lw, fq, lx, ly, w, fr, fs, ft, lz, lA, dA, dB, fu, fv, fw int32
	var fx, a3, fy, N, fz, fA, lB, O, fB, P, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, Q, fL, a4, fM, fN, fO, fP, I, lC, lD, dC, dD, fQ int32
	var fR, fS, fT, fU, R, fV, a5, lE, S, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, co, f8, f9, ga, gb, J, gc, gd, ge, gf, T int32
	var c, cp, gg, gh, bh, dE, lF, lG, dF, lH, dG, cq, U, gi, lI, cr int32
	var lJ, o, gj, gk, lK, lL, lM, gl, x, lN, gm, lO, gn, lP, lQ, y int32
	var dH, gp, gq, lR, lS, dI, dJ, gr, gs, gt, gu, gv, gw, V, a6, lT int32
	var W, gx, z, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, cs, gJ int32
	var lU, lV, gK, gL, lW, lX, lY, gM, A, lZ, gN, l4, gO, l5, l6, g int32
	var gP, gQ, gR, l7, dK, l8, bi, gS, gT, l9, ma, mb, gU, B, mc, gV int32
	var md, gW, me, mf, C, gX, ct, gY, gZ, mg, mh, dL, dM, g0, g1, g2 int32
	var g3, X, g4, g5, a7, g6, mi, Y, g7, i, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, mj, dN, mk, bj, hj, hk, ml, mm, mn, hl, D int32
	var mo, hm, mp, hn, mq, mr, p, dO, ho, hp, hq, ms, hr, mt, hs, mu int32
	var mv, Z, bk, mw, mx, dP, dQ, ht, hu, hv, hw, aa, hx, a8, hy, my int32
	var ab, hz, k, hA, hB, hC, hD, hE, hF, hG, hH, dR, hI, hJ, hK, dS int32
	var hL, mz, dT, mA, bl, hM, hN, mB, mC, mD, hO, E, mE, hP, mF, hQ int32
	var mG, mH, q, dU, hR, hS, hT, hU, hV, hW, hX, hY, mI, hZ, mJ, h0 int32
	var mK, mL, ac, dV, mM, mN, dW, dX, h1, h2, h3, h4, a9, ad, h5, h6 int32
	var mO, ae, h7, n, h8, h9, ia, ib, ic, id, ie, ig, dY, ih, ii, ij int32
	var dZ, ik, mP, d0, mQ, bm, il, im, mR, mS, mT, in, F, mU, io, mV int32
	var ip, mW, mX, r, d1, d2, iq, ir, mY, is, mZ, it, m0, m1, af, cu int32
	var m2, m3, d3, d4, iu, iv, iw, ix, iy, ag, ba, iz, m4, ah, iA, ai int32
	var iB, iC, iD, iE, iF, iG, iH, iI, d5, iJ, iK, iL, cv, iM, m5, d6 int32
	var m6, bn, iN, iO, m7, m8, m9, iP, G, na, iQ, nb, iR, nc, nd, s int32
	var d7, iS, iT, iU, ne, iV, nf, iW, ng, nh, aj, bo, ni, nj, d8, d9 int32
	var iX, iY, iZ, i0, bb, i1, i2, ak, nk, al, i3, ea, i4, i5, i6, i7 int32
	var i8, i9, ja, jb, eb, jc, jd, je, ec, am, ed, cw, nl, nm, ee, ef int32
	var jf, jg, jh, ji, jj, jk, bc, an, nn, ao, jl, ap, jm, jn, jo, jp int32
	var jq, jr, js, jt, ju, jv, cx, jw, jx, jy, jz, aq, jA, jB, jC, cy int32
	var jD, no, np, eg, cz, cA, jE, jF, bd, jG, jH, jI, jJ, jK, jL, jM int32
	var jN, jO, jP, jQ, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, jR, jS, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd int32
	var ke, kf, kg, kh, ki, kj, kk, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, kl, bp, bq, br, bs, bt, bu, bv, aH int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, km, kn, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, bH, eL, eM, eN, eO, eP, eQ, eR, eS, ko int32
	var kp, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, kq, kr, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ks, kt, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, aX, aY, aZ, a0, a1, a2 int32
	var kP, be, ce, cf, cg, ch, kQ, kR, kS, kT, kU, kV, do, kW, kX, ci int32
	var cj int32
	var nq int64
	_, _ = k4, k7
	eT = 0
	kY = m.G0
	b = kY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eT
	kZ = m.G1
	nq = *(*int64)(unsafe.Add(a, uint32(kZ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nq
	if l3 == eT {
		goto O
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dp < 0 {
		goto b
	}
	if dp == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cm + 29898
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm + 98896
	k5 = m.G10
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_Format(m, k6, cm+98279, b)
	a = m.M
b:
	kM = m.G1
	Fn1375(m, kM+29884, 623, kM+2201)
	a = m.M
	ci = b
	cj = 0
d:
	m.G0 = ci + 80
	return cj
Q:
	if cf == 0 {
		goto h
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < kQ {
		goto h
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kR
	if kR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
h:
	if ch == 0 {
		goto i
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kS {
		goto i
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kT
	if kT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
i:
	if cg == 0 {
		goto j
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kU {
		goto j
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kV
	if kV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
j:
	do = *(*int32)(unsafe.Add(a, uint32(be)+60))
	if do == 0 {
		ci = be
		cj = ce
		goto d
	}
	kW = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < kW {
		ci = be
		cj = ce
		goto d
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = kX
	if kX != 0 {
		ci = be
		cj = ce
		goto d
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	ci = be
	cj = ce
	goto d
a:
	kP = m.G1
	Fn1375(m, kP+29884, a0, kP+2201)
	a = m.M
	be = aX
	ce = aY
	cf = aZ
	cg = a1
	ch = a2
	goto Q
R:
	kO = 0
	aX = b
	aY = h
	aZ = e
	a0 = kN
	a1 = kO
	a2 = kO
	goto a
bh:
	eY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k8 = m.G20
	if eY == k8 {
		goto bi
	}
	k9 = m.G21
	if eY != k9 {
		goto bj
	}
bi:
	eZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eZ {
		e0 = 0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = eZ + 1
	e0 = 0
bk:
	f = L
	dt = e0
	e2 = 0
bl:
	H = b + 68
	e3 = 0
	j = e3
	t = e2
	d = e3
k:
	if dt != 0 {
		goto bm
	}
	lb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lc = m.G20
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lb != lc {
		goto bn
	}
	if e4 <= t {
		goto e
	}
	ld = *(*int32)(unsafe.Add(a, uint32(f)+12))
	du = *(*int32)(unsafe.Add(a, uint32(ld+t<<2)))
	e5 = *(*int32)(unsafe.Add(a, uint32(du)))
	if e5 < 1073741824 {
		dw = du
		e7 = e5
		goto S
	}
	dx = du
T:
	c = dx
	cp = t + 1
bo:
	if j == 0 {
		goto l
	}
	gg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gg {
		goto l
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gh
	if gh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto bp
	}
	dE = bh + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	if bh != 1073741823 {
		goto bq
	}
bp:
	lF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+84))
	cq = lG
	U = c + 4
m:
	gi = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[1])))
	cr = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[2])))
	lJ = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, lI, cr, lJ)
	a = m.M
	if cq&268435456 == 0 {
		goto br
	}
	if o == 0 {
		goto bs
	}
	gj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gj {
		x = o
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gj + 1
	x = o
U:
	lN = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[3])))
	lO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if gn == 0 {
		goto bt
	}
	lP = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, x, gm)
	a = m.M
	y = lP
bu:
	dH = 629
	if y == 0 {
		jI = x
		jJ = dH
		goto V
	}
	gp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gp {
		goto W
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gq
	if gq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	lR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lS = m.G43
	if lR == lS {
		goto bv
	}
	gv = -2147483648
	gw = H
	V = 0
	a6 = y
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	lT = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[4])))
	if W == 0 {
		gF = V
		gG = a6
		goto bx
	}
	gx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gx {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gx + 1
by:
	z = m.Env.PyObject_Vectorcall(m, a6, gw, gv, W)
	a = m.M
	if V == 0 {
		goto n
	}
	gy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gy {
		goto n
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gz
	if gz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	gA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gA {
		goto X
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gB
	if gB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	gC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gC {
		goto Y
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gD
	if gD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
Y:
	if z != 0 {
		goto bz
	}
	gE = 0
	gF = gE
	gG = gE
bx:
	gH = 0
	jR = gH
	jS = c
	jT = f
	jU = dH
	jV = c
	jW = d
	jX = gH
	jY = gF
	jZ = gG
bA:
	j0 = jR
	j1 = jS
	j2 = 0
	j3 = jT
	j4 = jU
	j5 = jV
	j6 = jW
	j7 = jX
	j8 = jY
	j9 = jZ
bB:
	ka = j0
	kb = j1
	kc = j2
	kd = 0
	ke = j3
	kf = j4
	kg = j5
	kh = j6
	ki = j7
	kj = j8
	kk = j9
bC:
	cB = ka
	cC = kb
	cD = kc
	cE = b
	cF = kd
	cG = ke
	cH = h
	cI = e
	cJ = kf
	cK = kg
	cL = kh
	cM = ki
	cN = kj
	cO = 0
	cP = kk
o:
	ar = cB
	as = cC
	at = cD
	au = cE
	av = cF
	aw = cG
	ax = cH
	ay = cI
	az = cJ
	aA = cK
	aB = cL
	aC = cM
	aD = cN
	aE = 0
	aF = cO
	aG = cP
c:
	cQ = ar
	cR = as
	cS = at
	cT = au
	cU = av
	cV = 0
	cW = aw
	cX = ax
	cY = ay
	cZ = az
	c0 = aA
	c1 = aB
	c2 = aC
	c3 = aD
	c4 = aE
	c5 = aF
	c6 = aG
p:
	kl = 0
	bp = cQ
	bq = cR
	br = cS
	bs = cT
	bt = cU
	bu = kl
	bv = cV
	aH = cW
	bw = cX
	bx = cY
	by = cZ
	bz = c0
	bA = c1
	bB = c2
	bC = c3
	bD = kl
	bE = c4
	bF = c5
	bG = c6
f:
	km = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < km {
		goto Z
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kn
	if kn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Z:
	eC = bp
	eD = br
	eE = bs
	eF = bt
	eG = bu
	eH = bv
	eI = bw
	eJ = bx
	eK = by
	bH = bz
	eL = bA
	eM = bq
	eN = bB
	eO = bC
	eP = bD
	eQ = bE
	eR = bF
	eS = bG
bD:
	if bH == 0 {
		goto q
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ko {
		goto q
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = kp
	if kp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
q:
	if eN == 0 {
		bI = eC
		bJ = eD
		bK = eE
		bL = eF
		bM = eG
		bN = eH
		bO = eI
		bP = eJ
		bQ = eK
		bR = eL
		bS = eM
		bT = eO
		bU = eP
		bV = eQ
		bW = eR
		bX = eS
		goto r
	}
	c7 = eC
	c8 = eD
	c9 = eE
	da = eF
	db = eG
	dc = eH
	dd = eI
	de = eJ
	df = eK
	dg = eL
	dh = eM
	di = eN
	dj = eO
	dk = eP
	dl = eQ
	dm = eR
	dn = eS
bE:
	kq = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kq {
		bI = c7
		bJ = c8
		bK = c9
		bL = da
		bM = db
		bN = dc
		bO = dd
		bP = de
		bQ = df
		bR = dg
		bS = dh
		bT = dj
		bU = dk
		bV = dl
		bW = dm
		bX = dn
		goto r
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kr
	if kr != 0 {
		bI = c7
		bJ = c8
		bK = c9
		bL = da
		bM = db
		bN = dc
		bO = dd
		bP = de
		bQ = df
		bR = dg
		bS = dh
		bT = dj
		bU = dk
		bV = dl
		bW = dm
		bX = dn
		goto r
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	bI = c7
	bJ = c8
	bK = c9
	bL = da
	bM = db
	bN = dc
	bO = dd
	bP = de
	bQ = df
	bR = dg
	bS = dh
	bT = dj
	bU = dk
	bV = dl
	bW = dm
	bX = dn
r:
	if bT == 0 {
		aI = bI
		aJ = bJ
		aK = bK
		aL = bL
		aM = bM
		aN = bN
		aO = bO
		aP = bP
		aQ = bQ
		aR = bR
		aS = bS
		aT = bU
		aU = bV
		aV = bW
		aW = bX
		goto s
	}
	bY = bI
	bZ = bJ
	b0 = bK
	b1 = bL
	b2 = bM
	b3 = bN
	b4 = bO
	b5 = bP
	b6 = bQ
	b7 = bR
	b8 = bS
	b9 = bT
	ca = bU
	cb = bV
	cc = bW
	cd = bX
aa:
	ks = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ks {
		aI = bY
		aJ = bZ
		aK = b0
		aL = b1
		aM = b2
		aN = b3
		aO = b4
		aP = b5
		aQ = b6
		aR = b7
		aS = b8
		aT = ca
		aU = cb
		aV = cc
		aW = cd
		goto s
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = kt
	if kt != 0 {
		aI = bY
		aJ = bZ
		aK = b0
		aL = b1
		aM = b2
		aN = b3
		aO = b4
		aP = b5
		aQ = b6
		aR = b7
		aS = b8
		aT = ca
		aU = cb
		aV = cc
		aW = cd
		goto s
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	aI = bY
	aJ = bZ
	aK = b0
	aL = b1
	aM = b2
	aN = b3
	aO = b4
	aP = b5
	aQ = b6
	aR = b7
	aS = b8
	aT = ca
	aU = cb
	aV = cc
	aW = cd
s:
	if aI == 0 {
		goto t
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ku {
		goto t
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kv
	if kv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
t:
	if aW == 0 {
		goto u
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kw {
		goto u
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kx
	if kx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	if aJ == 0 {
		goto v
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ky {
		goto v
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kz
	if kz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
v:
	if aL == 0 {
		goto w
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kA {
		goto w
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kB
	if kB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
w:
	if aV == 0 {
		goto x
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kC {
		goto x
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kD
	if kD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	if aU == 0 {
		goto y
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kE {
		goto y
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kF
	if kF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
y:
	if aN == 0 {
		goto z
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kG {
		goto z
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kH
	if kH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	if aM == 0 {
		goto A
	}
	kI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kI {
		goto A
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kJ
	if kJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	if aT == 0 {
		aX = aK
		aY = aO
		aZ = aP
		a0 = aQ
		a1 = aR
		a2 = aS
		goto a
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kK {
		aX = aK
		aY = aO
		aZ = aP
		a0 = aQ
		a1 = aR
		a2 = aS
		goto a
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kL
	if kL != 0 {
		aX = aK
		aY = aO
		aZ = aP
		a0 = aQ
		a1 = aR
		a2 = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aX = aK
	aY = aO
	aZ = aP
	a0 = aQ
	a1 = aR
	a2 = aS
	goto a
bF:
	if K == 0 {
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eW {
		goto b
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eX
	if eX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
B:
	h = 0
	e = m.Env.PyList_New(m, h)
	a = m.M
	if e != 0 {
		goto bh
	}
	kN = 625
	goto R
O:
	if l2 != 1 {
		goto bg
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	eV = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eV {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eV + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	L = cl
	goto B
P:
	dr = 0
	k0 = m.G1
	k1 = Fn1500(m, l3, l1+l2<<2, b+64, dr, b+60, l2, dp, k0+29898, dr)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k1 < dr {
		goto bF
	}
	if l2 != 0 {
		L = K
		goto B
	}
	if K != 0 {
		L = K
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ck = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ck + 29898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ck + 98896
	k2 = m.G10
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, ck+98279, b+32)
	a = m.M
	goto b
bf:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	eU = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < eU {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = eU + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	goto P
C:
	jR = eu
	jS = ev
	jT = ew
	jU = ex
	jV = ey
	jW = ez
	jX = eA
	jY = eB
	jZ = 0
	goto bA
D:
	eu = 0
	ev = en
	ew = eo
	ex = ep
	ey = eq
	ez = er
	eA = es
	eB = et
	goto C
E:
	en = eh
	eo = ei
	ep = ej
	eq = ek
	er = el
	es = em
	et = 0
	goto D
ab:
	eh = jM
	ei = jN
	ej = jO
	ek = jP
	el = jQ
	em = 0
	goto E
bj:
	cn = m.Env.PyObject_GetIter(m, L)
	a = m.M
	if cn == 0 {
		kN = 626
		goto R
	}
	la = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(la)+112))
	if e1 != 0 {
		f = cn
		dt = e1
		e2 = -1
		goto bl
	}
	ds = 0
	jM = ds
	jN = cn
	jO = 626
	jP = ds
	jQ = ds
	goto ab
ac:
	eh = c
	ei = f
	ej = jL
	ek = c
	el = d
	em = 0
	goto E
ad:
	jL = 629
	goto ac
bI:
	jK = 0
	eu = jI
	ev = c
	ew = f
	ex = jJ
	ey = c
	ez = d
	eA = jK
	eB = jK
	goto C
e:
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		goto ae
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fb
	if fb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	fc = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	dy = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[2])))
	li = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, lh, dy, li)
	a = m.M
	if bf == 0 {
		goto bJ
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fd {
		u = bf
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fd + 1
	u = bf
af:
	lm = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[5])))
	ln = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if fh == 0 {
		goto bK
	}
	lo = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, u, fg)
	a = m.M
	l = lo
bL:
	if l != 0 {
		goto bM
	}
	fi = 0
	fM = fi
	fN = 641
	fO = u
	fP = fi
bN:
	I = 0
	c7 = fM
	c8 = I
	c9 = b
	da = I
	db = I
	dc = I
	dd = h
	de = e
	df = fN
	dg = d
	dh = j
	di = fO
	dj = fP
	dk = I
	dl = I
	dm = I
	dn = I
	goto bE
bm:
	e8 = m.T0[dt].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if e8 != 0 {
		c = e8
		cp = t
		goto bo
	}
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto e
	}
	le = m.G22
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = Fn1397(m, e9, lf)
	a = m.M
	if lg != 0 {
		goto bO
	}
	jM = j
	jN = f
	jO = 626
	jP = 0
	jQ = d
	goto ab
S:
	*(*int32)(unsafe.Add(a, uint32(dw))) = e7 + 1
	dx = dw
	goto T
bn:
	if e4 <= t {
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, uint32(f+16+t<<2)))
	e6 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < e6 {
		dx = dv
		goto T
	}
	dw = dv
	e7 = e6
	goto S
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
bJ:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto ag
	}
	lj = m.G11
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, fe, lk)
	a = m.M
	if ll != 0 {
		goto bP
	}
	aX = b
	aY = h
	aZ = e
	a0 = 641
	a1 = d
	a2 = j
	goto a
ag:
	ff = Fn1378(m, dy)
	a = m.M
	if ff != 0 {
		u = ff
		goto af
	}
	aX = b
	aY = h
	aZ = e
	a0 = 641
	a1 = d
	a2 = j
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bK:
	lp = m.Env.PyObject_GetAttr(m, u, fg)
	a = m.M
	l = lp
	goto bL
ah:
	T = 0
	bY = T
	bZ = T
	b0 = b
	b1 = T
	b2 = gd
	b3 = T
	b4 = h
	b5 = e
	b6 = ge
	b7 = d
	b8 = j
	b9 = l
	ca = gf
	cb = T
	cc = T
	cd = T
	goto aa
ai:
	gc = 0
	gd = gc
	ge = 641
	gf = gc
	goto ah
bQ:
	lC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lD = m.G43
	if lC == lD {
		goto bR
	}
	fU = -2147483648
	R = 0
	fV = b + 64 | 4
	a5 = l
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	lE = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[6])))
	if S != 0 {
		goto bT
	}
	f8 = a4
	f9 = R
	ga = P
	gb = a5
bU:
	J = 0
	eC = f8
	eD = J
	eE = b
	eF = J
	eG = J
	eH = J
	eI = h
	eJ = e
	eK = 641
	bH = f9
	eL = d
	eM = j
	eN = ga
	eO = gb
	eP = J
	eQ = J
	eR = J
	eS = J
	goto bD
bM:
	fj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fj {
		goto aj
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fk
	if fk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	fl = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[1])))
	dz = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[2])))
	lr = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lq, dz, lr)
	a = m.M
	if bg == 0 {
		goto bV
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fm {
		v = bg
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fm + 1
	v = bg
ak:
	lv = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[7])))
	lw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fq == 0 {
		goto bW
	}
	lx = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, v, fp)
	a = m.M
	w = lx
bX:
	fr = 641
	if w != 0 {
		goto bY
	}
	gd = v
	ge = fr
	gf = 0
	goto ah
bV:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto bZ
	}
	ls = m.G11
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fn, lt)
	a = m.M
	if lu == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	fo = Fn1378(m, dz)
	a = m.M
	if fo == 0 {
		goto ai
	}
	v = fo
	goto ak
bW:
	ly = m.Env.PyObject_GetAttr(m, v, fp)
	a = m.M
	w = ly
	goto bX
bY:
	fs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fs {
		goto al
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ft
	if ft != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	lz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lA = m.G43
	if lz == lA {
		goto b0
	}
	a3 = w
	fy = -2147483648
	N = 0
	fz = H
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	fA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lB
	O = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[9])))
	if O == 0 {
		fJ = a3
		fK = N
		goto b2
	}
	fB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fB {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = fB + 1
b3:
	P = m.Env.PyObject_Vectorcall(m, a3, fz, fy, O)
	a = m.M
	if N == 0 {
		goto F
	}
	fC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fC {
		goto F
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fD
	if fD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	fE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fE {
		goto am
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fF
	if fF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	fG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fG {
		goto an
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fH
	if fH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
an:
	if P != 0 {
		goto b4
	}
	fI = 0
	fJ = fI
	fK = fI
b2:
	Q = 0
	bY = fJ
	bZ = Q
	b0 = b
	b1 = Q
	b2 = Q
	b3 = fK
	b4 = h
	b5 = e
	b6 = fr
	b7 = d
	b8 = j
	b9 = l
	ca = Q
	cb = Q
	cc = Q
	cd = Q
	goto aa
b0:
	dA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fu {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fu + 1
b5:
	fv = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < fv {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = fv + 1
b6:
	fw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fw {
		goto ao
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fx
	if fx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	a3 = dA
	fy = 1
	N = dB
	fz = b + 64
	goto b1
b4:
	fL = 0
	a4 = m.Env.PyList_New(m, fL)
	a = m.M
	if a4 != 0 {
		goto bQ
	}
	fM = fL
	fN = 641
	fO = P
	fP = l
	goto bN
bR:
	dC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < fQ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = fQ + 1
b7:
	fR = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < fR {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = fR + 1
b8:
	fS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fS {
		goto ap
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fT
	if fT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	fU = 1
	R = dD
	fV = b + 64
	a5 = dC
	goto bS
b9:
	be = b
	ce = fX
	cf = e
	cg = d
	ch = j
	goto Q
bT:
	fW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fW {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fW + 1
ca:
	fX = m.Env.PyObject_Vectorcall(m, a5, fV, fU, S)
	a = m.M
	if R == 0 {
		goto G
	}
	fY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fY {
		goto G
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fZ
	if fZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	f0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f0 {
		goto aq
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f1
	if f1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aq:
	f2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f2 {
		goto ar
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f3
	if f3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ar:
	f4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f4 {
		goto as
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f5
	if f5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f6 {
		goto at
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f7
	if f7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
at:
	if fX != 0 {
		goto b9
	}
	co = 0
	f8 = co
	f9 = co
	ga = co
	gb = co
	goto bU
bq:
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 2
	dF = c + 4
	lH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(lH)+84))
	if 1073741821 < bh {
		cq = dG
		U = dF
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	if dE != 0 {
		cq = dG
		U = dF
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cq = dG
	U = dF
	goto m
V:
	goto bI
g:
	jG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jG {
		j = c
		t = cp
		d = bd
		goto k
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jH
	if jH != 0 {
		j = c
		t = cp
		d = bd
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = c
	t = cp
	d = bd
	goto k
au:
	jE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jE {
		bd = d
		goto g
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jF
	if jF != 0 {
		bd = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bd = d
	goto g
br:
	if o == 0 {
		goto cb
	}
	gK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gK {
		A = o
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gK + 1
	A = o
av:
	lZ = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[5])))
	l4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(l4)+72))
	if gO == 0 {
		goto cc
	}
	l5 = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, A, gN)
	a = m.M
	g = l5
cd:
	if g == 0 {
		jI = A
		jJ = 631
		goto V
	}
	gP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gP {
		goto aw
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gQ
	if gQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	gR = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[1])))
	dK = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[2])))
	l8 = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, l7, dK, l8)
	a = m.M
	if bi == 0 {
		goto ce
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gS {
		B = bi
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gS + 1
	B = bi
ax:
	mc = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[7])))
	md = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if gW == 0 {
		goto cf
	}
	me = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, B, gV)
	a = m.M
	C = me
cg:
	gX = 632
	if C != 0 {
		goto ch
	}
	ct = 0
	ka = ct
	kb = c
	kc = ct
	kd = B
	ke = f
	kf = gX
	kg = c
	kh = d
	ki = ct
	kj = g
	kk = ct
	goto bC
bs:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto ci
	}
	lK = m.G11
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = m.Env.PyErr_GivenExceptionMatches(m, gk, lL)
	a = m.M
	if lM == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	gl = Fn1378(m, cr)
	a = m.M
	if gl == 0 {
		goto ad
	}
	x = gl
	goto U
bt:
	lQ = m.Env.PyObject_GetAttr(m, x, gm)
	a = m.M
	y = lQ
	goto bu
bv:
	dI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gr {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gr + 1
cj:
	gs = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < gs {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = gs + 1
ck:
	gt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gt {
		goto ay
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gu
	if gu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ay:
	gv = 1
	gw = b + 64
	V = dJ
	a6 = dI
	goto bw
bz:
	gI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gI <= cs {
		goto az
	}
	if cs <= gI>>1 {
		goto az
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gJ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gJ + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cs + 1
	lU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(lU+cs<<2))) = z
	goto au
az:
	lV = m.Env.PyList_Append(m, e, z)
	a = m.M
	if lV != -1 {
		goto au
	}
	en = c
	eo = f
	ep = dH
	eq = c
	er = d
	es = z
	et = 0
	goto D
aA:
	jL = 631
	goto ac
cb:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto cm
	}
	lW = m.G11
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_GivenExceptionMatches(m, gL, lX)
	a = m.M
	if lY == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	gM = Fn1378(m, cr)
	a = m.M
	if gM == 0 {
		goto aA
	}
	A = gM
	goto av
cc:
	l6 = m.Env.PyObject_GetAttr(m, A, gN)
	a = m.M
	g = l6
	goto cd
aB:
	en = c
	eo = f
	ep = 632
	eq = c
	er = d
	es = 0
	et = g
	goto D
ce:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto cn
	}
	l9 = m.G11
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_GivenExceptionMatches(m, gT, ma)
	a = m.M
	if mb == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	gU = Fn1378(m, dK)
	a = m.M
	if gU == 0 {
		goto aB
	}
	B = gU
	goto ax
cf:
	mf = m.Env.PyObject_GetAttr(m, B, gV)
	a = m.M
	C = mf
	goto cg
ch:
	gY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gY {
		goto aC
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gZ
	if gZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aC:
	mg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mh = m.G43
	if mg == mh {
		goto co
	}
	X = 0
	g4 = -2147483648
	g5 = H
	a7 = C
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	g6 = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mi
	Y = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[9])))
	if Y == 0 {
		hf = X
		hg = a7
		goto cq
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g7 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = g7 + 1
cr:
	i = m.Env.PyObject_Vectorcall(m, a7, g5, g4, Y)
	a = m.M
	if X == 0 {
		goto H
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g8 {
		goto H
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g9
	if g9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	ha = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ha {
		goto aD
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hb
	if hb != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aD:
	hc = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hc {
		goto aE
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hd
	if hd != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aE:
	if i != 0 {
		goto cs
	}
	he = 0
	hf = he
	hg = he
cq:
	hh = 0
	hR = hh
	hS = hf
	hT = gX
	hU = hh
	hV = hg
ct:
	hW = 0
	cB = hR
	cC = c
	cD = hS
	cE = b
	cF = hW
	cG = f
	cH = h
	cI = e
	cJ = hT
	cK = c
	cL = d
	cM = hU
	cN = g
	cO = hV
	cP = hW
	goto o
co:
	dL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < g0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = g0 + 1
cu:
	g1 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < g1 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = g1 + 1
cv:
	g2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g2 {
		goto aF
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g3
	if g3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aF:
	X = dM
	g4 = 1
	g5 = b + 64
	a7 = dL
	goto cp
aG:
	eu = i
	ev = c
	ew = f
	ex = 634
	ey = c
	ez = d
	eA = 0
	eB = g
	goto C
aH:
	cA = 0
	cB = i
	cC = c
	cD = cA
	cE = b
	cF = cA
	cG = f
	cH = h
	cI = e
	cJ = 635
	cK = c
	cL = d
	cM = cA
	cN = g
	cO = k
	cP = cA
	goto o
cw:
	hX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hX {
		goto aI
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hY
	if hY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aI:
	mI = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[11])))
	mJ = *(*int32)(unsafe.Add(a, uint32(U)))
	h0 = *(*int32)(unsafe.Add(a, uint32(mJ)+72))
	if h0 == 0 {
		goto cx
	}
	mK = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, c, hZ)
	a = m.M
	ac = mK
cy:
	if ac != 0 {
		goto cz
	}
	dV = 0
	cB = i
	cC = c
	cD = dV
	cE = b
	cF = q
	cG = f
	cH = h
	cI = e
	cJ = dU
	cK = c
	cL = d
	cM = dV
	cN = g
	cO = k
	cP = dV
	goto o
cs:
	hi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[1])))
	dN = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[2])))
	mk = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, mj, dN, mk)
	a = m.M
	if bj == 0 {
		goto cA
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hj {
		D = bj
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hj + 1
	D = bj
aJ:
	mo = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[3])))
	mp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if hn == 0 {
		goto cB
	}
	mq = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, D, hm)
	a = m.M
	p = mq
cC:
	dO = 634
	if p != 0 {
		goto cD
	}
	ho = 0
	j0 = i
	j1 = c
	j2 = D
	j3 = f
	j4 = dO
	j5 = c
	j6 = d
	j7 = ho
	j8 = g
	j9 = ho
	goto bB
cA:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto cE
	}
	ml = m.G11
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_GivenExceptionMatches(m, hk, mm)
	a = m.M
	if mn == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	hl = Fn1378(m, dN)
	a = m.M
	if hl == 0 {
		goto aG
	}
	D = hl
	goto aJ
cB:
	mr = m.Env.PyObject_GetAttr(m, D, hm)
	a = m.M
	p = mr
	goto cC
cD:
	hp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hp {
		goto aK
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hq
	if hq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aK:
	ms = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[12])))
	mt = *(*int32)(unsafe.Add(a, uint32(U)))
	hs = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if hs == 0 {
		goto cF
	}
	mu = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, c, hr)
	a = m.M
	Z = mu
cG:
	if Z != 0 {
		goto cH
	}
	bk = 0
	ar = i
	as = c
	at = bk
	au = b
	av = bk
	aw = f
	ax = h
	ay = e
	az = dO
	aA = c
	aB = d
	aC = bk
	aD = g
	aE = p
	aF = bk
	aG = bk
	goto c
cF:
	mv = m.Env.PyObject_GetAttr(m, c, hr)
	a = m.M
	Z = mv
	goto cG
cH:
	mw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mx = m.G43
	if mw == mx {
		goto cI
	}
	aa = 0
	hx = -2147483648
	a8 = p
	hy = H
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	my = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[4])))
	if ab == 0 {
		hI = Z
		hJ = aa
		hK = a8
		goto cK
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hz {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = hz + 1
cL:
	k = m.Env.PyObject_Vectorcall(m, a8, hy, hx, ab)
	a = m.M
	if aa == 0 {
		goto I
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hA {
		goto I
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hB
	if hB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	hC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hC {
		goto aL
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hD
	if hD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	hE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hE {
		goto aM
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hF
	if hF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aM:
	hG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hG {
		goto aN
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hH
	if hH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aN:
	if k != 0 {
		goto cM
	}
	dR = 0
	hI = dR
	hJ = dR
	hK = dR
cK:
	dS = 0
	ar = i
	as = c
	at = hI
	au = b
	av = hJ
	aw = f
	ax = h
	ay = e
	az = dO
	aA = c
	aB = d
	aC = dS
	aD = g
	aE = hK
	aF = dS
	aG = dS
	goto c
cI:
	dP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ht {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ht + 1
cN:
	hu = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hu {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = hu + 1
cO:
	hv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hv {
		goto aO
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hw
	if hw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	aa = dQ
	hx = 1
	a8 = dP
	hy = b + 64
	goto cJ
cM:
	hL = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[1])))
	dT = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[2])))
	mA = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, mz, dT, mA)
	a = m.M
	if bl == 0 {
		goto cP
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hM {
		E = bl
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = hM + 1
	E = bl
aP:
	mE = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[3])))
	mF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if hQ == 0 {
		goto cQ
	}
	mG = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, E, hP)
	a = m.M
	q = mG
cR:
	dU = 635
	if q != 0 {
		goto cw
	}
	hR = i
	hS = E
	hT = dU
	hU = 0
	hV = k
	goto ct
cP:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto cS
	}
	mB = m.G11
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_GivenExceptionMatches(m, hN, mC)
	a = m.M
	if mD == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	hO = Fn1378(m, dT)
	a = m.M
	if hO == 0 {
		goto aH
	}
	E = hO
	goto aP
cQ:
	mH = m.Env.PyObject_GetAttr(m, E, hP)
	a = m.M
	q = mH
	goto cR
cx:
	mL = m.Env.PyObject_GetAttr(m, c, hZ)
	a = m.M
	ac = mL
	goto cy
cz:
	mM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mN = m.G43
	if mM == mN {
		goto cT
	}
	a9 = q
	ad = 0
	h5 = H
	h6 = -2147483648
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	mO = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[4])))
	if ae == 0 {
		ih = ac
		ii = a9
		ij = ad
		goto cV
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < h7 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = h7 + 1
cW:
	n = m.Env.PyObject_Vectorcall(m, a9, h5, h6, ae)
	a = m.M
	if ad == 0 {
		goto J
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < h8 {
		goto J
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h9
	if h9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	ia = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ia {
		goto aQ
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ib
	if ib != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aQ:
	ic = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ic {
		goto aR
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = id
	if id != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	ie = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ie {
		goto aS
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ig
	if ig != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aS:
	if n != 0 {
		goto cX
	}
	dY = 0
	ih = dY
	ii = dY
	ij = dY
cV:
	dZ = 0
	cQ = i
	cR = c
	cS = ih
	cT = b
	cU = ii
	cV = ij
	cW = f
	cX = h
	cY = e
	cZ = dU
	c0 = c
	c1 = d
	c2 = dZ
	c3 = g
	c4 = dZ
	c5 = k
	c6 = dZ
	goto p
cT:
	dW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < h1 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = h1 + 1
cY:
	h2 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < h2 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = h2 + 1
cZ:
	h3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h3 {
		goto aT
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h4
	if h4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aT:
	a9 = dW
	ad = dX
	h5 = b + 64
	h6 = 1
	goto cU
cX:
	ik = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[1])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[2])))
	mQ = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, mP, d0, mQ)
	a = m.M
	if bm == 0 {
		goto c0
	}
	il = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < il {
		F = bm
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = il + 1
	F = bm
aU:
	mU = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[3])))
	mV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(mV)+72))
	if ip == 0 {
		goto c1
	}
	mW = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, F, io)
	a = m.M
	r = mW
c2:
	d1 = 636
	if r != 0 {
		goto c3
	}
	d2 = 0
	ar = i
	as = c
	at = F
	au = b
	av = d2
	aw = f
	ax = h
	ay = e
	az = d1
	aA = c
	aB = d
	aC = d2
	aD = g
	aE = n
	aF = k
	aG = d2
	goto c
aV:
	cz = 0
	ar = i
	as = c
	at = cz
	au = b
	av = cz
	aw = f
	ax = h
	ay = e
	az = 636
	aA = c
	aB = d
	aC = cz
	aD = g
	aE = n
	aF = k
	aG = cz
	goto c
c0:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto c4
	}
	mR = m.G11
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_GivenExceptionMatches(m, im, mS)
	a = m.M
	if mT == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	in = Fn1378(m, d0)
	a = m.M
	if in == 0 {
		goto aV
	}
	F = in
	goto aU
c1:
	mX = m.Env.PyObject_GetAttr(m, F, io)
	a = m.M
	r = mX
	goto c2
c3:
	iq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iq {
		goto aW
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ir
	if ir != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	mY = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[13])))
	mZ = *(*int32)(unsafe.Add(a, uint32(U)))
	it = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if it == 0 {
		goto c5
	}
	m0 = m.T0[it].(func(*base.Module, int32, int32) int32)(m, c, is)
	a = m.M
	af = m0
c6:
	if af != 0 {
		goto c7
	}
	cu = 0
	cQ = i
	cR = c
	cS = cu
	cT = b
	cU = cu
	cV = r
	cW = f
	cX = h
	cY = e
	cZ = d1
	c0 = c
	c1 = d
	c2 = cu
	c3 = g
	c4 = n
	c5 = k
	c6 = cu
	goto p
c5:
	m1 = m.Env.PyObject_GetAttr(m, c, is)
	a = m.M
	af = m1
	goto c6
c7:
	m2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m3 = m.G43
	if m2 == m3 {
		goto c8
	}
	iy = -2147483648
	ag = 0
	ba = r
	iz = H
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	m4 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[4])))
	if ah == 0 {
		iJ = af
		iK = ag
		iL = ba
		goto da
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iA {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = iA + 1
db:
	ai = m.Env.PyObject_Vectorcall(m, ba, iz, iy, ah)
	a = m.M
	if ag == 0 {
		goto K
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iB {
		goto K
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iC
	if iC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	iD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iD {
		goto aX
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iE
	if iE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aX:
	iF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iF {
		goto aY
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iG
	if iG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aY:
	iH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iH {
		goto aZ
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iI
	if iI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aZ:
	if ai != 0 {
		goto dc
	}
	d5 = 0
	iJ = d5
	iK = d5
	iL = d5
da:
	cv = 0
	bp = i
	bq = c
	br = iJ
	bs = b
	bt = cv
	bu = iK
	bv = iL
	aH = f
	bw = h
	bx = e
	by = d1
	bz = c
	bA = d
	bB = cv
	bC = g
	bD = cv
	bE = n
	bF = k
	bG = cv
	goto f
c8:
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iu {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = iu + 1
dd:
	iv = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < iv {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = iv + 1
de:
	iw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iw {
		goto a0
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ix
	if ix != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a0:
	iy = 1
	ag = d4
	ba = d3
	iz = b + 64
	goto c9
dc:
	iM = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[1])))
	d6 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[2])))
	m6 = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, m5, d6, m6)
	a = m.M
	if bn == 0 {
		goto df
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iN {
		G = bn
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iN + 1
	G = bn
a1:
	na = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[3])))
	nb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if iR == 0 {
		goto dg
	}
	nc = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, G, iQ)
	a = m.M
	s = nc
dh:
	d7 = 637
	if s != 0 {
		goto di
	}
	iS = 0
	ar = i
	as = c
	at = G
	au = b
	av = ai
	aw = f
	ax = h
	ay = e
	az = d7
	aA = c
	aB = d
	aC = iS
	aD = g
	aE = n
	aF = k
	aG = iS
	goto c
a2:
	eg = 0
	ar = i
	as = c
	at = eg
	au = b
	av = ai
	aw = f
	ax = h
	ay = e
	az = 637
	aA = c
	aB = d
	aC = eg
	aD = g
	aE = n
	aF = k
	aG = eg
	goto c
df:
	iO = m.Env.PyErr_Occurred(m)
	a = m.M
	if iO == 0 {
		goto dj
	}
	m7 = m.G11
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_GivenExceptionMatches(m, iO, m8)
	a = m.M
	if m9 == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	iP = Fn1378(m, d6)
	a = m.M
	if iP == 0 {
		goto a2
	}
	G = iP
	goto a1
dg:
	nd = m.Env.PyObject_GetAttr(m, G, iQ)
	a = m.M
	s = nd
	goto dh
di:
	iT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iT {
		goto a3
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iU
	if iU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a3:
	ne = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[14])))
	nf = *(*int32)(unsafe.Add(a, uint32(U)))
	iW = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if iW == 0 {
		goto dk
	}
	ng = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, c, iV)
	a = m.M
	aj = ng
dl:
	if aj != 0 {
		goto dm
	}
	bo = 0
	bp = i
	bq = c
	br = bo
	bs = b
	bt = ai
	bu = s
	bv = bo
	aH = f
	bw = h
	bx = e
	by = d7
	bz = c
	bA = d
	bB = bo
	bC = g
	bD = bo
	bE = n
	bF = k
	bG = bo
	goto f
dk:
	nh = m.Env.PyObject_GetAttr(m, c, iV)
	a = m.M
	aj = nh
	goto dl
dm:
	ni = *(*int32)(unsafe.Add(a, uint32(s)+4))
	nj = m.G43
	if ni == nj {
		goto dn
	}
	bb = s
	i1 = -2147483648
	i2 = H
	ak = 0
do:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	nk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[4])))
	if al == 0 {
		jc = aj
		jd = bb
		je = ak
		goto dp
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i3 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = i3 + 1
dq:
	ea = m.Env.PyObject_Vectorcall(m, bb, i2, i1, al)
	a = m.M
	if ak == 0 {
		goto L
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i4 {
		goto L
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = i5
	if i5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	i6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i6 {
		goto a4
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = i7
	if i7 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a4:
	i8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i8 {
		goto a5
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i9
	if i9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a5:
	ja = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ja {
		goto a6
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jb
	if jb != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a6:
	if ea != 0 {
		goto dr
	}
	eb = 0
	jc = eb
	jd = eb
	je = eb
dp:
	ec = 0
	bp = i
	bq = c
	br = jc
	bs = b
	bt = ai
	bu = jd
	bv = ec
	aH = f
	bw = h
	bx = e
	by = d7
	bz = c
	bA = d
	bB = ec
	bC = g
	bD = je
	bE = n
	bF = k
	bG = ec
	goto f
dn:
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iX {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iX + 1
ds:
	iY = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < iY {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = iY + 1
dt:
	iZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iZ {
		goto a7
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i0
	if i0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a7:
	bb = d8
	i1 = 1
	i2 = b + 64
	ak = d9
	goto do
dr:
	am = m.Env.PyList_New(m, int32(4))
	a = m.M
	if am == 0 {
		ed = 0
		cQ = i
		cR = c
		cS = ed
		cT = b
		cU = ai
		cV = ea
		cW = f
		cX = h
		cY = e
		cZ = 633
		c0 = c
		c1 = d
		c2 = ed
		c3 = g
		c4 = n
		c5 = k
		c6 = ed
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(cw))) = k
	nl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nm = m.G43
	if nl == nm {
		goto du
	}
	jj = -2147483648
	jk = H
	bc = g
	an = 0
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	nn = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[15])))
	if ao == 0 {
		jw = i
		jx = am
		jy = bc
		jz = an
		goto dw
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jl {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = jl + 1
dx:
	ap = m.Env.PyObject_Vectorcall(m, bc, jk, jj, ao)
	a = m.M
	if an == 0 {
		goto M
	}
	jm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jm {
		goto M
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jn
	if jn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	jo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jo {
		goto a8
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jp
	if jp != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a8:
	jq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jq {
		goto a9
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jr
	if jr != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	js = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < js {
		goto ba
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jt
	if jt != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ba:
	ju = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ju {
		goto bb
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jv
	if jv != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bb:
	if ap != 0 {
		goto dy
	}
	cx = 0
	jw = cx
	jx = cx
	jy = cx
	jz = cx
dw:
	aq = 0
	bp = jw
	bq = c
	br = aq
	bs = b
	bt = aq
	bu = jx
	bv = aq
	aH = f
	bw = h
	bx = e
	by = 631
	bz = c
	bA = d
	bB = aq
	bC = jy
	bD = aq
	bE = aq
	bF = aq
	bG = jz
	goto f
du:
	ee = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(g)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < jf {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = jf + 1
dz:
	jg = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < jg {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = jg + 1
dA:
	jh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jh {
		goto bc
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ji
	if ji != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bc:
	jj = 1
	jk = b + 64
	bc = ee
	an = ef
	goto dv
dy:
	if d == 0 {
		goto N
	}
	jA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jA {
		goto N
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jB
	if jB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	jC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jC <= cy {
		goto bd
	}
	if cy <= jC>>1 {
		goto bd
	}
	jD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jD {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = jD + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cy + 1
	no = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(no+cy<<2))) = ap
be:
	bd = ap
	goto g
dC:
	eh = c
	ei = f
	ej = 640
	ek = c
	el = ap
	em = 0
	goto E
bd:
	np = m.Env.PyList_Append(m, e, ap)
	a = m.M
	if np == -1 {
		goto dC
	}
	goto be
	goto be
}
func Fn1902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, hd, c, he, bc, bB, cr, hf, hg, bC, cs, bD, bE, bF, bG, ct int32
	var bH, cu, bI, hh, cv, cw, cx, bJ, cy, bK, cz, cA, hi, aC, cB, cC int32
	var cD, cE, cF, cG, cH, cI, bd, cJ, be, hj, hk, hl, b, aD, hm, hn int32
	var d, cK, cL, ho, aE, hp, cM, bL, hq, hr, hs, ht, cN, v, hu, hv int32
	var hw, hx, hy, bM, cO, cP, bf, cQ, e, cR, bN, hz, cS, hA, hB, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, bg, hL, aF, hM, hN, bO, hO, hP int32
	var hQ, hR, cT, w, hS, hT, hU, hV, hW, bP, cU, cV, bh, cW, cX, bQ int32
	var hX, cY, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, bi, cZ, h9 int32
	var aG, ia, ib, bR, ic, id, ie, ig, c0, x, ih, ii, ij, ik, il, bS int32
	var c1, c2, bj, c3, c4, im, bT, in, aH, c5, c6, io, ip, iq, c7, y int32
	var ir, c8, is, c9, it, iu, i, bU, da, db, iv, aI, iw, ix, bV, iy int32
	var iz, iA, z, iB, iC, iD, iE, iF, bW, dc, dd, de, iG, aJ, df, dg int32
	var dh, bX, iH, di, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, bk int32
	var dj, iT, aK, iU, iV, bY, iW, iX, iY, iZ, dk, A, i0, i1, i2, i3 int32
	var i4, bZ, dl, dm, bl, dn, do, i5, b0, i6, aL, dp, dq, i7, i8, i9 int32
	var dr, B, ja, ds, jb, dt, jc, jd, j, b1, du, dv, dw, je, aM, jf int32
	var jg, b2, jh, ji, jj, C, jk, jl, jm, jn, jo, b3, dx, dy, dz, jp int32
	var aN, dA, dB, dC, b4, jq, dD, jr, js, jt, ju, jv, jw, jx, jy, jz int32
	var jA, jB, bm, dE, dF, dG, jC, b5, jD, aO, dH, dI, jE, jF, jG, dJ int32
	var J, jH, dK, bn, jI, jJ, jK, dL, k, dM, dN, jL, dO, bo, jM, jN int32
	var jO, dP, t, b6, jP, jQ, dQ, jR, jS, b7, dR, dS, dT, dU, dV, dW int32
	var dX, b8, jT, s, bp, dY, dZ, jU, d0, d1, d2, b9, as, aP, aQ, ca int32
	var d3, jV, d4, d5, d6, jW, d7, d8, d9, ea, eb, ec, jX, jY, u, ed int32
	var ee, ef, eg, eh, jZ, j0, j1, ei, ej, ek, j2, el, aR, at, em, en int32
	var eo, j3, j4, j5, j6, j7, j8, j9, ka, ep, eq, er, es, et, eu, R int32
	var ev, kb, kc, au, ew, ex, ey, kd, S, ez, ke, kf, bq, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, cb, eL, kg, kh, K, ki, eM, kj int32
	var eN, kk, kl, aS, eO, eP, eQ, eR, eS, T, eT, km, kn, av, eU, eV int32
	var eW, ko, U, eX, kp, kq, br, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, kr, cc, ks, aT, fa, fb, kt, ku, kv, fc, D, kw, fd int32
	var kx, fe, ky, kz, aU, ff, fg, fh, fi, fj, fk, fl, V, fm, kA, kB int32
	var aw, fn, fo, fp, kC, W, fq, kD, kE, bs, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, kF, cd, kG, aV, fD, fE, kH, kI, kJ, fF int32
	var E, kK, fG, kL, fH, kM, kN, l, ce, cf, fI, fJ, kO, aW, kP, kQ int32
	var cg, kR, kS, kT, F, kU, kV, kW, kX, kY, ch, fK, fL, fM, kZ, aX int32
	var fN, fO, k0, fP, k1, ci, k2, aY, fQ, fR, k3, k4, k5, fS, G, k6 int32
	var fT, k7, fU, k8, k9, aZ, fV, fW, fX, fY, la, cj, lb, a0, fZ, f0 int32
	var lc, ld, le, f1, H, lf, f2, lg, f3, lh, li, a1, f4, f5, f6, f7 int32
	var bt, bu, bv, f8, f9, ga, gb, a2, a3, gc, gd, ge, X, ck, lj, lk int32
	var ax, gf, gg, gh, gi, ll, Y, gj, lm, ln, bw, gk, gl, gm, gn, gp int32
	var gq, gr, cl, cm, cn, co, gs, gt, gu, lo, cp, lp, a4, gv, gw, lq int32
	var lr, ls, gx, I, lt, gy, lu, gz, lv, lw, a5, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, n, o, p, q, r, bx, gJ, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, ay, gK, gL, gM, gN, L, N, O, P int32
	var gO, gP, gQ, gR, gS, gT, al, am, an, az, aA, aB, gU, gV, a6, a7 int32
	var a8, a9, gW, gX, gY, gZ, g0, g1, ao, ap, aq, g2, g3, g4, f, g int32
	var h, g5, g6, Q, ar, by, g7, g8, bz, lx, ly, lz, g9, lA, lB, lC int32
	var bA, ha, hb, hc, ba, bb int32
	var lD int64
	_, _, _, _ = hl, j7, lz, lC
	cq = 0
	hd = m.G0
	c = hd - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cq
	he = m.G1
	lD = *(*int64)(unsafe.Add(a, uint32(he)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = lD
	if l3 == cq {
		goto L
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc < 0 {
		goto g
	}
	if bc == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto bo
	default:
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = be + 83401
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = be + 98896
	hj = m.G10
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, be+98279, c+16)
	a = m.M
j:
	hc = m.G1
	Fn1863(m, hc+83370, 51, hc+2330)
	a = m.M
	ba = c
	bb = 0
k:
	m.G0 = ba + 128
	return bb
g:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bA == 0 {
		goto j
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ha {
		goto j
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hb
	if hb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto j
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bG
	g9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g9 + 83401
	lA = m.G10
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, g9+98852, c+80)
	a = m.M
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bz + 83401
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bz + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bz + 98896
	lx = m.G10
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_Format(m, ly, bz+98279, c+48)
	a = m.M
	goto g
l:
	aD = 0
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[17])))
	d = Fn1857(m, hn, aD, aD, aD, aD)
	a = m.M
	if d != 0 {
		goto br
	}
	cK = m.G1
	Fn1863(m, cK+83370, 52, cK+2330)
	a = m.M
	Q = c
	ar = aD
z:
	by = *(*int32)(unsafe.Add(a, uint32(Q)+100))
	if by == 0 {
		ba = Q
		bb = ar
		goto k
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g7 {
		ba = Q
		bb = ar
		goto k
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = g8
	if g8 != 0 {
		ba = Q
		bb = ar
		goto k
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	ba = Q
	bb = ar
	goto k
L:
	if l2 != 1 {
		goto bp
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cJ + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bd
	b = bd
	goto l
M:
	hf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+87)))
	if hg&4 == 0 {
		goto bt
	}
	bC = l2 << 2
	cs = l1 + bC
	bD = c + 112 + bC
	bE = 0
bu:
	bF = bE << 2
	bG = *(*int32)(unsafe.Add(a, uint32(l3+16+bF)))
	ct = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ct == 0 {
		goto bv
	}
	bH = bD + 4
	cu = ct
	bI = c + 100 + bC
bw:
	hh = *(*int32)(unsafe.Add(a, uint32(cu)))
	if hh == bG {
		goto bx
	}
	cv = 4
	cw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if cw != 0 {
		bH = bH + cv
		cu = cw
		bI = bI + cv
		goto bw
	}
bv:
	cx = Fn1903(m, bG, c+112, bD, c+104)
	a = m.M
	if cx != 1 {
		goto by
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(cs+bF)))
	cy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cy {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cy + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bJ
bA:
	cA = bE + 1
	if cA != bc {
		bE = cA
		goto bu
	}
bB:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if 0 < l2 {
		b = aC
		goto l
	}
	cB = (1 - l2) & 7
	if cB == 0 {
		cG = l2
		goto bC
	}
	cC = l2
	cD = cB
bD:
	if aC == 0 {
		goto N
	}
	cE = cC + 1
	cF = cD + -1
	if cF != 0 {
		cC = cE
		cD = cF
		goto bD
	}
	cG = cE
bC:
	if uint32(l2+6) < 7 {
		b = aC
		goto l
	}
	cH = cG + -1
bE:
	if aC == 0 {
		goto N
	}
	cI = cH + 8
	if cI != 0 {
		cH = cI
		goto bE
	}
	b = aC
	goto l
bo:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cr {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cr + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bB
	goto M
by:
	if cx != -1 {
		goto bq
	}
	goto g
bt:
	hi = Fn1904(m, l3, c+112, c+100, l2, bc)
	a = m.M
	if hi < 0 {
		goto g
	}
	goto bB
bx:
	bK = *(*int32)(unsafe.Add(a, uint32(cs+bF)))
	cz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cz + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK
	goto bA
br:
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cL {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cL + 1
bH:
	ho = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[18])))
	hp = m.G5
	if aE != hp {
		goto bI
	}
	cM = m.G5
	if b != cM {
		goto m
	}
	e = cM
bJ:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + 1
bK:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hz = m.G17
	if bN != hz {
		goto bL
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		X = e
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cS + 1
	X = e
O:
	ck = 56
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[19])))
	ax = m.Env.PyUnicode_Concat(m, lk, X)
	a = m.M
	if ax != 0 {
		goto bM
	}
	gf = 0
	ag = gf
	ah = ck
	ai = X
	aj = d
	ak = gf
	ay = e
A:
	gK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gK {
		goto P
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gL
	if gL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	if ak == 0 {
		L = ag
		N = ah
		O = ai
		P = aj
		goto n
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gM {
		L = ag
		N = ah
		O = ai
		P = aj
		goto n
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gN
	if gN != 0 {
		L = ag
		N = ah
		O = ai
		P = aj
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	L = ag
	N = ah
	O = ai
	P = aj
n:
	if P == 0 {
		al = L
		am = N
		an = O
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gO {
		al = L
		am = N
		an = O
		goto h
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gP
	if gP != 0 {
		al = L
		am = N
		an = O
		goto h
	}
	gQ = L
	gR = N
	gS = O
	gT = P
bN:
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	al = gQ
	am = gR
	an = gS
h:
	if an == 0 {
		a6 = al
		a7 = am
		goto B
	}
	az = al
	aA = am
	aB = an
C:
	gU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gU {
		a6 = az
		a7 = aA
		goto B
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gV
	if gV != 0 {
		a6 = az
		a7 = aA
		goto B
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	a6 = az
	a7 = aA
B:
	if a6 == 0 {
		ao = c
		ap = a7
		aq = d
		goto d
	}
	a8 = a6
	a9 = a7
Q:
	gW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gW {
		ao = c
		ap = a9
		aq = d
		goto d
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gX
	if gX != 0 {
		ao = c
		ap = a9
		aq = d
		goto d
	}
	gY = a8
	gZ = c
	g0 = a9
	g1 = d
bO:
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
	ao = gZ
	ap = g0
	aq = g1
d:
	g2 = m.G1
	Fn1863(m, g2+83370, ap, g2+2330)
	a = m.M
	g3 = ao
	g4 = aq
bP:
	f = g3
	g = g4
	h = 0
a:
	g5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g5 {
		Q = f
		ar = h
		goto z
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g6
	if g6 != 0 {
		Q = f
		ar = h
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	Q = f
	ar = h
	goto z
e:
	if b == 0 {
		L = ac
		N = ad
		O = ae
		P = af
		goto n
	}
	ag = ac
	ah = ad
	ai = ae
	aj = af
	ak = 0
	ay = b
	goto A
c:
	ac = Z
	ad = aa
	ae = ab
	af = 0
	goto e
o:
	gJ = 0
	Z = gJ
	aa = bx
	ab = gJ
	goto c
b:
	ag = n
	ah = o
	ai = 0
	aj = p
	ak = q
	ay = r
	goto A
R:
	gI = 0
	n = gI
	o = gF
	p = gI
	q = gG
	r = gH
	goto b
bQ:
	gs = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gs {
		goto S
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gt
	if gt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
S:
	gu = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[20])))
	cp = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[21])))
	lp = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lo, cp, lp)
	a = m.M
	if a4 == 0 {
		goto bR
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gv {
		I = a4
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gv + 1
	I = a4
T:
	lt = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[22])))
	lu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gz == 0 {
		goto bS
	}
	lv = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, I, gy)
	a = m.M
	a5 = lv
bT:
	if a5 != 0 {
		goto bU
	}
	gA = 0
	n = gA
	o = 57
	p = gA
	q = I
	r = e
	goto b
D:
	n = cl
	o = cm
	p = cn
	q = 0
	r = co
	goto b
U:
	n = 0
	o = gc
	p = d
	q = gd
	r = ge
	goto b
bV:
	hL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[23])))
	hM = m.G5
	if aF != hM {
		goto bW
	}
	hN = m.G5
	if b != hN {
		goto p
	}
E:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cX + 1
bX:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hX = m.G17
	if bQ != hX {
		goto bY
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cY {
		V = b
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cY + 1
	V = b
V:
	fm = 59
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[19])))
	aw = m.Env.PyUnicode_Concat(m, kB, V)
	a = m.M
	if aw != 0 {
		goto bZ
	}
	n = V
	o = fm
	p = 0
	q = d
	r = b
	goto b
F:
	e = b
	goto bJ
W:
	if cQ == 0 {
		goto bV
	}
	goto F
m:
	cN = 55
	v = m.Env.PyObject_RichCompare(m, b, aE, int32(2))
	a = m.M
	if v == 0 {
		bx = cN
		goto o
	}
	hu = m.G31
	if v == hu {
		goto X
	}
	hv = m.G30
	if v == hv {
		goto X
	}
	hw = m.G5
	if v != hw {
		goto b0
	}
X:
	hx = m.G31
	bM = base.B2i32(v == hx)
b1:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto Y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	bf = 0
	if bM < bf {
		ac = bf
		ad = cN
		ae = bf
		af = bf
		goto e
	}
	cQ = bM
	goto W
bI:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hq = m.G35
	if bL == hq {
		goto m
	}
	hr = m.G36
	if bL != hr {
		goto b2
	}
	if b == aE {
		goto F
	}
	goto m
b2:
	hs = m.G17
	if bL != hs {
		goto m
	}
	if b == aE {
		goto F
	}
	ht = m.Env.PyUnicode_Equal(m, b, aE)
	a = m.M
	cQ = base.B2i32(ht != 0)
	goto W
b0:
	hy = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bM = hy
	goto b1
bL:
	hA = m.G36
	if bN != hA {
		goto b3
	}
	hB = m.G36
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+44))
	hD = m.T0[hC].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bg = hD
Z:
	if bg != 0 {
		X = bg
		goto O
	}
	gc = 56
	gd = 0
	ge = e
	goto U
b3:
	hE = m.G35
	if bN == hE {
		hF = m.G35
		hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
		hH = m.T0[hG].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bg = hH
		goto Z
	}
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[24])))
	hK = m.Env.PyObject_Format(m, e, hJ)
	a = m.M
	bg = hK
	goto Z
i:
	gF = a2
	gG = a3
	gH = b
	goto R
aa:
	a2 = 60
	a3 = 0
	goto i
ab:
	n = f9
	o = ga
	p = 0
	q = gb
	r = b
	goto b
ac:
	a2 = 61
	a3 = 0
	goto i
ad:
	a2 = 62
	a3 = 0
	goto i
q:
	f8 = 0
	ag = f8
	ah = bt
	ai = bu
	aj = f8
	ak = bv
	ay = b
	goto A
b4:
	h9 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[25])))
	ia = m.G5
	if aG != ia {
		goto b5
	}
	ib = m.G5
	if b != ib {
		goto r
	}
G:
	c4 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[20])))
	bT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[26])))
	in = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, im, bT, in)
	a = m.M
	if aH == 0 {
		goto b6
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c5 {
		y = aH
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = c5 + 1
	y = aH
ae:
	ir = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[27])))
	is = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if c9 == 0 {
		goto b7
	}
	it = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, y, c8)
	a = m.M
	i = it
b8:
	bU = 64
	if i != 0 {
		goto b9
	}
	Z = y
	aa = bU
	ab = 0
	goto c
af:
	if cW == 0 {
		goto b4
	}
	goto E
p:
	cT = 58
	w = m.Env.PyObject_RichCompare(m, b, aF, int32(2))
	a = m.M
	if w == 0 {
		bx = cT
		goto o
	}
	hS = m.G31
	if w == hS {
		goto ag
	}
	hT = m.G30
	if w == hT {
		goto ag
	}
	hU = m.G5
	if w != hU {
		goto ca
	}
ag:
	hV = m.G31
	bP = base.B2i32(w == hV)
cb:
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cU {
		goto ah
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cV
	if cV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	bh = 0
	if bP < bh {
		ac = bh
		ad = cT
		ae = bh
		af = bh
		goto e
	}
	cW = bP
	goto af
bW:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hO = m.G35
	if bO == hO {
		goto p
	}
	hP = m.G36
	if bO != hP {
		goto cc
	}
	if b == aF {
		goto E
	}
	goto p
cc:
	hQ = m.G17
	if bO != hQ {
		goto p
	}
	if b == aF {
		goto E
	}
	hR = m.Env.PyUnicode_Equal(m, b, aF)
	a = m.M
	cW = base.B2i32(hR != 0)
	goto af
ca:
	hW = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bP = hW
	goto cb
bY:
	hY = m.G36
	if bQ != hY {
		goto cd
	}
	hZ = m.G36
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+44))
	h1 = m.T0[h0].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bi = h1
ai:
	if bi != 0 {
		V = bi
		goto V
	}
	cZ = 0
	n = cZ
	o = 59
	p = cZ
	q = d
	r = b
	goto b
cd:
	h2 = m.G35
	if bQ == h2 {
		h3 = m.G35
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)+44))
		h5 = m.T0[h4].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		bi = h5
		goto ai
	}
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[24])))
	h8 = m.Env.PyObject_Format(m, b, h7)
	a = m.M
	bi = h8
	goto ai
aj:
	fl = 0
	Z = fl
	aa = 64
	ab = fl
	goto c
ak:
	Z = 0
	aa = fj
	ab = fk
	goto c
H:
	eT = 65
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[19])))
	av = m.Env.PyUnicode_Concat(m, kn, T)
	a = m.M
	if av != 0 {
		goto ce
	}
	n = d
	o = eT
	p = T
	q = 0
	r = b
	goto b
al:
	eS = 0
	Z = eS
	aa = 69
	ab = eS
	goto c
I:
	ev = 70
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[19])))
	au = m.Env.PyUnicode_Concat(m, kc, R)
	a = m.M
	if au != 0 {
		goto cf
	}
	n = 0
	o = ev
	p = d
	q = R
	r = b
	goto b
J:
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dE {
		goto am
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dF
	if dF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
am:
	dG = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[20])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[28])))
	jD = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jC, b5, jD)
	a = m.M
	if aO == 0 {
		goto cg
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dH {
		J = aO
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dH + 1
	J = aO
an:
	jH = m.G1
	dK = 74
	bn = m.Env.PyObject_Repr(m, J)
	a = m.M
	if bn != 0 {
		goto ch
	}
	az = 0
	aA = dK
	aB = J
	goto C
ci:
	iT = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[29])))
	iU = m.G5
	if aK != iU {
		goto cj
	}
	iV = m.G5
	if b != iV {
		goto s
	}
K:
	do = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[20])))
	b0 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[26])))
	i6 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, i5, b0, i6)
	a = m.M
	if aL == 0 {
		goto ck
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dp {
		B = aL
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dp + 1
	B = aL
ao:
	ja = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[27])))
	jb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if dt == 0 {
		goto cl
	}
	jc = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, B, ds)
	a = m.M
	j = jc
cm:
	b1 = 69
	if j != 0 {
		goto cn
	}
	du = 0
	ac = du
	ad = b1
	ae = du
	af = B
	goto e
ap:
	if c3 == 0 {
		goto ci
	}
	goto G
r:
	c0 = 63
	x = m.Env.PyObject_RichCompare(m, b, aG, int32(2))
	a = m.M
	if x == 0 {
		bx = c0
		goto o
	}
	ih = m.G31
	if x == ih {
		goto aq
	}
	ii = m.G30
	if x == ii {
		goto aq
	}
	ij = m.G5
	if x != ij {
		goto co
	}
aq:
	ik = m.G31
	bS = base.B2i32(x == ik)
cp:
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c1 {
		goto ar
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	if c2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	bj = 0
	if bS < bj {
		ac = bj
		ad = c0
		ae = bj
		af = bj
		goto e
	}
	c3 = bS
	goto ap
b5:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ic = m.G35
	if bR == ic {
		goto r
	}
	id = m.G36
	if bR != id {
		goto cq
	}
	if b == aG {
		goto G
	}
	goto r
cq:
	ie = m.G17
	if bR != ie {
		goto r
	}
	if b == aG {
		goto G
	}
	ig = m.Env.PyUnicode_Equal(m, b, aG)
	a = m.M
	c3 = base.B2i32(ig != 0)
	goto ap
co:
	il = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bS = il
	goto cp
b6:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto cr
	}
	io = m.G11
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, c6, ip)
	a = m.M
	if iq == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	c7 = Fn1864(m, bT)
	a = m.M
	if c7 == 0 {
		goto aj
	}
	y = c7
	goto ae
b7:
	iu = m.Env.PyObject_GetAttr(m, y, c8)
	a = m.M
	i = iu
	goto b8
b9:
	da = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	iv = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[30])))
	iw = m.G5
	if aI != iw {
		goto cs
	}
	ix = m.G5
	if i != ix {
		goto t
	}
	aJ = 1
u:
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < df {
		goto at
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	if aJ == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dh + 1
ct:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iH = m.G17
	if bX != iH {
		goto cu
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < di {
		T = b
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = di + 1
	T = b
	goto H
cv:
	iG = m.Env.PyUnicode_Equal(m, i, aI)
	a = m.M
	aJ = base.B2i32(iG != 0)
	goto u
t:
	z = m.Env.PyObject_RichCompare(m, i, aI, int32(2))
	a = m.M
	if z == 0 {
		fj = bU
		fk = i
		goto ak
	}
	iB = m.G31
	if z == iB {
		goto au
	}
	iC = m.G30
	if z == iC {
		goto au
	}
	iD = m.G5
	if z != iD {
		goto cw
	}
au:
	iE = m.G31
	bW = base.B2i32(z == iE)
cx:
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dc {
		goto av
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dd
	if dd != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	de = 0
	if bW < de {
		Z = de
		aa = bU
		ab = i
		goto c
	}
	aJ = bW
	goto u
cs:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iy = m.G35
	if bV == iy {
		goto t
	}
	iz = m.G36
	if bV != iz {
		goto cy
	}
	if i != aI {
		goto t
	}
	aJ = 1
	goto u
cy:
	iA = m.G17
	if bV != iA {
		goto t
	}
	if i != aI {
		goto cv
	}
	aJ = 1
	goto u
cw:
	iF = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bW = iF
	goto cx
cu:
	iI = m.G36
	if bX != iI {
		goto cz
	}
	iJ = m.G36
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+44))
	iL = m.T0[iK].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bk = iL
aw:
	if bk != 0 {
		T = bk
		goto H
	}
	dj = 0
	n = d
	o = 65
	p = dj
	q = dj
	r = b
	goto b
cz:
	iM = m.G35
	if bX == iM {
		iN = m.G35
		iO = *(*int32)(unsafe.Add(a, uint32(iN)+44))
		iP = m.T0[iO].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		bk = iP
		goto aw
	}
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[24])))
	iS = m.Env.PyObject_Format(m, b, iR)
	a = m.M
	bk = iS
	goto aw
ax:
	if dn == 0 {
		goto J
	}
	goto K
s:
	dk = 68
	A = m.Env.PyObject_RichCompare(m, b, aK, int32(2))
	a = m.M
	if A == 0 {
		bx = dk
		goto o
	}
	i0 = m.G31
	if A == i0 {
		goto ay
	}
	i1 = m.G30
	if A == i1 {
		goto ay
	}
	i2 = m.G5
	if A != i2 {
		goto cA
	}
ay:
	i3 = m.G31
	bZ = base.B2i32(A == i3)
cB:
	dl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dl {
		goto az
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dm
	if dm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
az:
	bl = 0
	if bZ < bl {
		ac = bl
		ad = dk
		ae = bl
		af = bl
		goto e
	}
	dn = bZ
	goto ax
cj:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = m.G35
	if bY == iW {
		goto s
	}
	iX = m.G36
	if bY != iX {
		goto cC
	}
	if b == aK {
		goto K
	}
	goto s
cC:
	iY = m.G17
	if bY != iY {
		goto s
	}
	if b == aK {
		goto K
	}
	iZ = m.Env.PyUnicode_Equal(m, b, aK)
	a = m.M
	dn = base.B2i32(iZ != 0)
	goto ax
cA:
	i4 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bZ = i4
	goto cB
ck:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto cD
	}
	i7 = m.G11
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, dq, i8)
	a = m.M
	if i9 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	dr = Fn1864(m, b0)
	a = m.M
	if dr == 0 {
		goto al
	}
	B = dr
	goto ao
cl:
	jd = m.Env.PyObject_GetAttr(m, B, ds)
	a = m.M
	j = jd
	goto cm
cn:
	dv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dv {
		goto aA
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dw
	if dw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	je = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[30])))
	jf = m.G5
	if aM != jf {
		goto cE
	}
	jg = m.G5
	if j != jg {
		goto v
	}
	aN = 1
w:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dA {
		goto aB
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	if dB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	if aN == 0 {
		goto J
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dC {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dC + 1
cF:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jq = m.G17
	if b4 != jq {
		goto cG
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dD {
		R = b
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dD + 1
	R = b
	goto I
cH:
	jp = m.Env.PyUnicode_Equal(m, j, aM)
	a = m.M
	aN = base.B2i32(jp != 0)
	goto w
v:
	C = m.Env.PyObject_RichCompare(m, j, aM, int32(2))
	a = m.M
	if C == 0 {
		fj = b1
		fk = j
		goto ak
	}
	jk = m.G31
	if C == jk {
		goto aC
	}
	jl = m.G30
	if C == jl {
		goto aC
	}
	jm = m.G5
	if C != jm {
		goto cI
	}
aC:
	jn = m.G31
	b3 = base.B2i32(C == jn)
cJ:
	dx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dx {
		goto aD
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dy
	if dy != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aD:
	dz = 0
	if b3 < dz {
		Z = dz
		aa = b1
		ab = j
		goto c
	}
	aN = b3
	goto w
cE:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jh = m.G35
	if b2 == jh {
		goto v
	}
	ji = m.G36
	if b2 != ji {
		goto cK
	}
	if j != aM {
		goto v
	}
	aN = 1
	goto w
cK:
	jj = m.G17
	if b2 != jj {
		goto v
	}
	if j != aM {
		goto cH
	}
	aN = 1
	goto w
cI:
	jo = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	b3 = jo
	goto cJ
cG:
	jr = m.G36
	if b4 != jr {
		goto cL
	}
	js = m.G36
	jt = *(*int32)(unsafe.Add(a, uint32(js)+44))
	ju = m.T0[jt].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bm = ju
aE:
	if bm != 0 {
		R = bm
		goto I
	}
	gc = 70
	gd = 0
	ge = b
	goto U
cL:
	jv = m.G35
	if b4 == jv {
		jw = m.G35
		jx = *(*int32)(unsafe.Add(a, uint32(jw)+44))
		jy = m.T0[jx].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		bm = jy
		goto aE
	}
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[24])))
	jB = m.Env.PyObject_Format(m, b, jA)
	a = m.M
	bm = jB
	goto aE
aF:
	eu = m.G1
	Fn1863(m, eu+83370, 74, eu+2330)
	a = m.M
	g3 = c
	g4 = d
	goto bP
cg:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto cM
	}
	jE = m.G11
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, dI, jF)
	a = m.M
	if jG == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	dJ = Fn1864(m, b5)
	a = m.M
	if dJ == 0 {
		goto aF
	}
	J = dJ
	goto an
ch:
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[24])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	jK = m.G17
	if jJ == jK {
		k = bn
		goto aG
	}
	dL = Fn1905(m, bn, jI)
	a = m.M
	if dL != 0 {
		k = dL
		goto aG
	}
	az = 0
	aA = dK
	aB = J
	goto C
aG:
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dM {
		goto aH
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dN
	if dN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	jL = m.G1
	dO = 74
	bo = m.Env.PyObject_Repr(m, b)
	a = m.M
	if bo == 0 {
		a8 = k
		a9 = dO
		goto Q
	}
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[24])))
	jN = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	jO = m.G17
	if jN == jO {
		t = bo
		goto cN
	}
	dP = Fn1905(m, bo, jM)
	a = m.M
	if dP == 0 {
		a8 = k
		a9 = dO
		goto Q
	}
	t = dP
cN:
	b6 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = jQ
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = k
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = t
	jR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b7 = 25
	dR = jR + jS + b7
	dS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dT = 31
	dU = 2
	dV = 7
	dW = dS<<(uint(b7)%32)>>(uint(dT)%32) + int32(uint32(dS)>>(uint(dU)%32))&dV | (dQ<<(uint(b7)%32)>>(uint(dT)%32) + int32(uint32(dQ)>>(uint(dU)%32))&dV)
	dX = 4
	if dW < dX {
		goto cO
	}
	b8 = dX
cP:
	jT = *(*int32)(unsafe.Add(a, uint32(b6+266128+b8<<2)))
	s = m.Env.PyUnicode_New(m, dR, jT)
	a = m.M
	if s == 0 {
		az = k
		aA = 74
		aB = t
		goto C
	}
	bp = b8 >> 1
	dY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if dY&32 == 0 {
		goto cQ
	}
	if dY&64 != 0 {
		goto cR
	}
	dZ = 28
cS:
	d0 = s + dZ
cT:
	d1 = int32(base.Ui32(int32(2147483647)) >> (uint(bp) % 32))
	if d1 < dR {
		goto aI
	}
	d2 = 0
	b9 = d2
	as = d2
cU:
	aP = *(*int32)(unsafe.Add(a, uint32(c+112+b9)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ == 0 {
		d7 = as
		goto cV
	}
	if d1-aQ < as {
		goto aI
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if ca&32 == 0 {
		goto cW
	}
	if ca&64 != 0 {
		goto cX
	}
	d3 = 28
cY:
	d4 = aP + d3
cZ:
	if int32(uint32(ca)>>2)&7 != int32(1)<<(uint(bp)%32) {
		goto c0
	}
	d5 = aQ << (uint(bp) % 32)
	if d5 == 0 {
		goto aJ
	}
	base.MemoryCopy(m, int32(int64(d0)+int64(as<<(uint(bp)%32))), d4, d5)
aJ:
	d7 = aQ + as
cV:
	d8 = b9 + 4
	if d8 != 16 {
		b9 = d8
		as = d7
		goto cU
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d9 {
		goto aK
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ea
	if ea != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	eb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eb {
		goto aL
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ec
	if ec != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s
	jX = m.G4
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	u = Fn1883(m, jY, c+108)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ed {
		goto aM
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ee
	if ee != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	ef = 74
	if u == 0 {
		ao = c
		ap = ef
		aq = d
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+84))
	if eh&1073741824 == 0 {
		goto c1
	}
	m.Env.PyErr_SetObject(m, eg, u)
	a = m.M
f:
	er = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < er {
		ao = c
		ap = ef
		aq = d
		goto d
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = es
	et = 74
	if es != 0 {
		ao = c
		ap = et
		aq = d
		goto d
	}
	gY = u
	gZ = c
	g0 = et
	g1 = d
	goto bO
cO:
	b8 = dW
	goto cP
cQ:
	jU = *(*int32)(unsafe.Add(a, uint32(s)+28))
	d0 = jU
	goto cT
cR:
	dZ = 20
	goto cS
c1:
	if -1 < eh {
		goto aN
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if j2&64 == 0 {
		goto aN
	}
	el = 0
	aR = m.Env.PyTuple_New(m, el)
	a = m.M
	if aR == el {
		goto f
	}
	at = m.Env.PyObject_Call(m, u, aR, int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < em {
		goto aO
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = en
	if en != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aO:
	if at == 0 {
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+87)))
	if j3&64 != 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eo
	j4 = m.G1
	j5 = m.G10
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, j4+91044, c)
	a = m.M
c3:
	ep = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ep {
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eq
	if eq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto f
aP:
	ei = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ei {
		al = k
		am = 74
		an = t
		goto h
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ej
	ek = 74
	if ej != 0 {
		al = k
		am = ek
		an = t
		goto h
	}
	gQ = k
	gR = ek
	gS = t
	gT = s
	goto bN
aI:
	jZ = m.G1
	j0 = m.G44
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	m.Env.PyErr_SetString(m, j1, jZ+52967)
	a = m.M
	goto aP
cW:
	jV = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	d4 = jV
	goto cZ
cX:
	d3 = 20
	goto cY
c0:
	d6 = 0
	jW = m.Env.PyUnicode_CopyCharacters(m, s, as, aP, d6, aQ)
	a = m.M
	if jW < d6 {
		goto aP
	}
	goto aJ
c2:
	m.Env.PyErr_SetObject(m, u, at)
	a = m.M
	goto c3
aN:
	j8 = m.G1
	j9 = m.G10
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	m.Env.PyErr_SetString(m, ka, j8+41043)
	a = m.M
	goto f
cf:
	ew = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ew {
		goto aQ
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ex
	if ex != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	ey = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = kd
	S = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[34])))
	if S != 0 {
		goto c4
	}
	eH = au
	eI = d
c5:
	n = eH
	o = ev
	p = eI
	q = 0
	r = b
	goto b
c6:
	eJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eJ {
		goto aR
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eK
	if eK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aR:
	cb = 0
	eL = 71
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[35])))
	K = Fn1859(m, kh)
	a = m.M
	if K == cb {
		a2 = eL
		a3 = cb
		goto i
	}
	ki = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[36])))
	kj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eN == 0 {
		goto c7
	}
	kk = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, K, eM)
	a = m.M
	aS = kk
c8:
	if aS == 0 {
		bt = eL
		bu = K
		bv = cb
		goto q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eO {
		goto aS
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eP
	if eP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eQ {
		f = c
		g = d
		h = aS
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	if eR != 0 {
		f = c
		g = d
		h = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	g = d
	h = aS
	goto a
c4:
	ez = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ez {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ez + 1
c9:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[37])))
	bq = m.Env.PyObject_VectorcallMethod(m, kf, c+112, int32(-2147483646), S)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto aT
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	eC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eC {
		goto aU
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eD
	if eD != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aU:
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eE {
		goto aV
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eF
	if eF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	if bq != 0 {
		goto c6
	}
	eG = 0
	eH = eG
	eI = eG
	goto c5
c7:
	kl = m.Env.PyObject_GetAttr(m, K, eM)
	a = m.M
	aS = kl
	goto c8
ce:
	eU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eU {
		goto aW
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eV
	if eV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	eW = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ko
	U = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[34])))
	if U != 0 {
		goto da
	}
	e5 = d
	e6 = av
db:
	n = e5
	o = eT
	p = 0
	q = e6
	r = b
	goto b
dc:
	e7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < e7 {
		goto aX
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = e8
	if e8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aX:
	e9 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[20])))
	cc = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[35])))
	ks = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, kr, cc, ks)
	a = m.M
	if aT == 0 {
		goto dd
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fa {
		D = aT
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fa + 1
	D = aT
aY:
	kw = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[38])))
	kx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if fe == 0 {
		goto de
	}
	ky = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, D, fd)
	a = m.M
	aU = ky
df:
	if aU != 0 {
		goto dg
	}
	bt = 66
	bu = D
	bv = 0
	goto q
da:
	eX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eX {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eX + 1
dh:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[37])))
	br = m.Env.PyObject_VectorcallMethod(m, kq, c+112, int32(-2147483646), U)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto aZ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ
	if eZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aZ:
	e0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e0 {
		goto a0
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e1
	if e1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a0:
	e2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e2 {
		goto a1
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e3
	if e3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	if br != 0 {
		goto dc
	}
	e4 = 0
	e5 = e4
	e6 = e4
	goto db
a2:
	a2 = 66
	a3 = 0
	goto i
dd:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto di
	}
	kt = m.G11
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, fb, ku)
	a = m.M
	if kv == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	fc = Fn1864(m, cc)
	a = m.M
	if fc == 0 {
		goto a2
	}
	D = fc
	goto aY
de:
	kz = m.Env.PyObject_GetAttr(m, D, fd)
	a = m.M
	aU = kz
	goto df
dg:
	ff = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ff {
		goto a3
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fg
	if fg != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a3:
	fh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fh {
		f = c
		g = d
		h = aU
		goto a
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fi
	if fi != 0 {
		f = c
		g = d
		h = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	g = d
	h = aU
	goto a
bZ:
	fn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fn {
		goto a4
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fo
	if fo != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	fp = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = kC
	W = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[34])))
	if W != 0 {
		goto dj
	}
	fy = aw
	fz = d
dk:
	n = 0
	o = fm
	p = fy
	q = fz
	r = b
	goto b
dl:
	fA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fA {
		goto a5
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fB
	if fB != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a5:
	fC = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[20])))
	cd = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[26])))
	kG = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kF, cd, kG)
	a = m.M
	if aV == 0 {
		goto dm
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fD {
		E = aV
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fD + 1
	E = aV
a6:
	kK = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[27])))
	kL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if fH == 0 {
		goto dn
	}
	kM = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, E, fG)
	a = m.M
	l = kM
do:
	ce = 0
	cf = 60
	if l == ce {
		bt = cf
		bu = E
		bv = ce
		goto q
	}
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto a7
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fJ
	if fJ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a7:
	kO = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[30])))
	kP = m.G5
	if aW != kP {
		goto dp
	}
	kQ = m.G5
	if l != kQ {
		goto x
	}
	aX = 1
y:
	fN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fN {
		goto a8
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fO
	if fO != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a8:
	k0 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[20])))
	if aX == 0 {
		goto dq
	}
	k1 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[35])))
	k2 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, fP, ci, k2)
	a = m.M
	if aY == 0 {
		goto dr
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fQ {
		G = aY
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fQ + 1
	G = aY
a9:
	k6 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[39])))
	k7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if fU == 0 {
		goto ds
	}
	k8 = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, G, fT)
	a = m.M
	aZ = k8
dt:
	if aZ != 0 {
		goto du
	}
	f9 = G
	ga = 61
	gb = 0
	goto ab
dj:
	fq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fq {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fq + 1
dv:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[37])))
	bs = m.Env.PyObject_VectorcallMethod(m, kE, c+112, int32(-2147483646), W)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fr {
		goto ba
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fs
	if fs != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ba:
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		goto bb
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fu
	if fu != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bb:
	fv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fv {
		goto bc
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fw
	if fw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bc:
	if bs != 0 {
		goto dl
	}
	fx = 0
	fy = fx
	fz = fx
	goto dk
dm:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto dw
	}
	kH = m.G11
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, fE, kI)
	a = m.M
	if kJ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	fF = Fn1864(m, cd)
	a = m.M
	if fF == 0 {
		goto aa
	}
	E = fF
	goto a6
dn:
	kN = m.Env.PyObject_GetAttr(m, E, fG)
	a = m.M
	l = kN
	goto do
dx:
	kZ = m.Env.PyUnicode_Equal(m, l, aW)
	a = m.M
	aX = base.B2i32(kZ != 0)
	goto y
x:
	F = m.Env.PyObject_RichCompare(m, l, aW, int32(2))
	a = m.M
	if F != 0 {
		goto dy
	}
	f9 = l
	ga = cf
	gb = 0
	goto ab
dp:
	cg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kR = m.G35
	if cg == kR {
		goto x
	}
	kS = m.G36
	if cg != kS {
		goto dz
	}
	if l != aW {
		goto x
	}
	aX = 1
	goto y
dz:
	kT = m.G17
	if cg != kT {
		goto x
	}
	if l != aW {
		goto dx
	}
	aX = 1
	goto y
dy:
	kU = m.G31
	if F == kU {
		goto bd
	}
	kV = m.G30
	if F == kV {
		goto bd
	}
	kW = m.G5
	if F != kW {
		goto dA
	}
bd:
	kX = m.G31
	ch = base.B2i32(F == kX)
dB:
	fK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fK {
		goto be
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fL
	if fL != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
be:
	fM = 0
	if fM <= ch {
		aX = ch
		goto y
	}
	cl = l
	cm = cf
	cn = fM
	co = b
	goto D
dA:
	kY = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	ch = kY
	goto dB
dq:
	la = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[40])))
	lb = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, fP, cj, lb)
	a = m.M
	if a0 == 0 {
		goto dC
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fZ {
		H = a0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fZ + 1
	H = a0
bf:
	lf = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[39])))
	lg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if f3 == 0 {
		goto dD
	}
	lh = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, H, f2)
	a = m.M
	a1 = lh
dE:
	if a1 != 0 {
		goto dF
	}
	bt = 62
	bu = H
	bv = ce
	goto q
dr:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto dG
	}
	k3 = m.G11
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, fR, k4)
	a = m.M
	if k5 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	fS = Fn1864(m, ci)
	a = m.M
	if fS == 0 {
		goto ac
	}
	G = fS
	goto a9
ds:
	k9 = m.Env.PyObject_GetAttr(m, G, fT)
	a = m.M
	aZ = k9
	goto dt
du:
	fV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fV {
		goto bg
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fW
	if fW != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bg:
	fX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fX {
		f = c
		g = d
		h = aZ
		goto a
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fY
	if fY != 0 {
		f = c
		g = d
		h = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	g = d
	h = aZ
	goto a
dC:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto dH
	}
	lc = m.G11
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_GivenExceptionMatches(m, f0, ld)
	a = m.M
	if le == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	f1 = Fn1864(m, cj)
	a = m.M
	if f1 == 0 {
		goto ad
	}
	H = f1
	goto bf
dD:
	li = m.Env.PyObject_GetAttr(m, H, f2)
	a = m.M
	a1 = li
	goto dE
dF:
	f4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f4 {
		goto bh
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f5
	if f5 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bh:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f6 {
		f = c
		g = d
		h = a1
		goto a
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f7
	if f7 != 0 {
		f = c
		g = d
		h = a1
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	g = d
	h = a1
	goto a
bM:
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto bi
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	gi = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ll
	Y = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[34])))
	if Y == 0 {
		cl = ax
		cm = ck
		cn = d
		co = e
		goto D
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gj {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gj + 1
dI:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[37])))
	bw = m.Env.PyObject_VectorcallMethod(m, ln, c+112, int32(-2147483646), Y)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gk {
		goto bj
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gl
	if gl != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bj:
	gm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gm {
		goto bk
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gn
	if gn != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bk:
	gp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gp {
		goto bl
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gq
	if gq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bl:
	if bw != 0 {
		goto bQ
	}
	gr = 0
	cl = gr
	cm = ck
	cn = gr
	co = e
	goto D
bm:
	gF = 57
	gG = 0
	gH = e
	goto R
bR:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto dJ
	}
	lq = m.G11
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, gw, lr)
	a = m.M
	if ls == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	gx = Fn1864(m, cp)
	a = m.M
	if gx == 0 {
		goto bm
	}
	I = gx
	goto T
bS:
	lw = m.Env.PyObject_GetAttr(m, I, gy)
	a = m.M
	a5 = lw
	goto bT
bU:
	gB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gB {
		goto bn
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gC
	if gC != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bn:
	gD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gD {
		f = c
		g = d
		h = a5
		goto a
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gE
	if gE != 0 {
		f = c
		g = d
		h = a5
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = c
	g = d
	h = a5
	goto a
}
func Fn2695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, gb, b, s, R, ap, aQ, aR, bL, aS, bM, aT, bN, aU, bO, aV int32
	var bP, aW, bQ, aX, bR, aY, bS, aZ, bT, a0, bU, a1, bV, gc, gd, bW int32
	var ge, bX, gf, bY, aq, bZ, gg, b0, gh, b1, ar, b2, a2, a3, b3, gi int32
	var b4, b5, a4, S, T, gj, gk, gl, gm, b6, a5, as, b7, b8, at, b9 int32
	var a6, a7, a8, ca, a9, cb, ba, cc, bb, cd, bc, ce, bd, cf, be, cg int32
	var bf, ch, bg, ci, gn, cj, gp, ck, bh, gq, cl, gr, cm, Y, Z, gs int32
	var cn, co, cp, gt, D, cq, cr, c, U, u, gu, gv, gw, aa, gx, cs int32
	var ct, gy, gz, gA, cu, cv, cw, au, bi, gB, gC, gD, cx, cy, gE, gF int32
	var n, cz, cA, bj, cB, cC, gG, gH, cD, ab, cE, bk, cF, cG, cH, bl int32
	var cI, cJ, cK, gI, cL, gJ, cM, gK, gL, gM, gN, cN, cO, gO, cP, gP int32
	var cQ, gQ, gR, cR, cS, gS, cT, gT, cU, gU, gV, cV, cW, gW, cX, gX int32
	var cY, gY, gZ, g0, g1, cZ, c0, g2, c1, g3, c2, g4, g5, g6, g7, c3 int32
	var c4, g8, c5, g9, c6, ha, hb, hc, hd, c7, c8, c9, E, he, da, hf int32
	var db, hg, hh, dc, dd, de, df, bm, hi, hj, v, hk, dg, hl, dh, hm int32
	var hn, p, bn, di, dj, ho, hp, av, aw, dk, dl, dm, dn, bo, do, dp int32
	var ac, dq, F, dr, ds, bp, hq, dt, hr, du, hs, ht, dv, bq, dw, dx int32
	var G, hu, dy, hv, dz, hw, hx, dA, dB, dC, dD, dE, hy, dF, hz, dG int32
	var hA, hB, hC, hD, dH, dI, hE, hF, w, hG, dJ, hH, dK, hI, hJ, H int32
	var dL, dM, br, dN, dO, dP, hK, dQ, hL, dR, hM, hN, I, dS, ax, hO int32
	var hP, dT, dU, hQ, hR, x, hS, dV, hT, dW, hU, hV, J, dX, dY, bs int32
	var dZ, d0, d1, hW, d2, hX, d3, hY, hZ, y, d4, h0, h1, d5, d6, h2 int32
	var h3, z, h4, d7, h5, d8, h6, h7, K, d9, ea, bt, eb, ec, ed, ee int32
	var h8, ef, h9, eg, ia, ib, L, eh, bu, ic, id, ei, ej, bv, ie, ek int32
	var ig, el, ih, ii, N, ij, bw, f, em, ik, il, im, in, io, ip, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, ay, iC, iD, iE, ad int32
	var en, eo, ep, eq, er, es, ae, iF, iG, iH, iI, et, iJ, eu, iK, iL int32
	var t, iM, ev, iN, ew, iO, iP, A, ex, ey, ez, iQ, eA, iR, eB, iS int32
	var iT, eC, eD, eE, eF, iU, eG, iV, eH, iW, iX, O, iY, eI, iZ, eJ int32
	var i0, i1, P, eK, bx, i2, i3, i4, eL, eM, eN, eO, eP, i5, eQ, i6 int32
	var eR, i7, i8, o, by, eS, eT, i9, ja, q, eU, bz, eV, eW, eX, bA int32
	var jb, jc, jd, je, bB, eY, eZ, e0, e1, bC, jf, jg, e2, bD, bE, B int32
	var jh, ji, C, e3, jj, e4, jk, e5, jl, jm, r, e6, e7, jn, e8, jo int32
	var e9, jp, jq, az, jr, js, aA, bF, fa, fb, fc, fd, af, fe, ff, fg int32
	var jt, ju, jv, jw, bG, fh, fi, fj, fk, aB, fl, fm, V, jx, fn, jy int32
	var fo, jz, jA, j, bH, fp, fq, jB, jC, W, fr, fs, jD, jE, ag, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, ah, ai, aj, fE, fF, fG int32
	var jF, jG, aC, fH, fI, fJ, fK, jH, jI, jJ, jK, bI, fL, jL, jM, jN int32
	var aD, d, e, g, h, i, fM, aE, aF, aG, aH, fN, fO, Q, aI, aJ int32
	var fP, fQ, k, l, aK, fR, fS, fT, fU, aL, fV, fW, fX, ak, X, fY int32
	var fZ, bJ, aM, f0, f1, f2, f3, f4, al, aN, jO, jP, jQ, aO, bK, aP int32
	var f5, f6, f7, f8, f9, ga, am int32
	var an, jR, jS, jT, jU, jV, jW int64
	_, _, _ = gx, gA, jQ
	ao = 0
	gb = m.G0
	b = gb - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == ao {
		am = ao
		goto g
	}
	R = m.G1
	jR = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jW
	if l3 == 0 {
		goto w
	}
	ap = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < ap {
		aO = ap
		goto l
	}
	if aQ == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	case 9:
		goto G
	case 10:
		goto H
	case 11:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 24710
	gx = base.B2i32(l2 < 9)
	if l2 < 9 {
		goto aC
	}
	cs = aa + 5792
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 9 {
		goto aE
	}
	ct = 11
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gy = m.G10
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, aa+98279, b)
	a = m.M
	aO = 0
l:
	bK = aO
aG:
	aP = *(*int32)(unsafe.Add(a, uint32(b+112+bK)))
	if aP == 0 {
		goto m
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f5 {
		goto m
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f6
	if f6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	f7 = bK + 4
	if f7 != 44 {
		bK = f7
		goto aG
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f8 {
		goto I
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f9
	if f9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	ga = m.G1
	Fn2586(m, ga+78822, 15, ga+1061)
	a = m.M
	am = ao
g:
	m.G0 = b + 192
	return am
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 24710
	jO = m.G10
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, aN+98279, b+32)
	a = m.M
	aO = ap
	goto l
aH:
	al = T + 2
	goto e
aI:
	al = T + 3
	goto e
n:
	if X == 0 {
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fY {
		goto o
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fZ
	if fZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	bJ = 0
aJ:
	aM = *(*int32)(unsafe.Add(a, uint32(b+112+bJ)))
	if aM == 0 {
		goto p
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f0 {
		goto p
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f1
	if f1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
p:
	f2 = bJ + 4
	if f2 != 44 {
		bJ = f2
		goto aJ
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f3 {
		am = ak
		goto g
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f4
	if f4 != 0 {
		am = ak
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	am = ak
	goto g
J:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aL == 0 {
		goto q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fV {
		goto q
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fW
	if fW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
q:
	fX = m.G1
	Fn2586(m, fX+78822, fT, fX+1061)
	a = m.M
	ak = 0
	X = fU
	goto n
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aK == 0 {
		goto r
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fR {
		goto r
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fS
	if fS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
r:
	fT = l
	fU = k
	goto J
h:
	if Q == 0 {
		goto s
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fP {
		goto s
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fQ
	if fQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	k = aJ
	l = aI
	goto b
K:
	fN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fN {
		Q = aE
		aI = aF
		aJ = aH
		goto h
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fO
	if fO != 0 {
		Q = aE
		aI = aF
		aJ = aH
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	Q = aE
	aI = aF
	aJ = aH
	goto h
c:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fM == 0 {
		Q = g
		aI = h
		aJ = i
		goto h
	}
	aE = g
	aF = h
	aG = fM
	aH = i
	goto K
a:
	g = d
	h = e
	i = 0
	goto c
aK:
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cu {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cu + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cv = b + 68
	cw = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[47])))
	bi = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[48])))
	if bi != gB {
		goto aM
	}
	cx = 24
aN:
	cy = *(*int32)(unsafe.Add(a, uint32(au+cx)))
	if cy == 0 {
		goto L
	}
	gE = m.T0[cy].(func(*base.Module, int32, int32, int32, int32) int32)(m, au, cv, -2147483646, 0)
	a = m.M
	n = gE
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cz {
		goto M
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cA
	if cA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bj
	cB = 18
	if n == bj {
		d = bj
		e = cB
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cC + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cD = 0
	ab = m.Env.PyObject_VectorcallMethod(m, gH, b+64, int32(-2147483646), cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	cE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cE {
		goto t
	}
	bk = cE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		cG = bk
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF
aQ:
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bl
	if ab == bl {
		g = cD
		h = cB
		i = bl
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto N
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cK
	gI = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[50])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gJ)+76))
	if cM == cK {
		goto aR
	}
	gK = m.G30
	gL = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, c, cL, gK)
	a = m.M
	cN = gL
aS:
	cO = 0
	if cO <= cN {
		goto aT
	}
	d = cO
	e = 19
	goto a
f:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	co = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = u
	if u != 0 {
		goto aK
	}
	gu = m.G1
	gv = m.G6
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	m.Env.PyErr_SetString(m, gw, gu+46286)
	a = m.M
	d = U
	e = 18
	goto a
w:
	a5 = 0
	switch l2 + -9 {
	case 0:
		a6 = a5
		a7 = a5
		goto O
	case 1:
		b8 = a5
		goto P
	case 2:
		goto aU
	default:
		goto aB
	}
x:
	gc = m.G1
	gd = Fn2696(m, l3, l1+l2<<2, b+64, s, b+112, l2, aQ, gc+81865, 1)
	a = m.M
	if gd < 0 {
		aO = ap
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bW != 0 {
		aq = bW
		goto aV
	}
	ge = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < bX {
		goto aW
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = bX + 1
aW:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bY
	aq = bY
aV:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bZ != 0 {
		ar = bZ
		goto aX
	}
	gg = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < b0 {
		goto aY
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = b0 + 1
aY:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	ar = b1
aX:
	if 8 < uint32(l2) {
		Y = aq
		Z = ar
		goto f
	}
	b2 = (1 - l2) & 3
	if b2 == 0 {
		a4 = l2
		goto aZ
	}
	a2 = b + 112 + l2<<2
	a3 = l2
	b3 = b2
a0:
	gi = *(*int32)(unsafe.Add(a, uint32(a2)))
	if gi == 0 {
		al = a3
		goto e
	}
	b4 = a3 + 1
	b5 = b3 + -1
	if b5 != 0 {
		a2 = a2 + 4
		a3 = b4
		b3 = b5
		goto a0
	}
	a4 = b4
aZ:
	if 5 < uint32(l2) {
		Y = aq
		Z = ar
		goto f
	}
	S = b + 112 + a4<<2
	T = a4
a1:
	gj = *(*int32)(unsafe.Add(a, uint32(S)))
	if gj == 0 {
		al = T
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if gk != 0 {
		goto a2
	}
	al = T + 1
	goto e
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bV {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bV + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	goto x
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bU {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bU + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	goto y
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bT + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
	goto z
B:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bS {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bS + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	goto A
C:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bR {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bR + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	goto B
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bQ + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	goto C
E:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bP {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bP + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	goto D
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	goto E
G:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bN {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bN + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	goto F
H:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bM + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS
	goto G
aA:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bL {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bL + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aR
	goto H
a2:
	gl = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if gl == 0 {
		goto aH
	}
	gm = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if gm == 0 {
		goto aI
	}
	b6 = T + 4
	if b6 != 9 {
		S = S + 16
		T = b6
		goto a1
	}
	Y = aq
	Z = ar
	goto f
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ca {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ca + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cb {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cb + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cc {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cc + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cd {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cd + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ce {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ce + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cf + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cg {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cg + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ch {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ch + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ci {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ci + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	if a6 != 0 {
		bh = a6
		goto bn
	}
	gn = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < cj {
		goto bo
	}
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(gp))) = cj + 1
bo:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	bh = ck
bn:
	if a7 != 0 {
		Y = bh
		Z = a7
		goto f
	}
	gq = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < cl {
		goto bp
	}
	gr = m.G5
	*(*int32)(unsafe.Add(a, uint32(gr))) = cl + 1
bp:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cm
	Y = bh
	Z = cm
	goto f
P:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b9 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b9 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	a6 = at
	a7 = b8
	goto O
aU:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b7 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b7 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = as
	b8 = as
	goto P
aC:
	cs = aa + 6863
	goto aD
aE:
	ct = 9
	goto aF
L:
	gF = m.Env.PyObject_VectorcallDict(m, au, cv, int32(-2147483646), int32(0))
	a = m.M
	n = gF
	goto aO
aM:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+85)))
	if gC&8 == 0 {
		goto L
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	cx = gD
	goto aN
aR:
	gM = m.G30
	gN = m.Env.PyObject_SetAttr(m, c, cL, gM)
	a = m.M
	cN = gN
	goto aS
aT:
	gO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[51])))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gP)+76))
	if cQ == 0 {
		goto bs
	}
	gQ = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, c, cP, cq)
	a = m.M
	cR = gQ
bt:
	cS = 0
	if cS <= cR {
		goto bu
	}
	d = cS
	e = 20
	goto a
bs:
	gR = m.Env.PyObject_SetAttr(m, c, cP, cq)
	a = m.M
	cR = gR
	goto bt
bu:
	gS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[52])))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(gT)+76))
	if cU == 0 {
		goto bv
	}
	gU = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, c, cT, cr)
	a = m.M
	cV = gU
bw:
	cW = 0
	if cW <= cV {
		goto bx
	}
	d = cW
	e = 21
	goto a
bv:
	gV = m.Env.PyObject_SetAttr(m, c, cT, cr)
	a = m.M
	cV = gV
	goto bw
bx:
	gW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[53])))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gX)+76))
	if cY == 0 {
		goto by
	}
	gY = m.G5
	gZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, c, cX, gY)
	a = m.M
	cZ = gZ
bz:
	c0 = 0
	if c0 <= cZ {
		goto bA
	}
	d = c0
	e = 22
	goto a
by:
	g0 = m.G5
	g1 = m.Env.PyObject_SetAttr(m, c, cX, g0)
	a = m.M
	cZ = g1
	goto bz
bA:
	g2 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[54])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(g3)+76))
	if c2 == 0 {
		goto bB
	}
	g4 = m.G5
	g5 = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, c, c1, g4)
	a = m.M
	c3 = g5
bC:
	c4 = 0
	if c4 <= c3 {
		goto bD
	}
	d = c4
	e = 23
	goto a
bB:
	g6 = m.G5
	g7 = m.Env.PyObject_SetAttr(m, c, c1, g6)
	a = m.M
	c3 = g7
	goto bC
bD:
	g8 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[55])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if c6 == 0 {
		goto bE
	}
	ha = m.G5
	hb = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, c, c5, ha)
	a = m.M
	c7 = hb
bF:
	c8 = 0
	if c8 <= c7 {
		goto bG
	}
	d = c8
	e = 24
	goto a
bE:
	hc = m.G5
	hd = m.Env.PyObject_SetAttr(m, c, c5, hc)
	a = m.M
	c7 = hd
	goto bF
bG:
	c9 = 0
	E = m.Env.PySet_New(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = E
	if E == 0 {
		k = c9
		l = 25
		goto b
	}
	he = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[56])))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(hf)+76))
	if db == 0 {
		goto bH
	}
	hg = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, c, da, E)
	a = m.M
	dc = hg
bI:
	dd = 0
	if dd <= dc {
		goto bJ
	}
	d = dd
	e = 25
	goto a
bH:
	hh = m.Env.PyObject_SetAttr(m, c, da, E)
	a = m.M
	dc = hh
	goto bI
bJ:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto Q
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = df
	if df != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bm
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[57])))
	v = Fn2577(m, hj)
	a = m.M
	if v == 0 {
		fT = 26
		fU = bm
		goto J
	}
	hk = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[58])))
	hl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dh == 0 {
		goto bK
	}
	hm = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, v, dg)
	a = m.M
	p = hm
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p
	bn = 26
	if p == 0 {
		d = v
		e = bn
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto R
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	ho = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hp = m.G43
	if ho == hp {
		goto bM
	}
	bo = 0
	do = b + 68
	dp = -2147483648
	ac = p
bN:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	F = Fn2590(m, ac, do, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = F
	Fn2564(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dr {
		goto S
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ds
	if ds != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	if F == bp {
		d = bp
		e = bn
		goto a
	}
	hq = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[59])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if du == 0 {
		goto bO
	}
	hs = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, c, dt, F)
	a = m.M
	dv = hs
bP:
	bq = 0
	if dv < bq {
		g = bq
		h = bn
		i = bq
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		goto T
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
	if G != 0 {
		goto bQ
	}
	k = 0
	l = 27
	goto b
bK:
	hn = m.Env.PyObject_GetAttr(m, v, dg)
	a = m.M
	p = hn
	goto bL
bM:
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dk + 1
bR:
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aw
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		goto U
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dn
	if dn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	bo = av
	do = b + 64
	dp = 1
	ac = aw
	goto bN
bO:
	ht = m.Env.PyObject_SetAttr(m, c, dt, F)
	a = m.M
	dv = ht
	goto bP
bQ:
	hu = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[60])))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hv)+76))
	if dz == 0 {
		goto bT
	}
	hw = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, c, dy, G)
	a = m.M
	dA = hw
bU:
	dB = 0
	if dB <= dA {
		goto bV
	}
	d = dB
	e = 27
	goto a
bT:
	hx = m.Env.PyObject_SetAttr(m, c, dy, G)
	a = m.M
	dA = hx
	goto bU
bV:
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dC {
		goto V
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dD
	if dD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
V:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dE
	hy = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[61])))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hz)+76))
	if dG == dE {
		goto bW
	}
	hA = m.G30
	hB = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, c, dF, hA)
	a = m.M
	dH = hB
bX:
	dI = 0
	if dI <= dH {
		goto bY
	}
	d = dI
	e = 28
	goto a
bW:
	hC = m.G30
	hD = m.Env.PyObject_SetAttr(m, c, dF, hC)
	a = m.M
	dH = hD
	goto bX
bY:
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[62])))
	w = Fn2577(m, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = w
	if w == 0 {
		k = 0
		l = 30
		goto b
	}
	hG = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[63])))
	hH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hH)+72))
	if dK == 0 {
		goto bZ
	}
	hI = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, w, dJ)
	a = m.M
	H = hI
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = H
	if H != 0 {
		goto b1
	}
	d = 0
	e = 30
	goto a
bZ:
	hJ = m.Env.PyObject_GetAttr(m, w, dJ)
	a = m.M
	H = hJ
	goto b0
b1:
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = br
	dN = Fn2697(m, cp, H)
	a = m.M
	if !(br <= dN) {
		k = br
		l = 30
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dO {
		goto X
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dP
	if dP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
X:
	if dN == 0 {
		goto u
	}
	hK = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[60])))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if dR == 0 {
		goto b2
	}
	hM = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	I = hM
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = I
	dS = 31
	if I == 0 {
		aD = dS
		goto i
	}
	ax = 0
	hO = m.G5
	hP = Fn2698(m, I, ax, hO)
	a = m.M
	if hP < ax {
		g = ax
		h = dS
		i = ax
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dT {
		goto u
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dU
	if dU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[62])))
	x = Fn2577(m, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = x
	if x != 0 {
		goto b4
	}
	d = 0
	e = 32
	goto a
i:
	d = 0
	e = aD
	goto a
b2:
	hN = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	I = hN
	goto b3
b4:
	hS = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[63])))
	hT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dW == 0 {
		goto b5
	}
	hU = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, x, dV)
	a = m.M
	J = hU
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = J
	if J != 0 {
		goto b7
	}
	k = 0
	l = 32
	goto b
b5:
	hV = m.Env.PyObject_GetAttr(m, x, dV)
	a = m.M
	J = hV
	goto b6
b7:
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dX {
		goto Y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dY
	if dY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bs
	dZ = Fn2697(m, co, J)
	a = m.M
	if !(bs <= dZ) {
		d = bs
		e = 32
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d0 {
		goto Z
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d1
	if d1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	if dZ == 0 {
		goto j
	}
	hW = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[60])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if d3 == 0 {
		goto b8
	}
	hY = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, c, d2)
	a = m.M
	y = hY
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = y
	if y != 0 {
		goto ca
	}
	k = 0
	l = 33
	goto b
j:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[62])))
	z = Fn2577(m, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = z
	if z != 0 {
		goto cb
	}
	k = 0
	l = 34
	goto b
b8:
	hZ = m.Env.PyObject_GetAttr(m, c, d2)
	a = m.M
	y = hZ
	goto b9
ca:
	d4 = 0
	h0 = m.G5
	h1 = Fn2698(m, y, 1, h0)
	a = m.M
	if !(d4 <= h1) {
		aE = 0
		aF = 33
		aG = y
		aH = d4
		goto K
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto j
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto j
cb:
	h4 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[63])))
	h5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if d8 == 0 {
		goto cc
	}
	h6 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, z, d7)
	a = m.M
	K = h6
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = K
	if K != 0 {
		goto ce
	}
	d = 0
	e = 34
	goto a
cc:
	h7 = m.Env.PyObject_GetAttr(m, z, d7)
	a = m.M
	K = h7
	goto cd
ce:
	d9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d9 {
		goto aa
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ea
	if ea != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bt
	eb = Fn2697(m, cn, K)
	a = m.M
	if !(bt <= eb) {
		k = bt
		l = 34
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ec {
		goto ab
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ed
	if ed != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ee
	if eb == ee {
		goto cf
	}
	h8 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[60])))
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if eg == 0 {
		goto cg
	}
	ia = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, c, ef)
	a = m.M
	L = ia
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = L
	eh = 35
	if L == 0 {
		aD = eh
		goto i
	}
	bu = 0
	ic = m.G5
	id = Fn2698(m, L, 2, ic)
	a = m.M
	if id < bu {
		g = bu
		h = eh
		i = bu
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto ac
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	if ej != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
cf:
	bv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2699(m, bv, b+176, b+172, b+168)
	a = m.M
	ie = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[64])))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if el == 0 {
		goto ci
	}
	ih = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	N = ih
cj:
	if N != 0 {
		goto ck
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ah = 39
	ai = ij
	aj = 0
k:
	Fn2564(m, aj)
	a = m.M
	Fn2564(m, ai)
	a = m.M
	Fn2564(m, N)
	a = m.M
	fE = m.G1
	Fn2586(m, fE+78822, ah, fE+1061)
	a = m.M
	Fn2702(m, bv, b+184, b+188, b+180)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fF {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fF + 1
cl:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fG
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, jG, b+64, int32(-2147483647), fG)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fH {
		goto ad
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fI
	if fI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if aC != 0 {
		goto cm
	}
	fL = 42
cn:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2703(m, bv, jL, jM, jN)
	a = m.M
	d = 0
	e = fL
	goto a
cg:
	ib = m.Env.PyObject_GetAttr(m, c, ef)
	a = m.M
	L = ib
	goto ch
ci:
	ii = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	N = ii
	goto cj
ck:
	bw = 39
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		em = 0
		ah = bw
		ai = em
		aj = em
		goto k
	}
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[66])))
	im = m.Env.PyDict_SetItem(m, f, il, D)
	a = m.M
	if im < 0 {
		goto d
	}
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[67])))
	ip = m.Env.PyDict_SetItem(m, f, io, gt)
	a = m.M
	if ip < 0 {
		goto d
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[68])))
	is = m.Env.PyDict_SetItem(m, f, ir, cp)
	a = m.M
	if is < 0 {
		goto d
	}
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[69])))
	iv = m.Env.PyDict_SetItem(m, f, iu, co)
	a = m.M
	if iv < 0 {
		goto d
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[70])))
	iy = m.Env.PyDict_SetItem(m, f, ix, cn)
	a = m.M
	if iy < 0 {
		goto d
	}
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[71])))
	iB = m.Env.PyDict_SetItem(m, f, iA, gs)
	a = m.M
	if iB < 0 {
		goto d
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	iC = Fn2700(m, f, s)
	a = m.M
	if ay <= iC {
		goto co
	}
	ah = 40
	ai = ay
	aj = f
	goto k
d:
	ah = bw
	ai = f
	aj = 0
	goto k
co:
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[72])))
	ad = Fn2615(m, N, iE, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	if ad == 0 {
		ah = bw
		ai = ay
		aj = f
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < en {
		goto ae
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eo
	if eo != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ep {
		goto af
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eq
	if eq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < er {
		goto ag
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = es
	if es != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ae
	iF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn2564(m, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ae
	iG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2564(m, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	iH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2564(m, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ae
	iI = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[53])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eu == ae {
		goto cp
	}
	iK = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, c, et)
	a = m.M
	t = iK
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	if t != 0 {
		goto cr
	}
	d = 0
	e = 45
	goto a
cp:
	iL = m.Env.PyObject_GetAttr(m, c, et)
	a = m.M
	t = iL
	goto cq
cr:
	iM = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[73])))
	iN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if ew == 0 {
		goto cs
	}
	iO = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, t, ev)
	a = m.M
	A = iO
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = A
	if A != 0 {
		goto cu
	}
	k = 0
	l = 45
	goto b
cs:
	iP = m.Env.PyObject_GetAttr(m, t, ev)
	a = m.M
	A = iP
	goto ct
cu:
	ex = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ex {
		goto ah
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ey
	if ey != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ez
	iQ = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[54])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(iR)+76))
	if eB == ez {
		goto cv
	}
	iS = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, A)
	a = m.M
	eC = iS
cw:
	eD = 0
	if eD <= eC {
		goto cx
	}
	d = eD
	e = 45
	goto a
cv:
	iT = m.Env.PyObject_SetAttr(m, c, eA, A)
	a = m.M
	eC = iT
	goto cw
cx:
	eE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eE {
		goto ai
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eF
	if eF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	iU = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[53])))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eH == 0 {
		goto cy
	}
	iW = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, c, eG)
	a = m.M
	O = iW
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = O
	if O != 0 {
		goto cA
	}
	k = 0
	l = 46
	goto b
cy:
	iX = m.Env.PyObject_GetAttr(m, c, eG)
	a = m.M
	O = iX
	goto cz
cA:
	iY = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[74])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eJ == 0 {
		goto cB
	}
	i0 = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, c, eI)
	a = m.M
	P = i0
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	eK = 46
	if P == 0 {
		aD = eK
		goto i
	}
	bx = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[62])))
	i4 = m.Env.PyObject_SetItem(m, P, i3, O)
	a = m.M
	if i4 < bx {
		g = bx
		h = eK
		i = bx
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eL {
		goto aj
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eM
	if eM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eN {
		goto ak
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eO
	if eO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eP
	i5 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[52])))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if eR == eP {
		goto cD
	}
	i7 = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, c, eQ)
	a = m.M
	o = i7
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	by = 48
	if o == 0 {
		aD = by
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eS {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eS + 1
cF:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	q = m.Env.PyObject_VectorcallMethod(m, ja, b+64, int32(-2147483647), eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q
	eU = *(*int32)(unsafe.Add(a, uint32(o)))
	if eU < 1073741824 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
v:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	if q == bA {
		d = bA
		e = by
		goto a
	}
	jb = m.G31
	if q == jb {
		goto al
	}
	jc = m.G30
	if q == jc {
		goto al
	}
	jd = m.G5
	if q != jd {
		goto cH
	}
al:
	je = m.G31
	eZ = base.B2i32(q == je)
cI:
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e0 {
		goto am
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e1
	if e1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bC
	if eZ == bC {
		V = bC
		goto an
	}
	jf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+87)))
	if jg&24 == 0 {
		goto cJ
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if e2 <= 1073741823 {
		goto cK
	}
	B = D
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[76])))
	C = Fn2577(m, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = C
	e3 = 53
	if C != 0 {
		goto cL
	}
	g = 0
	h = e3
	i = B
	goto c
cB:
	i1 = m.Env.PyObject_GetAttr(m, c, eI)
	a = m.M
	P = i1
	goto cC
cD:
	i8 = m.Env.PyObject_GetAttr(m, c, eQ)
	a = m.M
	o = i8
	goto cE
cG:
	bz = eU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz == 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eW = bz
cN:
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eX
	if eX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto v
cM:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eV {
		goto v
	}
	eW = eV
	goto cN
cH:
	bB = 0
	eY = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if eY < bB {
		g = bB
		h = by
		i = bB
		goto c
	}
	eZ = eY
	goto cI
an:
	jx = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[52])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if fo == 0 {
		goto cO
	}
	jz = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, c, fn)
	a = m.M
	j = jz
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	bH = 56
	if j != 0 {
		goto cQ
	}
	g = 0
	h = bH
	i = V
	goto c
cJ:
	bD = 0
	bE = Fn2701(m, D, bD, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bE
	if bE != 0 {
		goto cR
	}
	k = bD
	l = 52
	goto b
cK:
	*(*int32)(unsafe.Add(a, uint32(D))) = e2 + 1
	B = D
	goto ao
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	B = bE
	goto ao
cL:
	jj = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[77])))
	jk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if e5 == 0 {
		goto cS
	}
	jl = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, C, e4)
	a = m.M
	r = jl
cT:
	if r != 0 {
		goto cU
	}
	g = 0
	h = e3
	i = B
	goto c
cS:
	jm = m.Env.PyObject_GetAttr(m, C, e4)
	a = m.M
	r = jm
	goto cT
cU:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e6 {
		goto ap
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e7
	if e7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	jn = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[54])))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if e9 == 0 {
		goto cV
	}
	jp = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, c, e8)
	a = m.M
	az = jp
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = az
	if az != 0 {
		goto cX
	}
	g = r
	h = 54
	i = B
	goto c
cV:
	jq = m.Env.PyObject_GetAttr(m, c, e8)
	a = m.M
	az = jq
	goto cW
cX:
	jr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	js = m.G43
	if jr == js {
		goto cY
	}
	af = r
	fe = 0
	ff = b + 64 | 4
	fg = -2147483645
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ju
	jv = Fn2590(m, af, ff, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2564(m, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fh = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fh {
		goto aq
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fi
	if fi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fj {
		goto ar
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fk
	if fk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ar:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aB != 0 {
		goto c0
	}
	k = B
	l = 53
	goto b
cY:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	bF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fa {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fa + 1
c1:
	fb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fb {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fb + 1
c2:
	fc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fc {
		goto as
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fd
	if fd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	af = bF
	fe = aA
	ff = b + 64
	fg = 4
	goto cZ
c0:
	fl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fl {
		goto at
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fm
	if fm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	V = B
	goto an
cO:
	jA = m.Env.PyObject_GetAttr(m, c, fn)
	a = m.M
	j = jA
	goto cP
cQ:
	fp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fp {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fp + 1
c3:
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fq {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fq + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	W = m.Env.PyObject_VectorcallMethod(m, jC, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = W
	fr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fr {
		goto au
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fs
	if fs != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if W == 0 {
		g = j
		h = bH
		i = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ag = m.Env.PyObject_VectorcallMethod(m, jE, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ag
	ft = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ft {
		goto av
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fu
	if fu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	fv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fv {
		goto aw
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fw
	if fw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto ax
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if ag == 0 {
		g = 0
		h = bH
		i = V
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fz {
		goto ay
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fA
	if fA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	fB = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < fC {
		ak = fB
		X = V
		goto n
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC + 1
	ak = fD
	X = V
	goto n
cm:
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
az:
	jH = m.Env.PyThreadState_Get(m)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn2614(m, jH, jI, jJ, jK)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	fL = 43
	goto cn
}
func Fn6161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gI, b, b1, gJ, bd, be, b2, bf, b3, bg, gK, gL, b4, gM, aN, b5 int32
	var bh, gN, aO, gO, gP, gQ, aP, b6, b7, aQ, b8, bi, bj, b9, gR, aR int32
	var ca, F, c, aj, gS, gT, cb, ak, gU, cc, cd, ce, gV, gW, gX, aS int32
	var cf, cg, ch, ci, bk, gY, gZ, cj, ck, cl, cm, g0, g1, g2, g3, cn int32
	var co, cp, cq, g4, cr, g5, cs, g6, g7, G, g8, g9, ha, hb, ct, cu int32
	var cv, cw, cx, hc, cy, hd, he, f, d, hf, cz, hg, cA, hh, hi, Q int32
	var hj, cB, hk, cC, hl, hm, H, cD, cE, hn, ho, hp, hq, cF, cG, cH int32
	var cI, cJ, hr, aT, hs, aU, ht, hu, R, hv, cK, hw, cL, hx, hy, h int32
	var cM, cN, hz, hA, hB, hC, cO, cP, ad, cQ, cR, hD, cS, hE, cT, hF int32
	var hG, s, cU, cV, cW, hH, bl, hI, aw, cX, cY, hJ, hK, hL, cZ, hM int32
	var hN, S, hO, c0, hP, c1, hQ, hR, I, c2, c3, hS, hT, hU, hV, c4 int32
	var c5, c6, c7, c8, hW, c9, hX, da, hY, hZ, t, aV, db, dc, h0, bm int32
	var h1, ax, dd, de, h2, h3, h4, df, al, h5, h6, J, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, h7, h8, h9, ia, dp, ib, bn, dq, ic, id, dr int32
	var ds, dt, du, bo, ie, ig, ih, ii, am, dv, dw, dx, ay, ij, dy, ik int32
	var dz, il, im, K, dA, dB, in, io, bp, dC, bq, dD, dE, dF, dG, dH int32
	var an, ip, iq, L, dI, dJ, dK, dL, dM, dN, dO, az, br, e, dP, dQ int32
	var dR, ir, is, it, iu, dS, dT, iv, dU, iw, dV, ix, iy, T, iz, dW int32
	var iA, dX, iB, iC, p, bs, iD, iE, iF, iG, iH, iI, iJ, aA, dY, dZ int32
	var d0, iK, bt, d1, d2, U, d3, iL, d4, iM, d5, iN, iO, bu, iP, iQ int32
	var iR, iS, d6, bv, ao, d7, d8, d9, ea, eb, iT, ec, iU, ed, iV, iW int32
	var ee, ef, eg, W, iX, bw, ae, iY, eh, bx, ei, by, ej, iZ, af, u int32
	var v, i0, ek, i1, el, i2, i3, N, em, i4, i5, ap, en, bz, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, X, bA, eB, aq, eC int32
	var ar, eD, V, o, i6, eE, i7, eF, i8, i9, q, ja, jb, jc, jd, eG int32
	var je, eH, bB, eI, eJ, bC, eK, jf, eL, bD, eM, jg, aB, eN, bE, bF int32
	var eO, jh, eP, bG, as, ji, jj, jk, aW, bH, eQ, bI, eR, jl, eS, bJ int32
	var eT, jm, eU, aC, bK, jn, aX, eV, eW, jo, jp, aY, eX, eY, eZ, e0 int32
	var e1, e2, bL, e3, bM, e4, e5, bN, e6, e7, e8, aZ, e9, fa, fb, a0 int32
	var fc, fd, fe, ff, fg, fh, fi, z, ag, jq, jr, js, jt, fj, fk, aD int32
	var fl, a1, fm, fn, fo, fp, aE, fq, fr, r, ah, ju, jv, jw, jx, fs int32
	var ft, fu, fv, jy, fw, fx, jz, jA, jB, jC, fy, fz, jD, fA, jE, fB int32
	var jF, jG, Y, jH, fC, jI, fD, jJ, jK, fE, fF, fG, fH, jL, bO, fI int32
	var jM, jN, jO, fJ, fK, jP, jQ, bP, a2, fL, g, i, fM, jR, jS, fN int32
	var jT, fO, bQ, jU, jV, jW, jX, fP, fQ, jY, jZ, fR, j0, fS, j1, fT int32
	var j2, j3, j4, j5, j6, fU, j7, fV, fW, fX, j8, fY, bR, j9, bS, ka int32
	var fZ, f0, kb, kc, f1, f2, kd, f3, ke, f4, kf, f5, kg, kh, ki, kj int32
	var kk, kl, km, kn, ko, kp, kq, O, kr, bT, f6, a3, at, bU, f7, f8 int32
	var f9, ks, ga, kt, gb, ku, kv, gc, gd, ge, gf, gg, gh, au, av, gi int32
	var gj, gk, w, x, y, ai, aF, aG, aH, gl, gm, kw, bV, gn, kx, ky int32
	var gp, gq, j, k, l, n, a4, gr, gs, A, B, C, D, a5, gt, gu int32
	var aI, Z, aJ, aK, a6, gv, gw, gx, gy, gz, bW, bX, a7, kz, a8, bY int32
	var bZ, a9, ba, gA, aa, ab, ac, gB, gC, P, E, bb, gD, gE, bc, gF int32
	var gG, aL, aM int32
	var kA int64
	var gH, b0, kB float64
	_, _, _, _, _ = gQ, gU, gX, jp, ko
	gI = m.G0
	b = gI - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b1 = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gJ
	kA = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kA
	if l3 == 0 {
		goto aa
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto w
	}
	if bd == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 74487
	gU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bd
	}
	cc = ak + 5792
be:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	if l2 < 1 {
		goto bf
	}
	cd = 2
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	if l2 < 1 {
		goto bh
	}
	ce = ak + 24710
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, ak+98279, b)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS == 0 {
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cf {
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	ch = m.G1
	Fn6097(m, ch+74441, 72, ch+1329)
	a = m.M
	aL = 0
	aM = b
p:
	m.G0 = aM + 112
	return aL
e:
	bb = *(*int32)(unsafe.Add(a, uint32(E)+80))
	if bb == 0 {
		goto y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gD {
		goto y
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gE
	if gE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if bc == 0 {
		aL = P
		aM = E
		goto p
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gF {
		aL = P
		aM = E
		goto p
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gG
	if gG != 0 {
		aL = P
		aM = E
		goto p
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aL = P
	aM = E
	goto p
g:
	if ac == 0 {
		P = aa
		E = ab
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gB {
		P = aa
		E = ab
		goto e
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gC
	if gC != 0 {
		P = aa
		E = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	P = aa
	E = ab
	goto e
ad:
	if 1073741823 < bZ {
		aa = a8
		ab = a9
		ac = ba
		goto g
	}
	gA = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gA
	if gA != 0 {
		aa = a8
		ab = a9
		ac = ba
		goto g
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	aa = a8
	ab = a9
	ac = ba
	goto g
ae:
	if a7 != 0 {
		goto bj
	}
	aa = bW
	ab = b
	ac = bX
	goto g
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a6 == 0 {
		goto z
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gv {
		goto z
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gw
	if gw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	if Z == 0 {
		goto A
	}
	gx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gx {
		goto A
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gy
	if gy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	gz = m.G1
	Fn6097(m, gz+74441, aJ, gz+1329)
	a = m.M
	bW = 0
	bX = aI
	a7 = aK
	goto ae
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a5 == 0 {
		aI = A
		Z = B
		aJ = C
		aK = D
		goto h
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gt {
		aI = A
		Z = B
		aJ = C
		aK = D
		goto h
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gu
	if gu != 0 {
		aI = A
		Z = B
		aJ = C
		aK = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aI = A
	Z = B
	aJ = C
	aK = D
	goto h
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		A = j
		B = k
		C = l
		D = n
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gr {
		A = j
		B = k
		C = l
		D = n
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gs
	if gs != 0 {
		A = j
		B = k
		C = l
		D = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	A = j
	B = k
	C = l
	D = n
	goto c
af:
	gq = 0
	j = gq
	k = aj
	l = gp
	n = gq
	goto a
bk:
	if cb == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
bm:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cj = m.Env.PyObject_VectorcallMethod(m, gZ, b+88, int32(-2147483647), bk)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto ag
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if cj != 0 {
		P = cj
		E = b
		goto e
	}
	cm = 0
	A = cm
	B = bk
	C = 74
	D = cm
	goto c
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[84])))
	cb = Fn6162(m, F, gT)
	a = m.M
	if aj <= cb {
		goto bk
	}
	gp = 73
	goto af
aa:
	switch l2 + -1 {
	case 0:
		bi = 0
		goto ah
	case 1:
		goto bn
	default:
		goto bc
	}
w:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aP == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto o
ab:
	bg = 0
	gK = m.G1
	gL = Fn6144(m, l3, l1+l2<<2, b+88, bg, b+80, l2, bd, gK+74487, bg)
	a = m.M
	if gL < bg {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b4 != 0 {
		bh = b4
		goto bo
	}
	gM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[85])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b5 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	bh = aN
bo:
	if l2 != 0 {
		F = bh
		goto q
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if gN != 0 {
		F = bh
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 74487
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO + 98896
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, aO+98279, b+48)
	a = m.M
	goto w
ac:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b3 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	goto ab
bb:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b2 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b2 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	goto ac
ah:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b9 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b9 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	if bi != 0 {
		F = bi
		goto q
	}
	gR = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[85])))
	ca = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ca {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ca + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	F = aR
	goto q
bn:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b8 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	bi = aQ
	goto ah
bd:
	cc = ak + 6863
	goto be
bf:
	cd = 1
	goto bg
bh:
	ce = ak + 98896
	goto bi
bl:
	g0 = m.G31
	if F == g0 {
		goto ai
	}
	g1 = m.G30
	if F == g1 {
		goto ai
	}
	g2 = m.G5
	if F != g2 {
		goto bv
	}
ai:
	g3 = m.G31
	cq = base.B2i32(F == g3)
bw:
	if cq == 0 {
		goto aj
	}
	g4 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[86])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cs == 0 {
		goto bx
	}
	g6 = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, cr)
	a = m.M
	G = g6
by:
	if G != 0 {
		goto bz
	}
	gp = 76
	goto af
bv:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if cn <= co {
		cq = co
		goto bw
	}
	cp = 0
	j = cp
	k = cp
	l = 76
	n = cn
	goto a
aj:
	kw = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[87])))
	gn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gn {
		P = bV
		E = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gn + 1
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[87])))
	P = ky
	E = b
	goto e
bx:
	g7 = m.Env.PyObject_GetAttr(m, c, cr)
	a = m.M
	G = g7
	goto by
bz:
	g8 = m.G31
	if G == g8 {
		goto ak
	}
	g9 = m.G30
	if G == g9 {
		goto ak
	}
	ha = m.G5
	if G != ha {
		goto bA
	}
ak:
	hb = m.G31
	cv = base.B2i32(G == hb)
bB:
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cw {
		goto al
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cx
	if cx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	if cv != 0 {
		goto aj
	}
	hc = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < cy {
		goto bC
	}
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(hd))) = cy + 1
bC:
	he = m.G5
	f = 0
	d = he
bD:
	hf = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[88])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if cA == 0 {
		goto bE
	}
	hh = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	Q = hh
bF:
	if Q == 0 {
		goto am
	}
	hj = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[89])))
	hk = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if cC == 0 {
		goto bG
	}
	hl = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, Q, cB)
	a = m.M
	H = hl
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	if H != 0 {
		goto bI
	}
	ai = Q
	aF = f
	aG = 82
	aH = d
r:
	gl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gl {
		goto an
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gm
	if gm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	j = aF
	k = aj
	l = aG
	n = aH
	goto a
bA:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if ct <= cu {
		cv = cu
		goto bB
	}
	ai = G
	aF = 0
	aG = 76
	aH = ct
	goto r
b:
	j = w
	k = 0
	l = x
	n = y
	goto a
am:
	w = f
	x = 82
	y = d
	goto b
ao:
	w = f
	x = 83
	y = d
	goto b
ap:
	ju = m.G31
	if r == ju {
		goto aq
	}
	jv = m.G30
	if r == jv {
		goto aq
	}
	jw = m.G5
	if r != jw {
		goto bJ
	}
aq:
	jx = m.G31
	fu = base.B2i32(r == jx)
bK:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fu != 0 {
		goto bL
	}
	jy = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[86])))
	fx = *(*int32)(unsafe.Add(a, uint32(fv)+76))
	if fx == 0 {
		goto bM
	}
	jz = m.G31
	jA = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, c, fw, jz)
	a = m.M
	fy = jA
bN:
	fz = 0
	if fz <= fy {
		goto bO
	}
	au = fz
	av = 107
i:
	j = ah
	k = au
	l = av
	n = r
	goto a
j:
	r = d
	ah = e
	goto ap
B:
	j = e
	k = 0
	l = 88
	n = d
	goto a
bP:
	fl = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = af
	if a1 == 0 {
		goto C
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fm {
		goto C
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fn
	if fn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
C:
	if u == 0 {
		goto D
	}
	fo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fo {
		goto D
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fp
	if fp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	aE = 0
	if v == aE {
		j = e
		k = aE
		l = aD
		n = d
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fq {
		j = e
		k = aE
		l = aD
		n = d
		goto a
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fr
	if fr != 0 {
		j = e
		k = aE
		l = aD
		n = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = e
	k = aE
	l = aD
	n = d
	goto a
bE:
	hi = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	Q = hi
	goto bF
bG:
	hm = m.Env.PyObject_GetAttr(m, Q, cB)
	a = m.M
	H = hm
	goto bH
bI:
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		goto ar
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ar:
	hn = m.G31
	if H == hn {
		goto as
	}
	ho = m.G30
	if H == ho {
		goto as
	}
	hp = m.G5
	if H != hp {
		goto bQ
	}
as:
	hq = m.G31
	cG = base.B2i32(H == hq)
bR:
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cH {
		goto at
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cI
	if cI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	hr = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[88])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if cG == cJ {
		goto bS
	}
	if aU == 0 {
		goto bT
	}
	ht = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	R = ht
bU:
	if R == 0 {
		goto ao
	}
	hv = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[90])))
	hw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if cL == 0 {
		goto bV
	}
	hx = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, R, cK)
	a = m.M
	h = hx
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if h != 0 {
		goto bX
	}
	ai = R
	aF = f
	aG = 83
	aH = d
	goto r
bQ:
	cF = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if cF < 0 {
		goto am
	}
	cG = cF
	goto bR
au:
	goto bP
k:
	jq = m.G31
	if z == jq {
		goto av
	}
	jr = m.G30
	if z == jr {
		goto av
	}
	js = m.G5
	if z != js {
		goto bY
	}
av:
	jt = m.G31
	fk = base.B2i32(z == jt)
bZ:
	if fk == 0 {
		f = ag
		d = z
		goto bD
	}
	r = z
	ah = ag
	goto ap
f:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	if f == dP {
		goto E
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dQ {
		goto E
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dR
	if dR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ir = m.G31
	if e == ir {
		goto aw
	}
	is = m.G30
	if e == is {
		goto aw
	}
	it = m.G5
	if e != it {
		goto b0
	}
aw:
	iu = m.G31
	dT = base.B2i32(e == iu)
b1:
	if dT == 0 {
		goto j
	}
	iv = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[91])))
	iw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if dV == 0 {
		goto b2
	}
	ix = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	T = ix
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	if T != 0 {
		goto b4
	}
	A = e
	B = 0
	C = 88
	D = d
	goto c
ax:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	e = br
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	L = m.Env.PyObject_VectorcallMethod(m, iq, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto ay
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
az:
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	if L == dO {
		w = f
		x = cU
		y = d
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if az < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	e = L
	goto f
bS:
	if aU == 0 {
		goto b6
	}
	hM = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	S = hM
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	if S == 0 {
		goto aB
	}
	hO = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[93])))
	hP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if c1 == 0 {
		goto b8
	}
	hQ = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, S, c0)
	a = m.M
	I = hQ
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	if I != 0 {
		goto ca
	}
	A = f
	B = 0
	C = 96
	D = d
	goto c
bT:
	hu = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	R = hu
	goto bU
bV:
	hy = m.Env.PyObject_GetAttr(m, R, cK)
	a = m.M
	h = hy
	goto bW
bX:
	cM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cM {
		goto aC
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cN
	if cN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	hz = m.G31
	if h == hz {
		goto aD
	}
	hA = m.G30
	if h == hA {
		goto aD
	}
	hB = m.G5
	if h != hB {
		goto cb
	}
aD:
	hC = m.G31
	cP = base.B2i32(h == hC)
cc:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if cP != 0 {
		goto cd
	}
	if 1073741823 < ad {
		goto aE
	}
	cQ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	hD = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[94])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cT == cR {
		goto ce
	}
	hF = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, c, cS)
	a = m.M
	s = hF
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	cU = 84
	if s != 0 {
		goto cg
	}
	w = f
	x = cU
	y = d
	goto b
cb:
	cO = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cO < 0 {
		goto ao
	}
	cP = cO
	goto cc
cg:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cV + 1
ch:
	cW = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[95])))
	bl = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[96])))
	hI = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hH, bl, hI)
	a = m.M
	if aw == 0 {
		goto ci
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cX {
		an = aw
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cX + 1
	an = aw
	goto F
cd:
	if ad < 1073741824 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	e = h
	goto f
ce:
	hG = m.Env.PyObject_GetAttr(m, c, cS)
	a = m.M
	s = hG
	goto cf
cj:
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	if ad == 1073741823 {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad == 0 {
		br = h
		goto ax
	}
	e = h
	goto f
ci:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto aF
	}
	hJ = m.G11
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, cY, hK)
	a = m.M
	if hL != 0 {
		goto ck
	}
	ai = s
	aF = f
	aG = 84
	aH = d
	goto r
aF:
	cZ = Fn6099(m, bl)
	a = m.M
	if cZ != 0 {
		an = cZ
		goto F
	}
	ai = s
	aF = f
	aG = 84
	aH = d
	goto r
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
b6:
	hN = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	S = hN
	goto b7
aB:
	w = f
	x = 96
	y = d
	goto b
b8:
	hR = m.Env.PyObject_GetAttr(m, S, c0)
	a = m.M
	I = hR
	goto b9
ca:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c2 {
		goto aG
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c3
	if c3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	hS = m.G31
	if I == hS {
		goto aH
	}
	hT = m.G30
	if I == hT {
		goto aH
	}
	hU = m.G5
	if I != hU {
		goto cl
	}
aH:
	hV = m.G31
	c5 = base.B2i32(I == hV)
cm:
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto aI
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	if c5 == c8 {
		goto cn
	}
	hW = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[94])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if da == 0 {
		goto co
	}
	hY = m.T0[da].(func(*base.Module, int32, int32) int32)(m, c, c9)
	a = m.M
	t = hY
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aV = 97
	if t == 0 {
		w = f
		x = aV
		y = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < db {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = db + 1
cq:
	dc = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[95])))
	bm = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[96])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bm, h1)
	a = m.M
	if ax == 0 {
		goto cr
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dd {
		al = ax
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dd + 1
	al = ax
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	J = m.Env.PyObject_VectorcallMethod(m, h6, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	dg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dg {
		goto aK
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dh
	if dh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < di {
		goto aL
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dj
	if dj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aL:
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dk {
		goto aM
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dl
	if dl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dm
	if J == dm {
		w = f
		x = aV
		y = d
		goto b
	}
	if f == 0 {
		goto G
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto G
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	h7 = m.G31
	if J == h7 {
		goto aN
	}
	h8 = m.G30
	if J == h8 {
		goto aN
	}
	h9 = m.G5
	if J != h9 {
		goto cs
	}
aN:
	ia = m.G31
	du = base.B2i32(J == ia)
ct:
	if du == 0 {
		goto cu
	}
	ay = J
cv:
	ij = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[88])))
	ik = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if dz == 0 {
		goto cw
	}
	il = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	K = il
cx:
	dA = 103
	if K == 0 {
		w = ay
		x = dA
		y = d
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dB {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dB + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	bp = m.Env.PyObject_VectorcallMethod(m, io, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	dC = *(*int32)(unsafe.Add(a, uint32(K)))
	if dC < 1073741824 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
H:
	if bp == 0 {
		w = ay
		x = dA
		y = d
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		goto aO
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	z = bp
	ag = ay
	goto k
cl:
	c4 = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if c4 < 0 {
		goto aB
	}
	c5 = c4
	goto cm
cn:
	ib = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[87])))
	dq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dq {
		dr = bn
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dq + 1
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[87])))
	dr = id
cA:
	if f == 0 {
		goto I
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto I
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	ay = dr
	goto cv
co:
	hZ = m.Env.PyObject_GetAttr(m, c, c9)
	a = m.M
	t = hZ
	goto cp
cr:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto cB
	}
	h2 = m.G11
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, de, h3)
	a = m.M
	if h4 == 0 {
		w = f
		x = aV
		y = d
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	df = Fn6099(m, bm)
	a = m.M
	if df == 0 {
		w = f
		x = aV
		y = d
		goto b
	}
	al = df
	goto aJ
cs:
	dp = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if 0 <= dp {
		du = dp
		goto ct
	}
	j = J
	k = 0
	l = 98
	n = d
	goto a
cu:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ig
	ih = m.G75
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	am = Fn6100(m, ii, b+92, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	if am == 0 {
		aI = J
		Z = bo
		aJ = 99
		aK = d
		goto h
	}
	Fn6145(m, am)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		goto aP
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	if dw != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aP:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dx
	A = J
	B = dx
	C = 99
	D = d
	goto c
cw:
	im = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	K = im
	goto cx
cz:
	bq = dC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dE = bq
cD:
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto H
cC:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		goto H
	}
	dE = dD
	goto cD
b5:
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if az == 1073741823 {
		e = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az
	if az != 0 {
		e = L
		goto f
	}
	br = L
	goto ax
b0:
	dS = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dS {
		dT = dS
		goto b1
	}
	j = e
	k = 0
	l = 85
	n = d
	goto a
b2:
	iy = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	T = iy
	goto b3
b4:
	iz = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[99])))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iA)+72))
	if dX == 0 {
		goto cE
	}
	iB = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	p = iB
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	bs = 89
	if p != 0 {
		goto cG
	}
	j = e
	k = 0
	l = bs
	n = d
	goto a
cE:
	iC = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	p = iC
	goto cF
cG:
	iD = m.G5
	if p == iD {
		iE = m.G1
		iF = m.G10
		iG = *(*int32)(unsafe.Add(a, uint32(iF)))
		m.Env.PyErr_SetString(m, iG, iE+63402)
		a = m.M
		j = e
		k = 0
		l = bs
		n = d
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iI = m.G9
	if iH != iI {
		goto cH
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if iJ != 1 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	U = p
s:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3
	iL = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[100])))
	iM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(iM)+64))
	if d5 == d3 {
		goto cJ
	}
	iN = m.G1
	iO = m.Env.Py_EnterRecursiveCall(m, iN+15237)
	a = m.M
	if iO != 0 {
		goto J
	}
	bu = m.T0[d5].(func(*base.Module, int32, int32, int32) int32)(m, T, d4, U)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	ao = bu
cL:
	d7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d7 {
		goto aQ
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d8
	if d8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d9 {
		goto aR
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ea
	if ea != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eb
	iT = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[88])))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(iU)+76))
	if ed == eb {
		goto cM
	}
	iV = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, c, ec, ao)
	a = m.M
	ee = iV
cN:
	if ee < 0 {
		goto B
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ef {
		goto aS
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eg
	if eg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aS:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bw = iX
cO:
	ae = *(*int32)(unsafe.Add(a, uint32(bw)))
	if ae == 0 {
		goto cP
	}
	iY = m.G5
	if ae != iY {
		goto cQ
	}
cP:
	eh = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if eh != 0 {
		bw = eh
		goto cO
	}
	bx = 0
	af = bx
	u = bx
	v = bx
cR:
	i0 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[88])))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if el == 0 {
		goto cS
	}
	i2 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	N = i2
cT:
	if N == 0 {
		goto aT
	}
	em = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < em {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = em + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ap = m.Env.PyObject_VectorcallMethod(m, i5, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if en < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
K:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = er
	if ap == er {
		goto aT
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		goto aU
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aU:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eu
	if u == eu {
		goto L
	}
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ev {
		goto L
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ew
	if ew != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if af == 0 {
		goto M
	}
	ex = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ex {
		goto M
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ey
	if ey != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	if v != 0 {
		goto cW
	}
	z = ap
	ag = e
	goto k
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d0
	iK = m.G9
	bt = Fn6100(m, iK, b+92, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	if bt == d0 {
		goto B
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto aV
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aV:
	U = bt
	goto s
cI:
	aA = m.Env.PyDict_Copy(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	if aA == 0 {
		j = e
		k = 0
		l = bs
		n = d
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(dY <= 1073741823) {
		U = aA
		goto s
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dZ
	if dZ != 0 {
		U = aA
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	U = aA
	goto s
cJ:
	bv = m.Env.PyObject_Call(m, T, d4, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	if bv == 0 {
		goto B
	}
	ao = bv
	goto cL
J:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d6
	j = e
	k = d6
	l = 88
	n = d
	goto a
cK:
	iP = m.Env.PyErr_Occurred(m)
	a = m.M
	if iP != 0 {
		goto J
	}
	iQ = m.G1
	iR = m.G12
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	m.Env.PyErr_SetString(m, iS, iQ+46857)
	a = m.M
	goto J
cM:
	iW = m.Env.PyObject_SetAttr(m, c, ec, ao)
	a = m.M
	ee = iW
	goto cN
cQ:
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ei {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ei + 1
cX:
	by = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ej {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ej + 1
cY:
	iZ = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	af = ae
	u = by
	v = iZ
	goto cR
cS:
	i3 = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	N = i3
	goto cT
aT:
	X = *(*int32)(unsafe.Add(a, uint32(W)+88))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	if X != 0 {
		goto cZ
	}
	eB = 0
	V = eB
	o = eB
N:
	i6 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[101])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if eF == 0 {
		goto c0
	}
	i8 = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	q = i8
c1:
	if q != 0 {
		goto c2
	}
	aD = 92
	goto au
cV:
	bz = en + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz == 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ep = bz
c4:
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eq
	if eq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto K
c3:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eo {
		goto K
	}
	ep = eo
	goto c4
cW:
	ez = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(ez <= 1073741823) {
		z = ap
		ag = e
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eA
	if eA != 0 {
		z = ap
		ag = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	z = ap
	ag = e
	goto k
cZ:
	aq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	eC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eC {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eC + 1
c5:
	ar = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar == 0 {
		V = 0
		o = aq
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eD {
		V = ar
		o = aq
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eD + 1
	V = ar
	o = aq
	goto N
c0:
	i9 = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	q = i9
	goto c1
c2:
	if o == q {
		aX = 1
		goto t
	}
	ja = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+84))
	if -1 < jb {
		goto O
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if jc&64 == 0 {
		goto O
	}
	jd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jd)+84))
	if -1 < eG {
		goto aW
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if je&64 == 0 {
		goto aW
	}
	eH = 1
	if o == q {
		aB = eH
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bB == 0 {
		goto c6
	}
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if eJ < 1 {
		aB = eI
		goto l
	}
	bC = bB + 16
	eK = eJ
c7:
	jf = *(*int32)(unsafe.Add(a, uint32(bC)))
	if jf == q {
		goto c8
	}
	eL = eK + -1
	if eL == 0 {
		aB = eI
		goto l
	}
	bC = bC + 4
	eK = eL
	goto c7
t:
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eV {
		goto aX
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eW
	if eW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aX:
	if X == 0 {
		goto aY
	}
	jo = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if jo == V {
		goto aY
	}
	jp = m.Env.PyException_SetTraceback(m, X, V)
	a = m.M
aY:
	aY = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = X
	if aY == 0 {
		goto P
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eX {
		goto P
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eY
	if eY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
P:
	if o == 0 {
		goto Q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto Q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e0
	if e0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if V == 0 {
		goto R
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e1 {
		goto R
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e2
	if e2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
R:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bL
	if aX != 0 {
		goto c9
	}
	aD = 91
	goto au
O:
	jn = m.Env.PyErr_GivenExceptionMatches(m, o, q)
	a = m.M
	aX = jn
	goto t
aW:
	if eG&67108864 == 0 {
		goto O
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= bE {
		goto da
	}
	bK = 0
aZ:
	aX = bK
	goto t
a0:
	aX = eN
	goto t
l:
	eN = aB
	goto a0
c6:
	bD = o
db:
	if bD == 0 {
		goto dc
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	if eM != q {
		bD = eM
		goto db
	}
	aB = eH
	goto l
c8:
	eN = 1
	goto a0
dc:
	jg = m.G14
	aB = base.B2i32(q == jg)
	goto l
da:
	bF = q + 16
	eO = bE
dd:
	jh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if o == jh {
		goto de
	}
	eP = eO + -1
	if eP != 0 {
		bF = bF + 4
		eO = eP
		goto dd
	}
	bG = 0
df:
	as = *(*int32)(unsafe.Add(a, uint32(q+16+bG<<2)))
	ji = *(*int32)(unsafe.Add(a, uint32(as)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+84))
	if -1 < jj {
		goto m
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if jk&64 == 0 {
		goto m
	}
	aW = 1
	if o == as {
		aC = aW
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bH == 0 {
		goto dg
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if eQ < 1 {
		goto m
	}
	bI = bH + 16
	eR = eQ
dh:
	jl = *(*int32)(unsafe.Add(a, uint32(bI)))
	if jl == as {
		aC = aW
		goto n
	}
	eS = eR + -1
	if eS == 0 {
		goto m
	}
	bI = bI + 4
	eR = eS
	goto dh
de:
	bK = 1
	goto aZ
n:
	bK = aC
	goto aZ
di:
	aC = 0
	goto n
m:
	eU = bG + 1
	if eU != bE {
		bG = eU
		goto df
	}
	goto di
dg:
	bJ = o
dj:
	if bJ == 0 {
		goto dk
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if eT != as {
		bJ = eT
		goto dj
	}
	aC = aW
	goto n
dk:
	jm = m.G14
	if as == jm {
		aC = aW
		goto n
	}
	goto m
c9:
	e3 = m.G1
	Fn6097(m, e3+74441, 91, e3+1329)
	a = m.M
	Fn6159(m, W, b+104, b+108, b+100)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < e4 {
		goto a1
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = e5
	if e5 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < e6 {
		goto a2
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = e7
	if e7 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a2:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e8
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aZ == e8 {
		goto S
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e9 {
		goto S
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fa
	if fa != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
S:
	fb = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = af
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fc
	if a0 == fc {
		goto T
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto T
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	if u == 0 {
		goto U
	}
	ff = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ff {
		goto U
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fg
	if fg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if v == 0 {
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fh {
		goto j
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fi
	if fi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto j
bY:
	fj = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= fj {
		fk = fj
		goto bZ
	}
	w = ag
	x = 104
	y = z
	goto b
a3:
	A = ah
	B = gj
	C = gk
	D = r
	goto c
a4:
	bW = gi
	bX = ah
	a7 = r
	goto ae
a5:
	w = ah
	x = a2
	y = r
	goto b
bJ:
	fs = 0
	ft = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fs <= ft {
		fu = ft
		goto bK
	}
	au = fs
	av = 106
	goto i
bL:
	jO = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[102])))
	fK = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if fK == 0 {
		goto dl
	}
	jP = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, fJ)
	a = m.M
	bP = jP
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	if bP != 0 {
		goto dn
	}
	gj = 0
	gk = 110
	goto a3
bM:
	jB = m.G31
	jC = m.Env.PyObject_SetAttr(m, c, fw, jB)
	a = m.M
	fy = jC
	goto bN
bO:
	jD = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[102])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if fB == 0 {
		goto do
	}
	jF = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, c, fA)
	a = m.M
	Y = jF
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if Y != 0 {
		goto dq
	}
	gj = 0
	gk = 108
	goto a3
do:
	jG = m.Env.PyObject_GetAttr(m, c, fA)
	a = m.M
	Y = jG
	goto dp
dq:
	jH = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[103])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(jI)+76))
	if fD == 0 {
		goto dr
	}
	jJ = m.T0[fD].(func(*base.Module, int32, int32, int32) int32)(m, c, fC, Y)
	a = m.M
	fE = jJ
ds:
	fF = 0
	if fF <= fE {
		goto dt
	}
	au = fF
	av = 108
	goto i
dr:
	jK = m.Env.PyObject_SetAttr(m, c, fC, Y)
	a = m.M
	fE = jK
	goto ds
dt:
	fG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fG {
		goto a6
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fH
	if fH != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	jL = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[87])))
	fI = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fI {
		gi = bO
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fI + 1
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[87])))
	gi = jN
	goto a4
dl:
	jQ = m.Env.PyObject_GetAttr(m, c, fJ)
	a = m.M
	bP = jQ
	goto dm
dn:
	a2 = 110
	fL = m.Env.PyObject_Size(m, r)
	a = m.M
	if fL == -1 {
		goto a5
	}
	g = m.Env.PyLong_FromSsize_t(m, fL)
	a = m.M
	if g == 0 {
		goto a5
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jR = m.G35
	if fM != jR {
		goto du
	}
	jS = m.G5
	if g == jS {
		goto dv
	}
	fN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fN) {
		goto dw
	}
	jT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fO = jT * (1 - fN&3)
	if fO != 0 {
		goto dx
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bQ < 1073741824 {
		bT = bQ
		goto V
	}
	a3 = bQ
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	at = i
	bU = a3
dy:
	if 1073741823 < bU {
		goto a7
	}
	f7 = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	if f7 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f8 {
		goto a8
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f9
	if f9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a8:
	ks = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[102])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kt)+76))
	if gb == 0 {
		goto dz
	}
	ku = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, c, ga, at)
	a = m.M
	gc = ku
dA:
	gd = 0
	if gc < gd {
		au = gd
		av = a2
		goto i
	}
	ge = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ge {
		goto a9
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gf
	if gf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if gg <= 1073741823 {
		goto dB
	}
	aa = r
	ab = b
	ac = ah
	goto g
V:
	f6 = bT + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f6
	a3 = f6
	goto W
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	if O == 0 {
		au = g
		av = a2
		goto i
	}
	kr = *(*int32)(unsafe.Add(a, uint32(i)))
	at = O
	bU = kr
	goto dy
dC:
	kq = m.Env.PyLong_FromSsize_t(m, fY+fV)
	a = m.M
	O = kq
	goto d
dD:
	kp = m.Env.PyNumber_InPlaceAdd(m, i, g)
	a = m.M
	O = kp
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	au = g
	av = a2
	goto i
du:
	j5 = m.G36
	if fM != j5 {
		goto dD
	}
	j6 = m.G5
	if g == j6 {
		goto Y
	}
	fU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(fU) {
		goto dE
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fV = j7 * (1 - fU&3)
	if fV != 0 {
		goto dF
	}
	fW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fW {
		O = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fW + 1
	O = g
	goto d
dv:
	jW = m.G5
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(jX)+48))
	if fP == 0 {
		goto u
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if fQ == 0 {
		goto u
	}
	jY = m.G41
	jZ = m.G5
	fR = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, i, jZ)
	a = m.M
	if jY != fR {
		O = fR
		goto d
	}
	j0 = m.G41
	fS = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < fS {
		goto u
	}
	j1 = m.G41
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = fT
	if fT != 0 {
		goto u
	}
	j2 = m.G41
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
u:
	j3 = m.G1
	j4 = m.G5
	Fn6165(m, i, j4, j3+98236, 1)
	a = m.M
	goto X
Z:
	kB = *(*float64)(unsafe.Add(a, uint32(i)+8))
	jV = m.Env.PyFloat_FromDouble(m, base.F64_add(b0, kB))
	a = m.M
	O = jV
	goto d
dw:
	gH = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(gH, float64(-1)) != 0 {
		b0 = gH
		goto Z
	}
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU != 0 {
		goto X
	}
	b0 = float64(-1)
	goto Z
dx:
	b0 = base.F64_convert_i32_s(fO)
	goto Z
Y:
	kc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(kc)+48))
	if f1 == 0 {
		goto v
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if f2 == 0 {
		goto v
	}
	kd = m.G41
	f3 = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, i, g)
	a = m.M
	if kd != f3 {
		O = f3
		goto d
	}
	ke = m.G41
	f4 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < f4 {
		goto v
	}
	kf = m.G41
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = f5
	if f5 != 0 {
		goto v
	}
	kg = m.G41
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 15659
	kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+12))
	kj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ki
	kl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 88
	km = m.G10
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, kl+98679, b+32)
	a = m.M
	goto X
ba:
	ka = m.G36
	fZ = *(*int32)(unsafe.Add(a, uint32(ka)+48))
	if fZ == 0 {
		goto Y
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if f0 == 0 {
		goto Y
	}
	kb = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, i, g)
	a = m.M
	O = kb
	goto d
dE:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if j9&1 == 0 {
		goto ba
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if bS < 1073741824 {
		bT = bS
		goto V
	}
	a3 = bS
	goto W
dF:
	fX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fX) {
		goto ba
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fY = j8 * (1 - fX&3)
	if fY != 0 {
		goto dC
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bR {
		a3 = bR
		goto W
	}
	bT = bR
	goto V
dz:
	kv = m.Env.PyObject_SetAttr(m, c, ga, at)
	a = m.M
	gc = kv
	goto dA
dB:
	gh = gg + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	a8 = r
	bY = r
	bZ = gh
	a9 = b
	ba = ah
	goto ad
bj:
	kz = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = bW
	bY = a7
	bZ = kz
	a9 = b
	ba = bX
	goto ad
}
func Fn7686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cH, jd, b, bJ, cI, cJ, dC, cK, dD, cL, je, jf, dE, jg, bK, dF int32
	var cM, dG, jh, dH, ji, dI, cN, dJ, jj, dK, jk, dL, cO, dM, jl, dN int32
	var jm, dO, cP, dP, jn, dQ, jo, dR, cQ, dS, jp, dT, jq, dU, cR, jr int32
	var bL, js, jt, ju, bM, dV, dW, bN, dX, cS, cT, dY, jv, bO, dZ, d0 int32
	var jw, d1, jx, jy, jz, af, jA, d2, d3, jB, d4, jC, jD, d5, cU, jE int32
	var jF, aU, jG, B, cV, cW, cX, cY, I, d6, c, jH, cZ, jI, aV, d7 int32
	var ag, jJ, d8, d9, ea, jK, jL, jM, bP, eb, ec, bQ, ed, ee, bR, ef int32
	var eg, bS, eh, ei, bT, ej, ek, bU, el, em, en, eo, jN, jO, jP, ep int32
	var p, jQ, jR, c0, c1, eq, er, es, et, ah, aW, eu, ev, ew, aX, ex int32
	var ey, ez, eA, eB, jS, ai, eC, eD, eE, jT, c2, jU, aY, eF, eG, jV int32
	var jW, jX, eH, q, jY, jZ, c3, c4, eI, eJ, eK, eL, aj, aZ, eM, eN int32
	var eO, f, eP, eQ, eR, eS, ak, j0, j1, j2, j3, eT, eU, eV, eW, j4 int32
	var eX, j5, c5, j6, a0, eY, eZ, j7, j8, j9, e0, r, ka, kb, c6, c7 int32
	var e1, e2, e3, e4, al, a1, e5, e6, e7, e8, e9, fa, fb, fc, kc, c8 int32
	var kd, a2, fd, fe, ke, kf, kg, ff, s, kh, ki, c9, da, fg, fh, fi int32
	var fj, am, a3, fk, fl, fm, fn, fo, fp, fq, fr, h, fs, kj, db, kk int32
	var a4, ft, fu, kl, km, kn, fv, n, ko, fw, kp, fx, kq, kr, J, ks int32
	var kt, dc, dd, fy, fz, fA, fB, K, fC, fD, an, ku, L, fE, d, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, de, fN, fO, fP, ao, fQ, fR, fS, j int32
	var kv, kw, fT, fU, fV, N, kx, df, bV, fW, C, fX, fY, fZ, f0, ap int32
	var f1, f2, f3, ky, dg, kz, a5, f4, f5, kA, kB, kC, f6, k, kD, kE int32
	var kF, kG, f7, f8, f9, kH, ga, kI, gb, kJ, kK, O, gc, dh, gd, ge int32
	var gf, gg, gh, gi, l, kL, kM, gj, gk, gl, kN, di, bW, gm, D, gn int32
	var gp, gq, gr, kO, dj, gs, kP, kQ, E, aq, gt, kR, kS, dk, dl, gu int32
	var gv, gw, gx, P, gy, gz, ar, kT, Q, gA, e, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, bX, gL, gM, gN, gO, bY, gP, kU, dm, kV, a6 int32
	var gQ, gR, kW, kX, kY, gS, o, kZ, gT, k0, gU, k1, k2, t, k3, gV int32
	var k4, gW, k5, k6, F, gX, gY, k7, gZ, k8, g0, k9, la, R, lb, lc int32
	var dn, do, g1, g2, g3, g4, as, g5, g6, S, ld, T, g7, i, g8, g9 int32
	var ha, hb, hc, hd, he, hf, hg, hh, hi, hj, a7, hk, hl, hm, hn, ho int32
	var hp, hq, le, dp, lf, a8, hr, hs, lg, lh, li, ht, g, hu, lj, dq int32
	var lk, a9, hv, hw, ll, lm, ln, hx, u, lo, lp, dr, ds, hy, hz, hA int32
	var hB, hC, at, ba, hD, hE, G, hF, hG, hH, hI, hJ, bZ, lq, lr, U int32
	var hK, hL, dt, ls, hM, lt, hN, lu, lv, V, hO, lw, lx, du, dv, hP int32
	var hQ, hR, hS, hT, b0, hU, au, ly, W, hV, b1, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, h5, bb, h6, h7, h8, h9, ia, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, ib, ic, id, ie, ig, ih, ii, ij, dw, cb, cc, cd int32
	var ik, il, im, in, io, ip, av, iq, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, dx, ir, is, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, it, iu, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, ce, cf, cg, ch, ci, cj, ck, cl, cm, iv, iw, bv, bw int32
	var bx, by, bz, bA, bB, bC, cn, co, cp, cq, cr, cs, ct, cu, ix, iy int32
	var X, bD, Y, bE, bF, bG, bH, iz, iA, iB, iC, aP, aQ, aR, aS, aT int32
	var iD, iE, cv, cw, cx, cy, iF, iG, dy, dz, dA, iH, iI, iJ, iK, iL int32
	var cz, v, w, x, y, z, A, iM, Z, aa, ab, ac, ad, ae, iN, iO int32
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, H, cA, iZ, i0, cB, i1 int32
	var i2, cC, i3, i4, cD, i5, i6, cE, i7, i8, cF, i9, ja, cG, jb, jc int32
	var bI int32
	var dB, lz, lA, lB, lC int64
	_, _, _ = ju, jJ, jM
	cH = 0
	jd = m.G0
	b = jd - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	bJ = m.G1
	lz = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lC
	if l3 == cH {
		goto V
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cI < 0 {
		goto j
	}
	if cI == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 66922
	jJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bh
	}
	d8 = ag + 5792
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	if l2 < 1 {
		goto bj
	}
	d9 = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d9
	if l2 < 1 {
		goto bl
	}
	ea = ag + 24710
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ea
	jK = m.G10
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_Format(m, jL, ag+98279, b)
	a = m.M
d:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bP == 0 {
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eb {
		goto k
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ec
	if ec != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bQ == 0 {
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ed {
		goto l
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ee
	if ee != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
l:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bR == 0 {
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ef {
		goto m
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = eg
	if eg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
m:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bS == 0 {
		goto n
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eh {
		goto n
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ei
	if ei != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
n:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bT == 0 {
		goto o
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ej {
		goto o
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ek
	if ek != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
o:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bU == 0 {
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < el {
		goto p
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = em
	if em != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
p:
	en = m.G1
	Fn7465(m, en+66918, 822, en+1473)
	a = m.M
	bI = 0
e:
	m.G0 = b + 144
	return bI
b:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cA == 0 {
		goto q
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iZ {
		goto q
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = i0
	if i0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
q:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cB == 0 {
		goto r
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i1 {
		goto r
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i2
	if i2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
r:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cC == 0 {
		goto s
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i3 {
		goto s
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i4
	if i4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
s:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cD == 0 {
		goto t
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < i5 {
		goto t
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = i6
	if i6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
t:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cE == 0 {
		goto u
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < i7 {
		goto u
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = i8
	if i8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
u:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cF == 0 {
		goto v
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < i9 {
		goto v
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ja
	if ja != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
v:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cG == 0 {
		bI = H
		goto e
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jb {
		bI = H
		goto e
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jc
	if jc != 0 {
		bI = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	bI = H
	goto e
f:
	iN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iN {
		goto Y
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iO
	if iO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	if aa == 0 {
		goto w
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iP {
		goto w
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iQ
	if iQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iR {
		goto x
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iS
	if iS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iT {
		goto y
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iU
	if iU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	if ac == 0 {
		goto z
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iV {
		goto z
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iW
	if iW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	if ab == 0 {
		H = Z
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iX {
		H = Z
		goto b
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iY
	if iY != 0 {
		H = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	H = Z
	goto b
a:
	iM = m.G1
	Fn7465(m, iM+66918, v, iM+1473)
	a = m.M
	Z = 0
	aa = w
	ab = x
	ac = y
	ad = z
	ae = A
	goto f
Z:
	cz = 0
	v = 826
	w = cz
	x = iL
	y = cz
	z = cz
	A = cz
	goto a
aa:
	iL = 0
	goto Z
ab:
	iK = 0
	v = iH
	w = f
	x = iI
	y = iJ
	z = iK
	A = iK
	goto a
ac:
	j4 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[109])))
	if eW == 0 {
		goto bn
	}
	j5 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[110])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, eX, c5, j6)
	a = m.M
	if a0 == 0 {
		goto bo
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eY {
		r = a0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eY + 1
	r = a0
ad:
	ka = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kb = m.G43
	if ka == kb {
		goto bp
	}
	al = 0
	a1 = r
	e5 = b + 100
	e6 = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	e7 = 0
	e8 = Fn7449(m, a1, e5, e6, e7)
	a = m.M
	if al == e7 {
		goto A
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e9 {
		goto A
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fa
	if fa != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
A:
	fb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fb {
		goto ae
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fc
	if fc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ae:
	if e8 != 0 {
		h = e8
		goto af
	}
	dy = 0
ag:
	dz = 828
	dA = dy
ah:
	iH = dz
	iI = dA
	iJ = 0
	goto ab
g:
	eV = m.G1
	Fn7465(m, eV+66918, 825, eV+1473)
	a = m.M
	H = 0
	goto b
B:
	jQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jR = m.G43
	if jQ == jR {
		goto br
	}
	ah = 0
	aW = p
	eu = b + 100
	ev = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	ew = 0
	aX = Fn7449(m, aW, eu, ev, ew)
	a = m.M
	if ah == ew {
		goto C
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ex {
		goto C
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ey
	if ey != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	ez = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ez {
		goto ai
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eA
	if eA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ai:
	if aX == 0 {
		goto g
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	jS = m.G9
	ai = Fn7449(m, jS, b+100, -2147483647, eB)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eC {
		goto aj
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eD
	if eD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aj:
	if ai == 0 {
		goto g
	}
	eE = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[109])))
	c2 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[111])))
	jU = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jT, c2, jU)
	a = m.M
	if aY == 0 {
		goto bt
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eF {
		q = aY
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eF + 1
	q = aY
ak:
	jY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jZ = m.G43
	if jY == jZ {
		goto bu
	}
	aj = 0
	aZ = q
	eM = b + 100
	eN = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	eO = 0
	f = Fn7449(m, aZ, eM, eN, eO)
	a = m.M
	if aj == eO {
		goto D
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eP {
		goto D
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eQ
	if eQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
D:
	eR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eR {
		goto al
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eS
	if eS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
al:
	ak = 0
	if f == ak {
		iL = ak
		goto Z
	}
	j0 = m.G31
	if B == j0 {
		goto am
	}
	j1 = m.G30
	if B == j1 {
		goto am
	}
	j2 = m.G5
	if B != j2 {
		goto bw
	}
am:
	j3 = m.G31
	eW = base.B2i32(B == j3)
	goto ac
bx:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto by
	}
	jN = m.G11
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_GivenExceptionMatches(m, eo, jO)
	a = m.M
	if jP == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	ep = Fn7466(m, cZ)
	a = m.M
	if ep == 0 {
		goto g
	}
	p = ep
	goto B
E:
	d6 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jH = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[109])))
	cZ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[112])))
	jI = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, jH, cZ, jI)
	a = m.M
	if aV == 0 {
		goto bx
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d7 {
		p = aV
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = d7 + 1
	p = aV
	goto B
V:
	switch l2 + -1 {
	case 0:
		cS = cH
		goto an
	case 1:
		goto bz
	default:
		goto bg
	}
j:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM == 0 {
		goto d
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dV {
		goto d
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = dW
	if dW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto d
W:
	cL = 0
	je = m.G1
	jf = Fn7598(m, l3, l1+l2<<2, b+96, cL, b+64, l2, cI, je+66922, cL)
	a = m.M
	if jf < cL {
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dE != 0 {
		cM = dE
		goto bA
	}
	jg = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[108])))
	dF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dF {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dF + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	cM = bK
bA:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dG != 0 {
		cN = dG
		goto bC
	}
	jh = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < dH {
		goto bD
	}
	ji = m.G5
	*(*int32)(unsafe.Add(a, uint32(ji))) = dH + 1
bD:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dI
	cN = dI
bC:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dJ != 0 {
		cO = dJ
		goto bE
	}
	jj = m.G30
	dK = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < dK {
		goto bF
	}
	jk = m.G30
	*(*int32)(unsafe.Add(a, uint32(jk))) = dK + 1
bF:
	dL = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	cO = dL
bE:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dM != 0 {
		cP = dM
		goto bG
	}
	jl = m.G30
	dN = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < dN {
		goto bH
	}
	jm = m.G30
	*(*int32)(unsafe.Add(a, uint32(jm))) = dN + 1
bH:
	dO = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dO
	cP = dO
bG:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dP != 0 {
		cQ = dP
		goto bI
	}
	jn = m.G30
	dQ = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < dQ {
		goto bJ
	}
	jo = m.G30
	*(*int32)(unsafe.Add(a, uint32(jo))) = dQ + 1
bJ:
	dR = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dR
	cQ = dR
bI:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dS != 0 {
		cR = dS
		goto bK
	}
	jp = m.G30
	dT = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < dT {
		goto bL
	}
	jq = m.G30
	*(*int32)(unsafe.Add(a, uint32(jq))) = dT + 1
bL:
	dU = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dU
	cR = dU
bK:
	if l2 != 0 {
		B = cR
		cV = cM
		cW = cN
		cX = cO
		cY = cP
		I = cQ
		goto E
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if jr != 0 {
		B = cR
		cV = cM
		cW = cN
		cX = cO
		cY = cP
		I = cQ
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bL + 66922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL + 98896
	js = m.G10
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_Format(m, jt, bL+98279, b+32)
	a = m.M
	goto j
X:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	dD = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < dD {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = dD + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	goto W
bf:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < dC {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = dC + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cJ
	goto X
an:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < dY {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = dY + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cT
	if cS != 0 {
		d0 = cS
		goto bP
	}
	jv = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[108])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dZ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dZ + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	d0 = bO
bP:
	jw = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < d1 {
		goto bR
	}
	jx = m.G5
	*(*int32)(unsafe.Add(a, uint32(jx))) = d1 + 1
bR:
	jy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jy
	jz = m.G30
	af = *(*int32)(unsafe.Add(a, uint32(jz)))
	if af < 1073741824 {
		goto bS
	}
	jA = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jA
bT:
	d3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d3
	jB = *(*int32)(unsafe.Add(a, uint32(d3)))
	cU = jB
bU:
	jE = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jE
	if 1073741823 < cU {
		goto ao
	}
	jF = m.G30
	*(*int32)(unsafe.Add(a, uint32(jF))) = cU + 1
ao:
	aU = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	jG = m.G5
	B = aU
	cV = d0
	cW = jG
	cX = aU
	cY = aU
	I = aU
	goto E
bz:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dX {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dX + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	cS = bN
	goto an
bW:
	d4 = m.G30
	*(*int32)(unsafe.Add(a, uint32(d4))) = af + 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d4
	if af < 1073741822 {
		goto bX
	}
	jC = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jC
	goto ao
bS:
	d2 = m.G30
	*(*int32)(unsafe.Add(a, uint32(d2))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d2
	if af != 1073741823 {
		goto bW
	}
	goto bT
bX:
	jD = m.G30
	d5 = af + 3
	*(*int32)(unsafe.Add(a, uint32(jD))) = d5
	cU = d5
	goto bU
bh:
	d8 = ag + 6863
	goto bi
bj:
	d9 = 1
	goto bk
bl:
	ea = ag + 98896
	goto bm
br:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eq {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eq + 1
bY:
	er = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < er {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = er + 1
bZ:
	es = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < es {
		goto ap
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = et
	if et != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	ah = c1
	aW = c0
	eu = b + 96
	ev = 2
	goto bs
bt:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto b0
	}
	jV = m.G11
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.Env.PyErr_GivenExceptionMatches(m, eG, jW)
	a = m.M
	if jX == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eH = Fn7466(m, c2)
	a = m.M
	if eH == 0 {
		goto aa
	}
	q = eH
	goto ak
bu:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < eI {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = eI + 1
b1:
	eJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < eJ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = eJ + 1
b2:
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eK {
		goto aq
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eL
	if eL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	aj = c4
	aZ = c3
	eM = b + 96
	eN = 2
	goto bv
bw:
	eT = 0
	eU = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if eT <= eU {
		eW = eU
		goto ac
	}
	iH = 827
	iI = 0
	iJ = eT
	goto ab
ar:
	dz = 830
	dA = ak
	goto ah
af:
	fs = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[109])))
	db = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[113])))
	kk = *(*int32)(unsafe.Add(a, uint32(db)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, kj, db, kk)
	a = m.M
	if a4 == 0 {
		goto b3
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ft {
		n = a4
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ft + 1
	n = a4
as:
	ko = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[114])))
	kp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fx == 0 {
		goto b4
	}
	kq = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, c, fw)
	a = m.M
	J = kq
b5:
	if J != 0 {
		goto b6
	}
	fY = 831
	fZ = n
	f0 = 0
b7:
	ap = 0
	ce = ap
	cf = fY
	cg = ap
	ch = ap
	ci = ap
	cj = ap
	ck = fZ
	cl = f0
	cm = ap
b8:
	iv = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iv {
		bv = ce
		bw = cf
		bx = cg
		by = ch
		bz = ci
		bA = cj
		bB = cl
		bC = cm
		goto F
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iw
	if iw != 0 {
		bv = ce
		bw = cf
		bx = cg
		by = ch
		bz = ci
		bA = cj
		bB = cl
		bC = cm
		goto F
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	bv = ce
	bw = cf
	bx = cg
	by = ch
	bz = ci
	bA = cj
	bB = cl
	bC = cm
F:
	if bA == 0 {
		X = bv
		bD = bw
		Y = bx
		bE = by
		bF = bz
		bG = bB
		bH = bC
		goto G
	}
	cn = bv
	co = bw
	cp = bx
	cq = by
	cr = bz
	cs = bA
	ct = bB
	cu = bC
b9:
	ix = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ix {
		X = cn
		bD = co
		Y = cp
		bE = cq
		bF = cr
		bG = ct
		bH = cu
		goto G
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iy
	if iy != 0 {
		X = cn
		bD = co
		Y = cp
		bE = cq
		bF = cr
		bG = ct
		bH = cu
		goto G
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	X = cn
	bD = co
	Y = cp
	bE = cq
	bF = cr
	bG = ct
	bH = cu
G:
	if X == 0 {
		goto H
	}
	iz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iz {
		goto H
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iA
	if iA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	if Y == 0 {
		goto I
	}
	iB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iB {
		goto I
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iC
	if iC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	if bH == 0 {
		cv = bD
		cw = bE
		cx = bF
		cy = bG
		goto J
	}
	aP = bD
	aQ = bE
	aR = bF
	aS = bG
	aT = bH
K:
	iD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iD {
		cv = aP
		cw = aQ
		cx = aR
		cy = aS
		goto J
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iE
	if iE != 0 {
		cv = aP
		cw = aQ
		cx = aR
		cy = aS
		goto J
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	cv = aP
	cw = aQ
	cx = aR
	cy = aS
J:
	iF = m.G1
	Fn7465(m, iF+66918, cv, iF+1473)
	a = m.M
	Z = 0
	aa = f
	ab = cw
	ac = cx
	ad = h
	ae = cy
	goto f
bn:
	kc = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[115])))
	kd = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, eX, c8, kd)
	a = m.M
	if a2 == 0 {
		goto ca
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fd {
		s = a2
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fd + 1
	s = a2
at:
	kh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ki = m.G43
	if kh == ki {
		goto cb
	}
	am = 0
	a3 = s
	fk = b + 100
	fl = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	fm = 0
	fn = Fn7449(m, a3, fk, fl, fm)
	a = m.M
	if am == fm {
		goto L
	}
	fo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fo {
		goto L
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fp
	if fp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
L:
	fq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fq {
		goto au
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fr
	if fr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
au:
	if fn != 0 {
		h = fn
		goto af
	}
	dz = 830
	dA = 0
	goto ah
bo:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto cd
	}
	j7 = m.G11
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, eZ, j8)
	a = m.M
	if j9 == 0 {
		dy = ak
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	e0 = Fn7466(m, c5)
	a = m.M
	if e0 == 0 {
		dy = ak
		goto ag
	}
	r = e0
	goto ad
bp:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < e1 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = e1 + 1
ce:
	e2 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < e2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = e2 + 1
cf:
	e3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e3 {
		goto av
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e4
	if e4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	al = c7
	a1 = c6
	e5 = b + 96
	e6 = 2
	goto bq
ca:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto cg
	}
	ke = m.G11
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_GivenExceptionMatches(m, fe, kf)
	a = m.M
	if kg == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	ff = Fn7466(m, c8)
	a = m.M
	if ff == 0 {
		goto ar
	}
	s = ff
	goto at
cb:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	da = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fg {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fg + 1
ch:
	fh = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fh {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fh + 1
ci:
	fi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fi {
		goto aw
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fj
	if fj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aw:
	am = da
	a3 = c9
	fk = b + 96
	fl = 2
	goto cc
ax:
	iG = 0
	v = 831
	w = f
	x = ak
	y = iG
	z = h
	A = iG
	goto a
b3:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto cj
	}
	kl = m.G11
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, fu, km)
	a = m.M
	if kn == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	fv = Fn7466(m, db)
	a = m.M
	if fv == 0 {
		goto ax
	}
	n = fv
	goto as
b4:
	kr = m.Env.PyObject_GetAttr(m, c, fw)
	a = m.M
	J = kr
	goto b5
h:
	if bs == 0 {
		bv = bm
		bw = bn
		bx = bo
		by = bp
		bz = bq
		bA = br
		bB = bt
		bC = bu
		goto F
	}
	ce = bm
	cf = bn
	cg = bo
	ch = bp
	ci = bq
	cj = br
	ck = bs
	cl = bt
	cm = bu
	goto b8
M:
	it = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < it {
		bm = bd
		bn = be
		bo = bf
		bp = bg
		bq = bh
		br = bi
		bs = bj
		bt = bk
		bu = bl
		goto h
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iu
	if iu != 0 {
		bm = bd
		bn = be
		bo = bf
		bp = bg
		bq = bh
		br = bi
		bs = bj
		bt = bk
		bu = bl
		goto h
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bm = bd
	bn = be
	bo = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
	bu = bl
	goto h
c:
	if aF == 0 {
		bm = aG
		bn = aH
		bo = aI
		bp = aJ
		bq = aK
		br = aL
		bs = aM
		bt = aN
		bu = aO
		goto h
	}
	bc = aF
	bd = aG
	be = aH
	bf = aI
	bg = aJ
	bh = aK
	bi = aL
	bj = aM
	bk = aN
	bl = aO
	goto M
i:
	dx = 0
	ir = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ir {
		aF = ax
		aG = ay
		aH = az
		aI = aA
		aJ = aB
		aK = aC
		aL = aD
		aM = dx
		aN = d
		aO = aE
		goto c
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = is
	if is != 0 {
		aF = ax
		aG = ay
		aH = az
		aI = aA
		aJ = aB
		aK = aC
		aL = aD
		aM = dx
		aN = d
		aO = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aF = ax
	aG = ay
	aH = az
	aI = aA
	aJ = aB
	aK = aC
	aL = aD
	aM = dx
	aN = d
	aO = aE
	goto c
ck:
	f1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f1 {
		goto ay
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f2
	if f2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ay:
	f3 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[109])))
	dg = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[116])))
	kz = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, ky, dg, kz)
	a = m.M
	if a5 == 0 {
		goto cl
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f4 {
		k = a5
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = f4 + 1
	k = a5
az:
	kD = m.G31
	if I == kD {
		goto aA
	}
	kE = m.G30
	if I == kE {
		goto aA
	}
	kF = m.G5
	if I != kF {
		goto cm
	}
aA:
	kG = m.G31
	f9 = base.B2i32(I == kG)
cn:
	if f9 == 0 {
		goto co
	}
	kH = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[114])))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if gb == 0 {
		goto cp
	}
	kJ = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, c, ga)
	a = m.M
	O = kJ
cq:
	if O != 0 {
		goto cr
	}
	gc = 0
	cb = 835
	cc = gc
	cd = gc
N:
	ik = 0
	il = cb
	im = cc
	in = cd
cs:
	io = 0
	cn = ik
	co = il
	cp = im
	cq = io
	cr = io
	cs = k
	ct = d
	cu = in
	goto b9
b6:
	ks = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kt = m.G43
	if ks == kt {
		goto ct
	}
	K = 0
	fC = b + 100
	fD = -2147483647
	an = n
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	ku = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[117])))
	if L == 0 {
		fN = K
		fO = J
		fP = an
		goto cv
	}
	fE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fE {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fE + 1
cw:
	d = m.Env.PyObject_Vectorcall(m, an, fC, fD, L)
	a = m.M
	if K == 0 {
		goto O
	}
	fF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fF {
		goto O
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fG
	if fG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	fH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fH {
		goto aB
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fI
	if fI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	fJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fJ {
		goto aC
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fK
	if fK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aC:
	fL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fL {
		goto aD
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fM
	if fM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aD:
	if d != 0 {
		goto cx
	}
	de = 0
	fN = de
	fO = de
	fP = de
cv:
	ao = 0
	aF = fN
	aG = fO
	aH = 831
	aI = ao
	aJ = ao
	aK = ao
	aL = ao
	aM = fP
	aN = ao
	aO = ao
	goto c
ct:
	dc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fy {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fy + 1
cy:
	fz = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < fz {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = fz + 1
cz:
	fA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fA {
		goto aE
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fB
	if fB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aE:
	K = dd
	fC = b + 96
	fD = 2
	an = dc
	goto cu
cx:
	fQ = 0
	fR = 832
	fS = m.Env.PyObject_Size(m, d)
	a = m.M
	if fS == -1 {
		v = fR
		w = f
		x = fQ
		y = 0
		z = h
		A = d
		goto a
	}
	j = m.Env.PyLong_FromSsize_t(m, fS)
	a = m.M
	if j == 0 {
		v = fR
		w = f
		x = fQ
		y = 0
		z = h
		A = d
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kw = m.G17
	if kv != kw {
		goto cA
	}
	fT = *(*int32)(unsafe.Add(a, uint32(j)))
	if fT <= 1073741823 {
		goto cB
	}
	C = j
P:
	fX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if fX != -1 {
		goto ck
	}
	fY = 832
	fZ = C
	f0 = d
	goto b7
aF:
	if 1073741823 < df {
		C = bV
		goto P
	}
	fW = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fW
	if fW != 0 {
		C = bV
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	C = bV
	goto P
cA:
	fV = m.Env.PyObject_Str(m, j)
	a = m.M
	if fV != 0 {
		goto cC
	}
	N = 0
	aw = j
	ax = N
	ay = N
	az = 832
	aA = N
	aB = N
	aC = N
	aD = N
	aE = N
	goto i
cB:
	fU = fT + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = fU
	df = fU
	bV = j
	goto aF
cC:
	kx = *(*int32)(unsafe.Add(a, uint32(j)))
	df = kx
	bV = fV
	goto aF
aG:
	iq = 0
	v = 833
	w = f
	x = iq
	y = iq
	z = h
	A = d
	goto a
cl:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto cD
	}
	kA = m.G11
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_GivenExceptionMatches(m, f5, kB)
	a = m.M
	if kC == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	f6 = Fn7466(m, dg)
	a = m.M
	if f6 == 0 {
		goto aG
	}
	k = f6
	goto az
aH:
	av = 0
	bc = ip
	bd = av
	be = 835
	bf = av
	bg = av
	bh = av
	bi = k
	bj = av
	bk = d
	bl = av
	goto M
cm:
	f7 = 0
	f8 = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if f7 <= f8 {
		f9 = f8
		goto cn
	}
	cb = 835
	cc = 0
	cd = f7
	goto N
aI:
	cb = gg
	cc = 0
	cd = gf
	goto N
Q:
	aq = m.Env.PyLong_FromSsize_t(m, fX+4)
	a = m.M
	if aq != 0 {
		goto cE
	}
	gt = 0
	ik = E
	il = 836
	im = gt
	in = gt
	goto cs
co:
	kO = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[118])))
	gs = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gs {
		E = dj
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gs + 1
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[118])))
	E = kQ
	goto Q
cp:
	kK = m.Env.PyObject_GetAttr(m, c, ga)
	a = m.M
	O = kK
	goto cq
cr:
	dh = m.Env.PyObject_Size(m, O)
	a = m.M
	if dh == -1 {
		ip = O
		goto aH
	}
	gd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gd {
		goto aJ
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ge
	if ge != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aJ:
	gf = 0
	gg = 835
	gh = 10001
	if gh < dh {
		goto cF
	}
	gi = gh
cG:
	l = m.Env.PyLong_FromSsize_t(m, gi+-2)
	a = m.M
	if l == 0 {
		goto aI
	}
	kL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kM = m.G17
	if kL != kM {
		goto cH
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l)))
	if gj <= 1073741823 {
		goto cI
	}
	D = l
R:
	gn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if gn == -1 {
		cb = gg
		cc = D
		cd = gf
		goto N
	}
	gp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gp {
		goto aK
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gq
	if gq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aK:
	gr = m.Env.PyLong_FromSsize_t(m, gn)
	a = m.M
	if gr == 0 {
		goto aI
	}
	E = gr
	goto Q
cF:
	gi = dh
	goto cG
aL:
	if 1073741823 < di {
		D = bW
		goto R
	}
	gm = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gm
	if gm != 0 {
		D = bW
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = bW
	goto R
cH:
	gl = m.Env.PyObject_Str(m, l)
	a = m.M
	if gl == 0 {
		ip = l
		goto aH
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l)))
	di = kN
	bW = gl
	goto aL
cI:
	gk = gj + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = gk
	di = gk
	bW = l
	goto aL
cE:
	kR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kS = m.G43
	if kR == kS {
		goto cJ
	}
	P = 0
	gy = -2147483648
	gz = b + 96 | 4
	ar = k
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	kT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[119])))
	if Q == 0 {
		gL = P
		gM = E
		gN = aq
		gO = ar
		goto cL
	}
	gA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gA {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = gA + 1
cM:
	e = m.Env.PyObject_Vectorcall(m, ar, gz, gy, Q)
	a = m.M
	if P == 0 {
		goto S
	}
	gB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gB {
		goto S
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gC
	if gC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	gD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gD {
		goto aM
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gE
	if gE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aM:
	gF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gF {
		goto aN
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gG
	if gG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aN:
	gH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gH {
		goto aO
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gI
	if gI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aO:
	gJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gJ {
		goto aP
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gK
	if gK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aP:
	if e != 0 {
		goto cN
	}
	bX = 0
	gL = bX
	gM = bX
	gN = bX
	gO = bX
cL:
	bY = 0
	b2 = gL
	b3 = bY
	b4 = gM
	b5 = 833
	b6 = gN
	b7 = bY
	b8 = bY
	b9 = gO
	ca = bY
aQ:
	if b2 != 0 {
		aw = b2
		ax = b3
		ay = b4
		az = b5
		aA = b6
		aB = b7
		aC = b8
		aD = b9
		aE = ca
		goto i
	}
	aF = b3
	aG = b4
	aH = b5
	aI = b6
	aJ = b7
	aK = b8
	aL = b9
	aM = 0
	aN = d
	aO = ca
	goto c
cJ:
	dk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gu {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gu + 1
cO:
	gv = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gv {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = gv + 1
cP:
	gw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gw {
		goto aR
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gx
	if gx != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aR:
	P = dl
	gy = 1
	gz = b + 96
	ar = dk
	goto cK
aS:
	v = 839
	w = f
	x = 0
	y = e
	z = h
	A = d
	goto a
aT:
	dw = 0
	bc = o
	bd = ih
	be = ii
	bf = ij
	bg = dw
	bh = e
	bi = dw
	bj = dw
	bk = d
	bl = 0
	goto M
cQ:
	ib = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ib {
		goto aU
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ic
	if ic != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aU:
	id = m.G5
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < ie {
		Z = id
		aa = f
		ab = i
		ac = e
		ad = h
		ae = d
		goto f
	}
	ig = m.G5
	*(*int32)(unsafe.Add(a, uint32(ig))) = ie + 1
	Z = ig
	aa = f
	ab = i
	ac = e
	ad = h
	ae = d
	goto f
cN:
	gP = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[109])))
	dm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[120])))
	kV = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, kU, dm, kV)
	a = m.M
	if a6 == 0 {
		goto cR
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gQ {
		o = a6
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gQ + 1
	o = a6
aV:
	kZ = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[121])))
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if gU == 0 {
		goto cS
	}
	k1 = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, c, gT)
	a = m.M
	t = k1
cT:
	if t != 0 {
		goto cU
	}
	gX = 839
	gY = 0
cV:
	ih = 0
	ii = gX
	ij = gY
	goto aT
cR:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto cW
	}
	kW = m.G11
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_GivenExceptionMatches(m, gR, kX)
	a = m.M
	if kY == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	gS = Fn7466(m, dm)
	a = m.M
	if gS == 0 {
		goto aS
	}
	o = gS
	goto aV
cS:
	k2 = m.Env.PyObject_GetAttr(m, c, gT)
	a = m.M
	t = k2
	goto cT
cX:
	k7 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[122])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(k8)+72))
	if g0 == 0 {
		goto cY
	}
	k9 = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, c, gZ)
	a = m.M
	R = k9
cZ:
	if R != 0 {
		goto c0
	}
	ih = F
	ii = 841
	ij = t
	goto aT
cU:
	k3 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[123])))
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(k4)+72))
	if gW == 0 {
		goto c1
	}
	k5 = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, c, gV)
	a = m.M
	F = k5
c2:
	if F != 0 {
		goto cX
	}
	gX = 840
	gY = t
	goto cV
c1:
	k6 = m.Env.PyObject_GetAttr(m, c, gV)
	a = m.M
	F = k6
	goto c2
cY:
	la = m.Env.PyObject_GetAttr(m, c, gZ)
	a = m.M
	R = la
	goto cZ
c0:
	lb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lc = m.G43
	if lb == lc {
		goto c3
	}
	as = o
	g5 = -2147483648
	g6 = b + 96 | 4
	S = 0
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	ld = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[124])))
	if T == 0 {
		hk = R
		hl = as
		hm = F
		hn = t
		ho = S
		goto c5
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g7 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = g7 + 1
c6:
	i = m.Env.PyObject_Vectorcall(m, as, g6, g5, T)
	a = m.M
	if S == 0 {
		goto T
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g8 {
		goto T
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g9
	if g9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	ha = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ha {
		goto aW
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hb
	if hb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	hc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hc {
		goto aX
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hd
	if hd != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aX:
	he = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < he {
		goto aY
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hf
	if hf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	hg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hg {
		goto aZ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hh
	if hh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aZ:
	hi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hi {
		goto a0
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hj
	if hj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a0:
	if i != 0 {
		goto c7
	}
	a7 = 0
	hk = a7
	hl = a7
	hm = a7
	hn = a7
	ho = a7
c5:
	hp = 0
	b2 = hk
	b3 = hl
	b4 = hm
	b5 = 839
	b6 = hn
	b7 = hp
	b8 = e
	b9 = ho
	ca = hp
	goto aQ
c3:
	dn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	do = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < g1 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = g1 + 1
c8:
	g2 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < g2 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = g2 + 1
c9:
	g3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g3 {
		goto a1
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g4
	if g4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a1:
	as = dn
	g5 = 1
	g6 = b + 96
	S = do
	goto c4
c7:
	hq = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[109])))
	dp = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[125])))
	lf = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, le, dp, lf)
	a = m.M
	if a8 == 0 {
		goto da
	}
	hr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hr {
		g = a8
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = hr + 1
	g = a8
a2:
	hu = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[109])))
	dq = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[126])))
	lk = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lj, dq, lk)
	a = m.M
	if a9 == 0 {
		goto db
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hv {
		u = a9
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hv + 1
	u = a9
a3:
	lo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lp = m.G43
	if lo == lp {
		goto dc
	}
	hC = b + 100
	at = 0
	ba = u
	hD = -2147483646
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	hE = 0
	G = Fn7449(m, ba, hC, hD, hE)
	a = m.M
	if at == hE {
		goto U
	}
	hF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hF {
		goto U
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hG
	if hG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	hH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hH {
		goto a4
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hI
	if hI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a4:
	if G != 0 {
		goto de
	}
	aP = 843
	aQ = i
	aR = e
	aS = d
	aT = g
	goto K
da:
	hs = m.Env.PyErr_Occurred(m)
	a = m.M
	if hs == 0 {
		goto a5
	}
	lg = m.G11
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_GivenExceptionMatches(m, hs, lh)
	a = m.M
	if li != 0 {
		goto df
	}
	v = 843
	w = f
	x = i
	y = e
	z = h
	A = d
	goto a
a5:
	ht = Fn7466(m, dp)
	a = m.M
	if ht != 0 {
		g = ht
		goto a2
	}
	v = 843
	w = f
	x = i
	y = e
	z = h
	A = d
	goto a
df:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
db:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto a6
	}
	ll = m.G11
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, hw, lm)
	a = m.M
	if ln != 0 {
		goto dg
	}
	aP = 843
	aQ = i
	aR = e
	aS = d
	aT = g
	goto K
a6:
	hx = Fn7466(m, dq)
	a = m.M
	if hx != 0 {
		u = hx
		goto a3
	}
	aP = 843
	aQ = i
	aR = e
	aS = d
	aT = g
	goto K
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
dc:
	dr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hy {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = hy + 1
dh:
	hz = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hz {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = hz + 1
di:
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hA {
		goto a7
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hB
	if hB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a7:
	hC = b + 96
	at = ds
	ba = dr
	hD = 3
	goto dd
de:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hJ {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hJ + 1
dj:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	U = m.Env.PyObject_VectorcallMethod(m, lr, b+96, int32(-2147483647), bZ)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hK {
		goto a8
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hL
	if hL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a8:
	if U == 0 {
		dt = 0
		aw = G
		ax = bZ
		ay = dt
		az = 844
		aA = dt
		aB = i
		aC = e
		aD = dt
		aE = g
		goto i
	}
	ls = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[114])))
	lt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if hN == 0 {
		goto dk
	}
	lu = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, c, hM)
	a = m.M
	V = lu
dl:
	if V != 0 {
		goto dm
	}
	hO = 0
	aw = G
	ax = bZ
	ay = hO
	az = 845
	aA = U
	aB = i
	aC = e
	aD = hO
	aE = g
	goto i
dk:
	lv = m.Env.PyObject_GetAttr(m, c, hM)
	a = m.M
	V = lv
	goto dl
dm:
	lw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lx = m.G43
	if lw == lx {
		goto dn
	}
	hT = b + 96 | 4
	b0 = 0
	hU = -2147483645
	au = g
do:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b0
	ly = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[128])))
	if W == 0 {
		h6 = G
		h7 = b0
		h8 = V
		h9 = U
		ia = au
		goto dp
	}
	hV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hV {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = hV + 1
dq:
	b1 = m.Env.PyObject_Vectorcall(m, au, hT, hU, W)
	a = m.M
	Fn7424(m, b0)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hW {
		goto a9
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hX
	if hX != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a9:
	hY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hY {
		goto ba
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hZ
	if hZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ba:
	h0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h0 {
		goto bb
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h1
	if h1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bb:
	h2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h2 {
		goto bc
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h3
	if h3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bc:
	h4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h4 {
		goto bd
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h5
	if h5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bd:
	if b1 != 0 {
		goto cQ
	}
	bb = 0
	h6 = bb
	h7 = bb
	h8 = bb
	h9 = bb
	ia = bb
dp:
	b2 = h6
	b3 = h7
	b4 = h8
	b5 = 843
	b6 = h9
	b7 = i
	b8 = e
	b9 = 0
	ca = ia
	goto aQ
dn:
	du = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hP {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hP + 1
dr:
	hQ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hQ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hQ + 1
ds:
	hR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hR {
		goto be
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hS
	if hS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
be:
	hT = b + 96
	b0 = dv
	hU = 4
	au = du
	goto do
}
func Fn7786(m *base.Module, l0 int32) int32 {
	a := m.M
	var g4, d, g5, cn, g6, g7, g8, co, cp, bb, bp, cq, cr, cs, ct, cu int32
	var cv, bq, g9, ha, hb, hc, br, cw, bs, cx, hd, cy, bt, he, cz, hf int32
	var cA, cB, cC, cD, cE, cF, cG, bu, l, aM, cH, cI, bv, hg, hh, ag int32
	var bc, J, hi, hj, cJ, cK, hk, cL, cM, bw, aN, hl, hm, bx, bd, by int32
	var bz, be, bf, bA, bB, bg, bC, hn, ho, cN, cO, bh, hp, bi, cP, cQ int32
	var hq, cR, cS, bD, bj, cT, cU, cV, bE, bF, cW, cX, cY, cZ, c0, bG int32
	var c1, hr, hs, ht, c2, ah, hu, c3, bk, hv, c4, hw, c5, hx, c6, hy int32
	var hz, c7, aO, c8, c9, da, db, hA, hB, dc, hC, hD, bH, hE, dd, hF int32
	var hG, hH, bI, hI, hJ, hK, hL, bJ, hM, hN, de, hO, hP, hQ, hR, hS int32
	var hT, hU, r, hV, bK, hW, hX, ai, df, hY, hZ, h0, dg, dh, bL, h1 int32
	var h2, aj, di, h3, h4, h5, dj, dk, bM, h6, h7, ak, dl, h8, h9, ia int32
	var dm, dn, bl, ib, ic, al, do, id, ie, ig, dp, dq, bN, ih, ii, ij int32
	var s, dr, ds, bm, dt, am, du, ik, il, im, dv, dw, an, dx, in, io int32
	var ip, dy, dz, dA, dB, dC, iq, ir, K, dD, is, dE, ao, dF, it, iu int32
	var iv, dG, dH, dI, dJ, z, iw, ix, iy, iz, iA, iB, iC, iD, ap, dK int32
	var dL, iE, iF, iG, dM, dN, iH, iI, A, iJ, dO, iK, dP, iL, iM, t int32
	var dQ, dR, dS, bO, iN, iO, B, iP, dT, iQ, dU, iR, iS, aq, dV, dW int32
	var dX, iT, iU, C, dY, dZ, iV, d0, iW, d1, iX, iY, L, d2, d3, d4 int32
	var aP, iZ, i0, i1, i2, ar, bP, i3, as, d5, d6, d7, d8, d9, ea, eb int32
	var ec, i4, i5, i6, ed, ee, aQ, i7, i8, i9, ja, N, jb, aR, ef, jc int32
	var jd, je, eg, eh, jf, j, ei, bn, k, ej, ek, n, bQ, el, em, jg int32
	var i, en, eo, jh, ji, ep, eq, bR, bS, jj, jk, D, jl, er, jm, es int32
	var jn, jo, at, et, eu, ev, jp, jq, au, ew, ex, jr, js, u, ey, ez int32
	var bT, bU, jt, ju, E, jv, eA, jw, eB, jx, jy, av, eC, eD, eE, jz int32
	var jA, aw, eF, eG, O, eH, eI, eJ, eK, jB, jC, jD, eL, jE, jF, eM int32
	var eN, eO, eP, eQ, aS, jG, jH, jI, jJ, F, jK, jL, jM, jN, eR, jO int32
	var jP, eS, eT, eU, eV, eW, jQ, jR, P, jS, eX, eY, jT, jU, jV, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, jW, jX, aT, ax, e8, e9, fa, fb int32
	var jY, jZ, j0, fc, fd, j1, j2, ay, fe, j3, j4, j5, ff, fg, aU, j6 int32
	var j7, j8, j9, Q, ka, fh, fi, kb, kc, kd, fj, fk, aV, ke, kf, kg int32
	var kh, R, ki, fl, fm, kj, kk, kl, fn, fo, aW, km, kn, ko, kp, S int32
	var kq, fp, fq, kr, ks, kt, fr, fs, aX, ku, kv, kw, kx, T, ky, ft int32
	var fu, kz, kA, kB, fv, fw, aY, kC, kD, kE, kF, U, kG, bV, fx, kH int32
	var kI, kJ, fy, fz, o, bW, kK, kL, az, fA, kM, kN, kO, fB, fC, kP int32
	var kQ, aA, fD, fE, kR, kS, kT, fF, fG, fH, fI, kU, kV, kW, fJ, fK int32
	var aZ, kX, kY, kZ, k0, V, k1, bX, fL, k2, k3, k4, fM, fN, p, bY int32
	var k5, k6, aB, fO, k7, k8, k9, fP, fQ, la, lb, aC, fR, fS, lc, ld int32
	var le, fT, fU, bZ, fV, lf, lg, lh, fW, fX, q, b0, li, lj, aD, fY int32
	var lk, ll, lm, fZ, f0, ln, lo, aE, f1, f2, lp, lq, lr, f3, f4, f5 int32
	var f6, ls, lt, lu, f7, f8, a0, lv, lw, lx, ly, G, lz, lA, b1, f9 int32
	var ga, gb, lB, lC, lD, gc, gd, aF, ge, gf, lE, lF, lG, gg, gh, b2 int32
	var b3, b4, e, f, g, h, b5, gi, a1, a2, a3, b6, b7, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, b8, b9, ca, cb int32
	var cc, v, w, x, gz, gA, gB, gC, gD, gE, gF, W, H, X, Y, y int32
	var Z, aa, gG, gH, gI, gJ, a4, aG, aH, aI, aJ, aK, I, aL, gK, gL int32
	var cd, ce, cf, cg, ch, ci, a5, a6, a7, a8, a9, ba, gM, gN, ab, ac int32
	var ad, ae, af, gO, gP, gQ, gR, gS, gT, gU, gV, gW, lH, lI, lJ, cj int32
	var ck, gX, gY, b, c, lK, gZ, lL, lM, cl, g0, bo, lN, g1, g2, lO int32
	var lP, lQ, lR, lS, lT, g3, cm int32
	_, _, _, _, _, _, _, _, _, _, _, _ = hd, i3, jb, jK, jS, ka, ki, kq, ky, kG, k1, lz
	g4 = m.G0
	d = g4 - 256
	m.G0 = d
	g5 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[129])))
	if cn == 0 {
		goto aJ
	}
	if cn != l0 {
		goto aK
	}
	cm = 0
r:
	m.G0 = d + 256
	return cm
aJ:
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < co {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = co + 1
aL:
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[129]))) = l0
	bb = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[130]))) = bb
	bp = 0
	if bb != 0 {
		goto aM
	}
	b = bp
	c = 1
a:
	lK = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[129])))
	if gZ == 0 {
		goto aN
	}
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[130])))
	if b^1|base.B2i32(lM == 0) != 0 {
		bo = gZ
		goto aO
	}
	cl = m.G1
	Fn7806(m, cl+24110, c, cl+1614)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[129])))
	if g0 == 0 {
		goto e
	}
	bo = g0
aO:
	lN = m.G1
	*(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[129]))) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g1 {
		goto e
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g2
	if g2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
e:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[129])))
	if lT != 0 {
		goto aP
	}
	g3 = -1
aQ:
	cm = g3
	goto r
aK:
	g6 = m.G1
	g7 = m.G6
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetString(m, g8, g6+95845)
	a = m.M
	cm = -1
	goto r
aM:
	cq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cq {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cq + 1
aR:
	cr = m.G1
	cs = m.Env.PyImport_AddModuleRef(m, cr+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[131]))) = cs
	if cs == 0 {
		b = bp
		c = 1
		goto a
	}
	ct = m.G1
	cu = m.Env.PyImport_AddModuleRef(m, ct+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[132]))) = cu
	if cu == 0 {
		b = bp
		c = 1
		goto a
	}
	cv = 0
	bq = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[129])))
	ha = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[131])))
	hb = m.Env.PyObject_SetAttrString(m, g9, bq+83040, ha)
	a = m.M
	if !(cv <= hb) {
		b = cv
		c = 1
		goto a
	}
	hc = m.G7
	br = *(*int32)(unsafe.Add(a, uint32(hc)))
	if br&-65536 == 51314688 {
		goto aS
	}
	cw = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(br) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(br)>>(uint(cw)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bs + 24115
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bs + 50801
	cx = d + 48
	hd = m.Env.PyOS_snprintf(m, cx, int32(200), bs+74492, d+cw)
	a = m.M
	cy = 1
	bt = 0
	he = m.Env.PyErr_WarnEx(m, bt, cx, cy)
	a = m.M
	if he < bt {
		b = bt
		c = cy
		goto a
	}
aS:
	cz = 0
	hf = m.G1
	cA = m.Env.PyTuple_New(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[133]))) = cA
	if cA == 0 {
		b = cz
		c = 1
		goto a
	}
	cB = 0
	cC = m.G1
	cD = m.Env.PyBytes_FromStringAndSize(m, cC+98896, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[134]))) = cD
	if cD == 0 {
		b = cB
		c = 1
		goto a
	}
	cE = 0
	cF = m.G1
	cG = m.Env.PyUnicode_FromStringAndSize(m, cF+98896, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[135]))) = cG
	if cG == 0 {
		b = cE
		c = 1
		goto a
	}
	bu = 0
	l = m.Env.PyBytes_FromStringAndSize(m, bu, int32(1842))
	a = m.M
	if l == bu {
		b = bu
		c = 1
		goto a
	}
	aM = l + 16
	cH = 0
	cI = cH
	bv = cH
aT:
	hg = m.G1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg+484464+bv))))
	ag = cI
	bc = hh | 65280
	J = bv + 1
aU:
	if bc&1 == 0 {
		goto aV
	}
	hi = m.G1
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi+484464+J))))
	*(*uint8)(unsafe.Add(a, uint32(aM+ag))) = uint8(hj)
	cJ = 1
	be = ag + cJ
	bf = J + cJ
aW:
	if 1842 <= uint32(be) {
		goto aX
	}
	if bc&512 == 0 {
		cI = be
		bv = bf
		goto aT
	}
	ag = be
	bc = int32(uint32(bc) >> 1)
	J = bf
	goto aU
aX:
	if bf != 1512 {
		goto aY
	}
	bA = 0
	bB = bA
	bg = bA
	bC = bA
aZ:
	hn = m.G1
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn+483904+bg))))
	cN = ho & 63
	cO = 0
	bh = m.Env.PyUnicode_DecodeUTF8(m, aM+bB, cN, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bh
	if bh == cO {
		bi = bh
		goto s
	}
	if uint32(bC) < 17 {
		bi = bh
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bi = hp
s:
	if bi != 0 {
		goto a0
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	b = 0
	c = 1
	goto a
aV:
	cK = J + 2
	hk = m.G1
	cL = hk + 484464 + J
	cM = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	bw = cM & 255
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cL+1))))
	if cM <= -1 {
		goto a1
	}
	bx = cK
	bd = aN
	by = bw
u:
	bz = bd + 3
	if bz == 0 {
		goto a2
	}
	base.MemoryCopy(m, aM+ag, aM+(ag-(by+bd))+-3, bz)
a2:
	be = bz + ag
	bf = bx
	goto aW
a1:
	if !(base.I32_extend8_s(aN) < 0) {
		bx = cK
		bd = aN & 31
		by = aN<<2&384 + bw
		goto u
	}
	hl = m.G1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl+484464+J+2))))
	bx = J + 3
	bd = hm
	by = aN<<7&16256 + bw
	goto u
aY:
	lH = m.G1
	lI = m.G6
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+73750)
	a = m.M
	cj = 0
	ck = 1
	gX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gX {
		b = cj
		c = ck
		goto a
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gY
	if gY != 0 {
		b = cj
		c = ck
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = cj
	c = ck
	goto a
a3:
	bD = cR
	bj = -76
a4:
	cT = m.G1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+484384+bj+76))))
	cV = m.Env.PyBytes_FromStringAndSize(m, aM+bD, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT+834948+bj+720))) = cV
	if cV != 0 {
		goto a5
	}
	bE = 0
	bF = 1
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cW {
		b = bE
		c = bF
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cX
	if cX != 0 {
		b = bE
		c = bF
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = bE
	c = bF
	goto a
a0:
	hq = m.G1
	*(*int32)(unsafe.Add(a, uint32(hq+834948+bg+168))) = bi
	cR = bB + cN
	cS = bC + 1
	if cS != 119 {
		bB = cR
		bg = bg + 4
		bC = cS
		goto aZ
	}
	goto a3
a6:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	bG = 168
a7:
	c1 = 1
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr+834948+bG)))
	ht = m.Env.PyObject_Hash(m, hs)
	a = m.M
	if ht == -1 {
		goto a8
	}
	c2 = bG + 4
	if c2 != 720 {
		bG = c2
		goto a7
	}
	ah = 0
	hu = m.G1
	c3 = m.Env.PyLong_FromLong(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[136]))) = c3
	if c3 == ah {
		b = ah
		c = c1
		goto a
	}
	bk = 1
	hv = m.G1
	c4 = m.Env.PyLong_FromLong(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[137]))) = c4
	if c4 == 0 {
		b = ah
		c = bk
		goto a
	}
	hw = m.G1
	c5 = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[138]))) = c5
	if c5 == 0 {
		b = ah
		c = bk
		goto a
	}
	hx = m.G1
	c6 = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[139]))) = c6
	if c6 == 0 {
		b = ah
		c = bk
		goto a
	}
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto c
	}
	hz = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	c7 = 1
	aO = m.Env.PyTuple_Pack(m, c7, d)
	a = m.M
	if aO == 0 {
		goto a9
	}
	c8 = m.G1
	c9 = Fn7787(m, 0, c8+736768, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[140]))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < da {
		dc = c9
		goto ba
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = db
	if db != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bb:
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[140])))
	dc = hB
ba:
	if dc != 0 {
		goto w
	}
a9:
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto w
	}
	b = 1
	c = c7
	goto a
a5:
	cY = bj + 4
	if cY != 0 {
		bD = bD + cU
		bj = cY
		goto a4
	}
	goto a6
c:
	gW = 1
	b = gW
	c = gW
	goto a
i:
	if ac == 0 {
		goto j
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gO {
		goto j
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gP
	if gP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	if af == 0 {
		goto k
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gQ {
		goto k
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gR
	if gR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	if ad == 0 {
		goto l
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gS {
		goto l
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gT
	if gT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	if ae == 0 {
		b = r
		c = ab
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gU {
		b = r
		c = ab
		goto a
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gV
	if gV != 0 {
		b = r
		c = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	b = r
	c = ab
	goto a
m:
	gM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gM {
		ab = a5
		ac = a6
		ad = a7
		ae = a9
		af = ba
		goto i
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gN
	if gN != 0 {
		ab = a5
		ac = a6
		ad = a7
		ae = a9
		af = ba
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	ab = a5
	ac = a6
	ad = a7
	ae = a9
	af = ba
	goto i
x:
	if cg == 0 {
		ab = cd
		ac = ce
		ad = cf
		ae = ch
		af = ci
		goto i
	}
	a5 = cd
	a6 = ce
	a7 = cf
	a8 = cg
	a9 = ch
	ba = ci
	goto m
f:
	gK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gK {
		goto y
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gL
	if gL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	cd = aG
	ce = aH
	cf = aI
	cg = aJ
	ch = aK
	ci = aL
	goto x
g:
	gG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gG {
		goto z
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gH
	if gH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	if y == 0 {
		goto n
	}
	gI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gI {
		goto n
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gJ
	if gJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	a4 = 0
	if Z == a4 {
		cd = W
		ce = a4
		cf = X
		cg = Y
		ch = a4
		ci = aa
		goto x
	}
	aG = W
	aH = a4
	aI = X
	aJ = Y
	aK = a4
	I = Z
	aL = aa
	goto f
A:
	gF = 0
	W = gA
	H = gB
	X = gC
	Y = gD
	y = gF
	Z = gF
	aa = gE
	goto g
d:
	gz = 0
	gA = v
	gB = w
	gC = x
	gD = gz
	gE = gz
	goto A
o:
	cc = 0
	W = b8
	H = b9
	X = ca
	Y = cc
	y = cb
	Z = cc
	aa = cc
	goto g
B:
	v = gx
	w = gy
	x = 0
	goto d
C:
	b = 1
	c = 64
	goto a
D:
	gw = 0
	a5 = 64
	a6 = gu
	a7 = gw
	a8 = t
	a9 = gw
	ba = gv
	goto m
E:
	gu = gt
	gv = 0
	goto D
F:
	W = gq
	H = gr
	X = i
	Y = n
	y = 0
	Z = k
	aa = gs
	goto g
G:
	gp = 0
	aG = gj
	aH = gp
	aI = gk
	aJ = gl
	aK = gm
	I = gn
	aL = gp
	goto f
p:
	gj = b6
	gk = i
	gl = n
	gm = b7
	gn = k
	goto G
h:
	aG = a1
	aH = 0
	aI = i
	aJ = n
	aK = a2
	I = k
	aL = a3
	goto f
H:
	b6 = gi
	b7 = 0
	goto p
b:
	b5 = 0
	aG = e
	aH = b5
	aI = f
	aJ = b5
	aK = g
	I = h
	aL = b5
	goto f
q:
	e = b2
	f = 0
	g = b3
	h = b4
	goto b
a8:
	b = 0
	c = c1
	goto a
w:
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD != 0 {
		goto c
	}
	bH = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[140])))
	dd = Fn7787(m, hE, bH+736856, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[141]))) = dd
	if dd != 0 {
		goto bc
	}
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF != 0 {
		goto c
	}
bc:
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[142])))
	if hH == 0 {
		goto bd
	}
	bI = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[129])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[143])))
	hK = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[144])))
	hL = m.Env.PyObject_SetAttr(m, hI, hJ, hK)
	a = m.M
	if hL < 0 {
		goto c
	}
bd:
	bJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bJ == 0 {
		goto c
	}
	hM = m.G1
	hN = m.Env.PyDict_GetItemString(m, bJ, hM+24115)
	a = m.M
	if hN != 0 {
		goto be
	}
	de = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[129])))
	hP = m.Env.PyDict_SetItemString(m, bJ, de+24115, hO)
	a = m.M
	if hP < 0 {
		goto c
	}
be:
	hQ = Fn7788(m)
	a = m.M
	if hQ < 0 {
		goto c
	}
	hR = Fn7789(m)
	a = m.M
	if hR < 0 {
		goto c
	}
	hS = Fn7790(m)
	a = m.M
	if hS < 0 {
		goto c
	}
	hT = Fn7791(m)
	a = m.M
	if hT < 0 {
		goto c
	}
	hU = Fn7792(m)
	a = m.M
	if hU < 0 {
		goto c
	}
	r = 1
	hV = Fn7793(m)
	a = m.M
	if !(0 <= hV) {
		b = r
		c = 1
		goto a
	}
	bK = 0
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[145])))
	ai = Fn7794(m, hX, bK, bK)
	a = m.M
	if ai == 0 {
		b = r
		c = 42
		goto a
	}
	df = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[130])))
	hZ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[145])))
	h0 = m.Env.PyDict_SetItem(m, hY, hZ, ai)
	a = m.M
	if !(0 <= h0) {
		v = 42
		w = ai
		x = bK
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dg {
		goto I
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dh
	if dh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	bL = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[146])))
	aj = Fn7794(m, h2, bL, bL)
	a = m.M
	if aj == 0 {
		b = r
		c = 43
		goto a
	}
	di = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[130])))
	h4 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[146])))
	h5 = m.Env.PyDict_SetItem(m, h3, h4, aj)
	a = m.M
	if !(0 <= h5) {
		v = 43
		w = aj
		x = bL
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dj {
		goto J
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dk
	if dk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	bM = 0
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[147])))
	ak = Fn7794(m, h7, bM, bM)
	a = m.M
	if ak == 0 {
		b = r
		c = 44
		goto a
	}
	dl = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[130])))
	h9 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[147])))
	ia = m.Env.PyDict_SetItem(m, h8, h9, ak)
	a = m.M
	if !(0 <= ia) {
		v = 44
		w = ak
		x = bM
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto K
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn
	if dn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	bl = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[148])))
	al = Fn7794(m, ic, bl, bl)
	a = m.M
	if al == 0 {
		b = r
		c = 45
		goto a
	}
	do = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[130])))
	ie = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[148])))
	ig = m.Env.PyDict_SetItem(m, id, ie, al)
	a = m.M
	if !(0 <= ig) {
		v = 45
		w = al
		x = bl
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dp {
		goto L
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dq
	if dq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	bN = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[151])))
	s = Fn7794(m, ij, d+48, 2)
	a = m.M
	if s == 0 {
		b = r
		c = 46
		goto a
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[150])))
	bm = 46
	dt = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[149])))
	am = Fn7795(m, s, dt)
	a = m.M
	if am == 0 {
		v = bm
		w = s
		x = bl
		goto d
	}
	du = 0
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[130])))
	im = m.Env.PyDict_SetItem(m, il, dt, am)
	a = m.M
	if im < du {
		b8 = bm
		b9 = s
		ca = du
		cb = am
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		goto M
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	if dw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
M:
	an = Fn7795(m, s, ds)
	a = m.M
	if an == 0 {
		gx = bm
		gy = s
		goto B
	}
	dx = 0
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[130])))
	ip = m.Env.PyDict_SetItem(m, io, ds, an)
	a = m.M
	if ip < dx {
		b8 = bm
		b9 = s
		ca = dx
		cb = an
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dy {
		goto N
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dz
	if dz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		goto O
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dB
	if dB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dC = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[153])))
	K = Fn7794(m, ir, d+48, 1)
	a = m.M
	if K == 0 {
		b = 1
		c = 47
		goto a
	}
	dD = 47
	is = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[152])))
	ao = Fn7795(m, K, dE)
	a = m.M
	if ao == 0 {
		gx = dD
		gy = K
		goto B
	}
	dF = 0
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[130])))
	iv = m.Env.PyDict_SetItem(m, iu, dE, ao)
	a = m.M
	if iv < dF {
		b8 = dD
		b9 = K
		ca = dF
		cb = ao
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dG {
		goto P
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dH
	if dH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
P:
	dI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dI {
		goto Q
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dJ
	if dJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	z = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = iD
	ap = Fn7796(m, d+48, 8)
	a = m.M
	if ap == 0 {
		b = 1
		c = 49
		goto a
	}
	dK = 0
	dL = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[130])))
	iF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[162])))
	iG = m.Env.PyDict_SetItem(m, iE, iF, ap)
	a = m.M
	if !(dK <= iG) {
		v = 49
		w = ap
		x = dK
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dM {
		goto R
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dN
	if dN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
R:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[148])))
	A = Fn7797(m, iI)
	a = m.M
	if A == 0 {
		goto C
	}
	iJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[163])))
	iK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if dP == 0 {
		goto bf
	}
	iL = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, A, dO)
	a = m.M
	t = iL
bg:
	if t != 0 {
		goto bh
	}
	dQ = 0
	e = 64
	f = dQ
	g = dQ
	h = A
	goto b
bf:
	iM = m.Env.PyObject_GetAttr(m, A, dO)
	a = m.M
	t = iM
	goto bg
bh:
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dR {
		goto S
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dS
	if dS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	bO = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[145])))
	B = Fn7797(m, iO)
	a = m.M
	if B == bO {
		gt = bO
		goto E
	}
	iP = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[164])))
	iQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if dU == 0 {
		goto bi
	}
	iR = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, B, dT)
	a = m.M
	aq = iR
bj:
	if aq == 0 {
		gu = bO
		gv = B
		goto D
	}
	dV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dV {
		goto T
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dW
	if dW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dX
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iU
	C = Fn7798(m, aq, d+52, -2147483647)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		goto U
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ
	if dZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	if C == 0 {
		gt = dX
		goto E
	}
	iV = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[166])))
	iW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if d1 == 0 {
		goto bk
	}
	iX = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, C, d0)
	a = m.M
	L = iX
bl:
	if L != 0 {
		goto bm
	}
	d2 = 0
	gj = 64
	gk = d2
	gl = t
	gm = d2
	gn = C
	goto G
bi:
	iS = m.Env.PyObject_GetAttr(m, B, dT)
	a = m.M
	aq = iS
	goto bj
bk:
	iY = m.Env.PyObject_GetAttr(m, C, d0)
	a = m.M
	L = iY
	goto bl
bm:
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d3 {
		goto V
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	if d4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	aP = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[167])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[168])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[130])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[169])))
	ar = Fn7799(m, aP+736608, iZ, i0, i1, i2)
	a = m.M
	if ar == 0 {
		bP = 0
		a5 = 65
		a6 = bP
		a7 = L
		a8 = t
		a9 = bP
		ba = bP
		goto m
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = L
	as = Fn7798(m, t, d+52, -2147483646)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d5 {
		goto W
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d6
	if d6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	d7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d7 {
		goto X
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d8
	if d8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d9 {
		goto Y
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ea
	if ea != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	if as == 0 {
		goto C
	}
	eb = 0
	ec = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[130])))
	i5 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[170])))
	i6 = m.Env.PyDict_SetItem(m, i4, i5, as)
	a = m.M
	if !(eb <= i6) {
		v = 64
		w = as
		x = eb
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ed {
		goto Z
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ee
	if ee != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	aQ = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[154])))
	i8 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[168])))
	i9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[130])))
	ja = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[171])))
	N = Fn7799(m, aQ+736624, i7, i8, i9, ja)
	a = m.M
	if N == 0 {
		b = 1
		c = 67
		goto a
	}
	jb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	aR = 0
	ef = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[130])))
	jd = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[154])))
	je = m.Env.PyDict_SetItem(m, jc, jd, N)
	a = m.M
	if !(aR <= je) {
		v = 67
		w = N
		x = aR
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eg {
		goto aa
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eh
	if eh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	jf = m.G9
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jf
	j = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if j == 0 {
		b = 1
		c = 73
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ei {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ei + 1
bn:
	bn = 73
	k = Fn7800(m, j)
	a = m.M
	if k == 0 {
		gA = bn
		gB = j
		gC = aR
		gD = j
		gE = 0
		goto A
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto ab
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	n = Fn7801(m, k)
	a = m.M
	if n == 0 {
		bQ = 0
		W = bn
		H = j
		X = aR
		Y = bQ
		y = bQ
		Z = k
		aa = bQ
		goto g
	}
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[172])))
	jg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[168])))
	i = Fn7802(m, n, k, em, em, jg)
	a = m.M
	if i == 0 {
		en = 0
		W = bn
		H = j
		X = aR
		Y = n
		y = en
		Z = k
		aa = en
		goto g
	}
	if k == j {
		goto bo
	}
	eo = 0
	jh = m.G1
	ji = m.Env.PyDict_SetItemString(m, i, jh+83216, j)
	a = m.M
	if ji < eo {
		gq = bn
		gr = j
		gs = eo
		goto F
	}
bo:
	ep = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ep {
		goto ac
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eq
	if eq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	bR = 0
	bS = 75
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[149])))
	D = Fn7797(m, jk)
	a = m.M
	if D == bR {
		b6 = bS
		b7 = bR
		goto p
	}
	jl = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[161])))
	jm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	es = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if es == 0 {
		goto bp
	}
	jn = m.T0[es].(func(*base.Module, int32, int32) int32)(m, D, er)
	a = m.M
	at = jn
bq:
	if at != 0 {
		goto br
	}
	aG = bS
	aH = D
	aI = i
	aJ = n
	aK = bR
	I = k
	aL = 0
	goto f
bp:
	jo = m.Env.PyObject_GetAttr(m, D, er)
	a = m.M
	at = jo
	goto bq
br:
	et = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < et {
		goto ad
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eu
	if eu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ev
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jq
	au = Fn7798(m, at, d+52, -2147483647)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ew {
		goto ae
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ex
	if ex != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ae:
	if au == 0 {
		b6 = bS
		b7 = ev
		goto p
	}
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[174])))
	u = m.Env.PyNumber_Add(m, js, au)
	a = m.M
	if u == 0 {
		gq = 75
		gr = au
		gs = 0
		goto F
	}
	ey = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ey {
		goto af
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ez
	if ez != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
af:
	bT = 0
	bU = 75
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[150])))
	E = Fn7797(m, ju)
	a = m.M
	if E == bT {
		a1 = bU
		a2 = bT
		a3 = u
		goto h
	}
	jv = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[161])))
	jw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if eB == 0 {
		goto bs
	}
	jx = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, E, eA)
	a = m.M
	av = jx
bt:
	if av != 0 {
		goto bu
	}
	aG = bU
	aH = E
	aI = i
	aJ = n
	aK = bT
	I = k
	aL = u
	goto f
bs:
	jy = m.Env.PyObject_GetAttr(m, E, eA)
	a = m.M
	av = jy
	goto bt
bu:
	eC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eC {
		goto ag
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eD
	if eD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eE
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jA
	aw = Fn7798(m, av, d+52, -2147483647)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eF {
		goto ah
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eG
	if eG != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ah:
	if aw == 0 {
		a1 = bU
		a2 = eE
		a3 = u
		goto h
	}
	O = Fn7803(m, u, aw)
	a = m.M
	if O == 0 {
		W = 75
		H = aw
		X = i
		Y = n
		y = 0
		Z = k
		aa = u
		goto g
	}
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		goto ai
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI
	if eI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	eJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eJ {
		goto aj
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eK
	if eK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aj:
	jB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jC = m.G9
	jD = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[175])))
	if jB != jC {
		goto bv
	}
	jE = m.Env.PyDict_SetItem(m, i, eL, O)
	a = m.M
	eM = jE
bw:
	eN = 0
	if eN <= eM {
		goto bx
	}
	a1 = 75
	a2 = O
	a3 = eN
	goto h
bv:
	jF = m.Env.PyObject_SetItem(m, i, eL, O)
	a = m.M
	eM = jF
	goto bw
bx:
	eO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eO {
		goto ak
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eP
	if eP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	eQ = 77
	aS = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[176])))
	jH = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[168])))
	jI = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[130])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[177])))
	F = Fn7799(m, aS+736640, jG, jH, jI, jJ)
	a = m.M
	if F == 0 {
		gi = eQ
		goto H
	}
	jK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jM = m.G9
	jN = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[178])))
	if jL != jM {
		goto by
	}
	jO = m.Env.PyDict_SetItem(m, i, eR, F)
	a = m.M
	eS = jO
bz:
	eT = 0
	if eS < eT {
		a1 = eQ
		a2 = F
		a3 = eT
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eU {
		goto al
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eV
	if eV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	eW = 73
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[172])))
	P = Fn7804(m, n, jR, k, i)
	a = m.M
	if P == 0 {
		gi = eW
		goto H
	}
	jS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	eX = 0
	eY = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[130])))
	jU = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[172])))
	jV = m.Env.PyDict_SetItem(m, jT, jU, P)
	a = m.M
	if jV < eX {
		a1 = eW
		a2 = P
		a3 = eX
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eZ {
		goto am
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e0
	if e0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e1 {
		goto an
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e2
	if e2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e3 {
		goto ao
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	if e4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e5 {
		goto ap
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e6
	if e6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	e7 = 84
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[172])))
	aT = Fn7797(m, jX)
	a = m.M
	if aT != 0 {
		goto bA
	}
	b = 1
	c = e7
	goto a
by:
	jP = m.Env.PyObject_SetItem(m, i, eR, F)
	a = m.M
	eS = jP
	goto bz
bA:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	ax = Fn7798(m, aT, d+52, -2147483648)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e8 {
		goto aq
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e9
	if e9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aq:
	if ax == 0 {
		b = 1
		c = e7
		goto a
	}
	fa = 0
	fb = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[130])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[179])))
	j0 = m.Env.PyDict_SetItem(m, jY, jZ, ax)
	a = m.M
	if !(fa <= j0) {
		e = 84
		f = 0
		g = fa
		h = ax
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fc {
		goto ar
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fd
	if fd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ar:
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[179])))
	ay = Fn7797(m, j2)
	a = m.M
	if ay == 0 {
		b = 1
		c = 87
		goto a
	}
	fe = 0
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[180])))
	j5 = Fn7805(m, ay, j4)
	a = m.M
	if !(fe <= j5) {
		e = 87
		f = 0
		g = fe
		h = ay
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ff {
		goto as
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fg
	if fg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
as:
	aU = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[155])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[168])))
	j8 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[130])))
	j9 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[181])))
	Q = Fn7799(m, aU+736656, j6, j7, j8, j9)
	a = m.M
	if Q == 0 {
		b = 1
		c = 89
		goto a
	}
	ka = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	fh = 0
	fi = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[130])))
	kc = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[155])))
	kd = m.Env.PyDict_SetItem(m, kb, kc, Q)
	a = m.M
	if !(fh <= kd) {
		e = 89
		f = 0
		g = fh
		h = Q
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fj {
		goto at
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fk
	if fk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	aV = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[158])))
	kf = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[168])))
	kg = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[130])))
	kh = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[182])))
	R = Fn7799(m, aV+736672, ke, kf, kg, kh)
	a = m.M
	if R == 0 {
		b = 1
		c = 92
		goto a
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	fl = 0
	fm = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[130])))
	kk = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[158])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, R)
	a = m.M
	if !(fl <= kl) {
		e = 92
		f = 0
		g = fl
		h = R
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fn {
		goto au
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fo
	if fo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	aW = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[156])))
	kn = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[168])))
	ko = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[130])))
	kp = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[183])))
	S = Fn7799(m, aW+736688, km, kn, ko, kp)
	a = m.M
	if S == 0 {
		b = 1
		c = 100
		goto a
	}
	kq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	fp = 0
	fq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[130])))
	ks = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[156])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, S)
	a = m.M
	if !(fp <= kt) {
		e = 100
		f = 0
		g = fp
		h = S
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fr {
		goto av
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fs
	if fs != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	aX = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[157])))
	kv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[168])))
	kw = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[130])))
	kx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[184])))
	T = Fn7799(m, aX+736704, ku, kv, kw, kx)
	a = m.M
	if T == 0 {
		b = 1
		c = 138
		goto a
	}
	ky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	ft = 0
	fu = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[130])))
	kA = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[157])))
	kB = m.Env.PyDict_SetItem(m, kz, kA, T)
	a = m.M
	if !(ft <= kB) {
		e = 138
		f = 0
		g = ft
		h = T
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fv {
		goto aw
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fw
	if fw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aw:
	aY = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[159])))
	kD = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[168])))
	kE = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[130])))
	kF = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[185])))
	U = Fn7799(m, aY+736720, kC, kD, kE, kF)
	a = m.M
	if U == 0 {
		b = 1
		c = 141
		goto a
	}
	kG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	bV = 0
	fx = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[130])))
	kI = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[159])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, U)
	a = m.M
	if !(bV <= kJ) {
		e = 141
		f = 0
		g = bV
		h = U
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fy {
		goto ax
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fz
	if fz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 1
		c = 148
		goto a
	}
	bW = 148
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[154])))
	az = Fn7797(m, kL)
	a = m.M
	if az == 0 {
		b2 = bW
		b3 = bV
		b4 = o
		goto q
	}
	fA = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[186])))
	kO = m.Env.PyDict_SetItem(m, o, kN, az)
	a = m.M
	if kO < fA {
		e = bW
		f = az
		g = fA
		h = o
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fB {
		goto ay
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fC
	if fC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ay:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[156])))
	aA = Fn7797(m, kQ)
	a = m.M
	if aA == 0 {
		fD = 0
		e = 149
		f = fD
		g = fD
		h = o
		goto b
	}
	fE = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[187])))
	kT = m.Env.PyDict_SetItem(m, o, kS, aA)
	a = m.M
	if kT < fE {
		e = bW
		f = aA
		g = fE
		h = o
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fF {
		goto az
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fG
	if fG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
az:
	fH = 0
	fI = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[130])))
	kV = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[188])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, o)
	a = m.M
	if !(fH <= kW) {
		e = 147
		f = 0
		g = fH
		h = o
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fJ {
		goto aA
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fK
	if fK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aA:
	aZ = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[160])))
	kY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[168])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[130])))
	k0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[189])))
	V = Fn7799(m, aZ+736736, kX, kY, kZ, k0)
	a = m.M
	if V == 0 {
		b = 1
		c = 152
		goto a
	}
	k1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	bX = 0
	fL = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[130])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[160])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, V)
	a = m.M
	if !(bX <= k4) {
		e = 152
		f = 0
		g = bX
		h = V
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fM {
		goto aB
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fN
	if fN != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aB:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = 1
		c = 195
		goto a
	}
	bY = 195
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[155])))
	aB = Fn7797(m, k6)
	a = m.M
	if aB == 0 {
		b2 = bY
		b3 = bX
		b4 = p
		goto q
	}
	fO = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[186])))
	k9 = m.Env.PyDict_SetItem(m, p, k8, aB)
	a = m.M
	if k9 < fO {
		e = bY
		f = aB
		g = fO
		h = p
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fP {
		goto aC
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fQ
	if fQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aC:
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[157])))
	aC = Fn7797(m, lb)
	a = m.M
	if aC == 0 {
		fR = 0
		e = 196
		f = fR
		g = fR
		h = p
		goto b
	}
	fS = 0
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[187])))
	le = m.Env.PyDict_SetItem(m, p, ld, aC)
	a = m.M
	if le < fS {
		e = bY
		f = aC
		g = fS
		h = p
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fT {
		goto aD
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fU
	if fU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aD:
	bZ = 0
	fV = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[130])))
	lg = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[190])))
	lh = m.Env.PyDict_SetItem(m, lf, lg, p)
	a = m.M
	if !(bZ <= lh) {
		e = 194
		f = 0
		g = bZ
		h = p
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto aE
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		b = 1
		c = 200
		goto a
	}
	b0 = 200
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[158])))
	aD = Fn7797(m, lj)
	a = m.M
	if aD == 0 {
		b2 = b0
		b3 = bZ
		b4 = q
		goto q
	}
	fY = 0
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[186])))
	lm = m.Env.PyDict_SetItem(m, q, ll, aD)
	a = m.M
	if lm < fY {
		e = b0
		f = aD
		g = fY
		h = q
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fZ {
		goto aF
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f0
	if f0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[159])))
	aE = Fn7797(m, lo)
	a = m.M
	if aE == 0 {
		f1 = 0
		e = 201
		f = f1
		g = f1
		h = q
		goto b
	}
	f2 = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[187])))
	lr = m.Env.PyDict_SetItem(m, q, lq, aE)
	a = m.M
	if lr < f2 {
		e = b0
		f = aE
		g = f2
		h = q
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f3 {
		goto aG
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f4
	if f4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aG:
	f5 = 0
	f6 = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[130])))
	lt = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[191])))
	lu = m.Env.PyDict_SetItem(m, ls, lt, q)
	a = m.M
	if !(f5 <= lu) {
		e = 199
		f = 0
		g = f5
		h = q
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f7 {
		goto aH
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f8
	if f8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	a0 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[161])))
	lw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[168])))
	lx = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[130])))
	ly = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[192])))
	G = Fn7799(m, a0+736752, lv, lw, lx, ly)
	a = m.M
	if G == 0 {
		b = 1
		c = 204
		goto a
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	lA = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = b1
	f9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < f9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = f9 + 1
bB:
	ga = 0
	gb = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[130])))
	lC = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[161])))
	lD = m.Env.PyDict_SetItem(m, lB, lC, G)
	a = m.M
	if !(ga <= lD) {
		e = 204
		f = 0
		g = ga
		h = G
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gc {
		goto aI
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gd
	if gd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		goto c
	}
	ge = 0
	gf = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[130])))
	lF = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[194])))
	lG = m.Env.PyDict_SetItem(m, lE, lF, aF)
	a = m.M
	if !(ge <= lG) {
		e = 1
		f = 0
		g = ge
		h = aF
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gg {
		goto e
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gh
	if gh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto e
aN:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO != 0 {
		goto e
	}
	lP = m.G1
	lQ = m.G3
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	m.Env.PyErr_SetString(m, lR, lP+24110)
	a = m.M
	goto e
aP:
	g3 = 0
	goto aQ
}
func Fn9975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bd, ek, b, c, el, em, be, en, eo, ep, F, bf, bg, eq, er, p int32
	var bh, bi, es, et, eu, ev, bj, bk, bl, aF, ew, ex, bm, bn, bo, bp int32
	var bq, ey, G, br, bs, ez, eA, q, bt, bu, bv, bw, bx, eB, eC, e int32
	var by, aG, bz, bA, bB, bC, eD, eE, bD, bE, ac, bF, eF, bG, aH, bH int32
	var bI, Q, eG, eH, eI, eJ, aI, bJ, bK, bL, eK, eL, eM, ad, bM, aJ int32
	var bN, bO, bP, aK, R, S, bQ, bR, h, bS, bT, eN, aL, s, T, eO int32
	var eP, bU, bV, bW, bX, bY, H, U, eQ, eR, bZ, eS, eT, b0, ae, b1 int32
	var eU, b2, eV, eW, aM, af, aN, b3, eX, b4, eY, V, b5, b6, eZ, b7 int32
	var b8, e0, b9, e1, e2, ca, ag, cb, aO, e3, e4, r, e5, e6, e7, e8 int32
	var cc, cd, ce, cf, e9, cg, ch, fa, fb, fc, fd, ci, ah, cj, ck, fe int32
	var ff, i, cl, fg, fh, cm, cn, co, ai, fi, cp, fj, aP, aj, ak, al int32
	var cq, W, f, A, B, fk, fl, cr, fm, aQ, cs, aR, ct, aS, cu, aT int32
	var cv, cw, fn, fo, fp, cx, cy, fq, cz, cA, fr, cB, aU, am, cC, cD int32
	var I, cE, fs, ft, fu, fv, X, cF, cG, aV, cH, cI, cJ, cK, aW, cL int32
	var cM, an, cN, cO, fw, fx, fy, cP, ao, cQ, cR, fz, cS, fA, aX, ap int32
	var aY, cT, fB, cU, fC, cV, fD, fE, J, cW, cX, fF, fG, C, cY, cZ int32
	var fH, fI, fJ, fK, c0, c1, K, c2, c3, fL, fM, j, c4, c5, c6, fN int32
	var fO, c7, c8, c9, aq, fP, da, fQ, aZ, ar, as, at, db, au, g, Y int32
	var D, fR, fS, dc, fT, a0, dd, a1, de, a2, df, a3, dg, dh, fU, fV int32
	var fW, di, dj, dk, dl, av, dm, dn, a4, do, fX, fY, Z, fZ, f0, f1 int32
	var f2, aa, f3, f4, dp, dq, f5, f6, f7, f8, f9, t, dr, ga, ds, dt int32
	var du, a5, dv, gb, dw, a6, dx, dy, dz, dA, dB, gc, L, dC, dD, gd int32
	var ge, E, dE, dF, gf, gg, gh, gi, dG, u, v, w, l, n, o, dH int32
	var dI, N, O, a7, a8, a9, aw, ax, ay, az, dJ, dK, dL, gj, dM, dN int32
	var dO, dP, dQ, aA, ba, dR, dS, gk, bb, gl, dT, P, dU, gm, dV, gn int32
	var gp, gq, ab, dW, dX, dY, dZ, d0, d1, bc, d2, d3, d4, d5, gr, aB int32
	var d6, d7, d8, d9, ea, eb, ec, gs, ed, ee, gt, gu, gv, x, y, z int32
	var ef, eg, eh, ei, d, gw, ej, k, aC, gx, aD, aE int32
	_, _, _ = eJ, eM, gv
	bd = 0
	ek = m.G0
	b = ek - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bd
	el = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch el {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto ar
	default:
		aD = b
		aE = bd
	}
n:
	m.G0 = aD + 80
	return aE
o:
	gx = *(*int32)(unsafe.Add(a, uint32(aC)+76))
	aD = aC
	aE = gx
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9782(m, l0)
	a = m.M
	aC = k
	goto o
a:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gw == 0 {
		k = b
		goto b
	}
	ej = m.G1
	Fn9940(m)
	a = m.M
	Fn9771(m, ej+2936, d, ej+2156)
	a = m.M
	k = b
	goto b
f:
	if y == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if x == 0 {
		d = z
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eh {
		d = z
		goto a
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ei
	if ei != 0 {
		d = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = z
	goto a
y:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d9 {
		goto z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ea
	if ea != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	eb = 0
	ec = 1024
	gs = Fn9908(m)
	a = m.M
	if gs != 0 {
		x = eb
		y = s
		z = ec
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d8
	ed = m.G1
	if s != 0 {
		goto as
	}
	ee = 24710
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ed + ee
	gt = m.G25
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, ed+49421, b+48)
	a = m.M
	x = eb
	y = s
	z = ec
	goto f
au:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aC = b
	goto o
g:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < d5 {
		k = b
		goto b
	}
	gr = m.G5
	*(*int32)(unsafe.Add(a, uint32(gr))) = d5 + 1
	k = b
	goto b
A:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dU {
		dV = dT
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dU + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dV = gm
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	gn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gn
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	ab = m.Env.PyObject_VectorcallMethod(m, gq, b+64, int32(-2147483645), int32(0))
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dW {
		goto B
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dX
	if dX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	dY = 1048
	if ab == 0 {
		d = dY
		goto a
	}
	dZ = Fn9977(m, l0, ab, b+76)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d0 {
		goto C
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d1
	if d1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	if dZ == 1 {
		goto au
	}
	if dZ != 0 {
		d = dY
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d2 {
		goto g
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = d3
	if d3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto g
D:
	if dL == 0 {
		goto aw
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dM = 0
	dN = Fn9887(m, gj, dM, dM)
	a = m.M
	if dN != 0 {
		aA = dN
		goto r
	}
	d = 1046
	goto a
E:
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		x = aw
		y = ax
		z = ay
		goto f
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dK
	if dK != 0 {
		x = aw
		y = ax
		z = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	x = aw
	y = ax
	z = ay
	goto f
s:
	aw = a7
	ax = 0
	ay = a8
	az = a9
	goto E
h:
	if O == 0 {
		d = N
		goto a
	}
	a7 = 0
	a8 = N
	a9 = O
	goto s
c:
	dH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dH {
		N = l
		O = n
		goto h
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dI
	if dI != 0 {
		N = l
		O = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	N = l
	O = n
	goto h
d:
	if w == 0 {
		N = u
		O = v
		goto h
	}
	l = u
	n = v
	o = w
	goto c
F:
	fC = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < cV {
		goto ax
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = cV + 1
ax:
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fE
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cW + 1
ay:
	cX = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	C = m.Env.PyObject_VectorcallMethod(m, fG, b+64, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		goto G
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	if cZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if C != 0 {
		goto az
	}
	d = 1038
	goto a
aA:
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[198])))
	cP = m.Env.PySequence_Contains(m, fx, fy)
	a = m.M
	if 0 <= cP {
		goto aB
	}
	d = 1035
	goto a
i:
	B = W
aC:
	if A != 0 {
		goto aD
	}
	fk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = m.G20
	cr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fk != fl {
		goto aE
	}
	if cr <= B {
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(fm+B<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cs < 1073741824 {
		aS = aQ
		cu = cs
		goto H
	}
	aT = aQ
I:
	cB = aT
	aU = B + 1
aF:
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cB
	if am == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cE + 1
aG:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ft
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	X = m.Env.PyObject_VectorcallMethod(m, fv, b+64, int32(-2147483645), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cF {
		goto J
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cG
	if cG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	aV = 0
	cH = 1033
	if X == aV {
		u = cH
		v = aV
		w = f
		goto d
	}
	cI = Fn9977(m, l0, X, b+76)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		goto K
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cK
	if cK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
K:
	if cI == 1 {
		goto aH
	}
	if cI != 0 {
		u = cH
		v = aV
		w = f
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cL {
		goto L
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cM
	if cM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	B = aU
	goto aC
aI:
	e0 = m.G1
	b9 = 1029
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[199])))
	ca = Fn9976(m, e1, e2)
	a = m.M
	if ca < 0 {
		d = b9
		goto a
	}
	if ca != 0 {
		goto aJ
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb + 1
aK:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[200])))
	r = m.Env.PyObject_VectorcallMethod(m, e4, b+64, int32(-2147483647), aO)
	a = m.M
	Fn9747(m, ag)
	a = m.M
	if r == aO {
		d = b9
		goto a
	}
	e5 = m.G31
	if r == e5 {
		goto M
	}
	e6 = m.G30
	if r == e6 {
		goto M
	}
	e7 = m.G5
	if r != e7 {
		goto aL
	}
M:
	e8 = m.G31
	cd = base.B2i32(r == e8)
aM:
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if cd != 0 {
		goto aN
	}
aJ:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		goto aO
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(fa))) = ch + 1
aO:
	Fn9747(m, e9)
	a = m.M
	k = b
	goto b
O:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
		goto aP
	}
	eZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eZ))) = b6 + 1
aP:
	if V == 0 {
		k = b
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		k = b
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		k = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	k = b
	goto b
P:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto Q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if bm == 0 {
		goto aQ
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		k = b
		goto b
	}
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(ey))) = bq + 1
	k = b
	goto b
aR:
	u = 1033
	v = aF
	w = bl
	goto d
ar:
	if l2 != 0 {
		goto g
	}
	d = 1048
	goto a
aq:
	if l2 != 0 {
		goto F
	}
	d = 1036
	goto a
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aF
	if l2 == aF {
		goto aR
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = ex
	f = bl
	A = ew
	goto i
ao:
	if l2 != 0 {
		V = 0
		goto O
	}
	d = 1027
	goto a
an:
	em = m.G5
	if l2 == em {
		goto aS
	}
	be = 1021
	if l2 == 0 {
		d = be
		goto a
	}
	en = m.G1
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	m.Env.PyErr_SetString(m, ep, en+30419)
	a = m.M
	d = be
	goto a
aS:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bf + 1
aT:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	p = m.Env.PyObject_VectorcallMethod(m, er, b+64, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto R
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if p == 0 {
		d = 1022
		goto a
	}
	es = m.G31
	if p == es {
		goto S
	}
	et = m.G30
	if p == et {
		goto S
	}
	eu = m.G5
	if p != eu {
		goto aU
	}
S:
	ev = m.G31
	bm = base.B2i32(p == ev)
	goto P
aU:
	bj = 0
	bk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bj <= bk {
		bm = bk
		goto P
	}
	u = 1022
	v = bj
	w = p
	goto d
aQ:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = br + 1
aV:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	q = m.Env.PyObject_VectorcallMethod(m, eA, b+64, int32(-2147483647), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto T
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	bv = 1024
	if q == 0 {
		d = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bw + 1
aW:
	bx = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	e = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto u
	}
	aG = by + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		bA = aG
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto u
	}
	bA = bz
aX:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if e == 0 {
		d = bv
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eD = m.G21
	if bC == eD {
		goto aY
	}
	eE = m.G20
	if bC != eE {
		goto aZ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD != 2 {
		Q = bD
		goto U
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bF {
		bG = bE
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bF + 1
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = eF
a0:
	aH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bH <= 1073741823 {
		bO = bH
		bP = ac
		aK = aH
		goto V
	}
	R = ac
	S = aH
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		H = R
		U = S
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR == 0 {
		bW = R
		bX = S
		bY = e
		goto X
	}
	H = R
	U = S
l:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[205])))
	bZ = Fn9919(m, H, eR)
	a = m.M
	if 0 <= bZ {
		goto a1
	}
	d = 1025
	goto a
X:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	H = bW
	U = bX
	goto l
a2:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto Y
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	eN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	s = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if s != 0 {
		goto a3
	}
	d8 = 0
	goto y
Z:
	l = 1024
	n = 0
	o = e
	goto c
aZ:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto a2
	}
	goto Z
V:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bO + 1
	R = bP
	S = aK
	goto W
a4:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bM {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bM + 1
a5:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= bN {
		R = ad
		S = aJ
		goto W
	}
	bO = bN
	bP = ad
	aK = aJ
	goto V
U:
	if Q < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	eG = m.G1
	eH = m.G25
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, eG+98363, b+16)
	a = m.M
	goto Z
aY:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bI == 2 {
		goto a4
	}
	Q = bI
	goto U
a6:
	aI = 0
	bJ = 1024
	if Q < aI {
		l = bJ
		n = aI
		o = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	bK = m.G1
	if Q == 1 {
		goto a7
	}
	bL = 24710
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK + bL
	eK = m.G25
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, bK+49421, b+32)
	a = m.M
	l = bJ
	n = aI
	o = e
	goto c
a7:
	bL = 98896
	goto a8
a3:
	T = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if T == 0 {
		d8 = 1
		goto y
	}
	eO = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	eP = Fn9907(m, eO, 2)
	a = m.M
	if !(0 <= eP) {
		aw = h
		ax = s
		ay = 1024
		az = T
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		H = s
		U = T
		goto l
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		H = s
		U = T
		goto l
	}
	bW = s
	bX = T
	bY = h
	goto X
a1:
	if bZ == 0 {
		goto aI
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b0 = m.Env.PySequence_Contains(m, eS, eT)
	a = m.M
	if !(0 <= b0) {
		d = 1026
		goto a
	}
	if b0 != 1 {
		goto a9
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b1 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b1 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	eU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	b2 = 0
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[206])))
	aM = m.Env.PyObject_VectorcallMethod(m, eW, b+64, int32(-2147483646), b2)
	a = m.M
	Fn9747(m, ae)
	a = m.M
	if aM != 0 {
		goto bb
	}
	d = 1027
	goto a
a9:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	V = eY
	goto O
bb:
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af == 0 {
		l = 1027
		n = b2
		o = aM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b3 {
		b4 = aN
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b3 + 1
	eX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = eX
bc:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = b4
	Fn9793(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aD = b
	aE = af
	goto n
aN:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fd = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[198])))
	ci = Fn9976(m, fc, fd)
	a = m.M
	if 0 <= ci {
		goto bd
	}
	d = 1031
	goto a
aL:
	cc = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto aM
	}
	N = 1029
	O = r
	goto h
bd:
	if ci == 0 {
		goto aA
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj + 1
be:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[207])))
	i = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483647), ck)
	a = m.M
	Fn9747(m, ah)
	a = m.M
	if i == 0 {
		d = 1032
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fg = m.G20
	if cl == fg {
		goto bf
	}
	fh = m.G21
	if cl != fh {
		goto bg
	}
bf:
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if cm <= 1073741823 {
		goto bh
	}
	W = 0
	f = i
	A = 0
	goto i
aa:
	if 1073741823 < aP {
		W = aj
		f = ak
		A = al
		goto i
	}
	cq = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if cq != 0 {
		W = aj
		f = ak
		A = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	W = aj
	f = ak
	A = al
	goto i
bg:
	ai = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if ai != 0 {
		goto bi
	}
	a7 = 0
	a8 = 1032
	a9 = i
	goto s
bh:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	co = 0
	aP = cn
	aj = co
	ak = i
	al = co
	goto aa
bi:
	fi = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fi)+112))
	if cp == 0 {
		l = 1032
		n = i
		o = ai
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = fj
	aj = -1
	ak = ai
	al = cp
	goto aa
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aU
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cN {
		goto v
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cO
	if cO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aC = b
	goto o
k:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		goto bj
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = cA + 1
bj:
	Fn9747(m, fq)
	a = m.M
	k = b
	goto b
aD:
	cv = m.T0[A].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if cv != 0 {
		cB = cv
		aU = B
		goto aF
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto k
	}
	fn = m.G22
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = Fn9795(m, cw, fo)
	a = m.M
	if fp != 0 {
		goto bk
	}
	u = 1032
	v = 0
	w = f
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(aS))) = cu + 1
	aT = aS
	goto I
aE:
	if cr <= B {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+16+B<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ct {
		aT = aR
		goto I
	}
	aS = aR
	cu = ct
	goto H
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aB:
	if cP != 1 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cQ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	cR = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	cS = 0
	fA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[206])))
	aX = m.Env.PyObject_VectorcallMethod(m, fA, b+64, int32(-2147483646), cS)
	a = m.M
	Fn9747(m, ao)
	a = m.M
	if aX == 0 {
		d = 1036
		goto a
	}
	ap = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ap == 0 {
		l = 1036
		n = cS
		o = aX
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cT {
		cU = aY
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cT + 1
	fB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cU = fB
bm:
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = cU
	Fn9793(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aD = b
	aE = ap
	goto n
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	fH = m.G31
	if C == fH {
		goto ac
	}
	fI = m.G30
	if C == fI {
		goto ac
	}
	fJ = m.G5
	if C != fJ {
		goto bn
	}
ac:
	fK = m.G31
	c1 = base.B2i32(C == fK)
bo:
	if c1 == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c2 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = c2 + 1
bp:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c3
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	j = m.Env.PyObject_VectorcallMethod(m, fM, b+64, int32(-2147483647), c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	if j != 0 {
		goto bq
	}
	d = 1040
	goto a
bn:
	c0 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= c0 {
		c1 = c0
		goto bo
	}
	d = 1039
	goto a
e:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gc = m.G5
	if dB != gc {
		dT = dB
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dC + 1
br:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	E = m.Env.PyObject_VectorcallMethod(m, ge, b+64, int32(-2147483647), dD)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	if E != 0 {
		goto bs
	}
	d = 1045
	goto a
bq:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fN = m.G20
	if c6 == fN {
		goto bt
	}
	fO = m.G21
	if c6 != fO {
		goto bu
	}
bt:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c7 <= 1073741823 {
		goto bv
	}
	au = 0
	g = j
	Y = 0
w:
	D = au
bw:
	if Y != 0 {
		goto bx
	}
	fR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fS = m.G20
	dc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fR != fS {
		goto by
	}
	if dc <= D {
		goto m
	}
	fT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(fT+D<<2)))
	dd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dd < 1073741824 {
		a2 = a0
		df = dd
		goto af
	}
	a3 = a0
ag:
	dk = a3
	dl = D + 1
bz:
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dk
	if av == 0 {
		goto x
	}
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto x
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	do = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	fX = m.G9
	fY = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[209])))
	if do == fX {
		goto bA
	}
	fZ = m.G28
	if do != fZ {
		goto bB
	}
bA:
	f0 = m.Env.PyDict_GetItemRef(m, a4, Z, b+64)
	a = m.M
	if f0 != 0 {
		goto j
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+87)))
	if f2&4 == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if aa == 0 {
		goto j
	}
	f3 = m.G54
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetObject(m, f4, aa)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		goto j
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dq
	if dq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = f5
ah:
	dr = 1041
	if t != 0 {
		goto bD
	}
	u = dr
	v = 0
	w = g
	goto d
ai:
	if 1073741823 < aZ {
		au = ar
		g = as
		Y = at
		goto w
	}
	db = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		au = ar
		g = as
		Y = at
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	au = ar
	g = as
	Y = at
	goto w
bu:
	aq = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aq != 0 {
		goto bE
	}
	a7 = 0
	a8 = 1040
	a9 = j
	goto s
bv:
	c8 = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	c9 = 0
	aZ = c8
	ar = c9
	as = j
	at = c9
	goto ai
bE:
	fP = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fP)+112))
	if da == 0 {
		l = 1040
		n = j
		o = aq
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = fQ
	ar = -1
	as = aq
	at = da
	goto ai
aj:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
bF:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dv {
		dw = a5
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dv + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dw = gb
bG:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dx {
		goto ak
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dy
	if dy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dz {
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	if dA != 0 {
		goto e
	}
	goto aj
m:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto e
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj != 0 {
		goto e
	}
	goto aj
bx:
	dg = m.T0[Y].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if dg != 0 {
		dk = dg
		dl = D
		goto bz
	}
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto m
	}
	fU = m.G22
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = Fn9795(m, dh, fV)
	a = m.M
	if fW != 0 {
		goto bH
	}
	l = 1040
	n = 0
	o = g
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(a2))) = df + 1
	a3 = a2
	goto ag
by:
	if dc <= D {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g+16+D<<2)))
	de = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < de {
		a3 = a1
		goto ag
	}
	a2 = a1
	df = de
	goto af
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bB:
	f9 = m.Env.PyObject_GetItem(m, a4, Z)
	a = m.M
	t = f9
	goto ah
j:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = f8
	goto ah
bC:
	f6 = m.G54
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetObject(m, f7, Z)
	a = m.M
	goto j
bD:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ds = Fn9895(m, t, ga)
	a = m.M
	if ds < 0 {
		u = dr
		v = t
		w = g
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dt {
		goto al
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = du
	if du != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	if ds == 0 {
		D = dl
		goto bw
	}
	goto bF
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	gf = m.G31
	if E == gf {
		goto am
	}
	gg = m.G30
	if E == gg {
		goto am
	}
	gh = m.G5
	if E != gh {
		goto bI
	}
am:
	gi = m.G31
	dL = base.B2i32(E == gi)
	goto D
bI:
	dG = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= dG {
		dL = dG
		goto D
	}
	d = 1046
	goto a
r:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	dR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dR {
		bb = aA
		goto bJ
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dS
	if dS != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bK:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = gk
bJ:
	gl = m.G5
	if bb == gl {
		goto g
	}
	dT = bb
	goto A
aw:
	dO = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < dP {
		aA = dO
		goto r
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dP + 1
	aA = dQ
	goto r
as:
	ee = 98896
	goto at
}
