//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p31"
	"unsafe"
)

func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cE = Fn400(m, bX, fd, fe)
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
	Fn389(m, lI+42397, dm, lI+2451)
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
	e8 = Fn411(m, dt)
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
	fp = Fn411(m, dw)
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
	cr = Fn383(m, pV)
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
	f2 = Fn411(m, dA)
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
	Fn369(m, h)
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
	Q = Fn383(m, m2)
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
	af = Fn400(m, b1, gr, gs)
	a = m.M
	Fn369(m, dD)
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
	Fn369(m, l0)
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
	Fn369(m, af)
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
	gE = Fn575(m, z, A)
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
	L = Fn383(m, nl)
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
	ah = Fn400(m, b3, gU, gV)
	a = m.M
	Fn369(m, dJ)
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
	Fn369(m, ah)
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
	Fn369(m, h)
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
	i = Fn395(m, ai, bc, hb)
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
	bd = Fn549(m, aj, nF, 1, hj)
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
	ho = Fn576(m, i, bd)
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
	b6 = Fn383(m, nH)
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
	hv = Fn560(m, i, nL)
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
	Fn369(m, c)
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
	R = Fn383(m, nV)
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
	g = Fn400(m, b8, hM, hN)
	a = m.M
	Fn369(m, dP)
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
	S = Fn383(m, nZ)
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
	e = Fn400(m, b9, hU, hV)
	a = m.M
	Fn369(m, dT)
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
	Fn369(m, l0)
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
	Fn369(m, ak)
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
	h4 = Fn576(m, T, al)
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
	bf = Fn395(m, U, am, il)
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
	an = Fn574(m, B, bg, 1)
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
	bh = Fn395(m, V, ao, 0)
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
	ap = Fn574(m, C, bi, 1)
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
	as = Fn570(m, o7, n, 2)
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
	pQ = Fn555(m)
	a = m.M
	if pQ != 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kR
	kU = m.G1
	if ar != 0 {
		goto dR
	}
	kV = 30796
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kU + kV
	pR = m.G25
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_Format(m, pS, kU+60307, b+32)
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
	oZ = m.Env.PyErr_Format(m, oY, oW+124907, b)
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
	jl = 30796
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jk + jl
	o0 = m.G25
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = m.Env.PyErr_Format(m, o1, jk+60307, b+16)
	a = m.M
	cj = dW
	ck = jj
	cl = j
	goto h
dY:
	jl = 125401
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
	o5 = Fn558(m, o4)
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
	bj = Fn660(m, l, o9)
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
	at = Fn592(m, as, bj, jA)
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
	jI = Fn561(m, at, au)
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
	N = Fn383(m, pl)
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
	ce = Fn395(m, n, av, 1)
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
	cP = Fn549(m, l, pj, jU, jU)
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
	cg = Fn383(m, px)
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
	I = Fn400(m, cf, j3, j4)
	a = m.M
	Fn369(m, d2)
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
	Fn369(m, c)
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
	km = Fn401(m, k, pF)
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
	P = Fn383(m, pJ)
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
	aw = Fn400(m, ci, ky, kz)
	a = m.M
	Fn369(m, d6)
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
	Fn369(m, aw)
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
	ch = Fn571(m, pH, X, 1)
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
	kV = 125401
	goto dS
cb:
	if 1073741823 < cV {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cV + 1
eA:
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[29])))
	cs = Fn383(m, pZ)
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
	Fn369(m, c)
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
	Fn369(m, c)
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
func Fn1553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var eq, nj, b, fG, nk, er, nl, bN, fH, fI, nm, nn, no, fJ, aJ, fK int32
	var fL, fM, np, fN, nq, fO, nr, ns, bA, bO, nt, nu, fP, fQ, fR, nv int32
	var es, nw, bP, fS, fT, nx, ny, nz, fU, J, nA, fV, nB, fW, nC, nD int32
	var E, aj, fX, fY, nE, fZ, nF, f0, nG, nH, aK, nI, nJ, c3, et, f1 int32
	var f2, f3, f4, f5, f6, bQ, aL, nK, ak, f7, c4, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, r, nL, gk, nM, gl, nN, nO, c5, gm int32
	var eu, bR, nP, gn, nQ, gp, nR, nS, c6, ev, nT, gq, nU, gr, nV, nW int32
	var c7, n, c8, gs, nX, ew, nY, bS, gt, nZ, gu, gv, n0, n1, n2, ex int32
	var n3, bT, ey, gw, gx, gy, gz, gA, n4, ez, n5, bU, gB, gC, n6, n7 int32
	var n8, gD, eA, al, n9, oa, c9, da, gE, gF, gG, gH, gI, bV, gJ, bB int32
	var eB, gK, gL, gM, gN, gO, gP, bW, ob, gQ, oc, od, am, oe, gR, of int32
	var gS, og, oh, K, gT, eC, oi, gU, oj, gV, ok, ol, F, o, gW, gX int32
	var gY, om, eD, on, bX, gZ, g0, oo, op, oq, g1, eE, aM, or, g2, os int32
	var g3, ot, ou, aN, g4, g5, g6, eF, g7, g8, g9, ha, hb, ov, eG, hc int32
	var ow, p, aO, ox, L, oy, oz, oA, oB, oC, eH, hd, he, eI, oD, N int32
	var oE, oF, oG, oH, oI, eJ, hf, hg, hh, hi, oJ, oK, hj, hk, oL, oM int32
	var hl, hm, j, oN, oO, hn, ho, hp, db, oP, c, hq, hr, hs, oQ, eK int32
	var oR, bY, ht, hu, oS, oT, oU, eL, eM, hv, e, hw, hx, f, hy, hz int32
	var hA, hB, eN, oV, oW, k, aP, an, ao, w, x, l, eO, oX, oY, oZ int32
	var O, P, hC, dc, o0, o1, g, hD, hE, o2, o3, hF, hG, bZ, hH, o4 int32
	var hI, eP, hJ, hK, b0, o5, o6, o7, o8, eQ, hL, hM, o9, pa, pb, b1 int32
	var hN, eR, hO, eS, hP, hQ, eT, eU, hR, hS, s, hT, hU, eV, pc, eW int32
	var bC, b2, hV, hW, hX, eX, pd, hY, pe, pf, eY, hZ, h0, y, Q, pg int32
	var b3, h1, h2, ph, h3, bD, pi, pj, h, b4, h4, pk, pl, h5, h6, eZ int32
	var h7, pm, h8, e0, h9, ia, b5, pn, po, pp, pq, e1, ib, ic, pr, ps int32
	var pt, dd, id, e2, ie, e3, ig, ih, t, ii, ij, e4, pu, e5, aQ, ik int32
	var il, im, in, io, pv, ip, pw, px, e6, iq, ir, bE, de, is, it, py int32
	var b6, iu, iv, pz, iw, e7, ix, iy, df, pA, pB, ap, e8, pC, iz, pD int32
	var iA, pE, pF, R, iB, iC, pG, pH, bF, b7, iD, iE, e9, fa, iF, iG int32
	var dg, aR, dh, di, fb, pI, iH, iI, dj, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, b8, iU, pJ, z, iV, pK, pL, iW, iX, pM, pN, iY int32
	var iZ, pO, pP, i0, i1, i2, pQ, i3, pR, i4, pS, i5, i6, i, fc, u int32
	var i7, pT, pU, i8, i9, dk, bG, pV, ja, aS, pW, S, jb, jc, b9, pX int32
	var pY, aT, jd, je, pZ, p0, aq, p1, jf, p2, jg, p3, p4, G, jh, ji int32
	var p5, p6, dl, fd, jj, jk, jl, jm, dm, jn, jo, ca, p7, ar, jp, fe int32
	var jq, jr, js, jt, ju, jv, jw, dn, jx, p8, cb, jy, jz, jA, p9, qa int32
	var qb, jB, jC, qc, qd, qe, H, A, B, ff, fg, T, as, U, qf, qg int32
	var jD, cc, qh, fh, jE, fi, jF, jG, fj, fk, jH, jI, qi, qj, qk, aU int32
	var jJ, jK, I, bH, jL, fl, ql, qm, at, qn, jM, qo, jN, qp, qq, aV int32
	var jO, jP, do, qr, qs, jQ, jR, qt, qu, au, qv, jS, qw, jT, qx, qy int32
	var aW, jU, jV, fm, qz, qA, jW, jX, fn, qB, qC, av, qD, jY, qE, jZ int32
	var qF, qG, aX, j0, j1, fo, qH, qI, j2, j3, qJ, q, j4, j5, j6, qK int32
	var qL, cd, ce, j7, j8, fp, fq, j9, ka, cf, aY, dp, dq, fr, kb, kc int32
	var kd, dr, ke, aw, bI, fs, ft, aZ, a0, cg, ds, kf, bJ, qM, qN, d int32
	var kg, qO, qP, kh, ki, dt, kj, qQ, kk, fu, kl, km, ch, qR, qS, qT int32
	var qU, fv, kn, ko, qV, qW, qX, ci, kp, fw, kq, cj, kr, ks, v, kt int32
	var ku, qY, fx, bK, kv, kw, qZ, q0, kx, ky, kz, kA, a1, kB, du, q1 int32
	var dv, kC, kD, q2, kE, fy, kF, kG, kH, fz, q3, kI, kJ, q4, q5, q6 int32
	var ax, ay, kK, kL, kM, kN, kO, kP, kQ, kR, ck, fA, dw, a2, a3, fB int32
	var dx, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, ld, le, lf, a4, q7, lg, q8, lh, q9, ra int32
	var V, li, lj, lk, rb, rc, fC, fD, ll, lm, ln, lo, a5, lp, bL, lq int32
	var rd, cl, lr, re, ls, lt, fE, lu, lv, lw, lx, ly, lz, lA, lB, dy int32
	var rf, lC, rg, rh, lD, lE, lF, lG, lH, lI, lJ, lK, lL, C, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, az, aA int32
	var aB, aC, aD, aE, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX int32
	var lY, lZ, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf int32
	var mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, ms, mt, cm, cn int32
	var co, cp, cq, aF, cr, cs, ct, cu, cv, cw, cx, cy, cz, mu, mv, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bM, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, mw, mx, D, my, bm int32
	var bn, bo, mz, eg, eh, ei, ej, ek, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM int32
	var mN, aG, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, el int32
	var mO, mP, em, mQ, mR, mS, fF, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, mT, mU, c0, c1, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, c2, bz, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4 int32
	var m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, en, eo, ep, nh int32
	var ni, aH, aI int32
	_, _, _, _, _, _, _, _, _ = o8, pb, pq, pt, qb, qe, qU, qX, q6
	eq = 0
	nj = m.G0
	b = nj - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eq
	fG = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[32])))
	er = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[33])))
	nl = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, nk, er, nl)
	a = m.M
	if bN == eq {
		goto bB
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fH {
		aJ = bN
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fH + 1
	aJ = bN
X:
	fK = m.Env.PyObject_IsInstance(m, l1, aJ)
	a = m.M
	if fK != -1 {
		goto bC
	}
	aB = aJ
	aC = 398
	aD = 0
c:
	aE = 0
	lM = aB
	lN = aC
	lO = aD
	lP = aE
	lQ = aE
	lR = aE
	lS = aE
	lT = aE
	lU = aE
	lV = aE
	lW = aE
bD:
	lX = 0
	lY = lM
	lZ = lN
	l2 = lO
	l3 = lP
	l4 = lQ
	l5 = lR
	l6 = lS
	l7 = lT
	l8 = lU
	l9 = lV
	ma = lW
	mb = lX
	mc = lX
bE:
	md = lY
	me = lZ
	mf = l2
	mg = l3
	mh = l4
	mi = l5
	mj = l6
	mk = l7
	ml = l8
	mm = l9
	mn = ma
	mo = mb
	mp = mc
	mq = 0
bF:
	mr = 0
	a6 = md
	a7 = mr
	a8 = me
	a9 = mf
	ba = mg
	bb = mh
	bc = mr
	bd = mi
	be = mj
	bf = mk
	bg = ml
	bh = mm
	bi = mn
	bj = mo
	bk = mp
	bl = mq
k:
	ms = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ms {
		cm = a7
		cn = a8
		co = a9
		cp = ba
		cq = bb
		aF = bc
		cr = bd
		cs = be
		ct = bf
		cu = bg
		cv = bh
		cw = bi
		cx = bj
		cy = bk
		cz = bl
		goto l
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = mt
	if mt != 0 {
		cm = a7
		cn = a8
		co = a9
		cp = ba
		cq = bb
		aF = bc
		cr = bd
		cs = be
		ct = bf
		cu = bg
		cv = bh
		cw = bi
		cx = bj
		cy = bk
		cz = bl
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	cm = a7
	cn = a8
	co = a9
	cp = ba
	cq = bb
	aF = bc
	cr = bd
	cs = be
	ct = bf
	cu = bg
	cv = bh
	cw = bi
	cx = bj
	cy = bk
	cz = bl
l:
	if aF == 0 {
		goto u
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mu {
		goto u
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mv
	if mv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
u:
	dP = cs
	dQ = cm
	dR = cn
	dS = co
	dT = cp
	dU = cq
	dV = ct
	dW = cu
	dX = cv
	dY = cw
	dZ = cx
	d0 = cy
	d1 = cz
	d2 = cr
Y:
	if dQ == 0 {
		goto bG
	}
	bM = dQ
	d3 = dR
	d4 = dS
	d5 = dT
	d6 = dU
	d7 = dW
	d8 = dX
	d9 = d2
	ea = dP
	eb = dV
	ec = dZ
	ed = d0
	ee = d1
	ef = dY
v:
	mw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < mw {
		goto Z
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = mx
	if mx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
Z:
	aG = d3
	W = d4
	X = d5
	Y = d6
	Z = d7
	aa = d8
	ab = d9
	ac = ea
	ad = eb
	ae = ef
	af = ec
	ag = ed
	ah = ee
	ai = 0
d:
	el = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if el == 0 {
		goto w
	}
	mO = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < mO {
		goto w
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = mP
	if mP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
w:
	em = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if em == 0 {
		goto x
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < mQ {
		goto x
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = mR
	if mR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
x:
	mS = m.G1
	Fn1374(m, mS+7376, aG, mS+2848)
	a = m.M
	fF = 0
	if W == fF {
		c0 = fF
		c1 = b
		bp = X
		bq = Y
		br = Z
		bs = aa
		bt = ab
		bu = ac
		bv = ad
		bw = ae
		bx = af
		by = ag
		c2 = ah
		bz = ai
		goto y
	}
	cL = fF
	cM = b
	cN = W
	cO = X
	cP = Y
	cQ = Z
	cR = aa
	cS = ab
	cT = ac
	cU = ad
	cV = ae
	cW = af
	cX = ag
	cY = ah
	cZ = ai
aa:
	mT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < mT {
		c0 = cL
		c1 = cM
		bp = cO
		bq = cP
		br = cQ
		bs = cR
		bt = cS
		bu = cT
		bv = cU
		bw = cV
		bx = cW
		by = cX
		c2 = cY
		bz = cZ
		goto y
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = mU
	if mU != 0 {
		c0 = cL
		c1 = cM
		bp = cO
		bq = cP
		br = cQ
		bs = cR
		bt = cS
		bu = cT
		bv = cU
		bw = cV
		bx = cW
		by = cX
		c2 = cY
		bz = cZ
		goto y
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	c0 = cL
	c1 = cM
	bp = cO
	bq = cP
	br = cQ
	bs = cR
	bt = cS
	bu = cT
	bv = cU
	bw = cV
	bx = cW
	by = cX
	c2 = cY
	bz = cZ
y:
	if bp == 0 {
		goto z
	}
	mV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mV {
		goto z
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mW
	if mW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	if bq == 0 {
		goto A
	}
	mX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mX {
		goto A
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mY
	if mY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
A:
	if br == 0 {
		goto B
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mZ {
		goto B
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = m0
	if m0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
B:
	if bs == 0 {
		goto C
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < m1 {
		goto C
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = m2
	if m2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
C:
	if bt == 0 {
		goto D
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < m3 {
		goto D
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = m4
	if m4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
D:
	if bu == 0 {
		goto E
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < m5 {
		goto E
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = m6
	if m6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
E:
	if bv == 0 {
		goto F
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < m7 {
		goto F
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = m8
	if m8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
F:
	if bw == 0 {
		goto G
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < m9 {
		goto G
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = na
	if na != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
G:
	if bx == 0 {
		goto H
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < nb {
		goto H
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = nc
	if nc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
H:
	if by == 0 {
		goto I
	}
	nd = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < nd {
		goto I
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ne
	if ne != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
I:
	if bz == 0 {
		goto J
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nf {
		goto J
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ng
	if ng != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
J:
	if c2 == 0 {
		aH = c0
		aI = c1
		goto e
	}
	en = c0
	eo = c1
	ep = c2
bH:
	nh = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < nh {
		aH = en
		aI = eo
		goto e
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = ni
	if ni != 0 {
		aH = en
		aI = eo
		goto e
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	aH = en
	aI = eo
e:
	m.G0 = aI + 176
	return aH
ab:
	mN = 0
	aG = mB
	W = mC
	X = mD
	Y = mE
	Z = mF
	aa = mG
	ab = mH
	ac = mI
	ad = mJ
	ae = mK
	af = mL
	ag = mM
	ah = mN
	ai = mN
	goto d
j:
	mA = 0
	mB = cB
	mC = cC
	mD = cD
	mE = cE
	mF = cF
	mG = cG
	mH = cH
	mI = cI
	mJ = cJ
	mK = cK
	mL = mA
	mM = mA
	goto ab
m:
	cA = 0
	cB = eg
	cC = eh
	cD = ei
	cE = ej
	cF = ek
	cG = cA
	cH = cA
	cI = cA
	cJ = cA
	cK = cA
	goto j
f:
	mz = 0
	eg = bm
	eh = bn
	ei = bo
	ej = mz
	ek = mz
	goto m
a:
	my = 0
	bm = D
	bn = my
	bo = my
	goto f
ac:
	D = 398
	goto a
bB:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto bI
	}
	nm = m.G11
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, fI, nn)
	a = m.M
	if no == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	fJ = Fn1377(m, er)
	a = m.M
	if fJ == 0 {
		goto ac
	}
	aJ = fJ
	goto X
ad:
	bm = 400
	bn = bO
	bo = 0
	goto f
bG:
	aG = dR
	W = dS
	X = dT
	Y = dU
	Z = dW
	aa = dX
	ab = d2
	ac = dP
	ad = dV
	ae = dY
	af = dZ
	ag = d0
	ah = d1
	ai = 0
	goto d
bC:
	fL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fL {
		goto ae
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fM
	if fM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ae:
	if fK == 0 {
		goto bJ
	}
	np = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[34])))
	nq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if fO == 0 {
		goto bK
	}
	nr = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, l1, fN)
	a = m.M
	bA = nr
bL:
	bO = 0
	if bA != 0 {
		goto bM
	}
	bm = 399
	bn = bO
	bo = 0
	goto f
b:
	bm = az
	bn = aA
	bo = 0
	goto f
af:
	D = 402
	goto a
K:
	if dz == 0 {
		cm = dA
		cn = dB
		co = dC
		cp = dD
		cq = dE
		aF = dF
		cr = dG
		cs = dH
		ct = dI
		cu = dJ
		cv = dK
		cw = dL
		cx = dM
		cy = dN
		cz = dO
		goto l
	}
	a6 = dz
	a7 = dA
	a8 = dB
	a9 = dC
	ba = dD
	bb = dE
	bc = dF
	bd = dG
	be = dH
	bf = dI
	bg = dJ
	bh = dK
	bi = dL
	bj = dM
	bk = dN
	bl = dO
	goto k
ag:
	C = 0
	dz = lH
	dA = lI
	dB = lJ
	dC = C
	dD = C
	dE = C
	dF = lK
	dG = C
	dH = C
	dI = C
	dJ = C
	dK = C
	dL = C
	dM = C
	dN = C
	dO = lL
	goto K
ah:
	lH = lD
	lI = lE
	lJ = lF
	lK = lG
	lL = 0
	goto ag
ai:
	q7 = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[35])))
	q8 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(q8)+72))
	if lh == 0 {
		goto bN
	}
	q9 = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, a4, lg)
	a = m.M
	V = q9
bO:
	li = 411
	if V == 0 {
		D = li
		goto a
	}
	lj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lj {
		goto aj
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lk
	if lk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aj:
	rb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	rc = m.G43
	if rb == rc {
		goto bP
	}
	a5 = 0
	lp = b + 148
	bL = V
	lq = -2147483648
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	rd = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cl
	if cl != 0 {
		goto bR
	}
	lA = a5
	lB = bL
bS:
	lD = lA
	lE = lB
	lF = 411
	lG = 0
	goto ah
ak:
	lf = 0
	bM = k3
	d3 = k4
	d4 = k5
	d5 = k6
	d6 = k7
	d7 = k8
	d8 = k9
	d9 = la
	ea = lb
	eb = lc
	ec = ld
	ed = lf
	ee = lf
	ef = le
	goto v
L:
	k3 = k
	k4 = hD
	k5 = c
	k6 = e
	k7 = f
	k8 = O
	k9 = P
	la = w
	lb = x
	lc = l
	ld = dc
	le = 0
	goto ak
al:
	k3 = kS
	k4 = kT
	k5 = kU
	k6 = kV
	k7 = kW
	k8 = kX
	k9 = kY
	la = kZ
	lb = k0
	lc = k1
	ld = 0
	le = k2
	goto ak
n:
	kS = k
	kT = hD
	kU = c
	kV = e
	kW = f
	kX = O
	kY = P
	kZ = w
	k0 = x
	k1 = l
	k2 = dx
	goto al
g:
	fB = 0
	dP = y
	dQ = k
	dR = a2
	dS = c
	dT = e
	dU = f
	dV = l
	dW = O
	dX = P
	dY = fB
	dZ = fB
	d0 = fB
	d1 = a3
	d2 = Q
	goto Y
am:
	dw = 0
	dz = aQ
	dA = k
	dB = 421
	dC = c
	dD = e
	dE = f
	dF = io
	dG = Q
	dH = y
	dI = l
	dJ = O
	dK = P
	dL = dw
	dM = dw
	dN = dw
	dO = dw
	goto K
M:
	lD = z
	lE = fA
	lF = 426
	lG = 0
	goto ah
an:
	fg = 0
	T = fg
	as = fg
	U = fg
bT:
	if ff != 0 {
		goto bU
	}
	qf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qg = m.G20
	jD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if qf != qg {
		goto bV
	}
	if jD <= cc {
		goto o
	}
	qh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(qh+cc<<2)))
	jE = *(*int32)(unsafe.Add(a, uint32(fh)))
	if jE < 1073741824 {
		jG = jE
		fj = fh
		goto ao
	}
	fk = fh
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cc + 1
	ds = fk
bW:
	Fn1343(m, as)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kf {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kf + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	bJ = 0
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[37])))
	d = m.Env.PyObject_VectorcallMethod(m, qN, b+144, int32(-2147483646), bJ)
	a = m.M
	Fn1343(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bJ
	if d != 0 {
		goto bY
	}
	ax = 0
	ay = bJ
h:
	kK = 0
	kL = ax
	kM = 430
	kN = ay
	kO = T
	kP = kK
	kQ = U
	kR = kK
bZ:
	ck = 0
	dz = B
	dA = kL
	dB = kM
	dC = i
	dD = ck
	dE = ck
	dF = kN
	dG = ck
	dH = kO
	dI = kP
	dJ = ck
	dK = ck
	dL = u
	dM = ds
	dN = kQ
	dO = kR
	goto K
aq:
	A = 0
	aG = 438
	W = b9
	X = A
	Y = A
	Z = A
	aa = A
	ab = A
	ac = A
	ad = A
	ae = A
	af = A
	ag = A
	ah = aT
	ai = A
	goto d
N:
	H = 0
	bM = fe
	d3 = 438
	d4 = jx
	d5 = H
	d6 = H
	d7 = H
	d8 = H
	d9 = H
	ea = H
	eb = H
	ec = H
	ed = H
	ee = aT
	ef = H
	goto v
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = il
	jB = m.G1
	if aQ != 0 {
		goto b1
	}
	jC = 30796
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jB + jC
	qc = m.G25
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_Format(m, qd, jB+60307, b+32)
	a = m.M
	goto am
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hV
	jz = m.G1
	if bC != 0 {
		goto b4
	}
	jA = 30796
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jz + jA
	p9 = m.G25
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_Format(m, qa, jz+60307, b+80)
	a = m.M
	dx = eX
	goto n
b6:
	iU = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iU {
		z = db
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iU + 1
	pJ = *(*int32)(unsafe.Add(a, uint32(am)))
	z = pJ
b7:
	iV = 0
	pK = m.G20
	pL = m.Env.PyObject_RichCompare(m, z, pK, int32(2))
	a = m.M
	iW = Fn1530(m, pL)
	a = m.M
	if iW < iV {
		fA = iV
		goto M
	}
	if iW != 0 {
		goto ar
	}
	iX = 0
	pM = m.G21
	pN = m.Env.PyObject_RichCompare(m, z, pM, int32(2))
	a = m.M
	iY = Fn1530(m, pN)
	a = m.M
	if iY < iX {
		fA = iX
		goto M
	}
	if iY != 0 {
		goto ar
	}
	iZ = 0
	pO = m.G56
	pP = m.Env.PyObject_RichCompare(m, z, pO, int32(2))
	a = m.M
	i0 = Fn1530(m, pP)
	a = m.M
	if i0 < iZ {
		fA = iZ
		goto M
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i1 {
		goto as
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i2
	if i2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
as:
	if i0 != 0 {
		goto p
	}
	pQ = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[38])))
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(pR)+72))
	if i4 == 0 {
		goto b8
	}
	pS = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, l0, i3)
	a = m.M
	S = pS
b9:
	jb = 437
	if S == 0 {
		D = jb
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jc {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = jc + 1
ca:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[39])))
	aT = m.Env.PyObject_VectorcallMethod(m, pY, b+144, int32(-2147483647), b9)
	a = m.M
	Fn1343(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	jd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jd {
		goto at
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = je
	if je != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	if aT == 0 {
		az = jb
		aA = b9
		goto b
	}
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[40])))
	aq = Fn1361(m, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aq
	if aq == 0 {
		goto aq
	}
	p1 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[41])))
	p2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if jg == 0 {
		goto cb
	}
	p3 = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, aq, jf)
	a = m.M
	G = p3
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
	if G == 0 {
		goto aq
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jh {
		goto au
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ji
	if ji != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
au:
	p5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	p6 = m.G43
	if p5 == p6 {
		goto cd
	}
	dm = 0
	jn = b + 148
	jo = -2147483648
	ca = G
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dm
	p7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ar
	if ar == 0 {
		jv = dm
		goto cf
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jp {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = jp + 1
cg:
	fe = m.Env.PyObject_Vectorcall(m, ca, jn, jo, ar)
	a = m.M
	Fn1343(m, dm)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jq {
		goto av
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jr
	if jr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
av:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jt {
		goto aw
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ju
	if ju != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if fe != 0 {
		goto ch
	}
	jv = js
cf:
	jw = 0
	lH = jv
	lI = jw
	lJ = 438
	lK = jw
	lL = aT
	goto ag
ci:
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = fb
	iT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iT {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iT + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(dj)+20)) = c
	b8 = 0
	cL = dj
	cM = b
	cN = c
	cO = e
	cP = f
	cQ = an
	cR = ao
	cS = w
	cT = x
	cU = l
	cV = b8
	cW = b8
	cX = b8
	cY = b8
	cZ = b8
	goto aa
ax:
	kS = iJ
	kT = iK
	kU = iL
	kV = iM
	kW = iN
	kX = iO
	kY = iP
	kZ = iQ
	k0 = iR
	k1 = iS
	k2 = 0
	goto al
bJ:
	gs = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[32])))
	ew = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[43])))
	nY = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, nX, ew, nY)
	a = m.M
	if bS == 0 {
		goto ck
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bS)))
	if gt < 1073741824 {
		goto cl
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if nZ == bS {
		goto O
	}
	am = l1 + 4
ay:
	oe = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[38])))
	of = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if gS == 0 {
		goto cm
	}
	og = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, l0, gR)
	a = m.M
	K = og
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	gT = 407
	eC = 0
	if K == eC {
		az = gT
		aA = eC
		goto b
	}
	oi = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[44])))
	oj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(oj)+72))
	if gV == 0 {
		goto co
	}
	ok = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, K, gU)
	a = m.M
	F = ok
