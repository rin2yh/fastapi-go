//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p33"
	"unsafe"
)

func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l6, b, e3, e4, l7, e5, l8, dt, l9, bW, e6, e7, ma, mb, mc, md int32
	var me, e8, J, mf, mg, du, dv, e9, fa, fb, fc, fd, bX, fe, a6, ff int32
	var cE, fg, fh, fi, fj, mh, mi, fk, mj, fl, mk, c, fm, ml, dw, mm int32
	var bY, fn, fo, mn, mo, mp, fp, K, mq, mr, dx, dy, fq, fr, fs, ft int32
	var fu, a7, fv, ac, ms, mt, ad, fw, h, fx, fy, fz, fA, fB, fC, fD int32
	var fE, fF, a8, fG, fH, fI, mu, mv, fJ, d, fK, fL, ae, mw, mx, my int32
	var mz, fM, fN, fO, fP, fQ, dz, mA, mB, F, fR, fS, mC, mD, mE, mF int32
	var fT, fU, fV, fW, fX, fY, fZ, mG, dA, mH, bZ, f0, f1, mI, mJ, mK int32
	var f2, a9, f3, mL, mM, f4, f5, f6, f7, f8, f9, mN, mO, mP, mQ, ga int32
	var gb, gc, mR, mS, mT, mU, gd, ge, gf, b0, mV, mW, G, mX, mY, mZ int32
	var m0, gg, gh, gi, gj, gk, gl, m1, m2, Q, m3, m4, dB, dC, gm, gn int32
	var gp, gq, b1, gr, dD, gs, af, gt, gu, gv, gw, gx, cF, m5, m6, gy int32
	var ba, m7, gz, m8, gA, m9, na, z, nb, gB, nc, gC, nd, ne, A, gD int32
	var dE, gE, dF, gF, nf, gG, gH, dG, cG, gI, f, gJ, gK, b2, ng, nh int32
	var ni, nj, gL, gM, gN, nk, nl, L, nm, gO, nn, gP, no, np, bb, ag int32
	var nq, nr, dH, dI, gQ, gR, gS, gT, dJ, gU, b3, gV, ns, nt, ah, gW int32
	var gX, gY, gZ, g0, g1, g2, cH, nu, nv, g3, g4, g5, g6, g7, b4, g8 int32
	var dK, nw, nx, ai, g9, cI, ny, nz, bc, ha, hb, i, hc, hd, he, hf int32
	var hg, nA, hh, nB, hi, nC, nD, aj, hj, nE, nF, bd, hk, hl, hm, hn int32
	var ho, b5, hp, hq, hr, nG, nH, b6, b7, nI, nJ, dL, hs, ht, hu, cJ int32
	var dM, nK, nL, hv, hw, nM, hx, nN, hy, nO, nP, be, hz, nQ, nR, hA int32
	var ak, hB, hC, hD, hE, hF, cK, nS, nT, hG, cL, hH, nU, nV, R, nW int32
	var nX, dN, dO, hI, hJ, hK, hL, b8, hM, dP, hN, g, hO, hP, dQ, nY int32
	var nZ, S, n0, n1, dR, dS, hQ, hR, hS, hT, b9, hU, dT, hV, e, hW int32
	var hX, dU, n2, hY, n3, hZ, n4, n5, T, n6, h0, n7, h1, n8, n9, al int32
	var h2, h3, h4, h5, h6, h7, h8, oa, cM, ob, h9, oc, od, B, oe, ia int32
	var of, ib, og, oh, U, ic, id, ie, ig, ih, ii, oi, ij, oj, ik, ok int32
	var ol, am, il, bf, im, in, io, ip, om, on, oo, bg, iq, ir, an, is int32
	var it, iu, iv, iw, op, ix, oq, iy, or, os, iz, iA, iB, iC, ot, iD int32
	var ou, ov, C, ow, iE, ox, iF, oy, oz, V, oA, iG, oB, iH, oC, oD int32
	var ao, iI, iJ, bh, iK, iL, iM, iN, oE, oF, oG, bi, iO, iP, ap, iQ int32
	var iR, iS, iT, oH, iU, oI, iV, oJ, oK, iW, iX, iY, iZ, i0, oL, i1 int32
	var oM, i2, oN, oO, W, oP, i3, oQ, i4, oR, oS, aq, i5, i6, i7, j int32
	var i8, i9, ja, jb, jc, oT, oU, jd, je, cN, jf, oV, jg, dV, jh, ji int32
	var ca, oW, oX, oY, oZ, dW, jj, jk, jl, o0, o1, o2, cO, jm, dX, jn int32
	var jo, dY, jp, cb, cc, jq, jr, y, js, jt, o3, dZ, ar, cd, ju, o4 int32
	var o5, jv, jw, jx, jy, jz, n, l, o6, o7, as, o8, o9, bj, jA, at int32
	var jB, jC, jD, jE, pa, jF, pb, jG, pc, pd, au, jH, jI, jJ, jK, jL int32
	var jM, pe, jN, pf, jO, pg, ph, av, ce, jP, jQ, jR, jS, jT, pi, pj int32
	var jU, cP, jV, jW, k, H, pk, pl, N, pm, jX, pn, jY, po, pp, bk int32
	var pq, pr, d0, d1, jZ, j0, j1, j2, j3, d2, j4, cf, I, j5, j6, j7 int32
	var j8, j9, ka, ps, pt, pu, pv, kb, kc, kd, ke, kf, kg, pw, px, cg int32
	var py, pz, d3, kh, ki, kj, pA, kk, pB, kl, pC, pD, X, pE, pF, km int32
	var pG, pH, ch, kn, ko, cQ, kp, kq, O, o, kr, pI, pJ, P, pK, pL int32
	var ks, kt, bl, pM, pN, d4, d5, ku, kv, kw, kx, d6, ky, kz, ci, aw int32
	var kA, kB, kC, kD, kE, kF, kG, pO, pP, kH, kI, kJ, ax, ay, az, kK int32
	var kL, kM, kN, kO, kP, kQ, d7, d8, d9, ea, kR, kS, kT, pQ, kU, kV int32
	var pR, pS, pT, kW, kX, kY, kZ, k0, k1, cj, ck, cl, k2, k3, k4, k5 int32
	var k6, cm, cn, co, cp, eb, ec, ed, ee, ef, cR, cS, k7, k8, eg, bm int32
	var bn, cT, k9, la, lb, lc, ld, cU, eh, ei, cq, le, cV, pU, pV, cr int32
	var aA, lf, pW, pX, ej, lg, lh, li, pY, pZ, cs, lj, p0, p1, ek, lk int32
	var ll, lm, D, E, bo, p, q, r, s, t, u, v, w, x, el, em int32
	var bp, en, eo, ep, eq, er, es, et, eu, ln, lo, aB, lp, lq, lr, ev int32
	var ew, ex, ey, ls, lt, lu, lv, lw, lx, ly, ez, eA, eB, eC, eD, eE int32
	var eF, lz, Y, bq, br, bs, bt, bu, bv, bw, bx, lA, lB, by, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, eP, ct, bz, bA, bB, Z, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, lC, lD, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, lE, lF, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, eQ, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, lG, lH, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, aa, eR, ab, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, lI int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, lJ, lK, ds, aY, aZ, bV, a0, a1, a2, a3 int32
	var a4, a5, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l3, l4, l5 int32
	_, _, _ = oZ, o2, pT
	l6 = m.G0
	b = l6 - 64
	m.G0 = b
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e3 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e3 + 1
bC:
	e4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e4 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e4 + 1
bD:
	l7 = m.G5
	if l2 != l7 {
		c = l2
		goto n
	}
	e5 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[0])))
	dt = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[3])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, l8, dt, l9)
	a = m.M
	if bW == 0 {
		goto bE
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < e6 {
		J = bW
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = e6 + 1
	J = bW
O:
	mf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mg = m.G43
	if mf == mg {
		goto bF
	}
	fd = b + 52
	bX = J
	fe = -2147483648
	a6 = 0
bG:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	cE = Fn404(m, bX, fd, fe)
	a = m.M
	if a6 == ff {
		goto o
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fg {
		goto o
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fh
	if fh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	fi = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fi {
		goto P
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fj
	if fj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
P:
	mh = m.G5
	if cE == 0 {
		eR = mh
		goto p
	}
	mi = m.G5
	fk = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < fk {
		c = cE
		goto n
	}
	mj = m.G5
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(mj))) = fl
	if fl != 0 {
		c = cE
		goto n
	}
	mk = m.G5
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
	c = cE
n:
	fm = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[0])))
	dw = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[1])))
	mm = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, ml, dw, mm)
	a = m.M
	if bY == 0 {
		goto bH
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fn {
		K = bY
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fn + 1
	K = bY
Q:
	mq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mr = m.G43
	if mq == mr {
		goto bI
	}
	fu = b + 52
	a7 = K
	fv = -2147483647
	ac = 0
bJ:
	ms = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ms
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	mt = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[2])))
	if ad == 0 {
		fE = a7
		fF = ac
		goto bK
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fw + 1
bL:
	h = m.Env.PyObject_Vectorcall(m, a7, fu, fv, ad)
	a = m.M
	if ac == 0 {
		goto q
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fx {
		goto q
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fy
	if fy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fz {
		goto R
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fA
	if fA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
R:
	fB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fB {
		goto S
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fC
	if fC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
S:
	if h != 0 {
		goto bM
	}
	fD = 0
	fE = fD
	fF = fD
bK:
	a8 = 0
	eG = l1
	eH = a8
	eI = fE
	eJ = fF
	eK = a8
	eL = 1557
	eM = a8
	eN = a8
	eO = a8
	eP = a8
bN:
	ct = 0
	if eI == ct {
		cW = eG
		cX = eH
		cY = eJ
		cZ = eK
		c0 = eL
		c1 = eM
		c2 = eN
		c3 = eO
		c4 = eP
		c5 = ct
		c6 = ct
		goto T
	}
	bz = ct
	bA = eG
	bB = eH
	Z = eI
	bC = eJ
	bD = eK
	bE = eL
	bF = eM
	bG = eN
	bH = eO
	bI = eP
	bJ = ct
e:
	lC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lC {
		goto U
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lD
	if lD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	cW = bA
	cX = bB
	cY = bC
	cZ = bD
	c0 = bE
	c1 = bF
	c2 = bG
	c3 = bH
	c4 = bI
	c5 = bJ
	c6 = bz
T:
	if cY == 0 {
		cu = cW
		cv = cX
		cw = cZ
		cx = c0
		cy = c1
		cz = c2
		cA = c3
		cB = c4
		cC = c5
		cD = c6
		goto r
	}
	aC = cW
	aD = cX
	aE = cY
	aF = cZ
	aG = c0
	aH = c1
	aI = c2
	aJ = c3
	aK = c4
	aL = c5
	aM = c6
j:
	lE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lE {
		cu = aC
		cv = aD
		cw = aF
		cx = aG
		cy = aH
		cz = aI
		cA = aJ
		cB = aK
		cC = aL
		cD = aM
		goto r
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lF
	if lF != 0 {
		cu = aC
		cv = aD
		cw = aF
		cx = aG
		cy = aH
		cz = aI
		cA = aJ
		cB = aK
		cC = aL
		cD = aM
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	cu = aC
	cv = aD
	cw = aF
	cx = aG
	cy = aH
	cz = aI
	cA = aJ
	cB = aK
	cC = aL
	cD = aM
r:
	eQ = 0
	if cB == eQ {
		c7 = cu
		c8 = cv
		c9 = eQ
		da = cw
		db = cx
		dc = cy
		dd = cz
		de = cA
		df = cC
		dg = cD
		goto s
	}
	aN = cu
	aO = cv
	aP = eQ
	aQ = cw
	aR = cx
	aS = cy
	aT = cz
	aU = cA
	aV = cB
	aW = cC
	aX = cD
k:
	lG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lG {
		c7 = aN
		c8 = aO
		c9 = aP
		da = aQ
		db = aR
		dc = aS
		dd = aT
		de = aU
		df = aW
		dg = aX
		goto s
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = lH
	if lH != 0 {
		c7 = aN
		c8 = aO
		c9 = aP
		da = aQ
		db = aR
		dc = aS
		dd = aT
		de = aU
		df = aW
		dg = aX
		goto s
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	c7 = aN
	c8 = aO
	c9 = aP
	da = aQ
	db = aR
	dc = aS
	dd = aT
	de = aU
	df = aW
	dg = aX
s:
	dh = c7
	di = c8
	dj = c9
	dk = c
	dl = da
	dm = db
	dn = dc
	do = dd
	dp = de
	dq = df
	dr = dg
t:
	lI = m.G1
	Fn393(m, lI+36288, dm, lI+1936)
	a = m.M
	eS = 0
	eT = dh
	eU = di
	eV = dj
	eW = dk
	eX = dl
	eY = dn
	eZ = do
	e0 = dp
	e1 = dq
	e2 = dr
bO:
	if eU == 0 {
		ds = eS
		aY = eT
		aZ = eV
		bV = eW
		a0 = eX
		a1 = eY
		a2 = eZ
		a3 = e0
		a4 = e1
		a5 = e2
		goto u
	}
	bK = eS
	bL = eT
	bM = eU
	bN = eV
	bO = eW
	bP = eX
	bQ = eY
	bR = eZ
	bS = e0
	bT = e1
	bU = e2
v:
	lJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lJ {
		ds = bK
		aY = bL
		aZ = bN
		bV = bO
		a0 = bP
		a1 = bQ
		a2 = bR
		a3 = bS
		a4 = bT
		a5 = bU
		goto u
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lK
	if lK != 0 {
		ds = bK
		aY = bL
		aZ = bN
		bV = bO
		a0 = bP
		a1 = bQ
		a2 = bR
		a3 = bS
		a4 = bT
		a5 = bU
		goto u
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	ds = bK
	aY = bL
	aZ = bN
	bV = bO
	a0 = bP
	a1 = bQ
	a2 = bR
	a3 = bS
	a4 = bT
	a5 = bU
u:
	if a0 == 0 {
		goto w
	}
	lL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lL {
		goto w
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = lM
	if lM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
w:
	if a1 == 0 {
		goto x
	}
	lN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < lN {
		goto x
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lO
	if lO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
x:
	if a2 == 0 {
		goto y
	}
	lP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lP {
		goto y
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lQ
	if lQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
y:
	if a3 == 0 {
		goto z
	}
	lR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lR {
		goto z
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lS
	if lS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
z:
	if a5 == 0 {
		goto A
	}
	lT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lT {
		goto A
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lU
	if lU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
A:
	if a4 == 0 {
		goto B
	}
	lV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lV {
		goto B
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lW
	if lW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
B:
	if aZ == 0 {
		goto C
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lX {
		goto C
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lY
	if lY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
C:
	if aY == 0 {
		goto D
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lZ {
		goto D
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = l3
	if l3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
D:
	l4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < l4 {
		goto V
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = l5
	if l5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
V:
	m.G0 = b + 64
	return ds
p:
	ab = 0
	dh = l1
	di = ab
	dj = ab
	dk = eR
	dl = ab
	dm = 1555
	dn = ab
	do = ab
	dp = ab
	dq = ab
	dr = ab
	goto t
bE:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto bP
	}
	ma = m.G11
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.G5
	md = m.Env.PyErr_GivenExceptionMatches(m, e7, mb)
	a = m.M
	if md == 0 {
		eR = mc
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	me = m.G5
	e8 = Fn415(m, dt)
	a = m.M
	if e8 == 0 {
		eR = me
		goto p
	}
	J = e8
	goto O
bF:
	du = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < e9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = e9 + 1
bQ:
	fa = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < fa {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = fa + 1
bR:
	fb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fb {
		goto W
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fc
	if fc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	fd = b + 48
	bX = du
	fe = 1
	a6 = dv
	goto bG
X:
	aa = 0
	dh = l1
	di = aa
	dj = aa
	dk = c
	dl = aa
	dm = 1557
	dn = aa
	do = aa
	dp = aa
	dq = aa
	dr = aa
	goto t
bH:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto bS
	}
	mn = m.G11
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_GivenExceptionMatches(m, fo, mo)
	a = m.M
	if mp == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	fp = Fn415(m, dw)
	a = m.M
	if fp == 0 {
		goto X
	}
	K = fp
	goto Q
bI:
	dx = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < fq {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = fq + 1
bT:
	fr = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < fr {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = fr + 1
bU:
	fs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fs {
		goto Y
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ft
	if ft != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	fu = b + 48
	a7 = dx
	fv = 2
	ac = dy
	goto bJ
bM:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fG {
		goto Z
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fH
	if fH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
Z:
	fI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fI {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fI + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	fJ = 0
	d = m.Env.PyObject_VectorcallMethod(m, mv, b+48, int32(-2147483645), fJ)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fK {
		goto aa
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fL
	if fL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aa:
	if d != 0 {
		goto bW
	}
	ae = 0
	p = ae
	q = fJ
	r = ae
	s = 1559
	t = ae
	u = ae
	v = ae
	w = ae
	x = ae
a:
	dh = h
	di = p
	dj = q
	dk = c
	dl = r
	dm = s
	dn = t
	do = u
	dp = v
	dq = w
	dr = x
	goto t
ab:
	by = 0
	bK = d
	bL = h
	bM = d
	bN = by
	bO = c
	bP = 0
	bQ = by
	bR = by
	bS = by
	bT = by
	bU = by
	goto v
c:
	lA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lA {
		goto ac
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = lB
	if lB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ac:
	eG = h
	eH = d
	eI = br
	eJ = bs
	eK = bt
	eL = bu
	eM = bv
	eN = bw
	eO = bx
	eP = bq
	goto bN
E:
	lz = 0
	Y = ez
	bq = lz
	br = eA
	bs = lz
	bt = eB
	bu = eC
	bv = eD
	bw = eE
	bx = eF
	goto c
ad:
	ez = lt
	eA = 0
	eB = lu
	eC = lv
	eD = lw
	eE = lx
	eF = ly
	goto E
F:
	ls = 0
	lt = ev
	lu = ew
	lv = ex
	lw = ey
	lx = ls
	ly = ls
	goto ad
ae:
	ev = lp
	ew = lq
	ex = lr
	ey = 0
	goto F
af:
	aB = 0
	bz = aB
	bA = h
	bB = d
	Z = c
	bC = aB
	bD = aB
	bE = ln
	bF = aB
	bG = aB
	bH = aB
	bI = lo
	bJ = aB
	goto e
ag:
	ln = 1565
	lo = 0
	goto af
G:
	eS = en
	eT = h
	eU = d
	eV = eo
	eW = c
	eX = ep
	eY = eq
	eZ = er
	e0 = es
	e1 = et
	e2 = eu
	goto bO
H:
	bp = 0
	en = el
	eo = em
	ep = bp
	eq = bp
	er = bp
	es = bp
	et = bp
	eu = bp
	goto G
bW:
	mw = m.G31
	if d == mw {
		goto ah
	}
	mx = m.G30
	if d == mx {
		goto ah
	}
	my = m.G5
	if d != my {
		goto bX
	}
ah:
	mz = m.G31
	fO = base.B2i32(d == mz)
bY:
	if fO == 0 {
		goto bZ
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fP + 1
	goto ab
b:
	bo = 0
	p = d
	q = D
	r = bo
	s = E
	t = bo
	u = bo
	v = bo
	w = bo
	x = bo
	goto a
bX:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if fM <= fN {
		fO = fN
		goto bY
	}
	D = fM
	E = 1560
	goto b
bZ:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fQ {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fQ + 1
b0:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	F = m.Env.PyObject_VectorcallMethod(m, mB, b+48, int32(-2147483647), dz)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fR {
		goto ai
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fS
	if fS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ai:
	if F == 0 {
		D = dz
		E = 1564
		goto b
	}
	mC = m.G31
	if F == mC {
		goto aj
	}
	mD = m.G30
	if F == mD {
		goto aj
	}
	mE = m.G5
	if F != mE {
		goto b1
	}
aj:
	mF = m.G31
	fV = base.B2i32(F == mF)
b2:
	fW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fW {
		goto ak
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fX
	if fX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	if fV == 0 {
		goto b3
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fY {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fY + 1
b4:
	fZ = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[0])))
	dA = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[6])))
	mH = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, mG, dA, mH)
	a = m.M
	if bZ == 0 {
		goto b5
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < f0 {
		a9 = bZ
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = f0 + 1
	a9 = bZ
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	f3 = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	f4 = m.Env.PyObject_VectorcallMethod(m, mM, b+48, int32(-2147483645), int32(0))
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f5 {
		goto am
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f6
	if f6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	f7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f7 {
		goto an
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f8
	if f8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
an:
	f9 = 0
	if f4 != 0 {
		el = f4
		em = f9
		goto H
	}
	D = f9
	E = 1565
	goto b
b1:
	fT = 0
	fU = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if fT <= fU {
		fV = fU
		goto b2
	}
	lp = F
	lq = fT
	lr = 1564
	goto ae
b3:
	mN = m.G31
	if h == mN {
		goto ao
	}
	mO = m.G30
	if h == mO {
		goto ao
	}
	mP = m.G5
	if h != mP {
		goto b6
	}
ao:
	mQ = m.G31
	gc = base.B2i32(h == mQ)
b7:
	if gc != 0 {
		goto b8
	}
	mR = m.G31
	if l0 == mR {
		goto ap
	}
	mS = m.G30
	if l0 == mS {
		goto ap
	}
	mT = m.G5
	if l0 != mT {
		goto b9
	}
ap:
	mU = m.G31
	le = base.B2i32(l0 == mU)
ca:
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if le == 0 {
		goto cb
	}
	if 1073741823 < cV {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cV + 1
cc:
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[6])))
	cr = Fn387(m, pV)
	a = m.M
	if cr != 0 {
		goto cd
	}
	aA = 0
	aN = h
	aO = d
	aP = aA
	aQ = aA
	aR = 1571
	aS = aA
	aT = aA
	aU = aA
	aV = c
	aW = aA
	aX = aA
	goto k
b5:
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto ce
	}
	mI = m.G11
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_GivenExceptionMatches(m, f1, mJ)
	a = m.M
	if mK == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	f2 = Fn415(m, dA)
	a = m.M
	if f2 == 0 {
		goto ag
	}
	a9 = f2
	goto al
b6:
	ga = 0
	gb = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ga <= gb {
		gc = gb
		goto b7
	}
	D = ga
	E = 1569
	goto b
b8:
	gf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gf {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gf + 1
cf:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[5])))
	G = m.Env.PyObject_VectorcallMethod(m, mW, b+48, int32(-2147483647), b0)
	a = m.M
	Fn373(m, h)
	a = m.M
	if G != 0 {
		goto cg
	}
	D = b0
	E = 1578
	goto b
b9:
	gd = 0
	ge = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if gd <= ge {
		le = ge
		goto ca
	}
	D = gd
	E = 1570
	goto b
cg:
	mX = m.G31
	if G == mX {
		goto aq
	}
	mY = m.G30
	if G == mY {
		goto aq
	}
	mZ = m.G5
	if G != mZ {
		goto ch
	}
aq:
	m0 = m.G31
	gi = base.B2i32(G == m0)
ci:
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto ar
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gk
	if gk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	if gi == 0 {
		goto cj
	}
	gl = 1579
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[9])))
	Q = Fn387(m, m2)
	a = m.M
	if Q == 0 {
		D = b0
		E = gl
		goto b
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m4 = m.G43
	if m3 == m4 {
		goto ck
	}
	b1 = Q
	gr = b + 52
	dD = 0
	gs = -2147483647
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dD
	af = Fn404(m, b1, gr, gs)
	a = m.M
	Fn373(m, dD)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gt {
		goto as
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gu
	if gu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
as:
	if af != 0 {
		goto cm
	}
	D = 0
	E = gl
	goto b
ch:
	gg = 0
	gh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if gg <= gh {
		gi = gh
		goto ci
	}
	ev = G
	ew = gg
	ex = 1578
	ey = 0
	goto F
I:
	cq = 0
	p = d
	q = eh
	r = f
	s = ei
	t = cq
	u = cq
	v = cq
	w = cq
	x = cq
	goto a
at:
	eh = 0
	ei = 1585
	goto I
au:
	cU = 0
	bK = k9
	bL = h
	bM = la
	bN = lb
	bO = c
	bP = lc
	bQ = ld
	bR = cU
	bS = cU
	bT = cU
	bU = cU
	goto v
cn:
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g8 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g8 + 1
co:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[10])))
	ai = m.Env.PyObject_VectorcallMethod(m, nx, b+48, int32(-2147483647), dK)
	a = m.M
	Fn373(m, l0)
	a = m.M
	if ai != 0 {
		goto cp
	}
	eh = dK
	ei = 1589
	goto I
cq:
	b4 = 0
	p = ah
	q = cH
	r = f
	s = 1586
	t = b4
	u = b4
	v = b4
	w = b4
	x = b4
	goto a
av:
	k9 = g4
	la = g5
	lb = g6
	lc = g7
	ld = 0
	goto au
cj:
	m7 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[11])))
	m8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(m8)+72))
	if gA == 0 {
		goto cr
	}
	m9 = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, h, gz)
	a = m.M
	z = m9
cs:
	if z != 0 {
		goto ct
	}
	D = b0
	E = 1583
	goto b
ck:
	dB = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < gm {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = gm + 1
cu:
	gn = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < gn {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = gn + 1
cv:
	gp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gp {
		goto aw
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gq
	if gq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aw:
	b1 = dB
	gr = b + 48
	dD = dC
	gs = 2
	goto cl
cm:
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gv {
		goto ax
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gw
	if gw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	gx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gx {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gx + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	cF = 0
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[12])))
	gy = m.Env.PyObject_VectorcallMethod(m, m6, b+48, int32(-2147483646), cF)
	a = m.M
	Fn373(m, af)
	a = m.M
	if gy != cF {
		g4 = gy
		g5 = af
		g6 = cF
		g7 = 0
		goto av
	}
	ba = 0
	p = af
	q = cF
	r = ba
	s = 1580
	t = ba
	u = ba
	v = ba
	w = ba
	x = ba
	goto a
cr:
	na = m.Env.PyObject_GetAttr(m, h, gz)
	a = m.M
	z = na
	goto cs
ct:
	nb = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[11])))
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(nc)+72))
	if gC == 0 {
		goto cx
	}
	nd = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, l0, gB)
	a = m.M
	A = nd
cy:
	gD = 1583
	dE = 0
	if A == dE {
		lp = z
		lq = dE
		lr = gD
		goto ae
	}
	gE = Fn578(m, z, A)
	a = m.M
	if 0 <= gE {
		goto cz
	}
	dF = 0
	ez = z
	eA = A
	eB = dE
	eC = gD
	eD = dF
	eE = dF
	eF = dF
	goto E
cx:
	ne = m.Env.PyObject_GetAttr(m, l0, gB)
	a = m.M
	A = ne
	goto cy
cz:
	if gE == 0 {
		goto cA
	}
	gF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gF {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gF + 1
cB:
	nf = *(*int32)(unsafe.Add(a, uint32(A)))
	dG = nf
	cG = z
cC:
	if 1073741823 < dG {
		f = cG
		goto J
	}
	gI = dG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gI
	if gI != 0 {
		f = cG
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f = cG
J:
	gJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gJ {
		goto ay
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gK
	if gK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b2 + 1
	if b2 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	ng = m.G31
	if l0 == ng {
		goto az
	}
	nh = m.G30
	if l0 == nh {
		goto az
	}
	ni = m.G5
	if l0 != ni {
		goto cD
	}
az:
	nj = m.G31
	gN = base.B2i32(l0 == nj)
cE:
	if gN != 0 {
		goto cn
	}
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[13])))
	L = Fn387(m, nl)
	a = m.M
	if L == 0 {
		goto at
	}
	nm = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[14])))
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if gP == 0 {
		goto cF
	}
	no = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, l0, gO)
	a = m.M
	bb = no
cG:
	if bb != 0 {
		goto cH
	}
	ag = 0
	bz = ag
	bA = h
	bB = d
	Z = L
	bC = ag
	bD = f
	bE = 1585
	bF = ag
	bG = ag
	bH = ag
	bI = ag
	bJ = ag
	goto e
cA:
	gG = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(gG <= 1073741823) {
		f = A
		goto J
	}
	gH = gG + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gH
	dG = gH
	cG = A
	goto cC
cD:
	gL = 0
	gM = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if gL <= gM {
		gN = gM
		goto cE
	}
	eh = gL
	ei = 1584
	goto I
cF:
	np = m.Env.PyObject_GetAttr(m, l0, gO)
	a = m.M
	bb = np
	goto cG
cH:
	nq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	nr = m.G43
	if nq == nr {
		goto cI
	}
	dJ = 0
	gU = b + 48 | 4
	b3 = L
	gV = -2147483645
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nt
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	ah = Fn404(m, b3, gU, gV)
	a = m.M
	Fn373(m, dJ)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gW {
		goto aA
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gX
	if gX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aA:
	gY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gY {
		goto aB
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gZ
	if gZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aB:
	if ah == 0 {
		goto at
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g0 {
		goto aC
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g1
	if g1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g2 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = g2 + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	cH = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[12])))
	g3 = m.Env.PyObject_VectorcallMethod(m, nv, b+48, int32(-2147483646), cH)
	a = m.M
	Fn373(m, ah)
	a = m.M
	if g3 == cH {
		goto cq
	}
	g4 = g3
	g5 = ah
	g6 = cH
	g7 = f
	goto av
cI:
	dH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < gQ {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = gQ + 1
cL:
	gR = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < gR {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = gR + 1
cM:
	gS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gS {
		goto aD
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gT
	if gT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aD:
	dJ = dI
	gU = b + 48
	b3 = dH
	gV = 4
	goto cJ
cp:
	g9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g9 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g9 + 1
cN:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[10])))
	bc = m.Env.PyObject_VectorcallMethod(m, nz, b+48, int32(-2147483647), cI)
	a = m.M
	Fn373(m, h)
	a = m.M
	ha = 1589
	if bc == cI {
		ev = ai
		ew = f
		ex = ha
		ey = cI
		goto F
	}
	hb = 0
	i = Fn399(m, ai, bc, hb)
	a = m.M
	if i == 0 {
		hc = 0
		ez = ai
		eA = bc
		eB = f
		eC = ha
		eD = hc
		eE = hb
		eF = hc
		goto E
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hd {
		goto aE
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = he
	if he != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aE:
	hf = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hf {
		goto aF
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hg
	if hg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aF:
	nA = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[16])))
	nB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if hi == 0 {
		goto cO
	}
	nC = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, c, hh)
	a = m.M
	aj = nC
cP:
	if aj != 0 {
		goto cQ
	}
	bm = 0
	bn = 1590
f:
	cT = 0
	p = d
	q = bm
	r = f
	s = bn
	t = i
	u = cT
	v = cT
	w = cT
	x = cT
	goto a
cO:
	nD = m.Env.PyObject_GetAttr(m, c, hh)
	a = m.M
	aj = nD
	goto cP
cQ:
	hj = 0
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[17])))
	bd = Fn552(m, aj, nF, 1, hj)
	a = m.M
	if bd != 0 {
		goto cR
	}
	hk = 0
	ic = aj
	id = 1590
	ie = hj
	ig = hk
	ih = hk
cS:
	ii = 0
	aC = h
	aD = d
	aE = ic
	aF = f
	aG = id
	aH = i
	aI = ie
	aJ = ig
	aK = ii
	aL = ii
	aM = ih
	goto j
aG:
	eg = 0
	p = d
	q = k8
	r = f
	s = 1600
	t = i
	u = g
	v = eg
	w = eg
	x = eg
	goto a
l:
	k7 = 0
	p = d
	q = cR
	r = f
	s = cS
	t = i
	u = g
	v = e
	w = k7
	x = k7
	goto a
L:
	bz = 0
	bA = h
	bB = d
	Z = eb
	bC = ec
	bD = f
	bE = ed
	bF = i
	bG = g
	bH = e
	bI = ee
	bJ = ef
	goto e
g:
	eb = cm
	ec = cn
	ed = co
	ee = cp
	ef = 0
	goto L
aH:
	k6 = 0
	aC = h
	aD = d
	aE = k3
	aF = f
	aG = k4
	aH = i
	aI = g
	aJ = e
	aK = k5
	aL = k6
	aM = k6
	goto j
h:
	k2 = 0
	aN = h
	aO = d
	aP = cj
	aQ = f
	aR = ck
	aS = i
	aT = g
	aU = e
	aV = cl
	aW = k2
	aX = k2
	goto k
i:
	oL = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[18])))
	oM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(oM)+72))
	if i2 == 0 {
		goto cT
	}
	oN = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, g, i1)
	a = m.M
	W = oN
cU:
	if W != 0 {
		goto cV
	}
	cR = 0
	cS = 1605
	goto l
aI:
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
	goto i
cW:
	ot = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(ot)+72))
	if iD == 0 {
		goto cX
	}
	ou = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, e, cM)
	a = m.M
	C = ou
cY:
	if C != 0 {
		goto cZ
	}
	cR = 0
	cS = 1604
	goto l
c0:
	oi = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[19])))
	oj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(oj)+72))
	if ik == 0 {
		goto c1
	}
	ok = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, e, ij)
	a = m.M
	am = ok
c2:
	if am != 0 {
		goto c3
	}
	cm = U
	cn = B
	co = 1602
	cp = 0
	goto g
cR:
	hl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hl {
		goto aJ
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hm
	if hm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aJ:
	hn = 0
	ho = Fn579(m, i, bd)
	a = m.M
	if !(hn <= ho) {
		b5 = 0
		bz = b5
		bA = h
		bB = d
		Z = bd
		bC = b5
		bD = f
		bE = 1590
		bF = i
		bG = b5
		bH = b5
		bI = hn
		bJ = b5
		goto e
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hp {
		goto aK
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hq
	if hq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aK:
	if ho == 0 {
		goto c4
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hr {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hr + 1
c5:
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[20])))
	b6 = Fn387(m, nH)
	a = m.M
	if b6 != 0 {
		goto c6
	}
	b7 = 0
	aC = h
	aD = d
	aE = c
	aF = f
	aG = 1592
	aH = i
	aI = b7
	aJ = b7
	aK = b7
	aL = b7
	aM = b7
	goto j
c4:
	dM = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[21])))
	hv = Fn563(m, i, nL)
	a = m.M
	if dM <= hv {
		goto c7
	}
	bm = dM
	bn = 1593
	goto f
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6
	dL = 0
	hs = m.Env.PyObject_VectorcallMethod(m, nJ, b+48, int32(-2147483646), dL)
	a = m.M
	Fn373(m, c)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ht {
		goto aL
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hu
	if hu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aL:
	if hs != 0 {
		cJ = 0
		en = hs
		eo = dL
		ep = f
		eq = i
		er = cJ
		es = cJ
		et = cJ
		eu = cJ
		goto G
	}
	bm = dL
	bn = 1592
	goto f
c7:
	if hv == 0 {
		goto c8
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hw {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hw + 1
c9:
	nM = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[22])))
	nN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if hy == 0 {
		goto da
	}
	nO = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, c, hx)
	a = m.M
	be = nO