cp:
	o = 0
	if F == o {
		aG = gT
		W = eC
		X = o
		Y = o
		Z = o
		aa = o
		ab = o
		ac = o
		ad = o
		ae = o
		af = o
		ag = o
		ah = o
		ai = o
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gW {
		goto az
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gX
	if gX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
az:
	gY = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[32])))
	eD = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[45])))
	on = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, om, eD, on)
	a = m.M
	if bX == 0 {
		goto cq
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gZ {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gZ + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bX
	aM = bX
cs:
	or = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[46])))
	os = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if g3 == 0 {
		goto ct
	}
	ot = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, aM, g2)
	a = m.M
	aN = ot
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	g4 = 407
	if aN != 0 {
		goto cv
	}
	aB = F
	aC = g4
	aD = 0
	goto c
bK:
	ns = m.Env.PyObject_GetAttr(m, l1, fN)
	a = m.M
	bA = ns
	goto bL
bM:
	nt = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+84))
	fP = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fP {
		goto aA
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fQ
	if fQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aA:
	if nu&268435456 == 0 {
		goto cw
	}
	fR = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[32])))
	es = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[40])))
	nw = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, nv, es, nw)
	a = m.M
	if bP == 0 {
		goto cx
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fS {
		J = bP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fS + 1
	J = bP
aB:
	nA = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[41])))
	nB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if fW == 0 {
		goto cy
	}
	nC = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, J, fV)
	a = m.M
	E = nC
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	if E != 0 {
		goto cA
	}
	aj = 0
	iJ = J
	iK = 400
	iL = aj
	iM = aj
	iN = aj
	iO = aj
	iP = aj
	iQ = aj
	iR = aj
	iS = aj
	goto ax
cw:
	nP = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[34])))
	nQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if gp == 0 {
		goto cB
	}
	nR = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, l1, gn)
	a = m.M
	c6 = nR
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c6
	ev = 401
	if c6 == 0 {
		az = ev
		aA = bO
		goto b
	}
	nT = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[47])))
	nU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if gr == 0 {
		goto cD
	}
	nV = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, l1, gq)
	a = m.M
	c7 = nV
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	if c7 == 0 {
		az = ev
		aA = bO
		goto b
	}
	n = 0
	c8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c8 == n {
		aG = ev
		W = bO
		X = n
		Y = n
		Z = n
		aa = n
		ab = n
		ac = n
		ad = n
		ae = n
		af = n
		ag = n
		ah = n
		ai = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c8)+20)) = c7
	*(*int32)(unsafe.Add(a, uint32(c8)+16)) = c6
	aH = c8
	aI = b
	goto e
cx:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto cF
	}
	nx = m.G11
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_GivenExceptionMatches(m, fT, ny)
	a = m.M
	if nz == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	fU = Fn1377(m, es)
	a = m.M
	if fU == 0 {
		goto ad
	}
	J = fU
	goto aB
cy:
	nD = m.Env.PyObject_GetAttr(m, J, fV)
	a = m.M
	E = nD
	goto cz
cA:
	fX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fX {
		goto aC
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fY
	if fY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	nE = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[34])))
	nF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if f0 == 0 {
		goto cG
	}
	nG = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, l1, fZ)
	a = m.M
	aK = nG
cH:
	if aK != 0 {
		goto cI
	}
	D = 400
	goto a
cG:
	nH = m.Env.PyObject_GetAttr(m, l1, fZ)
	a = m.M
	aK = nH
	goto cH
cI:
	nI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nJ = m.G43
	if nI == nJ {
		goto cJ
	}
	f5 = -2147483648
	f6 = b + 148
	bQ = E
	aL = 0
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	nK = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	if ak == 0 {
		gi = aK
		gj = aL
		goto cL
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f7 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = f7 + 1
cM:
	c4 = m.Env.PyObject_Vectorcall(m, bQ, f6, f5, ak)
	a = m.M
	if aL == 0 {
		goto P
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f8 {
		goto P
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f9
	if f9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
P:
	ga = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ga {
		goto aD
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gb
	if gb != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aD:
	gc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gc {
		goto aE
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gd
	if gd != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gf {
		goto aF
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gg
	if gg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aF:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gh
	if c4 != 0 {
		goto cN
	}
	gi = ge
	gj = gh
cL:
	r = 0
	cm = gi
	cn = 400
	co = r
	cp = r
	cq = r
	aF = gj
	cr = r
	cs = r
	ct = r
	cu = r
	cv = r
	cw = r
	cx = r
	cy = r
	cz = r
	goto l
cJ:
	c3 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	et = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < f1 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = f1 + 1
cO:
	f2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < f2 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = f2 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c3
	f3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f3 {
		goto aG
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f4
	if f4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	f5 = 1
	f6 = b + 144
	bQ = c3
	aL = et
	goto cK
cN:
	nL = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[47])))
	nM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if gl == 0 {
		goto cQ
	}
	nN = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, l1, gk)
	a = m.M
	c5 = nN
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c5
	gm = 400
	eu = 0
	if c5 == eu {
		aB = c4
		aC = gm
		aD = eu
		goto c
	}
	bR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	if bR == 0 {
		aB = c4
		aC = gm
		aD = eu
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = c5
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = c4
	aH = bR
	aI = b
	goto e
cQ:
	nO = m.Env.PyObject_GetAttr(m, l1, gk)
	a = m.M
	c5 = nO
	goto cR
cB:
	nS = m.Env.PyObject_GetAttr(m, l1, gn)
	a = m.M
	c6 = nS
	goto cC
cD:
	nW = m.Env.PyObject_GetAttr(m, l1, gq)
	a = m.M
	c7 = nW
	goto cE
O:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gz
	gA = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[32])))
	ez = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[48])))
	n5 = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, n4, ez, n5)
	a = m.M
	if bU == gz {
		goto cS
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gB {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gB + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	al = bU
cU:
	n9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	oa = m.G43
	if n9 == oa {
		goto cV
	}
	gI = b + 148
	bV = al
	gJ = -2147483647
	bB = 0
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	eB = Fn1366(m, bV, gI, gJ)
	a = m.M
	if bB == 0 {
		goto Q
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gK {
		goto Q
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gL
	if gL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
Q:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gN {
		goto aH
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gO
	if gO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if eB != 0 {
		goto cX
	}
	gP = gM
cY:
	bm = 403
	bn = gP
	bo = 0
	goto f
aI:
	gw = l1 + 4
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1073741823 < ey {
		goto aJ
	}
	gy = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gy
	if gy != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	if gx == bT {
		goto O
	}
	am = gw
	goto ay
ck:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto cZ
	}
	n0 = m.G11
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_GivenExceptionMatches(m, gv, n1)
	a = m.M
	if n2 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	ex = Fn1377(m, ew)
	a = m.M
	if ex == 0 {
		goto af
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(ex)))
	bT = ex
	ey = n3
	goto aI
cl:
	gu = gt + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gu
	bT = bS
	ey = gu
	goto aI
aJ:
	if gx != bT {
		am = gw
		goto ay
	}
	goto O
cX:
	bW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bW
	if bW != 0 {
		goto c0
	}
	aB = eB
	aC = 403
	aD = 0
	goto c
cS:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto aK
	}
	n6 = m.G11
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_GivenExceptionMatches(m, gC, n7)
	a = m.M
	if n8 != 0 {
		goto c1
	}
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gD
	gP = gD
	goto cY
aK:
	eA = Fn1377(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eA
	if eA != 0 {
		al = eA
		goto cU
	}
	D = 403
	goto a
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cV:
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gE {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gE + 1
c2:
	gF = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < gF {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = gF + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	gG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gG {
		goto aL
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gH
	if gH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aL:
	gI = b + 144
	bV = da
	gJ = 2
	bB = c9
	goto cW
c0:
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = eB
	ob = m.G5
	gQ = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < gQ {
		goto c4
	}
	oc = m.G5
	*(*int32)(unsafe.Add(a, uint32(oc))) = gQ + 1
c4:
	od = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = od
	aH = bW
	aI = b
	goto e
cm:
	oh = m.Env.PyObject_GetAttr(m, l0, gR)
	a = m.M
	K = oh
	goto cn
co:
	ol = m.Env.PyObject_GetAttr(m, K, gU)
	a = m.M
	F = ol
	goto cp
cq:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 == 0 {
		goto aM
	}
	oo = m.G11
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_GivenExceptionMatches(m, g0, op)
	a = m.M
	if oq != 0 {
		goto c5
	}
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g1
	aB = F
	aC = 407
	aD = g1
	goto c
aM:
	eE = Fn1377(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eE
	if eE != 0 {
		aM = eE
		goto cs
	}
	aB = F
	aC = 407
	aD = 0
	goto c
c5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
ct:
	ou = m.Env.PyObject_GetAttr(m, aM, g2)
	a = m.M
	aN = ou
	goto cu
cv:
	g5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g5 {
		goto aN
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = g6
	if g6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aN:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eF
	g7 = Fn1510(m, F, aN)
	a = m.M
	if g7 < eF {
		aB = F
		aC = g4
		aD = eF
		goto c
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g8 {
		goto aO
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g9
	if g9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aO:
	ha = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ha {
		goto aP
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hb
	if hb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ov = m.G5
	if l1 == ov {
		goto q
	}
	if g7 != 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(am)))
	hc = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < hc {
		p = eG
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = hc + 1
	ow = *(*int32)(unsafe.Add(a, uint32(am)))
	p = ow
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p
	aO = 409
	ox = m.G17
	L = m.Env.PyObject_RichCompare(m, p, ox, int32(2))
	a = m.M
	if L == 0 {
		D = aO
		goto a
	}
	oy = m.G31
	if L == oy {
		goto aQ
	}
	oz = m.G30
	if L == oz {
		goto aQ
	}
	oA = m.G5
	if L != oA {
		goto c7
	}
aQ:
	oB = m.G31
	eH = base.B2i32(L == oB)
c8:
	hd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hd {
		goto aR
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = he
	if he != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aR:
	eI = 0
	if eH < eI {
		az = aO
		aA = eI
		goto b
	}
	if eH != 0 {
		goto r
	}
	oD = m.G36
	N = m.Env.PyObject_RichCompare(m, p, oD, int32(2))
	a = m.M
	if N == 0 {
		az = aO
		aA = eI
		goto b
	}
	oE = m.G31
	if N == oE {
		goto aS
	}
	oF = m.G30
	if N == oF {
		goto aS
	}
	oG = m.G5
	if N != oG {
		goto c9
	}
aS:
	oH = m.G31
	eJ = base.B2i32(N == oH)
da:
	hf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hf {
		goto aT
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hg
	if hg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aT:
	hh = 0
	if eJ < hh {
		az = aO
		aA = hh
		goto b
	}
	if eJ != 0 {
		goto r
	}
	hi = 0
	oJ = m.G35
	oK = m.Env.PyObject_RichCompare(m, p, oJ, int32(2))
	a = m.M
	hj = Fn1530(m, oK)
	a = m.M
	if hj < hi {
		az = aO
		aA = hi
		goto b
	}
	if hj != 0 {
		goto r
	}
	hk = 0
	oL = m.G59
	oM = m.Env.PyObject_RichCompare(m, p, oL, int32(2))
	a = m.M
	hl = Fn1530(m, oM)
	a = m.M
	if hk <= hl {
		goto db
	}
	hm = 0
	hy = aO
	hz = hm
	hA = hm
	hB = hk
dc:
	eg = hy
	eh = hz
	ei = hA
	ej = 0
	ek = hB
	goto m
dd:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eN
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[49])))
	k = Fn1524(m, l1, eN, oW, b+160, b+156)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	if k != 0 {
		goto de
	}
	eg = 416
	eh = c
	ei = e
	ej = f
	ek = eN
	goto m
df:
	hv = 0
	e = m.Env.PyList_New(m, hv)
	a = m.M
	if e != 0 {
		goto dg
	}
	hw = 0
	eg = 414
	eh = c
	ei = hw
	ej = hv
	ek = hw
	goto m
q:
	hs = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[32])))
	eK = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[40])))
	oR = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, oQ, eK, oR)
	a = m.M
	if bY == 0 {
		goto dh
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ht {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ht + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
	a4 = bY
	goto ai
c7:
	oC = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	eH = oC
	goto c8
r:
	hq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hq {
		goto aU
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hr
	if hr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto q
c9:
	oI = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	eJ = oI
	goto da
db:
	if hl != 0 {
		goto r
	}
	j = 0
	oN = m.G52
	oO = m.Env.PyObject_RichCompare(m, p, oN, int32(2))
	a = m.M
	hn = Fn1530(m, oO)
	a = m.M
	if hn < j {
		aG = aO
		W = j
		X = j
		Y = j
		Z = j
		aa = j
		ab = j
		ac = j
		ad = j
		ae = j
		af = j
		ag = j
		ah = j
		ai = j
		goto d
	}
	ho = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ho {
		goto aV
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hp
	if hp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if hn != 0 {
		goto q
	}
	db = *(*int32)(unsafe.Add(a, uint32(am)))
	oP = m.G9
	if db != oP {
		goto b6
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto df
	}
	D = 413
	goto a
dh:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto aW
	}
	oS = m.G11
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = m.Env.PyErr_GivenExceptionMatches(m, hu, oT)
	a = m.M
	if oU != 0 {
		goto dj
	}
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eL
	bm = 411
	bn = eL
	bo = eL
	goto f
aW:
	eM = Fn1377(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eM
	if eM != 0 {
		a4 = eM
		goto ai
	}
	D = 411
	goto a
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
dg:
	hx = 0
	f = m.Env.PyList_New(m, hx)
	a = m.M
	if f != 0 {
		goto dd
	}
	hy = 415
	hz = c
	hA = e
	hB = hx
	goto dc
de:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	an = aP
	ao = aP
	w = aP
	x = aP
	l = aP
dk:
	eO = 0
	oX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	oZ = Fn1514(m, k, oX, b+164, b+172, b+168, oY)
	a = m.M
	switch oZ + 1 {
	case 0:
		bM = k
		d3 = 416
		d4 = c
		d5 = e
		d6 = f
		d7 = an
		d8 = ao
		d9 = w
		ea = x
		eb = l
		ec = eO
		ed = eO
		ee = eO
		ef = aP
		goto v
	case 1:
		goto dl
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn1343(m, an)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn1343(m, ao)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hC {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hC + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	dc = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[37])))
	g = m.Env.PyObject_VectorcallMethod(m, o1, b+144, int32(-2147483646), dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	Fn1343(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dc
	hD = 417
	if g == dc {
		goto L
	}
	hE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o2 = m.G21
	if hE == o2 {
		goto dn
	}
	o3 = m.G20
	if hE != o3 {
		goto do
	}
	hF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hF != 2 {
		b0 = hF
		goto aX
	}
	hG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hH {
		hI = hG
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hH + 1
	o4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hI = o4
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bZ
	eP = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if hJ <= 1073741823 {
		eS = eP
		hP = hJ
		hQ = bZ
		goto aY
	}
	eT = eP
	eU = bZ
aZ:
	hR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hR {
		goto a0
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hS
	if hS != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	y = eT
	Q = eU
R:
	Fn1343(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Fn1343(m, x)
	a = m.M
	pg = m.G5
	if y == pg {
		goto a1
	}
	b3 = Fn1554(m, c, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b3
	if b3 != 0 {
		goto dq
	}
	a2 = 419
	a3 = 0
	goto g
dl:
	ix = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ix {
		goto a2
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iy
	if iy != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = df
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[40])))
	ap = Fn1361(m, pB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	e8 = 425
	if ap == df {
		cB = e8
		cC = c
		cD = e
		cE = f
		cF = an
		cG = ao
		cH = w
		cI = x
		cJ = l
		cK = df
		goto j
	}
	pC = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[50])))
	pD = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if iA == 0 {
		goto dr
	}
	pE = m.T0[iA].(func(*base.Module, int32, int32) int32)(m, ap, iz)
	a = m.M
	R = pE
ds:
	if R == 0 {
		cB = e8
		cC = c
		cD = e
		cE = f
		cF = an
		cG = ao
		cH = w
		cI = x
		cJ = l
		cK = df
		goto j
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iB {
		goto a3
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iC
	if iC != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	pG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pH = m.G43
	if pG == pH {
		goto dt
	}
	dg = -2147483646
	aR = R
	dh = 0
	di = b + 148
S:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dh
	fb = Fn1366(m, aR, di, dg)
	a = m.M
	pI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn1343(m, pI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iH {
		goto a4
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iI
	if iI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a4:
	if fb != 0 {
		goto du
	}
	cB = e8
	cC = c
	cD = e
	cE = f
	cF = an
	cG = ao
	cH = w
	cI = x
	cJ = l
	cK = 0
	goto j
dv:
	e7 = 0
	dP = de
	dQ = k
	dR = iw
	dS = c
	dT = e
	dU = f
	dV = bE
	dW = O
	dX = P
	dY = e7
	dZ = e7
	d0 = e7
	d1 = bD
	d2 = Q
	goto Y
do:
	s = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if s == 0 {
		goto L
	}
	hT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hT {
		goto a5
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hU
	if hU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a5:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eV
	pc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(pc)+112))
	bC = m.T0[eW].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bC
	if bC == eV {
		hV = eV
		goto dw
	}
	b2 = m.T0[eW].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if b2 != 0 {
		goto dx
	}
	hV = 1
dw:
	hW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hW {
		goto a6
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hX
	if hX != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a6:
	eX = 0
	pd = Fn1525(m)
	a = m.M
	if pd == eX {
		goto b3
	}
	dx = eX
	goto n
aY:
	*(*int32)(unsafe.Add(a, uint32(eS))) = hP + 1
	eT = eS
	eU = hQ
	goto aZ
dy:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	hN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hN {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hN + 1
dz:
	eR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	hO = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741824 <= hO {
		eT = eR
		eU = b1
		goto aZ
	}
	eS = eR
	hP = hO
	hQ = b1
	goto aY
aX:
	if b0 < 3 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	o5 = m.G1
	o6 = m.G25
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = m.Env.PyErr_Format(m, o7, o5+124907, b+48)
	a = m.M
	goto L
dn:
	hK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hK == 2 {
		goto dy
	}
	b0 = hK
	goto aX
dA:
	eQ = 0
	if b0 < eQ {
		dx = eQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	hL = m.G1
	if b0 == 1 {
		goto dB
	}
	hM = 30796
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hL + hM
	o9 = m.G25
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_Format(m, pa, hL+60307, b+64)
	a = m.M
	dx = eQ
	goto n
dB:
	hM = 125401
	goto dC
dx:
	hY = 0
	pe = m.T0[eW].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	pf = Fn1531(m, pe)
	a = m.M
	if !(hY <= pf) {
		eY = 0
		a6 = b2
		a7 = k
		a8 = 417
		a9 = c
		ba = e
		bb = f
		bc = s
		bd = w
		be = x
		bf = l
		bg = O
		bh = P
		bi = hY
		bj = eY
		bk = eY
		bl = eY
		goto k
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hZ {
		y = b2
		Q = bC
		goto R
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = h0
	if h0 != 0 {
		y = b2
		Q = bC
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	y = b2
	Q = bC
	goto R
a1:
	ph = Fn1550(m, e, Q)
	a = m.M
	if ph != -1 {
		goto dD
	}
	a2 = 420
	a3 = 0
	goto g
dq:
	h1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < h1 {
		goto a7
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = h2
	if h2 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto a1
dD:
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h3 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h3 + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	bD = 0
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[37])))
	h = m.Env.PyObject_VectorcallMethod(m, pj, b+144, int32(-2147483646), bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	Fn1343(m, l0)
	a = m.M
	b4 = 421
	if h == bD {
		a2 = b4
		a3 = bD
		goto g
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pk = m.G21
	if h4 == pk {
		goto dF
	}
	pl = m.G20
	if h4 != pl {
		goto dG
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h5 != 2 {
		b5 = h5
		goto a8
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < h7 {
		h8 = h6
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = h7 + 1
	pm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	h8 = pm
dH:
	e0 = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < h9 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = h9 + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e0
	e3 = eZ
a9:
	ig = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ig {
		goto ba
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ih
	if ih != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	bE = e3
T:
	Fn1343(m, l)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(b)+172))
	is = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < is {
		goto bb
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = it
	if it != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	py = m.G5
	if de == py {
		goto bc
	}
	b6 = Fn1554(m, c, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	if b6 != 0 {
		goto dJ
	}
	iw = 423
dK:
	goto dv
dG:
	t = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if t == 0 {
		a2 = b4
		a3 = bD
		goto g
	}
	ii = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ii {
		goto bd
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ij
	if ij != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bd:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e4
	pu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(pu)+112))
	aQ = m.T0[e5].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aQ == e4 {
		il = e4
		goto dL
	}
	ik = m.T0[e5].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ik
	if ik != 0 {
		goto dM
	}
	il = 1
dL:
	im = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < im {
		goto be
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = in
	if in != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
be:
	io = 0
	pv = Fn1525(m)
	a = m.M
	if pv == io {
		goto b0
	}
	goto am
dN:
	dd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	id = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < id {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = id + 1
dO:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e2
	ie = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < ie {
		e3 = dd
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = ie + 1
	e3 = dd
	goto a9
a8:
	if b5 < 3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	pn = m.G1
	po = m.G25
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, pn+124907, b)
	a = m.M
	a2 = b4
	a3 = bD
	goto g
dF:
	ia = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ia == 2 {
		goto dN
	}
	b5 = ia
	goto a8
dP:
	e1 = 0
	if b5 < e1 {
		a2 = b4
		a3 = e1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	ib = m.G1
	if b5 == 1 {
		goto dQ
	}
	ic = 30796
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ib + ic
	pr = m.G25
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = m.Env.PyErr_Format(m, ps, ib+60307, b+16)
	a = m.M
	a2 = b4
	a3 = e1
	goto g
dQ:
	ic = 125401
	goto dR
dM:
	ip = 0
	pw = m.T0[e5].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	px = Fn1531(m, pw)
	a = m.M
	if !(ip <= px) {
		e6 = 0
		a6 = aQ
		a7 = k
		a8 = 421
		a9 = c
		ba = e
		bb = f
		bc = t
		bd = Q
		be = y
		bf = l
		bg = O
		bh = P
		bi = ip
		bj = e6
		bk = e6
		bl = e6
		goto k
	}
	iq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iq {
		bE = aQ
		goto T
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ir
	if ir != 0 {
		bE = aQ
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bE = aQ
	goto T
bc:
	pz = Fn1550(m, f, bE)
	a = m.M
	if pz != -1 {
		an = O
		ao = P
		w = Q
		x = de
		l = bE
		goto dk
	}
	iw = 424
	goto dK
dJ:
	iu = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iu {
		goto bf
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iv
	if iv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto bc
dr:
	pF = m.Env.PyObject_GetAttr(m, ap, iz)
	a = m.M
	R = pF
	goto ds
dt:
	bF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bF
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iD {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iD + 1
dS:
	iE = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iE {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = iE + 1
dT:
	e9 = 3
	fa = b + 144
	iF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iF {
		dg = e9
		aR = b7
		dh = bF
		di = fa
		goto S
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iG
	if iG != 0 {
		dg = e9
		aR = b7
		dh = bF
		di = fa
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	dg = e9
	aR = b7
	dh = bF
	di = fa
	goto S
du:
	dj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dj != 0 {
		goto ci
	}
	iJ = fb
	iK = 425
	iL = c
	iM = e
	iN = f
	iO = an
	iP = ao
	iQ = w
	iR = x
	iS = l
	goto ax
b8:
	pW = m.Env.PyObject_GetAttr(m, l0, i3)
	a = m.M
	S = pW
	goto b9
p:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto dU
	}
	D = 427
	goto a
ar:
	i5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i5 {
		goto p
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i6
	if i6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto p
dU:
	fc = 0
	u = m.Env.PyList_New(m, fc)
	a = m.M
	if u == 0 {
		bm = 428
		bn = i
		bo = fc
		goto f
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(am)))
	pT = m.G20
	if i7 == pT {
		goto dV
	}
	pU = m.G21
	if i7 != pU {
		goto dW
	}
dV:
	i8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i8 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i8 + 1
dX:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i9
	B = l1
	ff = i9
	goto an
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	dk = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if dk == 0 {
		bG = 0
		cB = 429
		cC = i
		cD = fc
		cE = bG
		cF = bG
		cG = bG
		cH = bG
		cI = bG
		cJ = bG
		cK = u
		goto j
	}
	pV = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(pV)+112))
	if ja != 0 {
		B = dk
		ff = ja
		goto an
	}
	aS = 0
	lM = dk
	lN = 429
	lO = i
	lP = aS
	lQ = aS
	lR = aS
	lS = aS
	lT = aS
	lU = aS
	lV = aS
	lW = u
	goto bD
cb:
	p4 = m.Env.PyObject_GetAttr(m, aq, jf)
	a = m.M
	G = p4
	goto cc
cd:
	dl = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < jj {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = jj + 1
dY:
	jk = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jk {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = jk + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dl
	jl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jl {
		goto bg
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jm
	if jm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bg:
	dm = fd
	jn = b + 144
	jo = 1
	ca = dl
	goto ce
ch:
	dn = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dn
	jx = 0
	if dn == jx {
		goto N
	}
	p8 = m.Env.PyDict_SetItem(m, dn, aT, l1)
	a = m.M
	if p8 < 0 {
		goto N
	}
	cb = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cb
	if cb == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(cb)+20)) = dn
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = fe
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jy
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jy
	en = cb
	eo = b
	ep = aT
	goto bH
b4:
	jA = 125401
	goto b5
b1:
	jC = 125401
	goto b2
bh:
	kG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kG {
		goto bi
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kH
	if kH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bi:
	fz = 0
	q3 = Fn1525(m)
	a = m.M
	if q3 == fz {
		goto d0
	}
	ax = fz
	ay = 0
	goto h
bj:
	fy = 0
	kL = fy
	kM = kE
	kN = bJ
	kO = du
	kP = fy
	kQ = a1
	kR = fy
	goto bZ
d1:
	kE = 433
	goto bj
o:
	jJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jJ {
		goto bk
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jK
	if jK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bk:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I != 0 {
		goto d2
	}
	bH = 0
	mB = 434
	mC = i
	mD = bH
	mE = bH
	mF = bH
	mG = bH
	mH = bH
	mI = T
	mJ = bH
	mK = u
	mL = as
	mM = U
	goto ab
bU:
	jH = m.T0[ff].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if jH != 0 {
		ds = jH
		goto bW
	}
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		goto o
	}
	qi = m.G22
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = Fn1396(m, jI, qj)
	a = m.M
	if qk != 0 {
		goto d3
	}
	aU = 0
	md = B
	me = 429
	mf = i
	mg = aU
	mh = aU
	mi = aU
	mj = T
	mk = aU
	ml = aU
	mm = aU
	mn = u
	mo = as
	mp = U
	mq = aU
	goto bF
ao:
	*(*int32)(unsafe.Add(a, uint32(fj))) = jG + 1
	fk = fj
	goto ap
bV:
	if jD <= cc {
		goto o
	}
	fi = *(*int32)(unsafe.Add(a, uint32(B+16+cc<<2)))
	jF = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < jF {
		fk = fi
		goto ap
	}
	jG = jF
	fj = fi
	goto ao
d3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
d2:
	jL = 434
	fl = 0
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[40])))
	at = Fn1361(m, qm)
	a = m.M
	if at == fl {
		a0 = fl
		goto i
	}
	qn = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[51])))
	qo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if jN == 0 {
		goto d4
	}
	qp = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, at, jM)
	a = m.M
	aV = qp
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aV
	if aV == 0 {
		fs = at
		ft = fl
		goto U
	}
	jO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jO {
		goto bl
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jP
	if jP != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bl:
	do = 0
	qr = m.G20
	qs = m.Env.PyDict_SetItem(m, I, qr, aV)
	a = m.M
	if qs < do {
		a0 = do
		goto i
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jQ {
		goto bm
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jR
	if jR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bm:
	qt = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[40])))
	au = Fn1361(m, qu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	if au == 0 {
		a0 = do
		goto i
	}
	qv = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[52])))
	qw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(qw)+72))
	if jT == 0 {
		goto d6
	}
	qx = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, au, jS)
	a = m.M
	aW = qx
d7:
	if aW == 0 {
		a0 = do
		goto i
	}
	jU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jU {
		goto bn
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jV
	if jV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bn:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fm
	qz = m.G21
	qA = m.Env.PyDict_SetItem(m, I, qz, aW)
	a = m.M
	if qA < fm {
		fs = aW
		ft = fm
		goto U
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jW {
		goto bo
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jX
	if jX != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bo:
	fn = 0
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[40])))
	av = Fn1361(m, qC)
	a = m.M
	if av == fn {
		a0 = fn
		goto i
	}
	qD = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[53])))
	qE = *(*int32)(unsafe.Add(a, uint32(av)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(qE)+72))
	if jZ == 0 {
		goto d8
	}
	qF = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, av, jY)
	a = m.M
	aX = qF
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	if aX == 0 {
		fs = av
		ft = fn
		goto U
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < j0 {
		goto bp
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = j1
	if j1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bp:
	fo = 0
	qH = m.G56
	qI = m.Env.PyDict_SetItem(m, I, qH, aX)
	a = m.M
	if qI < fo {
		a0 = fo
		goto i
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < j2 {
		goto bq
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = j3
	if j3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bq:
	qJ = *(*int32)(unsafe.Add(a, uint32(am)))
	q = Fn1373(m, I, qJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	if q == 0 {
		a0 = fo
		goto i
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j4 {
		goto br
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = j5
	if j5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
br:
	j6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j6 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = j6 + 1
ea:
	qK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	qL = m.G43
	if qK == qL {
		goto eb
	}
	cf = 0
	aY = q
	dp = -2147483647
	dq = b + 148
V:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	fr = Fn1366(m, aY, dq, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fr
	Fn1343(m, cf)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kb {
		goto bs
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kc
	if kc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bs:
	kd = 0
	if fr == kd {
		goto bt
	}
	dr = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dr == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(dr)+16)) = fr
	ke = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ke {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ke + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(dr)+20)) = i
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aw
	cL = dr
	cM = b
	cN = i
	cO = aw
	cP = aw
	cQ = aw
	cR = aw
	cS = aw
	cT = T
	cU = aw
	cV = u
	cW = as
	cX = U
	cY = aw
	cZ = q
	goto aa
i:
	cg = 0
	lY = I
	lZ = jL
	l2 = i
	l3 = a0
	l4 = cg
	l5 = cg
	l6 = T
	l7 = cg
	l8 = cg
	l9 = cg
	ma = u
	mb = as
	mc = U
	goto bE
d4:
	qq = m.Env.PyObject_GetAttr(m, at, jM)
	a = m.M
	aV = qq
	goto d5
U:
	aZ = 0
	a6 = I
	a7 = fs
	a8 = jL
	a9 = i
	ba = ft
	bb = aZ
	bc = aZ
	bd = aZ
	be = T
	bf = aZ
	bg = aZ
	bh = aZ
	bi = u
	bj = as
	bk = U
	bl = aZ
	goto k
d6:
	qy = m.Env.PyObject_GetAttr(m, au, jS)
	a = m.M
	aW = qy
	goto d7
d8:
	qG = m.Env.PyObject_GetAttr(m, av, jY)
	a = m.M
	aX = qG
	goto d9
eb:
	cd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < j7 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = j7 + 1
ed:
	j8 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < j8 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = j8 + 1
ee:
	fp = 2
	fq = b + 144
	j9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j9 {
		cf = ce
		aY = cd
		dp = fp
		dq = fq
		goto V
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ka
	if ka != 0 {
		cf = ce
		aY = cd
		dp = fp
		dq = fq
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cf = ce
	aY = cd
	dp = fp
	dq = fq
	goto V
bt:
	bI = 0
	aG = 435
	W = i
	X = kd
	Y = bI
	Z = bI
	aa = bI
	ab = bI
	ac = T
	ad = bI
	ae = u
	af = as
	ag = U
	ah = bI
	ai = q
	goto d
bY:
	kg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qO = m.G21
	if kg == qO {
		goto ef
	}
	qP = m.G20
	if kg != qP {
		goto eg
	}
	kh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kh != 2 {
		ch = kh
		goto bu
	}
	ki = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < kj {
		kk = ki
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = kj + 1
	qQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kk = qQ
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dt
	fu = *(*int32)(unsafe.Add(a, uint32(kk)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < kl {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = kl + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fu
	cj = dt
bv:
	kr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kr {
		a1 = cj
		goto s
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ks
	if ks == 0 {
		kz = d
		kA = cj
		goto bw
	}
	a1 = cj
s:
	Fn1343(m, U)
	a = m.M
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kB
	du = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn1343(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kB
	q1 = m.G5
	if du == q1 {
		goto t
	}
	dv = Fn1554(m, i, du)
	a = m.M
	if dv != 0 {
		goto ej
	}
	kE = 432
	goto bj
bw:
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
	a1 = kA
	goto s
eg:
	v = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if v == 0 {
		ax = d
		ay = bJ
		goto h
	}
	kt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kt {
		goto bx
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ku
	if ku != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bx:
	qY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(qY)+112))
	bK = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	if bK != 0 {
		goto ek
	}
	kF = 0
	goto bh
el:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ci
	kp = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kp {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = kp + 1
em:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fw
	kq = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kq {
		cj = ci
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = kq + 1
	cj = ci
	goto bv
bu:
	if ch < 3 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	qR = m.G1
	qS = m.G25
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, qR+124907, b+96)
	a = m.M
	ax = d
	ay = bJ
	goto h
ef:
	km = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if km == 2 {
		goto el
	}
	ch = km
	goto bu
en:
	fv = 0
	if ch < fv {
		ax = d
		ay = fv
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ch
	kn = m.G1
	if ch == 1 {
		goto eo
	}
	ko = 30796
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kn + ko
	qV = m.G25
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = m.Env.PyErr_Format(m, qW, kn+60307, b+112)
	a = m.M
	ax = d
	ay = fv
	goto h
eo:
	ko = 125401
	goto ep
ek:
	kv = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kv
	if kv == 0 {
		kF = 1
		goto bh
	}
	kw = 0
	qZ = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	q0 = Fn1531(m, qZ)
	a = m.M
	if !(kw <= q0) {
		ax = kw
		ay = v
		goto h
	}
	kx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kx {
		a1 = bK
		goto s
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ky
	if ky != 0 {
		a1 = bK
		goto s
	}
	kz = v
	kA = bK
	goto bw
t:
	q2 = Fn1550(m, u, a1)
	a = m.M
	if q2 != -1 {
		T = du
		as = ds
		U = a1
		goto bT
	}
	goto d1
ej:
	kC = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < kC {
		goto t
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = kD
	if kD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	goto t
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kF
	kI = m.G1
	if bK != 0 {
		goto eq
	}
	kJ = 30796
er:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kI + kJ
	q4 = m.G25
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_Format(m, q5, kI+60307, b+128)
	a = m.M
	ax = fz
	ay = 0
	goto h
eq:
	kJ = 125401
	goto er
bN:
	ra = m.Env.PyObject_GetAttr(m, a4, lg)
	a = m.M
	V = ra
	goto bO
bP:
	fC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ll = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < ll {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = ll + 1
es:
	lm = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lm {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = lm + 1
et:
	ln = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ln {
		goto by
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lo
	if lo != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
by:
	a5 = fD
	lp = b + 144
	bL = fC
	lq = 1
	goto bQ
eu:
	dy = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dy == 0 {
		D = li
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = lz
	rf = m.G5
	lC = *(*int32)(unsafe.Add(a, uint32(rf)))
	if 1073741823 < lC {
		goto ev
	}
	rg = m.G5
	*(*int32)(unsafe.Add(a, uint32(rg))) = lC + 1
ev:
	rh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy)+20)) = rh
	aH = dy
	aI = b
	goto e
bR:
	lr = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lr {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = lr + 1
ew:
	re = m.Env.PyObject_Vectorcall(m, bL, lp, lq, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = re
	if a5 == 0 {
		goto W
	}
	ls = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ls {
		goto W
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lt
	if lt != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
W:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lu = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < lu {
		goto bz
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = lv
	if lv != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bz:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lx {
		goto bA
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ly
	if ly != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bA:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if lz != 0 {
		goto eu
	}
	lA = 0
	lB = lw
	goto bS
}
func Fn3099(m *base.Module, l0 int32) int32 {
	a := m.M
	var jj, c, jk, da, jl, jm, jn, db, dc, bU, co, dd, de, df, dg, dh int32
	var di, cp, jo, jp, jq, jr, cq, dj, cr, dk, js, dl, cs, jt, dm, ju int32
	var dn, do, dp, dq, dr, ds, dt, ct, z, bh, du, dv, cu, jv, jw, aT int32
	var bV, am, jx, jy, dw, dx, jz, dy, dz, cv, bi, jA, jB, cw, bW, cx int32
	var cy, bX, bY, cz, cA, bZ, cB, jC, jD, dA, dB, b0, jE, b1, dC, dD int32
	var jF, dE, dF, cC, b2, dG, jG, dH, dI, cD, cE, dJ, dK, dL, dM, dN int32
	var cF, jH, jI, jJ, dO, jK, dP, bj, dQ, dR, dS, dT, jL, jM, cG, jN int32
	var jO, jP, dU, dV, dW, dX, dY, dZ, d0, jQ, jR, cH, jS, d1, jT, jU int32
	var jV, jW, jX, cI, jY, jZ, j0, j1, cJ, j2, j3, d2, j4, j5, j6, j7 int32
	var j8, j9, ka, kb, d3, kc, cK, V, kd, an, d4, ke, d5, aU, d6, kf int32
	var kg, kh, d7, d8, d9, ea, cL, ki, kj, cM, kk, I, eb, ec, b3, ed int32
	var aV, ee, kl, km, kn, ef, eg, aW, eh, ko, kp, kq, ei, ej, ek, el int32
	var b4, kr, ks, kt, cN, ku, A, cO, em, en, aX, eo, aY, ep, kv, kw int32
	var kx, eq, er, aZ, es, ky, kz, kA, et, eu, a0, ev, kB, kC, kD, ew int32
	var ex, ey, ez, b5, kE, kF, w, b6, eA, eB, eC, W, eD, a1, eE, kG int32
	var kH, kI, eF, eG, a2, eH, kJ, kK, kL, eI, eJ, a3, eK, kM, kN, kO int32
	var eL, eM, a4, eN, kP, kQ, kR, eO, eP, eQ, eR, cP, kS, kT, eS, kU int32
	var ao, eT, kV, eU, a5, eV, kW, kX, kY, eW, eX, eY, eZ, e0, kZ, k0 int32
	var bk, k1, k2, a6, e1, e2, b7, e3, k3, k4, k5, e4, e5, k6, k7, ap int32
	var e6, k8, k9, a7, a8, e7, e8, e9, fa, t, fb, fc, fd, g, fe, ff int32
	var fg, aq, h, fh, fi, fj, fk, bl, cQ, fl, la, lb, b, b8, fm, lc int32
	var ld, fn, fo, N, fp, fq, le, lf, lg, lh, li, lj, fr, lk, ll, fs int32
	var ft, fu, fv, a9, lm, ln, ba, u, fw, fx, fy, j, fz, fA, fB, v int32
	var fC, b9, lo, lp, lq, lr, f, ls, lt, fD, fE, lu, lv, bm, ar, fF int32
	var fG, lw, lx, ly, fH, lz, lA, fI, fJ, fK, fL, lB, lC, bn, as, fM int32
	var fN, lD, lE, lF, fO, lG, lH, fP, fQ, fR, fS, lI, lJ, bo, at, fT int32
	var fU, lK, lL, lM, fV, lN, lO, fW, fX, fY, fZ, lP, lQ, bp, au, f0 int32
	var f1, lR, lS, lT, f2, lU, lV, f3, f4, f5, lW, lX, X, lY, lZ, l1 int32
	var l2, f6, l3, l4, f7, f8, f9, ga, gb, gc, gd, ge, gf, l5, l6, gg int32
	var gh, gi, l7, l8, gj, cR, J, gk, l9, ma, mb, mc, K, gl, gm, md int32
	var me, mf, gn, gp, mg, mh, mi, cS, bq, mj, mk, ml, mm, L, mn, gq int32
	var gr, gs, gt, gu, gv, mo, mp, mq, gw, mr, ms, gx, gy, gz, gA, Y int32
	var gB, gC, mt, mu, mv, cT, br, mw, mx, my, mz, O, mA, bs, mB, mC int32
	var mD, gD, mE, mF, gE, gF, gG, gH, Z, gI, gJ, mG, mH, mI, bt, mJ int32
	var mK, mL, mM, P, mN, bu, mO, mP, mQ, gK, mR, mS, gL, gM, gN, gO int32
	var aa, gP, gQ, mT, mU, mV, cU, bv, mW, mX, mY, mZ, Q, m0, bw, m1 int32
	var m2, m3, gR, m4, m5, gS, gT, gU, gV, ab, gW, gX, m6, m7, m8, cV int32
	var bx, m9, na, nb, nc, av, nd, by, gY, ne, nf, aw, gZ, g0, ng, nh int32
	var ni, g1, nj, nk, g2, g3, g4, g5, nl, nm, g6, nn, no, g7, ac, np int32
	var g8, nq, g9, nr, ns, ad, ha, hb, R, hc, hd, he, nt, nu, nv, hf int32
	var hg, nw, nx, ny, cW, bz, nz, nA, nB, nC, ax, nD, bA, ay, hh, hi int32
	var hj, hk, nE, nF, nG, hl, nH, nI, hm, hn, ho, hp, ae, hq, hr, nJ int32
	var nK, nL, cX, bB, nM, nN, nO, nP, az, nQ, bC, hs, nR, nS, aA, ht int32
	var hu, nT, nU, nV, hv, nW, nX, hw, hx, hy, hz, nY, nZ, hA, n0, n1 int32
	var hB, af, n2, hC, n3, hD, n4, n5, ag, hE, hF, hG, S, hH, hI, n6 int32
	var n7, n8, hJ, hK, n9, oa, ob, cY, bD, oc, od, oe, of, aB, og, bE int32
	var aC, hL, hM, hN, hO, oh, oi, oj, hP, ok, ol, hQ, hR, hS, hT, ah int32
	var hU, hV, om, on, oo, cZ, bF, op, oq, or, os, aD, ot, bG, hW, ou int32
	var ov, aE, hX, hY, ow, ox, oy, hZ, oz, oA, h0, h1, h2, h3, ai, h4 int32
	var h5, oB, oC, oD, c0, bH, oE, oF, oG, oH, T, oI, bI, oJ, oK, oL int32
	var h6, oM, oN, h7, h8, h9, ia, aj, ib, ic, oO, oP, oQ, c1, bJ, oR int32
	var oS, oT, oU, U, oV, bK, oW, oX, oY, id, oZ, o0, ie, ig, ih, ii int32
	var o1, o2, aF, o3, ij, ik, o4, o5, o6, il, im, in, io, ip, iq, ir int32
	var is, bb, it, iu, o7, o8, o9, iv, iw, ix, iy, iz, iA, c2, iB, iC int32
	var c3, iD, c4, iE, iF, iG, B, C, D, iH, iI, c5, iJ, x, y, aG int32
	var aH, aI, E, F, G, H, iK, ca, cb, cc, iL, bL, bM, bN, bO, bP int32
	var iM, iN, cd, ak, al, bc, bd, be, bf, bQ, bR, bS, bT, iO, iP, iQ int32
	var iR, iS, ce, aJ, aK, aL, bg, k, l, n, i, o, p, q, r, s int32
	var iT, iU, cf, cg, ch, ci, cj, ck, cl, cm, iV, iW, aM, aN, aO, aP int32
	var aQ, aR, aS, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9 int32
	var pa, pb, pc, c6, c7, ja, jb, jc, jd, d, e, pd, je, pe, pf, c8 int32
	var jf, cn, pg, jg, jh, ph, pi, pj, pk, pl, pm, ji, c9 int32
	var pn, po int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = js, lY, mn, mA, mN, m0, nd, nD, nQ, og, ot, oI, oV, o3
	jj = m.G0
	c = jj - 256
	m.G0 = c
	jk = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[54])))
	if da == 0 {
		goto bm
	}
	if da != l0 {
		goto bn
	}
	c9 = 0
I:
	m.G0 = c + 256
	return c9
bm:
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < db {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = db + 1
bo:
	dc = m.G1
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[54]))) = l0
	bU = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[55]))) = bU
	co = 0
	if bU != 0 {
		goto bp
	}
	d = co
	e = 1
a:
	pd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[54])))
	if je == 0 {
		goto bq
	}
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[55])))
	if d^1|base.B2i32(pf == 0) != 0 {
		cn = je
		goto br
	}
	c8 = m.G1
	Fn3117(m, c8+28207, e, c8+1959)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[54])))
	if jf == 0 {
		goto g
	}
	cn = jf
br:
	pg = m.G1
	*(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[54]))) = 0
	jg = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jg {
		goto g
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jh
	if jh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
g:
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[54])))
	if pm != 0 {
		goto bs
	}
	ji = -1
bt:
	c9 = ji
	goto I
bn:
	jl = m.G1
	jm = m.G6
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	m.Env.PyErr_SetString(m, jn, jl+121898)
	a = m.M
	c9 = -1
	goto I
bp:
	dd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dd {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dd + 1
bu:
	de = m.G1
	df = m.Env.PyImport_AddModuleRef(m, de+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[56]))) = df
	if df == 0 {
		d = co
		e = 1
		goto a
	}
	dg = m.G1
	dh = m.Env.PyImport_AddModuleRef(m, dg+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[57]))) = dh
	if dh == 0 {
		d = co
		e = 1
		goto a
	}
	di = 0
	cp = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[54])))
	jp = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[56])))
	jq = m.Env.PyObject_SetAttrString(m, jo, cp+106005, jp)
	a = m.M
	if !(di <= jq) {
		d = di
		e = 1
		goto a
	}
	jr = m.G7
	cq = *(*int32)(unsafe.Add(a, uint32(jr)))
	if cq&-65536 == 51314688 {
		goto bv
	}
	dj = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(cq) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(cq)>>(uint(dj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cr = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cr + 28212
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cr + 61814
	dk = c + 48
	js = m.Env.PyOS_snprintf(m, dk, int32(200), cr+92658, c+dj)
	a = m.M
	dl = 1
	cs = 0
	jt = m.Env.PyErr_WarnEx(m, cs, dk, dl)
	a = m.M
	if jt < cs {
		d = cs
		e = dl
		goto a
	}
bv:
	dm = 0
	ju = m.G1
	dn = m.Env.PyTuple_New(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[58]))) = dn
	if dn == 0 {
		d = dm
		e = 1
		goto a
	}
	do = 0
	dp = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, dp+125401, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[59]))) = dq
	if dq == 0 {
		d = do
		e = 1
		goto a
	}
	dr = 0
	ds = m.G1
	dt = m.Env.PyUnicode_FromStringAndSize(m, ds+125401, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[60]))) = dt
	if dt == 0 {
		d = dr
		e = 1
		goto a
	}
	ct = 0
	z = m.Env.PyBytes_FromStringAndSize(m, ct, int32(2201))
	a = m.M
	if z == ct {
		d = ct
		e = 1
		goto a
	}
	bh = z + 16
	du = 0
	dv = du
	cu = du