db:
	if be != 0 {
		goto dc
	}
	hz = 0
	lt = l0
	lu = f
	lv = 1595
	lw = i
	lx = hz
	ly = hz
	goto ad
c8:
	hH = 1599
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[23])))
	R = Fn387(m, nV)
	a = m.M
	if R == 0 {
		bm = dM
		bn = hH
		goto f
	}
	nW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	nX = m.G43
	if nW == nX {
		goto dd
	}
	b8 = R
	hM = b + 52
	dP = 0
	hN = -2147483647
de:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dP
	g = Fn404(m, b8, hM, hN)
	a = m.M
	Fn373(m, dP)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hO {
		goto aM
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hP
	if hP != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aM:
	dQ = 0
	if g == dQ {
		bm = dQ
		bn = hH
		goto f
	}
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[23])))
	S = Fn387(m, nZ)
	a = m.M
	if S == 0 {
		k8 = dQ
		goto aG
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n1 = m.G43
	if n0 == n1 {
		goto df
	}
	b9 = S
	hU = b + 52
	dT = 0
	hV = -2147483647
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dT
	e = Fn404(m, b9, hU, hV)
	a = m.M
	Fn373(m, dT)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hW {
		goto aN
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hX
	if hX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aN:
	dU = 0
	if e == dU {
		k8 = dU
		goto aG
	}
	n2 = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[19])))
	n3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if hZ == 0 {
		goto dh
	}
	n4 = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, g, hY)
	a = m.M
	T = n4
di:
	if T != 0 {
		goto dj
	}
	cR = dU
	cS = 1601
	goto l
da:
	nP = m.Env.PyObject_GetAttr(m, c, hx)
	a = m.M
	be = nP
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = be
	hA = 0
	ak = m.Env.PyObject_VectorcallMethod(m, nR, b+48, int32(-2147483645), hA)
	a = m.M
	Fn373(m, l0)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hB {
		goto aO
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hC
	if hC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aO:
	if ak == 0 {
		bm = hA
		bn = 1595
		goto f
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hD {
		goto aP
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hE
	if hE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	hF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hF {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hF + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	cK = 0
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[12])))
	hG = m.Env.PyObject_VectorcallMethod(m, nT, b+48, int32(-2147483646), cK)
	a = m.M
	Fn373(m, ak)
	a = m.M
	if hG != cK {
		k9 = hG
		la = ak
		lb = cK
		lc = f
		ld = i
		goto au
	}
	cL = 0
	p = ak
	q = cK
	r = f
	s = 1596
	t = i
	u = cL
	v = cL
	w = cL
	x = cL
	goto a
dd:
	dN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hI {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hI + 1
dl:
	hJ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < hJ {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = hJ + 1
dm:
	hK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hK {
		goto aQ
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hL
	if hL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aQ:
	b8 = dN
	hM = b + 48
	dP = dO
	hN = 2
	goto de
df:
	dR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hQ {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = hQ + 1
dn:
	hR = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < hR {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = hR + 1
do:
	hS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hS {
		goto aR
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hT
	if hT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aR:
	b9 = dR
	hU = b + 48
	dT = dS
	hV = 2
	goto dg
dh:
	n5 = m.Env.PyObject_GetAttr(m, g, hY)
	a = m.M
	T = n5
	goto di
dj:
	n6 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[19])))
	n7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if h1 == 0 {
		goto dp
	}
	n8 = m.T0[h1].(func(*base.Module, int32, int32) int32)(m, e, h0)
	a = m.M
	al = n8
dq:
	h2 = 1601
	h3 = 0
	if al != 0 {
		goto dr
	}
	cm = T
	cn = 0
	co = h2
	cp = h3
	goto g
dp:
	n9 = m.Env.PyObject_GetAttr(m, e, h0)
	a = m.M
	al = n9
	goto dq
dr:
	h4 = Fn579(m, T, al)
	a = m.M
	if h4 < 0 {
		cm = T
		cn = al
		co = h2
		cp = h3
		goto g
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h5 {
		goto aS
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h6
	if h6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aS:
	h7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h7 {
		goto aT
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h8
	if h8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aT:
	oa = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[18])))
	if h4 == 0 {
		goto cW
	}
	ob = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if h9 == 0 {
		goto ds
	}
	oc = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, g, cM)
	a = m.M
	B = oc
dt:
	if B != 0 {
		goto du
	}
	cR = 0
	cS = 1602
	goto l
ds:
	od = m.Env.PyObject_GetAttr(m, g, cM)
	a = m.M
	B = od
	goto dt
du:
	oe = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[19])))
	of = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if ib == 0 {
		goto dv
	}
	og = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, g, ia)
	a = m.M
	U = og
dw:
	if U != 0 {
		goto c0
	}
	ic = B
	id = 1602
	ie = g
	ig = e
	ih = 0
	goto cS
dv:
	oh = m.Env.PyObject_GetAttr(m, g, ia)
	a = m.M
	U = oh
	goto dw
c1:
	ol = m.Env.PyObject_GetAttr(m, e, ij)
	a = m.M
	am = ol
	goto c2
c3:
	il = 0
	bf = Fn399(m, U, am, il)
	a = m.M
	if bf == 0 {
		Y = am
		bq = il
		br = U
		bs = B
		bt = f
		bu = 1602
		bv = i
		bw = g
		bx = e
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < im {
		goto aU
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = in
	if in != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	io = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < io {
		goto aV
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ip
	if ip != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aV:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[25])))
	oo = m.G5
	bg = m.Env.PyNumber_Power(m, on, bf, oo)
	a = m.M
	if bg == 0 {
		k3 = B
		k4 = 1602
		k5 = bf
		goto aH
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iq {
		goto aW
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ir
	if ir != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aW:
	an = Fn577(m, B, bg, 1)
	a = m.M
	if an == 0 {
		is = 0
		Y = bg
		bq = is
		br = is
		bs = B
		bt = f
		bu = 1602
		bv = i
		bw = g
		bx = e
		goto c
	}
	it = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < it {
		goto aX
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iu
	if iu != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aX:
	iv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iv {
		goto aY
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iw
	if iw != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aY:
	op = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[18])))
	oq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(oq)+76))
	if iy == 0 {
		goto dx
	}
	or = m.T0[iy].(func(*base.Module, int32, int32, int32) int32)(m, g, ix, an)
	a = m.M
	iz = or
dy:
	iA = 0
	if iA <= iz {
		goto dz
	}
	cj = iA
	ck = 1602
	cl = an
	goto h
dx:
	os = m.Env.PyObject_SetAttr(m, g, ix, an)
	a = m.M
	iz = os
	goto dy
dz:
	iB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iB {
		goto i
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iC
	if iC == 0 {
		i0 = an
		goto aI
	}
	goto i
cX:
	ov = m.Env.PyObject_GetAttr(m, e, cM)
	a = m.M
	C = ov
	goto cY
cZ:
	ow = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[19])))
	ox = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if iF == 0 {
		goto dA
	}
	oy = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, e, iE)
	a = m.M
	V = oy
dB:
	if V != 0 {
		goto dC
	}
	cj = 0
	ck = 1604
	cl = C
	goto h
dA:
	oz = m.Env.PyObject_GetAttr(m, e, iE)
	a = m.M
	V = oz
	goto dB
dC:
	oA = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[19])))
	oB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oB)+72))
	if iH == 0 {
		goto dD
	}
	oC = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, g, iG)
	a = m.M
	ao = oC
dE:
	iI = 1604
	if ao != 0 {
		goto dF
	}
	iJ = 0
	Y = V
	bq = C
	br = iJ
	bs = iJ
	bt = f
	bu = iI
	bv = i
	bw = g
	bx = e
	goto c
dD:
	oD = m.Env.PyObject_GetAttr(m, g, iG)
	a = m.M
	ao = oD
	goto dE
dF:
	bh = Fn399(m, V, ao, 0)
	a = m.M
	if bh == 0 {
		Y = V
		bq = C
		br = 0
		bs = ao
		bt = f
		bu = iI
		bv = i
		bw = g
		bx = e
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iK {
		goto aZ
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iL
	if iL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aZ:
	iM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iM {
		goto a0
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iN
	if iN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a0:
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[25])))
	oG = m.G5
	bi = m.Env.PyNumber_Power(m, oF, bh, oG)
	a = m.M
	if bi == 0 {
		cm = bh
		cn = 0
		co = 1604
		cp = C
		goto g
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iO {
		goto a1
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iP
	if iP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a1:
	ap = Fn577(m, C, bi, 1)
	a = m.M
	if ap == 0 {
		k3 = bi
		k4 = 1604
		k5 = C
		goto aH
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iQ {
		goto a2
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iR
	if iR != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a2:
	iS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iS {
		goto a3
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iT
	if iT != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a3:
	oH = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[18])))
	oI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(oI)+76))
	if iV == 0 {
		goto dG
	}
	oJ = m.T0[iV].(func(*base.Module, int32, int32, int32) int32)(m, e, iU, ap)
	a = m.M
	iW = oJ
dH:
	iX = 0
	if iX <= iW {
		goto dI
	}
	cm = ap
	cn = 0
	co = 1604
	cp = iX
	goto g
dG:
	oK = m.Env.PyObject_SetAttr(m, e, iU, ap)
	a = m.M
	iW = oK
	goto dH
dI:
	iY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iY {
		goto i
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iZ
	if iZ != 0 {
		goto i
	}
	i0 = ap
	goto aI
cT:
	oO = m.Env.PyObject_GetAttr(m, g, i1)
	a = m.M
	W = oO
	goto cU
cV:
	oP = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[18])))
	oQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if i4 == 0 {
		goto dJ
	}
	oR = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, e, i3)
	a = m.M
	aq = oR
dK:
	i5 = 0
	i6 = 1605
	if aq != 0 {
		goto dL
	}
	i7 = 0
	eb = W
	ec = i7
	ed = i6
	ee = i7
	ef = i5
	goto L
dJ:
	oS = m.Env.PyObject_GetAttr(m, e, i3)
	a = m.M
	aq = oS
	goto dK
dL:
	j = m.Env.PyNumber_Divmod(m, W, aq)
	a = m.M
	if j == 0 {
		eb = W
		ec = aq
		ed = i6
		ee = 0
		ef = i5
		goto L
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < i8 {
		goto a4
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = i9
	if i9 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a4:
	ja = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ja {
		goto a5
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jb
	if jb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a5:
	jc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oT = m.G21
	if jc == oT {
		goto dM
	}
	oU = m.G20
	if jc != oU {
		goto dN
	}
	jd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jd != 2 {
		ca = jd
		goto a6
	}
	je = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jf {
		jg = je
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = jf + 1
	oV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	jg = oV
dO:
	dV = *(*int32)(unsafe.Add(a, uint32(jg)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(dV)))
	if jh <= 1073741823 {
		jo = jh
		dY = dV
		jp = cN
		goto a7
	}
	cb = dV
	cc = cN
a8:
	jq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jq {
		n = cb
		l = cc
		goto m
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jr
	if jr == 0 {
		jx = j
		jy = cb
		jz = cc
		goto a9
	}
	n = cb
	l = cc
m:
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[26])))
	as = Fn573(m, o7, n, 2)
	a = m.M
	if as != 0 {
		goto dP
	}
	p = d
	q = 0
	r = f
	s = 1609
	t = i
	u = g
	v = e
	w = n
	x = l
	goto a
ba:
	cW = h
	cX = d
	cY = kX
	cZ = f
	c0 = kY
	c1 = i
	c2 = g
	c3 = e
	c4 = kZ
	c5 = k0
	c6 = k1
	goto T
bb:
	kS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kS {
		goto bc
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kT
	if kT != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bc:
	pQ = Fn558(m)
	a = m.M
	if pQ != 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kR
	kU = m.G1
	if ar != 0 {
		goto dR
	}
	kV = 24710
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kU + kV
	pR = m.G25
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_Format(m, pS, kU+49421, b+32)
	a = m.M
dQ:
	kW = 0
	kX = ar
	kY = 1605
	kZ = 0
	k0 = kW
	k1 = kW
	goto ba
a9:
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
	n = jy
	l = jz
	goto m
dT:
	js = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < js {
		goto bd
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jt
	if jt != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bd:
	o3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(o3)+112))
	ar = m.T0[dZ].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ar != 0 {
		goto dU
	}
	kR = 0
	goto bb
be:
	cj = 0
	ck = 1605
	cl = j
	goto h
dN:
	y = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if y != 0 {
		goto dT
	}
	goto be
a7:
	*(*int32)(unsafe.Add(a, uint32(dY))) = jo + 1
	cb = dY
	cc = jp
	goto a8
dV:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jm {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = jm + 1
dW:
	dX = *(*int32)(unsafe.Add(a, uint32(j)+20))
	jn = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741824 <= jn {
		cb = dX
		cc = cO
		goto a8
	}
	jo = jn
	dY = dX
	jp = cO
	goto a7
a6:
	if ca < 3 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	oW = m.G1
	oX = m.G25
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_Format(m, oY, oW+98363, b)
	a = m.M
	goto be
dM:
	ji = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ji == 2 {
		goto dV
	}
	ca = ji
	goto a6
dX:
	dW = 0
	jj = 1605
	if ca < dW {
		cj = dW
		ck = jj
		cl = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ca
	jk = m.G1
	if ca == 1 {
		goto dY
	}
	jl = 24710
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jk + jl
	o0 = m.G25
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = m.Env.PyErr_Format(m, o1, jk+49421, b+16)
	a = m.M
	cj = dW
	ck = jj
	cl = j
	goto h
dY:
	jl = 98896
	goto dZ
dU:
	cd = m.T0[dZ].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if cd == 0 {
		kR = 1
		goto bb
	}
	ju = 0
	o4 = m.T0[dZ].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	o5 = Fn561(m, o4)
	a = m.M
	if !(ju <= o5) {
		Y = y
		bq = ju
		br = cd
		bs = ar
		bt = f
		bu = 1605
		bv = i
		bw = g
		bx = e
		goto c
	}
	jv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jv {
		n = cd
		l = ar
		goto m
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jw
	if jw != 0 {
		n = cd
		l = ar
		goto m
	}
	jx = y
	jy = cd
	jz = ar
	goto a9
dP:
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[17])))
	bj = Fn663(m, l, o9)
	a = m.M
	if bj == 0 {
		aN = h
		aO = d
		aP = 0
		aQ = f
		aR = 1609
		aS = i
		aT = g
		aU = e
		aV = as
		aW = n
		aX = l
		goto k
	}
	jA = 0
	at = Fn595(m, as, bj, jA)
	a = m.M
	if at != 0 {
		goto d0
	}
	d7 = bj
	d8 = jA
	d9 = 1609
	ea = as
bf:
	bz = l
	bA = h
	bB = d
	Z = d7
	bC = d8
	bD = f
	bE = d9
	bF = i
	bG = g
	bH = e
	bI = ea
	bJ = n
	goto e
d0:
	jB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jB {
		goto bg
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jC
	if jC != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bg:
	jD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jD {
		goto bh
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jE
	if jE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bh:
	pa = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[18])))
	pb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if jG == 0 {
		goto d1
	}
	pc = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, e, jF)
	a = m.M
	au = pc
d2:
	if au != 0 {
		goto d3
	}
	aC = h
	aD = d
	aE = at
	aF = f
	aG = 1609
	aH = i
	aI = g
	aJ = e
	aK = 0
	aL = n
	aM = l
	goto j
d1:
	pd = m.Env.PyObject_GetAttr(m, e, jF)
	a = m.M
	au = pd
	goto d2
d3:
	jH = 0
	jI = Fn564(m, at, au)
	a = m.M
	if !(jH <= jI) {
		d7 = au
		d8 = at
		d9 = 1609
		ea = jH
		goto bf
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jJ {
		goto bi
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jK
	if jK != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bi:
	jL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jL {
		goto bj
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jM
	if jM != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bj:
	if jI != 0 {
		goto d4
	}
	k = n
	H = l
M:
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[27])))
	N = Fn387(m, pl)
	a = m.M
	if N != 0 {
		goto d5
	}
	ka = 0
d6:
	ax = ka
	ay = 1613
	az = k
d:
	p = d
	q = ax
	r = f
	s = ay
	t = i
	u = g
	v = e
	w = az
	x = H
	goto a
d4:
	pe = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[18])))
	pf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(pf)+72))
	if jO == 0 {
		goto d7
	}
	pg = m.T0[jO].(func(*base.Module, int32, int32) int32)(m, e, jN)
	a = m.M
	av = pg
d8:
	if av != 0 {
		goto d9
	}
	p = d
	q = 0
	r = f
	s = 1610
	t = i
	u = g
	v = e
	w = n
	x = l
	goto a
d7:
	ph = m.Env.PyObject_GetAttr(m, e, jN)
	a = m.M
	av = ph
	goto d8
d9:
	ce = Fn399(m, n, av, 1)
	a = m.M
	if ce == 0 {
		jP = 0
		d7 = av
		d8 = jP
		d9 = 1610
		ea = jP
		goto bf
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jQ {
		goto bk
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jR
	if jR != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bk:
	jS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jS {
		goto bl
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jT
	if jT != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bl:
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[17])))
	jU = 1
	cP = Fn552(m, l, pj, jU, jU)
	a = m.M
	if cP == 0 {
		p = d
		q = 0
		r = f
		s = 1611
		t = i
		u = g
		v = e
		w = ce
		x = l
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jV {
		k = ce
		H = cP
		goto M
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jW
	if jW != 0 {
		k = ce
		H = cP
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	k = ce
	H = cP
	goto M
bm:
	aN = h
	aO = d
	aP = kN
	aQ = f
	aR = kO
	aS = i
	aT = g
	aU = e
	aV = kP
	aW = kQ
	aX = H
	goto k
bn:
	kN = kK
	kO = kL
	kP = kM
	kQ = k
	goto bm
ea:
	ps = m.G31
	if I == ps {
		goto bo
	}
	pt = m.G30
	if I == pt {
		goto bo
	}
	pu = m.G5
	if I != pu {
		goto eb
	}
bo:
	pv = m.G31
	kd = base.B2i32(I == pv)
ec:
	ke = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ke {
		goto bp
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kf
	if kf != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bp:
	if kd != 0 {
		goto ed
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kg {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kg + 1
ee:
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[20])))
	cg = Fn387(m, px)
	a = m.M
	if cg != 0 {
		goto ef
	}
	kK = 0
	kL = 1616
	kM = c
	goto bn
d5:
	pm = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[16])))
	pn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(pn)+72))
	if jY == 0 {
		goto eg
	}
	po = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, c, jX)
	a = m.M
	bk = po
eh:
	if bk != 0 {
		goto ei
	}
	kK = 0
	kL = 1613
	kM = N
	goto bn
eg:
	pp = m.Env.PyObject_GetAttr(m, c, jX)
	a = m.M
	bk = pp
	goto eh
ei:
	pq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	pr = m.G43
	if pq == pr {
		goto ej
	}
	j3 = b + 52
	d2 = 0
	j4 = -2147483646
	cf = N
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	I = Fn404(m, cf, j3, j4)
	a = m.M
	Fn373(m, d2)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < j5 {
		goto bq
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = j6
	if j6 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bq:
	j7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < j7 {
		goto br
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = j8
	if j8 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
br:
	j9 = 0
	if I != 0 {
		goto ea
	}
	ka = j9
	goto d6
ej:
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jZ {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = jZ + 1
el:
	j0 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < j0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = j0 + 1
em:
	j1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < j1 {
		goto bs
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = j2
	if j2 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bs:
	j3 = b + 48
	d2 = d1
	j4 = 3
	cf = d0
	goto ek
eb:
	kb = 0
	kc = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if kb <= kc {
		kd = kc
		goto ec
	}
	kX = I
	kY = 1613
	kZ = kb
	k0 = k
	k1 = H
	goto ba
ed:
	pA = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[14])))
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(pB)+72))
	if kl == 0 {
		goto en
	}
	pC = m.T0[kl].(func(*base.Module, int32, int32) int32)(m, l0, kk)
	a = m.M
	X = pC
eo:
	if X != 0 {
		goto ep
	}
	ax = j9
	ay = 1619
	az = k
	goto d
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	d3 = 0
	kh = m.Env.PyObject_VectorcallMethod(m, pz, b+48, int32(-2147483646), d3)
	a = m.M
	Fn373(m, c)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ki {
		goto bt
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kj
	if kj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bt:
	if kh != 0 {
		en = kh
		eo = d3
		ep = f
		eq = i
		er = g
		es = e
		et = k
		eu = H
		goto G
	}
	ax = d3
	ay = 1616
	az = k
	goto d
en:
	pD = m.Env.PyObject_GetAttr(m, l0, kk)
	a = m.M
	X = pD
	goto eo
ep:
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[28])))
	km = Fn405(m, k, pF)
	a = m.M
	if 0 <= km {
		goto eq
	}
	kJ = 1620
er:
	ax = X
	ay = kJ
	az = k
	goto d
eq:
	if km != 0 {
		goto es
	}
	O = X
	o = k