bw:
	jv = m.G1
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(jv+301232+cu))))
	aT = dv
	bV = jw | 65280
	am = cu + 1
bx:
	if bV&1 == 0 {
		goto by
	}
	jx = m.G1
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(jx+301232+am))))
	*(*uint8)(unsafe.Add(a, uint32(bh+aT))) = uint8(jy)
	dw = 1
	bX = aT + dw
	bY = am + dw
bz:
	if 2201 <= uint32(bX) {
		goto bA
	}
	if bV&512 == 0 {
		dv = bX
		cu = bY
		goto bw
	}
	aT = bX
	bV = int32(uint32(bV) >> 1)
	am = bY
	goto bx
bA:
	if bY != 1316 {
		goto bB
	}
	cz = 0
	cA = cz
	bZ = cz
	cB = cz
bC:
	jC = m.G1
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(jC+300736+bZ))))
	dA = jD & 511
	dB = 0
	b0 = m.Env.PyUnicode_DecodeUTF8(m, bh+cA, dA, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b0
	if b0 == dB {
		b1 = b0
		goto J
	}
	if uint32(cB) < 25 {
		b1 = b0
		goto J
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b1 = jE
J:
	if b1 != 0 {
		goto bD
	}
	dC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dC {
		goto p
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dD
	if dD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	d = 0
	e = 1
	goto a
by:
	dx = am + 2
	jz = m.G1
	dy = jz + 301232 + am
	dz = int32(*(*int8)(unsafe.Add(a, uint32(dy))))
	cv = dz & 255
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(dy+1))))
	if dz <= -1 {
		goto bE
	}
	cw = dx
	bW = bi
	cx = cv
K:
	cy = bW + 3
	if cy == 0 {
		goto bF
	}
	base.MemoryCopy(m, bh+aT, bh+(aT-(cx+bW))+-3, cy)
bF:
	bX = cy + aT
	bY = cw
	goto bz
bE:
	if !(base.I32_extend8_s(bi) < 0) {
		cw = dx
		bW = bi & 31
		cx = bi<<2&384 + cv
		goto K
	}
	jA = m.G1
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(jA+301232+am+2))))
	cw = am + 3
	bW = jB
	cx = bi<<7&16256 + cv
	goto K
L:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = jc
	e = jd
	goto a
bB:
	pa = m.G1
	pb = m.G6
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	m.Env.PyErr_SetString(m, pc, pa+90949)
	a = m.M
	c6 = 0
	c7 = 1
	ja = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ja {
		d = c6
		e = c7
		goto a
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jb
	if jb != 0 {
		d = c6
		e = c7
		goto a
	}
	jc = c6
	jd = c7
	goto L
bG:
	cC = dE
	b2 = -44
bH:
	dG = m.G1
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(dG+301184+b2+44))))
	dH = jG & 127
	dI = m.Env.PyBytes_FromStringAndSize(m, bh+cC, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG+940676+b2+640))) = dI
	if dI != 0 {
		goto bI
	}
	cD = 0
	cE = 1
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		d = cD
		e = cE
		goto a
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dK
	if dK == 0 {
		jc = cD
		jd = cE
		goto L
	}
	d = cD
	e = cE
	goto a
bD:
	jF = m.G1
	*(*int32)(unsafe.Add(a, uint32(jF+940676+bZ+148))) = b1
	dE = cA + dA
	dF = cB + 1
	if dF != 112 {
		cA = dE
		bZ = bZ + 4
		cB = dF
		goto bC
	}
	goto bG
bJ:
	dM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dM {
		goto M
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	if dN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	cF = 148
bK:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH+940676+cF)))
	jJ = m.Env.PyObject_Hash(m, jI)
	a = m.M
	if jJ == -1 {
		goto p
	}
	dO = cF + 4
	if dO != 640 {
		cF = dO
		goto bK
	}
	jK = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = jK
	dP = 1
	bj = m.Env.PyTuple_Pack(m, dP, c)
	a = m.M
	if bj == 0 {
		goto bL
	}
	dQ = m.G1
	dR = Fn3100(m, 0, dQ+709216, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[61]))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dS {
		cG = dR
		goto bM
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dT
	if dT != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bN:
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[61])))
	cG = jM
bM:
	if cG != 0 {
		dU = cG
		goto N
	}
bL:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN == 0 {
		goto bO
	}
	d = 1
	e = dP
	goto a
bI:
	dL = b2 + 4
	if dL != 0 {
		cC = cC + dH
		b2 = dL
		goto bH
	}
	goto bJ
N:
	dV = m.G1
	dW = 0
	dX = Fn3100(m, dU, dV+709304, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[62]))) = dX
	if dX == dW {
		goto bP
	}
	dY = m.G1
	dZ = 0
	d0 = Fn3100(m, dZ, dY+709324, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[63]))) = d0
	if d0 != 0 {
		goto bQ
	}
bP:
	jQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jQ != 0 {
		goto c
	}
bQ:
	jR = m.Env.PyErr_Occurred(m)
	a = m.M
	if jR != 0 {
		goto c
	}
	cH = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[61])))
	d1 = Fn3100(m, jS, cH+709904, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[64]))) = d1
	if d1 != 0 {
		goto bR
	}
	jT = m.Env.PyErr_Occurred(m)
	a = m.M
	if jT != 0 {
		goto c
	}
bR:
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU != 0 {
		goto c
	}
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV != 0 {
		goto c
	}
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[65])))
	if jX == 0 {
		goto bS
	}
	cI = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[54])))
	jZ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[66])))
	j0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[67])))
	j1 = m.Env.PyObject_SetAttr(m, jY, jZ, j0)
	a = m.M
	if j1 < 0 {
		goto c
	}
bS:
	cJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cJ == 0 {
		goto c
	}
	j2 = m.G1
	j3 = m.Env.PyDict_GetItemString(m, cJ, j2+28212)
	a = m.M
	if j3 != 0 {
		goto bT
	}
	d2 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[54])))
	j5 = m.Env.PyDict_SetItemString(m, cJ, d2+28212, j4)
	a = m.M
	if j5 < 0 {
		goto c
	}
bT:
	j6 = Fn3101(m)
	a = m.M
	if j6 < 0 {
		goto c
	}
	j7 = Fn3102(m)
	a = m.M
	if j7 < 0 {
		goto c
	}
	j8 = Fn3103(m)
	a = m.M
	if j8 < 0 {
		goto c
	}
	j9 = Fn3104(m)
	a = m.M
	if j9 < 0 {
		goto c
	}
	ka = Fn3105(m)
	a = m.M
	if ka < 0 {
		goto c
	}
	kb = Fn3106(m)
	a = m.M
	if kb < 0 {
		goto c
	}
	d3 = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kc
	cK = 0
	V = 1
	kd = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[69])))
	an = Fn3107(m, kd, c+48, V, cK, cK)
	a = m.M
	if an != 0 {
		goto bU
	}
	d = V
	e = 3
	goto a
bO:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[61])))
	dU = jP
	goto N
c:
	i9 = 1
	d = i9
	e = i9
	goto a
bU:
	d4 = 3
	ke = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[68])))
	aU = Fn3108(m, an, d5)
	a = m.M
	if aU == 0 {
		aJ = d4
		aK = an
		aL = cK
		goto i
	}
	d6 = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[55])))
	kh = m.Env.PyDict_SetItem(m, kg, d5, aU)
	a = m.M
	if kh < d6 {
		bQ = d4
		bR = aU
		bS = an
		bT = d6
		goto l
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d7 {
		goto O
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d8
	if d8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
O:
	d9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d9 {
		goto P
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ea
	if ea != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	cL = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kj
	cM = 0
	kk = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[72])))
	I = Fn3107(m, kk, c+48, 2, cM, cM)
	a = m.M
	if I != 0 {
		goto bV
	}
	d = V
	e = 4
	goto a