N:
	kr = 1624
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[13])))
	P = Fn387(m, pJ)
	a = m.M
	if P == 0 {
		ax = O
		ay = kr
		az = o
		goto d
	}
	pK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pL = m.G17
	if pK != pL {
		goto et
	}
	ks = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ks {
		bl = o
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ks + 1
	bl = o
bu:
	pM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	pN = m.G43
	if pM == pN {
		goto eu
	}
	d6 = 0
	ky = b + 48 | 4
	kz = -2147483645
	ci = P
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	aw = Fn404(m, ci, ky, kz)
	a = m.M
	Fn373(m, d6)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kA {
		goto bv
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kB
	if kB != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bv:
	kC = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kC {
		goto bw
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kD
	if kD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bw:
	if aw == 0 {
		ax = O
		ay = kr
		az = o
		goto d
	}
	kE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kE {
		goto bx
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kF
	if kF != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bx:
	kG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kG {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = kG + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[12])))
	kH = 0
	kI = m.Env.PyObject_VectorcallMethod(m, pP, b+48, int32(-2147483646), kH)
	a = m.M
	Fn373(m, aw)
	a = m.M
	if kI == kH {
		goto ex
	}
	bK = kI
	bL = h
	bM = aw
	bN = O
	bO = c
	bP = f
	bQ = i
	bR = g
	bS = e
	bT = o
	bU = H
	goto v
es:
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[17])))
	ch = Fn574(m, pH, X, 1)
	a = m.M
	if ch == 0 {
		kJ = 1621
		goto er
	}
	kn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kn {
		goto by
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ko
	if ko != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
by:
	cQ = m.Env.PyNumber_Negative(m, k)
	a = m.M
	if cQ == 0 {
		ax = ch
		ay = 1622
		az = k
		goto d
	}
	kp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kp {
		O = ch
		o = cQ
		goto N
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kq
	if kq != 0 {
		O = ch
		o = cQ
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	O = ch
	o = cQ
	goto N
et:
	kt = m.Env.PyObject_Str(m, o)
	a = m.M
	if kt != 0 {
		bl = kt
		goto bu
	}
	kN = O
	kO = 1624
	kP = P
	kQ = o
	goto bm
eu:
	d4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < ku {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = ku + 1
ey:
	kv = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < kv {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = kv + 1
ez:
	kw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kw {
		goto bz
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kx
	if kx != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bz:
	d6 = d5
	ky = b + 48
	kz = 4
	ci = d4
	goto ev
ex:
	p = aw
	q = O
	r = f
	s = 1625
	t = i
	u = g
	v = e
	w = o
	x = H
	goto a
dR:
	kV = 98896
	goto dS
cb:
	if 1073741823 < cV {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cV + 1
eA:
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[29])))
	cs = Fn387(m, pZ)
	a = m.M
	if cs != 0 {
		goto eB
	}
	ln = 1574
	lo = 0
	goto af
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	lf = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pW
	pX = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	ej = 0
	lg = m.Env.PyObject_VectorcallMethod(m, pX, b+48, int32(-2147483645), ej)
	a = m.M
	Fn373(m, c)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lh {
		goto bA
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = li
	if li != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bA:
	if lg != 0 {
		el = lg
		em = ej
		goto H
	}
	D = ej
	E = 1571
	goto b
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	lj = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	ek = 0
	lk = m.Env.PyObject_VectorcallMethod(m, p1, b+48, int32(-2147483645), ek)
	a = m.M
	Fn373(m, c)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ll {
		goto bB
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = lm
	if lm != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bB:
	if lk != 0 {
		el = lk
		em = ek
		goto H
	}
	D = ek
	E = 1574
	goto b
}
func Fn741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var lt, b, e7, lu, e8, lv, d1, lw, cm, e9, fa, lx, ly, lz, fb, ah int32
	var lA, lB, d2, d3, fc, fd, fe, ff, fg, cn, fh, bk, fi, dw, fj, fk int32
	var fl, fm, lC, fn, lD, fo, lE, c, fp, lF, aX, fq, lG, lH, d, fr int32
	var fs, ft, fu, fv, lI, lJ, lK, lL, fw, fx, d4, fy, lM, fz, fA, fB int32
	var dx, lN, lO, Y, fC, fD, lP, fE, fF, lQ, lR, lS, fG, lT, fH, lU int32
	var co, fI, fJ, fK, lV, d5, lW, dy, fL, fM, lX, lY, lZ, d6, fN, l2 int32
	var l3, l4, l5, fO, fP, fQ, fR, l6, l7, fS, fT, d7, l8, l9, bl, fU int32
	var ma, mb, fV, fW, fX, fY, mc, md, ak, me, mf, d8, d9, fZ, f0, f1 int32
	var f2, ea, cp, f3, f4, f5, f6, f7, l, mg, f8, mh, f9, mi, mj, e int32
	var ga, dz, mk, ml, f, aY, mm, gb, mn, gc, mo, mp, aZ, eb, mq, mr int32
	var gd, ge, gf, ms, gg, mt, gh, mu, mv, a0, dA, mw, mx, bm, gi, gj int32
	var gk, my, mz, Z, gl, gm, mA, mB, gn, gp, gq, mC, dB, ec, gr, al int32
	var gs, gt, gu, bn, gv, gw, gx, mD, mE, ac, mF, gy, mG, gz, mH, mI int32
	var a1, gA, gB, ed, mJ, mK, cq, gC, gD, mL, mM, ee, ef, gE, gF, gG int32
	var gH, eg, gI, gJ, cr, gK, mN, mO, dC, gL, gM, gN, gO, gP, gQ, w int32
	var mP, gR, mQ, gS, mR, mS, a2, mT, mU, gT, gU, gV, gW, eh, mV, mW int32
	var bo, bp, gX, gY, ei, mX, mY, bq, gZ, g0, g1, mZ, m0, aa, g2, g3 int32
	var m1, m2, g4, g5, g6, m3, dD, ej, g7, am, g8, g9, ha, br, hb, hc int32
	var hd, m4, m5, ad, he, ek, m6, m7, bs, cs, hf, m8, m9, ct, hg, hh int32
	var na, nb, el, em, hi, hj, hk, hl, en, hm, cu, hn, ho, nc, nd, dE int32
	var hp, hq, hr, hs, ht, hu, x, ne, hv, nf, hw, ng, nh, a3, ni, nj int32
	var hx, hy, hz, hA, bt, hB, hC, hD, nk, nl, ab, hE, nm, nn, bu, no int32
	var np, bv, hF, hG, nq, nr, bw, hH, hI, ns, nt, bx, hJ, hK, cv, nu int32
	var nv, eo, ep, hL, hM, hN, hO, eq, hP, hQ, cw, nw, nx, dF, hR, hS int32
	var hT, hU, hV, hW, hX, hY, y, ny, hZ, nz, h0, nA, nB, a4, nC, nD int32
	var h1, h2, h3, by, nE, nF, bz, h4, h5, h6, h7, h8, h9, nG, nH, N int32
	var ia, nI, nJ, bA, nK, nL, a5, ib, ic, id, bB, ie, nM, nN, cx, ig int32
	var ih, nO, nP, er, es, ii, ij, ik, il, et, im, in, cy, nQ, nR, dG int32
	var io, ip, iq, ir, is, it, iu, iv, z, iw, nS, nT, an, nU, nV, eu int32
	var ev, ix, iy, iz, iA, cz, ew, iB, iC, g, iD, iE, ex, nW, iF, nX int32
	var iG, nY, nZ, ae, cA, n0, iH, n1, iI, n2, n3, k, bC, n4, iJ, n5 int32
	var iK, n6, n7, a6, iL, n8, n9, iM, iN, iO, iP, dH, iQ, iR, i, oa int32
	var ey, iS, ob, oc, ez, od, oe, iT, eA, iU, eB, j, ai, ao, ap, cB int32
	var of, og, eC, eD, iV, iW, iX, iY, eE, iZ, i0, cC, n, i1, i2, i3 int32
	var i4, cD, i5, i6, oh, oi, i7, i8, dI, i9, oj, ja, eF, jb, jc, cE int32
	var ok, ol, om, on, jd, je, oo, op, oq, dJ, jf, eG, jg, jh, eH, ji int32
	var cF, cG, jj, jk, O, jl, jm, or, eI, a7, cH, os, ot, jn, jo, jp int32
	var jq, jr, p, h, ou, ov, js, jt, a8, ju, jv, jw, bD, bE, jx, jy int32
	var ow, ox, bF, jz, jA, oy, oz, oA, bG, jB, jC, oB, oC, bH, jD, jE int32
	var af, jF, jG, oD, oE, oF, oG, jH, jI, jJ, jK, oH, oI, eJ, jL, jM int32
	var oJ, oK, jN, jO, oL, oM, aj, oN, oO, jP, jQ, jR, q, r, s, t int32
	var u, jS, cI, jT, P, bI, oP, oQ, eK, eL, jU, jV, jW, jX, eM, jY int32
	var cJ, jZ, oR, oS, dK, j0, j1, j2, j3, j4, j5, cK, cL, cM, cN, cO int32
	var cP, cQ, dL, dM, dN, j6, j7, j8, oT, j9, ka, oU, oV, oW, dO, dP int32
	var dQ, bJ, dR, dS, kb, kc, kd, ke, kf, kg, eN, kh, ki, kj, kk, kl int32
	var bK, km, dT, bL, o, Q, R, S, T, U, V, kn, eO, oX, oY, v int32
	var ko, kp, kq, oZ, o0, cR, kr, o1, o2, ks, bM, kt, ku, kv, o3, o4 int32
	var bN, kw, kx, o5, ky, o6, kz, o7, o8, kA, kB, kC, kD, bO, bP, bQ int32
	var bR, bS, W, X, bT, eP, eQ, eR, eS, eT, eU, kE, kF, aq, kG, ar int32
	var kH, kI, kJ, dU, dV, dW, bU, dX, dY, dZ, d0, kK, kL, cS, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, kM, kN, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, kO, kP, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, a9, ba, bb int32
	var bc, bd, be, bf, cj, bg, bh, bi, bj, k5, dj, aG, aH, aI, A, B int32
	var C, D, E, F, G, H, I, J, K, L, k6, aJ, aK, aL, aM, ag int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, k7, k8, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, k9, la, lb, lc, ld, le, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, lo, lp, lq, aW, ck, cl, lr, ls int32
	var o9 float64
	_, _, _ = on, oq, oW
	lt = m.G0
	b = lt - 64
	m.G0 = b
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e7 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e7 + 1
bL:
	lu = m.G5
	if l1 != lu {
		c = l1
		goto v
	}
	e8 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[0])))
	d1 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[3])))
	lw = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, lv, d1, lw)
	a = m.M
	if cm == 0 {
		goto bM
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < e9 {
		ah = cm
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = e9 + 1
	ah = cm
N:
	lA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	lB = m.G43
	if lA == lB {
		goto bN
	}
	fg = b + 52
	cn = ah
	fh = -2147483648
	bk = 0
bO:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	dw = Fn404(m, cn, fg, fh)
	a = m.M
	if bk == fi {
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fj {
		goto w
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fk
	if fk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
w:
	fl = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fl {
		goto O
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = fm
	if fm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
O:
	if dw == 0 {
		goto x
	}
	lC = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < fn {
		c = dw
		goto v
	}
	lD = m.G5
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = fo
	if fo != 0 {
		c = dw
		goto v
	}
	lE = m.G5
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
	c = dw
v:
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fp {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fp + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	lF = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[32])))
	if aX == 0 {
		goto bQ
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fq + 1
bR:
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[4])))
	d = m.Env.PyObject_VectorcallMethod(m, lH, b+48, int32(-2147483647), aX)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fr {
		goto P
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fs
	if fs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
P:
	ft = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ft {
		goto Q
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fu
	if fu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	if d != 0 {
		goto bS
	}
	fv = m.G1
	Fn393(m, fv+36567, 3108, fv+1936)
	a = m.M
	aW = c
	ck = b
	cl = 0
j:
	lr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lr {
		goto R
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ls
	if ls != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
R:
	m.G0 = ck + 64
	return cl
S:
	if dn == 0 {
		goto y
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < k9 {
		goto y
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = la
	if la != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
y:
	if dp == 0 {
		goto z
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lb {
		goto z
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lc
	if lc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
z:
	if dv == 0 {
		goto A
	}
	ld = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ld {
		goto A
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = le
	if le != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
A:
	if du == 0 {
		goto B
	}
	lf = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < lf {
		goto B
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = lg
	if lg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
B:
	if dt == 0 {
		goto C
	}
	lh = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lh {
		goto C
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = li
	if li != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
C:
	if dk == 0 {
		goto D
	}
	lj = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lj {
		goto D
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lk
	if lk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
D:
	if ds == 0 {
		goto E
	}
	ll = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ll {
		goto E
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lm
	if lm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
E:
	if dq == 0 {
		goto F
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ln {
		goto F
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = lo
	if lo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
F:
	if do == 0 {
		aW = dl
		ck = dm
		cl = dr
		goto j
	}
	lp = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lp {
		aW = dl
		ck = dm
		cl = dr
		goto j
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lq
	if lq != 0 {
		aW = dl
		ck = dm
		cl = dr
		goto j
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	aW = dl
	ck = dm
	cl = dr
	goto j
d:
	k7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k7 {
		goto T
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = k8
	if k8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	dk = aK
	dl = aL
	dm = aM
	dn = aN
	do = aO
	dp = aP
	dq = aQ
	dr = aR
	ds = aS
	dt = aT
	du = aU
	dv = aV
	goto S
U:
	aJ = 0
	aK = aJ
	aL = c
	aM = b
	ag = d
	aN = 0
	aO = aJ
	aP = aJ
	aQ = aJ
	aR = d
	aS = aJ
	aT = aJ
	aU = aJ
	aV = aJ
	goto d
a:
	k6 = m.G1
	Fn393(m, k6+36567, H, k6+1936)
	a = m.M
	aK = A
	aL = B
	aM = b
	ag = C
	aN = D
	aO = E
	aP = F
	aQ = G
	aR = 0
	aS = I
	aT = J
	aU = K
	aV = L
	goto d
e:
	aI = 0
	A = aI
	B = c
	C = d
	D = aI
	E = aG
	F = aI
	G = aI
	H = aH
	I = aI
	J = aI
	K = aI
	L = aI
	goto a
g:
	k5 = m.G1
	Fn393(m, k5+36567, cj, k5+1936)
	a = m.M
	dj = 0
	if bc == dj {
		dk = a9
		dl = ba
		dm = bb
		dn = bd
		do = dj
		dp = be
		dq = bf
		dr = dj
		ds = bg
		dt = bh
		du = bi
		dv = bj
		goto S
	}
	aK = a9
	aL = ba
	aM = bb
	ag = bc
	aN = bd
	aO = dj
	aP = be
	aQ = bf
	aR = dj
	aS = bg
	aT = bh
	aU = bi
	aV = bj
	goto d
V:
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
	a9 = k1
	ba = kS
	bb = kT
	bc = kU
	bd = kV
	be = kX
	bf = kY
	cj = kZ
	bg = kW
	bh = k2
	bi = k3
	bj = k4
	goto g
m:
	kQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kQ {
		a9 = b7
		ba = b8
		bb = b
		bc = b9
		bd = ca
		be = cb
		bf = cc
		cj = cd
		bg = cf
		bh = cg
		bi = ch
		bj = ci
		goto g
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kR
	if kR != 0 {
		a9 = b7
		ba = b8
		bb = b
		bc = b9
		bd = ca
		be = cb
		bf = cc
		cj = cd
		bg = cf
		bh = cg
		bi = ch
		bj = ci
		goto g
	}
	kS = b8
	kT = b
	kU = b9
	kV = ca
	kW = cf
	kX = cb
	kY = cc
	kZ = cd
	k0 = ce
	k1 = b7
	k2 = cg
	k3 = ch
	k4 = ci
	goto V
k:
	if b2 == 0 {
		a9 = bV
		ba = bW
		bb = b
		bc = bX
		bd = bY
		be = bZ
		bf = b0
		cj = b1
		bg = b3
		bh = b4
		bi = b5
		bj = b6
		goto g
	}
	b7 = bV
	b8 = bW
	b9 = bX
	ca = bY
	cb = bZ
	cc = b0
	cd = b1
	ce = b2
	cf = b3
	cg = b4
	ch = b5
	ci = b6
	goto m
G:
	kO = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kO {
		bV = c6
		bW = c7
		bX = c8
		bY = c9
		bZ = da
		b0 = db
		b1 = dc
		b2 = dd
		b3 = de
		b4 = df
		b5 = dg
		b6 = dh
		goto k
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kP
	if kP != 0 {
		bV = c6
		bW = c7
		bX = c8
		bY = c9
		bZ = da
		b0 = db
		b1 = dc
		b2 = dd
		b3 = de
		b4 = df
		b5 = dg
		b6 = dh
		goto k
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	bV = c6
	bW = c7
	bX = c8
	bY = c9
	bZ = da
	b0 = db
	b1 = dc
	b2 = dd
	b3 = de
	b4 = df
	b5 = dg
	b6 = dh
	goto k
n:
	if c5 == 0 {
		bV = cT
		bW = cU
		bX = cV
		bY = cW
		bZ = cX
		b0 = cY
		b1 = cZ
		b2 = c0
		b3 = c1
		b4 = c2
		b5 = c3
		b6 = c4
		goto k
	}
	c6 = cT
	c7 = cU
	c8 = cV
	c9 = cW
	da = cX
	db = cY
	dc = cZ
	dd = c0
	de = c1
	df = c2
	dg = c3
	dh = c4
	di = c5
	goto G
h:
	kM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kM {
		cT = as
		cU = at
		cV = au
		cW = av
		cX = aw
		cY = ax
		cZ = ay
		c0 = az
		c1 = aA
		c2 = aB
		c3 = aC
		c4 = aD
		c5 = aF
		goto n
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kN
	if kN != 0 {
		cT = as
		cU = at
		cV = au
		cW = av
		cX = aw
		cY = ax
		cZ = ay
		c0 = az
		c1 = aA
		c2 = aB
		c3 = aC
		c4 = aD
		c5 = aF
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	cT = as
	cU = at
	cV = au
	cW = av
	cX = aw
	cY = ax
	cZ = ay
	c0 = az
	c1 = aA
	c2 = aB
	c3 = aC
	c4 = aD
	c5 = aF
	goto n
W:
	if e5 == 0 {
		cT = eV
		cU = c
		cV = d
		cW = eW
		cX = eX
		cY = eY
		cZ = eZ
		c0 = e0
		c1 = e1
		c2 = e2
		c3 = e3
		c4 = e4
		c5 = e6
		goto n
	}
	as = eV
	at = c
	au = d
	av = eW
	aw = eX
	ax = eY
	ay = eZ
	az = e0
	aA = e1
	aB = e2
	aC = e3
	aD = e4
	aE = e5
	aF = e6
	goto h
o:
	kK = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kK {
		goto X
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kL
	if kL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
X:
	cS = 0
	eV = cS
	eW = dV
	eX = dW
	eY = cS
	eZ = dX
	e0 = dY
	e1 = cS
	e2 = cS
	e3 = cS
	e4 = 0
	e5 = dZ
	e6 = d0
	goto W
Y:
	dU = 0
	dV = dU
	dW = dU
	bU = kH
	dX = kI
	dY = kJ
	dZ = dU
	d0 = dU
	goto o
Z:
	ar = 0
	aK = ar
	aL = c
	aM = b
	ag = d
	aN = 0
	aO = ar
	aP = ar
	aQ = ar
	aR = dy
	aS = ar
	aT = ar
	aU = ar
	aV = ar
	goto d
aa:
	aG = kG
	aH = 3114
	goto e
ab:
	aq = 0
	aK = aq
	aL = c
	aM = b
	ag = d
	aN = aq
	aO = kE
	aP = aq
	aQ = aq
	aR = kF
	aS = aq
	aT = aq
	aU = aq
	aV = aq
	goto d
H:
	dV = e
	dW = f
	bU = eR
	dX = eS
	dY = eT
	dZ = 0
	d0 = eU
	goto o
I:
	eR = eP
	eS = 3136
	eT = eQ
	eU = 0
	goto H
c:
	bT = 0
	A = bT
	B = c
	C = d
	D = e
	E = W
	F = f
	G = bT
	H = X
	I = bT
	J = bT
	K = bT
	L = bT
	goto a
ac:
	W = 0
	X = 3136
	goto c
ad:
	W = 0
	X = 3138
	goto c
i:
	bS = 0
	as = bS
	at = c
	au = d
	av = e
	aw = f
	ax = bS
	ay = bO
	az = bP
	aA = bS
	aB = bS
	aC = bS
	aD = bS
	aE = bQ
	aF = bR
	goto h
f:
	kn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kn {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kn + 1
bT:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[33])))
	v = m.Env.PyObject_VectorcallMethod(m, oY, b+48, int32(-2147483647), eO)
	a = m.M
	Fn373(m, c)
	a = m.M
	if v != 0 {
		goto bU
	}
	A = V
	B = c
	C = o
	D = e
	E = eO
	F = f
	G = T
	H = 3169
	I = U
	J = Q
	K = R
	L = S
	goto a
p:
	bL = 0
	o = dT
	Q = bL
	R = bL
	S = bL
	T = bL
	U = bL
	V = bL
	goto f
ae:
	W = 0
	X = 3139
	goto c
af:
	bO = 3139
	bP = ei
	bQ = km
	bR = 0
	goto i
ag:
	W = 0
	X = 3141
	goto c
ah:
	W = 0
	X = 3142
	goto c
ai:
	W = 0
	X = 3144
	goto c
aj:
	bK = 0
	c6 = bK
	c7 = c
	c8 = d
	c9 = e
	da = f
	db = bK
	dc = kj
	dd = kk
	de = bK
	df = bK
	dg = bK
	dh = bK
	di = kl
	goto G
ak:
	bO = 3144
	bP = 0
	bQ = ki
	bR = ab
	goto i
al:
	eR = kh
	eS = 3144
	eT = 0
	eU = ab
	goto H
am:
	W = 0
	X = 3145
	goto c
an:
	W = 0
	X = 3147
	goto c
ao:
	eN = 0
	A = eN
	B = c
	C = d
	D = e
	E = kf
	F = f
	G = eN
	H = kg
	I = eN
	J = k
	K = ae
	L = g
	goto a
q:
	kb = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kb {
		goto ap
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kc
	if kc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ap:
	kd = m.G1
	Fn393(m, kd+36567, dP, kd+1936)
	a = m.M
	ke = 0
	aK = dO
	aL = c
	aM = b
	ag = d
	aN = e
	aO = ke
	aP = f
	aQ = dQ
	aR = ke
	aS = dR
	aT = k
	aU = dS
	aV = g
	goto d
aq:
	j7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < j7 {
		goto ar
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = j8
	if j8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	oT = Fn558(m)
	a = m.M
	if oT != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j6
	j9 = m.G1
	if a7 != 0 {
		goto bW
	}
	ka = 24710
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j9 + ka
	oU = m.G25
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_Format(m, oV, j9+49421, b+32)
	a = m.M
bV:
	eV = j
	eW = e
	eX = f
	eY = ao
	eZ = 3160
	e0 = 0
	e1 = ap
	e2 = k
	e3 = i
	e4 = g
	e5 = a7
	e6 = 0
	goto W
r:
	dO = j
	dP = 3161
	dQ = p
	bJ = dN
	dR = h
	dS = i
	goto q
s:
	A = j
	B = c
	C = d
	D = e
	E = dL
	F = f
	G = p
	H = dM
	I = h
	J = k
	K = i
	L = g
	goto a
as:
	dL = cD
	dM = 3161
	goto s
l:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = cK
	Q = cL
	R = cM
	S = cN
	T = cO
	U = cP
	V = cQ
	goto f
J:
	oP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	oQ = m.G43
	if oP == oQ {
		goto bY
	}
	eM = 0
	jY = -2147483645
	cJ = aj
	jZ = iU
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	dK = Fn404(m, cJ, jZ, jY)
	a = m.M
	Fn373(m, eM)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < j0 {
		goto at
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = j1
	if j1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
at:
	j2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < j2 {
		goto au
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = j3
	if j3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
au:
	if dK != 0 {
		goto b0
	}
	dL = 0
	dM = jO
	goto s
b:
	jS = *(*int32)(unsafe.Add(a, uint32(u)))
	if jS <= 1073741823 {
		goto b1
	}
	cI = 0
	a9 = cI
	ba = c
	bb = b
	bc = q
	bd = r
	be = s
	bf = 0
	cj = t
	bg = cI
	bh = cI
	bi = cI
	bj = cI
	goto g
av:
	if fz == 0 {
		goto b2
	}
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fA {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fA + 1
	goto U
x:
	fy = m.G1
	Fn393(m, fy+36567, 3105, fy+1936)
	a = m.M
	lM = m.G5
	aW = lM
	ck = b
	cl = 0
	goto j
bM:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto b3
	}
	lx = m.G11
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, fa, ly)
	a = m.M
	if lz == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	fb = Fn415(m, d1)
	a = m.M
	if fb == 0 {
		goto x
	}
	ah = fb
	goto N
bN:
	d2 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < fc {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = fc + 1
b4:
	fd = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < fd {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = fd + 1
b5:
	fe = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fe {
		goto aw
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ff
	if ff != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aw:
	fg = b + 48
	cn = d2
	fh = 1
	bk = d3
	goto bO
bQ:
	d4 = 0
	q = d4
	r = d4
	s = d4
	t = 3108
	u = l0
	goto b
bS:
	lI = m.G31
	if d == lI {
		goto ax
	}
	lJ = m.G30
	if d == lJ {
		goto ax
	}
	lK = m.G5
	if d != lK {
		goto b6
	}
ax:
	lL = m.G31
	fz = base.B2i32(d == lL)
	goto av
b6:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if fw <= fx {
		fz = fx
		goto av
	}
	aG = fw
	aH = 3109
	goto e
b2:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fB {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fB + 1
b7:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	Y = m.Env.PyObject_VectorcallMethod(m, lO, b+48, int32(-2147483647), dx)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fC {
		goto ay
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fD
	if fD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ay:
	if Y == 0 {
		aG = dx
		aH = 3113
		goto e
	}
	lP = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[34])))
	if Y != fE {
		goto b8
	}
	co = 1
t:
	fI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fI {
		goto az
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fJ
	if fJ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	if co == 0 {
		goto b9
	}
	fK = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[0])))
	d5 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[35])))
	lW = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	dy = m.Env.X_PyDict_GetItem_KnownHash(m, lV, d5, lW)
	a = m.M
	if dy == 0 {
		goto ca
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < fL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = fL + 1
	goto Z
b8:
	fF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lQ = m.G36
	if fF != lQ {
		goto cb
	}
	lR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if lR&-6 != 10 {
		co = 0
		goto t
	}
	lU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	co = base.B2i32(lU == 1)
	goto t
cb:
	lS = m.G35
	if fF == lS {
		o9 = *(*float64)(unsafe.Add(a, uint32(Y)+8))
		co = base.F64_eq(o9, float64(-1))
		goto t
	}
	fG = 0
	lT = m.Env.PyObject_RichCompare(m, Y, fE, int32(2))
	a = m.M
	fH = Fn428(m, lT)
	a = m.M
	if fG <= fH {
		co = fH
		goto t
	}
	kH = Y
	kI = 3113
	kJ = fG
	goto Y
b9:
	l2 = m.G31
	if l0 == l2 {
		goto aA
	}
	l3 = m.G30
	if l0 == l3 {
		goto aA
	}
	l4 = m.G5
	if l0 != l4 {
		goto cc
	}
aA:
	l5 = m.G31
	fQ = base.B2i32(l0 == l5)
cd:
	if fQ != 0 {
		goto ce
	}
	fR = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[36])))
	fS = Fn387(m, l7)
	a = m.M
	if fS != 0 {
		kE = fR
		kF = fS
		goto ab
	}
	aG = fR
	aH = 3118
	goto e
ca:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto cf
	}
	lX = m.G11
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, fM, lY)
	a = m.M
	if lZ == 0 {
		kG = dx
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	d6 = 0
	fN = Fn415(m, d5)
	a = m.M
	if fN == d6 {
		kG = d6
		goto aa
	}
	kE = d6
	kF = fN
	goto ab
cc:
	fO = 0
	fP = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if fO <= fP {
		fQ = fP
		goto cd
	}
	aG = fO
	aH = 3117
	goto e
ce:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fT {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fT + 1
cg:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[5])))
	bl = m.Env.PyObject_VectorcallMethod(m, l9, b+48, int32(-2147483647), d7)
	a = m.M
	Fn373(m, l0)
	a = m.M
	if bl == 0 {
		aG = d7
		aH = 3121
		goto e
	}
	fU = 0
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[17])))
	fV = Fn551(m, bl, mb, 1)
	a = m.M
	if !(fU <= fV) {
		kH = bl
		kI = 3121
		kJ = fU
		goto Y
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fW {
		goto aB
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fX
	if fX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aB:
	if fV == 0 {
		goto ch
	}
	fY = 3122
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[9])))
	ak = Fn387(m, md)
	a = m.M
	if ak != 0 {
		goto ci
	}
	aG = 0
	aH = fY
	goto e
ch:
	mg = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[16])))
	mh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if f9 == 0 {
		goto cj
	}
	mi = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, c, f8)
	a = m.M
	e = mi
ck:
	if e != 0 {
		goto cl
	}
	aG = 0
	aH = 3128
	goto e
ci:
	me = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mf = m.G43
	if me == mf {
		goto cm
	}
	ea = 0
	cp = ak
	f3 = b + 52
	f4 = -2147483647
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ea
	f5 = Fn404(m, cp, f3, f4)
	a = m.M
	Fn373(m, ea)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < f6 {
		goto aC
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = f7
	if f7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aC:
	l = 0
	if f5 != 0 {
		aK = l
		aL = c
		aM = b
		ag = d
		aN = l
		aO = l
		aP = l
		aQ = l
		aR = f5
		aS = l
		aT = l
		aU = l
		aV = l
		goto d
	}
	A = l
	B = c
	C = d
	D = l
	E = l
	F = l
	G = l
	H = fY
	I = l
	J = l
	K = l
	L = l
	goto a
cm:
	d8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < fZ {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = fZ + 1
co:
	f0 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < f0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = f0 + 1
cp:
	f1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f1 {
		goto aD
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f2
	if f2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	ea = d9
	cp = d8
	f3 = b + 48
	f4 = 2
	goto cn
cj:
	mj = m.Env.PyObject_GetAttr(m, c, f8)
	a = m.M
	e = mj
	goto ck
cl:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ga {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ga + 1
cq:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[10])))
	f = m.Env.PyObject_VectorcallMethod(m, ml, b+48, int32(-2147483647), dz)
	a = m.M
	Fn373(m, l0)
	a = m.M
	if f == 0 {
		aY = 0
		A = aY
		B = c
		C = d
		D = e
		E = dz
		F = aY
		G = aY
		H = 3129
		I = aY
		J = aY
		K = aY
		L = aY
		goto a
	}
	mm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[14])))
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if gc == 0 {
		goto cr
	}
	mo = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, l0, gb)
	a = m.M
	aZ = mo
cs:
	if aZ != 0 {
		goto ct
	}
	W = dz
	X = 3136
	goto c
cr:
	mp = m.Env.PyObject_GetAttr(m, l0, gb)
	a = m.M
	aZ = mp
	goto cs
ct:
	eb = 0
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[28])))
	gd = Fn551(m, aZ, mr, eb)
	a = m.M
	if gd < eb {
		eP = aZ
		eQ = eb
		goto I
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ge {
		goto aE
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gf
	if gf != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aE:
	if gd == 0 {
		goto aF
	}
	ms = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[37])))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if gh == 0 {
		goto cu
	}
	mu = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, c, gg)
	a = m.M
	a0 = mu
cv:
	if a0 == 0 {
		goto ac
	}
	dA = 0
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[17])))
	bm = Fn552(m, a0, mx, 1, dA)
	a = m.M
	if bm == dA {
		eP = a0
		eQ = dA
		goto I
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gi {
		goto aG
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gj
	if gj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aG:
	gk = 3136
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[38])))
	Z = Fn705(m, bm, mz, 3)
	a = m.M
	if Z != 0 {
		goto cw
	}
	q = d
	r = e
	s = f
	t = gk
	u = bm
	goto b
aF:
	mP = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[14])))
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if gS == 0 {
		goto cx
	}
	mR = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, l0, gR)
	a = m.M
	a2 = mR
cy:
	if a2 == 0 {
		goto ae
	}
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[17])))
	gT = Fn551(m, a2, mU, 1)
	a = m.M
	if 0 <= gT {
		goto cz
	}
	q = d
	r = e
	s = f
	t = 3139
	u = a2
	goto b
cu:
	mv = m.Env.PyObject_GetAttr(m, c, gg)
	a = m.M
	a0 = mv
	goto cv
cw:
	gl = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gl {
		goto aH
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gm
	if gm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aH:
	mA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mB = m.G17
	if mA != mB {
		goto cA
	}
	gn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gn <= 1073741823 {
		goto cB
	}
	al = Z
K:
	gs = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if gs != -1 {
		goto cC
	}
	q = d
	r = e
	s = f
	t = gk
	u = al
	goto b
aI:
	if 1073741823 < ec {
		al = dB
		goto K
	}
	gr = ec + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gr
	if gr != 0 {
		al = dB
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	al = dB
	goto K
cA:
	gq = m.Env.PyObject_Str(m, Z)
	a = m.M
	if gq == 0 {
		eP = Z
		eQ = dA
		goto I
	}
	mC = *(*int32)(unsafe.Add(a, uint32(Z)))
	dB = gq
	ec = mC
	goto aI
cB:
	gp = gn + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gp
	dB = Z
	ec = gp
	goto aI
cC:
	gt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gt {
		goto aJ
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gu
	if gu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aJ:
	bn = m.Env.PyLong_FromSsize_t(m, gs)
	a = m.M
	if bn == 0 {
		goto ac
	}
	gv = Fn407(m, f, bn)
	a = m.M
	if !(0 <= gv) {
		q = d
		r = e
		s = f
		t = 3136
		u = bn
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gw {
		goto aK
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gx
	if gx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aK:
	if gv == 0 {
		goto aF
	}
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[13])))
	ac = Fn387(m, mE)
	a = m.M
	if ac == 0 {
		goto ad
	}
	mF = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[37])))
	mG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if gz == 0 {
		goto cD
	}
	mH = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, c, gy)
	a = m.M
	a1 = mH
cE:
	gA = 3138
	if a1 != 0 {
		goto cF
	}
	gB = 0
	bO = gA
	bP = gB
	bQ = ac
	bR = gB
	goto i
cD:
	mI = m.Env.PyObject_GetAttr(m, c, gy)
	a = m.M
	a1 = mI
	goto cE
cF:
	ed = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[17])))
	cq = Fn552(m, a1, mK, 1, ed)
	a = m.M
	if cq == ed {
		bO = gA
		bP = ed
		bQ = ac
		bR = a1
		goto i
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gC {
		goto aL
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gD
	if gD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aL:
	mL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mM = m.G43
	if mL == mM {
		goto cG
	}
	eg = 0
	gI = b + 48 | 4
	gJ = -2147483645
	cr = ac
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eg
	gK = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mO
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	dC = Fn404(m, cr, gI, gJ)
	a = m.M
	Fn373(m, eg)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gL {
		goto aM
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gM
	if gM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aM:
	gN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gN {
		goto aN
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = gO
	if gO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aN:
	if dC == 0 {
		goto ad
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gP {
		dT = dC
		goto p
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gQ
	w = 0
	if gQ == w {
		cK = dC
		cL = w
		cM = w
		cN = w
		cO = w
		cP = w
		cQ = w
		goto l
	}
	o = dC
	Q = w
	R = w
	S = w
	T = w
	U = w
	V = w
	goto f
cG:
	ee = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < gE {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = gE + 1
cI:
	gF = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < gF {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = gF + 1
cJ:
	gG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gG {
		goto aO
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gH
	if gH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aO:
	eg = ef
	gI = b + 48
	gJ = 4
	cr = ee
	goto cH
cx:
	mS = m.Env.PyObject_GetAttr(m, l0, gR)
	a = m.M
	a2 = mS
	goto cy
cz:
	gU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gU {
		goto aP
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gV
	if gV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aP:
	if gT == 0 {
		goto aQ
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gW + 1
cK:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[40])))
	bo = m.Env.PyObject_VectorcallMethod(m, mW, b+48, int32(-2147483647), eh)
	a = m.M
	Fn373(m, c)
	a = m.M
	if bo != 0 {
		goto cL
	}
	W = eh
	X = 3139
	goto c
aQ:
	ne = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[14])))
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if hw == 0 {
		goto cM
	}
	ng = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, l0, hv)
	a = m.M
	a3 = ng
cN:
	if a3 == 0 {
		goto ah
	}
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[28])))
	hx = 0
	hy = Fn551(m, a3, nj, hx)
	a = m.M
	if hx <= hy {
		goto cO
	}
	q = d
	r = e
	s = f
	t = 3142
	u = a3
	goto b
cL:
	bp = m.Env.PyNumber_Negative(m, bo)
	a = m.M
	if bp == 0 {
		q = d
		r = e
		s = f
		t = 3139
		u = bo
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gX {
		goto aR
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gY
	if gY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aR:
	ei = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[17])))
	bq = Fn552(m, bp, mY, 1, ei)
	a = m.M
	if bq == ei {
		km = bp
		goto af
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gZ {
		goto aS
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g0
	if g0 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aS:
	g1 = 3139
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[38])))
	aa = Fn705(m, bq, m0, 3)
	a = m.M
	if aa == 0 {
		q = d
		r = e
		s = f
		t = g1
		u = bq
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g2 {
		goto aT
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g3
	if g3 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aT:
	m1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m2 = m.G17
	if m1 != m2 {
		goto cP
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if g4 <= 1073741823 {
		goto cQ
	}
	am = aa
L:
	g8 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if g8 != -1 {
		goto cR
	}
	q = d
	r = e
	s = f
	t = g1
	u = am
	goto b
aU:
	if 1073741823 < ej {
		am = dD
		goto L
	}
	g7 = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g7
	if g7 != 0 {
		am = dD
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	am = dD
	goto L
cP:
	g6 = m.Env.PyObject_Str(m, aa)
	a = m.M
	if g6 == 0 {
		km = aa
		goto af
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	dD = g6
	ej = m3
	goto aU
cQ:
	g5 = g4 + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g5
	dD = aa
	ej = g5
	goto aU
cR:
	g9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g9 {
		goto aV
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ha
	if ha != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aV:
	br = m.Env.PyLong_FromSsize_t(m, g8)
	a = m.M
	if br == 0 {
		goto ae
	}
	hb = Fn407(m, f, br)
	a = m.M
	if !(0 <= hb) {
		q = d
		r = e
		s = f
		t = 3139
		u = br
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hc {
		goto aW
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aW:
	if hb == 0 {
		goto aQ
	}
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[13])))
	ad = Fn387(m, m5)
	a = m.M
	if ad == 0 {
		goto ag
	}
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < he {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = he + 1
cS:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[40])))
	bs = m.Env.PyObject_VectorcallMethod(m, m7, b+48, int32(-2147483647), ek)
	a = m.M
	Fn373(m, c)
	a = m.M
	if bs == 0 {
		cs = 0
		b7 = cs
		b8 = c
		b9 = d
		ca = e
		cb = f
		cc = cs
		cd = 3141
		ce = ad
		cf = cs
		cg = cs
		ch = cs
		ci = ek
		goto m
	}
	hf = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[17])))
	ct = Fn398(m, bs, m9, 1, hf)
	a = m.M
	if ct == 0 {
		eR = bs
		eS = 3141
		eT = ad
		eU = hf
		goto H
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hg {
		goto aX
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hh
	if hh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aX:
	na = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	nb = m.G43
	if na == nb {
		goto cT
	}
	en = 0
	hm = b + 48 | 4
	cu = ad
	hn = -2147483645
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = en
	ho = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	dE = Fn404(m, cu, hm, hn)
	a = m.M
	Fn373(m, en)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hp {
		goto aY
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hq
	if hq != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aY:
	hr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hr {
		goto aZ
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = hs
	if hs != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aZ:
	if dE == 0 {
		goto ag
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ht {
		dT = dE
		goto p
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hu
	x = 0
	if hu == x {
		cK = dE
		cL = x
		cM = x
		cN = x
		cO = x
		cP = x
		cQ = x
		goto l
	}
	o = dE
	Q = x
	R = x
	S = x
	T = x
	U = x
	V = x
	goto f
cT:
	el = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	em = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < hi {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = hi + 1
cV:
	hj = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hj {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = hj + 1
cW:
	hk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hk {
		goto a0
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hl
	if hl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a0:
	en = em
	hm = b + 48
	cu = el
	hn = 4
	goto cU
cM:
	nh = m.Env.PyObject_GetAttr(m, l0, hv)
	a = m.M
	a3 = nh
	goto cN
cO:
	hz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hz {
		goto a1
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hA
	if hA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a1:
	if hy == 0 {
		goto a2
	}
	bt = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if bt == 0 {
		goto ah
	}
	hB = Fn578(m, f, bt)
	a = m.M
	if 0 <= hB {
		goto cX
	}
	q = d
	r = e
	s = f
	t = 3142
	u = bt
	goto b
a2:
	ny = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[14])))
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if h0 == 0 {
		goto cY
	}
	nA = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, l0, hZ)
	a = m.M
	a4 = nA
cZ:
	if a4 == 0 {
		goto am
	}
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[17])))
	h1 = Fn551(m, a4, nD, 1)
	a = m.M
	if 0 <= h1 {
		goto c0
	}
	q = d
	r = e
	s = f
	t = 3145
	u = a4
	goto b
cX:
	hC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hC {
		goto a3
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hD
	if hD != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a3:
	if hB == 0 {
		goto a2
	}
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[13])))
	ab = Fn387(m, nl)
	a = m.M
	if ab == 0 {
		goto ai
	}
	hE = 0
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[17])))
	bu = Fn398(m, e, nn, 1, hE)
	a = m.M
	if bu == 0 {
		kj = 3144
		kk = hE
		kl = ab
		goto aj
	}
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[15])))
	bv = m.Env.PyNumber_Multiply(m, np, bu)
	a = m.M
	if bv == 0 {
		ki = bu
		goto ak
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hF {
		goto a4
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hG
	if hG != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a4:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[39])))
	bw = m.Env.PyNumber_Add(m, nr, bv)
	a = m.M
	if bw == 0 {
		kh = bv
		goto al
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hH {
		goto a5
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hI
	if hI != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a5:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[39])))
	bx = m.Env.PyNumber_Add(m, bw, nt)
	a = m.M
	if bx == 0 {
		ki = bw
		goto ak
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hJ {
		goto a6
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hK
	if hK != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a6:
	cv = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if cv == 0 {
		kh = bx
		goto al
	}
	nu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	nv = m.G43
	if nu == nv {
		goto c1
	}
	eq = 0
	hP = b + 48 | 4
	hQ = -2147483645
	cw = ab
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cv
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	dF = Fn404(m, cw, hP, hQ)
	a = m.M
	Fn373(m, eq)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hR {
		goto a7
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hS
	if hS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a7:
	hT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hT {
		goto a8
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = hU
	if hU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
a8:
	hV = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hV {
		goto a9
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hW
	if hW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
a9:
	if dF == 0 {
		goto ai
	}
	hX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hX {
		dT = dF
		goto p
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hY
	y = 0
	if hY == y {
		cK = dF
		cL = y
		cM = y
		cN = y
		cO = y
		cP = y
		cQ = y
		goto l
	}
	o = dF
	Q = y
	R = y
	S = y
	T = y
	U = y
	V = y
	goto f
c1:
	eo = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < hL {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = hL + 1
c3:
	hM = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < hM {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = hM + 1
c4:
	hN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hN {
		goto ba
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hO
	if hO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ba:
	eq = ep
	hP = b + 48
	hQ = 4
	cw = eo
	goto c2
cY:
	nB = m.Env.PyObject_GetAttr(m, l0, hZ)
	a = m.M
	a4 = nB
	goto cZ
c0:
	h2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h2 {
		goto bb
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = h3
	if h3 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bb:
	if h1 == 0 {
		goto bc
	}
	by = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if by == 0 {
		goto am
	}
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[17])))
	bz = Fn398(m, by, nF, 1, 0)
	a = m.M
	if bz != 0 {
		goto c5
	}
	q = d
	r = e
	s = f
	t = 3145
	u = by
	goto b
bc:
	iw = 3150
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[23])))
	an = Fn387(m, nT)
	a = m.M
	if an != 0 {
		goto c6
	}
	W = 0
	X = iw
	goto c
c5:
	h4 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < h4 {
		goto bd
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = h5
	if h5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bd:
	h6 = 0
	h7 = Fn578(m, f, bz)
	a = m.M
	if !(h6 <= h7) {
		kj = 3145
		kk = h6
		kl = bz
		goto aj
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h8 {
		goto be
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h9
	if h9 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
be:
	if h7 == 0 {
		goto bc
	}
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[13])))
	N = Fn387(m, nH)
	a = m.M
	if N == 0 {
		goto an
	}
	ia = 0
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[17])))
	bA = Fn552(m, e, nJ, 1, ia)
	a = m.M
	if bA == 0 {
		bO = 3147
		bP = ia
		bQ = N
		bR = 0
		goto i
	}
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[41])))
	a5 = m.Env.PyNumber_Multiply(m, nL, bA)
	a = m.M
	if a5 == 0 {
		ib = 0
		dV = e
		dW = f
		bU = bA
		dX = 3147
		dY = ib
		dZ = N
		d0 = ib
		goto o
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ic {
		goto bf
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = id
	if id != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bf:
	bB = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if bB == 0 {
		bO = 3147
		bP = a5
		bQ = N
		bR = 0
		goto i
	}
	ie = 0
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[17])))
	cx = Fn398(m, bB, nN, 1, ie)
	a = m.M
	if cx == 0 {
		dV = e
		dW = f
		bU = bB
		dX = 3147
		dY = a5
		dZ = N
		d0 = ie
		goto o
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ig {
		goto bg
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ih
	if ih != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bg:
	nO = *(*int32)(unsafe.Add(a, uint32(N)+4))
	nP = m.G43
	if nO == nP {
		goto c7
	}
	et = 0
	im = b + 48 | 4
	in = -2147483645
	cy = N
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	dG = Fn404(m, cy, im, in)
	a = m.M
	Fn373(m, et)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < io {
		goto bh
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ip
	if ip != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bh:
	iq = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iq {
		goto bi
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ir
	if ir != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bi:
	is = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < is {
		goto bj
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = it
	if it != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bj:
	if dG == 0 {
		goto an
	}
	iu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iu {
		dT = dG
		goto p
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iv
	z = 0
	if iv == z {
		cK = dG
		cL = z
		cM = z
		cN = z
		cO = z
		cP = z
		cQ = z
		goto l
	}
	o = dG
	Q = z
	R = z
	S = z
	T = z
	U = z
	V = z
	goto f
c7:
	er = *(*int32)(unsafe.Add(a, uint32(N)+8))
	es = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ii {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ii + 1
c9:
	ij = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ij {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = ij + 1
da:
	ik = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ik {
		goto bk
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = il
	if il != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	et = es
	im = b + 48
	in = 4
	cy = er
	goto c8
c6:
	nU = *(*int32)(unsafe.Add(a, uint32(an)+4))
	nV = m.G43
	if nU == nV {
		goto db
	}
	cz = an
	ew = 0
	iB = b + 52
	iC = -2147483647
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ew
	g = Fn404(m, cz, iB, iC)
	a = m.M
	Fn373(m, ew)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iD {
		goto bl
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iE
	if iE != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bl:
	ex = 0
	if g == ex {
		W = ex
		X = iw
		goto c
	}
	nW = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[18])))
	nX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if iG == 0 {
		goto dd
	}
	nY = m.T0[iG].(func(*base.Module, int32, int32) int32)(m, g, iF)
	a = m.M
	ae = nY
de:
	if ae != 0 {
		goto df
	}
	cA = 0
	A = cA
	B = c
	C = d
	D = e
	E = ex
	F = f
	G = cA
	H = 3151
	I = cA
	J = cA
	K = cA
	L = g
	goto a
db:
	eu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ix {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = ix + 1
dg:
	iy = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < iy {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = iy + 1
dh:
	iz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iz {
		goto bm
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iA
	if iA != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bm:
	cz = eu
	ew = ev
	iB = b + 48
	iC = 2
	goto dc
dd:
	nZ = m.Env.PyObject_GetAttr(m, g, iF)
	a = m.M
	ae = nZ
	goto de
df:
	n0 = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[19])))
	n1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(n1)+72))
	if iI == 0 {
		goto di
	}
	n2 = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, g, iH)
	a = m.M
	k = n2
dj:
	if k != 0 {
		goto dk
	}
	bC = 0
	c6 = bC
	c7 = c
	c8 = d
	c9 = e
	da = f
	db = bC
	dc = 3151
	dd = bC
	de = bC
	df = bC
	dg = bC
	dh = g
	di = ae
	goto G
di:
	n3 = m.Env.PyObject_GetAttr(m, g, iH)
	a = m.M
	k = n3
	goto dj
dk:
	n4 = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[42])))
	n5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if iK == 0 {
		goto dl
	}
	n6 = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, g, iJ)
	a = m.M
	a6 = n6