n:
	if aR == 0 {
		goto q
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iX {
		goto q
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iY
	if iY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
q:
	if aN == 0 {
		goto r
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iZ {
		goto r
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = i0
	if i0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
r:
	if aO == 0 {
		goto s
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < i1 {
		goto s
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = i2
	if i2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
s:
	if aS == 0 {
		goto t
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < i3 {
		goto t
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = i4
	if i4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	if aQ == 0 {
		goto u
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < i5 {
		goto u
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i6
	if i6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
u:
	if aP == 0 {
		d = V
		e = aM
		goto a
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < i7 {
		d = V
		e = aM
		goto a
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = i8
	if i8 != 0 {
		d = V
		e = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	d = V
	e = aM
	goto a
Q:
	iV = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iV {
		aM = cf
		aN = ch
		aO = ci
		aP = cj
		aQ = ck
		aR = cl
		aS = cm
		goto n
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iW
	if iW != 0 {
		aM = cf
		aN = ch
		aO = ci
		aP = cj
		aQ = ck
		aR = cl
		aS = cm
		goto n
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	aM = cf
	aN = ch
	aO = ci
	aP = cj
	aQ = ck
	aR = cl
	aS = cm
	goto n
b:
	iT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iT {
		goto R
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iU
	if iU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	if l == 0 {
		aM = k
		aN = n
		aO = o
		aP = p
		aQ = q
		aR = r
		aS = s
		goto n
	}
	cf = k
	cg = l
	ch = n
	ci = o
	cj = p
	ck = q
	cl = r
	cm = s
	goto Q
i:
	bg = 0
	k = aJ
	l = bg
	n = bg
	i = aK
	o = bg
	p = aL
	q = bg
	r = bg
	s = bg
	goto b
S:
	ce = 0
	k = iO
	l = iP
	n = ce
	i = iQ
	o = ce
	p = iR
	q = iS
	r = ce
	s = ce
	goto b
l:
	iO = bQ
	iP = bR
	iQ = bS
	iR = 0
	iS = bT
	goto S
bV:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[71])))
	b3 = 4
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[70])))
	aV = Fn3108(m, I, ed)
	a = m.M
	if aV == 0 {
		aJ = b3
		aK = I
		aL = cM
		goto i
	}
	ee = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[55])))
	kn = m.Env.PyDict_SetItem(m, km, ed, aV)
	a = m.M
	if kn < ee {
		bc = b3
		bd = aV
		be = I
		bf = ee
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ef {
		goto T
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eg
	if eg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	aW = Fn3108(m, I, ec)
	a = m.M
	if aW == 0 {
		ak = b3
		al = I
		goto h
	}
	eh = 0
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[55])))
	kq = m.Env.PyDict_SetItem(m, kp, ec, aW)
	a = m.M
	if kq < eh {
		bQ = b3
		bR = aW
		bS = I
		bT = eh
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ei {
		goto U
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ej
	if ej != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
U:
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ek {
		goto V
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = el
	if el != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	b4 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = kt
	cN = 0
	ku = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[76])))
	A = Fn3107(m, ku, c+48, 3, cN, cN)
	a = m.M
	if A != 0 {
		goto bW
	}
	d = V
	e = 5
	goto a
j:
	iO = bc
	iP = bd
	iQ = be
	iR = bf
	iS = 0
	goto S
h:
	aJ = ak
	aK = al
	aL = 0
	goto i
bW:
	cO = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[75])))
	en = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[74])))
	aX = 5
	eo = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[73])))
	aY = Fn3108(m, A, eo)
	a = m.M
	if aY == 0 {
		aJ = aX
		aK = A
		aL = cN
		goto i
	}
	ep = 0
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[55])))
	kx = m.Env.PyDict_SetItem(m, kw, eo, aY)
	a = m.M
	if kx < ep {
		bc = aX
		bd = aY
		be = A
		bf = ep
		goto j
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eq {
		goto W
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = er
	if er != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
W:
	aZ = Fn3108(m, A, en)
	a = m.M
	if aZ == 0 {
		ak = aX
		al = A
		goto h
	}
	es = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[55])))
	kA = m.Env.PyDict_SetItem(m, kz, en, aZ)
	a = m.M
	if kA < es {
		bc = aX
		bd = aZ
		be = A
		bf = es
		goto j
	}
	et = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < et {
		goto X
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eu
	if eu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
X:
	a0 = Fn3108(m, A, em)
	a = m.M
	if a0 == 0 {
		ak = aX
		al = A
		goto h
	}
	ev = 0
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[55])))
	kD = m.Env.PyDict_SetItem(m, kC, em, a0)
	a = m.M
	if kD < ev {
		bQ = aX
		bR = a0
		bS = A
		bT = ev
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ew {
		goto Y
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ex
	if ex != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Y:
	ey = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ey {
		goto Z
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ez
	if ez != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	b5 = m.G1
	pn = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = po
	kE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[79])))
	kF = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[80])))
	w = Fn3107(m, kE, c+48, 4, kF, 1)
	a = m.M
	if w == 0 {
		d = 1
		e = 7
		goto a
	}
	b6 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[81])))
	eB = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[78])))
	eC = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[82])))
	W = 7
	eD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[77])))
	a1 = Fn3108(m, w, eD)
	a = m.M
	if a1 == 0 {
		ak = W
		al = w
		goto h
	}
	eE = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[55])))
	kI = m.Env.PyDict_SetItem(m, kH, eD, a1)
	a = m.M
	if kI < eE {
		bc = W
		bd = a1
		be = w
		bf = eE
		goto j
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eF {
		goto aa
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eG
	if eG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aa:
	a2 = Fn3108(m, w, eC)
	a = m.M
	if a2 == 0 {
		ak = W
		al = w
		goto h
	}
	eH = 0
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[55])))
	kL = m.Env.PyDict_SetItem(m, kK, eC, a2)
	a = m.M
	if kL < eH {
		bc = W
		bd = a2
		be = w
		bf = eH
		goto j
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eI {
		goto ab
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eJ
	if eJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ab:
	a3 = Fn3108(m, w, eB)
	a = m.M
	if a3 == 0 {
		ak = W
		al = w
		goto h
	}
	eK = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[55])))
	kO = m.Env.PyDict_SetItem(m, kN, eB, a3)
	a = m.M
	if kO < eK {
		bc = W
		bd = a3
		be = w
		bf = eK
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eL {
		goto ac
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eM
	if eM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ac:
	a4 = Fn3108(m, w, eA)
	a = m.M
	if a4 == 0 {
		ak = W
		al = w
		goto h
	}
	eN = 0
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[55])))
	kR = m.Env.PyDict_SetItem(m, kQ, eA, a4)
	a = m.M
	if kR < eN {
		bQ = W
		bR = a4
		bS = w
		bT = eN
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eO {
		goto ad
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eP
	if eP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ad:
	eQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eQ {
		goto ae
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eR
	if eR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	cP = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[84])))
	eS = 1
	kU = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[85])))
	ao = Fn3107(m, kT, c+48, eS, kU, eS)
	a = m.M
	if ao == 0 {
		d = 1
		e = 13
		goto a
	}
	eT = 13
	kV = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[83])))
	a5 = Fn3108(m, ao, eU)
	a = m.M
	if a5 == 0 {
		ak = eT
		al = ao
		goto h
	}
	eV = 0
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[55])))
	kY = m.Env.PyDict_SetItem(m, kX, eU, a5)
	a = m.M
	if kY < eV {
		bQ = eT
		bR = a5
		bS = ao
		bT = eV
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eW {
		goto af
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eX
	if eX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
af:
	eY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eY {
		goto ag
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eZ
	if eZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	e0 = 15
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[75])))
	bk = Fn3109(m, k0)
	a = m.M
	if bk == 0 {
		d = 1
		e = e0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k2
	a6 = Fn3110(m, bk, c+52, -2147483647)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e1 {
		goto ah
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e2
	if e2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ah:
	if a6 == 0 {
		d = 1
		e = e0
		goto a
	}
	b7 = 0
	e3 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[55])))
	k4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[86])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, a6)
	a = m.M
	if !(b7 <= k5) {
		aJ = 15
		aK = a6
		aL = b7
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e4 {
		goto ai
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e5
	if e5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ai:
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[74])))
	ap = Fn3109(m, k7)
	a = m.M
	if ap == 0 {
		d = 1
		e = 18
		goto a
	}
	e6 = 18
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[86])))
	a7 = Fn3109(m, k9)
	a = m.M
	if a7 == 0 {
		aJ = e6
		aK = ap
		aL = b7
		goto i
	}
	a8 = Fn3111(m, ap, a7)
	a = m.M
	if a8 == 0 {
		fh = e6
		fi = ap
		fj = b7
		fk = a7
		goto aj
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e7 {
		goto ak
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e8
	if e8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ak:
	e9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e9 {
		goto al
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fa
	if fa != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a8
	t = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if t != 0 {
		goto bX
	}
	iM = a8
	iN = 0
bY:
	cd = 0
	cf = 18
	cg = iM
	ch = 0
	ci = cd
	cj = cd
	ck = cd
	cl = iN
	cm = cd
	goto Q
bZ:
	cQ = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[87])))
	la = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[88])))
	lb = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[89])))
	b = Fn3114(m, h, g, fl, fl, la, lb)
	a = m.M
	if b != 0 {
		goto b0
	}
	b8 = 0
	k = aq
	l = h
	n = b8
	i = g
	o = b8
	p = fg
	q = b8
	r = t
	s = b8
	goto b
aj:
	bl = 0
	k = fh
	l = bl
	n = bl
	i = fi
	o = bl
	p = fj
	q = bl
	r = fk
	s = bl
	goto b
bX:
	fb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fb {
		goto am
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fc
	if fc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
am:
	fd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fd {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fd + 1
b1:
	g = Fn3112(m, t)
	a = m.M
	if g == 0 {
		iM = t
		iN = t
		goto bY
	}
	fe = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fe {
		goto an
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ff
	if ff != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	fg = 0
	aq = 18
	h = Fn3113(m, g)
	a = m.M
	if h != 0 {
		goto bZ
	}
	fh = aq
	fi = g
	fj = fg
	fk = t
	goto aj
b0:
	if g == t {
		goto b2
	}
	fm = 0
	lc = m.G1
	ld = m.Env.PyDict_SetItemString(m, b, lc+106098, t)
	a = m.M
	if ld < fm {
		ca = aq
		cb = fm
		cc = t
		goto o
	}
b2:
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fn {
		goto ao
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fo
	if fo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		goto ap
	}
	fp = 0
	fq = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[90])))
	lf = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[86])))
	lg = m.Env.PyDict_SetItem(m, N, le, lf)
	a = m.M
	if lg < fp {
		ca = aq
		cb = fp
		cc = N
		goto o
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	li = m.G9
	lj = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[91])))
	if lh != li {
		goto b3
	}
	lk = m.Env.PyDict_SetItem(m, b, fr, N)
	a = m.M
	fs = lk
b4:
	ft = 0
	if fs < ft {
		ca = aq
		cb = ft
		cc = N
		goto o
	}
	fu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fu {
		goto aq
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fv
	if fv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	a9 = 0
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[70])))
	ba = Fn3109(m, ln)
	a = m.M
	if ba != 0 {
		goto b5
	}
	x = 24
	y = a9
d:
	aG = x
	aH = y
	aI = 0
k:
	E = aG
	F = aH
	G = aI
	H = 0
e:
	iK = 0
	k = E
	l = h
	n = b
	i = g
	o = iK
	p = F
	q = G
	r = iK
	s = H
	goto b
m:
	k = bL
	l = h
	n = b
	i = g
	o = 0
	p = bM
	q = bN
	r = bO
	s = bP
	goto b
o:
	iL = 0
	bL = ca
	bM = cb
	bN = iL
	bO = cc
	bP = iL
	goto m
ap:
	x = aq
	y = 0
	goto d
b3:
	ll = m.Env.PyObject_SetItem(m, b, fr, N)
	a = m.M
	fs = ll
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ba
	u = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if u == 0 {
		ca = 24
		cb = a9
		cc = ba
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fw {
		goto ar
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fx
	if fx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ar:
	fy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fy {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fy + 1
b6:
	j = Fn3112(m, u)
	a = m.M
	if j == 0 {
		fz = 0
		k = 24
		l = h
		n = b
		i = g
		o = u
		p = a9
		q = fz
		r = u
		s = fz
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fA {
		goto as
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fB
	if fB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	v = Fn3113(m, j)
	a = m.M
	if v == 0 {
		fC = 0
		k = 24
		l = h
		n = b
		i = g
		o = u
		p = a9
		q = fC
		r = fC
		s = j
		goto b
	}
	b9 = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[92])))
	lp = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[93])))
	lq = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[88])))
	lr = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[94])))
	f = Fn3114(m, v, j, lo, lp, lq, lr)
	a = m.M
	if f == 0 {
		k = 24
		l = h
		n = b
		i = g
		o = u
		p = a9
		q = 0
		r = v
		s = j
		goto b
	}
	if j == u {
		goto b7
	}
	ls = m.G1
	lt = m.Env.PyDict_SetItemString(m, f, ls+106098, u)
	a = m.M
	if lt < 0 {
		iJ = u
		goto at
	}
b7:
	fD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fD {
		goto au
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fE
	if fE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[71])))
	bm = Fn3109(m, lv)
	a = m.M
	if bm == 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	ar = Fn3110(m, bm, c+52, -2147483648)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fF {
		goto aw
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fG
	if fG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aw:
	if ar == 0 {
		goto av
	}
	lw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lx = m.G9
	ly = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[95])))
	if lw != lx {
		goto b8
	}
	lz = m.Env.PyDict_SetItem(m, f, fH, ar)
	a = m.M
	fI = lz
b9:
	if 0 <= fI {
		goto ca
	}
	k = 42
	l = h
	n = b
	i = g
	o = ar
	p = 0
	q = f
	r = v
	s = j
	goto b
at:
	k = 24
	l = h
	n = b
	i = g
	o = iJ
	p = 0
	q = f
	r = v
	s = j
	goto b
av:
	bL = 42
	bM = a9
	bN = f
	bO = v
	bP = j
	goto m
b8:
	lA = m.Env.PyObject_SetItem(m, f, fH, ar)
	a = m.M
	fI = lA
	goto b9
ca:
	fJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fJ {
		goto ax
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fK
	if fK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	fL = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[71])))
	bn = Fn3109(m, lC)
	a = m.M
	if bn == fL {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	as = Fn3110(m, bn, c+52, -2147483648)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fM {
		goto az
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fN
	if fN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
az:
	if as == 0 {
		goto ay
	}
	lD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lE = m.G9
	lF = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[96])))
	if lD != lE {
		goto cb
	}
	lG = m.Env.PyDict_SetItem(m, f, fO, as)
	a = m.M
	fP = lG
cc:
	if 0 <= fP {
		goto cd
	}
	k = 43
	l = h
	n = b
	i = g
	o = as
	p = 0
	q = f
	r = v
	s = j
	goto b
ay:
	k = 43
	l = h
	n = b
	i = g
	o = fL
	p = 0
	q = f
	r = v
	s = j
	goto b
cb:
	lH = m.Env.PyObject_SetItem(m, f, fO, as)
	a = m.M
	fP = lH
	goto cc
cd:
	fQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fQ {
		goto aA
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fR
	if fR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	fS = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[71])))
	bo = Fn3109(m, lJ)
	a = m.M
	if bo == fS {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	at = Fn3110(m, bo, c+52, -2147483648)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aC:
	if at == 0 {
		goto aB
	}
	lK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lL = m.G9
	lM = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[97])))
	if lK != lL {
		goto ce
	}
	lN = m.Env.PyDict_SetItem(m, f, fV, at)
	a = m.M
	fW = lN
cf:
	if 0 <= fW {
		goto cg
	}
	k = 44
	l = h
	n = b
	i = g
	o = at
	p = 0
	q = f
	r = v
	s = j
	goto b
aB:
	k = 44
	l = h
	n = b
	i = g
	o = fS
	p = 0
	q = f
	r = v
	s = j
	goto b
ce:
	lO = m.Env.PyObject_SetItem(m, f, fV, at)
	a = m.M
	fW = lO
	goto cf
cg:
	fX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fX {
		goto aD
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fY
	if fY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aD:
	fZ = 0
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[71])))
	bp = Fn3109(m, lQ)
	a = m.M
	if bp == fZ {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	au = Fn3110(m, bp, c+52, -2147483648)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f0 {
		goto aF
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f1
	if f1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aF:
	if au == 0 {
		goto aE
	}
	lR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lS = m.G9
	lT = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[98])))
	if lR != lS {
		goto ch
	}
	lU = m.Env.PyDict_SetItem(m, f, f2, au)
	a = m.M
	f3 = lU
ci:
	if 0 <= f3 {
		goto cj
	}
	k = 45
	l = h
	n = b
	i = g
	o = au
	p = 0
	q = f
	r = v
	s = j
	goto b
aE:
	k = 45
	l = h
	n = b
	i = g
	o = fZ
	p = 0
	q = f
	r = v
	s = j
	goto b
ch:
	lV = m.Env.PyObject_SetItem(m, f, f2, au)
	a = m.M
	f3 = lV
	goto ci
cj:
	f4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f4 {
		goto aG
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f5
	if f5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aG:
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[92])))
	X = Fn3115(m, v, lX, j, f)
	a = m.M
	if X == 0 {
		bL = 24
		bM = 0
		bN = f
		bO = v
		bP = j
		goto m
	}
	lY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l1 = m.G9
	l2 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[92])))
	if lZ != l1 {
		goto ck
	}
	l3 = m.Env.PyDict_SetItem(m, b, f6, X)
	a = m.M
	f7 = l3
cl:
	if f7 < 0 {
		iJ = X
		goto at
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f8 {
		goto aH
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f9
	if f9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aH:
	ga = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ga {
		goto aI
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gb
	if gb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aI:
	gc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gc {
		goto aJ
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gd
	if gd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	ge = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ge {
		goto aK
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gf
	if gf != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aK:
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l6 = m.G9
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[99])))
	gi = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[100])))
	if l5 != l6 {
		goto cm
	}
	l7 = m.Env.PyDict_SetItem(m, b, gi, gh)
	a = m.M
	gj = l7
cn:
	cR = 0
	if cR <= gj {
		goto co
	}
	x = 47
	y = cR
	goto d
ck:
	l4 = m.Env.PyObject_SetItem(m, b, f6, X)
	a = m.M
	f7 = l4
	goto cl
cm:
	l8 = m.Env.PyObject_SetItem(m, b, gi, gh)
	a = m.M
	gj = l8
	goto cn
co:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		x = 56
		y = cR
		goto d
	}
	gk = 0
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[101])))
	mb = m.G5
	mc = m.Env.PyDict_SetItem(m, J, ma, mb)
	a = m.M
	if mc < gk {
		goto aL
	}
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		goto aL
	}
	gl = 0
	gm = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[101])))
	me = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[102])))
	mf = m.Env.PyDict_SetItem(m, K, md, me)
	a = m.M
	if mf < gl {
		c5 = gl
		goto v
	}
	gn = 0
	gp = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[103])))
	mh = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[104])))
	mi = m.Env.PyDict_SetItem(m, K, mg, mh)
	a = m.M
	if mi < gn {
		c5 = gn
		goto v
	}
	cS = 0
	bq = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[105])))
	mk = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[88])))
	ml = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[55])))
	mm = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[106])))
	L = Fn3116(m, bq+709040, cS, mj, mk, ml, mm)
	a = m.M
	if L == cS {
		c5 = cS
		goto v
	}
	mn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+68)) = J
	gq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gq {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = gq + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = K
	gr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gr {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = gr + 1
cq:
	gs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gs {
		goto aM
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gt
	if gt != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aM:
	gu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gu {
		goto aN
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gv
	if gv != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aN:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mp = m.G9
	mq = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[107])))
	if mo != mp {
		goto cr
	}
	mr = m.Env.PyDict_SetItem(m, b, gw, L)
	a = m.M
	gx = mr
cs:
	gy = 0
	if gy <= gx {
		goto ct
	}
	E = 56
	F = 0
	G = L
	H = gy
	goto e
aL:
	E = 56
	F = 0
	G = gk
	H = J
	goto e
v:
	bL = 56
	bM = 0
	bN = c5
	bO = K
	bP = J
	goto m
cr:
	ms = m.Env.PyObject_SetItem(m, b, gw, L)
	a = m.M
	gx = ms
	goto cs
ct:
	gz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gz {
		goto aO
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gA
	if gA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		x = 62
		y = 0
		goto d
	}
	gB = 0
	gC = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[103])))
	mu = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[104])))
	mv = m.Env.PyDict_SetItem(m, Y, mt, mu)
	a = m.M
	if mv < gB {
		iI = gB
		goto aP
	}
	cT = 0
	br = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[108])))
	mx = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[88])))
	my = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[55])))
	mz = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[109])))
	O = Fn3116(m, br+709056, cT, mw, mx, my, mz)
	a = m.M
	if O == cT {
		iI = cT
		goto aP
	}
	mA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = Y
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bs {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs + 1
	if bs == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mC = m.G9
	mD = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[110])))
	if mB != mC {
		goto cu
	}
	mE = m.Env.PyDict_SetItem(m, b, gD, O)
	a = m.M
	gE = mE
cv:
	gF = 0
	if gF <= gE {
		goto cw
	}
	B = 62
	C = gF
	D = O
f:
	iH = 0
	bL = B
	bM = iH
	bN = C
	bO = D
	bP = iH
	goto m
aP:
	E = 62
	F = 0
	G = Y
	H = iI
	goto e
cu:
	mF = m.Env.PyObject_SetItem(m, b, gD, O)
	a = m.M
	gE = mF
	goto cv
cw:
	gG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gG {
		goto aQ
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gH
	if gH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		x = 78
		y = 0
		goto d
	}
	gI = 0
	gJ = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[103])))
	mH = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[104])))
	mI = m.Env.PyDict_SetItem(m, Z, mG, mH)
	a = m.M
	if mI < gI {
		goto aR
	}
	bt = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[111])))
	mK = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[88])))
	mL = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[55])))
	mM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[112])))
	P = Fn3116(m, bt+709072, 8, mJ, mK, mL, mM)
	a = m.M
	if P == 0 {
		goto aR
	}
	mN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = Z
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bu {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu + 1
	if bu == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	mO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mP = m.G9
	mQ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[113])))
	if mO != mP {
		goto cx
	}
	mR = m.Env.PyDict_SetItem(m, b, gK, P)
	a = m.M
	gL = mR
cy:
	gM = 0
	if gM <= gL {
		goto cz
	}
	E = 78
	F = 0
	G = P
	H = gM
	goto e
aR:
	B = 78
	C = gI
	D = Z
	goto f
cx:
	mS = m.Env.PyObject_SetItem(m, b, gK, P)
	a = m.M
	gL = mS
	goto cy
cz:
	gN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gN {
		goto aS
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gO
	if gO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aS:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		x = 86
		y = 0
		goto d
	}
	gP = 0
	gQ = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[103])))
	mU = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[104])))
	mV = m.Env.PyDict_SetItem(m, aa, mT, mU)
	a = m.M
	if mV < gP {
		iG = gP
		goto aT
	}
	cU = 0
	bv = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[114])))
	mX = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[88])))
	mY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[55])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[115])))
	Q = Fn3116(m, bv+709088, cU, mW, mX, mY, mZ)
	a = m.M
	if Q == cU {
		iG = cU
		goto aT
	}
	m0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = aa
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bw {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw + 1
	if bw == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m2 = m.G9
	m3 = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[116])))
	if m1 != m2 {
		goto cA
	}
	m4 = m.Env.PyDict_SetItem(m, b, gR, Q)
	a = m.M
	gS = m4
cB:
	gT = 0
	if gT <= gS {
		goto cC
	}
	B = 86
	C = gT
	D = Q
	goto f
aT:
	E = 86
	F = 0
	G = aa
	H = iG
	goto e
cA:
	m5 = m.Env.PyObject_SetItem(m, b, gR, Q)
	a = m.M
	gS = m5
	goto cB
cC:
	gU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gU {
		goto aU
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gV
	if gV != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		x = 95
		y = 0
		goto d
	}
	gW = 0
	gX = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[103])))
	m7 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[117])))
	m8 = m.Env.PyDict_SetItem(m, ab, m6, m7)
	a = m.M
	if m8 < gW {
		iF = gW
		goto aV
	}
	cV = 0
	bx = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[118])))
	na = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[88])))
	nb = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[55])))
	nc = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[119])))
	av = Fn3116(m, bx+709104, cV, m9, na, nb, nc)
	a = m.M
	if av == cV {
		iF = cV
		goto aV
	}
	nd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = ab
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < by {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = by + 1
	if by == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gY
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	aw = Fn3110(m, nf, c+52, -2147483647)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gZ {
		goto aW
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = g0
	if g0 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aW:
	if aw != 0 {
		goto cD
	}
	aG = 95
	aH = 0
	aI = gY
	goto k
aV:
	E = 95
	F = 0
	G = iF
	H = ab
	goto e
cD:
	ng = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nh = m.G9
	ni = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[121])))
	if ng != nh {
		goto cE
	}
	nj = m.Env.PyDict_SetItem(m, b, g1, aw)
	a = m.M
	g2 = nj
cF:
	g3 = 0
	if g3 <= g2 {
		goto cG
	}
	B = 95
	C = g3
	D = aw
	goto f
cE:
	nk = m.Env.PyObject_SetItem(m, b, g1, aw)
	a = m.M
	g2 = nk
	goto cF
cG:
	g4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g4 {
		goto aX
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g5
	if g5 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aX:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[121])))
	g6 = m.Env.PyObject_GetItem(m, b, nm)
	a = m.M
	if g6 != 0 {
		ac = g6
		goto cH
	}
	nn = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[121])))
	g7 = Fn3109(m, no)
	a = m.M
	if g7 == 0 {
		goto aY
	}
	ac = g7
cH:
	np = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[122])))
	nq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if g9 == 0 {
		goto cI
	}
	nr = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, ac, g8)
	a = m.M
	ad = nr
cJ:
	if ad != 0 {
		goto cK
	}
	aG = 116
	aH = 0
	aI = ac
	goto k
aY:
	x = 116
	y = 0
	goto d
cI:
	ns = m.Env.PyObject_GetAttr(m, ac, g8)
	a = m.M
	ad = ns
	goto cJ
cK:
	ha = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ha {
		goto aZ
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hb
	if hb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aZ:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		hc = 0
		E = 116
		F = hc
		G = hc
		H = ad
		goto e
	}
	hd = 0
	he = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[121])))
	nu = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[123])))
	nv = m.Env.PyDict_SetItem(m, R, nt, nu)
	a = m.M
	if nv < hd {
		c4 = hd
		goto A
	}
	hf = 0
	hg = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[103])))
	nx = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[104])))
	ny = m.Env.PyDict_SetItem(m, R, nw, nx)
	a = m.M
	if ny < hf {
		c4 = hf
		goto A
	}
	cW = 0
	bz = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[118])))
	nA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[88])))
	nB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[55])))
	nC = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[124])))
	ax = Fn3116(m, bz+709120, cW, nz, nA, nB, nC)
	a = m.M
	if ax == cW {
		c4 = cW
		goto A
	}
	nD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = R
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bA + 1
	if bA == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ax
	ay = Fn3110(m, ad, c+52, -2147483647)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hh {
		goto a0
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hi
	if hi != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a0:
	hj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hj {
		goto a1
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hk
	if hk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a1:
	if ay == 0 {
		goto aY
	}
	nE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nF = m.G9
	nG = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[121])))
	if nE != nF {
		goto cL
	}
	nH = m.Env.PyDict_SetItem(m, b, hl, ay)
	a = m.M
	hm = nH
cM:
	hn = 0
	if hn <= hm {
		goto cN
	}
	B = 116
	C = hn
	D = ay
	goto f
A:
	iE = 0
	k = 116
	l = h
	n = b
	i = g
	o = c4
	p = iE
	q = R
	r = iE
	s = ad
	goto b
cL:
	nI = m.Env.PyObject_SetItem(m, b, hl, ay)
	a = m.M
	hm = nI
	goto cM
cN:
	ho = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ho {
		goto a2
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hp
	if hp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a2:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		x = 127
		y = 0
		goto d
	}
	hq = 0
	hr = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[103])))
	nK = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[86])))
	nL = m.Env.PyDict_SetItem(m, ae, nJ, nK)
	a = m.M
	if nL < hq {
		iD = hq
		goto a3
	}
	cX = 0
	bB = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[125])))
	nN = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[88])))
	nO = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[55])))
	nP = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[126])))
	az = Fn3116(m, bB+709136, cX, nM, nN, nO, nP)
	a = m.M
	if az == cX {
		iD = cX
		goto a3
	}
	nQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ae
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC + 1
	if bC == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hs
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = az
	aA = Fn3110(m, nS, c+52, -2147483647)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ht {
		goto a4
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hu
	if hu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a4:
	if aA != 0 {
		goto cO
	}
	aG = 127
	aH = 0
	aI = hs
	goto k
a3:
	aG = 127
	aH = ae
	aI = iD
	goto k
cO:
	nT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nU = m.G9
	nV = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[127])))
	if nT != nU {
		goto cP
	}
	nW = m.Env.PyDict_SetItem(m, b, hv, aA)
	a = m.M
	hw = nW
cQ:
	hx = 0
	if hx <= hw {
		goto cR
	}
	B = 127
	C = hx
	D = aA
	goto f
cP:
	nX = m.Env.PyObject_SetItem(m, b, hv, aA)
	a = m.M
	hw = nX
	goto cQ
cR:
	hy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hy {
		goto a5
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hz
	if hz != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a5:
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[127])))
	hA = m.Env.PyObject_GetItem(m, b, nZ)
	a = m.M
	if hA != 0 {
		af = hA
		goto cS
	}
	n0 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[127])))
	hB = Fn3109(m, n1)
	a = m.M
	if hB == 0 {
		goto a6
	}
	af = hB
cS:
	n2 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[122])))
	n3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if hD == 0 {
		goto cT
	}
	n4 = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, af, hC)
	a = m.M
	ag = n4
cU:
	if ag != 0 {
		goto cV
	}
	hE = 0
	E = 149
	F = hE
	G = hE
	H = af
	goto e
a6:
	x = 149
	y = 0
	goto d
cT:
	n5 = m.Env.PyObject_GetAttr(m, af, hC)
	a = m.M
	ag = n5
	goto cU
cV:
	hF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hF {
		goto a7
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hG
	if hG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a7:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		aG = 149
		aH = ag
		aI = 0
		goto k
	}
	hH = 0
	hI = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[128])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[86])))
	n8 = m.Env.PyDict_SetItem(m, S, n6, n7)
	a = m.M
	if n8 < hH {
		c3 = hH
		goto D
	}
	hJ = 0
	hK = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[103])))
	oa = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[104])))
	ob = m.Env.PyDict_SetItem(m, S, n9, oa)
	a = m.M
	if ob < hJ {
		c3 = hJ
		goto D
	}
	cY = 0
	bD = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[125])))
	od = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[88])))
	oe = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[55])))
	of = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[129])))
	aB = Fn3116(m, bD+709152, cY, oc, od, oe, of)
	a = m.M
	if aB == cY {
		c3 = cY
		goto D
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = S
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bE + 1
	if bE == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bE
	if bE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aB
	aC = Fn3110(m, ag, c+52, -2147483647)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hL {
		goto a8
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hM
	if hM != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a8:
	hN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hN {
		goto a9
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hO
	if hO != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	if aC == 0 {
		goto a6
	}
	oh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oi = m.G9
	oj = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[127])))
	if oh != oi {
		goto cW
	}
	ok = m.Env.PyDict_SetItem(m, b, hP, aC)
	a = m.M
	hQ = ok
cX:
	hR = 0
	if hR <= hQ {
		goto cY
	}
	B = 149
	C = hR
	D = aC
	goto f
D:
	E = 149
	F = ag
	G = c3
	H = S
	goto e
cW:
	ol = m.Env.PyObject_SetItem(m, b, hP, aC)
	a = m.M
	hQ = ol
	goto cX
cY:
	hS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hS {
		goto ba
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hT
	if hT != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ba:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		x = 161
		y = 0
		goto d
	}
	hU = 0
	hV = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[103])))
	on = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[130])))
	oo = m.Env.PyDict_SetItem(m, ah, om, on)
	a = m.M
	if oo < hU {
		iC = hU
		goto bb
	}
	cZ = 0
	bF = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[131])))
	oq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[88])))
	or = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[55])))
	os = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[132])))
	aD = Fn3116(m, bF+709168, cZ, op, oq, or, os)
	a = m.M
	if aD == cZ {
		iC = cZ
		goto bb
	}
	ot = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = ah
	bG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bG {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bG + 1
	if bG == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bG
	if bG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hW
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aD
	aE = Fn3110(m, ov, c+52, -2147483647)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hX {
		goto bc
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hY
	if hY != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bc:
	if aE != 0 {
		goto cZ
	}
	aG = 161
	aH = 0
	aI = hW
	goto k
bb:
	E = 161
	F = 0
	G = ah
	H = iC
	goto e
cZ:
	ow = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ox = m.G9
	oy = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[133])))
	if ow != ox {
		goto c0
	}
	oz = m.Env.PyDict_SetItem(m, b, hZ, aE)
	a = m.M
	h0 = oz
c1:
	h1 = 0
	if h1 <= h0 {
		goto c2
	}
	B = 161
	C = h1
	D = aE
	goto f
c0:
	oA = m.Env.PyObject_SetItem(m, b, hZ, aE)
	a = m.M
	h0 = oA
	goto c1
c2:
	h2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h2 {
		goto bd
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h3
	if h3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bd:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		x = 183
		y = 0
		goto d
	}
	h4 = 0
	h5 = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[103])))
	oC = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[134])))
	oD = m.Env.PyDict_SetItem(m, ai, oB, oC)
	a = m.M
	if oD < h4 {
		iB = h4
		goto be
	}
	c0 = 0
	bH = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[135])))
	oF = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[88])))
	oG = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[55])))
	oH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[136])))
	T = Fn3116(m, bH+709184, c0, oE, oF, oG, oH)
	a = m.M
	if T == c0 {
		iB = c0
		goto be
	}
	oI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = ai
	bI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bI {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bI + 1
	if bI == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bI
	if bI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oK = m.G9
	oL = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[137])))
	if oJ != oK {
		goto c3
	}
	oM = m.Env.PyDict_SetItem(m, b, h6, T)
	a = m.M
	h7 = oM
c4:
	h8 = 0
	if h8 <= h7 {
		goto c5
	}
	iy = 183
	iz = T
	iA = h8
c6:
	c2 = 0
	k = iy
	l = h
	n = b
	i = g
	o = iz
	p = c2
	q = iA
	r = c2
	s = c2
	goto b
be:
	B = 183
	C = iB
	D = ai
	goto f
c3:
	oN = m.Env.PyObject_SetItem(m, b, h6, T)
	a = m.M
	h7 = oN
	goto c4
c5:
	h9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h9 {
		goto bf
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ia
	if ia != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bf:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		x = 187
		y = 0
		goto d
	}
	ib = 0
	ic = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[103])))
	oP = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[138])))
	oQ = m.Env.PyDict_SetItem(m, aj, oO, oP)
	a = m.M
	if oQ < ib {
		ix = ib
		goto bg
	}
	c1 = 0
	bJ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[139])))
	oS = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[88])))
	oT = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[55])))
	oU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[140])))
	U = Fn3116(m, bJ+709200, c1, oR, oS, oT, oU)
	a = m.M
	if U == c1 {
		ix = c1
		goto bg
	}
	oV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = aj
	bK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bK {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bK + 1
	if bK == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bK
	if bK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	oW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oX = m.G9
	oY = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[141])))
	if oW != oX {
		goto c7
	}
	oZ = m.Env.PyDict_SetItem(m, b, id, U)
	a = m.M
	ie = oZ
c8:
	ig = 0
	if ig <= ie {
		goto c9
	}
	B = 187
	C = ig
	D = U
	goto f
bg:
	iy = 187
	iz = aj
	iA = ix
	goto c6
c7:
	o0 = m.Env.PyObject_SetItem(m, b, id, U)
	a = m.M
	ie = o0
	goto c8
c9:
	ih = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ih {
		goto bh
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ii
	if ii != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bh:
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[87])))
	aF = Fn3115(m, h, o2, g, b)
	a = m.M
	if aF == 0 {
		goto ap
	}
	o3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	ij = 0
	ik = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[55])))
	o5 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[87])))
	o6 = m.Env.PyDict_SetItem(m, o4, o5, aF)
	a = m.M
	if o6 < ij {
		B = aq
		C = ij
		D = aF
		goto f
	}
	il = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < il {
		goto bi
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = im
	if im != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bi:
	in = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < in {
		goto bj
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = io
	if io != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bj:
	ip = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ip {
		goto bk
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iq
	if iq != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bk:
	ir = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ir {
		goto bl
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = is
	if is != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bl:
	bb = m.Env.PyDict_New(m)
	a = m.M
	if bb == 0 {
		goto c
	}
	it = 0
	iu = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[55])))
	o8 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[142])))
	o9 = m.Env.PyDict_SetItem(m, o7, o8, bb)
	a = m.M
	if !(it <= o9) {
		aJ = 1
		aK = bb
		aL = it
		goto i
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iv {
		goto g
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iw
	if iw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto g
bq:
	ph = m.Env.PyErr_Occurred(m)
	a = m.M
	if ph != 0 {
		goto g
	}
	pi = m.G1
	pj = m.G3
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	m.Env.PyErr_SetString(m, pk, pi+28207)
	a = m.M
	goto g
bs:
	ji = 0
	goto bt
}
func Fn9507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, j2, b, bu, cw, cx, dO, cy, dP, cz, dQ, cA, dR, cB, dS, cC int32
	var dT, cD, dU, cE, j3, j4, dV, j5, bv, dW, Y, dX, j6, bw, dY, Z int32
	var j7, cF, j8, cG, j9, cH, ka, cI, kb, bx, dZ, d0, by, d1, cJ, cK int32
	var cL, d2, cM, d3, cN, d4, cO, d5, cP, d6, kc, bz, d7, cQ, kd, bA int32
	var d8, aO, ke, d9, ea, kf, kg, kh, z, A, c, e, eb, d, ec, ed int32
	var U, bB, ee, ki, cR, kj, aP, ef, eg, kk, kl, km, eh, aa, bC, kn int32
	var ko, ei, ej, ek, el, em, en, eo, kp, ep, eq, kq, kr, ks, er, kt int32
	var es, cS, et, ku, cT, kv, aQ, eu, ev, kw, kx, ky, ew, E, kz, ex int32
	var kA, ey, kB, kC, ab, cU, ez, eA, eB, eC, eD, eE, eF, kD, cV, kE int32
	var aR, eG, eH, kF, kG, kH, eI, F, kI, eJ, kJ, eK, kK, kL, ac, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, kM, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, kN, e2, kO, cW, kP, aS, e3, e4, e5, e6, e7, kQ, kR, kS, e8 int32
	var G, kT, e9, kU, fa, kV, kW, ad, fb, fc, cX, fd, fe, ff, fg, kX int32
	var bD, kY, B, fh, fi, kZ, k0, k1, fj, H, k2, fk, k3, fl, k4, k5 int32
	var aT, fm, fn, fo, fp, fq, fr, k6, k7, k8, fs, I, k9, ft, la, fu int32
	var lb, lc, ae, fv, fw, fx, cY, fy, fz, fA, fB, ld, cZ, le, aU, fC int32
	var fD, lf, lg, lh, fE, J, li, fF, lj, fG, lk, ll, aV, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, f, lm, ln, c0, fP, lo, lp, bE, lq, fQ, fR int32
	var fS, aW, aX, lr, ls, af, lt, lu, lv, lw, c1, lx, ly, lz, lA, lB int32
	var fT, lC, fU, K, lD, lE, lF, lG, lH, c2, fV, fW, fX, lI, ag, aY int32
	var lJ, lK, aZ, lL, lM, lN, lO, fY, L, lP, lQ, lR, lS, lT, c3, fZ int32
	var f0, f1, lU, c4, f2, lV, lW, bF, f3, f4, aA, lX, c5, ah, lY, f5 int32
	var c6, f6, c7, f7, lZ, ai, aj, ak, l4, l5, f8, f9, l6, ga, gb, c8 int32
	var bG, gc, al, gd, ge, gf, gg, gh, gi, l7, gj, l8, l9, ma, mb, mc int32
	var bH, gk, gl, gm, md, gn, me, mf, mg, c9, gp, mh, mi, bI, gq, gr int32
	var bJ, bK, g, gs, mj, da, mk, a0, gt, gu, ml, mm, mn, gv, N, mo int32
	var gw, mp, gx, mq, mr, am, gy, gz, gA, gB, gC, gD, gE, ms, db, mt int32
	var a1, gF, gG, mu, mv, mw, gH, O, mx, gI, my, gJ, mz, mA, bL, gK int32
	var gL, j, mB, gM, mC, dc, mD, a2, gN, gO, mE, mF, mG, gP, dd, gQ int32
	var mH, v, mI, mJ, mK, mL, gR, gS, gT, gU, gV, gW, mM, de, mN, a3 int32
	var gX, gY, mO, mP, mQ, gZ, P, mR, g0, mS, g1, mT, mU, C, g2, g3 int32
	var g4, g5, bM, g6, mV, mW, g7, g8, h, mX, mY, g9, ha, mZ, m0, bN int32
	var hb, hc, hd, he, l, m1, m2, hf, hg, hh, hi, hj, df, hk, hl, m3 int32
	var hm, a4, dg, m4, k, hn, ho, hp, hq, V, m5, dh, an, m6, hr, di int32
	var hs, dj, ht, m7, bO, o, p, hu, m8, dk, m9, a5, hv, hw, na, nb int32
	var nc, hx, D, nd, hy, ne, hz, nf, ng, Q, bP, hA, nh, ni, dl, dm int32
	var hB, hC, hD, hE, a6, aB, hF, hG, hH, bQ, hI, hJ, hK, hL, hM, hN int32
	var hO, nj, dn, nk, a7, hP, hQ, nl, nm, nn, hR, hS, hT, w, no, np int32
	var nq, nr, hU, hV, hW, hX, hY, ns, do, nt, a8, hZ, h0, nu, nv, nw int32
	var h1, R, nx, h2, ny, h3, nz, nA, ao, h4, h5, h6, h7, h8, ap, h9 int32
	var ia, ib, ic, S, id, ie, ig, nB, dp, ih, nC, nD, ii, ij, ik, bR int32
	var bS, il, im, in, a9, io, ip, T, iq, ir, is, nE, dq, it, nF, nG int32
	var iu, iv, iw, ix, W, iy, bT, iz, iA, iB, iC, iD, iE, bU, bV, iF int32
	var iG, dr, ds, n, ba, nH, aq, X, nI, iH, nJ, nK, nL, nM, nN, dt int32
	var iI, du, iJ, nO, iK, dv, iL, nP, nQ, dw, nR, bW, iM, bX, iN, iO int32
	var iP, bY, iQ, iR, iS, iT, iU, iV, nS, nT, dx, dy, iW, iX, iY, iZ int32
	var i0, bZ, i1, i2, i3, i4, i5, i6, i7, aC, aD, bb, bc, bd, i8, i9 int32
	var ja, jb, jc, jd, je, b0, b1, b2, jf, dz, dA, dB, dC, dD, be, bf int32
	var bg, bh, bi, bj, jg, b3, b4, b5, aE, b6, b7, b8, b9, ca, jh, ji int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, jj, jk, bk, bl, bm, cb, bn, bo, ar, bp, jl, jm, jn, dM, as int32
	var at, au, av, aw, ax, ay, jo, jp, cc, cd, ce, cf, az, cg, jq, jr int32
	var q, r, s, js, t, u, i, x, y, jt, ju, jv, jw, jx, jy, ch int32
	var jz, jA, ci, jB, jC, cj, jD, jE, ck, jF, jG, cl, jH, jI, cm, jJ int32
	var jK, cn, jL, jM, bq, co, nU, nV, nW, cp, jN, jO, cq, jP, jQ, cr int32
	var jR, jS, cs, jT, jU, ct, jV, jW, cu, jX, jY, cv, jZ, j0, j1, br int32
	var bs int32
	var dN, nX, nY, nZ, n0 int64
	var n1 float64
	_, _, _ = ke, kh, nW
	bt = 0
	j2 = m.G0
	b = j2 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bt
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dN
	bu = m.G1
	nX = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n0
	if l3 == bt {
		goto an
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cw < 0 {
		goto u
	}
	if cw == 0 {
		goto an
	}
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	case 6:
		goto au
	case 7:
		goto bN
	default:
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 48694
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 30796
	ke = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto bP
	}
	d9 = aO + 6360
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9
	if l2 < 5 {
		goto bR
	}
	ea = 7
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ea
	kf = m.G10
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, aO+124823, b)
	a = m.M
m:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cq == 0 {
		goto v
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jP {
		goto v
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jQ
	if jQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cr == 0 {
		goto w
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jR {
		goto w
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jS
	if jS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
w:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cs == 0 {
		goto x
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jT {
		goto x
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jU
	if jU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
x:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ct == 0 {
		goto y
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jV {
		goto y
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jW
	if jW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
y:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cu == 0 {
		goto z
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jX {
		goto z
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jY
	if jY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
z:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cv == 0 {
		goto A
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jZ {
		goto A
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = j0
	if j0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	j1 = m.G1
	Fn9193(m, j1+48674, 102, j1+967)
	a = m.M
	br = 0
	bs = b
n:
	m.G0 = bs + 128
	return br
u:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cp == 0 {
		goto m
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jN {
		goto m
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jO
	if jO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 48694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co + 30796
	nU = m.G10
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, co+124823, b+32)
	a = m.M
	goto u
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eb {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eb + 1
bT:
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ec {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ec + 1
bU:
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ed {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ed + 1
bV:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[147])))
	cR = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[148])))
	kj = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cR, kj)
	a = m.M
	if aP == 0 {
		goto bW
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ef {
		aa = aP
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ef + 1
	aa = aP
av:
	bC = 0
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[149])))
	ei = m.Env.PyObject_HasAttrWithError(m, aa, ko)
	a = m.M
	if ei != -1 {
		goto bX
	}
	dz = d
	dA = c
	dB = aa
	dC = bC
	dD = 105
aw:
	be = dz
	bf = dA
	bg = dB
	bh = dC
	bi = dD
	bj = 0
o:
	jg = 0
	b3 = jg
	b4 = be
	b5 = bf
	aE = bg
	b6 = e
	b7 = bh
	b8 = bi
	b9 = bj
	ca = jg
B:
	jh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jh {
		goto ax
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ji
	if ji != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ax:
	dE = b3
	dF = b6
	dG = b7
	dH = b8
	dI = b4
	dJ = b9
	dK = ca
	dL = b5
bY:
	if dE == 0 {
		bk = b
		bl = dF
		bm = dG
		cb = dH
		bn = dI
		bo = dJ
		ar = dK
		bp = dL
		goto C
	}
	aF = dE
	aG = b
	aH = dF
	aI = dG
	aJ = dH
	aK = dI
	aL = dJ
	aM = dK
	aN = dL
D:
	jj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jj {
		bk = aG
		bl = aH
		bm = aI
		cb = aJ
		bn = aK
		bo = aL
		ar = aM
		bp = aN
		goto C
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jk
	if jk != 0 {
		bk = aG
		bl = aH
		bm = aI
		cb = aJ
		bn = aK
		bo = aL
		ar = aM
		bp = aN
		goto C
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	bk = aG
	bl = aH
	bm = aI
	cb = aJ
	bn = aK
	bo = aL
	ar = aM
	bp = aN
C:
	if ar == 0 {
		goto E
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jl {
		goto E
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jm
	if jm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	jn = m.G1
	Fn9193(m, jn+48674, cb, jn+967)
	a = m.M
	dM = 0
	if bm == dM {
		cc = dM
		cd = bk
		ce = bl
		cf = bn
		az = bo
		cg = bp
		goto F
	}
	as = dM
	at = bk
	au = bl
	av = bm
	aw = bn
	ax = bo
	ay = bp
p:
	jo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jo {
		cc = as
		cd = at
		ce = au
		cf = aw
		az = ax
		cg = ay
		goto F
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jp
	if jp != 0 {
		cc = as
		cd = at
		ce = au
		cf = aw
		az = ax
		cg = ay
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	cc = as
	cd = at
	ce = au
	cf = aw
	az = ax
	cg = ay
F:
	if az == 0 {
		goto G
	}
	jq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jq {
		goto G
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jr
	if jr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	t = cc
	u = cg
	i = cd
	x = ce
	y = cf
e:
	jt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jt {
		goto ay
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ju
	if ju != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	if u == 0 {
		goto H
	}
	jv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jv {
		goto H
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jw
	if jw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	jx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jx {
		goto az
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jy
	if jy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
az:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if ch == 0 {
		goto I
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jz {
		goto I
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jA
	if jA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
I:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if ci == 0 {
		goto J
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jB {
		goto J
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jC
	if jC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	cj = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if cj == 0 {
		goto K
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jD {
		goto K
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jE
	if jE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
K:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if ck == 0 {
		goto L
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jF {
		goto L
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jG
	if jG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
L:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if cl == 0 {
		goto M
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jH {
		goto M
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jI
	if jI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
M:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if cm == 0 {
		goto N
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jJ {
		goto N
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jK
	if jK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
N:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+120))
	if cn == 0 {
		br = t
		bs = i
		goto n
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jL {
		br = t
		bs = i
		goto n
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jM
	if jM != 0 {
		br = t
		bs = i
		goto n
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	br = t
	bs = i
	goto n
an:
	switch l2 + -5 {
	case 0:
		cJ = bt
		cK = 0
		goto aA
	case 1:
		d0 = bt
		goto aB
	case 2:
		goto bZ
	default:
		goto bO
	}
ao:
	cE = 0
	j3 = m.G1
	j4 = Fn9492(m, l3, l1+l2<<2, b+64, cE, b+96, l2, cw, j3+48694, cE)
	a = m.M
	if j4 < cE {
		goto u
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dV != 0 {
		Y = dV
		goto b0
	}
	j5 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[150])))
	dW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dW + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	Y = bv
b0:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dX != 0 {
		Z = dX
		goto b2
	}
	j6 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[150])))
	dY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dY + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	Z = bw
b2:
	if 4 < uint32(l2) {
		z = Z
		A = Y
		goto d
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if j7 != 0 {
		goto b4
	}
	bq = l2
	goto g
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	dU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dU {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dU + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	goto ao
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dT {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dT + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cC
	goto ap
ar:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dS {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dS + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cB
	goto aq
as:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dR {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dR + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	goto ar
at:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dQ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dQ + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	goto as
au:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dP + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	goto at
bN:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dO {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dO + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cx
	goto au
b4:
	cF = l2 + 1
	if cF == 5 {
		z = Z
		A = Y
		goto d
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b+96+cF<<2)))
	if j8 == 0 {
		bq = cF
		goto g
	}
	cG = l2 + 2
	if cG == 5 {
		z = Z
		A = Y
		goto d
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b+96+cG<<2)))
	if j9 == 0 {
		bq = cG
		goto g
	}
	cH = l2 + 3
	if cH == 5 {
		z = Z
		A = Y
		goto d
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b+96+cH<<2)))
	if ka == 0 {
		bq = cH
		goto g
	}
	cI = l2 + 4
	if cI == 5 {
		z = Z
		A = Y
		goto d
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b+96+cI<<2)))
	if kb == 0 {
		bq = cI
		goto g
	}
	z = Z
	A = Y
	goto d
aA:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < d2 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = d2 + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d3 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d3 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < d4 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = d4 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < d5 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = d5 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < d6 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = d6 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	if cK != 0 {
		cQ = cK
		goto ch
	}
	kc = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[150])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d7 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = d7 + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	cQ = bz
ch:
	if cJ != 0 {
		z = cJ
		A = cQ
		goto d
	}
	kd = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[150])))
	d8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < d8 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = d8 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	z = bA
	A = cQ
	goto d
aB:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d1 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d1 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	cJ = d0
	cK = by
	goto aA
bZ:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dZ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dZ + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bx
	d0 = bx
	goto aB
bP:
	d9 = aO + 7330
	goto bQ
bR:
	ea = 5
	goto bS
b:
	js = m.G1
	Fn9193(m, js+48674, r, js+967)
	a = m.M
	t = 0
	u = q
	i = b
	x = e
	y = s
	goto e
aC:
	q = c
	r = 105
	s = d
	goto b
bW:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto cm
	}
	kk = m.G11
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, eg, kl)
	a = m.M
	if km == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	eh = Fn9213(m, cR)
	a = m.M
	if eh == 0 {
		goto aC
	}
	aa = eh
	goto av
bX:
	ej = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ej {
		goto aD
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ek
	if ek != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	if ei != 0 {
		goto cn
	}
	el = m.G5
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if em <= 1073741823 {
		goto co
	}
	t = el
	u = c
	i = b
	x = e
	y = d
	goto e
cn:
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eo + 1
cp:
	kp = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[150])))
	if d == ep {
		goto O
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kq = m.G36
	if eq != kq {
		goto cq
	}
	kr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cS = (kr ^ -1) & 1
aE:
	if cS == 0 {
		goto O
	}
	et = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[147])))
	cT = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[148])))
	kv = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, ku, cT, kv)
	a = m.M
	if aQ == 0 {
		goto cr
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eu {
		E = aQ
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu + 1
	E = aQ
aF:
	kz = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[151])))
	kA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if ey == 0 {
		goto cs
	}
	kB = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, E, ex)
	a = m.M
	ab = kB
ct:
	cU = 108
	if ab != 0 {
		goto cu
	}
	eV = E
	eW = bC
	eX = 0
cv:
	b3 = eV
	b4 = d
	b5 = c
	aE = d
	b6 = e
	b7 = eW
	b8 = cU
	b9 = eX
	ca = 0
	goto B
co:
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = em + 1
	t = en
	u = c
	i = b
	x = e
	y = d
	goto e
aG:
	q = c
	r = 112
	s = d
	goto b
P:
	kT = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[152])))
	kU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if fa == 0 {
		goto cw
	}
	kV = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, G, e9)
	a = m.M
	ad = kV
cx:
	if ad != 0 {
		goto cy
	}
	dz = d
	dA = c
	dB = G
	dC = bC
	dD = 112
	goto aw
cz:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto cA
	}
	kQ = m.G11
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_GivenExceptionMatches(m, e7, kR)
	a = m.M
	if kS == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	e8 = Fn9213(m, cW)
	a = m.M
	if e8 == 0 {
		goto aG
	}
	G = e8
	goto P
Q:
	e4 = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if e5 <= 1073741823 {
		goto cB
	}
	t = e4
	u = c
	i = b
	x = e
	y = d
	goto e
aH:
	e2 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[147])))
	cW = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[148])))
	kP = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, kO, cW, kP)
	a = m.M
	if aS == 0 {
		goto cz
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e3 {
		G = aS
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = e3 + 1
	G = aS
	goto P
O:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto aI
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aI:
	kN = m.G5
	if e == kN {
		goto Q
	}
	goto aH
cq:
	ks = m.G35
	if eq == ks {
		n1 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cS = base.F64_ne(n1, float64(0))
		goto aE
	}
	er = 0
	kt = m.Env.PyObject_RichCompare(m, d, ep, int32(3))
	a = m.M
	es = Fn9505(m, kt)
	a = m.M
	if er <= es {
		cS = es
		goto aE
	}
	be = d
	bf = c
	bg = d
	bh = 0
	bi = 108
	bj = er
	goto o
aJ:
	be = d
	bf = c
	bg = d
	bh = eY
	bi = eZ
	bj = 0
	goto o
aK:
	eY = bC
	eZ = 108
	goto aJ
cr:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cC
	}
	kw = m.G11
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, ev, kx)
	a = m.M
	if ky == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	ew = Fn9213(m, cT)
	a = m.M
	if ew == 0 {
		goto aK
	}
	E = ew
	goto aF
cs:
	kC = m.Env.PyObject_GetAttr(m, E, ex)
	a = m.M
	ab = kC
	goto ct
cu:
	ez = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ez {
		goto aL
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eA
	if eA != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aL:
	eB = 0
	eC = Fn9508(m, d, ab)
	a = m.M
	if eC < eB {
		eT = ab
		goto aM
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eD {
		goto aN
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eE
	if eE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	if eC == 0 {
		goto O
	}
	eF = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[147])))
	cV = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[148])))
	kE = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cV, kE)
	a = m.M
	if aR == 0 {
		goto cD
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		F = aR
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG + 1
	F = aR
aO:
	kI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[153])))
	kJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eK == 0 {
		goto cE
	}
	kK = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, F, eJ)
	a = m.M
	ac = kK
cF:
	if ac == 0 {
		eT = F
		goto aM
	}
	eL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eL {
		goto aP
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eM
	if eM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aP:
	eN = 0
	eO = Fn9508(m, d, ac)
	a = m.M
	if eN <= eO {
		goto cG
	}
	eV = ac
	eW = 0
	eX = eN
	goto cv
aM:
	eU = 0
	b3 = eU
	b4 = d
	b5 = c
	aE = d
	b6 = e
	b7 = eU
	b8 = cU
	b9 = eB
	ca = eT
	goto B
aQ:
	eY = 0
	eZ = cU
	goto aJ
cD:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto cH
	}
	kF = m.G11
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, eH, kG)
	a = m.M
	if kH == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	eI = Fn9213(m, cV)
	a = m.M
	if eI == 0 {
		goto aQ
	}
	F = eI
	goto aO
cE:
	kL = m.Env.PyObject_GetAttr(m, F, eJ)
	a = m.M
	ac = kL
	goto cF
cG:
	eP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eP {
		goto aR
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eQ
	if eQ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aR:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto aS
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eS
	if eS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	kM = m.G5
	if e == kM {
		goto Q
	}
	if eO == 0 {
		goto aH
	}
	goto Q
cB:
	e6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e6))) = e5 + 1
	t = e6
	u = c
	i = b
	x = e
	y = d
	goto e
cw:
	kW = m.Env.PyObject_GetAttr(m, G, e9)
	a = m.M
	ad = kW
	goto cx
cy:
	fb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fb {
		goto aT
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fc
	if fc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	cX = 0
	fd = Fn9500(m, U, ad)
	a = m.M
	if cX <= fd {
		goto cI
	}
	b0 = ad
	b1 = 112
	b2 = cX
R:
	jf = 0
	aF = b0
	aG = b
	aH = e
	aI = jf
	aJ = b1
	aK = d
	aL = jf
	aM = b2
	aN = c
	goto D
cI:
	fe = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fe {
		goto aU
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ff
	if ff != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aU:
	fg = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[147])))
	bD = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[148])))
	kY = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, kX, bD, kY)
	a = m.M
	if fd == 0 {
		goto cJ
	}
	if B == 0 {
		goto cK
	}
	fh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fh {
		H = B
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fh + 1
	H = B
aV:
	k2 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[151])))
	k3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fl == 0 {
		goto cL
	}
	k4 = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, H, fk)
	a = m.M
	aT = k4