dm:
	if a6 != 0 {
		goto dn
	}
	kf = 0
	kg = 3152
	goto ao
dl:
	n7 = m.Env.PyObject_GetAttr(m, g, iJ)
	a = m.M
	a6 = n7
	goto dm
dn:
	iL = 0
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[17])))
	iM = Fn551(m, a6, n9, 1)
	a = m.M
	if !(iL <= iM) {
		iN = 0
		dO = iN
		dP = 3152
		dQ = iL
		bJ = a6
		dR = iN
		dS = ae
		goto q
	}
	iO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iO {
		goto bn
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iP
	if iP != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bn:
	if iM != 0 {
		goto do
	}
	i = ae
M:
	oa = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[38])))
	iS = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < iS {
		ez = ey
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = iS + 1
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[38])))
	ez = oc
dp:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[43])))
	iT = Fn387(m, oe)
	a = m.M
	if iT != 0 {
		goto dq
	}
	eA = 0
	A = ez
	B = c
	C = d
	D = e
	E = eA
	F = f
	G = eA
	H = 3160
	I = eA
	J = k
	K = i
	L = g
	goto a
do:
	dH = m.Env.PyNumber_Negative(m, ae)
	a = m.M
	if dH == 0 {
		kf = 0
		kg = 3153
		goto ao
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iQ {
		i = dH
		goto M
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iR
	if iR != 0 {
		i = dH
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	i = dH
	goto M
dq:
	iU = b + 48 | 4
	eB = 0
	j = ez
	ai = iT
	ao = eB
	ap = eB
dr:
	cB = Fn630(m, e, j)
	a = m.M
	if cB != 0 {
		goto ds
	}
	as = j
	at = c
	au = d
	av = e
	aw = f
	ax = ao
	ay = 3160
	az = eB
	aA = ap
	aB = k
	aC = i
	aD = g
	aE = ai
	aF = 0
	goto h
dt:
	jO = 3165
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[13])))
	aj = Fn387(m, oM)
	a = m.M
	if aj == 0 {
		dL = cD
		dM = jO
		goto s
	}
	oN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	oO = m.G17
	if oN != oO {
		goto du
	}
	jP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jP {
		bI = h
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jP + 1
	bI = h
	goto J
dv:
	A = eJ
	B = c
	C = d
	D = e
	E = cD
	F = f
	G = p
	H = i5
	I = h
	J = k
	K = i
	L = g
	goto a
ds:
	of = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	og = m.G43
	if of == og {
		goto dw
	}
	eE = 0
	iZ = -2147483645
	i0 = iU
	cC = ai
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cB
	n = Fn404(m, cC, i0, iZ)
	a = m.M
	Fn373(m, eE)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i1 {
		goto bo
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i2
	if i2 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bo:
	i3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i3 {
		goto bp
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i4
	if i4 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bp:
	cD = 0
	i5 = 3160
	if n != 0 {
		goto dy
	}
	A = j
	B = c
	C = d
	D = e
	E = cD
	F = f
	G = ao
	H = i5
	I = ap
	J = k
	K = i
	L = g
	goto a
dw:
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < iV {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = iV + 1
dz:
	iW = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < iW {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = iW + 1
dA:
	iX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iX {
		goto bq
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iY
	if iY != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bq:
	eE = eD
	iZ = 4
	i0 = b + 48
	cC = eC
	goto dx
dy:
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oh = m.G21
	if i6 == oh {
		goto dB
	}
	oi = m.G20
	if i6 != oi {
		goto dC
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if i7 != 2 {
		cE = i7
		goto br
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < i9 {
		ja = i8
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = i9 + 1
	oj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ja = oj
dD:
	eF = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(eF)))
	if jb <= 1073741823 {
		jh = jb
		eH = eF
		ji = dI
		goto bs
	}
	cF = eF
	cG = dI
bt:
	jj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jj {
		p = cF
		h = cG
		goto u
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jk
	if jk == 0 {
		jp = n
		jq = cF
		jr = cG
		goto bu
	}
	p = cF
	h = cG
u:
	Fn373(m, ap)
	a = m.M
	Fn373(m, ao)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ov = m.G17
	if ou != ov {
		goto dE
	}
	js = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < js {
		a8 = h
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = js + 1
	a8 = h
bv:
	ju = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if ju == -1 {
		dN = a8
		goto r
	}
	jv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jv {
		goto bw
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jw
	if jw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bw:
	bD = m.Env.PyLong_FromSsize_t(m, ju)
	a = m.M
	if bD == 0 {
		goto as
	}
	bE = Fn681(m, bD, e)
	a = m.M
	if bE == 0 {
		dN = bD
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jx {
		goto bx
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jy
	if jy != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bx:
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[17])))
	bF = Fn398(m, bE, ox, 1, 0)
	a = m.M
	if bF != 0 {
		goto dF
	}
	b7 = j
	b8 = c
	b9 = d
	ca = e
	cb = f
	cc = p
	cd = 3161
	ce = bE
	cf = h
	cg = k
	ch = i
	ci = g
	goto m
bu:
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
	p = jq
	h = jr
	goto u
dG:
	jl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jl {
		goto by
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jm
	if jm != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
by:
	or = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(or)+112))
	a7 = m.T0[eI].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if a7 != 0 {
		goto dH
	}
	j6 = 0
	goto aq
bz:
	dO = j
	dP = 3160
	dQ = ao
	bJ = n
	dR = ap
	dS = i
	goto q
dC:
	O = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if O != 0 {
		goto dG
	}
	goto bz
bs:
	*(*int32)(unsafe.Add(a, uint32(eH))) = jh + 1
	cF = eH
	cG = ji
	goto bt
dI:
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jf {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jf + 1
dJ:
	eG = *(*int32)(unsafe.Add(a, uint32(n)+20))
	jg = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741824 <= jg {
		cF = eG
		cG = dJ
		goto bt
	}
	jh = jg
	eH = eG
	ji = dJ
	goto bs
br:
	if cE < 3 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ok = m.G1
	ol = m.G25
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_Format(m, om, ok+98363, b)
	a = m.M
	goto bz
dB:
	jc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jc == 2 {
		goto dI
	}
	cE = jc
	goto br
dK:
	if cE < 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	jd = m.G1
	if cE == 1 {
		goto dM
	}
	je = 24710
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jd + je
	oo = m.G25
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, jd+49421, b+16)
	a = m.M
dL:
	dO = j
	dP = 3160
	dQ = ao
	bJ = n
	dR = ap
	dS = i
	goto q
dM:
	je = 98896
	goto dN
dH:
	cH = m.T0[eI].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if cH == 0 {
		j6 = 1
		goto aq
	}
	os = m.T0[eI].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	ot = Fn561(m, os)
	a = m.M
	if !(0 <= ot) {
		as = j
		at = c
		au = d
		av = e
		aw = f
		ax = ao
		ay = 3160
		az = cH
		aA = ap
		aB = k
		aC = i
		aD = g
		aE = a7
		aF = O
		goto h
	}
	jn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jn {
		p = cH
		h = a7
		goto u
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jo
	if jo != 0 {
		p = cH
		h = a7
		goto u
	}
	jp = O
	jq = cH
	jr = a7
	goto bu
dE:
	jt = m.Env.PyObject_Str(m, h)
	a = m.M
	if jt == 0 {
		goto as
	}
	a8 = jt
	goto bv
dF:
	jz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jz {
		goto bA
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jA
	if jA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bA:
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[25])))
	oA = m.G5
	bG = m.Env.PyNumber_Power(m, oz, bF, oA)
	a = m.M
	if bG == 0 {
		dN = bF
		goto r
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jB {
		goto bB
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jC
	if jC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bB:
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[44])))
	bH = Fn573(m, oC, bG, 5)
	a = m.M
	if bH == 0 {
		b7 = j
		b8 = c
		b9 = d
		ca = e
		cb = f
		cc = p
		cd = 3161
		ce = bG
		cf = h
		cg = k
		ch = i
		ci = g
		goto m
	}
	jD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jD {
		goto bC
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jE
	if jE != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bC:
	af = m.Env.PyNumber_Remainder(m, h, bH)
	a = m.M
	if af == 0 {
		dN = bH
		goto r
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jF {
		goto bD
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jG
	if jG != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bD:
	oD = m.G31
	if af == oD {
		goto bE
	}
	oE = m.G30
	if af == oE {
		goto bE
	}
	oF = m.G5
	if af != oF {
		goto dO
	}
bE:
	oG = m.G31
	jI = base.B2i32(af == oG)
dP:
	jJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jJ {
		goto bF
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jK
	if jK != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bF:
	if jI != 0 {
		goto dt
	}
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[38])))
	eJ = Fn552(m, j, oI, 3, 1)
	a = m.M
	if eJ != 0 {
		goto dQ
	}
	dL = cD
	dM = 3163
	goto s
dO:
	jH = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if 0 <= jH {
		jI = jH
		goto dP
	}
	bV = j
	bW = c
	bX = d
	bY = e
	bZ = f
	b0 = p
	b1 = 3161
	b2 = af
	b3 = h
	b4 = k
	b5 = i
	b6 = g
	goto k
dQ:
	jL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jL {
		goto bG
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jM
	if jM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bG:
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[43])))
	jN = Fn387(m, oK)
	a = m.M
	if jN != 0 {
		j = eJ
		ai = jN
		ao = p
		ap = h
		goto dr
	}
	goto dv
du:
	jQ = m.Env.PyObject_Str(m, h)
	a = m.M
	if jQ != 0 {
		bI = jQ
		goto J
	}
	jR = 0
	as = j
	at = c
	au = d
	av = e
	aw = f
	ax = p
	ay = 3165
	az = jR
	aA = h
	aB = k
	aC = i
	aD = g
	aE = aj
	aF = jR
	goto h
b1:
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jT
	P = 0
	if jT != 0 {
		a9 = P
		ba = c
		bb = b
		bc = q
		bd = r
		be = s
		bf = P
		cj = t
		bg = P
		bh = P
		bi = P
		bj = P
		goto g
	}
	kS = c
	kT = b
	kU = q
	kV = r
	kW = P
	kX = s
	kY = P
	kZ = t
	k0 = u
	k1 = P
	k2 = P
	k3 = P
	k4 = P
	goto V
bY:
	eK = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < jU {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = jU + 1
dR:
	jV = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < jV {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = jV + 1
dS:
	jW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jW {
		goto bH
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jX
	if jX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bH:
	eM = eL
	jY = 4
	cJ = eK
	jZ = b + 48
	goto bZ
b0:
	j4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j4 {
		o = dK
		Q = k
		R = i
		S = g
		T = p
		U = h
		V = j
		goto f
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j5
	if j5 != 0 {
		o = dK
		Q = k
		R = i
		S = g
		T = p
		U = h
		V = j
		goto f
	}
	cK = dK
	cL = k
	cM = i
	cN = g
	cO = p
	cP = h
	cQ = j
	goto l
bW:
	ka = 98896
	goto bX
bU:
	ko = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ko {
		goto bI
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kp
	if kp != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bI:
	kq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kq {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = kq + 1
dT:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[45])))
	cR = Fn387(m, o0)
	a = m.M
	if cR == 0 {
		kr = 0
		as = V
		at = v
		au = o
		av = e
		aw = f
		ax = T
		ay = 3170
		az = kr
		aA = U
		aB = Q
		aC = R
		aD = S
		aE = v
		aF = kr
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	ks = 0
	bM = m.Env.PyObject_VectorcallMethod(m, o2, b+48, int32(-2147483646), ks)
	a = m.M
	Fn373(m, v)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kt {
		goto bJ
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ku
	if ku != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bJ:
	if bM != 0 {
		goto dU
	}
	kC = ks
	kD = 3170
dV:
	A = V
	B = v
	C = o
	D = e
	E = kC
	F = f
	G = T
	H = kD
	I = U
	J = Q
	K = R
	L = S
	goto a
dU:
	kv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kv {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = kv + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[12])))
	bN = m.Env.PyObject_VectorcallMethod(m, o4, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn373(m, o)
	a = m.M
	if bN == 0 {
		kC = bM
		kD = 3171
		goto dV
	}
	kw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kw {
		goto bK
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kx
	if kx != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bK:
	o5 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[22])))
	o6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(o6)+76))
	if kz == 0 {
		goto dX
	}
	o7 = m.T0[kz].(func(*base.Module, int32, int32, int32) int32)(m, v, ky, bM)
	a = m.M
	kA = o7
dY:
	if 0 <= kA {
		goto dZ
	}
	A = V
	B = v
	C = bN
	D = e
	E = bM
	F = f
	G = T
	H = 3172
	I = U
	J = Q
	K = R
	L = S
	goto a
dX:
	o8 = m.Env.PyObject_SetAttr(m, v, ky, bM)
	a = m.M
	kA = o8
	goto dY
dZ:
	kB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kB {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = kB + 1
d0:
	aK = V
	aL = v
	aM = b
	ag = bN
	aN = e
	aO = bM
	aP = f
	aQ = T
	aR = bN
	aS = U
	aT = Q
	aU = R
	aV = S
	goto d
}
func Fn4216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 56139
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+98279, b)
	a = m.M
a:
	F = m.G1
	Fn4117(m, F+55919, 172, F+1880)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn4117(m, C+55919, 174, C+1880)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[48])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn4188(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+56139)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 56139
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+98279, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn8276(m *base.Module, l0 int32) int32 {
	a := m.M
	var dN, kB, b, dO, dP, dQ, kC, co, kD, aK, dR, dS, kE, kF, kG, dT int32
	var J, kH, kI, bu, cp, dU, dV, dW, dX, aL, dY, dZ, d0, d1, kJ, bv int32
	var d2, d3, d4, d5, d6, e, kK, kL, kM, kN, d7, d8, d9, ap, aq, bw int32
	var ea, kO, cq, kP, aM, eb, ec, kQ, kR, kS, ed, ag, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, kT, cr, kU, aN, en, eo, kV, kW, kX, ep, cs int32
	var U, kY, kZ, bx, by, eq, er, es, et, eu, aO, ar, ev, j, ew, ex int32
	var bz, ey, ez, eA, V, eB, k0, k1, eC, eD, bA, eE, k2, eF, bB, eG int32
	var eH, aP, k3, k4, k5, k6, ct, eI, eJ, k7, k8, k9, aQ, eK, aR, eL int32
	var aS, aT, eM, eN, w, aU, aV, aW, cu, eO, eP, la, cv, bC, cw, eQ int32
	var lb, lc, eR, eS, K, v, eT, eU, ld, le, eV, bD, eW, lf, eX, lg int32
	var lh, li, cx, bE, eY, eZ, c, d, lj, lk, ll, lm, e0, e1, e2, aX int32
	var e3, as, e4, ln, cy, lo, aY, e5, e6, lp, lq, lr, e7, cz, aZ, e8 int32
	var e9, fa, fb, fc, fd, cA, ls, lt, W, bF, lu, fe, lv, ff, lw, cB int32
	var fg, lx, D, fh, fi, ly, bG, fj, cC, lz, lA, X, fk, lB, lC, fl int32
	var lD, lE, lF, lG, lH, lI, bH, cD, fm, fn, fo, fp, a0, cE, fq, fr int32
	var at, fs, ft, fu, fv, fw, fx, cF, fy, fz, fA, fB, lJ, lK, fC, E int32
	var fD, fE, fF, fG, lL, lM, lN, lO, fH, fI, fJ, fK, fL, fM, fN, Y int32
	var lP, cG, ah, lQ, fO, cH, fP, cI, fQ, lR, ai, F, G, fR, fS, lS int32
	var cJ, lT, a1, fT, fU, lU, lV, lW, cK, cL, cM, Z, lX, lY, bI, bJ int32
	var fV, fW, fX, fY, a2, fZ, au, f0, o, f1, f2, bK, f3, f4, f5, lZ int32
	var l1, f6, f7, bL, f8, l2, f9, cN, ga, gb, a3, l3, l4, l5, l6, cO int32
	var gc, gd, l7, l8, l9, cP, a4, ge, cQ, gf, cR, gg, gh, gi, x, gj int32
	var gk, cS, ma, cT, L, gl, gm, gn, gp, gq, mb, gr, gs, mc, md, me int32
	var mf, mg, gt, gu, aj, gv, gw, bM, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, mh, cU, mi, a5, gI, gJ, mj, mk, ml, gK, cV, aa, mm int32
	var mn, bN, bO, gL, gM, gN, gO, gP, a6, av, gQ, p, gR, gS, bP, gT int32
	var gU, gV, ab, gW, mo, mp, gX, gY, bQ, gZ, mq, g0, cW, g1, g2, a7 int32
	var mr, ms, mt, mu, cX, g3, g4, mv, mw, mx, a8, g5, cY, g6, cZ, g7 int32
	var g8, y, g9, ha, c0, my, c1, aw, hb, hc, hd, he, hf, mz, hg, hh int32
	var mA, mB, mC, hi, mD, mE, hj, hk, hl, bR, hm, hn, mF, ho, hp, B int32
	var C, bS, hq, hr, hs, ht, hu, hv, bT, hw, hx, ac, c2, hy, ax, hz int32
	var ay, hA, N, k, hB, mG, c3, mH, a9, hC, hD, mI, mJ, mK, hE, O int32
	var mL, hF, mM, hG, mN, mO, l, c4, hH, hI, mP, mQ, mR, mS, hJ, mT int32
	var hK, c5, hL, c6, c7, hM, hN, c8, hO, mU, ba, hP, c9, da, hQ, mV int32
	var hR, db, az, mW, mX, mY, bU, dc, hS, dd, hT, mZ, hU, de, hV, m0 int32
	var hW, bb, df, m1, bV, hX, hY, m2, m3, bW, hZ, h0, h1, h2, h3, h4 int32
	var bc, bX, m4, dg, m5, bd, h5, h6, m6, m7, m8, h7, P, m9, na, dh int32
	var di, h8, h9, ia, ib, be, aA, ic, id, q, ie, ig, ih, ii, dj, bf int32
	var ij, nb, nc, ik, il, bY, im, nd, in, dk, io, ip, bg, ne, nf, ng int32
	var nh, dl, iq, ir, ni, nj, nk, bZ, is, dm, it, iu, iv, dn, bh, bi int32
	var iw, ix, z, b0, iy, iz, iA, nl, do, ad, bj, iB, nm, nn, iC, iD int32
	var iE, iF, iG, bk, bl, iH, iI, no, dp, np, nq, s, n, nr, ns, iJ int32
	var b1, iK, nt, iL, nu, nv, nw, dq, b2, iM, iN, nx, ny, nz, nA, iO int32
	var iP, iQ, bm, aB, b3, iR, nB, dr, nC, bn, iS, iT, nD, nE, nF, iU int32
	var ds, bo, iV, iW, iX, iY, iZ, i0, i1, i2, nG, dt, nH, bp, i3, i4 int32
	var nI, nJ, nK, i5, du, ae, nL, nM, b4, b5, i6, i7, i8, i9, ja, bq int32
	var jb, aC, r, jc, jd, b6, je, jf, jg, af, jh, nN, nO, ji, jj, b7 int32
	var jk, nP, jl, dv, jm, jn, br, nQ, nR, nS, nT, dw, jo, jp, nU, nV int32
	var nW, bs, jq, dx, jr, dy, js, jt, A, ju, jv, dz, nX, dA, aD, jw int32
	var jx, jy, jz, jA, nY, jB, jC, nZ, n0, n1, jD, n2, n3, jE, jF, aE int32
	var jG, jH, jI, jJ, jK, jL, n4, aF, dB, b8, jM, jN, n5, dC, jO, t int32
	var u, jP, jQ, jR, jS, jT, jU, jV, jW, jX, n6, jY, jZ, n7, n8, n9 int32
	var j0, aG, aH, aI, j1, b9, ca, cb, cc, cd, j2, ce, j3, j4, j5, j6 int32
	var j7, j8, j9, f, g, h, i, dD, ka, kb, kc, dE, oa, kd, ke, ob int32
	var oc, od, H, I, cf, kf, bt, dF, dG, dH, dI, dJ, dK, dL, Q, ak int32
	var R, al, am, aJ, S, T, cg, kg, kh, ch, ki, kj, kk, kl, ci, km int32
	var kn, ko, kp, kq, kr, ks, kt, ku, dM, cj, ck, cl, cm, kv, kw, cn int32
	var an, ao, kx, ky, kz, kA int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k6, k9, lG, l6, l9, me, mu, mx, mC, m3, nh, nk, nT, nW, n1, n9
	_ = od
	dN = 0
	kB = m.G0
	b = kB - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dO {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dO + 1
bG:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dP
	dQ = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[50])))
	co = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[51])))
	kD = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, kC, co, kD)
	a = m.M
	if aK == dP {
		goto bH
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dR {
		J = aK
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dR + 1
	J = aK
ae:
	kH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kI = m.G43
	if kH == kI {
		goto bI
	}
	aL = J
	dY = 0
	dZ = b + 268
	d0 = -2147483648
bJ:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dY
	kJ = Fn7958(m, aL, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kJ
	bv = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bv == d1 {
		goto r
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d2 {
		goto r
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = d3
	if d3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d5 {
		goto af
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d6
	if d6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
af:
	e = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if e == 0 {
		kf = d4
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	kK = m.G31
	if l0 == kK {
		goto ah
	}
	kL = m.G30
	if l0 == kL {
		goto ah
	}
	kM = m.G5
	if l0 != kM {
		goto bK
	}
ah:
	kN = m.G31
	d9 = base.B2i32(l0 == kN)
bL:
	if d9 != 0 {
		goto bM
	}
	c = l0
	d = 0
e:
	lj = m.G31
	if c == lj {
		goto ai
	}
	lk = m.G30
	if c == lk {
		goto ai
	}
	ll = m.G5
	if c != ll {
		goto bN
	}
ai:
	lm = m.G31
	e2 = base.B2i32(c == lm)
bO:
	if e2 == 0 {
		goto aj
	}
	aX = 0
	e3 = 1351
	as = Fn8133(m, c, aX, aX)
	a = m.M
	if as == aX {
		f = c
		g = aX
		h = d
		i = e3
		goto a
	}
	e4 = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[50])))
	cy = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[52])))
	lo = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, ln, cy, lo)
	a = m.M
	if aY == 0 {
		goto bP
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e5 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = e5 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aY
	aZ = aY
bR:
	e8 = 0
	e9 = m.Env.PySequence_Contains(m, aZ, as)
	a = m.M
	if e9 < e8 {
		cB = e8
		goto s
	}
	fa = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fa {
		goto ak
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fb
	if fb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ak:
	fc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fc {
		goto al
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fd
	if fd != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
al:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cA
	if e9 != 1 {
		goto aj
	}
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[53])))
	W = Fn7955(m, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = W
	bF = 1352
	if W == 0 {
		f = c
		g = cA
		h = d
		i = bF
		goto a
	}
	lu = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[54])))
	lv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if ff == 0 {
		goto bS
	}
	lw = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, W, fe)
	a = m.M
	D = lw
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = D
	if D == 0 {
		f = c
		g = cA
		h = d
		i = bF
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fh {
		goto am
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fi
	if fi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	ly = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[55])))
	fj = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fj {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fj + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bG
	cC = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[56])))
	X = m.Env.PyObject_VectorcallMethod(m, lA, b+264, int32(-2147483646), cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = X
	Fn7932(m, bG)
	a = m.M
	if X != 0 {
		goto bV
	}
	f = c
	g = cC
	h = d
	i = 1353
a:
	dD = 0
	Q = dD
	ak = f
	R = g
	al = e
	am = h
	aJ = i
	S = dD
	T = dD
g:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cg == 0 {
		goto t
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kg {
		goto t
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kh
	if kh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
t:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ch == 0 {
		goto u
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ki {
		goto u
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kj
	if kj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
u:
	if Q == 0 {
		goto v
	}
	kk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kk {
		goto v
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kl
	if kl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ci == 0 {
		goto w
	}
	km = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < km {
		goto w
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kn
	if kn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
w:
	if S == 0 {
		goto x
	}
	ko = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ko {
		goto x
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kp
	if kp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	if T == 0 {
		goto y
	}
	kq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kq {
		goto y
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kr
	if kr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	if R == 0 {
		goto z
	}
	ks = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ks {
		goto z
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kt
	if kt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	ku = m.G1
	Fn7966(m, ku+44008, aJ, ku+1698)
	a = m.M
	dM = 0
	if al == dM {
		cn = dM
		an = ak
		ao = am
		goto A
	}
	cj = dM
	ck = ak
	cl = al
	cm = am
bW:
	kv = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kv {
		cn = cj
		an = ck
		ao = cm
		goto A
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kw
	if kw != 0 {
		cn = cj
		an = ck
		ao = cm
		goto A
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	cn = cj
	an = ck
	ao = cm
A:
	if ao == 0 {
		goto B
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kx {
		goto B
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ky
	if ky != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	if an == 0 {
		goto C
	}
	kz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kz {
		goto C
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kA
	if kA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
C:
	m.G0 = b + 272
	return cn
D:
	Q = dF
	ak = l0
	R = dG
	al = dH
	am = dI
	aJ = dJ
	S = dK
	T = dL
	goto g
ag:
	bt = 0
	dF = bt
	dG = kf
	dH = bt
	dI = bt
	dJ = 1347
	dK = bt
	dL = bt
	goto D
an:
	kf = 0
	goto ag
bH:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto bX
	}
	kE = m.G11
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, dS, kF)
	a = m.M
	if kG == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dT = Fn7969(m, co)
	a = m.M
	if dT == 0 {
		goto an
	}
	J = dT
	goto ae
bI:
	bu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bu
	cp = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dU {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dU + 1
bY:
	dV = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dV {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dV + 1
bZ:
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dW {
		goto ao
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dX
	if dX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ao:
	aL = cp
	dY = bu
	dZ = b + 264
	d0 = 1
	goto bJ
c:
	cf = 0
	dF = cf
	dG = H
	dH = e
	dI = cf
	dJ = I
	dK = cf
	dL = cf
	goto D
bK:
	d7 = 0
	d8 = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if d7 <= d8 {
		d9 = d8
		goto bL
	}
	H = d7
	I = 1348
	goto c
ap:
	kb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kb {
		goto aq
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kc
	if kc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dE
	oa = Fn8220(m)
	a = m.M
	if oa != 0 {
		H = dE
		I = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ka
	kd = m.G1
	if bC != 0 {
		goto b0
	}
	ke = 24710
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = kd + ke
	ob = m.G25
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = m.Env.PyErr_Format(m, oc, kd+49421, b+240)
	a = m.M
	H = dE
	I = V
	goto c
ar:
	f = K
	g = j9
	h = v
	i = 1350
	goto a
bM:
	ap = 0
	aq = Fn8133(m, l0, ap, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aq
	bw = 1348
	if aq == ap {
		H = ap
		I = bw
		goto c
	}
	ea = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[50])))
	cq = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[57])))
	kP = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, kO, cq, kP)
	a = m.M
	if aM == 0 {
		goto b2
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eb {
		ag = aM
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eb + 1
	ag = aM
as:
	ee = 0
	ef = m.Env.PySequence_Contains(m, ag, aq)
	a = m.M
	if ef < ee {
		aU = ag
		aV = ee
		aW = bw
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eg {
		goto at
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eh
	if eh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
at:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
au:
	if ef == 1 {
		goto b3
	}
	c = l0
	d = ei
	goto e
b2:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto b4
	}
	kQ = m.G11
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_GivenExceptionMatches(m, ec, kR)
	a = m.M
	if kS == 0 {
		H = ap
		I = bw
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	ed = Fn7969(m, cq)
	a = m.M
	if ed == 0 {
		H = ap
		I = bw
		goto c
	}
	ag = ed
	goto as
m:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eT {
		goto av
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eU
	if eU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	ld = *(*int32)(unsafe.Add(a, uint32(e)+4))
	le = m.G20
	if ld != le {
		goto b5
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eV <= bD {
		goto aw
	}
	if bD <= eV>>1 {
		goto aw
	}
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eW + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bD + 1
	lf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(lf+bD<<2))) = v
	c = K
	d = v
	goto e
b7:
	eO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eO {
		goto ax
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eP
	if eP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	la = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(la)+112))
	bC = m.T0[cv].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bC
	if bC != 0 {
		goto b8
	}
	ka = 0
	goto ap
h:
	cu = 0
	dF = aU
	dG = aV
	dH = e
	dI = cu
	dJ = aW
	dK = cu
	dL = cu
	goto D
b3:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = el
	em = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[50])))
	cr = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[58])))
	kU = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cr, kU)
	a = m.M
	if aN == el {
		goto b9
	}
	en = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < en {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = en + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aN
	U = aN
cb:
	kY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kZ = m.G43
	if kY == kZ {
		goto cc
	}
	eu = b + 268
	aO = U
	ar = 0
	ev = -2147483647
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ar
	j = Fn7958(m, aO, eu, ev)
	a = m.M
	if ar == 0 {
		goto E
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ew {
		goto E
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ex
	if ex != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bz
	ey = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ey {
		goto ay
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ez
	if ez != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ay:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eA
	V = 1349
	if j == eA {
		H = bz
		I = V
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k0 = m.G21
	if eB == k0 {
		goto ce
	}
	k1 = m.G20
	if eB != k1 {
		goto cf
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eC != 2 {
		aP = eC
		goto az
	}
	eD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eE {
		eF = eD
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eE + 1
	k2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eF = k2
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eG + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bB
	aS = bB
	aT = bA
aA:
	eM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eM {
		K = aS
		v = aT
		goto m
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eN
	if eN != 0 {
		K = aS
		v = aT
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	K = aS
	v = aT
	goto m
b9:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto aB
	}
	kV = m.G11
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_GivenExceptionMatches(m, eo, kW)
	a = m.M
	if kX != 0 {
		goto ci
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ep
	H = ep
	I = 1349
	goto c
aB:
	cs = Fn7969(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cs
	if cs != 0 {
		U = cs
		goto cb
	}
	H = 0
	I = 1349
	goto c
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
cc:
	bx = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eq {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eq + 1
cj:
	er = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < er {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = er + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = by
	es = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < es {
		goto aC
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = et
	if et != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aC:
	eu = b + 264
	aO = by
	ar = bx
	ev = 2
	goto cd
cf:
	w = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = w
	if w != 0 {
		goto b7
	}
	aU = j
	aV = bz
	aW = V
	goto h
cl:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aQ
	eK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eK {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK + 1
cm:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aR
	eL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eL {
		aS = aR
		aT = aQ
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eL + 1
	aS = aR
	aT = aQ
	goto aA
az:
	if aP < 3 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	k3 = m.G1
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, k3+98363, b+208)
	a = m.M
	aU = j
	aV = bz
	aW = V
	goto h
ce:
	eH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eH == 2 {
		goto cl
	}
	aP = eH
	goto az
cn:
	ct = 0
	if aP < ct {
		aU = j
		aV = ct
		aW = V
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aP
	eI = m.G1
	if aP == 1 {
		goto co
	}
	eJ = 24710
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eI + eJ
	k7 = m.G25
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, eI+49421, b+224)
	a = m.M
	aU = j
	aV = ct
	aW = V
	goto h
co:
	eJ = 98896
	goto cp
b8:
	cw = m.T0[cv].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cw
	if cw == 0 {
		ka = 1
		goto ap
	}
	eQ = 0
	lb = m.T0[cv].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	lc = Fn8223(m, lb, 2)
	a = m.M
	if lc < eQ {
		H = eQ
		I = V
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eR {
		goto aD
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eS
	if eS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	K = cw
	v = bC
	goto m
b5:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e
	cx = 0
	bE = m.Env.PyObject_VectorcallMethod(m, li, b+264, int32(-2147483646), cx)
	a = m.M
	if bE == cx {
		j9 = cx
		goto ar
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eY {
		c = K
		d = v
		goto e
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eZ
	if eZ != 0 {
		c = K
		d = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	c = K
	d = v
	goto e
aw:
	eX = 0
	lg = m.Env.PyList_Append(m, e, v)
	a = m.M
	if eX <= lg {
		c = K
		d = v
		goto e
	}
	j9 = eX
	goto ar
bN:
	e0 = 0
	e1 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if e0 <= e1 {
		e2 = e1
		goto bO
	}
	f = c
	g = e0
	h = d
	i = 1351
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fA + 1
cq:
	fB = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fC = 0
	E = m.Env.PyObject_VectorcallMethod(m, lK, b+264, int32(-2147483646), fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = E
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fD {
		goto aE
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fE
	if fE != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fF
	fG = 1354
	if E == fF {
		f = c
		g = fC
		h = d
		i = fG
		goto a
	}
	lL = m.G31
	if E == lL {
		goto aF
	}
	lM = m.G30
	if E == lM {
		goto aF
	}
	lN = m.G5
	if E != lN {
		goto cr
	}
aF:
	lO = m.G31
	fJ = base.B2i32(E == lO)
cs:
	fK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fK {
		goto aG
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fL
	if fL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fM
	if fJ == fM {
		goto ct
	}
	fN = b + 268
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	cG = lP
cu:
	ah = *(*int32)(unsafe.Add(a, uint32(cG)))
	if ah == 0 {
		goto cv
	}
	lQ = m.G5
	if ah != lQ {
		goto cw
	}
cv:
	fO = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if fO != 0 {
		cG = fO
		goto cu
	}
	cH = 0
	ai = cH
	F = cH
	G = cH
cx:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fR
	fS = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[50])))
	cJ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[62])))
	lT = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, lS, cJ, lT)
	a = m.M
	if a1 == fR {
		goto cy
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fT {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fT + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a1
	Z = a1
cA:
	lX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lY = m.G43
	if lX == lY {
		goto cB
	}
	a2 = Z
	fZ = -2147483647
	au = 0
	f0 = fN
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = au
	o = Fn7958(m, a2, f0, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = o
	if au == 0 {
		goto F
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f1 {
		goto F
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f2
	if f2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
F:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bK
	f3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f3 {
		goto aH
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f4
	if f4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aH:
	if o == 0 {
		cP = bK
		goto G
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lZ = m.G21
	if f5 == lZ {
		goto cD
	}
	l1 = m.G20
	if f5 != l1 {
		goto cE
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f6 != 2 {
		a3 = f6
		goto aI
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f8 {
		f9 = f7
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = f8 + 1
	l2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f9 = l2
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bL
	cN = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ga {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ga + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cN
	cR = bL
aJ:
	gg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gg {
		goto aK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gh
	if gh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	aj = cR
H:
	if d == 0 {
		goto I
	}
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gv {
		goto I
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gw
	if gw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	gx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gx {
		goto aL
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gy
	if gy != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gz
	if F == gz {
		goto J
	}
	gA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gA {
		goto J
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gB
	if gB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	if ai == 0 {
		goto K
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gC {
		goto K
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gD
	if gD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
K:
	if G == 0 {
		s = aj
		n = bM
		goto i
	}
	gE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gE {
		s = aj
		n = bM
		goto i
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gF
	if gF != 0 {
		s = aj
		n = bM
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	s = aj
	n = bM
i:
	nr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ns = m.G20
	if nr != ns {
		goto cH
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iJ <= b1 {
		goto aM
	}
	if b1 <= iJ>>1 {
		goto aM
	}
	iK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iK {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = iK + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b1 + 1
	nt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(nt+b1<<2))) = s
n:
	nx = m.G31
	if n == nx {
		goto aN
	}
	ny = m.G30
	if n == ny {
		goto aN
	}
	nz = m.G5
	if n != nz {
		goto cJ
	}
aN:
	nA = m.G31
	iQ = base.B2i32(n == nA)
cK:
	if iQ == 0 {
		goto aO
	}
	bm = 0
	aB = Fn8133(m, n, bm, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aB
	b3 = 1364
	if aB == bm {
		t = bm
		u = b3
		goto b
	}
	iR = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[50])))
	dr = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[57])))
	nC = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, nB, dr, nC)
	a = m.M
	if bn == 0 {
		goto cL
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iS {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iS + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bn
	bo = bn
cN:
	iV = 0
	iW = m.Env.PySequence_Contains(m, bo, aB)
	a = m.M
	if iW < iV {
		t = iV
		u = b3
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iX {
		goto aP
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iY
	if iY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iZ {
		goto aQ
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = i0
	if i0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	if iW != 1 {
		goto aO
	}
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i1
	i2 = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[50])))
	dt = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[58])))
	nH = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, nG, dt, nH)
	a = m.M
	if bp == i1 {
		goto cO
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < i3 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = i3 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bp
	ae = bp
cQ:
	nL = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	nM = m.G43
	if nL == nM {
		goto cR
	}
	ja = -2147483647
	bq = ae
	jb = b + 268
	aC = 0
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aC
	r = Fn7958(m, bq, jb, ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = r
	if aC == 0 {
		goto L
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jc {
		goto L
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jd
	if jd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
L:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b6
	je = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < je {
		goto aR
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jf
	if jf != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aR:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jg
	af = 1365
	if r == jg {
		t = b6
		u = af
		goto b
	}
	jh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nN = m.G21
	if jh == nN {
		goto cT
	}
	nO = m.G20
	if jh != nO {
		goto cU
	}
	ji = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ji != 2 {
		br = ji
		goto aS
	}
	jj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jk {
		jl = jj
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = jk + 1
	nP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	jl = nP
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b7
	dv = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < jm {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = jm + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dv
	dy = b7
aT:
	js = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < js {
		goto aU
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jt
	if jt != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	aE = dy
M:
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto aV
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aV:
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	jK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jK {
		goto aW
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jL
	if jL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	n4 = Fn8211(m, e, aE)
	a = m.M
	if n4 != -1 {
		aF = jJ
		dB = aE
		goto aX
	}
	f = jJ
	g = jI
	h = aE
	i = 1366
	goto a
bS:
	lx = m.Env.PyObject_GetAttr(m, W, fe)
	a = m.M
	D = lx
	goto bT
s:
	fg = 0
	Q = as
	ak = c
	R = cB
	al = e
	am = d
	aJ = e3
	S = fg
	T = fg
	goto g
bP:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto aY
	}
	lp = m.G11
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = m.Env.PyErr_GivenExceptionMatches(m, e6, lq)
	a = m.M
	if lr != 0 {
		goto cX
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e7
	cB = e7
	goto s
aY:
	cz = Fn7969(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cz
	if cz == 0 {
		cB = aX
		goto s
	}
	aZ = cz
	goto bR
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
bV:
	fk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	lB = m.G17
	if fk == lB {
		goto cY
	}
	lC = m.G5
	if X != lC {
		fl = m.G1
		lD = *(*int32)(unsafe.Add(a, uint32(fk)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = fl + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = lD
		lE = m.G10
		lF = *(*int32)(unsafe.Add(a, uint32(lE)))
		lG = m.Env.PyErr_Format(m, lF, fl+24481, b+192)
		a = m.M
		f = c
		g = cC
		h = d
		i = 1353
		goto a
	}
cY:
	lH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lI = m.G43
	if lH == lI {
		goto cZ
	}
	a0 = D
	cE = 0
	fq = b + 268
	fr = -2147483647
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = X
	at = Fn7958(m, a0, fq, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = at
	Fn7932(m, cE)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fs {
		goto aZ
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ft
	if ft != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aZ:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fv {
		goto a0
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fw
	if fw != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a0:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fx
	if at == fx {
		f = c
		g = fu
		h = d
		i = bF
		goto a
	}
	cF = 0
	Fn8001(m, at, cF, cF)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fy {
		goto a1
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fz
	if fz != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	f = c
	g = cF
	h = d
	i = bF
	goto a
cZ:
	bH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fm {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fm + 1
c1:
	fn = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fn {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fn + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bH
	fo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fo {
		goto a2
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	a0 = bH
	cE = cD
	fq = b + 264
	fr = 2
	goto c0
cr:
	fH = 0
	fI = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if fI < fH {
		f = c
		g = fH
		h = d
		i = fG
		goto a
	}
	fJ = fI
	goto cs
o:
	j2 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = ai
	if ce == 0 {
		goto N
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < j3 {
		goto N
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = j4
	if j4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
N:
	if F == 0 {
		goto O
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < j5 {
		goto O
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = j6
	if j6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if G == 0 {
		goto P
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j7 {
		goto P
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j8
	if j8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	Q = b9
	ak = c
	R = ca
	al = e
	am = d
	aJ = cb
	S = cc
	T = cd
	goto g
f:
	j1 = 0
	b9 = j1
	ca = aG
	cb = aH
	cc = j1
	cd = aI
	goto o
a3:
	j0 = 0
	aG = j0
	aH = 1357
	aI = j0
	goto f
a4:
	aG = bc
	aH = 1360
	aI = 0
	goto f
a5:
	jV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jV {
		goto a6
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jW
	if jW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a6:
	jX = 0
	n6 = Fn8220(m)
	a = m.M
	if n6 != 0 {
		aG = jX
		aH = bf
		aI = ad
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jU
	jY = m.G1
	if ad != 0 {
		goto c3
	}
	jZ = 24710
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jY + jZ
	n7 = m.G25
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, jY+49421, b+128)
	a = m.M
	aG = jX
	aH = bf
	aI = ad
	goto f
d:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bS == 0 {
		goto Q
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hq {
		goto Q
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hr
	if hr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
Q:
	if C == 0 {
		goto R
	}
	hs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hs {
		goto R
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ht
	if ht != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	if B == 0 {
		goto S
	}
	hu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hu {
		goto S
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hv
	if hv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bT == 0 {
		goto T
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hw {
		goto T
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hx
	if hx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
T:
	ac = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+88)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ac
	if ac != 0 {
		goto c5
	}
	hy = 0
	N = hy
	k = hy
U:
	hB = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[50])))
	c3 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[53])))
	mH = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, mG, c3, mH)
	a = m.M
	if a9 == 0 {
		goto c6
	}
	hC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hC {
		O = a9
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hC + 1
	O = a9
a7:
	mL = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[54])))
	mM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if hG == 0 {
		goto c7
	}
	mN = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, O, hF)
	a = m.M
	l = mN
c8:
	if l != 0 {
		goto c9
	}
	c4 = 0
	b9 = O
	ca = c4
	cb = 1357
	cc = c4
	cd = c4
	goto o
ct:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gG
	gH = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[50])))
	cU = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[63])))
	mi = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, mh, cU, mi)
	a = m.M
	if a5 == gG {
		goto da
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gI {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gI + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a5
	aa = a5
dc:
	mm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	mn = m.G43
	if mm == mn {
		goto dd
	}
	gP = b + 268
	a6 = aa
	av = 0
	gQ = -2147483647
de:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = av
	p = Fn7958(m, a6, gP, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = p
	if av == 0 {
		goto V
	}
	gR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gR {
		goto V
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gS
	if gS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
V:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bP
	gT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gT {
		goto a8
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gU
	if gU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a8:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gV
	ab = 1362
	if p == gV {
		f = c
		g = bP
		h = d
		i = ab
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mo = m.G21
	if gW == mo {
		goto df
	}
	mp = m.G20
	if gW != mp {
		goto dg
	}
	gX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gX != 2 {
		a7 = gX
		goto a9
	}
	gY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gZ {
		g0 = gY
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gZ + 1
	mq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	g0 = mq
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bQ
	cW = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < g1 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = g1 + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cW
	cZ = bQ
ba:
	g7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g7 {
		goto bb
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g8
	if g8 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	bR = cZ
W:
	if d == 0 {
		goto X
	}
	hm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hm {
		goto X
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hn
	if hn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	mF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ho = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ho {
		goto bc
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hp
	if hp != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	s = bR
	n = mF
	goto i
cw:
	fP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fP {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fP + 1
dj:
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fQ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fQ + 1
dk:
	lR = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	ai = ah
	F = cI
	G = lR
	goto cx
cy:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto bd
	}
	lU = m.G11
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = m.Env.PyErr_GivenExceptionMatches(m, fU, lV)
	a = m.M
	if lW != 0 {
		goto dl
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cK
	B = cK
	C = cK
	goto d
bd:
	cL = Fn7969(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cL
	cM = 0
	if cL == cM {
		B = cM
		C = cM
		goto d
	}
	Z = cL
	goto cA
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
cB:
	bI = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fV {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fV + 1
dm:
	fW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fW {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fW + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bJ
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fX {
		goto be
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fY
	if fY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
be:
	a2 = bJ
	fZ = 2
	au = bI
	f0 = b + 264
	goto cC
cE:
	gi = 0
	x = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if x == gi {
		B = gi
		C = bK
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gj {
		goto bf
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gk
	if gk != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bf:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cS
	ma = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ma)+112))
	L = m.T0[cT].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = L
	if L == cS {
		gm = cS
		goto do
	}
	gl = m.T0[cT].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gl
	if gl != 0 {
		goto dp
	}
	gm = 1
do:
	gn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gn {
		goto bg
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gp
	if gp != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bg:
	gq = 0
	mb = Fn8220(m)
	a = m.M
	if mb != 0 {
		B = gq
		C = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gm
	gr = m.G1
	if L != 0 {
		goto dq
	}
	gs = 24710
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gr + gs
	mc = m.G25
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, gr+49421, b+176)
	a = m.M
	B = gq
	C = L
	goto d
ds:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a4
	ge = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ge {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ge + 1
dt:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cQ
	gf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gf {
		cR = a4
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gf + 1
	cR = a4
	goto aJ
G:
	B = 0
	C = cP
	goto d
aI:
	if a3 < 3 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	l3 = m.G1
	l4 = m.G25
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.Env.PyErr_Format(m, l5, l3+98363, b+144)
	a = m.M
	B = 0
	C = bK
	goto d
cD:
	gb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gb == 2 {
		goto ds
	}
	a3 = gb
	goto aI
du:
	cO = 0
	if a3 < cO {
		cP = cO
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a3
	gc = m.G1
	if a3 == 1 {
		goto dv
	}
	gd = 24710
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gc + gd
	l7 = m.G25
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = m.Env.PyErr_Format(m, l8, gc+49421, b+160)
	a = m.M
	cP = cO
	goto G
dv:
	gd = 98896
	goto dw
dp:
	mf = m.T0[cT].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	mg = Fn8223(m, mf, 2)
	a = m.M
	if 0 <= mg {
		goto dx
	}
	B = x
	C = L
	goto d
dq:
	gs = 98896
	goto dr
dx:
	gt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gt {
		aj = L
		goto H
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gu
	if gu != 0 {
		aj = L
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aj = L
	goto H
da:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto bh
	}
	mj = m.G11
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, gJ, mk)
	a = m.M
	if ml != 0 {
		goto dy
	}
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gK
	f = c
	g = gK
	h = d
	i = 1362
	goto a
bh:
	cV = Fn7969(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cV
	if cV != 0 {
		aa = cV
		goto dc
	}
	f = c
	g = 0
	h = d
	i = 1362
	goto a
dy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
dd:
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gL {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = gL + 1
dz:
	gM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gM {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gM + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bO
	gN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gN {
		goto bi
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gO
	if gO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bi:
	gP = b + 264
	a6 = bO
	av = bN
	gQ = 2
	goto de
dg:
	y = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if y == 0 {
		f = c
		g = bP
		h = d
		i = ab
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g9 {
		goto bj
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ha
	if ha != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bj:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c0
	my = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(my)+112))
	aw = m.T0[c1].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aw
	if aw == c0 {
		hc = c0
		goto dB
	}
	hb = m.T0[c1].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hb
	if hb != 0 {
		goto dC
	}
	hc = 1
dB:
	hd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hd {
		goto bk
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = he
	if he != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bk:
	hf = 0
	mz = Fn8220(m)
	a = m.M
	if mz != 0 {
		f = c
		g = hf
		h = d
		i = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hc
	hg = m.G1
	if aw != 0 {
		goto dD
	}
	hh = 24710
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hg + hh
	mA = m.G25
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, hg+49421, b+80)
	a = m.M
	f = c
	g = hf
	h = d
	i = ab
	goto a
dF:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a8
	g5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g5 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = g5 + 1
dG:
	cY = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cY
	g6 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < g6 {
		cZ = a8
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = g6 + 1
	cZ = a8
	goto ba
a9:
	if a7 < 3 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	mr = m.G1
	ms = m.G25
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.Env.PyErr_Format(m, mt, mr+98363, b+48)
	a = m.M
	f = c
	g = bP
	h = d
	i = ab
	goto a
df:
	g2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if g2 == 2 {
		goto dF
	}
	a7 = g2
	goto a9
dH:
	cX = 0
	if a7 < cX {
		f = c
		g = cX
		h = d
		i = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	g3 = m.G1
	if a7 == 1 {
		goto dI
	}
	g4 = 24710
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g3 + g4
	mv = m.G25
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_Format(m, mw, g3+49421, b+64)
	a = m.M
	f = c
	g = cX
	h = d
	i = ab
	goto a
dI:
	g4 = 98896
	goto dJ
dC:
	hi = 0
	mD = m.T0[c1].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	mE = Fn8223(m, mD, 2)
	a = m.M
	if hi <= mE {
		goto dK
	}
	hj = 0
	Q = hj
	ak = c
	R = hi
	al = e
	am = d
	aJ = ab
	S = y
	T = hj
	goto g
dD:
	hh = 98896
	goto dE
dK:
	hk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hk {
		bR = aw
		goto W
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hl
	if hl != 0 {
		bR = aw
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	bR = aw
	goto W
c5:
	ax = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ax
	hz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hz {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hz + 1
dL:
	ay = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ay
	if ay == 0 {
		N = 0
		k = ax
		goto U
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hA {
		N = ay
		k = ax
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = hA + 1
	N = ay
	k = ax
	goto U
c6:
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		goto dM
	}
	mI = m.G11
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_GivenExceptionMatches(m, hD, mJ)
	a = m.M
	if mK == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dM:
	hE = Fn7969(m, c3)
	a = m.M
	if hE == 0 {
		goto a3
	}
	O = hE
	goto a7
c7:
	mO = m.Env.PyObject_GetAttr(m, O, hF)
	a = m.M
	l = mO
	goto c8
c9:
	hH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hH {
		goto bl
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hI
	if hI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bl:
	if k == l {
		bV = 1
		goto Y
	}
	mP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+84))
	if -1 < mQ {
		goto Z
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if mR&64 == 0 {
		goto Z
	}
	mS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(mS)+84))
	if -1 < hJ {
		goto bm
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if mT&64 == 0 {
		goto bm
	}
	hK = 1
	if k == l {
		ba = hK
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if c5 == 0 {
		goto dN
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if 1 <= hL {
		goto dO
	}
	hP = 0
dP:
	bV = hP
Y:
	hX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hX {
		goto bn
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hY
	if hY != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bn:
	if ac == 0 {
		goto bo
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if m2 == N {
		goto bo
	}
	m3 = m.Env.PyException_SetTraceback(m, ac, N)
	a = m.M
bo:
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	*(*int32)(unsafe.Add(a, uint32(Y)+88)) = ac
	if bW == 0 {
		goto aa
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hZ {
		goto aa
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = h0
	if h0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aa:
	if k == 0 {
		goto ab
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h1 {
		goto ab
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h2
	if h2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	if N == 0 {
		goto ac
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < h3 {
		goto ac
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = h4
	if h4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bc
	if bV != 0 {
		goto dQ
	}
	aG = bc
	aH = 1356
	aI = 0
	goto f
Z:
	m1 = m.Env.PyErr_GivenExceptionMatches(m, k, l)
	a = m.M
	bV = m1
	goto Y
bm:
	if hJ&67108864 == 0 {
		goto Z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= c9 {
		goto dR
	}
	df = 0
bp:
	bV = df
	goto Y
j:
	hP = ba
	goto dP
dN:
	c8 = k
dS:
	if c8 == 0 {
		goto dT
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c8)+128))
	if hO != l {
		c8 = hO
		goto dS
	}
	ba = hK
	goto j
dO:
	c6 = c5 + 16
	c7 = hL + -1
dU:
	hM = *(*int32)(unsafe.Add(a, uint32(c6)))
	hN = base.B2i32(hM == l)
	if hM == l {
		ba = hN
		goto j
	}
	if c7 != 0 {
		c6 = c6 + 4
		c7 = c7 + -1
		goto dU
	}
	ba = hN
	goto j
dT:
	mU = m.G14
	ba = base.B2i32(l == mU)
	goto j
dR:
	da = l + 16
	hQ = c9
dV:
	mV = *(*int32)(unsafe.Add(a, uint32(da)))
	if k == mV {
		goto dW
	}
	hR = hQ + -1
	if hR != 0 {
		da = da + 4
		hQ = hR
		goto dV
	}
	db = 0
dX:
	az = *(*int32)(unsafe.Add(a, uint32(l+16+db<<2)))
	mW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+84))
	if -1 < mX {
		goto k
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if mY&64 == 0 {
		goto k
	}
	bU = 1
	if k == az {
		bb = bU
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if dc == 0 {
		goto dY
	}
	hS = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if hS < 1 {
		goto k
	}
	dd = dc + 16
	hT = hS
dZ:
	mZ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if mZ == az {
		bb = bU
		goto l
	}
	hU = hT + -1
	if hU == 0 {
		goto k
	}
	dd = dd + 4
	hT = hU
	goto dZ
dW:
	df = 1
	goto bp
l:
	df = bb
	goto bp
d0:
	bb = 0
	goto l
k:
	hW = db + 1
	if hW != c9 {
		db = hW
		goto dX
	}
	goto d0
dY:
	de = k
d1:
	if de == 0 {
		goto d2
	}
	hV = *(*int32)(unsafe.Add(a, uint32(de)+128))
	if hV != az {
		de = hV
		goto d1
	}
	bb = bU
	goto l
d2:
	m0 = m.G14
	if az == m0 {
		bb = bU
		goto l
	}
	goto k
dQ:
	bX = m.G1
	Fn7966(m, bX+44008, 1356, bX+1698)
	a = m.M
	Fn8126(m, Y, b+256, b+252, b+260)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[50])))
	dg = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[63])))
	m5 = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, m4, dg, m5)
	a = m.M
	if bd == 0 {
		goto d3
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h5 {
		P = bd
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = h5 + 1
	P = bd
bq:
	m9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	na = m.G43
	if m9 == na {
		goto d4
	}
	be = P
	aA = 0
	ic = -2147483647
	id = fN
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aA
	q = Fn7958(m, be, id, ic)
	a = m.M
	if aA == 0 {
		goto ad
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ie {
		goto ad
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ig
	if ig != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ad:
	ih = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ih {
		goto br
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ii
	if ii != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
br:
	dj = 0
	bf = 1360
	if q != 0 {
		goto d6
	}
	aG = dj
	aH = bf
	aI = 0
	goto f
d3:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto d7
	}
	m6 = m.G11
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = m.Env.PyErr_GivenExceptionMatches(m, h6, m7)
	a = m.M
	if m8 == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	h7 = Fn7969(m, dg)
	a = m.M
	if h7 == 0 {
		goto a4
	}
	P = h7
	goto bq
d4:
	dh = *(*int32)(unsafe.Add(a, uint32(P)+8))
	di = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < h8 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = h8 + 1
d8:
	h9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < h9 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = h9 + 1
d9:
	ia = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ia {
		goto bs
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ib
	if ib != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bs:
	be = dh
	aA = di
	ic = 2
	id = b + 264
	goto d5
d6:
	ij = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nb = m.G21
	if ij == nb {
		goto ea
	}
	nc = m.G20
	if ij != nc {
		goto eb
	}
	ik = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ik != 2 {
		bg = ik
		goto bt
	}
	il = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < im {
		in = il
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = im + 1
	nd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	in = nd
ec:
	dk = *(*int32)(unsafe.Add(a, uint32(in)+4))
	io = *(*int32)(unsafe.Add(a, uint32(dk)))
	if io <= 1073741823 {
		iu = io
		iv = bY
		dn = dk
		goto bu
	}
	bh = bY
	bi = dk
bv:
	iw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iw {
		bk = bh
		bl = bi
		goto p
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ix
	if ix == 0 {
		iE = q
		iF = bh
		iG = bi
		goto bw
	}
	bk = bh
	bl = bi
p:
	Fn7932(m, d)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iH {
		goto bx
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iI
	if iI != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bx:
	no = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn7932(m, no)
	a = m.M
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dp
	np = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn7932(m, np)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dp
	nq = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn7932(m, nq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dp
	Fn8225(m, Y, F, ai, G)
	a = m.M
	s = bk
	n = bl
	goto i
bw:
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
	bk = iF
	bl = iG
	goto p
ed:
	iz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iz {
		goto by
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iA
	if iA != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
by:
	nl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	do = *(*int32)(unsafe.Add(a, uint32(nl)+112))
	ad = m.T0[do].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if ad != 0 {
		goto ee
	}
	jU = 0
	goto a5
q:
	iy = 0
	b9 = iy
	ca = b0
	cb = bf
	cc = q
	cd = iy
	goto o
eb:
	z = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if z != 0 {
		goto ed
	}
	b0 = dj
	goto q
bu:
	*(*int32)(unsafe.Add(a, uint32(dn))) = iu + 1
	bh = iv
	bi = dn
	goto bv
ef:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	is = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < is {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = is + 1
eg:
	dm = *(*int32)(unsafe.Add(a, uint32(q)+20))
	it = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741824 <= it {
		bh = bZ
		bi = dm
		goto bv
	}
	iu = it
	iv = bZ
	dn = dm
	goto bu
bt:
	if bg < 3 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	ne = m.G1
	nf = m.G25
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = m.Env.PyErr_Format(m, ng, ne+98363, b+96)
	a = m.M
	b0 = dj
	goto q
ea:
	ip = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ip == 2 {
		goto ef
	}
	bg = ip
	goto bt
eh:
	dl = 0
	if bg < dl {
		b0 = dl
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	iq = m.G1
	if bg == 1 {
		goto ei
	}
	ir = 24710
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iq + ir
	ni = m.G25
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, iq+49421, b+112)
	a = m.M
	b0 = dl
	goto q
ei:
	ir = 98896
	goto ej
ee:
	bj = m.T0[do].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bj == 0 {
		jU = 1
		goto a5
	}
	iB = 0
	nm = m.T0[do].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	nn = Fn8223(m, nm, 2)
	a = m.M
	if !(iB <= nn) {
		b9 = bj
		ca = z
		cb = bf
		cc = iB
		cd = ad
		goto o
	}
	iC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iC {
		bk = ad
		bl = bj
		goto p
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iD
	if iD != 0 {
		bk = ad
		bl = bj
		goto p
	}
	iE = z
	iF = ad
	iG = bj
	goto bw
bz:
	Q = 0
	ak = n
	R = jQ
	al = e
	am = s
	aJ = jR
	S = jS
	T = jT
	goto g
b:
	jP = 0
	jQ = t
	jR = u
	jS = jP
	jT = jP
	goto bz
bA:
	t = jO
	u = 1363
	goto b
cH:
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e
	dq = 0
	b2 = m.Env.PyObject_VectorcallMethod(m, nw, b+264, int32(-2147483646), dq)
	a = m.M
	if b2 == dq {
		jO = dq
		goto bA
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iM {
		goto n
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iN
	if iN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto n
aM:
	iL = 0
	nu = m.Env.PyList_Append(m, e, s)
	a = m.M
	if iL <= nu {
		goto n
	}
	jO = iL
	goto bA
cJ:
	iO = 0
	iP = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if iO <= iP {
		iQ = iP
		goto cK
	}
	t = iO
	u = 1364
	goto b
aX:
	b8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b8
	if b8 != 0 {
		goto ek
	}
	f = aF
	g = 0
	h = dB
	i = 1367
	goto a
aO:
	aF = n
	dB = s
	goto aX
cL:
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == 0 {
		goto bB
	}
	nD = m.G11
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	nF = m.Env.PyErr_GivenExceptionMatches(m, iT, nE)
	a = m.M
	if nF != 0 {
		goto el
	}
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = iU
	t = iU
	u = b3
	goto b
bB:
	ds = Fn7969(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ds
	if ds == 0 {
		t = bm
		u = b3
		goto b
	}
	bo = ds
	goto cN
el:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bB
cO:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto bC
	}
	nI = m.G11
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_GivenExceptionMatches(m, i4, nJ)
	a = m.M
	if nK != 0 {
		goto em
	}
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = i5
	t = i5
	u = 1365
	goto b
bC:
	du = Fn7969(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = du
	if du != 0 {
		ae = du
		goto cQ
	}
	t = 0
	u = 1365
	goto b
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
cR:
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i6 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = i6 + 1
en:
	i7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < i7 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = i7 + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	i8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < i8 {
		goto bD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = i9
	if i9 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bD:
	ja = 2
	bq = b5
	jb = b + 264
	aC = b4
	goto cS
cU:
	A = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if A == 0 {
		t = b6
		u = af
		goto b
	}
	ju = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ju {
		goto bE
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jv
	if jv != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bE:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dz
	nX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(nX)+112))
	aD = m.T0[dA].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aD
	if aD == dz {
		jx = dz
		goto ep
	}
	jw = m.T0[dA].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jw
	if jw != 0 {
		goto eq
	}
	jx = 1
ep:
	jy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jy {
		goto bF
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jz
	if jz != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bF:
	jA = 0
	nY = Fn8220(m)
	a = m.M
	if nY != 0 {
		t = jA
		u = af
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jx
	jB = m.G1
	if aD != 0 {
		goto er
	}
	jC = 24710
es:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jB + jC
	nZ = m.G25
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = m.Env.PyErr_Format(m, n0, jB+49421, b+32)
	a = m.M
	t = jA
	u = af
	goto b
et:
	bs = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bs
	jq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jq {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = jq + 1
eu:
	dx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dx
	jr = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < jr {
		dy = bs
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = jr + 1
	dy = bs
	goto aT
aS:
	if br < 3 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	nQ = m.G1
	nR = m.G25
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_Format(m, nS, nQ+98363, b)
	a = m.M
	t = b6
	u = af
	goto b
cT:
	jn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jn == 2 {
		goto et
	}
	br = jn
	goto aS
ev:
	dw = 0
	if br < dw {
		t = dw
		u = af
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	jo = m.G1
	if br == 1 {
		goto ew
	}
	jp = 24710
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jo + jp
	nU = m.G25
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, jo+49421, b+16)
	a = m.M
	t = dw
	u = af
	goto b
ew:
	jp = 98896
	goto ex
eq:
	jD = 0
	n2 = m.T0[dA].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	n3 = Fn8223(m, n2, 2)
	a = m.M
	if jD <= n3 {
		goto ey
	}
	jQ = jD
	jR = af
	jS = A
	jT = 0
	goto bz
er:
	jC = 98896
	goto es
ey:
	jE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jE {
		aE = aD
		goto M
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jF
	if jF != 0 {
		aE = aD
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aE = aD
	goto M
ek:
	jM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jM {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jM + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = e
	jN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jN {
		dC = b8
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = jN + 1
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dC = n5
eA:
	*(*int32)(unsafe.Add(a, uint32(dC)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	cj = dC
	ck = aF
	cl = e
	cm = dB
	goto bW
c3:
	jZ = 98896
	goto c4
b0:
	ke = 98896
	goto b1
}
func Fn8926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var lg, b, dr, lh, co, eP, ds, eQ, dt, eR, du, eS, dv, eT, dw, li int32
	var lj, dx, eU, dy, eV, dz, eW, dA, eX, cp, lk, ll, lm, dB, ln, lo int32
	var eY, eZ, dC, e0, dD, lp, e1, e2, dE, aC, aD, lq, lr, ls, lt, e3 int32
	var e4, P, C, lu, aE, dF, e5, cq, e6, lv, e7, e8, a6, lw, lx, e9 int32
	var fa, fb, fc, fd, w, fe, ly, ff, lz, fg, lA, lB, y, dG, lC, lD int32
	var lE, lF, fh, fi, dH, fj, al, fk, fl, lG, dI, lH, a7, fm, fn, lI int32
	var lJ, lK, fo, Q, lL, fp, lM, fq, lN, lO, R, a8, fr, fs, a9, dJ int32
	var e, ft, lP, lQ, fu, H, fv, fw, fx, cr, lR, lS, d, fy, dK, fz int32
	var fA, fB, lT, fC, lU, fD, lV, lW, D, fE, fF, fG, lX, lY, dL, fH int32
	var fI, dM, fJ, fK, fL, ba, lZ, l4, l5, l6, f, fM, bb, l7, l8, l9 int32
	var ma, g, cs, mb, fN, fO, mc, fP, md, bc, me, fQ, fR, mf, mg, mh int32
	var mi, mj, mk, fS, fT, ct, dN, ml, mm, mn, fU, fV, mo, mp, am, fW int32
	var fX, mq, cu, fY, fZ, mr, an, f0, ms, mt, u, f1, f2, f3, f4, f5 int32
	var dO, dP, dQ, dR, dS, dT, ao, bd, mu, f6, mv, mw, dU, f7, mx, f8 int32
	var f9, my, S, mz, mA, mB, mC, mD, cv, ga, gb, mE, cw, gc, mF, be int32
	var dV, gd, dW, ge, gf, gg, gh, bf, gi, dX, dY, dZ, mG, mH, d0, gj int32
	var mI, d1, gk, mJ, gl, gm, mK, T, mL, mM, mN, mO, mP, cx, gn, gp int32
	var mQ, mR, mS, gq, mT, mU, mV, gr, mW, mX, mY, mZ, m0, gs, m1, m2 int32
	var m3, m4, m5, U, m6, m7, m8, m9, na, cy, gt, gu, d2, d3, Z, gv int32
	var nb, nc, nd, bg, gw, cz, v, gx, gy, ap, I, gz, gA, ne, nf, gB int32
	var d4, gC, d5, gD, gE, gF, cA, ng, d6, gG, nh, ni, gH, nj, nk, nl int32
	var d7, nm, nn, no, cB, gI, gJ, gK, np, nq, nr, ns, gL, nt, gM, nu int32
	var nv, nw, nx, ny, nz, aq, nA, gN, nB, nC, gO, nD, gP, gQ, nE, aa int32
	var nF, gR, nG, gS, nH, nI, ar, nJ, gT, gU, nK, nL, nM, gV, d8, gW int32
	var gX, nN, cC, nO, d9, gY, nP, nQ, gZ, g0, ea, nR, g1, g2, g3, nS int32
	var nT, nU, nV, nW, nX, nY, nZ, n0, aF, g4, n1, x, g5, g6, n2, n3 int32
	var n4, ab, n5, g7, n6, g8, n7, n8, J, n9, g9, ha, hb, hc, hd, oa int32
	var ob, he, bh, hf, hg, oc, od, oe, eb, ec, hh, hi, hj, hk, ed, hl int32
	var hm, bi, z, hn, ho, hp, hq, of, hr, hs, ht, hu, og, oh, oi, ac int32
	var oj, hv, ok, hw, ol, om, V, on, hx, hy, oo, op, ee, ef, hz, hA int32
	var hB, hC, eg, bj, hD, hE, E, hF, hG, oq, aG, hH, or, hI, hJ, os int32
	var ot, eh, hK, ou, ov, cD, ow, hL, ox, hM, oy, oz, ei, hN, oA, oB int32
	var ad, oC, hO, oD, hP, oE, hQ, cE, hR, hS, hT, hU, hV, hW, hX, c int32
	var h, i, j, oF, bk, oG, oH, ej, oI, oJ, oK, oL, hY, W, oM, oN int32
	var oO, oP, oQ, ek, hZ, h0, h1, h2, h3, K, h4, h5, oR, oS, h6, h7 int32
	var el, h8, h9, ia, oT, bl, oU, oV, em, oW, oX, oY, oZ, ib, X, o0 int32
	var o1, o2, o3, o4, en, ic, id, ie, ig, ae, o5, ih, o6, ii, o7, o8 int32
	var A, ij, ik, o9, il, pa, im, eo, pb, pc, in, io, ip, iq, ir, is int32
	var it, ep, iu, pd, pe, pf, pg, iv, iw, cF, ix, iy, ph, bm, pi, pj int32
	var eq, pk, pl, pm, pn, iz, Y, po, pp, pq, pr, ps, er, iA, iB, iC int32
	var iD, pt, pu, af, pv, iE, pw, iF, px, py, F, iG, iH, iI, L, iJ int32
	var iK, pz, pA, bn, iL, es, iM, iN, iO, pB, pC, et, eu, iP, iQ, iR int32
	var iS, iT, iU, ev, bo, iV, iW, iX, iY, iZ, ew, pD, pE, i0, pF, pG int32
	var ag, pH, i1, pI, i2, pJ, pK, G, i3, i4, i5, ah, pL, pM, cG, bp int32
	var i6, i7, i8, i9, pN, ja, ex, pO, jb, jc, jd, je, as, bq, jf, N int32
	var jg, jh, ji, jj, jk, jl, jm, jn, pP, pQ, jo, jp, ey, jq, jr, js int32
	var pR, aH, jt, pS, pT, ju, ai, jv, jw, br, jx, pU, pV, jy, pW, pX int32
	var bs, jz, jA, cH, jB, jC, aI, aJ, aK, aL, aM, aN, aO, at, jD, jE int32
	var bt, bu, bv, bw, bx, by, bz, jF, jG, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, jH, jI, jJ, pY, pZ, p0, p1, au, av, aw, ax, ay, az, jK, jL int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, jM, O, cU, jN, jO int32
	var jP, jQ, jR, jS, ez, eA, eB, eC, eD, eE, eF, eG, jT, cV, jU, jV int32
	var eH, eI, eJ, eK, jW, cW, cX, cY, cZ, c0, c1, jX, jY, c2, c3, c4 int32
	var c5, c6, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, kb, kc, kd, ke, kf, kg, kh, ki int32
	var kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky int32
	var kz, c7, c8, c9, da, db, dc, dd, de, df, dg, eL, kA, dh, a0, a1 int32
	var a2, eM, eN, eO, bW, kB, a3, k, l, n, o, p, q, r, s, t int32
	var kC, aA, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, kD, kE, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, kF, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, kQ, kR, kS, cj, ck, kT, aj, B, aB, ak, kU int32
	var kV, kW, kX, di, kY, kZ, dj, k0, k1, dk, k2, k3, dl, k4, k5, cl int32
	var dm, p2, p3, p4, dn, k6, k7, do, k8, k9, dp, la, lb, dq, lc, ld int32
	var le, cm, cn int32
	var lf, p5, p6 int64
	var p7, p8, a4, a5 float64
	_, _, _, _, _, _, _ = lm, lw, md, mj, nW, p1, p4
	lg = m.G0
	b = lg - 176
	m.G0 = b
	lf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lf
	dr = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lh
	p5 = *(*int64)(unsafe.Add(a, uint32(dr)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(dr)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p6
	if l3 == 0 {
		goto ad
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto p
	}
	if co == 0 {
		goto ad
	}
	eP = l1 + l2<<2
	switch l2 {
	case 0:
		goto bq
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp + 5127
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp + 24710
	lk = m.G10
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, cp+98279, b+48)
	a = m.M
q:
	do = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if do == 0 {
		goto B
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < k8 {
		goto B
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = k9
	if k9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
B:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dp == 0 {
		goto C
	}
	la = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < la {
		goto C
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lb
	if lb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
C:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dq == 0 {
		goto D
	}
	lc = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lc {
		goto D
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = ld
	if ld != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
D:
	le = m.G1
	Fn8843(m, le+5106, 132, le+1735)
	a = m.M
	cm = b
	cn = 0
r:
	m.G0 = cm + 176
	return cn
p:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dn == 0 {
		goto q
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < k6 {
		goto q
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = k7
	if k7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dm + 5127
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dm + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm + 24710
	p2 = m.G10
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = m.Env.PyErr_Format(m, p3, dm+98279, b+80)
	a = m.M
	goto p
bt:
	cl = aD + 2
	goto j
bu:
	cl = aD + 3
	goto j
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+156))
	C = *(*int32)(unsafe.Add(a, uint32(b)+152))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dF
	e5 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[67])))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[68])))
	if e6 < 1 {
		goto ah
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	if lv != 12 {
		goto ah
	}
	e7 = m.G1
	e8 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[68]))) = e8
	a6 = *(*int32)(unsafe.Add(a, uint32(e7+845236+e8<<2)+1004))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a6))) = 0
	lw = m.Env.PyObject_Init(m, a6, cq)
	a = m.M
	m.Env.PyObject_GC_Track(m, a6)
	a = m.M
	w = a6
bv:
	fe = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fe {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fe + 1
bw:
	ly = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[69])))
	lz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if fg == 0 {
		goto bx
	}
	lA = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, P, ff)
	a = m.M
	y = lA
by:
	dG = 134
	if y == 0 {
		cj = w
		ck = dG
		goto k
	}
	lC = m.G31
	if y == lC {
		goto ai
	}
	lD = m.G30
	if y == lD {
		goto ai
	}
	lE = m.G5
	if y != lE {
		goto bz
	}
ai:
	lF = m.G31
	fj = base.B2i32(y == lF)
bA:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if fj != 0 {
		goto bB
	}
	if 1073741823 < al {
		goto aj
	}
	fk = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fk
	if fk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aj:
	fl = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[70])))
	dI = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[71])))
	lH = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, lG, dI, lH)
	a = m.M
	if a7 == 0 {
		goto bC
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fm {
		Q = a7
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fm + 1
	Q = a7
ak:
	lL = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[72])))
	lM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if fq == 0 {
		goto bD
	}
	lN = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, Q, fp)
	a = m.M
	R = lN
bE:
	if R != 0 {
		goto bF
	}
	a8 = 0
	ez = a8
	eA = a8
	eB = C
	eC = a8
	eD = a8
	eE = a8
	eF = 134
	eG = Q
al:
	jT = 0
	bM = ez
	bN = eA
	bO = eB
	bP = jT
	bQ = eC
	bR = eD
	bS = eE
	bT = eF
	bU = eG
	bV = jT
am:
	kb = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kb {
		kp = bM
		kq = bN
		kr = bO
		ks = b
		kt = w
		ku = bP
		kv = bQ
		kw = bR
		kx = bS
		ky = bT
		kz = bV
		goto bG
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kc
	if kc != 0 {
		c7 = bM
		c8 = bN
		c9 = bO
		da = b
		db = w
		dc = bQ
		dd = bR
		de = bV
		df = bS
		dg = bP
		eL = bT
		goto an
	}
	kd = bM
	ke = bN
	kf = bO
	kg = b
	kh = w
	ki = bP
	kj = bQ
	kk = bR
	kl = bS
	km = bT
	kn = bU
	ko = bV
bH:
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
	kp = kd
	kq = ke
	kr = kf
	ks = kg
	kt = kh
	ku = ki
	kv = kj
	kw = kk
	kx = kl
	ky = km
	kz = ko
bG:
	c7 = kp
	c8 = kq
	c9 = kr
	da = ks
	db = kt
	dc = kv
	dd = kw
	de = kz
	df = kx
	dg = ku
	eL = ky
an:
	kA = m.G1
	Fn8843(m, kA+5106, eL, kA+1735)
	a = m.M
	dh = 0
	if c7 != 0 {
		aA = c7
		bX = c8
		bY = c9
		bZ = da
		b0 = db
		b1 = dh
		b2 = dc
		b3 = dd
		b4 = de
		b5 = df
		b6 = dg
		b7 = dh
		goto l
	}
	b8 = c8
	b9 = c9
	ca = da
	cb = db
	cc = dh
	cd = dc
	ce = dd
	cf = de
	cg = df
	ch = dg
	ci = dh
bI:
	if b8 == 0 {
		goto E
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kF {
		goto E
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kG
	if kG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
E:
	if cg == 0 {
		goto F
	}
	kH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kH {
		goto F
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kI
	if kI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
F:
	if cd == 0 {
		goto G
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < kJ {
		goto G
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = kK
	if kK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
G:
	if ce == 0 {
		goto H
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kL {
		goto H
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kM
	if kM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
H:
	if ch == 0 {
		goto I
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kN {
		goto I
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kO
	if kO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
I:
	if cf == 0 {
		goto J
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < kP {
		goto J
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kQ
	if kQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
J:
	if cc == 0 {
		aj = b9
		B = ca
		aB = cb
		ak = ci
		goto t
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kR {
		aj = b9
		B = ca
		aB = cb
		ak = ci
		goto t
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = kS
	if kS != 0 {
		aj = b9
		B = ca
		aB = cb
		ak = ci
		goto t
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	aj = b9
	B = ca
	aB = cb
	ak = ci
t:
	if aj == 0 {
		goto K
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kU {
		goto K
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kV
	if kV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	kW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kW {
		goto ao
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kX
	if kX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	di = *(*int32)(unsafe.Add(a, uint32(B)+144))
	if di == 0 {
		goto L
	}
	kY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kY {
		goto L
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kZ
	if kZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
L:
	dj = *(*int32)(unsafe.Add(a, uint32(B)+148))
	if dj == 0 {
		goto M
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < k0 {
		goto M
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = k1
	if k1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
M:
	dk = *(*int32)(unsafe.Add(a, uint32(B)+152))
	if dk == 0 {
		goto N
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < k2 {
		goto N
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = k3
	if k3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
N:
	dl = *(*int32)(unsafe.Add(a, uint32(B)+156))
	if dl == 0 {
		cm = B
		cn = ak
		goto r
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < k4 {
		cm = B
		cn = ak
		goto r
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = k5
	if k5 != 0 {
		cm = B
		cn = ak
		goto r
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	cm = B
	cn = ak
	goto r
ap:
	eY = 0
	eZ = (eY - l2) & 3
	if eZ == eY {
		dE = l2
		goto bJ
	}
	dC = b + 144 + l2<<2
	e0 = eZ
	dD = l2
bK:
	lp = *(*int32)(unsafe.Add(a, uint32(dC)))
	if lp == 0 {
		cl = dD
		goto j
	}
	e1 = dD + 1
	e2 = e0 + -1
	if e2 != 0 {
		dC = dC + 4
		e0 = e2
		dD = e1
		goto bK
	}
	dE = e1
bJ:
	if uint32(l2+-1) < 3 {
		goto s
	}
	aC = b + 144 + dE<<2
	aD = dE
bL:
	lq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if lq == 0 {
		cl = aD
		goto j
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	if lr != 0 {
		goto bM
	}
	cl = aD + 1
	goto j
bq:
	dB = 0
	ln = m.G1
	lo = Fn8889(m, l3, eP, b+112, dB, b+144, l2, co, ln+5127, dB)
	a = m.M
	if lo < dB {
		goto p
	}
	goto ap
ad:
	if l2 != 4 {
		goto bs
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	eU = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < eU {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = eU + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < eV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = eV + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < eW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = eW + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < eX {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = eX + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dA
	goto s
ae:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	eT = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < eT {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = eT + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dv
	dw = 0
	li = m.G1
	lj = Fn8889(m, l3, eP, b+112, dw, b+144, l2, co, li+5127, dw)
	a = m.M
	if lj < dw {
		goto p
	}
	if 3 < uint32(l2) {
		goto s
	}
	goto ap
af:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < eS {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = eS + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = du
	goto ae
ag:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < eR {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eR + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dt
	goto af
br:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < eQ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = eQ + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	goto ag
bM:
	ls = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	if ls == 0 {
		goto bt
	}
	lt = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	if lt == 0 {
		goto bu
	}
	e3 = 4
	e4 = aD + e3
	if e4 != e3 {
		aC = aC + 16
		aD = e4
		goto bL
	}
	goto s
k:
	kT = m.G1
	Fn8843(m, kT+5106, ck, kT+1735)
	a = m.M
	aj = C
	B = b
	aB = cj
	ak = 0
	goto t
ah:
	lx = *(*int32)(unsafe.Add(a, uint32(cq)+152))
	e9 = m.T0[lx].(func(*base.Module, int32, int32) int32)(m, cq, 0)
	a = m.M
	if e9 != 0 {
		w = e9
		goto bv
	}
	fa = 132
	fb = m.G5
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < fc {
		cj = fb
		ck = fa
		goto k
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = fc + 1
	cj = fd
	ck = fa
	goto k
bx:
	lB = m.Env.PyObject_GetAttr(m, P, ff)
	a = m.M
	y = lB
	goto by
l:
	kD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kD {
		goto aq
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kE
	if kE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aq:
	b8 = bX
	b9 = bY
	ca = bZ
	cb = b0
	cc = b1
	cd = b2
	ce = b3
	cf = b4
	cg = b5
	ch = b6
	ci = b7
	goto bI
a:
	kC = m.G1
	Fn8843(m, kC+5106, t, kC+1735)
	a = m.M
	aA = e
	bX = k
	bY = l
	bZ = b
	b0 = w
	b1 = n
	b2 = o
	b3 = p
	b4 = q
	b5 = r
	b6 = s
	b7 = 0
	goto l
ar:
	a3 = 0
	k = a3
	l = C
	n = kB
	o = a3
	p = a3
	q = a3
	r = a3
	s = a3
	t = 135
	goto a
O:
	bW = 0
	k = d
	l = C
	n = eN
	o = bW
	p = bW
	q = bW
	r = bW
	s = bW
	t = eO
	goto a
f:
	eM = 0
	k = d
	l = a0
	n = a1
	o = g
	p = eM
	q = eM
	r = f
	s = eM
	t = a2
	goto a
as:
	ka = 0
	aA = j0
	bX = j1
	bY = j2
	bZ = j3
	b0 = j4
	b1 = ka
	b2 = j5
	b3 = j6
	b4 = j7
	b5 = j8
	b6 = j9
	b7 = ka
	goto l
u:
	jZ = m.G1
	Fn8843(m, jZ+5106, c6, jZ+1735)
	a = m.M
	j0 = e
	j1 = d
	j2 = c2
	j3 = b
	j4 = w
	j5 = g
	j6 = c3
	j7 = c4
	j8 = f
	j9 = c5
	goto as
at:
	jX = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jX {
		c2 = cW
		c3 = cY
		c4 = cZ
		c5 = c0
		c6 = c1
		goto u
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = jY
	if jY != 0 {
		c2 = cW
		c3 = cY
		c4 = cZ
		c5 = c0
		c6 = c1
		goto u
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	c2 = cW
	c3 = cY
	c4 = cZ
	c5 = c0
	c6 = c1
	goto u
P:
	jW = 0
	cW = eH
	cX = eI
	cY = jW
	cZ = eJ
	c0 = jW
	c1 = eK
	goto at
au:
	eH = jU
	eI = u
	eJ = jV
	eK = 141
	goto P
v:
	jU = cV
	jV = 0
	goto au
av:
	ez = e
	eA = d
	eB = jR
	eC = g
	eD = 0
	eE = f
	eF = 147
	eG = jS
	goto al
aw:
	k = d
	l = jP
	n = jQ
	o = g
	p = x
	q = 0
	r = f
	s = z
	t = 150
	goto a
ax:
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = 163
	goto a
g:
	cU = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cU != 0 {
		goto bV
	}
	k = d
	l = c
	n = O
	o = g
	p = h
	q = i
	r = f
	s = j
	t = 169
	goto a
h:
	jM = m.G1
	Fn8843(m, jM+5106, aZ, jM+1735)
	a = m.M
	j0 = aP
	j1 = aQ
	j2 = aR
	j3 = aS
	j4 = aT
	j5 = aU
	j6 = aV
	j7 = aW
	j8 = aX
	j9 = aY
	goto as
m:
	jK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jK {
		aP = e
		aQ = d
		aR = au
		aS = b
		aT = w
		aU = g
		aV = av
		aW = aw
		aX = f
		aY = ax
		aZ = ay
		goto h
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jL
	if jL != 0 {
		aP = e
		aQ = d
		aR = au
		aS = b
		aT = w
		aU = g
		aV = av
		aW = aw
		aX = f
		aY = ax
		aZ = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aP = e
	aQ = d
	aR = au
	aS = b
	aT = w
	aU = g
	aV = av
	aW = aw
	aX = f
	aY = ax
	aZ = ay
	goto h
bW:
	jJ = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(jx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jJ + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pY
	pZ = m.G10
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = m.Env.PyErr_Format(m, p0, jJ+24481, b+32)
	a = m.M
	au = c
	av = h
	aw = i
	ax = j
	ay = 168
	az = ai
	goto m
ay:
	jH = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < jH {
		aP = cI
		aQ = cJ
		aR = cK
		aS = cL
		aT = cM
		aU = cN
		aV = cO
		aW = cP
		aX = cQ
		aY = cR
		aZ = cS
		goto h
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = jI
	if jI != 0 {
		aP = cI
		aQ = cJ
		aR = cK
		aS = cL
		aT = cM
		aU = cN
		aV = cO
		aW = cP
		aX = cQ
		aY = cR
		aZ = cS
		goto h
	}
	kd = cI
	ke = cJ
	kf = cK
	kg = cL
	kh = cM
	ki = cR
	kj = cN
	kk = cO
	kl = cQ
	km = cS
	kn = cT
	ko = cP
	goto bH
w:
	if bL == 0 {
		aP = bA
		aQ = bB
		aR = bC
		aS = bD
		aT = bE
		aU = bF
		aV = bG
		aW = bH
		aX = bI
		aY = bJ
		aZ = bK
		goto h
	}
	cI = bA
	cJ = bB
	cK = bC
	cL = bD
	cM = bE
	cN = bF
	cO = bG
	cP = bH
	cQ = bI
	cR = bJ
	cS = bK
	cT = bL
	goto ay
Q:
	jF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jF {
		bA = e
		bB = d
		bC = bt
		bD = b
		bE = w
		bF = g
		bG = bv
		bH = bw
		bI = f
		bJ = bx
		bK = by
		bL = bz
		goto w
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jG
	if jG != 0 {
		bA = e
		bB = d
		bC = bt
		bD = b
		bE = w
		bF = g
		bG = bv
		bH = bw
		bI = f
		bJ = bx
		bK = by
		bL = bz
		goto w
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	bA = e
	bB = d
	bC = bt
	bD = b
	bE = w
	bF = g
	bG = bv
	bH = bw
	bI = f
	bJ = bx
	bK = by
	bL = bz
	goto w
n:
	jD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jD {
		goto az
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jE
	if jE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	if aJ == 0 {
		bA = e
		bB = d
		bC = aI
		bD = b
		bE = w
		bF = g
		bG = aK
		bH = aL
		bI = f
		bJ = aM
		bK = aN
		bL = aO
		goto w
	}
	bt = aI
	bu = aJ
	bv = aK
	bw = aL
	bx = aM
	by = aN
	bz = aO
	goto Q
bX:
	ph = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[73])))
	pi = m.G5
	if bm != pi {
		goto bY
	}
	pj = m.G5
	if c != pj {
		goto x
	}
R:
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[74])))
	af = Fn8841(m, pu)
	a = m.M
	if af == 0 {
		goto ax
	}
	pv = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[75])))
	pw = *(*int32)(unsafe.Add(a, uint32(af)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if iF == 0 {
		goto bZ
	}
	px = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, af, iE)
	a = m.M
	F = px
b0:
	if F != 0 {
		goto b1
	}
	cW = c
	cX = af
	cY = h
	cZ = i
	c0 = j
	c1 = 163
	goto at
aA:
	ix = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ix {
		O = cF
		goto g
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iy
	if iy != 0 {
		O = cF
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	O = cF
	goto g
b2:
	iv = 0
	iw = m.Env.PyObject_Call(m, A, il, iv)
	a = m.M
	if iw != 0 {
		cF = iw
		goto aA
	}
	aI = c
	aJ = 0
	aK = h
	aL = i
	aM = j
	aN = 161
	aO = iv
	at = A
	goto n
b3:
	ep = 0
	iu = m.T0[im].(func(*base.Module, int32, int32, int32) int32)(m, A, il, ep)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iu != 0 {
		cF = iu
		goto aA
	}
	pd = m.Env.PyErr_Occurred(m)
	a = m.M
	if pd == 0 {
		goto b4
	}
	aI = c
	aJ = 0
	aK = h
	aL = i
	aM = j
	aN = eo
	aO = ep
	at = A
	goto n
aB:
	it = 0
	aI = in
	aJ = it
	aK = io
	aL = ip
	aM = iq
	aN = ir
	aO = it
	at = is
	goto n
o:
	oF = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[76])))
	oG = m.G5
	if bk != oG {
		goto b5
	}
	oH = m.G5
	if c != oH {
		goto y
	}
S:
	h3 = 159
	K = Fn8931(m, d)
	a = m.M
	if K != 0 {
		goto b6
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = h3
	goto a
b7:
	bd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mu = m.G35
	if bd != mu {
		goto b8
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mv = m.G35
	if f6 != mv {
		goto b9
	}
	p7 = *(*float64)(unsafe.Add(a, uint32(u)+8))
	p8 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_le(p7, p8) == 0 {
		goto c
	}
	v = 1
b:
	gx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gx {
		goto aC
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gy
	if gy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aC:
	if v == 0 {
		goto aD
	}
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8919(m, ap, b+172, b+168, b+164)
	a = m.M
	I = Fn8931(m, d)
	a = m.M
	if I != 0 {
		goto ca
	}
	d7 = 0
aE:
	Fn8828(m, d7)
	a = m.M
	nm = m.G88
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = Fn8932(m, ap, nn)
	a = m.M
	if no == 0 {
		goto cb
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+88)) = gI
	if cB == gI {
		goto T
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gJ {
		goto T
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = gK
	if gK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
T:
	np = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn8920(m, ap, np, nq, nr)
	a = m.M
	ns = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[77])))
	nt = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(nt)+72))
	if gM == 0 {
		goto cc
	}
	nu = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, P, gL)
	a = m.M
	aq = nu
cd:
	nA = m.G5
	if aq != 0 {
		goto ce
	}
	a0 = nA
	a1 = 0
	a2 = 146
	goto f
aF:
	ao = 0
	if dT == ao {
		c7 = dO
		c8 = dP
		c9 = C
		da = b
		db = w
		dc = dQ
		dd = ao
		de = ao
		df = dR
		dg = ao
		eL = dS
		goto an
	}
	bM = dO
	bN = dP
	bO = C
	bP = ao
	bQ = dQ
	bR = ao
	bS = dR
	bT = dS
	bU = dT
	bV = ao
	goto am
bz:
	fh = 0
	fi = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if fh <= fi {
		fj = fi
		goto bA
	}
	dH = 0
	dO = dH
	dP = dH
	dQ = fh
	dR = dH
	dS = 134
	dT = y
	goto aF
d:
	ft = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ft {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ft + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lu
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	fu = 0
	H = m.Env.PyObject_VectorcallMethod(m, lQ, b+112, int32(-2147483646), fu)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fv {
		goto aG
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fw
	if fw != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aG:
	if H == 0 {
		kB = fu
		goto ar
	}
	fx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fx {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fx + 1
cg:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	d = m.Env.PyObject_VectorcallMethod(m, lS, b+112, int32(-2147483647), cr)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fy {
		goto U
	}
	dK = fy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		fA = dK
		goto ch
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fz {
		goto U
	}
	fA = fz
ch:
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fB
	if fB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	if d == 0 {
		kB = cr
		goto ar
	}
	lT = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[80])))
	lU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if fD == 0 {
		goto ci
	}
	lV = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, P, fC)
	a = m.M
	D = lV
cj:
	fE = 136
	if D == 0 {
		eN = cr
		eO = fE
		goto O
	}
	fF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fF {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fF + 1
ck:
	fG = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	dL = 0
	fH = m.Env.PyObject_VectorcallMethod(m, lY, b+112, int32(-2147483646), dL)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fI {
		goto V
	}
	dM = fI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dM
	if dM != 0 {
		fK = dM
		goto cl
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fJ {
		goto V
	}
	fK = fJ
cl:
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fL
	if fL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	if fH == 0 {
		eN = dL
		eO = fE
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fH
	ba = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[82])))
	l4 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[83])))
	l5 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[70])))
	l6 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[84])))
	f = Fn8839(m, ba+752372, lZ, w, l4, l5, l6)
	a = m.M
	if f != 0 {
		goto cm
	}
	eN = dL
	eO = 137
	goto O
aH:
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	e = dJ
	goto d
bB:
	if 1073741823 < al {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
	if al == 1073741823 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	if al == 0 {
		dJ = y
		goto aH
	}
	e = y
	goto d
bC:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto cn
	}
	lI = m.G11
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, fn, lJ)
	a = m.M
	if lK == 0 {
		cj = w
		ck = dG
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	fo = Fn8849(m, dI)
	a = m.M
	if fo == 0 {
		cj = w
		ck = dG
		goto k
	}
	Q = fo
	goto ak
bD:
	lO = m.Env.PyObject_GetAttr(m, Q, fp)
	a = m.M
	R = lO
	goto bE
bF:
	fr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fr {
		goto aI
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fs
	if fs != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a9 {
		e = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a9 + 1
	if a9 == 1073741823 {
		e = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a9
	if a9 != 0 {
		e = R
		goto d
	}
	dJ = R
	goto aH
ci:
	lW = m.Env.PyObject_GetAttr(m, P, fC)
	a = m.M
	D = lW
	goto cj
cm:
	fM = 0
	bb = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[85])))
	l8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[83])))
	l9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[70])))
	ma = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[86])))
	g = Fn8839(m, bb+752388, l7, fM, l8, l9, ma)
	a = m.M
	if g == 0 {
		cs = 0
		k = d
		l = C
		n = fM
		o = cs
		p = cs
		q = cs
		r = f
		s = cs
		t = 138
		goto a
	}
	mb = m.G5
	if C != mb {
		fN = 0
		c = C
		h = fN
		i = 0
		j = fN
		goto o
	}
	fO = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[87])))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[88])))
	md = m.Env.PyObject_GetOptionalAttr(m, mc, fP, b+112)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc != 0 {
		goto co
	}
	me = m.G5
	fQ = 0
	fR = 141
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf != 0 {
		a0 = me
		a1 = fQ
		a2 = fR
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	mg = m.G1
	mh = m.G15
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_Format(m, mi, mg+73342, b)
	a = m.M
	mk = m.G5
	a0 = mk
	a1 = fQ
	a2 = fR
	goto f
co:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fS = b + 116
	fT = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[89])))
	dN = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[90])))
	if dN != ml {
		goto cp
	}
	fU = 24
cq:
	fV = *(*int32)(unsafe.Add(a, uint32(ct+fU)))
	if fV == 0 {
		goto aJ
	}
	mo = m.T0[fV].(func(*base.Module, int32, int32, int32, int32) int32)(m, ct, fS, -2147483646, 0)
	a = m.M
	am = mo
cr:
	fW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fW {
		goto aK
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fX
	if fX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aK:
	mq = m.G5
	if am != 0 {
		goto cs
	}
	cu = 0
	k = d
	l = mq
	n = cu
	o = g
	p = cu
	q = cu
	r = f
	s = cu
	t = 141
	goto a
aJ:
	mp = m.Env.PyObject_VectorcallDict(m, ct, fS, int32(-2147483646), int32(0))
	a = m.M
	am = mp
	goto cr
cp:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+85)))
	if mm&8 == 0 {
		goto aJ
	}
	mn = *(*int32)(unsafe.Add(a, uint32(dN)+28))
	fU = mn
	goto cq
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fY
	fZ = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mr
	an = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[92])))
	if an == fY {
		f5 = am
		goto ct
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f0 + 1
cu:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[93])))
	u = m.Env.PyObject_Vectorcall(m, mt, b+116, int32(-2147483647), an)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f1 {
		goto aL
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f2
	if f2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	f3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f3 {
		goto aM
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f4
	if f4 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aM:
	if u != 0 {
		goto b7
	}
	f5 = 0
ct:
	dO = e
	dP = d
	dQ = g
	dR = f
	dS = 141
	dT = f5
	goto aF
z:
	v = base.B2i32(cz < 1)
	goto b
W:
	if bg != 0 {
		goto cv
	}
	v = 1
	goto b
c:
	v = 0
	goto b
cw:
	nc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	nd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = nc - nd
	goto W
e:
	gv = 0
	nb = m.G5
	if gv <= Z {
		v = Z
		goto b
	}
	jU = nb
	jV = gv
	goto au
X:
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	Z = d3
	goto e
i:
	m5 = m.G5
	U = m.Env.PyObject_RichCompare(m, u, e, int32(1))
	a = m.M
	if U == 0 {
		cV = m5
		goto v
	}
	m6 = m.G31
	if U == m6 {
		goto aN
	}
	m7 = m.G30
	if U == m7 {
		goto aN
	}
	m8 = m.G5
	if U != m8 {
		goto cx
	}
aN:
	m9 = m.G31
	cy = base.B2i32(U == m9)
cy:
	gt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gt {
		Z = cy
		goto e
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gu
	if gu != 0 {
		Z = cy
		goto e
	}
	d2 = U
	d3 = cy
	goto X
b8:
	mE = m.G36
	if bd != mE {
		goto cz
	}
	cw = 1
	if u == e {
		v = cw
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mF = m.G36
	if gc != mF {
		goto cA
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be != dV {
		goto cB
	}
	bf = int32(uint32(be) >> 3)
cC:
	if bf == 0 {
		v = cw
		goto b
	}
	if bf == 1 {
		goto cw
	}
	gi = bf<<2 + 8
	dX = bf
	dY = u + gi
	dZ = e + gi
cD:
	mG = *(*int32)(unsafe.Add(a, uint32(dY)))
	mH = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = mG - mH
	if uint32(dX) < 2 {
		bg = d0
		goto W
	}
	gj = -4
	if d0 == 0 {
		dX = dX + -1
		dY = dY + gj
		dZ = dZ + gj
		goto cD
	}
	bg = d0
	goto W
b9:
	mw = m.G36
	if f6 != mw {
		goto i
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(u)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dU) {
		goto cE
	}
	f7 = 1
	mx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_le(a4, base.F64_convert_i32_s(mx*(f7-dU&3))) == 0 {
		goto c
	}
	v = f7
	goto b
cE:
	if uint64(base.I64_reinterpret_f64(a4)<<1) < 18437736874454810624 {
		goto cF
	}
	if base.F64_le(a4, float64(0)) == 0 {
		goto c
	}
	v = 1
	goto b
cF:
	f8 = dU & 3
	if base.F64_ge(a4, float64(0)) == 0 {
		goto cG
	}
	f9 = 1
	if uint32(f9) < uint32(f8) {
		goto c
	}
	if base.F64_lt(a4, float64(1.073741824e+09)) != 0 {
		v = f9
		goto b
	}
cH:
	my = m.G5
	S = m.Env.PyObject_RichCompare(m, u, e, int32(1))
	a = m.M
	if S == 0 {
		cV = my
		goto v
	}
	mz = m.G31
	if S == mz {
		goto aO
	}
	mA = m.G30
	if S == mA {
		goto aO
	}
	mB = m.G5
	if S != mB {
		goto cI
	}
aO:
	mC = m.G31
	cv = base.B2i32(S == mC)
cJ:
	ga = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ga {
		Z = cv
		goto e
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gb
	if gb == 0 {
		d2 = S
		d3 = cv
		goto X
	}
	Z = cv
	goto e
cG:
	if f8 == 0 {
		v = 1
		goto b
	}
	if base.F64_gt(a4, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto cH
cI:
	mD = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	cv = mD
	goto cJ
cz:
	mQ = m.G17
	if bd != mQ {
		goto cK
	}
	if u != e {
		goto cL
	}
	v = 1
	goto b
cA:
	mI = m.G35
	if gc != mI {
		goto i
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(d1) {
		goto cM
	}
	gk = 1
	mJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if base.F64_ge(a5, base.F64_convert_i32_s(mJ*(gk-d1&3))) != 0 {
		v = gk
		goto b
	}
	goto c
cB:
	gd = 3
	dW = be & gd
	ge = dV & gd
	if !(uint32(dW) <= uint32(ge)) {
		cz = -1
		goto z
	}
	if !(uint32(ge) <= uint32(dW)) {
		cz = 1
		goto z
	}
	gf = 3
	gg = int32(uint32(be) >> (uint(gf) % 32))
	gh = (gg - int32(uint32(dV)>>(uint(gf)%32))) * (1 - dW)
	if gh != 0 {
		cz = gh
		goto z
	}
	bf = gg
	goto cC
cM:
	if uint64(base.I64_reinterpret_f64(a5)<<1) < 18437736874454810624 {
		goto cN
	}
	if base.F64_ge(a5, float64(0)) == 0 {
		goto c
	}
	v = cw
	goto b
cN:
	gl = d1 & 3
	if base.F64_ge(a5, float64(0)) == 0 {
		goto cO
	}
	gm = 1
	if uint32(gm) < uint32(gl) {
		v = gm
		goto b
	}
	if base.F64_lt(a5, float64(1.073741824e+09)) != 0 {
		goto c
	}
cP:
	mK = m.G5
	T = m.Env.PyObject_RichCompare(m, u, e, int32(1))
	a = m.M
	if T == 0 {
		cV = mK
		goto v
	}
	mL = m.G31
	if T == mL {
		goto aP
	}
	mM = m.G30
	if T == mM {
		goto aP
	}
	mN = m.G5
	if T != mN {
		goto cQ
	}
aP:
	mO = m.G31
	cx = base.B2i32(T == mO)
cR:
	gn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gn {
		Z = cx
		goto e
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gp
	if gp == 0 {
		d2 = T
		d3 = cx
		goto X
	}
	Z = cx
	goto e
cO:
	if gl == 0 {
		goto c
	}
	if base.F64_gt(a5, float64(-1.073741824e+09)) != 0 {
		v = cw
		goto b
	}
	goto cP
cQ:
	mP = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	cx = mP
	goto cR
cK:
	mV = m.G37
	if bd != mV {
		goto cS
	}
	if u != e {
		goto cT
	}
	v = 1
	goto b
cL:
	mR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mS = m.G17
	if mR != mS {
		goto i
	}
	gq = m.Env.PyUnicode_Compare(m, u, e)
	a = m.M
	if gq != -1 {
		goto cU
	}
	mT = m.G5
	mU = m.Env.PyErr_Occurred(m)
	a = m.M
	if mU != 0 {
		cV = mT
		goto v
	}
cU:
	v = base.B2i32(gq < 1)
	goto b
cS:
	m0 = m.G38
	if bd != m0 {
		goto i
	}
	if u != e {
		goto cV
	}
	v = 1
	goto b
cT:
	gr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mW = m.G37
	if gr == mW {
		mX = Fn8927(m, u, e)
		a = m.M
		v = mX
		goto b
	}
	mY = m.G38
	if gr != mY {
		goto i
	}
	mZ = Fn8928(m, u, e)
	a = m.M
	v = mZ
	goto b
cV:
	gs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m1 = m.G38
	if gs == m1 {
		m2 = Fn8929(m, u, e)
		a = m.M
		v = m2
		goto b
	}
	m3 = m.G37
	if gs != m3 {
		goto i
	}
	m4 = Fn8930(m, u, e)
	a = m.M
	v = m4
	goto b
cx:
	na = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	cy = na
	goto cy
cv:
	if be&2 != 0 {
		goto cW
	}
	gw = bg
cX:
	cz = gw
	goto z
cW:
	gw = 0 - bg
	goto cX
aQ:
	aA = e
	bX = d
	bY = hT
	bZ = b
	b0 = w
	b1 = 0
	b2 = g
	b3 = hU
	b4 = hV
	b5 = f
	b6 = hW
	b7 = hX
	goto l
aD:
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+56))
	if g2 == 0 {
		goto cY
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if g3 != 0 {
		goto cZ
	}
cY:
	nS = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nS
	nT = m.G1
	nU = m.G10
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, nT+67404, b+16)
	a = m.M
	nX = m.G5
	g4 = nX
c0:
	a0 = g4
	a1 = 0
	a2 = 148
	goto f
aR:
	ea = 0
	nR = m.G5
	hT = nR
	hU = ea
	hV = ea
	hW = ea
	hX = g0
	goto aQ
ca:
	gz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gz {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = gz + 1
c1:
	gA = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	gB = 0
	d4 = m.Env.PyObject_VectorcallMethod(m, nf, b+112, int32(-2147483646), gB)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gC {
		goto Y
	}
	d5 = gC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d5
	if d5 != 0 {
		gE = d5
		goto c2
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gD {
		goto Y
	}
	gE = gD
c2:
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gF
	if gF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	if d4 == 0 {
		d7 = gB
		goto aE
	}
	cA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cA == 0 {
		d7 = d4
		goto aE
	}
	ng = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[76])))
	gG = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < gG {
		gH = d6
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = gG + 1
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[76])))
	gH = ni
c3:
	*(*int32)(unsafe.Add(a, uint32(cA)+20)) = d4
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = gH
	nj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn8920(m, ap, nj, nk, nl)
	a = m.M
	g0 = cA
	goto aR
cc:
	nz = m.Env.PyObject_GetAttr(m, P, gL)
	a = m.M
	aq = nz
	goto cd
cb:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn8920(m, ap, nv, nw, nx)
	a = m.M
	ny = m.G5
	a0 = ny
	a1 = 0
	a2 = 143
	goto f
ce:
	gN = 0
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[95])))
	gO = Fn8908(m, aq, nC)
	a = m.M
	nD = m.G5
	if !(gN <= gO) {
		ez = e
		eA = d
		eB = nD
		eC = g
		eD = gN
		eE = f
		eF = 146
		eG = aq
		goto al
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gP {
		goto aS
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gQ
	if gQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aS:
	if gO == 0 {
		goto aD
	}
	nE = m.G5
	aa = Fn8931(m, d)
	a = m.M
	if aa == 0 {
		a0 = nE
		a1 = 0
		a2 = 147
		goto f
	}
	nF = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[94])))
	nG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if gS == 0 {
		goto c4
	}
	nH = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, aa, gR)
	a = m.M
	ar = nH
c5:
	nJ = m.G5
	if ar == 0 {
		jR = nJ
		jS = aa
		goto av
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gT {
		goto aT
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gU
	if gU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aT:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[96])))
	nM = m.G5
	gV = 0
	d8 = Fn8900(m, ar, nL, gV)
	a = m.M
	if d8 != 0 {
		goto c6
	}
	eH = nM
	eI = ar
	eJ = gV
	eK = 147
	goto P
c4:
	nI = m.Env.PyObject_GetAttr(m, aa, gR)
	a = m.M
	ar = nI
	goto c5
c6:
	gW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gW {
		goto aU
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gX
	if gX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aU:
	nN = m.G5
	cC = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cC == 0 {
		jR = nN
		jS = d8
		goto av
	}
	nO = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[95])))
	gY = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < gY {
		gZ = d9
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = gY + 1
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[95])))
	gZ = nQ
c7:
	*(*int32)(unsafe.Add(a, uint32(cC)+20)) = d8
	*(*int32)(unsafe.Add(a, uint32(cC)+16)) = gZ
	g0 = cC
	goto aR
c8:
	n1 = m.G5
	x = Fn8933(m, f, aF)
	a = m.M
	if x != 0 {
		goto c9
	}
	eH = n1
	eI = aF
	eJ = 0
	eK = 148
	goto P
cZ:
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[97])))
	n0 = m.G5
	aF = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, d, nZ)
	a = m.M
	if aF != 0 {
		goto c8
	}
	g4 = n0
	goto c0
c9:
	g5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g5 {
		goto aV
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g6
	if g6 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aV:
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[74])))
	n4 = m.G5
	ab = Fn8841(m, n3)
	a = m.M
	if ab != 0 {
		goto da
	}
	hs = n4
	ht = 0
db:
	hu = 0
	k = d
	l = hs
	n = ht
	o = g
	p = x
	q = hu
	r = f
	s = hu
	t = 149
	goto a
dc:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[98])))
	oi = m.G5
	ac = Fn8841(m, oh)
	a = m.M
	if ac == 0 {
		jP = oi
		jQ = hr
		goto aw
	}
	oj = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[99])))
	ok = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(ok)+72))
	if hw == 0 {
		goto dd
	}
	ol = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, ac, hv)
	a = m.M
	V = ol
de:
	on = m.G5
	if V != 0 {
		goto df
	}
	au = on
	av = x
	aw = 0
	ax = z
	ay = 150
	az = ac
	goto m
da:
	n5 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[75])))
	n6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if g8 == 0 {
		goto dg
	}
	n7 = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, ab, g7)
	a = m.M
	J = n7
dh:
	n9 = m.G5
	if J != 0 {
		goto di
	}
	g9 = 0
	au = n9
	av = x
	aw = g9
	ax = g9
	ay = 149
	az = ab
	goto m
dg:
	n8 = m.Env.PyObject_GetAttr(m, ab, g7)
	a = m.M
	J = n8
	goto dh
di:
	ha = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ha {
		goto aW
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hb
	if hb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aW:
	hc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hc {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hc + 1
dj:
	hd = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	he = 0
	bh = m.Env.PyObject_VectorcallMethod(m, ob, b+112, int32(-2147483646), he)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hf {
		goto aX
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hg
	if hg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aX:
	oc = m.G5
	if bh == 0 {
		in = oc
		io = x
		ip = 0
		iq = he
		ir = 149
		is = J
		goto aB
	}
	od = *(*int32)(unsafe.Add(a, uint32(J)+4))
	oe = m.G43
	if od == oe {
		goto dk
	}
	ed = 0
	hl = b + 116
	hm = -2147483646
	bi = J
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	z = Fn8842(m, bi, hl, hm)
	a = m.M
	Fn8828(m, ed)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hn {
		goto aY
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ho
	if ho != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aY:
	hp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hp {
		goto aZ
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hq
	if hq != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aZ:
	of = m.G5
	hr = 0
	if z != 0 {
		goto dc
	}
	hs = of
	ht = hr
	goto db
dk:
	eb = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hh {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hh + 1
dm:
	hi = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < hi {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = hi + 1
dn:
	hj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hj {
		goto a0
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hk
	if hk != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a0:
	ed = ec
	hl = b + 112
	hm = 3
	bi = eb
	goto dl
dd:
	om = m.Env.PyObject_GetAttr(m, ac, hv)
	a = m.M
	V = om
	goto de
df:
	hx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hx {
		goto a1
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hy
	if hy != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a1:
	oo = *(*int32)(unsafe.Add(a, uint32(V)+4))
	op = m.G43
	if oo == op {
		goto do
	}
	eg = 0
	bj = V
	hD = b + 116
	hE = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eg
	E = Fn8842(m, bj, hD, hE)
	a = m.M
	Fn8828(m, eg)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hF {
		goto a2
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hG
	if hG != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a2:
	oq = m.G5
	aG = 0
	if E == aG {
		jP = oq
		jQ = aG
		goto aw
	}
	hH = m.Env.PyObject_Size(m, z)
	a = m.M
	or = m.G5
	hI = 152
	if hH == -1 {
		k = d
		l = or
		n = aG
		o = g
		p = x
		q = E
		r = f
		s = z
		t = hI
		goto a
	}
	hJ = m.Env.PyObject_Size(m, E)
	a = m.M
	os = m.G5
	if hJ == -1 {
		k = d
		l = os
		n = aG
		o = g
		p = x
		q = E
		r = f
		s = z
		t = hI
		goto a
	}
	if hH <= hJ {
		goto dq
	}
	ot = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[101])))
	hK = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < hK {
		cD = eh
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = hK + 1
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[101])))
	cD = ov
dr:
	ow = m.G5
	hL = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < hL {
		c = cD
		h = x
		i = E
		j = z
		goto o
	}
	ox = m.G5
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ox))) = hM
	if hM != 0 {
		c = cD
		h = x
		i = E
		j = z
		goto o
	}
	oy = m.G5
	m.Env.X_Py_Dealloc(m, oy)
	a = m.M
	c = cD
	h = x
	i = E
	j = z
	goto o
do:
	ee = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hz {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = hz + 1
ds:
	hA = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < hA {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = hA + 1
dt:
	hB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hB {
		goto a3
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hC
	if hC != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a3:
	eg = ef
	bj = ee
	hD = b + 112
	hE = 2
	goto dp
dq:
	oz = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[73])))
	hN = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hN {
		ad = ei
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = hN + 1
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[73])))
	ad = oB
du:
	oC = m.G5
	hO = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < hO {
		goto a4
	}
	oD = m.G5
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = hP
	if hP != 0 {
		goto a4
	}
	oE = m.G5
	m.Env.X_Py_Dealloc(m, oE)
	a = m.M
a4:
	hQ = m.Env.PyObject_Size(m, d)
	a = m.M
	if hQ == -1 {
		k = d
		l = ad
		n = aG
		o = g
		p = x
		q = E
		r = f
		s = z
		t = 156
		goto a
	}
	if 10 < hQ {
		c = ad
		h = x
		i = E
		j = z
		goto o
	}
	cE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cE == 0 {
		k = d
		l = ad
		n = aG
		o = g
		p = x
		q = E
		r = f
		s = z
		t = 157
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hR {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hR + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(cE)+16)) = ad
	hS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hS {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hS + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(cE)+20)) = z
	hT = ad
	hU = x
	hV = E
	hW = z
	hX = cE
	goto aQ
dx:
	oT = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[95])))
	oU = m.G5
	if bl != oU {
		goto dy
	}
	oV = m.G5
	if c != oV {
		goto A
	}
Z:
	ae = Fn8931(m, d)
	a = m.M
	if ae != 0 {
		goto dz
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = 161
	goto a
a5:
	if h2 == 0 {
		goto dx
	}
	goto S
y:
	hY = 158
	W = m.Env.PyObject_RichCompare(m, c, bk, int32(2))
	a = m.M
	if W != 0 {
		goto dA
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = hY
	goto a
b5:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oI = m.G35
	if ej == oI {
		goto y
	}
	oJ = m.G36
	if ej != oJ {
		goto dB
	}
	if c == bk {
		goto S
	}
	goto y
dB:
	oK = m.G17
	if ej != oK {
		goto y
	}
	if c == bk {
		goto S
	}
	oL = m.Env.PyUnicode_Equal(m, c, bk)
	a = m.M
	h2 = base.B2i32(oL != 0)
	goto a5
dA:
	oM = m.G31
	if W == oM {
		goto a6
	}
	oN = m.G30
	if W == oN {
		goto a6
	}
	oO = m.G5
	if W != oO {
		goto dC
	}
a6:
	oP = m.G31
	ek = base.B2i32(W == oP)
dD:
	hZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hZ {
		goto a7
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h0
	if h0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a7:
	h1 = 0
	if ek < h1 {
		k = d
		l = c
		n = h1
		o = g
		p = h
		q = i
		r = f
		s = j
		t = hY
		goto a
	}
	h2 = ek
	goto a5
dC:
	oQ = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	ek = oQ
	goto dD
b6:
	h4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < h4 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = h4 + 1
dE:
	h5 = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oR
	oS = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	h6 = m.Env.PyObject_VectorcallMethod(m, oS, b+112, int32(-2147483646), int32(0))
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < h7 {
		goto aa
	}
	el = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = el
	if el != 0 {
		h9 = el
		goto dF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < h8 {
		goto aa
	}
	h9 = h8
dF:
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ia
	if ia != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aa:
	if h6 != 0 {
		O = h6
		goto g
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = h3
	goto a
a8:
	if ig == 0 {
		goto bX
	}
	goto Z
A:
	ib = 160
	X = m.Env.PyObject_RichCompare(m, c, bl, int32(2))
	a = m.M
	if X != 0 {
		goto dG
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = ib
	goto a
dy:
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oW = m.G35
	if em == oW {
		goto A
	}
	oX = m.G36
	if em != oX {
		goto dH
	}
	if c == bl {
		goto Z
	}
	goto A
dH:
	oY = m.G17
	if em != oY {
		goto A
	}
	if c == bl {
		goto Z
	}
	oZ = m.Env.PyUnicode_Equal(m, c, bl)
	a = m.M
	ig = base.B2i32(oZ != 0)
	goto a8
dG:
	o0 = m.G31
	if X == o0 {
		goto a9
	}
	o1 = m.G30
	if X == o1 {
		goto a9
	}
	o2 = m.G5
	if X != o2 {
		goto dI
	}
a9:
	o3 = m.G31
	en = base.B2i32(X == o3)
dJ:
	ic = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ic {
		goto ba
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = id
	if id != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ba:
	ie = 0
	if en < ie {
		k = d
		l = c
		n = ie
		o = g
		p = h
		q = i
		r = f
		s = j
		t = ib
		goto a
	}
	ig = en
	goto a8
dI:
	o4 = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	en = o4
	goto dJ
dz:
	o5 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[94])))
	o6 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if ii == 0 {
		goto dK
	}
	o7 = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, ae, ih)
	a = m.M
	A = o7
dL:
	if A != 0 {
		goto dM
	}
	bM = e
	bN = d
	bO = c
	bP = j
	bQ = g
	bR = h
	bS = f
	bT = 161
	bU = ae
	bV = i
	goto am
dK:
	o8 = m.Env.PyObject_GetAttr(m, ae, ih)
	a = m.M
	A = o8
	goto dL
dM:
	ij = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ij {
		goto bb
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ik
	if ik != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bb:
	o9 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[96])))
	pa = *(*int32)(unsafe.Add(a, uint32(A)+4))
	im = *(*int32)(unsafe.Add(a, uint32(pa)+64))
	if im == 0 {
		goto b2
	}
	eo = 161
	pb = m.G1
	pc = m.Env.Py_EnterRecursiveCall(m, pb+15237)
	a = m.M
	if pc == 0 {
		goto b3
	}
	in = c
	io = h
	ip = i
	iq = j
	ir = eo
	is = A
	goto aB
b4:
	pe = m.G1
	pf = m.G12
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	m.Env.PyErr_SetString(m, pg, pe+46857)
	a = m.M
	aI = c
	aJ = 0
	aK = h
	aL = i
	aM = j
	aN = eo
	aO = ep
	at = A
	goto n
dN:
	ew = 0
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[101])))
	i0 = Fn8908(m, c, pE)
	a = m.M
	if ew <= i0 {
		goto dO
	}
	k = d
	l = c
	n = ew
	o = g
	p = h
	q = i
	r = f
	s = j
	t = 165
	goto a
bc:
	if iD == 0 {
		goto dN
	}
	goto R
x:
	iz = 162
	Y = m.Env.PyObject_RichCompare(m, c, bm, int32(2))
	a = m.M
	if Y != 0 {
		goto dP
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = iz
	goto a
bY:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pk = m.G35
	if eq == pk {
		goto x
	}
	pl = m.G36
	if eq != pl {
		goto dQ
	}
	if c == bm {
		goto R
	}
	goto x
dQ:
	pm = m.G17
	if eq != pm {
		goto x
	}
	if c == bm {
		goto R
	}
	pn = m.Env.PyUnicode_Equal(m, c, bm)
	a = m.M
	iD = base.B2i32(pn != 0)
	goto bc
dP:
	po = m.G31
	if Y == po {
		goto bd
	}
	pp = m.G30
	if Y == pp {
		goto bd
	}
	pq = m.G5
	if Y != pq {
		goto dR
	}
bd:
	pr = m.G31
	er = base.B2i32(Y == pr)
dS:
	iA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iA {
		goto be
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iB
	if iB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
be:
	iC = 0
	if er < iC {
		k = d
		l = c
		n = iC
		o = g
		p = h
		q = i
		r = f
		s = j
		t = iz
		goto a
	}
	iD = er
	goto bc
dR:
	ps = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	er = ps
	goto dS
bZ:
	py = m.Env.PyObject_GetAttr(m, af, iE)
	a = m.M
	F = py
	goto b0
b1:
	iG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iG {
		goto bf
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iH
	if iH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bf:
	iI = 163
	L = Fn8931(m, d)
	a = m.M
	if L == 0 {
		au = c
		av = h
		aw = i
		ax = j
		ay = iI
		az = F
		goto m
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iJ {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = iJ + 1
dT:
	iK = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bn = m.Env.PyObject_VectorcallMethod(m, pA, b+112, int32(-2147483646), int32(0))
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iL {
		goto ab
	}
	es = iL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = es
	if es != 0 {
		iN = es
		goto dU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iM {
		goto ab
	}
	iN = iM
dU:
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iO
	if iO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ab:
	if bn == 0 {
		au = c
		av = h
		aw = i
		ax = j
		ay = iI
		az = F
		goto m
	}
	pB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pC = m.G43
	if pB == pC {
		goto dV
	}
	iT = b + 116
	iU = -2147483646
	ev = 0
	bo = F
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	iV = Fn8842(m, bo, iT, iU)
	a = m.M
	Fn8828(m, ev)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iW {
		goto bg
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iX
	if iX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bg:
	iY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iY {
		goto bh
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iZ
	if iZ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bh:
	if iV == 0 {
		goto ax
	}
	O = iV
	goto g
dV:
	et = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(F)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < iP {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = iP + 1
dX:
	iQ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < iQ {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = iQ + 1
dY:
	iR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iR {
		goto bi
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iS
	if iS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bi:
	iT = b + 112
	iU = 3
	ev = eu
	bo = et
	goto dW
dO:
	if i0 == 0 {
		goto dZ
	}
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[98])))
	ag = Fn8841(m, pG)
	a = m.M
	if ag != 0 {
		goto d0
	}
	k = d
	l = c
	n = ew
	o = g
	p = h
	q = i
	r = f
	s = j
	t = 166
	goto a
d1:
	aI = c
	aJ = cG
	aK = h
	aL = i
	aM = j
	aN = 166
	aO = ah
	at = bp
	goto n
dZ:
	pR = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[102])))
	jt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jt {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = jt + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	ju = 0
	ai = m.Env.PyObject_VectorcallMethod(m, pT, b+112, int32(-2147483646), ju)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jv {
		goto bj
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jw
	if jw != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bj:
	br = 168
	if ai == 0 {
		k = d
		l = c
		n = ju
		o = g
		p = h
		q = i
		r = f
		s = j
		t = br
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	pU = m.G17
	if jx == pU {
		goto d3
	}
	pV = m.G5
	if ai != pV {
		goto bW
	}
d3:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jy
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	pW = m.G25
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	bs = Fn8842(m, pX, b+116, -2147483647)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jz {
		goto bk
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jA
	if jA != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bk:
	if bs == 0 {
		k = d
		l = c
		n = jy
		o = g
		p = h
		q = i
		r = f
		s = j
		t = br
		goto a
	}
	cH = 0
	Fn8899(m, bs, cH)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jB {
		k = d
		l = c
		n = cH
		o = g
		p = h
		q = i
		r = f
		s = j
		t = br
		goto a
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jC
	if jC != 0 {
		k = d
		l = c
		n = cH
		o = g
		p = h
		q = i
		r = f
		s = j
		t = br
		goto a
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	k = d
	l = c
	n = cH
	o = g
	p = h
	q = i
	r = f
	s = j
	t = br
	goto a
d0:
	pH = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[99])))
	pI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if i2 == 0 {
		goto d4
	}
	pJ = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, ag, i1)
	a = m.M
	G = pJ
d5:
	if G != 0 {
		goto d6
	}
	cI = e
	cJ = d
	cK = c
	cL = b
	cM = w
	cN = g
	cO = h
	cP = i
	cQ = f
	cR = j
	cS = 166
	cT = ag
	goto ay
d4:
	pK = m.Env.PyObject_GetAttr(m, ag, i1)
	a = m.M
	G = pK
	goto d5
d6:
	i3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i3 {
		goto bl
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = i4
	if i4 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bl:
	i5 = 166
	ah = Fn8933(m, f, d)
	a = m.M
	if ah == 0 {
		bt = c
		bu = G
		bv = h
		bw = i
		bx = j
		by = i5
		bz = 0
		goto Q
	}
	pL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pM = m.G43
	if pL != pM {
		goto d7
	}
	cG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < i6 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = i6 + 1
d8:
	i7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < i7 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = i7 + 1
d9:
	i8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i8 {
		goto bm
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i9
	if i9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	pN = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[104])))
	if ja == 0 {
		goto d1
	}
	jc = 2
	jd = bp
	je = b + 112
	as = ja
	bq = cG
ea:
	jf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jf {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = jf + 1
eb:
	N = m.Env.PyObject_Vectorcall(m, bq, je, jc, as)
	a = m.M
	Fn8828(m, jd)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jg {
		goto bn
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jh
	if jh != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bn:
	ji = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ji {
		goto bo
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jj
	if jj != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bo:
	jk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jk {
		goto bp
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jl
	if jl != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bp:
	if N != 0 {
		goto ec
	}
	c2 = c
	c3 = h
	c4 = i
	c5 = j
	c6 = 166
	goto u
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ex
	pO = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[104])))
	if jb == ex {
		bt = c
		bu = G
		bv = h
		bw = i
		bx = j
		by = i5
		bz = ah
		goto Q
	}
	jc = -2147483647
	jd = ex
	je = b + 116
	as = jb
	bq = G
	goto ea
ec:
	jm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jm {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = jm + 1
ed:
	jn = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	jo = m.Env.PyObject_VectorcallMethod(m, pQ, b+112, int32(-2147483646), int32(0))
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jp {
		goto ac
	}
	ey = jp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		jr = ey
		goto ee
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jq {
		goto ac
	}
	jr = jq
ee:
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = js
	if js != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	if jo != 0 {
		O = jo
		goto g
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = 166
	goto a
bV:
	jN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jN {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jN + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = c
	jO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jO {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = jO + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(cU)+20)) = O
	aA = e
	bX = d
	bY = c
	bZ = b
	b0 = w
	b1 = O
	b2 = g
	b3 = h
	b4 = i
	b5 = f
	b6 = j
	b7 = cU
	goto l
}
func Fn9918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, jw, b, dj, cc, cd, dk, ce, dl, cf, dm, cg, jx, jy, dn, jz int32
	var do, jA, dp, ch, dq, jB, dr, jC, ds, ci, jD, bv, jE, jF, jG, bw int32
	var dt, du, bx, dv, dw, by, dx, cj, ck, cl, dy, jH, dz, jI, dA, cm int32
	var jJ, dB, jK, dC, o, S, e, D, dD, dE, jL, jM, v, dF, dG, dH int32
	var dI, ax, jN, dJ, dK, dL, jO, jP, jQ, bz, dM, dN, bA, dO, dP, dQ int32
	var jR, jS, jT, jU, E, dR, dS, dT, dU, dV, jV, jW, jX, jY, dW, dX int32
	var jZ, j0, dY, j1, dZ, j2, j3, ay, d0, j4, j5, d1, d2, d3, j6, d4 int32
	var j7, d5, j8, j9, Y, d6, az, ka, cn, kb, co, d7, kc, kd, ke, kf int32
	var Z, d8, d9, cp, kg, kh, aS, ea, eb, ec, aT, ed, ee, ki, ef, kj int32
	var eg, kk, kl, d, eh, km, ei, kn, ej, ko, kp, w, kq, ek, kr, el int32
	var ks, kt, em, ku, kv, kw, kx, en, eo, cq, cr, cs, aU, j, ep, eq int32
	var F, ky, kz, kA, kB, er, kC, es, kD, kE, aA, et, eu, kF, kG, ct int32
	var ev, ew, bB, kH, aB, cu, ex, kI, kJ, kK, ey, ez, cv, eA, eB, bC int32
	var bD, q, eC, kL, kM, eD, kN, kO, kP, kQ, eE, bE, kR, kS, aa, eF int32
	var cw, eG, eH, eI, eJ, eK, kT, kU, eL, kV, kW, kX, kY, eM, eN, eO int32
	var f, kZ, k0, k1, k2, eP, eQ, eR, k3, k4, eS, eT, eU, eV, k5, cx int32
	var k6, aV, eW, eX, k7, k8, k9, eY, G, la, eZ, lb, e0, lc, ld, x int32
	var e1, e2, e3, le, lf, bF, bG, e4, e5, e6, e7, aC, e8, aW, e9, y int32
	var fa, fb, fc, fd, fe, ff, lg, lh, li, lj, fg, fh, fi, fj, fk, cy int32
	var aD, lk, fl, ll, fm, lm, ln, ab, fn, fo, bH, lo, lp, n, fp, fq int32
	var aX, fr, fs, ft, lq, lr, aY, fu, fv, fw, ls, lt, fx, fy, fz, fA int32
	var fB, cz, fC, fD, bI, lu, lv, lw, fE, aZ, lx, ly, lz, cA, fF, lA int32
	var fG, lB, lC, ac, fH, lD, lE, fI, fJ, fK, fL, fM, lF, cB, lG, lH int32
	var lI, lJ, lK, fN, lL, cC, lM, lN, a0, lO, cD, T, lP, fO, a1, fP int32
	var bJ, fQ, lQ, U, ad, ae, lR, fR, lS, fS, lT, lU, H, lV, fT, lW int32
	var fU, lX, lY, fV, lZ, l4, l5, l6, fW, fX, fY, fZ, f0, cE, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, bK, l7, l8, l9, ga, gb, gc, ma, mb int32
	var gd, ge, gf, gg, mc, cF, md, me, c, mf, a2, mg, mh, cG, mi, mj int32
	var mk, ml, gh, I, mm, mn, mo, mp, mq, cH, gi, gj, gk, gl, gm, gn int32
	var mr, cI, ms, a3, gp, gq, mt, mu, mv, gr, cJ, mw, a4, mx, my, cK int32
	var mz, mA, mB, mC, gs, J, mD, mE, mF, mG, mH, cL, gt, gu, gv, gw int32
	var mI, mJ, gx, t, gy, bL, mK, mL, gz, gA, gB, mM, aE, mN, mO, a5 int32
	var gC, gD, gE, af, mP, mQ, bM, cM, gF, gG, gH, gI, a6, gJ, cN, gK int32
	var k, gL, gM, gN, gO, a7, gP, mR, mS, gQ, gR, a8, gS, mT, gT, cO int32
	var gU, gV, a9, mU, mV, mW, mX, cP, gW, gX, mY, mZ, m0, ba, gY, cQ int32
	var gZ, g0, cR, g1, cS, cT, g2, g3, r, g4, g5, cU, m1, cV, aF, bb int32
	var g6, g7, g8, g9, m2, ha, hb, m3, m4, m5, hc, m6, m7, hd, he, s int32
	var z, hf, hg, m8, m9, hh, hi, cW, hj, na, hk, cX, bN, K, L, V int32
	var nb, nc, hl, nd, cY, hm, cZ, hn, c0, ho, c1, hp, hq, ne, nf, ng int32
	var hr, hs, ht, hu, bO, aG, hv, hw, nh, hx, ni, hy, nj, nk, u, hz int32
	var hA, nl, nm, bP, hB, c2, hC, hD, hE, hF, hG, hH, hI, bQ, nn, no int32
	var hJ, N, hK, np, nq, hL, hM, nr, ns, hN, hO, nt, nu, hP, hQ, hR int32
	var nv, nw, hS, hT, hU, hV, ag, nx, ny, W, nz, nA, c3, c4, hW, hX int32
	var hY, hZ, h0, c5, bc, h1, h2, h3, h4, h5, nB, nC, nD, nE, bd, nF int32
	var nG, nH, nI, bR, h6, h7, h8, h9, nJ, nK, nL, nM, nN, nO, ia, ib int32
	var c6, ic, id, ah, nP, ie, nQ, ig, nR, nS, O, ih, ii, ij, ik, nT int32
	var nU, bS, c7, il, im, in, io, ip, iq, ir, be, nV, bT, is, it, iu int32
	var iv, iw, ix, iy, iz, iA, iB, bU, c8, c9, nW, nX, nY, da, db, bV int32
	var nZ, bW, n0, n1, n2, n3, n4, bX, iC, iD, iE, n5, n6, n7, bf, ai int32
	var iF, bY, bZ, bg, iG, n8, n9, oa, g, h, i, iH, iI, iJ, iK, iL int32
	var iM, iN, iO, iP, bh, bi, bj, b0, bk, bl, bm, bn, bo, bp, bq, aH int32
	var aI, br, iQ, iR, iS, iT, ob, oc, b1, od, b2, oe, of, b3, iU, og int32
	var oh, A, iV, iW, b4, b5, iX, iY, iZ, i0, oi, oj, ok, ol, aJ, X int32
	var i1, i2, P, Q, R, aK, aj, B, ak, C, al, am, an, ao, ap, b6 int32
	var i3, i4, i5, i6, i7, i8, b7, i9, ja, b8, jb, jc, jd, dc, dd, de int32
	var df, dg, dh, di, aL, aM, aN, aO, aP, aQ, aR, je, jf, aq, ar, as int32
	var at, au, av, aw, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, p, l int32
	var b9, jq, jr, ca, js, jt, cb, ju, jv, bs, bt int32
	var om, on int64
	_, _, _, _, _, _, _, _ = jG, jN, jQ, kQ, kY, mX, m0, m5
	bu = 0
	jw = m.G0
	b = jw - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	dj = m.G1
	om = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = om
	on = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = on
	if l3 == bu {
		goto ac
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto v
	}
	if cc == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 74109
	jN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bu
	}
	dJ = ax + 5792
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dJ
	if l2 < 1 {
		goto bw
	}
	dK = 3
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dK
	if l2 < 1 {
		goto by
	}
	dL = ax + 24710
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dL
	jO = m.G10
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, ax+98279, b)
	a = m.M
i:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bz == 0 {
		goto w
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dM {
		goto w
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dN
	if dN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bA == 0 {
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dO {
		goto x
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dP
	if dP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
x:
	dQ = m.G1
	Fn9771(m, dQ+74087, 249, dQ+2156)
	a = m.M
	bs = 0
	bt = b
j:
	m.G0 = bt + 208
	return bs
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if b9 == 0 {
		goto y
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jq {
		goto y
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jr
	if jr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
y:
	ca = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if ca == 0 {
		goto z
	}
	js = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < js {
		goto z
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jt
	if jt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
z:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+168))
	if cb == 0 {
		bs = p
		bt = l
		goto j
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ju {
		bs = p
		bt = l
		goto j
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jv
	if jv != 0 {
		bs = p
		bt = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bs = p
	bt = l
	goto j
k:
	if aq == 0 {
		goto A
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jg {
		goto A
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jh
	if jh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	if aw == 0 {
		goto B
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ji {
		goto B
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jj
	if jj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
B:
	if av == 0 {
		goto C
	}
	jk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jk {
		goto C
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jl
	if jl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	if au == 0 {
		goto D
	}
	jm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jm {
		goto D
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jn
	if jn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
D:
	if at == 0 {
		p = ar
		l = as
		goto b
	}
	jo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jo {
		p = ar
		l = as
		goto b
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jp
	if jp != 0 {
		p = ar
		l = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	p = ar
	l = as
	goto b
l:
	je = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < je {
		aq = aL
		ar = aM
		as = b
		at = aN
		au = aO
		av = aP
		aw = aQ
		goto k
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jf
	if jf != 0 {
		aq = aL
		ar = aM
		as = b
		at = aN
		au = aO
		av = aP
		aw = aQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aq = aL
	ar = aM
	as = b
	at = aN
	au = aO
	av = aP
	aw = aQ
	goto k
ag:
	if di == 0 {
		aq = dc
		ar = dd
		as = b
		at = de
		au = df
		av = dg
		aw = dh
		goto k
	}
	aL = dc
	aM = dd
	aN = de
	aO = df
	aP = dg
	aQ = dh
	aR = di
	goto l
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b6 == 0 {
		goto E
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i3 {
		goto E
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i4
	if i4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
E:
	if B == 0 {
		goto F
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i5 {
		goto F
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = i6
	if i6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if C == 0 {
		goto G
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i7 {
		goto G
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i8
	if i8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b7 == 0 {
		goto H
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < i9 {
		goto H
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ja
	if ja != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
H:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b8 == 0 {
		goto I
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jb {
		goto I
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jc
	if jc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
I:
	jd = m.G1
	Fn9771(m, jd+74087, ak, jd+2156)
	a = m.M
	dc = aj
	dd = 0
	de = al
	df = am
	dg = an
	dh = ao
	di = ap
	goto ag
c:
	aK = 0
	aj = aK
	B = P
	ak = Q
	C = R
	al = aK
	am = aK
	an = aK
	ao = aK
	ap = aK
	goto d
bA:
	jR = m.G31
	if v == jR {
		goto ah
	}
	jS = m.G30
	if v == jS {
		goto ah
	}
	jT = m.G5
	if v != jT {
		goto bB
	}
ah:
	jU = m.G31
	dS = base.B2i32(v == jU)
bC:
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto ai
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dU
	if dU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dV
	if dS == dV {
		goto bD
	}
	jV = m.G31
	if o == jV {
		goto aj
	}
	jW = m.G30
	if o == jW {
		goto aj
	}
	jX = m.G5
	if o != jX {
		goto bE
	}
aj:
	jY = m.G31
	iQ = base.B2i32(o == jY)
bF:
	if iQ == 0 {
		goto bG
	}
	iR = m.G5
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < iS {
		p = iR
		l = b
		goto b
	}
	iT = m.G5
	*(*int32)(unsafe.Add(a, uint32(iT))) = iS + 1
	p = iT
	l = b
	goto b
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+160))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dD + 1
bH:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	v = m.Env.PyObject_VectorcallMethod(m, jM, b+144, int32(-2147483647), dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dH = 283
	if v != 0 {
		goto bA
	}
	dI = 0
	P = dI
	Q = dH
	R = dI
	goto c
ac:
	switch l2 + -1 {
	case 0:
		cj = bu
		ck = 0
		goto al
	case 1:
		dw = bu
		goto am
	case 2:
		goto bI
	default:
		goto bt
	}
v:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bw == 0 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dt {
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = du
	if du != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto i
ad:
	cg = 0
	jx = m.G1
	jy = Fn9873(m, l3, l1+l2<<2, b+144, cg, b+160, l2, cc, jx+74109, cg)
	a = m.M
	if jy < cg {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dn != 0 {
		ch = dn
		goto bJ
	}
	jz = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < do {
		goto bK
	}
	jA = m.G5
	*(*int32)(unsafe.Add(a, uint32(jA))) = do + 1
bK:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dp
	ch = dp
bJ:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dq != 0 {
		ci = dq
		goto bL
	}
	jB = m.G30
	dr = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < dr {
		goto bM
	}
	jC = m.G30
	*(*int32)(unsafe.Add(a, uint32(jC))) = dr + 1
bM:
	ds = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ds
	ci = ds
bL:
	if l2 != 0 {
		o = ci
		S = ch
		goto m
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if jD != 0 {
		o = ci
		S = ch
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv + 74109
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv + 98896
	jE = m.G10
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_Format(m, jF, bv+98279, b+112)
	a = m.M
	goto v
ae:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dm {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dm + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	goto ad
af:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dl {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dl + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	goto ae
bs:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dk {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dk + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cd
	goto af
al:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dy {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dy + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cl
	if ck != 0 {
		cm = ck
		goto bR
	}
	jH = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < dz {
		goto bS
	}
	jI = m.G5
	*(*int32)(unsafe.Add(a, uint32(jI))) = dz + 1
bS:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dA
	cm = dA
bR:
	if cj != 0 {
		o = cj
		S = cm
		goto m
	}
	jJ = m.G30
	dB = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < dB {
		goto bT
	}
	jK = m.G30
	*(*int32)(unsafe.Add(a, uint32(jK))) = dB + 1
bT:
	dC = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dC
	o = dC
	S = cm
	goto m
am:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dx {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dx + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	cj = dw
	ck = by
	goto al
bI:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dv {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dv + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	dw = bx
	goto am
bu:
	dJ = ax + 6863
	goto bv
bw:
	dK = 1
	goto bx
by:
	dL = ax + 98896
	goto bz
bB:
	E = 0
	dR = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dR < E {
		aj = E
		B = E
		ak = dH
		C = E
		al = E
		am = E
		an = E
		ao = E
		ap = E
		goto d
	}
	dS = dR
	goto bC
bW:
	iX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+52))
	iZ = *(*int32)(unsafe.Add(a, uint32(iX)+56))
	if iZ == 0 {
		goto an
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	if i0 == 0 {
		goto an
	}
	oi = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	aJ = oi
ao:
	X = 0
	if aJ == X {
		aj = X
		B = X
		ak = iW
		C = iV
		al = X
		am = X
		an = X
		ao = X
		ap = X
		goto d
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < i1 {
		p = aJ
		l = b
		goto b
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = i2
	if i2 != 0 {
		p = aJ
		l = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = aJ
	l = b
	goto b
n:
	P = 0
	Q = b4
	R = b5
	goto c
bD:
	jZ = m.G5
	if S == jZ {
		goto ap
	}
	j0 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[108])))
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if dZ == 0 {
		goto bX
	}
	j2 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, e, dY)
	a = m.M
	ay = j2
bY:
	if ay != 0 {
		goto bZ
	}
	d0 = 0
	P = d0
	Q = 292
	R = d0
	goto c
bE:
	dW = 0
	dX = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dW <= dX {
		iQ = dX
		goto bF
	}
	P = 0
	Q = 284
	R = dW
	goto c
ap:
	ki = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[108])))
	kj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eg == 0 {
		goto b0
	}
	kk = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, e, ef)
	a = m.M
	d = kk
b1:
	eh = 0
	if d != 0 {
		goto b2
	}
	P = 0
	Q = 294
	R = eh
	goto c
bX:
	j3 = m.Env.PyObject_GetAttr(m, e, dY)
	a = m.M
	ay = j3
	goto bY
bZ:
	j4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+84))
	d1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if j5&33554432 != 0 {
		goto ap
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d3
	j6 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[108])))
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if d5 == d3 {
		goto b3
	}
	j8 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, e, d4)
	a = m.M
	Y = j8
b4:
	d6 = 0
	az = 293
	if Y != 0 {
		goto b5
	}
	P = d6
	Q = az
	R = 0
	goto c
b3:
	j9 = m.Env.PyObject_GetAttr(m, e, d4)
	a = m.M
	Y = j9
	goto b4
b5:
	ka = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[109])))
	kb = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if cn == kb {
		goto b6
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(d7)+84))
	kd = m.G17
	if d7 == kd {
		goto ar
	}
	if kc&268435456 == 0 {
		goto ar
	}
b6:
	ke = m.Env.PyNumber_Remainder(m, cn, co)
	a = m.M
	Z = ke
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Z
	if Z == 0 {
		P = d6
		Q = az
		R = Y
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
as:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	kg = m.G10
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	aS = Fn9763(m, kh, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cp
	ea = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ec
	if aS == ec {
		b4 = az
		b5 = cp
		goto n
	}
	aT = 0
	Fn9806(m, aS, aT, aT)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ed {
		b4 = az
		b5 = aT
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ee
	if ee != 0 {
		b4 = az
		b5 = aT
		goto n
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	P = 0
	Q = az
	R = aT
	goto c
ar:
	kf = m.Env.PyUnicode_Format(m, cn, co)
	a = m.M
	Z = kf
	goto b7
b0:
	kl = m.Env.PyObject_GetAttr(m, e, ef)
	a = m.M
	d = kl
	goto b1
b2:
	km = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[110])))
	kn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if ej == 0 {
		goto b8
	}
	ko = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, e, ei)
	a = m.M
	w = ko
b9:
	if w != 0 {
		goto ca
	}
	cr = 0
	cs = eh
au:
	aU = 0
	aj = aU
	B = cr
	ak = 295
	C = cs
	al = aU
	am = aU
	an = aU
	ao = aU
	ap = d
	goto d
b8:
	kp = m.Env.PyObject_GetAttr(m, e, ei)
	a = m.M
	w = kp
	goto b9
av:
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = F
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[111])))
	kA = m.Env.PyObject_HasAttrWithError(m, j, kz)
	a = m.M
	switch kA + 1 {
	case 0:
		aj = j
		B = F
		ak = 296
		C = F
		al = F
		am = F
		an = F
		ao = F
		ap = d
		goto d
	case 1:
		goto cb
	default:
	}
	kB = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[111])))
	kC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if es == 0 {
		goto cc
	}
	kD = m.T0[es].(func(*base.Module, int32, int32) int32)(m, j, er)
	a = m.M
	aA = kD
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aA
	if aA != 0 {
		goto ce
	}
	aH = 297
	aI = F
e:
	br = 0
	aj = j
	B = br
	ak = aH
	C = aI
	al = br
	am = br
	an = br
	ao = br
	ap = d
	goto d
ca:
	kq = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[112])))
	kr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	el = *(*int32)(unsafe.Add(a, uint32(kr)+64))
	if el == 0 {
		goto cf
	}
	ks = m.G1
	kt = m.Env.Py_EnterRecursiveCall(m, ks+15237)
	a = m.M
	if kt != 0 {
		goto ax
	}
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, w, ek, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if em != 0 {
		j = em
		goto av
	}
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku != 0 {
		goto ax
	}
	kv = m.G1
	kw = m.G12
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	m.Env.PyErr_SetString(m, kx, kv+46857)
	a = m.M
ax:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = en
	cr = w
	cs = en
	goto au
cf:
	eo = 0
	cq = m.Env.PyObject_Call(m, w, ek, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cq
	if cq != 0 {
		j = cq
		goto av
	}
	cr = w
	cs = eo
	goto au
f:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	kZ = m.G31
	if o == kZ {
		goto ay
	}
	k0 = m.G30
	if o == k0 {
		goto ay
	}
	k1 = m.G5
	if o != k1 {
		goto cg
	}
ay:
	k2 = m.G31
	eR = base.B2i32(o == k2)
ch:
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+84))
	eS = k4 & 268435456
	if eR != 0 {
		goto ci
	}
	eT = 0
	if eS != 0 {
		goto cj
	}
	bf = 0
	ai = d
J:
	iF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iF {
		bY = eT
		bZ = bf
		bg = ai
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = iF + 1
	bY = eT
	bZ = bf
	bg = ai
K:
	iG = 0
	aL = f
	aM = bg
	aN = iG
	aO = iG
	aP = bY
	aQ = bZ
	aR = bg
	goto l
az:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = eO
	goto f
cb:
	kF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kG = m.G17
	if kF != kG {
		goto ck
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		ew = ct
		goto cl
	}
	ev = ct + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ev
	ew = ev
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	aB = j
	cu = ew
cm:
	if 1073741823 < cu {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cu + 1
cn:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ex
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	kK = m.Env.PyObject_VectorcallMethod(m, kJ, b+144, int32(-2147483647), ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kK
	ey = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aA:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eA {
		goto aB
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = eB
	if eB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aB:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bC
	bD = 300
	q = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if q == bC {
		aH = bD
		aI = bC
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kL = m.G17
	if eC == kL {
		goto aC
	}
	kM = m.G5
	if q == kM {
		goto aC
	}
	eD = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eD + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kN
	kO = m.G10
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, eD+24481, b+96)
	a = m.M
	aH = bD
	aI = bC
	goto e
cc:
	kE = m.Env.PyObject_GetAttr(m, j, er)
	a = m.M
	aA = kE
	goto cd
ce:
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		f = aA
		goto f
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu == 0 {
		eO = aA
		goto az
	}
	f = aA
	goto f
ck:
	bB = m.Env.PyObject_Str(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bB
	if bB == 0 {
		aH = 300
		aI = F
		goto e
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bB)))
	aB = bB
	cu = kH
	goto cm
aC:
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eE + 1
co:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	aa = m.Env.PyObject_VectorcallMethod(m, kS, b+144, int32(-2147483647), bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aa
	eF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eF {
		goto L
	}
	cw = eF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		eH = cw
		goto cp
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG
cp:
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eI
	if eI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eJ
	if aa == eJ {
		aH = bD
		aI = bE
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kT = m.G17
	if eK == kT {
		goto cq
	}
	kU = m.G5
	if aa != kU {
		eL = m.G1
		kV = *(*int32)(unsafe.Add(a, uint32(eK)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = eL + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = kV
		kW = m.G10
		kX = *(*int32)(unsafe.Add(a, uint32(kW)))
		kY = m.Env.PyErr_Format(m, kX, eL+24481, b+80)
		a = m.M
		aH = bD
		aI = bE
		goto e
	}
cq:
	eM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eM {
		f = aa
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eN
	if eN != 0 {
		f = aa
		goto f
	}
	eO = aa
	goto az
g:
	aj = f
	B = bk
	ak = bl
	C = bm
	al = bn
	am = bo
	an = bp
	ao = bq
	ap = d
	goto d
h:
	b0 = 0
	bk = bh
	bl = bi
	bm = bj
	bn = b0
	bo = b0
	bp = b0
	bq = b0
	goto g
cg:
	eP = 0
	eQ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eP <= eQ {
		eR = eQ
		goto ch
	}
	bh = 0
	bi = 302
	bj = eP
	goto h
aD:
	iP = 0
	bh = iP
	bi = 303
	bj = iP
	goto h
aE:
	bh = 0
	bi = e1
	bj = iO
	goto h
aF:
	iN = 0
	bk = iI
	bl = iJ
	bm = iK
	bn = iL
	bo = iN
	bp = iN
	bq = iM
	goto g
a:
	iH = 0
	iI = iH
	iJ = g
	iK = h
	iL = iH
	iM = i
	goto aF
cr:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oa = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9893(m, aD, n8, n9, oa)
	a = m.M
	g = da
	h = 0
	i = bV
	goto a
M:
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9747(m, nZ)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bW
	Fn9747(m, db)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9747(m, n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bW
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn9747(m, n1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bW
	n2 = m.G85
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = Fn9892(m, aD, n3)
	a = m.M
	if n4 == bW {
		goto cr
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = iC
	if bX == iC {
		goto N
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iD {
		goto N
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iE
	if iE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
N:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9893(m, aD, n5, n6, n7)
	a = m.M
	bf = bV
	ai = d
	goto J
O:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+180))
	nX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn9893(m, aX, nW, nX, nY)
	a = m.M
	da = c8
	db = c9
	bV = n
	goto M
ci:
	if eS == 0 {
		goto cs
	}
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	cD = lO
ct:
	T = *(*int32)(unsafe.Add(a, uint32(cD)))
	if T == 0 {
		goto cu
	}
	lP = m.G5
	if T != lP {
		goto cv
	}
cu:
	fO = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if fO != 0 {
		cD = fO
		goto ct
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a1
	U = a1
	ad = a1
	ae = a1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = U
	lR = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[115])))
	lS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if fS == 0 {
		goto cx
	}
	lT = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, d, fR)
	a = m.M
	H = lT
cy:
	if H == 0 {
		goto o
	}
	lV = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[116])))
	lW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lW)+64))
	if fU == 0 {
		goto cz
	}
	lX = m.G1
	lY = m.Env.Py_EnterRecursiveCall(m, lX+15237)
	a = m.M
	if lY != 0 {
		goto o
	}
	fV = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, H, fT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fV != 0 {
		fY = fV
		goto aG
	}
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ != 0 {
		goto o
	}
	l4 = m.G1
	l5 = m.G12
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.Env.PyErr_SetString(m, l6, l4+46857)
	a = m.M
o:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bK
	Fn9747(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bK
	l7 = m.G85
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = Fn9892(m, a0, l8)
	a = m.M
	if l9 != 0 {
		goto cA
	}
	gg = 315
cB:
	Fn9893(m, a0, ae, ad, U)
	a = m.M
	bh = 0
	bi = gg
	bj = bK
	goto h
cj:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eU
	eV = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[117])))
	cx = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[118])))
	k6 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, k5, cx, k6)
	a = m.M
	if aV == eU {
		goto cC
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		G = aV
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eW + 1
	G = aV
aH:
	la = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[119])))
	lb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if e0 == 0 {
		goto cD
	}
	lc = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, G, eZ)
	a = m.M
	x = lc
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = x
	e1 = 303
	if x != 0 {
		goto cF
	}
	bh = G
	bi = e1
	bj = 0
	goto h
cC:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto cG
	}
	k7 = m.G11
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_GivenExceptionMatches(m, eX, k8)
	a = m.M
	if k9 == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	eY = Fn9774(m, cx)
	a = m.M
	if eY == 0 {
		goto aD
	}
	G = eY
	goto aH
cD:
	ld = m.Env.PyObject_GetAttr(m, G, eZ)
	a = m.M
	x = ld
	goto cE
cF:
	e2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e2 {
		goto aI
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e3
	if e3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	le = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lf = m.G43
	if le == lf {
		goto cH
	}
	aC = 0
	e8 = b + 148
	aW = x
	e9 = -2147483647
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC
	y = Fn9763(m, aW, e8, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y
	if aC == 0 {
		goto P
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fa {
		goto P
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fb
	if fb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fd {
		goto aJ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fe
	if fe != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aJ:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ff
	if y == ff {
		iO = fc
		goto aE
	}
	lg = m.G31
	if y == lg {
		goto aK
	}
	lh = m.G30
	if y == lh {
		goto aK
	}
	li = m.G5
	if y != li {
		goto cJ
	}
aK:
	lj = m.G31
	fi = base.B2i32(y == lj)
cK:
	fj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fj {
		goto aL
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fk
	if fk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cy
	if fi == cy {
		bf = cy
		ai = d
		goto J
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9891(m, aD, b+192, b+188, b+184)
	a = m.M
	lk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[115])))
	ll = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if fm == 0 {
		goto cL
	}
	lm = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, d, fl)
	a = m.M
	ab = lm
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ab
	fn = 305
	if ab != 0 {
		goto cN
	}
	fo = 0
	da = fn
	db = fo
	bV = fo
	goto M
cH:
	bF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < e4 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = e4 + 1
cO:
	e5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < e5 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = e5 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bG
	e6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e6 {
		goto aM
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e7
	if e7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aM:
	aC = bF
	e8 = b + 144
	aW = bG
	e9 = 2
	goto cI
cJ:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if fh < fg {
		iO = fg
		goto aE
	}
	fi = fh
	goto cK
cL:
	ln = m.Env.PyObject_GetAttr(m, d, fl)
	a = m.M
	ab = ln
	goto cM
cN:
	bH = 0
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[116])))
	n = Fn9807(m, ab, lp, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	if n == bH {
		da = fn
		db = bH
		bV = bH
		goto M
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fp {
		goto aN
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fq
	if fq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9891(m, aX, b+180, b+176, b+172)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fr + 1
cQ:
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fs + 1
cR:
	ft = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	aY = m.Env.PyObject_VectorcallMethod(m, lr, b+144, int32(-2147483646), int32(0))
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	if aY == 0 {
		fE = n
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	fw = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	fx = m.Env.PyObject_VectorcallMethod(m, lt, b+144, int32(-2147483645), int32(0))
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fy {
		goto aQ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fz
	if fz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fA {
		goto aR
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fB
	if fB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aR:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cz
	if fx == cz {
		fE = cz
		goto aP
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto aS
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fD
	if fD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bI
	lu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn9747(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	lv = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn9747(m, lv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bI
	lw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn9747(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bI
	fN = fx
cS:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn9747(m, lL)
	a = m.M
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	lM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn9747(m, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cC
	lN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9747(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	bf = n
	ai = fN
	goto J
aP:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aZ
	Fn9747(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	lx = m.G48
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = Fn9892(m, aX, ly)
	a = m.M
	if lz == 0 {
		c8 = 307
		c9 = aZ
		goto O
	}
	cA = m.G1
	Fn9771(m, cA+74087, 307, cA+2156)
	a = m.M
	Fn9884(m, aX, b+196, b+204, b+200)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[123])))
	lA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fG == 0 {
		goto cT
	}
	lB = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, n, fF)
	a = m.M
	ac = lB
cU:
	fH = 309
	if ac == 0 {
		c8 = fH
		c9 = aZ
		goto O
	}
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[124])))
	fI = Fn9807(m, ac, lE, 0)
	a = m.M
	if fI != 0 {
		goto cV
	}
	c8 = fH
	c9 = ac
	goto O
cT:
	lC = m.Env.PyObject_GetAttr(m, n, fF)
	a = m.M
	ac = lC
	goto cU
cV:
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fJ {
		goto aT
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fK
	if fK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aT:
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		goto aU
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fM
	if fM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aU:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn9747(m, lF)
	a = m.M
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cB
	lG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9747(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cB
	lH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9747(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cB
	lI = *(*int32)(unsafe.Add(a, uint32(b)+180))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn9893(m, aX, lI, lJ, lK)
	a = m.M
	fN = fI
	goto cS
p:
	mf = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[125])))
	mg = m.G5
	if a2 != mg {
		goto cW
	}
	mh = m.G5
	if f != mh {
		goto q
	}
Q:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gm
	gn = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[117])))
	cI = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[126])))
	ms = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, mr, cI, ms)
	a = m.M
	if a3 == gm {
		goto cX
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gp + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a3
	ah = a3
cZ:
	nP = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[127])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if ig == 0 {
		goto c0
	}
	nR = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, ah, ie)
	a = m.M
	O = nR
c1:
	ih = 325
	if O == 0 {
		bU = ih
		goto r
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ii {
		goto aV
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ij
	if ij != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aV:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ik
	nT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nU = m.G43
	if nT == nU {
		goto c2
	}
	ip = -2147483647
	iq = ik
	ir = b + 148
	be = O
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iq
	nV = Fn9763(m, be, ir, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nV
	bT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bT == 0 {
		goto R
	}
	is = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < is {
		goto R
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = it
	if it != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
R:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iv {
		goto aW
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iw
	if iw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aW:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ix == 0 {
		g = ih
		h = iu
		i = c
		goto a
	}
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iy
	iz = ix
	iA = iy
c4:
	iB = 0
	aL = f
	aM = iz
	aN = iB
	aO = iB
	aP = iA
	aQ = c
	aR = d
	goto l
cs:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f9 {
		c = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f9 + 1
	c = d
	goto p
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = T
	fP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fP {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fP + 1
c5:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bJ
	fQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fQ {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fQ + 1
c6:
	lQ = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = lQ
	ad = T
	ae = bJ
	goto cw
cx:
	lU = m.Env.PyObject_GetAttr(m, d, fR)
	a = m.M
	H = lU
	goto cy
aG:
	fZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fZ {
		goto aX
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f0
	if f0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cE
	if ae == cE {
		goto S
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f2
	if f2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f3
	if ad == f3 {
		goto T
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f4 {
		goto T
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f5
	if f5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f6
	if U == f6 {
		goto U
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f7 {
		goto U
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f8
	if f8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	c = fY
	goto p
cz:
	fW = 0
	fX = m.Env.PyObject_Call(m, H, fT, fW)
	a = m.M
	if fX == fW {
		goto o
	}
	fY = fX
	goto aG
c7:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9747(m, mc)
	a = m.M
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cF
	md = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9747(m, md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cF
	me = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn9747(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cF
	Fn9893(m, a0, ae, ad, U)
	a = m.M
	c = gd
	goto p
cA:
	ga = m.G1
	Fn9771(m, ga+74087, 315, ga+2156)
	a = m.M
	Fn9884(m, a0, b+204, b+200, b+196)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
c8:
	gc = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	gd = m.Env.PyObject_VectorcallMethod(m, mb, b+144, int32(-2147483646), int32(0))
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ge {
		goto aY
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	if gd != 0 {
		goto c7
	}
	gg = 321
	goto cB
r:
	g = bU
	h = 0
	i = c
	goto a
c9:
	mw = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[129])))
	mx = m.G5
	if a4 != mx {
		goto da
	}
	my = m.G5
	if f != my {
		goto s
	}
V:
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[130])))
	gx = Fn9762(m, mJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gx
	t = 329
	if gx == 0 {
		bU = t
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gy + 1
db:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	gz = m.Env.PyObject_VectorcallMethod(m, mL, b+144, int32(-2147483647), bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gA {
		aE = gz
		goto dc
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gB
	if gB != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dd:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aE = mM
dc:
	if aE == 0 {
		g = t
		h = bL
		i = c
		goto a
	}
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[132])))
	a5 = m.Env.PyBytes_Join(m, mO, aE)
	a = m.M
	if a5 == 0 {
		g = t
		h = bL
		i = c
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gC {
		goto aZ
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gD
	if gD != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aZ:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gE
	af = *(*int32)(unsafe.Add(a, uint32(b)+200))
	mP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mQ = m.G43
	if mP == mQ {
		goto de
	}
	a6 = af
	gJ = b + 148
	cN = gE
	gK = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	k = Fn9763(m, a6, gJ, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	Fn9747(m, cN)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gL {
		goto a0
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gM
	if gM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a0:
	gN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gN {
		goto a1
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gO
	if gO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a1:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	if k == a7 {
		g = t
		h = a7
		i = c
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mR = m.G21
	if gP == mR {
		goto dg
	}
	mS = m.G20
	if gP != mS {
		goto dh
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gQ != 2 {
		a9 = gQ
		goto a2
	}
	gR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gS {
		gT = gR
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gS + 1
	mT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gT = mT
di:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a8
	cO = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(cO)))
	if gU <= 1073741823 {
		g0 = gU
		cR = cO
		g1 = a8
		goto a3
	}
	cS = cO
	cT = a8
a4:
	g2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g2 {
		goto a5
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g3
	if g3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	s = cS
	z = cT
W:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m8 = m.G20
	if hg == m8 {
		goto dj
	}
	m9 = m.G21
	if hg != m9 {
		goto dk
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	hh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hh {
		cX = 0
		bN = hf
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hh + 1
	hi = 0
	cX = hi
	bN = hi
a6:
	K = cX
	L = 0
X:
	V = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bN != 0 {
		goto dl
	}
	nb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nc = m.G20
	hl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if nb != nc {
		goto dm
	}
	if hl <= K {
		goto t
	}
	nd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(nd+K<<2)))
	hm = *(*int32)(unsafe.Add(a, uint32(cY)))
	if hm < 1073741824 {
		c0 = cY
		ho = hm
		goto a7
	}
	c1 = cY
a8:
	bO = K + 1
	aG = c1
dn:
	if L == 0 {
		goto Y
	}
	hv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hv {
		goto Y
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hw
	if hw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	nh = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[133])))
	ni = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(ni)+72))
	if hy == 0 {
		goto do
	}
	nj = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, e, hx)
	a = m.M
	u = nj
dp:
	hz = 0
	if u == hz {
		goto a9
	}
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hA {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hA + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	bP = m.Env.PyObject_VectorcallMethod(m, nm, b+144, int32(-2147483645), int32(0))
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(u)))
	if hB < 1073741824 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
Z:
	if bP == 0 {
		goto a9
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hF {
		K = bO
		L = aG
		goto X
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hG
	if hG != 0 {
		K = bO
		L = aG
		goto X
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	K = bO
	L = aG
	goto X
ba:
	if gl == 0 {
		goto c9
	}
	goto Q
q:
	gh = 324
	I = m.Env.PyObject_RichCompare(m, f, a2, int32(2))
	a = m.M
	if I == 0 {
		bU = gh
		goto r
	}
	mm = m.G31
	if I == mm {
		goto bb
	}
	mn = m.G30
	if I == mn {
		goto bb
	}
	mo = m.G5
	if I != mo {
		goto ds
	}
bb:
	mp = m.G31
	cH = base.B2i32(I == mp)
dt:
	gi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gi {
		goto bc
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gj
	if gj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bc:
	gk = 0
	if cH < gk {
		g = gh
		h = gk
		i = c
		goto a
	}
	gl = cH
	goto ba
cW:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mi = m.G35
	if cG == mi {
		goto q
	}
	mj = m.G36
	if cG != mj {
		goto du
	}
	if f == a2 {
		goto Q
	}
	goto q
du:
	mk = m.G17
	if cG != mk {
		goto q
	}
	if f == a2 {
		goto Q
	}
	ml = m.Env.PyUnicode_Equal(m, f, a2)
	a = m.M
	gl = base.B2i32(ml != 0)
	goto ba
ds:
	mq = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cH = mq
	goto dt
cX:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto bd
	}
	mt = m.G11
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, gq, mu)
	a = m.M
	if mv != 0 {
		goto dv
	}
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gr
	g = 325
	h = gr
	i = c
	goto a
bd:
	cJ = Fn9774(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cJ
	if cJ != 0 {
		ah = cJ
		goto cZ
	}
	g = 325
	h = 0
	i = c
	goto a
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
be:
	id = 0
	bk = id
	bl = 330
	bm = hj
	bn = id
	bo = s
	bp = z
	bq = c
	goto g
a9:
	bk = 0
	bl = 331
	bm = hz
	bn = aG
	bo = s
	bp = z
	bq = c
	goto g
dw:
	hH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hH {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hH + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	hI = 0
	bQ = 333
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[135])))
	hJ = Fn9919(m, f, no)
	a = m.M
	if hJ < hI {
		g = bQ
		h = hI
		i = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if hJ != 0 {
		goto aa
	}
	hK = 0
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[136])))
	hL = Fn9919(m, N, nq)
	a = m.M
	if hL < hK {
		g = bQ
		h = hK
		i = c
		goto a
	}
	if hL != 0 {
		goto aa
	}
	hM = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[137])))
	hN = Fn9919(m, N, ns)
	a = m.M
	if hN < hM {
		g = bQ
		h = hM
		i = c
		goto a
	}
	if hN != 0 {
		goto aa
	}
	hO = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[138])))
	hP = Fn9919(m, N, nu)
	a = m.M
	if hP < hO {
		g = bQ
		h = hO
		i = c
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hQ {
		goto bf
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hR
	if hR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	if hP != 0 {
		goto u
	}
	nv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(nv)+87)))
	if nw&16 == 0 {
		goto dy
	}
	hS = 0
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if hT <= 1073741823 {
		goto dz
	}
	c6 = hS
bg:
	ic = 0
	aL = f
	aM = c
	aN = ic
	aO = ic
	aP = c6
	aQ = c
	aR = d
	goto l
bh:
	if gw == 0 {
		goto dw
	}
	goto V
s:
	gs = 326
	J = m.Env.PyObject_RichCompare(m, f, a4, int32(2))
	a = m.M
	if J == 0 {
		bU = gs
		goto r
	}
	mD = m.G31
	if J == mD {
		goto bi
	}
	mE = m.G30
	if J == mE {
		goto bi
	}
	mF = m.G5
	if J != mF {
		goto dA
	}
bi:
	mG = m.G31
	cL = base.B2i32(J == mG)
dB:
	gt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gt {
		goto bj
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gu
	if gu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bj:
	gv = 0
	if cL < gv {
		g = gs
		h = gv
		i = c
		goto a
	}
	gw = cL
	goto bh
da:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mz = m.G35
	if cK == mz {
		goto s
	}
	mA = m.G36
	if cK != mA {
		goto dC
	}
	if f == a4 {
		goto V
	}
	goto s
dC:
	mB = m.G17
	if cK != mB {
		goto s
	}
	if f == a4 {
		goto V
	}
	mC = m.Env.PyUnicode_Equal(m, f, a4)
	a = m.M
	gw = base.B2i32(mC != 0)
	goto bh
dA:
	mH = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cL = mH
	goto dB
de:
	bM = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gF {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gF + 1
dD:
	gG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gG {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gG + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bM
	gH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gH {
		goto bk
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gI
	if gI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	a6 = bM
	gJ = b + 144
	cN = cM
	gK = 2
	goto df
dh:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r == 0 {
		g = t
		h = a7
		i = c
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g4 {
		goto bl
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g5
	if g5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bl:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cU
	m1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(m1)+112))
	aF = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aF
	if aF == cU {
		g6 = cU
		goto dF
	}
	bb = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bb != 0 {
		goto dG
	}
	g6 = 1
dF:
	g7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g7 {
		goto bm
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g8
	if g8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	g9 = 0
	m2 = Fn9908(m)
	a = m.M
	if m2 != 0 {
		g = t
		h = g9
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g6
	ha = m.G1
	if aF != 0 {
		goto dH
	}
	hb = 24710
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ha + hb
	m3 = m.G25
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, ha+49421, b+64)
	a = m.M
	g = t
	h = g9
	i = c
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint32(cR))) = g0 + 1
	cS = cR
	cT = g1
	goto a4
dJ:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ba
	gY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gY {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gY + 1
dK:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= gZ {
		cS = cQ
		cT = ba
		goto a4
	}
	g0 = gZ
	cR = cQ
	g1 = ba
	goto a3
a2:
	if a9 < 3 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	mU = m.G1
	mV = m.G25
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+98363, b+32)
	a = m.M
	g = t
	h = a7
	i = c
	goto a
dg:
	gV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gV == 2 {
		goto dJ
	}
	a9 = gV
	goto a2
dL:
	cP = 0
	if a9 < cP {
		g = t
		h = cP
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	gW = m.G1
	if a9 == 1 {
		goto dM
	}
	gX = 24710
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gW + gX
	mY = m.G25
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, gW+49421, b+48)
	a = m.M
	g = t
	h = cP
	i = c
	goto a
dM:
	gX = 98896
	goto dN
dG:
	hc = 0
	m6 = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	m7 = Fn9907(m, m6, 2)
	a = m.M
	if hc <= m7 {
		goto dO
	}
	iI = bb
	iJ = t
	iK = r
	iL = hc
	iM = c
	goto aF
dH:
	hb = 98896
	goto dI
dO:
	hd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hd {
		s = bb
		z = aF
		goto W
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = he
	if he != 0 {
		s = bb
		z = aF
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = bb
	z = aF
	goto W
dk:
	cW = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cW
	hj = 0
	if cW == hj {
		goto be
	}
	na = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(na)+112))
	if hk == 0 {
		goto be
	}
	cX = -1
	bN = hk
	goto a6
t:
	hs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hs {
		goto bn
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ht
	if ht != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hu {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hu + 1
dP:
	dc = f
	dd = z
	de = L
	df = s
	dg = z
	dh = c
	di = d
	goto ag
dl:
	hp = m.T0[bN].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if hp != 0 {
		bO = K
		aG = hp
		goto dn
	}
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto t
	}
	ne = m.G22
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = Fn9795(m, hq, nf)
	a = m.M
	if ng != 0 {
		goto dQ
	}
	hr = 0
	bk = hr
	bl = 330
	bm = hr
	bn = L
	bo = s
	bp = z
	bq = c
	goto g
a7:
	*(*int32)(unsafe.Add(a, uint32(c0))) = ho + 1
	c1 = c0
	goto a8
dm:
	if hl <= K {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(V+K<<2+16)))
	hn = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hn {
		c1 = cZ
		goto a8
	}
	c0 = cZ
	ho = hn
	goto a7
dQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
do:
	nk = m.Env.PyObject_GetAttr(m, e, hx)
	a = m.M
	u = nk
	goto dp
dr:
	c2 = hB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hD = c2
dS:
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hE
	if hE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto Z
dR:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hC {
		goto Z
	}
	hD = hC
	goto dS
dy:
	ia = 0
	ib = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ib {
		bY = ia
		bZ = c
		bg = d
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ib + 1
	bY = ia
	bZ = c
	bg = d
	goto K
dz:
	*(*int32)(unsafe.Add(a, uint32(c))) = hT + 1
	c6 = hS
	goto bg
u:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9891(m, ag, b+192, b+188, b+184)
	a = m.M
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[139])))
	W = Fn9762(m, ny)
	a = m.M
	if W == 0 {
		goto bo
	}
	nz = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nA = m.G43
	if nz == nA {
		goto dT
	}
	h0 = b + 148
	c5 = 0
	bc = W
	h1 = -2147483647
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c5
	h2 = Fn9763(m, bc, h0, h1)
	a = m.M
	Fn9747(m, c5)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h3 {
		goto bp
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = h4
	if h4 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bp:
	if h2 == 0 {
		goto bo
	}
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h5
	nB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9893(m, ag, nB, nC, nD)
	a = m.M
	iz = h2
	iA = h5
	goto c4
aa:
	hU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hU {
		goto u
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hV
	if hV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto u
bo:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9747(m, nE)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bd
	nF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9747(m, nF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bd
	nG = m.G25
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = Fn9892(m, ag, nH)
	a = m.M
	if nI == bd {
		goto dV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = h6
	if bR == h6 {
		goto ab
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h7 {
		goto ab
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h8
	if h8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ab:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h9 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h9 + 1
dW:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9893(m, ag, nJ, nK, nL)
	a = m.M
	c6 = 0
	goto bg
dT:
	c3 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hW {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hW + 1
dX:
	hX = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hX {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = hX + 1
dY:
	hY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hY {
		goto bq
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hZ
	if hZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	h0 = b + 144
	c5 = c4
	bc = c3
	h1 = 2
	goto dU
dV:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9893(m, ag, nM, nN, nO)
	a = m.M
	g = 335
	h = bd
	i = c
	goto a
c0:
	nS = m.Env.PyObject_GetAttr(m, ah, ie)
	a = m.M
	O = nS
	goto c1
c2:
	bS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bS
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	il = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < il {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = il + 1
dZ:
	im = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < im {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = im + 1
d0:
	in = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < in {
		goto br
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = io
	if io != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
br:
	ip = 2
	iq = bS
	ir = b + 144
	be = c7
	goto c3
bG:
	ob = m.G5
	oc = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[108])))
	od = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if S != ob {
		goto d1
	}
	if b2 == 0 {
		goto d2
	}
	oe = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, e, b1)
	a = m.M
	b3 = oe
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b3
	if b3 != 0 {
		p = b3
		l = b
		goto b
	}
	iU = 0
	P = iU
	Q = 287
	R = iU
	goto c
d1:
	if b2 == 0 {
		goto d4
	}
	og = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, e, b1)
	a = m.M
	A = og
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = A
	iV = 0
	iW = 289
	if A != 0 {
		goto bW
	}
	b4 = iW
	b5 = iV
	goto n
d2:
	of = m.Env.PyObject_GetAttr(m, e, b1)
	a = m.M
	b3 = of
	goto d3
d4:
	oh = m.Env.PyObject_GetAttr(m, e, b1)
	a = m.M
	A = oh
	goto d5
an:
	if iY == 0 {
		goto d6
	}
	oj = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	if oj != 0 {
		ok = Fn9920(m, A, S)
		a = m.M
		aJ = ok
		goto ao
	}
d6:
	ol = Fn9921(m, A, S)
	a = m.M
	aJ = ol
	goto ao
}