cM:
	if aT != 0 {
		goto cN
	}
	b0 = H
	b1 = 113
	b2 = cX
	goto R
aW:
	q = c
	r = 113
	s = d
	goto b
h:
	lm = m.G5
	if c != lm {
		goto cO
	}
	ln = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[150])))
	fP = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fP {
		bE = c0
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = fP + 1
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[150])))
	bE = lp
cP:
	lq = m.G5
	fQ = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < fQ {
		g = bE
		goto c
	}
	fR = m.G5
	fS = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	if fS == 0 {
		bJ = fR
		bK = bE
		goto q
	}
	g = bE
c:
	gs = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[147])))
	da = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[148])))
	mk = *(*int32)(unsafe.Add(a, uint32(da)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, mj, da, mk)
	a = m.M
	if a0 == 0 {
		goto cQ
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gt {
		N = a0
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gt + 1
	N = a0
aX:
	mo = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[154])))
	mp = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if gx == 0 {
		goto cR
	}
	mq = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, N, gw)
	a = m.M
	am = mq
cS:
	if am != 0 {
		goto cT
	}
	jd = N
	je = 132
cU:
	dz = f
	dA = g
	dB = jd
	dC = 0
	dD = je
	goto aw
aY:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = fO
	goto h
cJ:
	if B == 0 {
		goto cV
	}
	fq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fq {
		I = B
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fq + 1
	I = B
aZ:
	k9 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[155])))
	la = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if fu == 0 {
		goto cW
	}
	lb = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, I, ft)
	a = m.M
	ae = lb
cX:
	if ae != 0 {
		goto cY
	}
	fv = 0
	be = d
	bf = c
	bg = I
	bh = fv
	bi = 114
	bj = fv
	goto o
cK:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cZ
	}
	kZ = m.G11
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, fi, k0)
	a = m.M
	if k1 == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fj = Fn9213(m, bD)
	a = m.M
	if fj == 0 {
		goto aW
	}
	H = fj
	goto aV
cL:
	k5 = m.Env.PyObject_GetAttr(m, H, fk)
	a = m.M
	aT = k5
	goto cM
cN:
	fm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fm {
		goto a0
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fn
	if fn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		f = aT
		goto h
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fp
	if fp != 0 {
		f = aT
		goto h
	}
	fO = aT
	goto aY
a1:
	q = c
	r = 114
	s = d
	goto b
cV:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto c0
	}
	k6 = m.G11
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.Env.PyErr_GivenExceptionMatches(m, fr, k7)
	a = m.M
	if k8 == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fs = Fn9213(m, bD)
	a = m.M
	if fs == 0 {
		goto a1
	}
	I = fs
	goto aZ
cW:
	lc = m.Env.PyObject_GetAttr(m, I, ft)
	a = m.M
	ae = lc
	goto cX
cY:
	fw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fw {
		goto a2
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fx
	if fx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a2:
	cY = 0
	fy = Fn9500(m, U, ae)
	a = m.M
	if !(cY <= fy) {
		b0 = ae
		b1 = 114
		b2 = cY
		goto R
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fz {
		goto a3
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fA
	if fA != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a3:
	if fy == 0 {
		goto c1
	}
	fB = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[147])))
	cZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[148])))
	le = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ld, cZ, le)
	a = m.M
	if aU == 0 {
		goto c2
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fC {
		J = aU
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fC + 1
	J = aU
a4:
	li = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[153])))
	lj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if fG == 0 {
		goto c3
	}
	lk = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, J, fF)
	a = m.M
	aV = lk
c4:
	if aV != 0 {
		goto c5
	}
	b0 = J
	b1 = 115
	b2 = cY
	goto R
a5:
	q = c
	r = 115
	s = d
	goto b
c1:
	fL = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fM <= 1073741823 {
		goto c6
	}
	t = fL
	u = c
	i = b
	x = e
	y = d
	goto e
c2:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto c7
	}
	lf = m.G11
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_GivenExceptionMatches(m, fD, lg)
	a = m.M
	if lh == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c7:
	fE = Fn9213(m, cZ)
	a = m.M
	if fE == 0 {
		goto a5
	}
	J = fE
	goto a4
c3:
	ll = m.Env.PyObject_GetAttr(m, J, fF)
	a = m.M
	aV = ll
	goto c4
c5:
	fH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fH {
		goto a6
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fI
	if fI != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a6:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		f = aV
		goto h
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fK
	if fK == 0 {
		fO = aV
		goto aY
	}
	f = aV
	goto h
c6:
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM + 1
	t = fN
	u = c
	i = b
	x = e
	y = d
	goto e
q:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	g = bK
	goto c
cO:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if aX&134217728 == 0 {
		ag = aW
		aY = aX
		goto r
	}
	lr = m.G35
	ls = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[156])))
	if aW == lr {
		goto S
	}
	lt = m.G5
	if af == lt {
		goto S
	}
	lu = m.G36
	if aW != lu {
		goto c8
	}
	if c == af {
		goto i
	}
S:
	fU = 121
	K = m.Env.PyObject_RichCompare(m, c, af, int32(2))
	a = m.M
	if K == 0 {
		q = c
		r = fU
		s = f
		goto b
	}
	lD = m.G31
	if K == lD {
		goto a7
	}
	lE = m.G30
	if K == lE {
		goto a7
	}
	lF = m.G5
	if K != lF {
		goto c9
	}
a7:
	lG = m.G31
	c2 = base.B2i32(K == lG)
da:
	fV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fV {
		goto a8
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fW
	if fW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a8:
	if c2 < 0 {
		q = c
		r = fU
		s = f
		goto b
	}
	if c2 != 0 {
		goto i
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	ag = fX
	aY = lI
r:
	if aY&268435456 == 0 {
		goto a9
	}
	lJ = m.G35
	lK = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[157])))
	if ag == lJ {
		goto T
	}
	lL = m.G5
	if aZ == lL {
		goto T
	}
	lM = m.G36
	if ag != lM {
		goto db
	}
	if c == aZ {
		goto ba
	}
T:
	fY = 123
	L = m.Env.PyObject_RichCompare(m, c, aZ, int32(2))
	a = m.M
	if L == 0 {
		q = c
		r = fY
		s = f
		goto b
	}
	lP = m.G31
	if L == lP {
		goto bb
	}
	lQ = m.G30
	if L == lQ {
		goto bb
	}
	lR = m.G5
	if L != lR {
		goto dc
	}
bb:
	lS = m.G31
	c3 = base.B2i32(L == lS)
dd:
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto bc
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bc:
	if c3 < 0 {
		q = c
		r = fY
		s = f
		goto b
	}
	f1 = c3
de:
	if f1 == 0 {
		goto a9
	}
ba:
	lU = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[150])))
	f2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f2 {
		bF = c4
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f2 + 1
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[150])))
	bF = lW
df:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f3 {
		g = bF
		goto c
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f4
	if f4 == 0 {
		bJ = c
		bK = bF
		goto q
	}
	g = bF
	goto c
i:
	mg = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[150])))
	gp = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gp {
		bI = c9
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gp + 1
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[150])))
	bI = mi
dg:
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gq {
		g = bI
		goto c
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gr
	if gr != 0 {
		g = bI
		goto c
	}
	bJ = c
	bK = bI
	goto q
c8:
	lv = m.G37
	if aW != lv {
		goto S
	}
	if c == af {
		goto i
	}
	lw = *(*int32)(unsafe.Add(a, uint32(af)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lx = m.G37
	if c1 != lw {
		ag = lx
		aY = aX
		goto r
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	lA = m.G37
	if lz != ly {
		ag = lA
		aY = aX
		goto r
	}
	if c1 == 1 {
		goto i
	}
	lB = m.G37
	fT = 16
	lC = m.Env.Memcmp(m, c+fT, af+fT, c1)
	a = m.M
	if lC != 0 {
		ag = lB
		aY = aX
		goto r
	}
	goto i
c9:
	lH = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	c2 = lH
	goto da
a9:
	aA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(aA)+92))
	c5 = lX
dh:
	ah = *(*int32)(unsafe.Add(a, uint32(c5)))
	if ah == 0 {
		goto di
	}
	lY = m.G5
	if ah != lY {
		goto dj
	}
di:
	f5 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if f5 != 0 {
		c5 = f5
		goto dh
	}
	c6 = 0
	ai = c6
	aj = c6
	ak = c6
dk:
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l5 = m.G36
	if l4 != l5 {
		goto dl
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if f8 <= 1073741823 {
		goto dm
	}
	al = c
U:
	if ai == 0 {
		goto V
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gd {
		goto V
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ge
	if ge != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	if ak == 0 {
		goto W
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gf {
		goto W
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gg
	if gg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	if aj == 0 {
		g = al
		goto c
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gh {
		g = al
		goto c
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gi
	if gi == 0 {
		bJ = aj
		bK = al
		goto q
	}
	g = al
	goto c
db:
	lN = m.G17
	if ag != lN {
		goto T
	}
	if c == aZ {
		goto ba
	}
	lO = m.Env.PyUnicode_Equal(m, c, aZ)
	a = m.M
	f1 = base.B2i32(lO != 0)
	goto de
dc:
	lT = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	c3 = lT
	goto dd
dj:
	f6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f6 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = f6 + 1
dn:
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < f7 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = f7 + 1
do:
	lZ = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	ai = c7
	aj = lZ
	ak = ah
	goto dk
bd:
	l8 = m.G25
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.G10
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = Fn9247(m, gj, mb, l9)
	a = m.M
	if mc == 0 {
		goto dp
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+88)) = gk
	if bH == gk {
		goto X
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gl {
		goto X
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gm
	if gm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
X:
	md = m.G5
	gn = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < gn {
		goto dq
	}
	me = m.G5
	*(*int32)(unsafe.Add(a, uint32(me))) = gn + 1
dq:
	Fn9195(m, aA, ai, ak, aj)
	a = m.M
	mf = m.G5
	t = mf
	u = c
	i = b
	x = e
	y = f
	goto e
dr:
	l7 = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	gj = l7
	goto bd
be:
	if 1073741823 < c8 {
		al = bG
		goto U
	}
	gc = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gc
	if gc != 0 {
		al = bG
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = bG
	goto U
dm:
	gb = f8 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = gb
	c8 = gb
	bG = c
	goto be
dl:
	f9 = m.Env.PyNumber_Long(m, c)
	a = m.M
	if f9 != 0 {
		l6 = *(*int32)(unsafe.Add(a, uint32(c)))
		c8 = l6
		bG = f9
		goto be
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	if ga != 0 {
		goto dr
	}
	gj = 0
	goto bd
dp:
	Fn9195(m, aA, ai, ak, aj)
	a = m.M
	q = c
	r = 128
	s = f
	goto b
bf:
	q = g
	r = 132
	s = f
	goto b
cQ:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto ds
	}
	ml = m.G11
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_GivenExceptionMatches(m, gu, mm)
	a = m.M
	if mn == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	gv = Fn9213(m, da)
	a = m.M
	if gv == 0 {
		goto bf
	}
	N = gv
	goto aX
cR:
	mr = m.Env.PyObject_GetAttr(m, N, gw)
	a = m.M
	am = mr
	goto cS
cT:
	gy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gy {
		goto bg
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gz
	if gz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bg:
	gA = 0
	gB = Fn9500(m, bB, am)
	a = m.M
	if gA <= gB {
		goto dt
	}
	ja = am
	jb = 132
du:
	jc = 0
	aF = ja
	aG = b
	aH = e
	aI = jc
	aJ = jb
	aK = f
	aL = jc
	aM = gA
	aN = g
	goto D
dt:
	gC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gC {
		goto bh
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gD
	if gD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bh:
	if gB == 0 {
		goto dv
	}
	gE = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[147])))
	db = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[148])))
	mt = *(*int32)(unsafe.Add(a, uint32(db)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, ms, db, mt)
	a = m.M
	if a1 == 0 {
		goto dw
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gF {
		O = a1
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gF + 1
	O = a1
bi:
	mx = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[158])))
	my = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if gJ == 0 {
		goto dx
	}
	mz = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, O, gI)
	a = m.M
	bL = mz
dy:
	if bL != 0 {
		goto dz
	}
	ja = O
	jb = 133
	goto du
bj:
	q = g
	r = 133
	s = f
	goto b
j:
	i8 = m.G1
	Fn9193(m, i8+48674, bb, i8+967)
	a = m.M
	i9 = 0
	as = i9
	at = b
	au = bc
	av = bd
	aw = f
	ax = i9
	ay = g
	goto p
k:
	mX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(mX)+87)))
	if mY&8 != 0 {
		goto dA
	}
	l = e
Y:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[159])))
	hf = m.Env.PySequence_Contains(m, l, m2)
	a = m.M
	if 0 <= hf {
		goto dB
	}
	bb = 141
	bc = l
	bd = h
	goto j
Z:
	mI = m.G31
	if v == mI {
		goto bk
	}
	mJ = m.G30
	if v == mJ {
		goto bk
	}
	mK = m.G5
	if v != mK {
		goto dC
	}
bk:
	mL = m.G31
	gT = base.B2i32(v == mL)
dD:
	gU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gU {
		goto bl
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gV
	if gV != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bl:
	if gT == 0 {
		h = j
		goto k
	}
	gW = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[147])))
	de = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[148])))
	mN = *(*int32)(unsafe.Add(a, uint32(de)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, mM, de, mN)
	a = m.M
	if a3 == 0 {
		goto dE
	}
	gX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gX {
		P = a3
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gX + 1
	P = a3
bm:
	mR = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[160])))
	mS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if g1 == 0 {
		goto dF
	}
	mT = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, P, g0)
	a = m.M
	C = mT
dG:
	if C != 0 {
		goto dH
	}
	g2 = 0
	aF = P
	aG = b
	aH = e
	aI = j
	aJ = 135
	aK = f
	aL = g2
	aM = g2
	aN = g
	goto D
bn:
	bb = 134
	bc = e
	bd = j
	goto j
dv:
	dd = m.Env.PyList_New(m, int32(1))
	a = m.M
	if dd != 0 {
		goto dI
	}
	q = g
	r = 137
	s = f
	goto b
dw:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto dJ
	}
	mu = m.G11
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_GivenExceptionMatches(m, gG, mv)
	a = m.M
	if mw == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	gH = Fn9213(m, db)
	a = m.M
	if gH == 0 {
		goto bj
	}
	O = gH
	goto bi
dx:
	mA = m.Env.PyObject_GetAttr(m, O, gI)
	a = m.M
	bL = mA
	goto dy
dz:
	gK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gK {
		goto bo
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gL
	if gL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bo:
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		jd = bL
		je = 133
		goto cU
	}
	mB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(mB))) = bL
	gM = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[147])))
	dc = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[161])))
	mD = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, mC, dc, mD)
	a = m.M
	if a2 == 0 {
		goto dK
	}
	gN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gN {
		v = a2
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gN + 1
	v = a2
	goto Z
dK:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto dL
	}
	mE = m.G11
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_GivenExceptionMatches(m, gO, mF)
	a = m.M
	if mG == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	gP = Fn9213(m, dc)
	a = m.M
	if gP != 0 {
		v = gP
		goto Z
	}
	goto bn
dI:
	gQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gQ {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = gQ + 1
dM:
	mH = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	*(*int32)(unsafe.Add(a, uint32(mH))) = bB
	h = dd
	goto k
dC:
	gR = 0
	gS = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gR <= gS {
		gT = gS
		goto dD
	}
	dE = v
	dF = e
	dG = j
	dH = 134
	dI = f
	dJ = gR
	dK = 0
	dL = g
	goto bY
dE:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto bp
	}
	mO = m.G11
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_GivenExceptionMatches(m, gY, mP)
	a = m.M
	if mQ != 0 {
		goto dN
	}
	bb = 135
	bc = e
	bd = j
	goto j
bp:
	gZ = Fn9213(m, de)
	a = m.M
	if gZ != 0 {
		P = gZ
		goto bm
	}
	bb = 135
	bc = e
	bd = j
	goto j
dN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
dF:
	mU = m.Env.PyObject_GetAttr(m, P, g0)
	a = m.M
	C = mU
	goto dG
dH:
	g3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g3 {
		goto bq
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g4
	if g4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bq:
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g5 <= bM {
		goto br
	}
	if bM <= g5>>1 {
		goto br
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g6 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = g6 + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bM + 1
	mV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(mV+bM<<2))) = C
dP:
	g7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g7 {
		h = j
		goto k
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g8
	if g8 != 0 {
		h = j
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	h = j
	goto k
br:
	mW = m.Env.PyList_Append(m, j, C)
	a = m.M
	if mW != -1 {
		goto dP
	}
	be = f
	bf = g
	bg = C
	bh = j
	bi = 135
	bj = 0
	goto o
dA:
	g9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g9 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g9 + 1
dQ:
	ha = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bN = m.Env.PyObject_VectorcallMethod(m, m0, b+64, int32(-2147483646), int32(0))
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hb {
		goto bs
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hc
	if hc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bs:
	if bN == 0 {
		bb = 140
		bc = e
		bd = h
		goto j
	}
	hd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hd {
		l = bN
		goto Y
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = he
	if he != 0 {
		l = bN
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = bN
	goto Y
dB:
	if hf != 1 {
		goto dR
	}
	hg = 0
	hh = m.G5
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < hi {
		aC = hh
		aD = hg
		goto f
	}
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(hj))) = hi + 1
	as = hj
	at = b
	au = l
	av = h
	aw = f
	ax = hg
	ay = g
	goto p
f:
	as = aC
	at = b
	au = l
	av = h
	aw = f
	ax = aD
	ay = g
	goto p
dR:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		hl = df
		goto dS
	}
	hk = df + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = hk
	hl = hk
dS:
	m3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= m3 {
		goto dT
	}
	dx = hl
	dy = 0
dU:
	if 1073741823 < dx {
		goto bt
	}
	iW = dx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iW
	if iW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bt:
	iX = m.G5
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < iY {
		aC = iX
		aD = dy
		goto f
	}
	iZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iZ))) = iY + 1
	as = iZ
	at = b
	au = l
	av = h
	aw = f
	ax = dy
	ay = g
	goto p
s:
	i0 = *(*int32)(unsafe.Add(a, uint32(V)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = bO
	if bZ == 0 {
		goto aa
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < i1 {
		goto aa
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = i2
	if i2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aa:
	if o == 0 {
		goto ab
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i3 {
		goto ab
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i4
	if i4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	i5 = 0
	if p == i5 {
		goto ac
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i6 {
		goto ac
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i7
	if i7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	b3 = i5
	b4 = f
	b5 = g
	aE = h
	b6 = l
	b7 = h
	b8 = n
	b9 = k
	ca = 0
	goto B
dT:
	hm = 0
	a4 = hm
	dg = hm
dV:
	m4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(m4+dg<<2)))
	hn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hn {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hn + 1
dW:
	if a4 == 0 {
		goto ad
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ho {
		goto ad
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hp
	if hp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ad:
	hq = dg + 1
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(V)+92))
	dh = m5
dX:
	an = *(*int32)(unsafe.Add(a, uint32(dh)))
	if an == 0 {
		goto dY
	}
	m6 = m.G5
	if an != m6 {
		goto dZ
	}
dY:
	hr = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if hr != 0 {
		dh = hr
		goto dX
	}
	di = 0
	bO = di
	o = di
	p = di
d0:
	hu = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[147])))
	dk = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[148])))
	m9 = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, m8, dk, m9)
	a = m.M
	if a5 == 0 {
		goto d1
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hv {
		D = a5
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hv + 1
	D = a5
bu:
	nd = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[149])))
	ne = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if hz == 0 {
		goto d2
	}
	nf = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, D, hy)
	a = m.M
	Q = nf
d3:
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if Q == 0 {
		goto d4
	}
	if 1073741823 < bP {
		goto bv
	}
	hA = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hA
	if hA != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bv:
	nh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ni = m.G43
	if nh == ni {
		goto d5
	}
	a6 = Q
	aB = 0
	hF = -2147483646
	hG = b + 68
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	hH = 0
	bQ = Fn9203(m, a6, hG, hF, hH)
	a = m.M
	if aB == hH {
		goto ae
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hI {
		goto ae
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hJ
	if hJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ae:
	hK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hK {
		goto bw
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hL
	if hL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bw:
	if bQ != 0 {
		goto d7
	}
	n = 148
a:
	ba = *(*int32)(unsafe.Add(a, uint32(V)+88))
	nH = m.G67
	if ba == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	X = *(*int32)(unsafe.Add(a, uint32(nH)))
	if aq != X {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = 0
	bX = ba
d9:
	iN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iN {
		goto af
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iO
	if iO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
af:
	iP = *(*int32)(unsafe.Add(a, uint32(V)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = bO
	if bY == 0 {
		goto ag
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iQ {
		goto ag
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iR
	if iR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ag:
	if o == 0 {
		goto ah
	}
	iS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iS {
		goto ah
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iT
	if iT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	if p == 0 {
		goto ai
	}
	iU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iU {
		goto ai
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iV
	if iV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	nS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hq < nS {
		a4 = k
		dg = hq
		goto dV
	}
	nT = *(*int32)(unsafe.Add(a, uint32(h)))
	dx = nT
	dy = k
	goto dU
dZ:
	hs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hs {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = hs + 1
ea:
	dj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ht {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = ht + 1
eb:
	m7 = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	bO = an
	o = dj
	p = m7
	goto d0
d1:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto bx
	}
	na = m.G11
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = m.Env.PyErr_GivenExceptionMatches(m, hw, nb)
	a = m.M
	if nc != 0 {
		goto ec
	}
	n = 148
	goto a
bx:
	hx = Fn9213(m, dk)
	a = m.M
	if hx != 0 {
		D = hx
		goto bu
	}
	n = 148
	goto a
ec:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
d2:
	ng = m.Env.PyObject_GetAttr(m, D, hy)
	a = m.M
	Q = ng
	goto d3
aj:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	n = ds
	goto a
ak:
	no = m.G31
	if w == no {
		goto by
	}
	np = m.G30
	if w == np {
		goto by
	}
	nq = m.G5
	if w != nq {
		goto ed
	}
by:
	nr = m.G31
	hV = base.B2i32(w == nr)
ee:
	hW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hW {
		goto bz
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hX
	if hX != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bz:
	if hV == 0 {
		goto bA
	}
	hY = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[147])))
	do = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[148])))
	nt = *(*int32)(unsafe.Add(a, uint32(do)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, ns, do, nt)
	a = m.M
	if a8 == 0 {
		goto ef
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hZ {
		R = a8
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = hZ + 1
	R = a8
bB:
	nx = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[160])))
	ny = *(*int32)(unsafe.Add(a, uint32(R)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if h3 == 0 {
		goto eg
	}
	nz = m.T0[h3].(func(*base.Module, int32, int32) int32)(m, R, h2)
	a = m.M
	ao = nz
eh:
	if ao == 0 {
		in = R
		goto bC
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h4 {
		goto bD
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h5
	if h5 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bD:
	h6 = Fn9500(m, k, ao)
	a = m.M
	if 0 <= h6 {
		goto ei
	}
	bR = ao
	bS = 150
ej:
	il = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < il {
		n = bS
		goto a
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = im
	if im == 0 {
		dr = bR
		ds = bS
		goto aj
	}
	n = bS
	goto a
d4:
	if bP <= 1073741823 {
		goto ek
	}
	n = 148
	goto a
d5:
	dl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hB {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hB + 1
el:
	hC = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hC {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hC + 1
em:
	hD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hD {
		goto bE
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hE
	if hE != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bE:
	a6 = dl
	aB = dm
	hF = 3
	hG = b + 64
	goto d6
d7:
	hM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hM {
		goto bF
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hN
	if hN != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bF:
	hO = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[147])))
	dn = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[161])))
	nk = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, nj, dn, nk)
	a = m.M
	if a7 == 0 {
		goto en
	}
	hP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hP {
		w = a7
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = hP + 1
	w = a7
	goto ak
en:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto bG
	}
	nl = m.G11
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_GivenExceptionMatches(m, hQ, nm)
	a = m.M
	if nn != 0 {
		goto eo
	}
	n = 150
	goto a
bG:
	hR = Fn9213(m, dn)
	a = m.M
	if hR != 0 {
		w = hR
		goto ak
	}
	n = 150
	goto a
eo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bG
ek:
	hS = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hS
	hT = 148
	if hS != 0 {
		n = hT
		goto a
	}
	dr = D
	ds = hT
	goto aj
bH:
	iF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iF {
		n = bV
		goto a
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iG
	if iG != 0 {
		n = bV
		goto a
	}
	dr = bU
	ds = bV
	goto aj
l:
	iy = *(*int32)(unsafe.Add(a, uint32(V)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bO
	if bT == 0 {
		goto al
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iz {
		goto al
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iA
	if iA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
al:
	if o == 0 {
		goto am
	}
	iB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iB {
		goto am
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iC
	if iC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	if p == 0 {
		aC = W
		aD = k
		goto f
	}
	iD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iD {
		aC = W
		aD = k
		goto f
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iE
	if iE != 0 {
		aC = W
		aD = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aC = W
	aD = k
	goto f
bI:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	W = ix
	goto l
bA:
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a9 != 0 {
		goto ep
	}
	n = 153
	goto a
bC:
	bU = in
	bV = 150
	goto bH
ed:
	hU = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if hU < 0 {
		in = w
		goto bC
	}
	hV = hU
	goto ee
ef:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 == 0 {
		goto bJ
	}
	nu = m.G11
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = m.Env.PyErr_GivenExceptionMatches(m, h0, nv)
	a = m.M
	if nw != 0 {
		goto eq
	}
	n = 150
	goto a
bJ:
	h1 = Fn9213(m, do)
	a = m.M
	if h1 != 0 {
		R = h1
		goto bB
	}
	n = 150
	goto a
eq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
eg:
	nA = m.Env.PyObject_GetAttr(m, R, h2)
	a = m.M
	ao = nA
	goto eh
ei:
	h7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h7 {
		goto bK
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = h8
	if h8 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bK:
	if h6 == 0 {
		goto bA
	}
	ap = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ap == 0 {
		n = 151
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h9 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = h9 + 1
er:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = l
	ia = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ia {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ia + 1
es:
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = g
	ib = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ib {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ib + 1
et:
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = A
	ic = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ic {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ic + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = z
	S = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if S == 0 {
		bR = ap
		bS = 151
		goto ej
	}
	id = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < id {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = id + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = k
	ie = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ie {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ie + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = U
	ig = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ig {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ig + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = f
	nB = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[157])))
	ih = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ih {
		ii = dp
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = ih + 1
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[157])))
	ii = nD
ey:
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ij {
		W = S
		goto l
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ik
	if ik != 0 {
		W = S
		goto l
	}
	ix = S
	goto bI
ep:
	io = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < io {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = io + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = l
	ip = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ip {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ip + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = g
	T = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if T == 0 {
		bU = a9
		bV = 153
		goto bH
	}
	iq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iq {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iq + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = k
	ir = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ir {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ir + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = U
	is = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < is {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = is + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = f
	nE = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[157])))
	it = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < it {
		iu = dq
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = it + 1
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[157])))
	iu = nG
eE:
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iv {
		W = T
		goto l
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iw
	if iw != 0 {
		W = T
		goto l
	}
	ix = T
	goto bI
d8:
	nI = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(nI)+84))
	if iH&67108864 == 0 {
		goto eF
	}
	nJ = Fn9211(m, aq, X)
	a = m.M
	dw = nJ
bL:
	if dw == 0 {
		goto s
	}
	nR = *(*int32)(unsafe.Add(a, uint32(V)+88))
	bW = nR
bM:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = iM
	if bW == iM {
		goto af
	}
	bX = bW
	goto d9
eF:
	nK = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+84))
	if -1 < nL {
		goto t
	}
	if -1 < iH {
		goto t
	}
	nM = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if nM&1073741824 == 0 {
		goto t
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if nN&64 == 0 {
		goto t
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if dt == 0 {
		goto eG
	}
	iI = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if iI < 1 {
		goto s
	}
	du = dt + 16
	iJ = iI
eH:
	nO = *(*int32)(unsafe.Add(a, uint32(du)))
	if nO == X {
		bW = ba
		goto bM
	}
	iK = iJ + -1
	if iK == 0 {
		goto s
	}
	du = du + 4
	iJ = iK
	goto eH
t:
	nQ = m.Env.PyErr_GivenExceptionMatches(m, aq, X)
	a = m.M
	dw = nQ
	goto bL
eG:
	dv = aq
eI:
	if dv == 0 {
		goto eJ
	}
	iL = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if iL != X {
		dv = iL
		goto eI
	}
	bW = ba
	goto bM
eJ:
	nP = m.G14
	dw = base.B2i32(X == nP)
	goto bL
}
func Fn13685(m *base.Module, l0 int32) int32 {
	a := m.M
	var iq, d, ir, cz, is, it, iu, cA, cB, bD, b2, cC, cD, cE, cF, cG int32
	var cH, b3, iv, iw, ix, iy, b4, b5, cI, iz, cJ, b6, iA, cK, iB, cL int32
	var cM, cN, cO, cP, cQ, cR, b7, z, a1, cS, cT, b8, iC, iD, aI, bE int32
	var al, iE, iF, cU, cV, iG, cW, cX, b9, a2, iH, iI, ca, bF, cb, cc int32
	var bG, bH, cd, ce, bI, cf, iJ, iK, cY, cZ, bJ, iL, bK, c0, c1, iM int32
	var c2, c3, cg, bL, c4, c5, c6, ch, ci, c7, c8, c9, da, db, cj, iN int32
	var iO, iP, dc, dd, iQ, a3, a4, de, df, dg, dh, di, iR, dj, iS, iT int32
	var iU, iV, dk, a5, dl, dm, dn, do, iW, iX, dp, iY, iZ, i0, i1, ck int32
	var i2, i3, i4, i5, cl, i6, i7, dq, i8, i9, ja, jb, jc, jd, je, K int32
	var jf, jg, bM, aJ, dr, ds, jh, ji, jj, dt, du, a6, jk, jl, aK, dv int32
	var jm, jn, jo, dw, dx, a7, jp, jq, aL, dy, jr, js, jt, dz, dA, bN int32
	var ju, jv, cm, jw, v, bO, dB, dC, dD, L, dE, aM, dF, jx, jy, jz int32
	var dG, dH, aN, dI, jA, jB, jC, dJ, dK, aO, dL, jD, jE, jF, dM, dN int32
	var aP, dO, jG, jH, jI, dP, dQ, dR, dS, a8, jJ, jK, jL, jM, w, bP int32
	var dT, dU, dV, am, jN, aQ, dW, dX, jO, jP, jQ, dY, dZ, aR, d0, jR int32
	var jS, jT, d1, d2, aS, d3, jU, jV, jW, d4, d5, aT, d6, jX, jY, jZ int32
	var d7, d8, d9, ea, B, j0, j1, j2, j3, j4, j5, j6, j7, aU, eb, ec int32
	var j8, j9, ka, ed, ee, kb, bQ, ef, eg, kc, kd, C, eh, ke, kf, ei int32
	var kg, kh, ki, kj, bR, ej, kk, kl, km, ek, el, kn, ko, aV, em, u int32
	var en, eo, ep, t, eq, er, es, y, et, a9, cn, eu, kp, kq, s, ev int32
	var kr, ks, ew, ex, ey, A, ez, ba, kt, ku, kv, kw, D, kx, ky, kz int32
	var kA, kB, eA, kC, kD, eB, eC, eD, eE, bb, kE, kF, kG, kH, E, kI int32
	var kJ, kK, kL, kM, eF, kN, kO, eG, eH, eI, kP, kQ, N, kR, eJ, eK int32
	var eL, eM, kS, kT, kU, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bc, kV int32
	var kW, kX, kY, an, kZ, eW, k0, k1, k2, eX, eY, eZ, bd, k3, k4, k5 int32
	var k6, ao, k7, e0, k8, k9, la, e1, e2, e3, be, lb, lc, ld, le, ap int32
	var lf, e4, lg, lh, li, e5, e6, e7, bf, lj, lk, ll, lm, aq, ln, e8 int32
	var lo, lp, lq, e9, fa, lr, ls, O, lt, fb, lu, fc, lv, lw, aW, fd int32
	var fe, aX, ff, fg, fh, fi, lx, ly, lz, fj, fk, co, bS, lA, fl, lB int32
	var lC, b, fm, c, n, fn, lD, lE, P, lF, fo, lG, fp, lH, lI, ar int32
	var fq, fr, fs, lJ, lK, lL, ft, fu, fv, lM, lN, Q, lO, fw, lP, fx int32
	var lQ, lR, as, fy, fz, fA, lS, lT, lU, fB, fC, fD, lV, lW, R, lX int32
	var fE, lY, fF, lZ, l1, at, fG, fH, fI, l2, l3, l4, fJ, fK, fL, l5 int32
	var l6, S, l7, fM, l8, fN, l9, ma, au, fO, fP, fQ, mb, mc, md, fR int32
	var fS, fT, me, mf, T, mg, fU, mh, fV, mi, mj, av, fW, fX, fY, mk int32
	var ml, mm, fZ, f0, f1, mn, mo, U, mp, f2, mq, f3, mr, ms, aw, f4 int32
	var f5, f6, mt, mu, mv, f7, f8, mw, mx, my, f9, mz, mA, ga, gb, gc int32
	var gd, bg, mB, mC, mD, mE, F, mF, mG, mH, cp, ge, gf, mI, mJ, mK int32
	var gg, gh, gi, bh, mL, mM, mN, mO, V, mP, mQ, mR, mS, gj, mT, mU int32
	var gk, gl, gm, gn, gp, bi, mV, mW, mX, mY, W, mZ, m0, m1, m2, gq int32
	var m3, m4, gr, gs, gt, gu, gv, bj, m5, m6, m7, m8, X, m9, na, nb int32
	var nc, gw, nd, ne, gx, gy, gz, gA, gB, bk, nf, ng, nh, ni, Y, nj int32
	var nk, nl, nm, gC, nn, no, gD, gE, gF, gG, gH, bl, np, nq, nr, ns int32
	var x, nt, bm, nu, nv, gI, nw, nx, gJ, ny, nz, nA, Z, nB, gK, nC int32
	var gL, nD, nE, cq, gM, gN, nF, nG, nH, nI, nJ, gO, nK, nL, gP, gQ int32
	var gR, gS, gT, bn, nM, nN, nO, nP, aY, nQ, cr, nR, nS, ax, gU, gV int32
	var nT, nU, nV, gW, nW, nX, gX, gY, gZ, g0, g1, bo, nY, nZ, n0, n1 int32
	var aZ, n2, cs, n3, n4, ay, g2, g3, n5, n6, n7, g4, n8, n9, g5, g6 int32
	var g7, g8, g9, bp, oa, ob, oc, od, aa, oe, of, og, oh, ha, oi, oj int32
	var hb, hc, hd, he, hf, bq, ok, ol, om, on, ab, oo, op, oq, or, hg int32
	var os, ot, hh, hi, hj, hk, hl, br, ou, ov, ow, ox, G, oy, oz, ct int32
	var hm, oA, oB, oC, hn, oD, oE, ho, hp, hq, hr, hs, bs, oF, oG, oH int32
	var oI, ac, oJ, oK, oL, oM, ht, oN, oO, hu, hv, hw, hx, hy, bt, oP int32
	var oQ, oR, oS, ad, oT, oU, oV, oW, hz, oX, oY, hA, hB, hC, hD, hE int32
	var bu, oZ, o0, o1, o2, ae, o3, o4, o5, o6, hF, o7, o8, hG, hH, hI int32
	var hJ, hK, bv, o9, pa, pb, pc, af, pd, pe, pf, pg, hL, ph, pi, hM int32
	var hN, hO, hP, hQ, pj, pk, pl, ag, pm, hR, hS, hT, hU, pn, po, pp int32
	var hV, hW, hX, hY, hZ, a0, h0, h1, pq, pr, ps, h2, h3, az, aA, aB int32
	var aC, aD, aE, aF, ah, ai, aj, ak, h4, H, I, J, cu, e, f, g int32
	var h, i, j, h5, h6, bT, bU, bV, bW, bX, h7, h8, bw, bx, by, bz int32
	var o, p, q, r, h9, ia, bA, bB, bC, bY, bZ, b0, ib, ic, aG, aH int32
	var id, ie, ig, pt, pu, pv, cv, cw, ih, ii, ij, ik, k, l, pw, il int32
	var px, py, cx, im, b1, pz, in, io, pA, pB, pC, pD, pE, pF, ip, cy int32
	var pG, pH, pI, pJ, pK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iz, kj, kx, ky, kI, kJ, kR, kZ, k7, lf, ln, mF, mG, mP, mZ, m9
	_, _, _, _, _, _, _, _, _, _, _, _ = nj, nt, nQ, n2, oe, oo, oy, oJ, oT, o3, pd, pm
	iq = m.G0
	d = iq - 272
	m.G0 = d
	ir = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[164])))
	if cz == 0 {
		goto aM
	}
	if cz != l0 {
		goto aN
	}
	cy = 0
o:
	m.G0 = d + 272
	return cy
aM:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cA + 1
aO:
	cB = m.G1
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[164]))) = l0
	bD = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[165]))) = bD
	b2 = 0
	if bD != 0 {
		goto aP
	}
	k = b2
	l = 1
b:
	pw = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[164])))
	if il == 0 {
		goto aQ
	}
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[165])))
	if k^1|base.B2i32(py == 0) != 0 {
		b1 = il
		goto aR
	}
	cx = m.G1
	Fn13705(m, cx+24048, l, cx+2899)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[164])))
	if im == 0 {
		goto e
	}
	b1 = im
aR:
	pz = m.G1
	*(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[164]))) = 0
	in = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < in {
		goto e
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = io
	if io != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
e:
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[164])))
	if pF != 0 {
		goto aS
	}
	ip = -1
aT:
	cy = ip
	goto o
aN:
	is = m.G1
	it = m.G6
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	m.Env.PyErr_SetString(m, iu, is+120008)
	a = m.M
	cy = -1
	goto o
aP:
	cC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cC {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cC + 1
aU:
	cD = m.G1
	cE = m.Env.PyImport_AddModuleRef(m, cD+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[166]))) = cE
	if cE == 0 {
		k = b2
		l = 1
		goto b
	}
	cF = m.G1
	cG = m.Env.PyImport_AddModuleRef(m, cF+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[167]))) = cG
	if cG == 0 {
		k = b2
		l = 1
		goto b
	}
	cH = 0
	b3 = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[164])))
	iw = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[166])))
	ix = m.Env.PyObject_SetAttrString(m, iv, b3+106005, iw)
	a = m.M
	if !(cH <= ix) {
		k = cH
		l = 1
		goto b
	}
	iy = m.G7
	b4 = *(*int32)(unsafe.Add(a, uint32(iy)))
	if b4&-65536 == 51314688 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = int32(uint32(b4) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+52))) = int32(uint32(b4)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 64424509443
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = b5 + 24053
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b5 + 61814
	cI = d + 64
	iz = m.Env.PyOS_snprintf(m, cI, int32(200), b5+92658, d+32)
	a = m.M
	cJ = 1
	b6 = 0
	iA = m.Env.PyErr_WarnEx(m, b6, cI, cJ)
	a = m.M
	if iA < b6 {
		k = b6
		l = cJ
		goto b
	}
aV:
	cK = 0
	iB = m.G1
	cL = m.Env.PyTuple_New(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[168]))) = cL
	if cL == 0 {
		k = cK
		l = 1
		goto b
	}
	cM = 0
	cN = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, cN+125401, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[169]))) = cO
	if cO == 0 {
		k = cM
		l = 1
		goto b
	}
	cP = 0
	cQ = m.G1
	cR = m.Env.PyUnicode_FromStringAndSize(m, cQ+125401, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[170]))) = cR
	if cR == 0 {
		k = cP
		l = 1
		goto b
	}
	b7 = 0
	z = m.Env.PyBytes_FromStringAndSize(m, b7, int32(2855))
	a = m.M
	if z == b7 {
		k = b7
		l = 1
		goto b
	}
	a1 = z + 16
	cS = 0
	cT = cS
	b8 = cS
aW:
	iC = m.G1
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(iC+625536+b8))))
	aI = cT
	bE = iD | 65280
	al = b8 + 1
aX:
	if bE&1 == 0 {
		goto aY
	}
	iE = m.G1
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE+625536+al))))
	*(*uint8)(unsafe.Add(a, uint32(a1+aI))) = uint8(iF)
	cU = 1
	bG = aI + cU
	bH = al + cU
aZ:
	if 2855 <= uint32(bG) {
		goto a0
	}
	if bE&512 == 0 {
		cT = bG
		b8 = bH
		goto aW
	}
	aI = bG
	bE = int32(uint32(bE) >> 1)
	al = bH
	goto aX
a0:
	if bH != 2042 {
		goto a1
	}
	cd = 0
	ce = cd
	bI = cd
	cf = cd
a2:
	iJ = m.G1
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(iJ+624880+bI))))
	cY = iK & 511
	cZ = 0
	bJ = m.Env.PyUnicode_DecodeUTF8(m, a1+ce, cY, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bJ
	if bJ == cZ {
		bK = bJ
		goto p
	}
	if uint32(cf) < 21 {
		bK = bJ
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, d+64)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bK = iL
p:
	if bK != 0 {
		goto a3
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c0 {
		goto k
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c1
	if c1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	k = 0
	l = 1
	goto b
aY:
	cV = al + 2
	iG = m.G1
	cW = iG + 625536 + al
	cX = int32(*(*int8)(unsafe.Add(a, uint32(cW))))
	b9 = cX & 255
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cW+1))))
	if cX <= -1 {
		goto a4
	}
	ca = cV
	bF = a2
	cb = b9
q:
	cc = bF + 3
	if cc == 0 {
		goto a5
	}
	base.MemoryCopy(m, a1+aI, a1+(aI-(cb+bF))+-3, cc)
a5:
	bG = cc + aI
	bH = ca
	goto aZ
a4:
	if !(base.I32_extend8_s(a2) < 0) {
		ca = cV
		bF = a2 & 31
		cb = a2<<2&384 + b9
		goto q
	}
	iH = m.G1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH+625536+al+2))))
	ca = al + 3
	bF = iI
	cb = a2<<7&16256 + b9
	goto q
r:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = ij
	l = ik
	goto b
a1:
	pt = m.G1
	pu = m.G6
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	m.Env.PyErr_SetString(m, pv, pt+90949)
	a = m.M
	cv = 1
	cw = 0
	ih = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ih {
		k = cw
		l = cv
		goto b
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ii
	if ii != 0 {
		k = cw
		l = cv
		goto b
	}
	ij = cw
	ik = cv
	goto r
a6:
	cg = c2
	bL = -84
a7:
	c4 = m.G1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4+625440+bL+84))))
	c6 = m.Env.PyBytes_FromStringAndSize(m, a1+cg, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4+1017028+bL+856))) = c6
	if c6 != 0 {
		goto a8
	}
	ch = 1
	ci = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c7 {
		k = ci
		l = ch
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c8
	if c8 == 0 {
		ij = ci
		ik = ch
		goto r
	}
	k = ci
	l = ch
	goto b
a3:
	iM = m.G1
	*(*int32)(unsafe.Add(a, uint32(iM+1017028+bI+212))) = bK
	c2 = ce + cY
	c3 = cf + 1
	if c3 != 140 {
		ce = c2
		bI = bI + 4
		cf = c3
		goto a2
	}
	goto a6
a9:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	cj = 212
ba:
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN+1017028+cj)))
	iP = m.Env.PyObject_Hash(m, iO)
	a = m.M
	if iP == -1 {
		goto k
	}
	dc = cj + 4
	if dc != 856 {
		cj = dc
		goto ba
	}
	dd = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dd == 0 {
		goto j
	}
	iQ = m.G1
	a3 = m.Env.PyUnicode_FromStringAndSize(m, iQ+114226, int32(9))
	a = m.M
	if a3 == 0 {
		goto j
	}
	a4 = m.Env.PyObject_GetItem(m, dd, a3)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	if a4 == 0 {
		goto j
	}
	dg = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dh {
		goto u
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = di
	if di != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	if dg == -1 {
		goto j
	}
	iR = m.G1
	*(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[171]))) = dg
bb:
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU != 0 {
		goto d
	}
	iV = m.G8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iV
	dk = 1
	a5 = m.Env.PyTuple_Pack(m, dk, d+16)
	a = m.M
	if a5 == 0 {
		goto bc
	}
	dl = m.G1
	dm = Fn13686(m, 0, dl+896256, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[172]))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dn {
		dp = dm
		goto bd
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = do
	if do != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
be:
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[172])))
	dp = iX
bd:
	if dp != 0 {
		goto v
	}
bc:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto v
	}
	k = dk
	l = 1
	goto b
a8:
	c9 = bL + 4
	if c9 != 0 {
		cg = cg + c5
		bL = c9
		goto a7
	}
	goto a9
j:
	dj = 1
	iS = m.G1
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[171]))) = dj
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == 0 {
		goto bb
	}
	k = dj
	l = 1
	goto b
d:
	ig = 1
	k = ig
	l = ig
	goto b
v:
	iZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iZ != 0 {
		goto d
	}
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[173])))
	if i1 == 0 {
		goto bf
	}
	ck = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[164])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[174])))
	i4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[175])))
	i5 = m.Env.PyObject_SetAttr(m, i2, i3, i4)
	a = m.M
	if i5 < 0 {
		goto d
	}
bf:
	cl = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cl == 0 {
		goto d
	}
	i6 = m.G1
	i7 = m.Env.PyDict_GetItemString(m, cl, i6+24053)
	a = m.M
	if i7 != 0 {
		goto bg
	}
	dq = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[164])))
	i9 = m.Env.PyDict_SetItemString(m, cl, dq+24053, i8)
	a = m.M
	if i9 < 0 {
		goto d
	}
bg:
	ja = Fn13687(m)
	a = m.M
	if ja < 0 {
		goto d
	}
	jb = Fn13688(m)
	a = m.M
	if jb < 0 {
		goto d
	}
	jc = Fn13689(m)
	a = m.M
	if jc < 0 {
		goto d
	}
	jd = Fn13690(m)
	a = m.M
	if jd < 0 {
		goto d
	}
	je = Fn13691(m)
	a = m.M
	if je < 0 {
		goto d
	}
	K = 1
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[176])))
	bM = 0
	aJ = Fn13692(m, jg, bM, bM, bM, bM)
	a = m.M
	if aJ == 0 {
		k = K
		l = 3
		goto b
	}
	dr = 0
	ds = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[165])))
	ji = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[176])))
	jj = m.Env.PyDict_SetItem(m, jh, ji, aJ)
	a = m.M
	if dr <= jj {
		goto bh
	}
	H = aJ
	I = 3
	J = dr
f:
	cu = 0
	e = H
	f = I
	g = J
	h = cu
	i = cu
	j = cu
a:
	h5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h5 {
		goto w
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h6
	if h6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if h == 0 {
		bw = f
		bx = g
		by = i
		bz = j
		goto l
	}
	bT = f
	bU = g
	bV = h
	bW = i
	bX = j
bi:
	h7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h7 {
		bw = bT
		bx = bU
		by = bW
		bz = bX
		goto l
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h8
	if h8 != 0 {
		bw = bT
		bx = bU
		by = bW
		bz = bX
		goto l
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	bw = bT
	bx = bU
	by = bW
	bz = bX
l:
	if by == 0 {
		bA = bw
		bB = bx
		bC = bz
		goto m
	}
	o = bw
	p = bx
	q = by
	r = bz
c:
	h9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h9 {
		bA = o
		bB = p
		bC = r
		goto m
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ia
	if ia != 0 {
		bA = o
		bB = p
		bC = r
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bA = o
	bB = p
	bC = r
m:
	if bC == 0 {
		aG = bA
		aH = bB
		goto n
	}
	bY = bA
	bZ = bB
	b0 = bC
bj:
	ib = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ib {
		aG = bY
		aH = bZ
		goto n
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ic
	if ic != 0 {
		aG = bY
		aH = bZ
		goto n
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aG = bY
	aH = bZ
n:
	if aH == 0 {
		k = K
		l = aG
		goto b
	}
	id = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < id {
		k = K
		l = aG
		goto b
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ie
	if ie != 0 {
		k = K
		l = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	k = K
	l = aG
	goto b
bh:
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dt {
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du
	if du != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	a6 = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[177])))
	aK = Fn13692(m, jl, a6, a6, a6, a6)
	a = m.M
	if aK == 0 {
		k = K
		l = 4
		goto b
	}
	dv = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[165])))
	jn = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[177])))
	jo = m.Env.PyDict_SetItem(m, jm, jn, aK)
	a = m.M
	if !(0 <= jo) {
		H = aK
		I = 4
		J = a6
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dw {
		goto y
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dx
	if dx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	a7 = 0
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[178])))
	aL = Fn13692(m, jq, a7, a7, a7, a7)
	a = m.M
	if aL == 0 {
		k = K
		l = 5
		goto b
	}
	dy = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[165])))
	js = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[178])))
	jt = m.Env.PyDict_SetItem(m, jr, js, aL)
	a = m.M
	if !(0 <= jt) {
		H = aL
		I = 5
		J = a7
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dz {
		goto z
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dA
	if dA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
z:
	bN = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ju
	pG = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = pG
	jv = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = jv
	cm = 0
	jw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[178])))
	v = Fn13692(m, jw, d+64, 4, cm, cm)
	a = m.M
	if v == 0 {
		k = K
		l = 8
		goto b
	}
	bO = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[181])))
	dC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[182])))
	dD = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[180])))
	L = 8
	dE = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[179])))
	aM = Fn13693(m, v, dE)
	a = m.M
	if aM == 0 {
		H = v
		I = L
		J = cm
		goto f
	}
	dF = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[165])))
	jz = m.Env.PyDict_SetItem(m, jy, dE, aM)
	a = m.M
	if jz < dF {
		ah = v
		ai = L
		aj = dF
		ak = aM
		goto g
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dG {
		goto A
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dH
	if dH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	aN = Fn13693(m, v, dD)
	a = m.M
	if aN == 0 {
		aE = v
		aF = L
		goto h
	}
	dI = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[165])))
	jC = m.Env.PyDict_SetItem(m, jB, dD, aN)
	a = m.M
	if jC < dI {
		ah = v
		ai = L
		aj = dI
		ak = aN
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
B:
	aO = Fn13693(m, v, dC)
	a = m.M
	if aO == 0 {
		aE = v
		aF = L
		goto h
	}
	dL = 0
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[165])))
	jF = m.Env.PyDict_SetItem(m, jE, dC, aO)
	a = m.M
	if jF < dL {
		ah = v
		ai = L
		aj = dL
		ak = aO
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
C:
	aP = Fn13693(m, v, dB)
	a = m.M
	if aP == 0 {
		aE = v
		aF = L
		goto h
	}
	dO = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[165])))
	jI = m.Env.PyDict_SetItem(m, jH, dB, aP)
	a = m.M
	if jI < dO {
		ah = v
		ai = L
		aj = dO
		ak = aP
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dP {
		goto D
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dQ
	if dQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
D:
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dR {
		goto E
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dS
	if dS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	a8 = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = jK
	pH = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = pH
	jL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[186])))
	jM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[187])))
	w = Fn13692(m, jL, d+64, 4, jM, 1)
	a = m.M
	if w != 0 {
		goto bk
	}
	k = 1
	l = 12
	goto b
g:
	h4 = 0
	e = ah
	f = ai
	g = aj
	h = ak
	i = h4
	j = h4
	goto a
h:
	H = aE
	I = aF
	J = 0
	goto f
bk:
	bP = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[188])))
	dU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[185])))
	dV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[184])))
	am = 12
	jN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[183])))
	aQ = Fn13693(m, w, jN)
	a = m.M
	if aQ == 0 {
		aE = w
		aF = am
		goto h
	}
	dW = 0
	dX = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[165])))
	jP = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[189])))
	jQ = m.Env.PyDict_SetItem(m, jO, jP, aQ)
	a = m.M
	if !(dW <= jQ) {
		ah = w
		ai = 13
		aj = dW
		ak = aQ
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dY {
		goto F
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dZ
	if dZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
F:
	aR = Fn13693(m, w, dV)
	a = m.M
	if aR == 0 {
		aE = w
		aF = am
		goto h
	}
	d0 = 0
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[165])))
	jT = m.Env.PyDict_SetItem(m, jS, dV, aR)
	a = m.M
	if jT < d0 {
		ah = w
		ai = am
		aj = d0
		ak = aR
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d2
	if d2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	aS = Fn13693(m, w, dU)
	a = m.M
	if aS == 0 {
		aE = w
		aF = am
		goto h
	}
	d3 = 0
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[165])))
	jW = m.Env.PyDict_SetItem(m, jV, dU, aS)
	a = m.M
	if jW < d3 {
		ah = w
		ai = am
		aj = d3
		ak = aS
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d4 {
		goto H
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d5
	if d5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	aT = Fn13693(m, w, dT)
	a = m.M
	if aT == 0 {
		aE = w
		aF = am
		goto h
	}
	d6 = 0
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[165])))
	jZ = m.Env.PyDict_SetItem(m, jY, dT, aT)
	a = m.M
	if jZ < d6 {
		ah = w
		ai = am
		aj = d6
		ak = aT
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d7 {
		goto I
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d8
	if d8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
I:
	d9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d9 {
		goto J
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ea
	if ea != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	B = m.G1
	pI = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = pI
	j0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = j3
	pJ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = pJ
	j4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = j7
	pK = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = pK
	aU = Fn13694(m, d+64, 14)
	a = m.M
	if aU == 0 {
		k = 1
		l = 18
		goto b
	}
	eb = 0
	ec = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[165])))
	j9 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[194])))
	ka = m.Env.PyDict_SetItem(m, j8, j9, aU)
	a = m.M
	if !(eb <= ka) {
		H = aU
		I = 18
		J = eb
		goto f
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ed {
		goto K
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ee
	if ee != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
K:
	kb = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[195])))
	ef = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ef {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ef + 1
bl:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eg
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bQ
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[196])))
	C = m.Env.PyObject_VectorcallMethod(m, kd, d+64, int32(-2147483647), eg)
	a = m.M
	Fn13684(m, bQ)
	a = m.M
	if C == 0 {
		k = 1
		l = 33
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ke = m.G17
	if eh == ke {
		goto bm
	}
	kf = m.G5
	if C != kf {
		ei = m.G1
		kg = *(*int32)(unsafe.Add(a, uint32(eh)+12))
		*(*int32)(unsafe.Add(a, uint32(d))) = ei + 30862
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = kg
		kh = m.G10
		ki = *(*int32)(unsafe.Add(a, uint32(kh)))
		kj = m.Env.PyErr_Format(m, ki, ei+30561, d)
		a = m.M
		H = C
		I = 33
		J = 0
		goto f
	}
bm:
	bR = 0
	ej = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[165])))
	kl = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[197])))
	km = m.Env.PyDict_SetItem(m, kk, kl, C)
	a = m.M
	if !(bR <= km) {
		H = C
		I = 27
		J = bR
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ek {
		goto L
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = el
	if el != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[179])))
	aV = Fn13695(m, ko)
	a = m.M
	if aV == 0 {
		k = 1
		l = 35
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aV
	em = 35
	u = m.Env.PyTuple_FromArray(m, d+64, int32(1))
	a = m.M
	if u == 0 {
		H = aV
		I = em
		J = bR
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < en {
		goto M
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eo
	if eo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
M:
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ep + 1
bn:
	t = Fn13696(m, u)
	a = m.M
	if t == 0 {
		eq = 0
		e = u
		f = em
		g = bR
		h = u
		i = eq
		j = eq
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < er {
		goto N
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = es
	if es != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	y = Fn13697(m, t)
	a = m.M
	if y == 0 {
		et = 0
		bT = 35
		bU = et
		bV = u
		bW = t
		bX = et
		goto bi
	}
	a9 = 35
	cn = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[193])))
	kp = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[198])))
	kq = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[199])))
	s = Fn13698(m, y, t, eu, eu, kp, kq)
	a = m.M
	if s != 0 {
		goto bo
	}
	az = y
	aA = a9
	aB = 0
	aC = u
	aD = t
i:
	e = az
	f = aA
	g = aB
	h = aC
	i = aD
	j = 0
	goto a
bo:
	if t == u {
		goto bp
	}
	ev = 0
	kr = m.G1
	ks = m.Env.PyDict_SetItemString(m, s, kr+106098, u)
	a = m.M
	if ks < ev {
		e = y
		f = a9
		g = ev
		h = u
		i = t
		j = s
		goto a
	}
bp:
	ew = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ew {
		goto O
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ex
	if ex != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	ey = 0
	A = m.Env.PyList_New(m, ey)
	a = m.M
	if A == 0 {
		e = y
		f = a9
		g = ey
		h = 0
		i = t
		j = s
		goto a
	}
	ez = 0
	ba = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[200])))
	ku = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[198])))
	kv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[165])))
	kw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[201])))
	D = Fn13699(m, ba+895920, ez, kt, ku, kv, kw)
	a = m.M
	if D == 0 {
		e = y
		f = 41
		g = ez
		h = A
		i = t
		j = s
		goto a
	}
	kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	ky = m.Env.PyList_Append(m, A, D)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kA = m.G9
	kB = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[202])))
	if kz != kA {
		goto bq
	}
	kC = m.Env.PyDict_SetItem(m, s, eA, D)
	a = m.M
	eB = kC
br:
	if 0 <= eB {
		goto bs
	}
	e = y
	f = 41
	g = D
	h = A
	i = t
	j = s
	goto a
bq:
	kD = m.Env.PyObject_SetItem(m, s, eA, D)
	a = m.M
	eB = kD
	goto br
bs:
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		goto P
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eD
	if eD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	eE = 0
	bb = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[203])))
	kF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[198])))
	kG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[165])))
	kH = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[204])))
	E = Fn13699(m, bb+895936, eE, kE, kF, kG, kH)
	a = m.M
	if E == 0 {
		e = y
		f = 51
		g = eE
		h = A
		i = t
		j = s
		goto a
	}
	kI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	kJ = m.Env.PyList_Append(m, A, E)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kL = m.G9
	kM = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[205])))
	if kK != kL {
		goto bt
	}
	kN = m.Env.PyDict_SetItem(m, s, eF, E)
	a = m.M
	eG = kN
bu:
	if 0 <= eG {
		goto bv
	}
	e = y
	f = 51
	g = E
	h = A
	i = t
	j = s
	goto a
bt:
	kO = m.Env.PyObject_SetItem(m, s, eF, E)
	a = m.M
	eG = kO
	goto bu
bv:
	eH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eH {
		goto Q
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eI
	if eI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[193])))
	N = Fn13700(m, y, kQ, t, s)
	a = m.M
	if N == 0 {
		e = y
		f = a9
		g = 0
		h = A
		i = t
		j = s
		goto a
	}
	kR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	Fn13701(m, A, N)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eJ {
		goto R
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eK
	if eK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	eL = 0
	eM = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[165])))
	kT = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[193])))
	kU = m.Env.PyDict_SetItem(m, kS, kT, N)
	a = m.M
	if kU < eL {
		e = y
		f = a9
		g = N
		h = eL
		i = t
		j = s
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto S
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	eP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eP {
		goto T
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eQ
	if eQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	eR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eR {
		goto U
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eS
	if eS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eT {
		goto V
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eU
	if eU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	eV = 0
	bc = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[183])))
	kW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[198])))
	kX = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[165])))
	kY = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[206])))
	an = Fn13699(m, bc+895952, eV, kV, kW, kX, kY)
	a = m.M
	if an == 0 {
		k = 1
		l = 63
		goto b
	}
	kZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	eW = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[165])))
	k1 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[183])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, an)
	a = m.M
	if !(0 <= k2) {
		o = 63
		p = eV
		q = an
		r = 0
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eX {
		goto W
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eY
	if eY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	eZ = 0
	bd = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[191])))
	k4 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[198])))
	k5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[165])))
	k6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[207])))
	ao = Fn13699(m, bd+895968, eZ, k3, k4, k5, k6)
	a = m.M
	if ao == 0 {
		k = 1
		l = 69
		goto b
	}
	k7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	e0 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[165])))
	k9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[191])))
	la = m.Env.PyDict_SetItem(m, k8, k9, ao)
	a = m.M
	if !(0 <= la) {
		o = 69
		p = eZ
		q = ao
		r = 0
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e1 {
		goto X
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e2
	if e2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
X:
	e3 = 0
	be = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[190])))
	lc = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[198])))
	ld = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[165])))
	le = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[208])))
	ap = Fn13699(m, be+895984, e3, lb, lc, ld, le)
	a = m.M
	if ap == 0 {
		k = 1
		l = 81
		goto b
	}
	lf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	e4 = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[165])))
	lh = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[190])))
	li = m.Env.PyDict_SetItem(m, lg, lh, ap)
	a = m.M
	if !(0 <= li) {
		o = 81
		p = e3
		q = ap
		r = 0
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e5 {
		goto Y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e6
	if e6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Y:
	e7 = 0
	bf = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[209])))
	lk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[198])))
	ll = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[165])))
	lm = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[210])))
	aq = Fn13699(m, bf+896000, e7, lj, lk, ll, lm)
	a = m.M
	if aq == 0 {
		k = 1
		l = 87
		goto b
	}
	ln = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	e8 = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[165])))
	lp = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[209])))
	lq = m.Env.PyDict_SetItem(m, lo, lp, aq)
	a = m.M
	if !(0 <= lq) {
		o = 87
		p = e7
		q = aq
		r = 0
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e9 {
		goto Z
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fa
	if fa != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Z:
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[177])))
	O = Fn13695(m, ls)
	a = m.M
	if O == 0 {
		goto aa
	}
	lt = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[211])))
	lu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if fc == 0 {
		goto bw
	}
	lv = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, O, fb)
	a = m.M
	aW = lv
bx:
	if aW != 0 {
		goto by
	}
	bY = 94
	bZ = 0
	b0 = O
	goto bj
aa:
	k = 1
	l = 94
	goto b
bw:
	lw = m.Env.PyObject_GetAttr(m, O, fb)
	a = m.M
	aW = lw
	goto bx
by:
	fd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fd {
		goto ab
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fe
	if fe != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	aX = Fn13702(m, aW, d+68, -2147483648, 0)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ff {
		goto ac
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fg
	if fg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	if aX == 0 {
		goto aa
	}
	fh = 0
	fi = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[165])))
	ly = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[212])))
	lz = m.Env.PyDict_SetItem(m, lx, ly, aX)
	a = m.M
	if !(fh <= lz) {
		o = 94
		p = fh
		q = aX
		r = 0
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fj {
		goto ad
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fk
	if fk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ad:
	co = 0
	bS = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[168])))
	fl = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[192])))
	lB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[198])))
	lC = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[213])))
	b = Fn13698(m, co, lA, fl, fl, lB, lC)
	a = m.M
	if b == 0 {
		k = 1
		l = 96
		goto b
	}
	fm = 96
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c == 0 {
		o = fm
		p = 0
		q = b
		r = co
		goto c
	}
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		o = 110
		p = c
		q = b
		r = co
		goto c
	}
	fn = 0
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[178])))
	P = Fn13695(m, lE)
	a = m.M
	if P == 0 {
		az = n
		aA = 110
		aB = c
		aC = fn
		aD = b
		goto i
	}
	lF = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[214])))
	lG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if fp == 0 {
		goto bz
	}
	lH = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, P, fo)
	a = m.M
	ar = lH
bA:
	if ar != 0 {
		goto bB
	}
	e = n
	f = 110
	g = c
	h = fn
	i = b
	j = P
	goto a
bz:
	lI = m.Env.PyObject_GetAttr(m, P, fo)
	a = m.M
	ar = lI
	goto bA
bB:
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto ae
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	fs = 0
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[215])))
	lL = m.Env.PyDict_SetItem(m, n, ar, lK)
	a = m.M
	if !(fs <= lL) {
		e = n
		f = 110
		g = c
		h = ar
		i = b
		j = fs
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ft {
		goto af
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fu
	if fu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
af:
	fv = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[178])))
	Q = Fn13695(m, lN)
	a = m.M
	if Q == 0 {
		e = n
		f = 111
		g = c
		h = 0
		i = b
		j = fv
		goto a
	}
	lO = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[216])))
	lP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if fx == 0 {
		goto bC
	}
	lQ = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, Q, fw)
	a = m.M
	as = lQ
bD:
	if as != 0 {
		goto bE
	}
	e = n
	f = 111
	g = c
	h = Q
	i = b
	j = fv
	goto a
bC:
	lR = m.Env.PyObject_GetAttr(m, Q, fw)
	a = m.M
	as = lR
	goto bD
bE:
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fy {
		goto ag
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fz
	if fz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ag:
	fA = 0
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[217])))
	lU = m.Env.PyDict_SetItem(m, n, as, lT)
	a = m.M
	if !(fA <= lU) {
		e = n
		f = 110
		g = c
		h = fA
		i = b
		j = as
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fB {
		goto ah
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fC
	if fC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ah:
	fD = 0
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[178])))
	R = Fn13695(m, lW)
	a = m.M
	if R == 0 {
		az = n
		aA = 112
		aB = c
		aC = fD
		aD = b
		goto i
	}
	lX = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[218])))
	lY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if fF == 0 {
		goto bF
	}
	lZ = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, R, fE)
	a = m.M
	at = lZ
bG:
	if at != 0 {
		goto bH
	}
	e = n
	f = 112
	g = c
	h = fD
	i = b
	j = R
	goto a
bF:
	l1 = m.Env.PyObject_GetAttr(m, R, fE)
	a = m.M
	at = l1
	goto bG
bH:
	fG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fG {
		goto ai
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fH
	if fH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	fI = 0
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[219])))
	l4 = m.Env.PyDict_SetItem(m, n, at, l3)
	a = m.M
	if !(fI <= l4) {
		e = n
		f = 110
		g = c
		h = at
		i = b
		j = fI
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fJ {
		goto aj
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fK
	if fK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aj:
	fL = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[178])))
	S = Fn13695(m, l6)
	a = m.M
	if S == 0 {
		e = n
		f = 113
		g = c
		h = 0
		i = b
		j = fL
		goto a
	}
	l7 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[220])))
	l8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(l8)+72))
	if fN == 0 {
		goto bI
	}
	l9 = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, S, fM)
	a = m.M
	au = l9
bJ:
	if au != 0 {
		goto bK
	}
	e = n
	f = 113
	g = c
	h = S
	i = b
	j = fL
	goto a
bI:
	ma = m.Env.PyObject_GetAttr(m, S, fM)
	a = m.M
	au = ma
	goto bJ
bK:
	fO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fO {
		goto ak
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fP
	if fP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	fQ = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[221])))
	md = m.Env.PyDict_SetItem(m, n, au, mc)
	a = m.M
	if !(fQ <= md) {
		e = n
		f = 110
		g = c
		h = fQ
		i = b
		j = au
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fR {
		goto al
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fS
	if fS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
al:
	fT = 0
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[178])))
	T = Fn13695(m, mf)
	a = m.M
	if T == 0 {
		az = n
		aA = 114
		aB = c
		aC = fT
		aD = b
		goto i
	}
	mg = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[222])))
	mh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if fV == 0 {
		goto bL
	}
	mi = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, T, fU)
	a = m.M
	av = mi
bM:
	if av != 0 {
		goto bN
	}
	e = n
	f = 114
	g = c
	h = fT
	i = b
	j = T
	goto a
bL:
	mj = m.Env.PyObject_GetAttr(m, T, fU)
	a = m.M
	av = mj
	goto bM
bN:
	fW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fW {
		goto am
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fX
	if fX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	fY = 0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[223])))
	mm = m.Env.PyDict_SetItem(m, n, av, ml)
	a = m.M
	if !(fY <= mm) {
		e = n
		f = 110
		g = c
		h = av
		i = b
		j = fY
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fZ {
		goto an
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f0
	if f0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
an:
	f1 = 0
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[178])))
	U = Fn13695(m, mo)
	a = m.M
	if U == 0 {
		e = n
		f = 115
		g = c
		h = 0
		i = b
		j = f1
		goto a
	}
	mp = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[224])))
	mq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if f3 == 0 {
		goto bO
	}
	mr = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, U, f2)
	a = m.M
	aw = mr
bP:
	if aw != 0 {
		goto bQ
	}
	e = n
	f = 115
	g = c
	h = U
	i = b
	j = f1
	goto a
bO:
	ms = m.Env.PyObject_GetAttr(m, U, f2)
	a = m.M
	aw = ms
	goto bP
bQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f4 {
		goto ao
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f5
	if f5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ao:
	f6 = 0
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[225])))
	mv = m.Env.PyDict_SetItem(m, n, aw, mu)
	a = m.M
	if !(f6 <= mv) {
		e = n
		f = 110
		g = c
		h = f6
		i = b
		j = aw
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f7 {
		goto ap
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f8
	if f8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mx = m.G9
	my = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[226])))
	if mw != mx {
		goto bR
	}
	mz = m.Env.PyDict_SetItem(m, b, f9, n)
	a = m.M
	ga = mz
bS:
	gb = 0
	if gb <= ga {
		goto bT
	}
	e = n
	f = 109
	g = c
	h = 0
	i = b
	j = gb
	goto a
bR:
	mA = m.Env.PyObject_SetItem(m, b, f9, n)
	a = m.M
	ga = mA
	goto bS
bT:
	gc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gc {
		goto aq
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gd
	if gd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	bg = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[227])))
	mC = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[198])))
	mD = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[165])))
	mE = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[228])))
	F = Fn13699(m, bg+896016, 1, mB, mC, mD, mE)
	a = m.M
	if F == 0 {
		o = 118
		p = c
		q = b
		r = 0
		goto c
	}
	mF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	mG = m.Env.PyList_Append(m, c, F)
	a = m.M
	mH = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = cp
	ge = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ge {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ge + 1
bU:
	gf = 0
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[230])))
	mK = Fn13703(m, b, mJ, F)
	a = m.M
	if !(gf <= mK) {
		e = F
		f = 118
		g = c
		h = 0
		i = b
		j = gf
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gg {
		goto ar
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gh
	if gh != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	gi = 0
	bh = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[231])))
	mM = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[198])))
	mN = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[165])))
	mO = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[232])))
	V = Fn13699(m, bh+896032, gi, mL, mM, mN, mO)
	a = m.M
	if V == 0 {
		o = 145
		p = c
		q = b
		r = gi
		goto c
	}
	mP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mR = m.G9
	mS = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[233])))
	if mQ != mR {
		goto bV
	}
	mT = m.Env.PyDict_SetItem(m, b, gj, V)
	a = m.M
	gk = mT
bW:
	gl = 0
	if gl <= gk {
		goto bX
	}
	e = V
	f = 145
	g = c
	h = 0
	i = b
	j = gl
	goto a
bV:
	mU = m.Env.PyObject_SetItem(m, b, gj, V)
	a = m.M
	gk = mU
	goto bW
bX:
	gm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gm {
		goto as
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gn
	if gn != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	gp = 0
	bi = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[234])))
	mW = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[198])))
	mX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[165])))
	mY = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[235])))
	W = Fn13699(m, bi+896048, gp, mV, mW, mX, mY)
	a = m.M
	if W == 0 {
		o = 148
		p = c
		q = b
		r = gp
		goto c
	}
	mZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m1 = m.G9
	m2 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[236])))
	if m0 != m1 {
		goto bY
	}
	m3 = m.Env.PyDict_SetItem(m, b, gq, W)
	a = m.M
	gr = m3
bZ:
	gs = 0
	if gs <= gr {
		goto b0
	}
	e = W
	f = 148
	g = c
	h = 0
	i = b
	j = gs
	goto a
bY:
	m4 = m.Env.PyObject_SetItem(m, b, gq, W)
	a = m.M
	gr = m4
	goto bZ
b0:
	gt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gt {
		goto at
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gu
	if gu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	gv = 0
	bj = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[237])))
	m6 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[198])))
	m7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[165])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[238])))
	X = Fn13699(m, bj+896064, gv, m5, m6, m7, m8)
	a = m.M
	if X == 0 {
		o = 151
		p = c
		q = b
		r = gv
		goto c
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nb = m.G9
	nc = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[239])))
	if na != nb {
		goto b1
	}
	nd = m.Env.PyDict_SetItem(m, b, gw, X)
	a = m.M
	gx = nd
b2:
	gy = 0
	if gy <= gx {
		goto b3
	}
	e = X
	f = 151
	g = c
	h = 0
	i = b
	j = gy
	goto a
b1:
	ne = m.Env.PyObject_SetItem(m, b, gw, X)
	a = m.M
	gx = ne
	goto b2
b3:
	gz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gz {
		goto au
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gA
	if gA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
au:
	gB = 0
	bk = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[240])))
	ng = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[198])))
	nh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[165])))
	ni = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[241])))
	Y = Fn13699(m, bk+896080, gB, nf, ng, nh, ni)
	a = m.M
	if Y == 0 {
		o = 155
		p = c
		q = b
		r = gB
		goto c
	}
	nj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nl = m.G9
	nm = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[242])))
	if nk != nl {
		goto b4
	}
	nn = m.Env.PyDict_SetItem(m, b, gC, Y)
	a = m.M
	gD = nn
b5:
	gE = 0
	if gE <= gD {
		goto b6
	}
	e = Y
	f = 155
	g = c
	h = 0
	i = b
	j = gE
	goto a
b4:
	no = m.Env.PyObject_SetItem(m, b, gC, Y)
	a = m.M
	gD = no
	goto b5
b6:
	gF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gF {
		goto av
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gG
	if gG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	gH = 0
	bl = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[243])))
	nq = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[198])))
	nr = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[165])))
	ns = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[244])))
	x = Fn13699(m, bl+896096, gH, np, nq, nr, ns)
	a = m.M
	if x == 0 {
		o = 160
		p = c
		q = b
		r = gH
		goto c
	}
	nt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	bm = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[245])))
	gI = m.Env.PyObject_CallObject(m, nv, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = gI
	if gI == 0 {
		az = x
		aA = 160
		aB = c
		aC = bm
		aD = b
		goto i
	}
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[180])))
	gJ = Fn13695(m, nx)
	a = m.M
	if gJ == 0 {
		az = x
		aA = 161
		aB = c
		aC = bm
		aD = b
		goto i
	}
	ny = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(ny)+8)) = gJ
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[178])))
	Z = Fn13695(m, nA)
	a = m.M
	if Z == 0 {
		az = x
		aA = 162
		aB = c
		aC = bm
		aD = b
		goto i
	}
	nB = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[246])))
	nC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if gL == 0 {
		goto b7
	}
	nD = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, Z, gK)
	a = m.M
	cq = nD
b8:
	if cq != 0 {
		goto b9
	}
	e = x
	f = 162
	g = c
	h = bm
	i = b
	j = Z
	goto a
b7:
	nE = m.Env.PyObject_GetAttr(m, Z, gK)
	a = m.M
	cq = nE
	goto b8
b9:
	gM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gM {
		goto aw
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gN
	if gN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	nF = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(nF)+12)) = cq
	nG = m.G2
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = nG + 8382
	nH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nI = m.G9
	nJ = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[247])))
	if nH != nI {
		goto ca
	}
	nK = m.Env.PyDict_SetItem(m, b, gO, x)
	a = m.M
	gP = nK
cb:
	gQ = 0
	if gQ <= gP {
		goto cc
	}
	e = x
	f = 160
	g = c
	h = 0
	i = b
	j = gQ
	goto a
ca:
	nL = m.Env.PyObject_SetItem(m, b, gO, x)
	a = m.M
	gP = nL
	goto cb
cc:
	gR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gR {
		goto ax
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gS
	if gS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	gT = 0
	bn = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[248])))
	nN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[198])))
	nO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[165])))
	nP = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[249])))
	aY = Fn13699(m, bn+896112, gT, nM, nN, nO, nP)
	a = m.M
	if aY == 0 {
		o = 172
		p = c
		q = b
		r = gT
		goto c
	}
	nQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aY
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cr
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[250])))
	ax = Fn13702(m, nS, d+68, -2147483647, cr)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gU {
		goto ay
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gV
	if gV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ay:
	if ax == 0 {
		o = 172
		p = c
		q = b
		r = cr
		goto c
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nU = m.G9
	nV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[251])))
	if nT != nU {
		goto cd
	}
	nW = m.Env.PyDict_SetItem(m, b, gW, ax)
	a = m.M
	gX = nW
ce:
	gY = 0
	if gY <= gX {
		goto cf
	}
	e = ax
	f = 172
	g = c
	h = 0
	i = b
	j = gY
	goto a
cd:
	nX = m.Env.PyObject_SetItem(m, b, gW, ax)
	a = m.M
	gX = nX
	goto ce
cf:
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gZ {
		goto az
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g0
	if g0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
az:
	g1 = 0
	bo = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[252])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[198])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[165])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[253])))
	aZ = Fn13699(m, bo+896128, g1, nY, nZ, n0, n1)
	a = m.M
	if aZ == 0 {
		o = 176
		p = c
		q = b
		r = g1
		goto c
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aZ
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cs
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[250])))
	ay = Fn13702(m, n4, d+68, -2147483647, cs)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < g2 {
		goto aA
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g3
	if g3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aA:
	if ay == 0 {
		o = 176
		p = c
		q = b
		r = cs
		goto c
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n6 = m.G9
	n7 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[254])))
	if n5 != n6 {
		goto cg
	}
	n8 = m.Env.PyDict_SetItem(m, b, g4, ay)
	a = m.M
	g5 = n8
ch:
	g6 = 0
	if g6 <= g5 {
		goto ci
	}
	e = ay
	f = 176
	g = c
	h = 0
	i = b
	j = g6
	goto a
cg:
	n9 = m.Env.PyObject_SetItem(m, b, g4, ay)
	a = m.M
	g5 = n9
	goto ch
ci:
	g7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g7 {
		goto aB
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g8
	if g8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	g9 = 0
	bp = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[255])))
	ob = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[198])))
	oc = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[165])))
	od = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[256])))
	aa = Fn13699(m, bp+896144, g9, oa, ob, oc, od)
	a = m.M
	if aa == 0 {
		o = 180
		p = c
		q = b
		r = g9
		goto c
	}
	oe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(b)+4))
	og = m.G9
	oh = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[257])))
	if of != og {
		goto cj
	}
	oi = m.Env.PyDict_SetItem(m, b, ha, aa)
	a = m.M
	hb = oi
ck:
	hc = 0
	if hc <= hb {
		goto cl
	}
	e = aa
	f = 180
	g = c
	h = 0
	i = b
	j = hc
	goto a
cj:
	oj = m.Env.PyObject_SetItem(m, b, ha, aa)
	a = m.M
	hb = oj
	goto ck
cl:
	hd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hd {
		goto aC
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = he
	if he != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aC:
	hf = 0
	bq = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[258])))
	ol = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[198])))
	om = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[165])))
	on = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[259])))
	ab = Fn13699(m, bq+896160, hf, ok, ol, om, on)
	a = m.M
	if ab == 0 {
		o = 187
		p = c
		q = b
		r = hf
		goto c
	}
	oo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	op = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oq = m.G9
	or = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[260])))
	if op != oq {
		goto cm
	}
	os = m.Env.PyDict_SetItem(m, b, hg, ab)
	a = m.M
	hh = os
cn:
	hi = 0
	if hi <= hh {
		goto co
	}
	e = ab
	f = 187
	g = c
	h = 0
	i = b
	j = hi
	goto a
cm:
	ot = m.Env.PyObject_SetItem(m, b, hg, ab)
	a = m.M
	hh = ot
	goto cn
co:
	hj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hj {
		goto aD
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hk
	if hk != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aD:
	hl = 0
	br = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[261])))
	ov = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[198])))
	ow = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[165])))
	ox = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[262])))
	G = Fn13699(m, br+896176, hl, ou, ov, ow, ox)
	a = m.M
	if G == 0 {
		o = 195
		p = c
		q = b
		r = hl
		goto c
	}
	oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	oz = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = ct
	hm = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hm {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = hm + 1
cp:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oB = m.G9
	oC = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[264])))
	if oA != oB {
		goto cq
	}
	oD = m.Env.PyDict_SetItem(m, b, hn, G)
	a = m.M
	ho = oD
cr:
	hp = 0
	if hp <= ho {
		goto cs
	}
	e = G
	f = 195
	g = c
	h = 0
	i = b
	j = hp
	goto a
cq:
	oE = m.Env.PyObject_SetItem(m, b, hn, G)
	a = m.M
	ho = oE
	goto cr
cs:
	hq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hq {
		goto aE
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hr
	if hr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aE:
	hs = 0
	bs = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[265])))
	oG = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[198])))
	oH = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[165])))
	oI = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[266])))
	ac = Fn13699(m, bs+896192, hs, oF, oG, oH, oI)
	a = m.M
	if ac == 0 {
		o = 203
		p = c
		q = b
		r = hs
		goto c
	}
	oJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oL = m.G9
	oM = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[267])))
	if oK != oL {
		goto ct
	}
	oN = m.Env.PyDict_SetItem(m, b, ht, ac)
	a = m.M
	hu = oN
cu:
	hv = 0
	if hv <= hu {
		goto cv
	}
	e = ac
	f = 203
	g = c
	h = 0
	i = b
	j = hv
	goto a
ct:
	oO = m.Env.PyObject_SetItem(m, b, ht, ac)
	a = m.M
	hu = oO
	goto cu
cv:
	hw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hw {
		goto aF
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hx
	if hx != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aF:
	hy = 0
	bt = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[268])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[198])))
	oR = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[165])))
	oS = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[269])))
	ad = Fn13699(m, bt+896208, hy, oP, oQ, oR, oS)
	a = m.M
	if ad == 0 {
		o = 225
		p = c
		q = b
		r = hy
		goto c
	}
	oT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	oU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oV = m.G9
	oW = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[270])))
	if oU != oV {
		goto cw
	}
	oX = m.Env.PyDict_SetItem(m, b, hz, ad)
	a = m.M
	hA = oX
cx:
	hB = 0
	if hB <= hA {
		goto cy
	}
	e = ad
	f = 225
	g = c
	h = 0
	i = b
	j = hB
	goto a
cw:
	oY = m.Env.PyObject_SetItem(m, b, hz, ad)
	a = m.M
	hA = oY
	goto cx
cy:
	hC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hC {
		goto aG
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hD
	if hD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aG:
	hE = 0
	bu = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[271])))
	o0 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[198])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[165])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[272])))
	ae = Fn13699(m, bu+896224, hE, oZ, o0, o1, o2)
	a = m.M
	if ae == 0 {
		o = 231
		p = c
		q = b
		r = hE
		goto c
	}
	o3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o5 = m.G9
	o6 = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[273])))
	if o4 != o5 {
		goto cz
	}
	o7 = m.Env.PyDict_SetItem(m, b, hF, ae)
	a = m.M
	hG = o7
cA:
	hH = 0
	if hH <= hG {
		goto cB
	}
	e = ae
	f = 231
	g = c
	h = 0
	i = b
	j = hH
	goto a
cz:
	o8 = m.Env.PyObject_SetItem(m, b, hF, ae)
	a = m.M
	hG = o8
	goto cA
cB:
	hI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hI {
		goto aH
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hJ
	if hJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aH:
	hK = 0
	bv = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[274])))
	pa = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[198])))
	pb = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[165])))
	pc = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[275])))
	af = Fn13699(m, bv+896240, hK, o9, pa, pb, pc)
	a = m.M
	if af == 0 {
		o = 246
		p = c
		q = b
		r = hK
		goto c
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pf = m.G9
	pg = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[276])))
	if pe != pf {
		goto cC
	}
	ph = m.Env.PyDict_SetItem(m, b, hL, af)
	a = m.M
	hM = ph
cD:
	hN = 0
	if hN <= hM {
		goto cE
	}
	e = af
	f = 246
	g = c
	h = 0
	i = b
	j = hN
	goto a
cC:
	pi = m.Env.PyObject_SetItem(m, b, hL, af)
	a = m.M
	hM = pi
	goto cD
cE:
	hO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hO {
		goto aI
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hP
	if hP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aI:
	hQ = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[168])))
	pk = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[192])))
	pl = m.G8
	ag = Fn13700(m, pl, pk, pj, b)
	a = m.M
	if ag == 0 {
		o = fm
		p = c
		q = b
		r = 0
		goto c
	}
	pm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	Fn13701(m, c, ag)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hR {
		goto aJ
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hS
	if hS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	hT = 0
	hU = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[165])))
	po = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[192])))
	pp = m.Env.PyDict_SetItem(m, pn, po, ag)
	a = m.M
	if !(hT <= pp) {
		hV = 0
		e = ag
		f = 96
		g = hT
		h = hV
		i = b
		j = hV
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hW {
		goto aK
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hX
	if hX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aK:
	hY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hY {
		goto aL
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hZ
	if hZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aL:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		goto d
	}
	h0 = 0
	h1 = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[165])))
	pr = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[277])))
	ps = m.Env.PyDict_SetItem(m, pq, pr, a0)
	a = m.M
	if !(h0 <= ps) {
		o = 1
		p = h0
		q = a0
		r = 0
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h2 {
		goto e
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h3
	if h3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto e
aQ:
	pA = m.Env.PyErr_Occurred(m)
	a = m.M
	if pA != 0 {
		goto e
	}
	pB = m.G1
	pC = m.G3
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	m.Env.PyErr_SetString(m, pD, pB+24048)
	a = m.M
	goto e
aS:
	ip = 0
	goto aT
}
