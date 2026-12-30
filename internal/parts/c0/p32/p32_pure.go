//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p31"
	"unsafe"
)

func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cE = Fn399(m, bX, fd, fe)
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
	Fn388(m, lI+41567, dm, lI+2351)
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
	e8 = Fn410(m, dt)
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
	fp = Fn410(m, dw)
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
	cr = Fn382(m, pV)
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
	f2 = Fn410(m, dA)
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
	Fn368(m, h)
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
	Q = Fn382(m, m2)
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
	af = Fn399(m, b1, gr, gs)
	a = m.M
	Fn368(m, dD)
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
	Fn368(m, l0)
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
	Fn368(m, af)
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
	gE = Fn573(m, z, A)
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
	L = Fn382(m, nl)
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
	ah = Fn399(m, b3, gU, gV)
	a = m.M
	Fn368(m, dJ)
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
	Fn368(m, ah)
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
	Fn368(m, h)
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
	i = Fn394(m, ai, bc, hb)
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
	bd = Fn547(m, aj, nF, 1, hj)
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
	ho = Fn574(m, i, bd)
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
	b6 = Fn382(m, nH)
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
	hv = Fn558(m, i, nL)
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
	Fn368(m, c)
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
	R = Fn382(m, nV)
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
	g = Fn399(m, b8, hM, hN)
	a = m.M
	Fn368(m, dP)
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
	S = Fn382(m, nZ)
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
	e = Fn399(m, b9, hU, hV)
	a = m.M
	Fn368(m, dT)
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
	Fn368(m, l0)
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
	Fn368(m, ak)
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
	h4 = Fn574(m, T, al)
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
	bf = Fn394(m, U, am, il)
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
	an = Fn572(m, B, bg, 1)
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
	bh = Fn394(m, V, ao, 0)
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
	ap = Fn572(m, C, bi, 1)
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
	as = Fn568(m, o7, n, 2)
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
	pQ = Fn553(m)
	a = m.M
	if pQ != 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kR
	kU = m.G1
	if ar != 0 {
		goto dR
	}
	kV = 30144
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kU + kV
	pR = m.G25
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_Format(m, pS, kU+59132, b+32)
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
	oZ = m.Env.PyErr_Format(m, oY, oW+122481, b)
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
	jl = 30144
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jk + jl
	o0 = m.G25
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = m.Env.PyErr_Format(m, o1, jk+59132, b+16)
	a = m.M
	cj = dW
	ck = jj
	cl = j
	goto h
dY:
	jl = 122975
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
	o5 = Fn556(m, o4)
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
	bj = Fn658(m, l, o9)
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
	at = Fn590(m, as, bj, jA)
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
	jI = Fn559(m, at, au)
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
	N = Fn382(m, pl)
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
	ce = Fn394(m, n, av, 1)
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
	cP = Fn547(m, l, pj, jU, jU)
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
	cg = Fn382(m, px)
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
	I = Fn399(m, cf, j3, j4)
	a = m.M
	Fn368(m, d2)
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
	Fn368(m, c)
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
	km = Fn400(m, k, pF)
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
	P = Fn382(m, pJ)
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
	aw = Fn399(m, ci, ky, kz)
	a = m.M
	Fn368(m, d6)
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
	Fn368(m, aw)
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
	ch = Fn569(m, pH, X, 1)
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
	kV = 122975
	goto dS
cb:
	if 1073741823 < cV {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cV + 1
eA:
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[29])))
	cs = Fn382(m, pZ)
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
	Fn368(m, c)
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
	Fn368(m, c)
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
func Fn736(m *base.Module, l0 int32, l1 int32) int32 {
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
	dw = Fn399(m, cn, fg, fh)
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
	Fn388(m, fv+41825, 3108, fv+2351)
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
	Fn388(m, k6+41825, H, k6+2351)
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
	Fn388(m, k5+41825, cj, k5+2351)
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
	Fn368(m, c)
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
	Fn388(m, kd+41825, dP, kd+2351)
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
	oT = Fn553(m)
	a = m.M
	if oT != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j6
	j9 = m.G1
	if a7 != 0 {
		goto bW
	}
	ka = 30144
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j9 + ka
	oU = m.G25
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_Format(m, oV, j9+59132, b+32)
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
	dK = Fn399(m, cJ, jZ, jY)
	a = m.M
	Fn368(m, eM)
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
	Fn388(m, fy+41825, 3105, fy+2351)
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
	fb = Fn410(m, d1)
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
	fH = Fn423(m, lT)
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
	fS = Fn382(m, l7)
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
	fN = Fn410(m, d5)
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
	Fn368(m, l0)
	a = m.M
	if bl == 0 {
		aG = d7
		aH = 3121
		goto e
	}
	fU = 0
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[17])))
	fV = Fn546(m, bl, mb, 1)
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
	ak = Fn382(m, md)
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
	f5 = Fn399(m, cp, f3, f4)
	a = m.M
	Fn368(m, ea)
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
	Fn368(m, l0)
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
	gd = Fn546(m, aZ, mr, eb)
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
	bm = Fn547(m, a0, mx, 1, dA)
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
	Z = Fn700(m, bm, mz, 3)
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
	gT = Fn546(m, a2, mU, 1)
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
	gv = Fn402(m, f, bn)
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
	ac = Fn382(m, mE)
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
	cq = Fn547(m, a1, mK, 1, ed)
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
	dC = Fn399(m, cr, gI, gJ)
	a = m.M
	Fn368(m, eg)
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
	Fn368(m, c)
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
	hy = Fn546(m, a3, nj, hx)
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
	bq = Fn547(m, bp, mY, 1, ei)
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
	aa = Fn700(m, bq, m0, 3)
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
	hb = Fn402(m, f, br)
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
	ad = Fn382(m, m5)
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
	Fn368(m, c)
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
	ct = Fn393(m, bs, m9, 1, hf)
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
	dE = Fn399(m, cu, hm, hn)
	a = m.M
	Fn368(m, en)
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
	hB = Fn573(m, f, bt)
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
	h1 = Fn546(m, a4, nD, 1)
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
	ab = Fn382(m, nl)
	a = m.M
	if ab == 0 {
		goto ai
	}
	hE = 0
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[17])))
	bu = Fn393(m, e, nn, 1, hE)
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
	dF = Fn399(m, cw, hP, hQ)
	a = m.M
	Fn368(m, eq)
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
	bz = Fn393(m, by, nF, 1, 0)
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
	an = Fn382(m, nT)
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
	h7 = Fn573(m, f, bz)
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
	N = Fn382(m, nH)
	a = m.M
	if N == 0 {
		goto an
	}
	ia = 0
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[17])))
	bA = Fn547(m, e, nJ, 1, ia)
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
	cx = Fn393(m, bB, nN, 1, ie)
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
	dG = Fn399(m, cy, im, in)
	a = m.M
	Fn368(m, et)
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
	g = Fn399(m, cz, iB, iC)
	a = m.M
	Fn368(m, ew)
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
	iM = Fn546(m, a6, n9, 1)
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
	iT = Fn382(m, oe)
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
	cB = Fn625(m, e, j)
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
	aj = Fn382(m, oM)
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
	n = Fn399(m, cC, i0, iZ)
	a = m.M
	Fn368(m, eE)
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
	Fn368(m, ap)
	a = m.M
	Fn368(m, ao)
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
	bE = Fn676(m, bD, e)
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
	bF = Fn393(m, bE, ox, 1, 0)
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
	on = m.Env.PyErr_Format(m, om, ok+122481, b)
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
	je = 30144
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jd + je
	oo = m.G25
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, jd+59132, b+16)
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
	je = 122975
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
	ot = Fn556(m, os)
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
	bH = Fn568(m, oC, bG, 5)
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
	eJ = Fn547(m, j, oI, 3, 1)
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
	jN = Fn382(m, oK)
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
	ka = 122975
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
	cR = Fn382(m, o0)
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
	Fn368(m, v)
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
	Fn368(m, o)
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
func Fn1861(m *base.Module, l0 int32) int32 {
	a := m.M
	var j1, b, j2, dz, j3, j4, j5, dA, dB, ck, cK, dC, dD, dE, dF, dG int32
	var dH, cL, j6, j7, j8, j9, cM, dI, cN, dJ, ka, dK, cO, kb, dL, kc int32
	var dM, dN, dO, dP, dQ, dR, dS, cP, v, bB, dT, dU, cQ, kd, ke, a1 int32
	var cl, aw, kf, kg, dV, dW, kh, dX, dY, cR, bC, ki, kj, cS, cm, cT int32
	var cU, cn, co, cV, cp, cW, cX, kk, kl, dZ, d0, cq, km, cr, d1, d2 int32
	var kn, d3, d4, ko, U, d5, kp, d6, kq, d7, kr, d8, ks, d9, kt, ea int32
	var ku, eb, kv, ec, ed, ee, cY, kw, kx, ky, ef, eg, kz, bD, bE, eh int32
	var ei, ej, ek, el, kA, em, kB, kC, kD, en, bF, eo, ep, eq, er, kE int32
	var kF, cZ, kG, kH, kI, es, et, eu, ev, ew, ex, ey, kJ, kK, kL, kM int32
	var kN, kO, c0, kP, kQ, kR, kS, c1, kT, kU, ez, kV, kW, K, c2, kX int32
	var kY, kZ, k0, k1, eA, k2, V, k3, ax, eB, k4, eC, a2, eD, k5, k6 int32
	var k7, eE, eF, eG, eH, eI, k8, J, eJ, eK, cs, eL, a3, eM, k9, la int32
	var lb, eN, eO, a4, eP, lc, ld, le, eQ, eR, eS, eT, c3, lf, lg, w int32
	var c4, eU, eV, a5, eW, a6, eX, lh, li, lj, eY, eZ, a7, e0, lk, ll int32
	var lm, e1, e2, a8, e3, ln, lo, lp, e4, e5, e6, e7, e8, lq, lr, ay int32
	var e9, ls, fa, a9, fb, lt, lu, lv, fc, fd, fe, ff, bG, lw, lx, ly int32
	var lz, lA, q, ct, fg, fh, fi, W, fj, ba, fk, lB, lC, lD, fl, fm int32
	var bb, fn, lE, lF, lG, fo, fp, bc, fq, lH, lI, lJ, fr, fs, bd, ft int32
	var lK, lL, lM, fu, fv, fw, fx, lN, lO, be, c5, lP, fy, lQ, az, fz int32
	var bf, fA, fB, fC, fD, fE, fF, fG, fH, lR, lS, lT, fI, fJ, fK, lU int32
	var lV, bg, c6, lW, c7, lX, lY, aA, fL, bh, fM, fN, fO, fP, fQ, bi int32
	var fR, lZ, l1, l2, fS, fT, fU, l3, l4, L, cu, l5, l6, aB, l7, l8 int32
	var bj, bk, fV, fW, fX, fY, bl, fZ, f0, f1, f2, l, f3, f4, f5, r int32
	var f6, f7, bH, x, f8, f9, ga, gb, l9, t, gc, gd, ma, mb, ge, gf int32
	var X, gg, gh, mc, md, me, c8, bI, mf, mg, mh, mi, N, mj, bJ, mk int32
	var ml, mm, gi, mn, mo, gj, gk, gl, gm, mp, mq, aC, mr, gn, gp, ms int32
	var mt, mu, gq, gr, gs, gt, gu, gv, gw, gx, mv, mw, O, bK, cv, mx int32
	var my, aD, mz, mA, bm, bn, gy, gz, gA, gB, bo, gC, gD, gE, gF, gG int32
	var n, gH, gI, gJ, gK, s, gL, gM, bL, y, c9, gN, gO, mB, u, gP int32
	var mC, mD, gQ, gR, Y, gS, gT, mE, mF, mG, da, bM, mH, mI, mJ, mK int32
	var P, mL, bN, mM, mN, mO, gU, mP, mQ, gV, gW, gX, gY, mR, mS, aE int32
	var mT, gZ, g0, mU, mV, mW, g1, g2, g3, g4, g5, g6, g7, g8, g9, cw int32
	var mX, ha, mY, mZ, c, Z, hb, hc, m0, m1, m2, m3, m4, m5, hd, m6 int32
	var m7, he, hf, hg, hh, m8, m9, na, hi, nb, nc, nd, ne, hj, cx, hk int32
	var aF, nf, ng, Q, I, hl, hm, hn, ho, hp, hq, nh, ni, nj, hr, hs int32
	var nk, nl, nm, db, bO, nn, no, np, nq, aG, nr, bP, aH, ht, hu, hv int32
	var hw, ns, nt, nu, hx, nv, nw, hy, hz, hA, hB, dc, bQ, nx, ny, aI int32
	var A, hC, hD, nz, nA, nB, hE, hF, nC, nD, nE, hG, hH, nF, nG, nH int32
	var hI, hJ, nI, nJ, nK, hK, hL, nL, nM, nN, dd, bR, nO, nP, nQ, nR int32
	var aJ, nS, bS, aK, hM, hN, hO, hP, nT, nU, nV, hQ, nW, nX, hR, hS int32
	var hT, hU, de, bp, nY, nZ, aa, R, hV, hW, n0, n1, n2, df, bT, n3 int32
	var n4, n5, n6, aL, n7, bU, aM, hX, hY, hZ, h0, n8, n9, oa, h1, ob int32
	var oc, h2, h3, h4, h5, h6, od, oe, of, aN, og, h7, h8, oh, oi, oj int32
	var h9, ia, ib, ic, id, cy, ok, ie, ol, om, d, S, ig, ih, on, oo int32
	var op, oq, or, os, ii, ot, ou, ij, ik, il, im, ov, ow, ox, in, oy int32
	var oz, oA, oB, io, cz, ip, bV, oC, oD, aO, T, iq, ir, oE, oF, oG int32
	var dg, is, oH, oI, oJ, bW, oK, oL, oM, oN, aP, oO, bX, aQ, it, iu int32
	var iv, iw, oP, oQ, oR, ix, oS, oT, iy, iz, iA, iB, dh, bY, oU, oV int32
	var aR, B, iC, iD, oW, oX, oY, iE, iF, oZ, o0, o1, iG, iH, o2, o3 int32
	var o4, iI, iJ, o5, o6, o7, di, iK, o8, o9, pa, bZ, pb, pc, pd, pe int32
	var aS, pf, b0, aT, iL, iM, iN, iO, pg, ph, pi, iP, pj, pk, iQ, iR int32
	var iS, iT, dj, b1, pl, pm, aU, ab, iU, iV, pn, po, pp, dk, b2, pq int32
	var pr, ps, pt, aV, pu, b3, aW, iW, iX, iY, iZ, pv, pw, px, i0, py int32
	var pz, i1, i2, i3, i4, i5, pA, pB, pC, aX, pD, i6, i7, pE, pF, pG int32
	var i8, i9, ja, jb, bq, jc, jd, pH, pI, pJ, je, jf, jg, jh, br, ji int32
	var dl, dm, dn, jj, jk, bs, do, dp, dq, dr, bt, bu, bv, bw, ac, ad int32
	var ae, af, ag, jl, jm, jn, jo, jp, cA, cB, cC, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, b4, b5, b6, b7, b8, b9, ca, cb, jz, ah, ai, aj int32
	var ak, jA, cc, cd, ce, cf, jB, al, am, an, ao, ap, aq, o, p, ds int32
	var g, h, i, j, k, jC, C, D, E, F, z, G, H, jD, jE, cD int32
	var cE, cF, cG, cH, cI, jF, jG, ar, as, at, au, av, jH, jI, bx, by int32
	var bz, bA, cg, ch, ci, cj, jJ, jK, aY, aZ, a0, jL, jM, jN, jO, jP int32
	var dt, du, jQ, jR, pK, pL, pM, dv, dw, jS, jT, jU, jV, e, f, pN int32
	var jW, pO, pP, dx, jX, cJ, pQ, jY, jZ, pR, pS, pT, pU, pV, pW, j0 int32
	var dy int32
	var pX, pY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ka, mj, mr, mL, mT, nr, nS, n7, og, oO, pf, pu, pD
	j1 = m.G0
	b = j1 - 256
	m.G0 = b
	j2 = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[47])))
	if dz == 0 {
		goto bj
	}
	if dz != l0 {
		goto bk
	}
	dy = 0
J:
	m.G0 = b + 256
	return dy
bj:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dA + 1
bl:
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[47]))) = l0
	ck = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[48]))) = ck
	cK = 0
	if ck != 0 {
		goto bm
	}
	e = cK
	f = 1
a:
	pN = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[47])))
	if jW == 0 {
		goto bn
	}
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[48])))
	if e^1|base.B2i32(pP == 0) != 0 {
		cJ = jW
		goto bo
	}
	dx = m.G1
	Fn1878(m, dx+23652, f, dx+1152)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[47])))
	if jX == 0 {
		goto f
	}
	cJ = jX
bo:
	pQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[47]))) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jY {
		goto f
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jZ
	if jZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
f:
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[47])))
	if pW != 0 {
		goto bp
	}
	j0 = -1
bq:
	dy = j0
	goto J
bk:
	j3 = m.G1
	j4 = m.G6
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	m.Env.PyErr_SetString(m, j5, j3+117992)
	a = m.M
	dy = -1
	goto J
bm:
	dC = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dC + 1
br:
	dD = m.G1
	dE = m.Env.PyImport_AddModuleRef(m, dD+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[49]))) = dE
	if dE == 0 {
		e = cK
		f = 1
		goto a
	}
	dF = m.G1
	dG = m.Env.PyImport_AddModuleRef(m, dF+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[50]))) = dG
	if dG == 0 {
		e = cK
		f = 1
		goto a
	}
	dH = 0
	cL = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[47])))
	j7 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[49])))
	j8 = m.Env.PyObject_SetAttrString(m, j6, cL+104043, j7)
	a = m.M
	if !(dH <= j8) {
		e = dH
		f = 1
		goto a
	}
	j9 = m.G7
	cM = *(*int32)(unsafe.Add(a, uint32(j9)))
	if cM&-65536 == 51314688 {
		goto bs
	}
	dI = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cM) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cM)>>(uint(dI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN + 23657
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cN + 60639
	dJ = b + 48
	ka = m.Env.PyOS_snprintf(m, dJ, int32(200), cN+90976, b+dI)
	a = m.M
	dK = 1
	cO = 0
	kb = m.Env.PyErr_WarnEx(m, cO, dJ, dK)
	a = m.M
	if kb < cO {
		e = cO
		f = dK
		goto a
	}
bs:
	dL = 0
	kc = m.G1
	dM = m.Env.PyTuple_New(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[51]))) = dM
	if dM == 0 {
		e = dL
		f = 1
		goto a
	}
	dN = 0
	dO = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, dO+122975, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[52]))) = dP
	if dP == 0 {
		e = dN
		f = 1
		goto a
	}
	dQ = 0
	dR = m.G1
	dS = m.Env.PyUnicode_FromStringAndSize(m, dR+122975, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[53]))) = dS
	if dS == 0 {
		e = dQ
		f = 1
		goto a
	}
	cP = 0
	v = m.Env.PyBytes_FromStringAndSize(m, cP, int32(3836))
	a = m.M
	if v == cP {
		e = cP
		f = 1
		goto a
	}
	bB = v + 16
	dT = 0
	dU = dT
	cQ = dT
bt:
	kd = m.G1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd+279296+cQ))))
	a1 = dU
	cl = ke | 65280
	aw = cQ + 1
bu:
	if cl&1 == 0 {
		goto bv
	}
	kf = m.G1
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(kf+279296+aw))))
	*(*uint8)(unsafe.Add(a, uint32(bB+a1))) = uint8(kg)
	dV = 1
	cn = a1 + dV
	co = aw + dV
bw:
	if 3836 <= uint32(cn) {
		goto bx
	}
	if cl&512 == 0 {
		dU = cn
		cQ = co
		goto bt
	}
	a1 = cn
	cl = int32(uint32(cl) >> 1)
	aw = co
	goto bu
bx:
	if co != 1606 {
		goto by
	}
	cV = 0
	cp = cV
	cW = cV
	cX = cV
bz:
	kk = m.G1
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(kk+278864+cp))))
	dZ = kl & 1023
	d0 = 0
	cq = m.Env.PyUnicode_DecodeUTF8(m, bB+cW, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cq
	if cq == d0 {
		cr = cq
		goto K
	}
	if uint32(cX) < 33 {
		cr = cq
		goto K
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cr = km
K:
	if cr != 0 {
		goto bA
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d1 {
		goto v
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d2
	if d2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	e = 0
	f = 1
	goto a
bv:
	dW = aw + 2
	kh = m.G1
	dX = kh + 279296 + aw
	dY = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	cR = dY & 255
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(dX+1))))
	if dY <= -1 {
		goto bB
	}
	cS = dW
	cm = bC
	cT = cR
L:
	cU = cm + 3
	if cU == 0 {
		goto bC
	}
	base.MemoryCopy(m, bB+a1, bB+(a1-(cT+cm))+-3, cU)
bC:
	cn = cU + a1
	co = cS
	goto bw
bB:
	if !(base.I32_extend8_s(bC) < 0) {
		cS = dW
		cm = bC & 31
		cT = bC<<2&384 + cR
		goto L
	}
	ki = m.G1
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ki+279296+aw+2))))
	cS = aw + 3
	cm = kj
	cT = bC<<7&16256 + cR
	goto L
M:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	e = jU
	f = jV
	goto a
by:
	pK = m.G1
	pL = m.G6
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	m.Env.PyErr_SetString(m, pM, pK+89267)
	a = m.M
	dv = 0
	dw = 1
	jS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jS {
		e = dv
		f = dw
		goto a
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jT
	if jT != 0 {
		e = dv
		f = dw
		goto a
	}
	jU = dv
	jV = dw
	goto M
bD:
	ko = m.G1
	U = bB + d3
	d5 = m.Env.PyBytes_FromStringAndSize(m, U, int32(162))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[54]))) = d5
	if d5 == 0 {
		goto g
	}
	kp = m.G1
	d6 = m.Env.PyBytes_FromStringAndSize(m, U+162, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[55]))) = d6
	if d6 == 0 {
		goto g
	}
	kq = m.G1
	d7 = m.Env.PyBytes_FromStringAndSize(m, U+169, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[56]))) = d7
	if d7 == 0 {
		goto g
	}
	kr = m.G1
	d8 = m.Env.PyBytes_FromStringAndSize(m, U+174, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[57]))) = d8
	if d8 == 0 {
		goto g
	}
	ks = m.G1
	d9 = m.Env.PyBytes_FromStringAndSize(m, U+179, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[58]))) = d9
	if d9 == 0 {
		goto g
	}
	kt = m.G1
	ea = m.Env.PyBytes_FromStringAndSize(m, U+196, int32(94))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[59]))) = ea
	if ea == 0 {
		goto g
	}
	ku = m.G1
	eb = m.Env.PyBytes_FromStringAndSize(m, U+290, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[60]))) = eb
	if eb == 0 {
		goto g
	}
	kv = m.G1
	ec = m.Env.PyBytes_FromStringAndSize(m, U+297, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[61]))) = ec
	if ec == 0 {
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ed {
		goto N
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ee
	if ee != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	cY = 140
bE:
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw+903492+cY)))
	ky = m.Env.PyObject_Hash(m, kx)
	a = m.M
	if ky == -1 {
		goto v
	}
	ef = cY + 4
	if ef != 604 {
		cY = ef
		goto bE
	}
	eg = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if eg == 0 {
		goto s
	}
	kz = m.G1
	bD = m.Env.PyUnicode_FromStringAndSize(m, kz+112165, int32(9))
	a = m.M
	if bD == 0 {
		goto s
	}
	bE = m.Env.PyObject_GetItem(m, eg, bD)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eh {
		goto O
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ei
	if ei != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
O:
	if bE == 0 {
		goto s
	}
	ej = m.Env.PyObject_IsTrue(m, bE)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ek {
		goto P
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = el
	if el != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
P:
	if ej == -1 {
		goto s
	}
	kA = m.G1
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[62]))) = ej
bF:
	kD = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = kD
	en = 1
	bF = m.Env.PyTuple_Pack(m, en, b)
	a = m.M
	if bF == 0 {
		goto bG
	}
	eo = m.G1
	ep = Fn1862(m, 0, eo+660688, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[63]))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eq {
		cZ = ep
		goto bH
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = er
	if er != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bI:
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[63])))
	cZ = kF
bH:
	if cZ != 0 {
		es = cZ
		goto Q
	}
bG:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG == 0 {
		goto bJ
	}
	e = 1
	f = en
	goto a
bA:
	kn = m.G1
	*(*int32)(unsafe.Add(a, uint32(kn+903492+cp+140))) = cr
	d3 = cW + dZ
	d4 = cX + 1
	if d4 != 108 {
		cp = cp + 4
		cW = d3
		cX = d4
		goto bz
	}
	goto bD
g:
	dt = 0
	du = 1
	jQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jQ {
		e = dt
		f = du
		goto a
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jR
	if jR == 0 {
		jU = dt
		jV = du
		goto M
	}
	e = dt
	f = du
	goto a
s:
	em = 1
	kB = m.G1
	*(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[62]))) = em
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC == 0 {
		goto bF
	}
	e = 1
	f = em
	goto a
Q:
	et = m.G1
	eu = 0
	ev = Fn1862(m, es, et+660776, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[64]))) = ev
	if ev == eu {
		goto bK
	}
	ew = m.G1
	ex = 0
	ey = Fn1862(m, ex, ew+660796, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[65]))) = ey
	if ey != 0 {
		goto bL
	}
bK:
	kJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kJ != 0 {
		goto d
	}
bL:
	kK = m.Env.PyErr_Occurred(m)
	a = m.M
	if kK != 0 {
		goto d
	}
	kL = m.Env.PyErr_Occurred(m)
	a = m.M
	if kL != 0 {
		goto d
	}
	kM = m.Env.PyErr_Occurred(m)
	a = m.M
	if kM != 0 {
		goto d
	}
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[66])))
	if kO == 0 {
		goto bM
	}
	c0 = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[47])))
	kQ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[67])))
	kR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[68])))
	kS = m.Env.PyObject_SetAttr(m, kP, kQ, kR)
	a = m.M
	if kS < 0 {
		goto d
	}
bM:
	c1 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c1 == 0 {
		goto d
	}
	kT = m.G1
	kU = m.Env.PyDict_GetItemString(m, c1, kT+23657)
	a = m.M
	if kU != 0 {
		goto bN
	}
	ez = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[47])))
	kW = m.Env.PyDict_SetItemString(m, c1, ez+23657, kV)
	a = m.M
	if kW < 0 {
		goto d
	}
bN:
	K = m.G1
	c2 = m.G9
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[69]))) = c2
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[70]))) = c2
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[71]))) = c2
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[72]))) = K + 904060
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[73]))) = K + 904024
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[74]))) = K + 904016
	kX = Fn1863(m)
	a = m.M
	if kX < 0 {
		goto d
	}
	kY = Fn1864(m)
	a = m.M
	if kY < 0 {
		goto d
	}
	kZ = Fn1865(m)
	a = m.M
	if kZ < 0 {
		goto d
	}
	k0 = Fn1866(m)
	a = m.M
	if k0 < 0 {
		goto d
	}
	k1 = Fn1867(m)
	a = m.M
	if k1 < 0 {
		goto d
	}
	eA = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k2
	V = 1
	k3 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[76])))
	ax = Fn1868(m, k3, b+48, V)
	a = m.M
	if ax != 0 {
		goto bO
	}
	e = V
	f = 3
	goto a
bJ:
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[63])))
	es = kI
	goto Q
d:
	jP = 1
	e = jP
	f = jP
	goto a
bO:
	eB = 3
	k4 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[75])))
	a2 = Fn1869(m, ax, eC)
	a = m.M
	if a2 == 0 {
		o = eB
		p = ax
		goto c
	}
	eD = 0
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[48])))
	k7 = m.Env.PyDict_SetItem(m, k6, eC, a2)
	a = m.M
	if k7 < eD {
		cc = eB
		cd = a2
		ce = eD
		cf = ax
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eE {
		goto R
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eF
	if eF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
R:
	eG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eG {
		goto S
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eH
	if eH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
S:
	eI = m.G1
	pX = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pX
	k8 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[78])))
	J = Fn1868(m, k8, b+48, 2)
	a = m.M
	if J != 0 {
		goto bP
	}
	e = V
	f = 4
	goto a
t:
	if aZ == 0 {
		goto w
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jL {
		goto w
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jM
	if jM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
w:
	if a0 == 0 {
		e = V
		f = aY
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jN {
		e = V
		f = aY
		goto a
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jO
	if jO != 0 {
		e = V
		f = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	e = V
	f = aY
	goto a
x:
	jJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jJ {
		aY = cg
		aZ = ch
		a0 = cj
		goto t
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jK
	if jK != 0 {
		aY = cg
		aZ = ch
		a0 = cj
		goto t
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	aY = cg
	aZ = ch
	a0 = cj
	goto t
o:
	if bz == 0 {
		aY = bx
		aZ = by
		a0 = bA
		goto t
	}
	cg = bx
	ch = by
	ci = bz
	cj = bA
	goto x
p:
	if av == 0 {
		bx = ar
		by = as
		bz = at
		bA = au
		goto o
	}
	jH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jH {
		bx = ar
		by = as
		bz = at
		bA = au
		goto o
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jI
	if jI != 0 {
		bx = ar
		by = as
		bz = at
		bA = au
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	bx = ar
	by = as
	bz = at
	bA = au
	goto o
T:
	jF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jF {
		ar = cD
		as = cF
		at = cG
		au = cH
		av = cI
		goto p
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jG
	if jG != 0 {
		ar = cD
		as = cF
		at = cG
		au = cH
		av = cI
		goto p
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	ar = cD
	as = cF
	at = cG
	au = cH
	av = cI
	goto p
e:
	jD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jD {
		goto U
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jE
	if jE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	if D == 0 {
		ar = C
		as = E
		at = F
		au = G
		av = H
		goto p
	}
	cD = C
	cE = D
	cF = E
	cG = F
	cH = G
	cI = H
	goto T
b:
	jC = 0
	C = g
	D = jC
	E = h
	F = i
	z = j
	G = k
	H = jC
	goto e
c:
	ds = 0
	g = o
	h = ds
	i = ds
	j = p
	k = ds
	goto b
h:
	C = al
	D = am
	E = an
	F = ao
	z = ap
	G = aq
	H = 0
	goto e
n:
	jB = 0
	al = cc
	am = cd
	an = ce
	ao = jB
	ap = cf
	aq = jB
	goto h
bP:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[79])))
	cs = 4
	eL = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[77])))
	a3 = Fn1869(m, J, eL)
	a = m.M
	if a3 == 0 {
		o = cs
		p = J
		goto c
	}
	eM = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[48])))
	lb = m.Env.PyDict_SetItem(m, la, eL, a3)
	a = m.M
	if lb < eM {
		ah = cs
		ai = a3
		aj = J
		ak = eM
		goto i
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eN {
		goto V
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eO
	if eO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
V:
	a4 = Fn1869(m, J, eK)
	a = m.M
	if a4 == 0 {
		o = cs
		p = J
		goto c
	}
	eP = 0
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[48])))
	le = m.Env.PyDict_SetItem(m, ld, eK, a4)
	a = m.M
	if le < eP {
		cc = cs
		cd = a4
		ce = eP
		cf = J
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eQ {
		goto W
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eR
	if eR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
W:
	eS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eS {
		goto X
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eT
	if eT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	c3 = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lf
	pY = *(*int64)(unsafe.Add(a, uint32(c3)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = pY
	lg = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[82])))
	w = Fn1868(m, lg, b+48, 3)
	a = m.M
	if w != 0 {
		goto bQ
	}
	e = V
	f = 5
	goto a
i:
	jA = 0
	al = ah
	am = ai
	an = jA
	ao = jA
	ap = aj
	aq = ak
	goto h
bQ:
	c4 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[83])))
	eV = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[81])))
	a5 = 5
	eW = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[80])))
	a6 = Fn1869(m, w, eW)
	a = m.M
	if a6 == 0 {
		o = a5
		p = w
		goto c
	}
	eX = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[48])))
	lj = m.Env.PyDict_SetItem(m, li, eW, a6)
	a = m.M
	if lj < eX {
		ah = a5
		ai = a6
		aj = w
		ak = eX
		goto i
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eY {
		goto Y
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eZ
	if eZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
Y:
	a7 = Fn1869(m, w, eV)
	a = m.M
	if a7 == 0 {
		o = a5
		p = w
		goto c
	}
	e0 = 0
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[48])))
	lm = m.Env.PyDict_SetItem(m, ll, eV, a7)
	a = m.M
	if lm < e0 {
		ah = a5
		ai = a7
		aj = w
		ak = e0
		goto i
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e1 {
		goto Z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e2
	if e2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
Z:
	a8 = Fn1869(m, w, eU)
	a = m.M
	if a8 == 0 {
		o = a5
		p = w
		goto c
	}
	e3 = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[48])))
	lp = m.Env.PyDict_SetItem(m, lo, eU, a8)
	a = m.M
	if lp < e3 {
		cc = a5
		cd = a8
		ce = e3
		cf = w
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e4 {
		goto aa
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e5
	if e5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aa:
	e6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e6 {
		goto ab
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e7
	if e7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	e8 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[85])))
	ay = Fn1868(m, lr, b+48, 1)
	a = m.M
	if ay == 0 {
		e = 1
		f = 6
		goto a
	}
	e9 = 6
	ls = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[84])))
	a9 = Fn1869(m, ay, fa)
	a = m.M
	if a9 == 0 {
		o = e9
		p = ay
		goto c
	}
	fb = 0
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[48])))
	lv = m.Env.PyDict_SetItem(m, lu, fa, a9)
	a = m.M
	if lv < fb {
		cc = e9
		cd = a9
		ce = fb
		cf = ay
		goto n
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fc {
		goto ac
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fd
	if fd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ac:
	fe = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fe {
		goto ad
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ff
	if ff != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	bG = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[90])))
	q = Fn1868(m, lA, b+48, 4)
	a = m.M
	if q == 0 {
		e = 1
		f = 7
		goto a
	}
	ct = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[89])))
	fh = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[88])))
	fi = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[87])))
	W = 7
	fj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[86])))
	ba = Fn1869(m, q, fj)
	a = m.M
	if ba == 0 {
		o = W
		p = q
		goto c
	}
	fk = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[48])))
	lD = m.Env.PyDict_SetItem(m, lC, fj, ba)
	a = m.M
	if lD < fk {
		ah = W
		ai = ba
		aj = q
		ak = fk
		goto i
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fl {
		goto ae
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fm
	if fm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ae:
	bb = Fn1869(m, q, fi)
	a = m.M
	if bb == 0 {
		o = W
		p = q
		goto c
	}
	fn = 0
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[48])))
	lG = m.Env.PyDict_SetItem(m, lF, fi, bb)
	a = m.M
	if lG < fn {
		ah = W
		ai = bb
		aj = q
		ak = fn
		goto i
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fo {
		goto af
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fp
	if fp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
af:
	bc = Fn1869(m, q, fh)
	a = m.M
	if bc == 0 {
		o = W
		p = q
		goto c
	}
	fq = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[48])))
	lJ = m.Env.PyDict_SetItem(m, lI, fh, bc)
	a = m.M
	if lJ < fq {
		ah = W
		ai = bc
		aj = q
		ak = fq
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fr {
		goto ag
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fs
	if fs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ag:
	bd = Fn1869(m, q, fg)
	a = m.M
	if bd == 0 {
		o = W
		p = q
		goto c
	}
	ft = 0
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[48])))
	lM = m.Env.PyDict_SetItem(m, lL, fg, bd)
	a = m.M
	if lM < ft {
		cc = W
		cd = bd
		ce = ft
		cf = q
		goto n
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fu {
		goto ah
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fv
	if fv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ah:
	fw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fw {
		goto ai
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fx
	if fx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[87])))
	be = Fn1870(m, lO)
	a = m.M
	if be == 0 {
		e = 1
		f = 9
		goto a
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c5
	lP = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lP
	fy = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lQ
	az = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[92])))
	if az == c5 {
		fE = be
		goto bR
	}
	fz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fz {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fz + 1
bS:
	bf = m.Env.PyObject_Vectorcall(m, be, b+52, int32(-2147483647), az)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fA {
		goto aj
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fB
	if fB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aj:
	fC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fC {
		goto ak
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fD
	if fD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ak:
	if bf != 0 {
		goto bT
	}
	fE = 0
bR:
	fF = 0
	ar = 9
	as = fF
	at = c5
	au = fF
	av = fE
	goto p
bT:
	fG = 0
	fH = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[48])))
	lS = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[91])))
	lT = m.Env.PyDict_SetItem(m, lR, lS, bf)
	a = m.M
	if !(fG <= lT) {
		fI = 0
		g = 9
		h = fI
		i = fI
		j = bf
		k = fG
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fJ {
		goto al
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fK
	if fK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
al:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[87])))
	bg = Fn1870(m, lV)
	a = m.M
	if bg == 0 {
		e = 1
		f = 10
		goto a
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c6
	lW = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lW
	c7 = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lY
	aA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[95])))
	if aA == c6 {
		fQ = bg
		goto bU
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fL {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fL + 1
bV:
	bh = m.Env.PyObject_Vectorcall(m, bg, b+48|4, int32(-2147483647), aA)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fM {
		goto am
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fN
	if fN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
am:
	fO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fO {
		goto an
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fP
	if fP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
an:
	if bh != 0 {
		goto bW
	}
	fQ = 0
bU:
	bx = 10
	by = 0
	bz = fQ
	bA = c6
	goto o
bW:
	bi = 0
	fR = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[48])))
	l1 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[93])))
	l2 = m.Env.PyDict_SetItem(m, lZ, l1, bh)
	a = m.M
	if !(bi <= l2) {
		fS = 0
		g = 10
		h = fS
		i = fS
		j = bh
		k = bi
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fT {
		goto ao
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fU
	if fU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ao:
	l3 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[86])))
	L = Fn1870(m, l4)
	a = m.M
	if L == 0 {
		e = 1
		f = 13
		goto a
	}
	cu = 13
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[91])))
	aB = Fn1870(m, l6)
	a = m.M
	if aB == 0 {
		b9 = cu
		ca = L
		cb = bi
		goto q
	}
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[93])))
	bj = Fn1870(m, l8)
	a = m.M
	if bj != 0 {
		goto bX
	}
	g = cu
	h = 0
	i = aB
	j = L
	k = bi
	goto b
q:
	jz = 0
	g = b9
	h = jz
	i = jz
	j = ca
	k = cb
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	bk = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bk == 0 {
		b4 = cu
		b5 = bj
		b6 = aB
		b7 = L
		b8 = bi
		goto r
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fV {
		goto ap
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fW
	if fW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ap:
	fX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fX {
		goto aq
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fY
	if fY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aq:
	bl = Fn1871(m, L, bk)
	a = m.M
	if bl == 0 {
		hl = cu
		hm = L
		hn = bi
		ho = bk
		goto ar
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto as
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	f1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f1 {
		goto at
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f2
	if f2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	l = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if l != 0 {
		goto bY
	}
	jw = bl
	jx = 0
bZ:
	jy = 0
	cD = 13
	cE = jw
	cF = jy
	cG = 0
	cH = jy
	cI = jx
	goto T
r:
	al = b4
	am = b5
	an = 0
	ao = b6
	ap = b7
	aq = b8
	goto h
au:
	C = 14
	D = x
	E = 0
	F = t
	z = r
	G = jv
	H = X
	goto e
av:
	b4 = jr
	b5 = js
	b6 = jt
	b7 = ju
	b8 = 0
	goto r
u:
	jq = 0
	g = cA
	h = cB
	i = jq
	j = cC
	k = jq
	goto b
aw:
	al = 18
	am = u
	an = Y
	ao = y
	ap = s
	aq = jp
	goto h
ax:
	jo = 0
	g = 23
	h = jo
	i = jo
	j = c
	k = jn
	goto b
ay:
	g = 23
	h = 0
	i = Z
	j = c
	k = jm
	goto b
j:
	jl = 0
	C = ac
	D = jl
	E = ad
	F = jl
	z = ae
	G = af
	H = ag
	goto e
k:
	g = bt
	h = bu
	i = bv
	j = bw
	k = 0
	goto b
y:
	g = do
	h = dp
	i = 0
	j = dq
	k = dr
	goto b
b0:
	hp = 0
	hq = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[96])))
	ni = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[97])))
	nj = m.Env.PyDict_SetItem(m, I, nh, ni)
	a = m.M
	if nj < hp {
		ac = aF
		ad = I
		ae = c
		af = hp
		ag = Q
		goto j
	}
	hr = 0
	hs = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[98])))
	nl = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[91])))
	nm = m.Env.PyDict_SetItem(m, I, nk, nl)
	a = m.M
	if nm < hr {
		ac = aF
		ad = I
		ae = c
		af = hr
		ag = Q
		goto j
	}
	db = 0
	bO = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[99])))
	no = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[100])))
	np = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[48])))
	nq = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[101])))
	aG = Fn1875(m, bO+660592, db, nn, no, np, nq)
	a = m.M
	if aG == db {
		ac = aF
		ad = I
		ae = c
		af = db
		ag = Q
		goto j
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = I
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bP + 1
	if bP == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = Fn1877(m, Q, b+52, -2147483647)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ht {
		goto az
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hu
	if hu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
az:
	hv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hv {
		goto aA
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hw
	if hw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	if aH == 0 {
		o = aF
		p = c
		goto c
	}
	ns = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nt = m.G9
	nu = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[102])))
	if ns != nt {
		goto b1
	}
	nv = m.Env.PyDict_SetItem(m, c, hx, aH)
	a = m.M
	hy = nv
b2:
	hz = 0
	if hy < hz {
		bt = aF
		bu = hz
		bv = aH
		bw = c
		goto k
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hA {
		goto aB
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hB
	if hB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aB:
	dc = 0
	bQ = 74
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[89])))
	aI = Fn1870(m, ny)
	a = m.M
	if aI == dc {
		cA = bQ
		cB = dc
		cC = c
		goto u
	}
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		do = bQ
		dp = dc
		dq = c
		dr = aI
		goto y
	}
	hC = 0
	hD = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[96])))
	nA = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[103])))
	nB = m.Env.PyDict_SetItem(m, A, nz, nA)
	a = m.M
	if nB < hC {
		bs = hC
		goto l
	}
	hE = 0
	hF = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[104])))
	nD = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[105])))
	nE = m.Env.PyDict_SetItem(m, A, nC, nD)
	a = m.M
	if nE < hE {
		bs = hE
		goto l
	}
	hG = 0
	hH = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[106])))
	nG = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[107])))
	nH = m.Env.PyDict_SetItem(m, A, nF, nG)
	a = m.M
	if nH < hG {
		bs = hG
		goto l
	}
	hI = 0
	hJ = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[108])))
	nJ = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[109])))
	nK = m.Env.PyDict_SetItem(m, A, nI, nJ)
	a = m.M
	if nK < hI {
		bs = hI
		goto l
	}
	hK = 0
	hL = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[98])))
	nM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[93])))
	nN = m.Env.PyDict_SetItem(m, A, nL, nM)
	a = m.M
	if nN < hK {
		bs = hK
		goto l
	}
	dd = 0
	bR = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[110])))
	nP = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[100])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[48])))
	nR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[111])))
	aJ = Fn1875(m, bR+660608, dd, nO, nP, nQ, nR)
	a = m.M
	if aJ == dd {
		bs = dd
		goto l
	}
	nS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = A
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bS + 1
	if bS == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bS
	if bS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	aK = Fn1877(m, aI, b+52, -2147483647)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hM {
		goto aC
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hN
	if hN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aC:
	hO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hO {
		goto aD
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hP
	if hP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aD:
	if aK == 0 {
		o = bQ
		p = c
		goto c
	}
	nT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nU = m.G9
	nV = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[112])))
	if nT != nU {
		goto b3
	}
	nW = m.Env.PyDict_SetItem(m, c, hQ, aK)
	a = m.M
	hR = nW
b4:
	hS = 0
	if hR < hS {
		bt = bQ
		bu = hS
		bv = aK
		bw = c
		goto k
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hT {
		goto aE
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hU
	if hU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aE:
	de = 0
	bp = 94
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[75])))
	aa = Fn1870(m, nZ)
	a = m.M
	if aa == de {
		b9 = bp
		ca = c
		cb = de
		goto q
	}
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		do = bp
		dp = aa
		dq = c
		dr = de
		goto y
	}
	hV = 0
	hW = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[98])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[113])))
	n2 = m.Env.PyDict_SetItem(m, R, n0, n1)
	a = m.M
	if n2 < hV {
		ac = bp
		ad = aa
		ae = c
		af = hV
		ag = R
		goto j
	}
	df = 0
	bT = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[114])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[100])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[48])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[115])))
	aL = Fn1875(m, bT+660624, df, n3, n4, n5, n6)
	a = m.M
	if aL == df {
		ac = bp
		ad = aa
		ae = c
		af = df
		ag = R
		goto j
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = R
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bU + 1
	if bU == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bU
	if bU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	aM = Fn1877(m, aa, b+52, -2147483647)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hX {
		goto aF
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hY
	if hY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aF:
	hZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hZ {
		goto aG
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = h0
	if h0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	if aM == 0 {
		o = bp
		p = c
		goto c
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n9 = m.G9
	oa = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[116])))
	if n8 != n9 {
		goto b5
	}
	ob = m.Env.PyDict_SetItem(m, c, h1, aM)
	a = m.M
	h2 = ob
b6:
	h3 = 0
	if h2 < h3 {
		bt = bp
		bu = h3
		bv = aM
		bw = c
		goto k
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < h4 {
		goto aH
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h5
	if h5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aH:
	h6 = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[51])))
	oe = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[117])))
	of = m.G8
	aN = Fn1876(m, of, oe, od, c)
	a = m.M
	if aN != 0 {
		goto b7
	}
	jn = 0
	goto ax
ar:
	ac = hl
	ad = 0
	ae = hm
	af = hn
	ag = ho
	goto j
bY:
	f3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f3 {
		goto aI
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f4
	if f4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aI:
	f5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f5 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = f5 + 1
b8:
	r = Fn1872(m, l)
	a = m.M
	if r == 0 {
		jw = l
		jx = l
		goto bZ
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f6 {
		goto aJ
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f7
	if f7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	bH = 13
	x = Fn1873(m, r)
	a = m.M
	if x == 0 {
		f8 = 0
		ac = bH
		ad = f8
		ae = r
		af = f8
		ag = l
		goto j
	}
	f9 = 0
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[118])))
	l9 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[100])))
	t = Fn1874(m, x, r, gb, gb, l9, f9)
	a = m.M
	if t == 0 {
		gc = 0
		C = bH
		D = x
		E = gc
		F = gc
		z = r
		G = f9
		H = l
		goto e
	}
	if r == l {
		goto b9
	}
	gd = 0
	ma = m.G1
	mb = m.Env.PyDict_SetItemString(m, t, ma+104136, l)
	a = m.M
	if !(gd <= mb) {
		C = bH
		D = x
		E = 0
		F = t
		z = r
		G = gd
		H = l
		goto e
	}
b9:
	ge = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ge {
		goto aK
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gf
	if gf != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		b4 = 14
		b5 = x
		b6 = t
		b7 = r
		b8 = 0
		goto r
	}
	gg = 0
	gh = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[98])))
	md = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[119])))
	me = m.Env.PyDict_SetItem(m, X, mc, md)
	a = m.M
	if me < gg {
		jv = gg
		goto au
	}
	c8 = 0
	bI = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[120])))
	mg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[100])))
	mh = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[48])))
	mi = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[121])))
	N = Fn1875(m, bI+660560, c8, mf, mg, mh, mi)
	a = m.M
	if N == c8 {
		jv = c8
		goto au
	}
	mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = X
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ + 1
	if bJ == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	mk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ml = m.G9
	mm = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[116])))
	if mk != ml {
		goto ca
	}
	mn = m.Env.PyDict_SetItem(m, t, gi, N)
	a = m.M
	gj = mn
cb:
	gk = 0
	if gk <= gj {
		goto cc
	}
	C = 14
	D = x
	E = N
	F = t
	z = r
	G = 0
	H = gk
	goto e
ca:
	mo = m.Env.PyObject_SetItem(m, t, gi, N)
	a = m.M
	gj = mo
	goto cb
cc:
	gl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gl {
		goto aL
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gm
	if gm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[118])))
	aC = Fn1876(m, x, mq, r, t)
	a = m.M
	if aC == 0 {
		jr = bH
		js = x
		jt = t
		ju = r
		goto av
	}
	mr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	gn = 0
	gp = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[48])))
	mt = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[118])))
	mu = m.Env.PyDict_SetItem(m, ms, mt, aC)
	a = m.M
	if !(gn <= mu) {
		C = bH
		D = x
		E = aC
		F = t
		z = r
		G = 0
		H = gn
		goto e
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gq {
		goto aM
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gr
	if gr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aM:
	gs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gs {
		goto aN
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gt
	if gt != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	gu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gu {
		goto aO
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gv
	if gv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	gw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gw {
		goto aP
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gx
	if gx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aP:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[86])))
	O = Fn1870(m, mw)
	a = m.M
	if O == 0 {
		e = 1
		f = 17
		goto a
	}
	bK = 0
	cv = 17
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[91])))
	aD = Fn1870(m, my)
	a = m.M
	if aD == bK {
		b9 = cv
		ca = O
		cb = bK
		goto q
	}
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[93])))
	bm = Fn1870(m, mA)
	a = m.M
	if bm == 0 {
		ah = cv
		ai = aD
		aj = O
		ak = bK
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	bn = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bn == 0 {
		b4 = cv
		b5 = aD
		b6 = bm
		b7 = O
		b8 = bK
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gy {
		goto aQ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gz
	if gz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aQ:
	gA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gA {
		goto aR
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gB
	if gB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aR:
	bo = Fn1871(m, O, bn)
	a = m.M
	if bo == 0 {
		do = cv
		dp = bn
		dq = O
		dr = bK
		goto y
	}
	gC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gC {
		goto aS
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gD
	if gD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aS:
	gE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gE {
		goto aT
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gF
	if gF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	gG = 17
	n = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if n == 0 {
		gH = 0
		cg = gG
		ch = gH
		ci = bo
		cj = gH
		goto x
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gI {
		goto aU
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gJ
	if gJ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aU:
	gK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gK {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gK + 1
cd:
	s = Fn1872(m, n)
	a = m.M
	if s == 0 {
		cg = gG
		ch = n
		ci = n
		cj = 0
		goto x
	}
	gL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gL {
		goto aV
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gM
	if gM != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aV:
	bL = 17
	y = Fn1873(m, s)
	a = m.M
	if y == 0 {
		cA = bL
		cB = n
		cC = s
		goto u
	}
	c9 = 0
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[122])))
	mB = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[100])))
	u = Fn1874(m, y, s, gO, gO, mB, c9)
	a = m.M
	if u == c9 {
		g = bL
		h = n
		i = y
		j = s
		k = c9
		goto b
	}
	if s == n {
		goto ce
	}
	gP = 0
	mC = m.G1
	mD = m.Env.PyDict_SetItemString(m, u, mC+104136, n)
	a = m.M
	if mD < gP {
		al = bL
		am = u
		an = n
		ao = y
		ap = s
		aq = gP
		goto h
	}
ce:
	gQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gQ {
		goto aW
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gR
	if gR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aW:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		b4 = 18
		b5 = u
		b6 = y
		b7 = s
		b8 = 0
		goto r
	}
	gS = 0
	gT = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[98])))
	mF = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[123])))
	mG = m.Env.PyDict_SetItem(m, Y, mE, mF)
	a = m.M
	if mG < gS {
		jp = gS
		goto aw
	}
	da = 0
	bM = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[124])))
	mI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[100])))
	mJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[48])))
	mK = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[125])))
	P = Fn1875(m, bM+660576, da, mH, mI, mJ, mK)
	a = m.M
	if P == da {
		jp = da
		goto aw
	}
	mL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = Y
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
	if bN == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	mM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mN = m.G9
	mO = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[126])))
	if mM != mN {
		goto cf
	}
	mP = m.Env.PyDict_SetItem(m, u, gU, P)
	a = m.M
	gV = mP
cg:
	gW = 0
	if gW <= gV {
		goto ch
	}
	C = 18
	D = u
	E = gW
	F = y
	z = s
	G = 0
	H = P
	goto e
cf:
	mQ = m.Env.PyObject_SetItem(m, u, gU, P)
	a = m.M
	gV = mQ
	goto cg
ch:
	gX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gX {
		goto aX
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gY
	if gY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aX:
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[122])))
	aE = Fn1876(m, y, mS, s, u)
	a = m.M
	if aE == 0 {
		jr = bL
		js = u
		jt = y
		ju = s
		goto av
	}
	mT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	gZ = 0
	g0 = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[48])))
	mV = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[122])))
	mW = m.Env.PyDict_SetItem(m, mU, mV, aE)
	a = m.M
	if !(gZ <= mW) {
		C = bL
		D = u
		E = gZ
		F = y
		z = s
		G = 0
		H = aE
		goto e
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g1 {
		goto aY
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g2
	if g2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aY:
	g3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g3 {
		goto aZ
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g4
	if g4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aZ:
	g5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g5 {
		goto a0
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g6
	if g6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a0:
	g7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g7 {
		goto a1
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g8
	if g8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a1:
	g9 = 0
	cw = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[51])))
	ha = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[117])))
	mY = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[100])))
	mZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[127])))
	c = Fn1874(m, g9, mX, ha, ha, mY, mZ)
	a = m.M
	if c == 0 {
		e = 1
		f = 23
		goto a
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		jn = g9
		goto ax
	}
	hb = 0
	hc = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[128])))
	m1 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[129])))
	m2 = m.Env.PyDict_SetItem(m, Z, m0, m1)
	a = m.M
	if m2 < hb {
		jm = hb
		goto ay
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m4 = m.G9
	m5 = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[130])))
	if m3 != m4 {
		goto ci
	}
	m6 = m.Env.PyDict_SetItem(m, c, hd, Z)
	a = m.M
	he = m6
cj:
	hf = 0
	if he < hf {
		jm = hf
		goto ay
	}
	hg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hg {
		goto a2
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hh
	if hh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a2:
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m9 = m.G9
	na = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[128])))
	if m8 != m9 {
		goto ck
	}
	nb = m.G5
	nc = m.Env.PyDict_SetItem(m, c, hi, nb)
	a = m.M
	hj = nc
cl:
	cx = 0
	if cx <= hj {
		goto cm
	}
	hk = 0
	g = 38
	h = hk
	i = hk
	j = c
	k = cx
	goto b
ci:
	m7 = m.Env.PyObject_SetItem(m, c, hd, Z)
	a = m.M
	he = m7
	goto cj
ck:
	nd = m.G5
	ne = m.Env.PyObject_SetItem(m, c, hi, nd)
	a = m.M
	hj = ne
	goto cl
cm:
	aF = 40
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[89])))
	Q = Fn1870(m, ng)
	a = m.M
	if Q == 0 {
		b9 = aF
		ca = c
		cb = cx
		goto q
	}
	I = m.Env.PyDict_New(m)
	a = m.M
	if I != 0 {
		goto b0
	}
	hl = aF
	hm = c
	hn = cx
	ho = Q
	goto ar
b1:
	nw = m.Env.PyObject_SetItem(m, c, hx, aH)
	a = m.M
	hy = nw
	goto b2
l:
	al = bQ
	am = A
	an = bs
	ao = 0
	ap = c
	aq = aI
	goto h
b3:
	nX = m.Env.PyObject_SetItem(m, c, hQ, aK)
	a = m.M
	hR = nX
	goto b4
b5:
	oc = m.Env.PyObject_SetItem(m, c, h1, aM)
	a = m.M
	h2 = oc
	goto b6
b7:
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	h7 = 0
	h8 = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[48])))
	oi = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[117])))
	oj = m.Env.PyDict_SetItem(m, oh, oi, aN)
	a = m.M
	if !(h7 <= oj) {
		g = 23
		h = h7
		i = aN
		j = c
		k = 0
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h9 {
		goto a3
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ia
	if ia != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a3:
	ib = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ib {
		goto a4
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ic
	if ic != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	id = 0
	cy = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[51])))
	ie = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[131])))
	ol = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[100])))
	om = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[132])))
	d = Fn1874(m, id, ok, ie, ie, ol, om)
	a = m.M
	if d == 0 {
		e = 1
		f = 109
		goto a
	}
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		jj = id
		goto a5
	}
	ig = 0
	ih = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[133])))
	oo = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[134])))
	op = m.Env.PyDict_SetItem(m, S, on, oo)
	a = m.M
	if op < ig {
		dm = ig
		dn = S
		goto E
	}
	oq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	or = m.G9
	os = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[130])))
	if oq != or {
		goto cn
	}
	ot = m.Env.PyDict_SetItem(m, d, ii, S)
	a = m.M
	ij = ot
co:
	ik = 0
	if ij < ik {
		dm = ik
		dn = S
		goto E
	}
	il = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < il {
		goto a6
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = im
	if im != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a6:
	ov = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ow = m.G9
	ox = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[133])))
	if ov != ow {
		goto cp
	}
	oy = m.G5
	oz = m.Env.PyDict_SetItem(m, d, in, oy)
	a = m.M
	io = oz
cq:
	cz = 0
	if cz <= io {
		goto cr
	}
	ip = 0
	g = 124
	h = ip
	i = ip
	j = d
	k = cz
	goto b
a5:
	jk = 0
	g = 109
	h = jk
	i = jk
	j = d
	k = jj
	goto b
E:
	g = 109
	h = dm
	i = dn
	j = d
	k = 0
	goto b
cn:
	ou = m.Env.PyObject_SetItem(m, d, ii, S)
	a = m.M
	ij = ou
	goto co
cp:
	oA = m.G5
	oB = m.Env.PyObject_SetItem(m, d, in, oA)
	a = m.M
	io = oB
	goto cq
cr:
	bV = 126
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[89])))
	aO = Fn1870(m, oD)
	a = m.M
	if aO == 0 {
		b9 = bV
		ca = d
		cb = cz
		goto q
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		ah = bV
		ai = aO
		aj = d
		ak = cz
		goto i
	}
	iq = 0
	ir = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[96])))
	oF = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[135])))
	oG = m.Env.PyDict_SetItem(m, T, oE, oF)
	a = m.M
	if oG < iq {
		dl = iq
		goto F
	}
	dg = 0
	is = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[98])))
	oI = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[91])))
	oJ = m.Env.PyDict_SetItem(m, T, oH, oI)
	a = m.M
	if oJ < dg {
		dl = dg
		goto F
	}
	bW = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[136])))
	oL = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[100])))
	oM = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[48])))
	oN = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[137])))
	aP = Fn1875(m, bW+660640, 8, oK, oL, oM, oN)
	a = m.M
	if aP == 0 {
		dl = dg
		goto F
	}
	oO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = T
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bX + 1
	if bX == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bX
	if bX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = Fn1877(m, aO, b+52, -2147483647)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < it {
		goto a7
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iu
	if iu != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a7:
	iv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iv {
		goto a8
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iw
	if iw != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a8:
	if aQ == 0 {
		o = bV
		p = d
		goto c
	}
	oP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oQ = m.G9
	oR = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[138])))
	if oP != oQ {
		goto cs
	}
	oS = m.Env.PyDict_SetItem(m, d, ix, aQ)
	a = m.M
	iy = oS
ct:
	iz = 0
	if iy < iz {
		bt = bV
		bu = iz
		bv = aQ
		bw = d
		goto k
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iA {
		goto a9
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iB
	if iB != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a9:
	dh = 0
	bY = 167
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[89])))
	aR = Fn1870(m, oV)
	a = m.M
	if aR == dh {
		cA = bY
		cB = dh
		cC = d
		goto u
	}
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		goto cu
	}
	ac = bY
	ad = dh
	ae = d
	af = 0
	ag = aR
	goto j
F:
	al = bV
	am = aO
	an = dl
	ao = 0
	ap = d
	aq = T
	goto h
cs:
	oT = m.Env.PyObject_SetItem(m, d, ix, aQ)
	a = m.M
	iy = oT
	goto ct
cu:
	iC = 0
	iD = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[96])))
	oX = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[139])))
	oY = m.Env.PyDict_SetItem(m, B, oW, oX)
	a = m.M
	if oY < iC {
		br = iC
		goto m
	}
	iE = 0
	iF = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[104])))
	o0 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[105])))
	o1 = m.Env.PyDict_SetItem(m, B, oZ, o0)
	a = m.M
	if o1 < iE {
		br = iE
		goto m
	}
	iG = 0
	iH = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[106])))
	o3 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[107])))
	o4 = m.Env.PyDict_SetItem(m, B, o2, o3)
	a = m.M
	if o4 < iG {
		br = iG
		goto m
	}
	iI = 0
	iJ = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[108])))
	o6 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[109])))
	o7 = m.Env.PyDict_SetItem(m, B, o5, o6)
	a = m.M
	if o7 < iI {
		br = iI
		goto m
	}
	di = 0
	iK = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[98])))
	o9 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[93])))
	pa = m.Env.PyDict_SetItem(m, B, o8, o9)
	a = m.M
	if pa < di {
		br = di
		goto m
	}
	bZ = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[140])))
	pc = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[100])))
	pd = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[48])))
	pe = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[141])))
	aS = Fn1875(m, bZ+660656, 8, pb, pc, pd, pe)
	a = m.M
	if aS == 0 {
		br = di
		goto m
	}
	pf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = B
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
	if b0 == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	aT = Fn1877(m, aR, b+52, -2147483647)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iL {
		goto ba
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iM
	if iM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ba:
	iN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iN {
		goto bb
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iO
	if iO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bb:
	if aT == 0 {
		o = bY
		p = d
		goto c
	}
	pg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ph = m.G9
	pi = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[142])))
	if pg != ph {
		goto cv
	}
	pj = m.Env.PyDict_SetItem(m, d, iP, aT)
	a = m.M
	iQ = pj
cw:
	iR = 0
	if iQ < iR {
		bt = bY
		bu = iR
		bv = aT
		bw = d
		goto k
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iS {
		goto bc
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iT
	if iT != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bc:
	dj = 0
	b1 = 186
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[75])))
	aU = Fn1870(m, pm)
	a = m.M
	if aU == dj {
		cA = b1
		cB = dj
		cC = d
		goto u
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab != 0 {
		goto cx
	}
	g = b1
	h = dj
	i = 0
	j = d
	k = aU
	goto b
m:
	ji = 0
	C = bY
	D = ji
	E = B
	F = br
	z = d
	G = ji
	H = aR
	goto e
cv:
	pk = m.Env.PyObject_SetItem(m, d, iP, aT)
	a = m.M
	iQ = pk
	goto cw
cx:
	iU = 0
	iV = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[98])))
	po = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[143])))
	pp = m.Env.PyDict_SetItem(m, ab, pn, po)
	a = m.M
	if pp < iU {
		jh = iU
		goto bd
	}
	dk = 0
	b2 = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[144])))
	pr = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[100])))
	ps = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[48])))
	pt = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[145])))
	aV = Fn1875(m, b2+660672, dk, pq, pr, ps, pt)
	a = m.M
	if aV == dk {
		jh = dk
		goto bd
	}
	pu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = ab
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b3 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3 + 1
	if b3 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	aW = Fn1877(m, aU, b+52, -2147483647)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iW {
		goto be
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iX
	if iX != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
be:
	iY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iY {
		goto bf
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iZ
	if iZ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bf:
	if aW == 0 {
		o = b1
		p = d
		goto c
	}
	pv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pw = m.G9
	px = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[126])))
	if pv != pw {
		goto cy
	}
	py = m.Env.PyDict_SetItem(m, d, i0, aW)
	a = m.M
	i1 = py
cz:
	i2 = 0
	if i1 < i2 {
		bt = b1
		bu = i2
		bv = aW
		bw = d
		goto k
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i3 {
		goto bg
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i4
	if i4 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bg:
	i5 = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[51])))
	pB = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[131])))
	pC = m.G8
	aX = Fn1876(m, pC, pB, pA, d)
	a = m.M
	if aX != 0 {
		goto cA
	}
	jj = 0
	goto a5
bd:
	al = b1
	am = ab
	an = jh
	ao = 0
	ap = d
	aq = aU
	goto h
cy:
	pz = m.Env.PyObject_SetItem(m, d, i0, aW)
	a = m.M
	i1 = pz
	goto cz
cA:
	pD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	i6 = 0
	i7 = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[48])))
	pF = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[131])))
	pG = m.Env.PyDict_SetItem(m, pE, pF, aX)
	a = m.M
	if pG < i6 {
		dm = i6
		dn = aX
		goto E
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i8 {
		goto bh
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i9
	if i9 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bh:
	ja = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ja {
		goto bi
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jb
	if jb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bi:
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		goto d
	}
	jc = 0
	jd = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[48])))
	pI = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[146])))
	pJ = m.Env.PyDict_SetItem(m, pH, pI, bq)
	a = m.M
	if !(jc <= pJ) {
		je = 0
		g = 1
		h = je
		i = je
		j = bq
		k = jc
		goto b
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jf {
		goto f
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jg
	if jg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto f
bn:
	pR = m.Env.PyErr_Occurred(m)
	a = m.M
	if pR != 0 {
		goto f
	}
	pS = m.G1
	pT = m.G3
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	m.Env.PyErr_SetString(m, pU, pS+23652)
	a = m.M
	goto f
bp:
	j0 = 0
	goto bq
}
func Fn5690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, e, j, z, A, B, C, k, D, l, E, F, b, n int32
	var o, G, H, d, p, i, q, r, s, t, f, g, u, v, w, h int32
	_ = B
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if e != 0 {
		goto d
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 66154
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, j+76502, c)
	a = m.M
a:
	w = m.G1
	Fn5495(m, w+113757, 166, w+1007)
	a = m.M
	h = 0
b:
	m.G0 = c + 16
	return h
d:
	C = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[147])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if l == 0 {
		goto e
	}
	E = m.T0[l].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	b = E
f:
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
g:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = m.Env.PyObject_VectorcallMethod(m, H, c+8, int32(-2147483647), o)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto c
	}
	i = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		r = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto c
	}
	r = q
h:
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if d == 0 {
		goto a
	}
	t = 0
	f = Fn5660(m, d, 1, t)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == t {
		goto i
	}
	if 1073741823 < g {
		h = f
		goto b
	}
	u = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = f
	goto b
e:
	F = m.Env.PyObject_GetAttr(m, e, k)
	a = m.M
	b = F
	goto f
i:
	if 1073741823 < g {
		goto a
	}
	v = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn8484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, jD, b, c, jE, jF, dK, jG, jH, jI, jJ, cI, aA, jK, dL, cJ int32
	var dM, cK, dN, jL, aM, aN, aO, jM, ag, dO, jN, jO, jP, dP, jQ, jR int32
	var jS, aP, dQ, dR, dS, dT, dU, bP, dV, dW, dX, dY, dZ, cL, d0, d1 int32
	var ah, ai, aj, jT, bQ, d2, jU, jV, jW, jX, d3, jY, d4, jZ, j0, V int32
	var j1, d5, j2, d6, j3, j4, d7, cM, j5, j6, j7, j8, cN, cO, cP, cQ int32
	var d8, d9, cR, cS, cT, ea, eb, ec, ed, aB, j9, ka, kb, kc, kd, ke int32
	var ee, ef, kf, kg, bd, eg, eh, ei, ej, ek, kh, be, bf, bg, bR, el int32
	var em, N, n, o, p, en, eo, ki, kj, s, ep, eq, er, kk, kl, es int32
	var et, bS, eu, km, ev, bT, ew, ex, bh, kn, ko, kp, kq, ey, ez, eA int32
	var kr, ks, kt, bi, eB, bj, eC, bk, bl, eD, E, bU, eE, eF, cU, ku int32
	var cV, aQ, bm, eG, eH, eI, kv, eJ, eK, kw, kx, ky, kz, kA, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, ak, bn, bo, cW, eU, kB, O, eV, kC int32
	var kD, eW, kE, kF, eX, eY, eZ, e0, e1, kG, e2, kH, bp, kI, kJ, kK int32
	var cX, bq, kL, kM, aR, e3, e4, bV, kN, kO, aS, e5, e6, e7, e8, cY int32
	var e9, fa, fb, fc, kP, al, fd, kQ, kR, kS, fe, aT, kT, kU, ff, cZ int32
	var br, kV, kW, aU, fg, fh, fi, fj, fk, fl, fm, fn, fo, kX, bW, fp int32
	var fq, c0, aV, aW, aX, fr, fs, ft, fu, fv, fw, fx, fy, fz, kY, c1 int32
	var kZ, bs, fA, fB, k0, k1, k2, c2, aC, k3, fC, k4, fD, k5, k6, P int32
	var fE, fF, fG, fH, k7, k8, bX, bY, fI, fJ, fK, fL, fM, bt, aY, fN int32
	var k9, L, fO, fP, fQ, fR, fS, la, aD, lb, am, lc, c3, ld, le, lf int32
	var c4, lg, lh, li, fT, lj, fU, W, lk, ll, lm, ln, lo, c5, fV, fW int32
	var fX, aE, lp, lq, lr, ls, lt, lu, c6, c7, aZ, bZ, fY, lv, fZ, f0 int32
	var f1, i, j, k, l, b0, f2, f3, f, y, g, h, f4, b1, f5, f6 int32
	var f7, b2, f8, f9, ga, b3, gb, gc, gd, ge, lw, aF, an, lx, gf, ly int32
	var lz, lA, lB, lC, c8, gg, c9, gh, lD, gi, da, gj, lE, lF, db, gk int32
	var dc, gl, gm, ao, gn, lG, lH, lI, gp, lJ, gq, gr, gs, lK, lL, lM int32
	var lN, lO, b4, gt, gu, gv, gw, gx, lP, dd, aG, lQ, gy, de, gz, df int32
	var gA, lR, gB, lS, ap, gC, lT, lU, lV, gD, gE, lW, lX, bu, gF, gG int32
	var gH, gI, dg, gJ, lY, dh, lZ, bv, gK, gL, l3, l4, l5, di, aq, l6 int32
	var l7, b5, b6, gM, gN, gO, gP, bw, gQ, a0, gR, l8, l9, aH, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, ma, b7, bx, mb, X, mc, md, Y, me int32
	var mf, b8, dj, g1, g2, g3, g4, by, g5, dk, g6, bz, g7, g8, g9, ha int32
	var hb, hc, hd, mg, bA, he, mh, mi, mj, hf, b9, mk, ml, bB, hg, hh int32
	var hi, dl, hj, hk, mm, ca, cb, cc, ar, bC, hl, hm, hn, cd, ho, hp int32
	var hq, ce, hr, hs, ht, mn, hu, mo, hv, mp, mq, mr, ms, mt, mu, mv int32
	var mw, mx, my, bD, bE, bF, aI, cf, hw, dm, dn, do, bG, Z, hx, hy int32
	var hz, hA, mz, mA, mB, mC, mD, dp, hB, hC, mE, dq, mF, mG, mH, mI int32
	var mJ, hD, mK, mL, mM, mN, aJ, hE, hF, hG, hH, hI, hJ, dr, mO, mP int32
	var mQ, ds, dt, du, cg, hK, hL, hM, ch, hN, hO, hP, ci, hQ, hR, a1 int32
	var a2, a3, aa, ab, ac, ad, cj, hS, hT, F, Q, q, G, H, as, I int32
	var J, hU, ck, hV, hW, hX, cl, hY, hZ, h0, dv, mR, aK, at, mS, h1 int32
	var mT, mU, mV, mW, mX, dw, h2, dx, h3, mY, h4, dy, h5, mZ, m0, dz int32
	var h6, h7, cm, h8, h9, ia, cn, m1, co, cp, ib, ic, id, ie, ig, ih int32
	var R, e, K, S, T, U, ii, ij, m2, dA, m3, bH, ik, il, m4, m5 int32
	var m6, dB, au, m7, m8, cq, cr, im, in, io, ip, a4, bI, iq, ir, is int32
	var a5, it, iu, iv, iw, ix, iy, m9, iz, iA, iB, iC, na, nb, nc, nd int32
	var dC, iD, ne, dD, nf, bJ, iE, iF, ng, nh, ni, dE, a6, iG, nj, iH int32
	var iI, iJ, cs, nk, ct, cu, iK, iL, iM, iN, iO, iP, z, d, v, A int32
	var B, C, D, a7, a8, cv, iQ, iR, iS, cw, iT, iU, iV, ae, bK, nl int32
	var iW, iX, dF, iY, bL, iZ, dG, i0, a9, dH, bM, dI, i1, i2, i3, i4 int32
	var cx, i5, i6, i7, i8, i9, ja, ba, cy, cz, nm, nn, cA, jb, jc, jd int32
	var je, jf, jg, bN, av, af, aw, bO, ax, ay, az, jh, cB, ji, jj, jk int32
	var jl, jm, jn, t, w, r, x, cC, jo, jp, cD, jq, jr, cE, js, jt int32
	var cF, ju, jv, cG, jw, jx, cH, jy, jz, no, jA, aL, bb, bc, np, jB int32
	var jC int32
	var dJ int64
	_, _, _, _, _, _, _, _, _, _, _ = jP, jW, kq, kt, ky, kS, lI, lM, lV, mj, nn
	u = 0
	jD = m.G0
	b = jD - 224
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jE {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	case 3:
		goto by
	case 4:
		goto bz
	default:
		jB = b
		jC = u
	}
bA:
	m.G0 = jB + 224
	return jC
h:
	np = *(*int32)(unsafe.Add(a, uint32(bc)+220))
	jB = bc
	jC = np
	goto bA
e:
	*(*int32)(unsafe.Add(a, uint32(aL)+56)) = -1
	Fn8363(m, aL)
	a = m.M
	bc = bb
	goto h
b:
	cC = *(*int32)(unsafe.Add(a, uint32(r)+216))
	if cC == 0 {
		goto u
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jo {
		goto u
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jp
	if jp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
u:
	cD = *(*int32)(unsafe.Add(a, uint32(r)+212))
	if cD == 0 {
		goto v
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jq {
		goto v
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jr
	if jr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
v:
	cE = *(*int32)(unsafe.Add(a, uint32(r)+208))
	if cE == 0 {
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < js {
		goto w
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jt
	if jt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
w:
	cF = *(*int32)(unsafe.Add(a, uint32(r)+204))
	if cF == 0 {
		goto x
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ju {
		goto x
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jv
	if jv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
x:
	cG = *(*int32)(unsafe.Add(a, uint32(r)+200))
	if cG == 0 {
		goto y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jw {
		goto y
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jx
	if jx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if cH == 0 {
		goto z
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jy {
		goto z
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jz
	if jz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
z:
	no = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if no == 0 {
		aL = t
		bb = r
		goto e
	}
	jA = m.G1
	Fn8476(m)
	a = m.M
	Fn8352(m, jA+85723, x, jA+1099)
	a = m.M
	aL = t
	bb = r
	goto e
i:
	jh = *(*int32)(unsafe.Add(a, uint32(af)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = bO
	if cB == 0 {
		goto A
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ji {
		goto A
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jj
	if jj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
A:
	if ay == 0 {
		goto B
	}
	jk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jk {
		goto B
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jl
	if jl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	if az == 0 {
		t = av
		w = af
		r = aw
		x = ax
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jm {
		t = av
		w = af
		r = aw
		x = ax
		goto b
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jn
	if jn != 0 {
		t = av
		w = af
		r = aw
		x = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	t = av
	w = af
	r = aw
	x = ax
	goto b
c:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = a8
	cv = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if cv == a8 {
		goto C
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iQ {
		goto C
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iR
	if iR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
C:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = iS
	cw = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if cw == iS {
		goto D
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iT {
		goto D
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iU
	if iU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
D:
	iV = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(iV)))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(iV))) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = bK
	if ae == bK {
		goto bB
	}
	nl = m.G5
	if ae != nl {
		goto bC
	}
bB:
	if ae == 0 {
		goto E
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iW {
		goto E
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iX
	if iX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	i0 = 0
	a9 = i0
	dH = bK
	bM = i0
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = dH
	Fn8458(m, a7, d+188, d+192, d+196)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < i1 {
		goto ar
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = i2
	if i2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
ar:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = dH
	if cx == i3 {
		goto F
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < i5 {
		goto F
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = i6
	if i6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
F:
	if bM == 0 {
		goto G
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < i7 {
		goto G
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = i8
	if i8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
G:
	if a9 == 0 {
		goto H
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < i9 {
		goto H
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ja
	if ja != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
H:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+196))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+188))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if cz == 0 {
		goto as
	}
	nm = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if nm == ba {
		goto as
	}
	nn = m.Env.PyException_SetTraceback(m, cz, ba)
	a = m.M
as:
	cA = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	*(*int32)(unsafe.Add(a, uint32(a7)+88)) = cz
	if cA == 0 {
		goto I
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jb {
		goto I
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jc
	if jc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
I:
	if cy == 0 {
		goto J
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jd {
		goto J
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = je
	if je != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
J:
	if ba == 0 {
		goto K
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jf {
		goto K
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jg
	if jg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
K:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = bN
	av = z
	af = a7
	aw = d
	bO = A
	ax = B
	ay = C
	az = D
	goto i
n:
	iJ = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	cs = *(*int32)(unsafe.Add(a, uint32(iJ)))
	nk = *(*int32)(unsafe.Add(a, uint32(q)+192))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = nk
	ct = *(*int32)(unsafe.Add(a, uint32(q)+188))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+196))
	if cs == 0 {
		goto L
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iK {
		goto L
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iL
	if iL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
L:
	if cu == 0 {
		goto M
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iM {
		goto M
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iN
	if iN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
M:
	if ct == 0 {
		z = F
		d = q
		v = G
		A = H
		B = as
		C = I
		D = J
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iO {
		z = F
		d = q
		v = G
		A = H
		B = as
		C = I
		D = J
		goto c
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iP
	if iP != 0 {
		z = F
		d = q
		v = G
		A = H
		B = as
		C = I
		D = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	z = F
	d = q
	v = G
	A = H
	B = as
	C = I
	D = J
	goto c
j:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = ii
	ij = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[149])))
	dA = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[150])))
	m3 = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, m2, dA, m3)
	a = m.M
	if bH == ii {
		goto bE
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ik {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ik + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = bH
	au = bH
bG:
	m7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m8 = m.G43
	if m7 == m8 {
		goto bH
	}
	a4 = 0
	bI = au
	iq = e + 164
	ir = -2147483648
bI:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = is
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = a4
	a5 = Fn8349(m, bI, iq, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = a5
	if a4 == is {
		goto N
	}
	it = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < it {
		goto N
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iu
	if iu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = 0
	iv = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < iv {
		goto at
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = iw
	if iw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
at:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = ix
	iy = 90
	if a5 == ix {
		z = R
		d = e
		v = K
		A = S
		B = iy
		C = T
		D = U
		goto c
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iz = m.Env.PyObject_IsInstance(m, m9, a5)
	a = m.M
	if iz == -1 {
		z = R
		d = e
		v = K
		A = S
		B = iy
		C = T
		D = U
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iA {
		goto au
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iB
	if iB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
au:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = iC
	if iz == iC {
		goto bJ
	}
	na = m.Env.PyThreadState_Get(m)
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(e)+212))
	nc = *(*int32)(unsafe.Add(a, uint32(e)+208))
	nd = *(*int32)(unsafe.Add(a, uint32(e)+204))
	Fn8380(m, na, nb, nc, nd)
	a = m.M
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = dC
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = dC
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = dC
	z = R
	d = e
	v = K
	A = S
	B = 91
	C = T
	D = U
	goto c
k:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(q)+200)) = hU
	ck = *(*int32)(unsafe.Add(a, uint32(q)+184))
	if ck == hU {
		goto O
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hV {
		goto O
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hW
	if hW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
O:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = hX
	cl = *(*int32)(unsafe.Add(a, uint32(q)+216))
	if cl == hX {
		goto P
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hY {
		goto P
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hZ
	if hZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
P:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+216)) = h0
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	mR = m.G72
	if dv == h0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	at = *(*int32)(unsafe.Add(a, uint32(mR)))
	if aK != at {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = 0
	cm = dv
bL:
	h8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h8 {
		goto Q
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = h9
	if h9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
Q:
	ia = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	cn = *(*int32)(unsafe.Add(a, uint32(ia)))
	m1 = *(*int32)(unsafe.Add(a, uint32(q)+192))
	*(*int32)(unsafe.Add(a, uint32(ia))) = m1
	co = *(*int32)(unsafe.Add(a, uint32(q)+188))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+196))
	if cn == 0 {
		goto R
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ib {
		goto R
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ic
	if ic != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
R:
	if cp == 0 {
		goto S
	}
	id = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < id {
		goto S
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ie
	if ie != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
S:
	if co == 0 {
		R = F
		e = q
		K = G
		S = H
		T = I
		U = J
		goto j
	}
	ig = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ig {
		R = F
		e = q
		K = G
		S = H
		T = I
		U = J
		goto j
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ih
	if ih != 0 {
		R = F
		e = q
		K = G
		S = H
		T = I
		U = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	R = F
	e = q
	K = G
	S = H
	T = I
	U = J
	goto j
f:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cj == 0 {
		F = l0
		Q = l1
		q = b
		G = c
		H = aa
		as = ab
		I = ac
		J = ad
		goto k
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hS {
		F = l0
		Q = l1
		q = b
		G = c
		H = aa
		as = ab
		I = ac
		J = ad
		goto k
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hT
	if hT != 0 {
		F = l0
		Q = l1
		q = b
		G = c
		H = aa
		as = ab
		I = ac
		J = ad
		goto k
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	F = l0
	Q = l1
	q = b
	G = c
	H = aa
	as = ab
	I = ac
	J = ad
	goto k
g:
	aa = a1
	ab = 85
	ac = a2
	ad = a3
	goto f
T:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cg == 0 {
		goto U
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hK {
		goto U
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hL
	if hL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
U:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hM
	ch = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ch == hM {
		goto V
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hN {
		goto V
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hO
	if hO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
V:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hP
	ci = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ci == hP {
		goto W
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hQ {
		goto W
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hR
	if hR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	R = l0
	e = b
	K = c
	S = ds
	T = dt
	U = du
	goto j
bM:
	Fn8336(m, dm)
	a = m.M
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dr
	Fn8336(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dr
	Fn8336(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dr
	mO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8459(m, l1, mO, mP, mQ)
	a = m.M
	ds = bD
	dt = bE
	du = bF
	goto T
av:
	hI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hI {
		aa = f
		ab = b7
		ac = g
		ad = h
		goto f
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hJ
	if hJ != 0 {
		aa = f
		ab = b7
		ac = g
		ad = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aa = f
	ab = b7
	ac = g
	ad = h
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	hE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hE {
		goto aw
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hF
	if hF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aw:
	if aJ == 0 {
		a1 = ca
		a2 = cb
		a3 = cc
		goto g
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hG {
		goto ax
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hH
	if hH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ds = ca
	dt = cb
	du = cc
	goto T
bN:
	mI = m.G1
	mJ = m.Env.Py_EnterRecursiveCall(m, mI+19140)
	a = m.M
	if mJ != 0 {
		goto ay
	}
	hD = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, ar, hu, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hD != 0 {
		aJ = hD
		goto X
	}
	mK = m.Env.PyErr_Occurred(m)
	a = m.M
	if mK != 0 {
		goto ay
	}
	mL = m.G1
	mM = m.G12
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	m.Env.PyErr_SetString(m, mN, mL+55227)
	a = m.M
ay:
	aJ = 0
	goto X
o:
	cf = 0
	Fn8336(m, cf)
	a = m.M
	Fn8336(m, cf)
	a = m.M
	Fn8336(m, cf)
	a = m.M
	hw = m.G1
	Fn8352(m, hw+85697, 86, hw+1099)
	a = m.M
	Fn8458(m, l1, b+216, b+184, b+200)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = do
	bG = m.Env.PyTuple_FromArray(m, b+160, int32(3))
	a = m.M
	if bG == cf {
		goto Y
	}
	Z = Fn8387(m, aI, bG)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hx {
		goto az
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hy
	if hy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	hz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hz {
		goto aA
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hA
	if hA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aA:
	if Z == 0 {
		goto Y
	}
	mz = m.G31
	if Z == mz {
		goto aB
	}
	mA = m.G30
	if Z == mA {
		goto aB
	}
	mB = m.G5
	if Z != mB {
		goto bO
	}
aB:
	mC = m.G31
	dp = base.B2i32(Z == mC)
bP:
	hB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hB {
		goto aC
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hC
	if hC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	if dp < 0 {
		goto Y
	}
	if dp != 0 {
		goto bM
	}
	mE = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8380(m, mE, dm, dn, do)
	a = m.M
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dq
Y:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8459(m, l1, mF, mG, mH)
	a = m.M
	a1 = bD
	a2 = bE
	a3 = bF
	goto g
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	mq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = mu
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = X
	mv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = mx
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	my = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = my
	bc = b
	goto h
aD:
	if bC == 0 {
		goto Z
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hl {
		goto Z
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hm
	if hm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Z:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hn
	cd = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cd == hn {
		goto aa
	}
	ho = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ho {
		goto aa
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hp
	if hp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aa:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hq
	ce = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ce == hq {
		goto ab
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hr {
		goto ab
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hs
	if hs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ab:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ht
	if ar == ht {
		ds = ca
		dt = cb
		du = cc
		goto T
	}
	mn = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[151])))
	mo = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(mo)+64))
	if hv != 0 {
		goto bN
	}
	mp = m.Env.PyObject_Call(m, ar, hu, int32(0))
	a = m.M
	aJ = mp
	goto X
d:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f4
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if b1 == f4 {
		goto ac
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < f5 {
		goto ac
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = f6
	if f6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ac:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f7
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if b2 == f7 {
		goto ad
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < f8 {
		goto ad
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = f9
	if f9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ad:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ga
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b3 == ga {
		goto ae
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gb {
		goto ae
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gc
	if gc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ae:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	lw = m.G70
	if ge == gd {
		av = l0
		af = l1
		aw = b
		bO = f
		ax = y
		ay = g
		az = h
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	an = *(*int32)(unsafe.Add(a, uint32(lw)))
	if aF == an {
		goto af
	}
	lx = *(*int32)(unsafe.Add(a, uint32(an)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(lx)+84))
	if gf&67108864 == 0 {
		goto bR
	}
	ly = Fn8469(m, aF, an)
	a = m.M
	db = ly
aE:
	if db == 0 {
		av = l0
		af = l1
		aw = b
		bO = f
		ax = y
		ay = g
		az = h
		goto i
	}
af:
	gk = m.G1
	Fn8352(m, gk+85697, y, gk+1099)
	a = m.M
	Fn8458(m, l1, b+212, b+208, b+204)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(b)+208))
	gl = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gl {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gl + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dc
	gm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(gm)+88))
	if ao != 0 {
		goto bT
	}
	gn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gn + 23644
	lG = m.G15
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_Format(m, lH, gn+76502, b)
	a = m.M
	z = l0
	d = b
	v = c
	A = f
	B = 82
	C = g
	D = h
	goto c
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if b0 == 0 {
		f = i
		y = j
		g = k
		h = l
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < f2 {
		f = i
		y = j
		g = k
		h = l
		goto d
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = f3
	if f3 != 0 {
		f = i
		y = j
		g = k
		h = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	f = i
	y = j
	g = k
	h = l
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c0
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fr
	if aW == fr {
		goto ah
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fs {
		goto ah
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ft
	if ft != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ah:
	if aV == 0 {
		goto ai
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fu {
		goto ai
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fv
	if fv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ai:
	if aX == 0 {
		goto aj
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fw {
		goto aj
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fx
	if fx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aj:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fy
	fz = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[149])))
	c1 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[152])))
	kZ = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, kY, c1, kZ)
	a = m.M
	if bs == fy {
		goto bU
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fA {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fA + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bs
	aC = bs
bW:
	k3 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[153])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(k4)+72))
	if fD == 0 {
		goto bX
	}
	k5 = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, aC, fC)
	a = m.M
	P = k5
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	fE = 95
	if P == 0 {
		t = l0
		w = l1
		r = b
		x = fE
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fF {
		goto aF
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fG
	if fG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fH
	k7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	k8 = m.G43
	if k7 == k8 {
		goto bZ
	}
	fM = b + 164
	bt = P
	aY = fH
	fN = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aY
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k9
	L = Fn8349(m, bt, fM, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
	if aY == 0 {
		goto ak
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fO {
		goto ak
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fP
	if fP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fQ {
		goto aG
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fR
	if fR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aG:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fS
	if L == fS {
		t = l0
		w = l1
		r = b
		x = fE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	la = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[154])))
	lb = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aD != lb {
		goto b1
	}
	lc = m.G5
	if am != lc {
		goto p
	}
	aE = L
l:
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[155])))
	if lq == 0 {
		goto aH
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(lr)+87)))
	if ls&64 != 0 {
		goto aH
	}
	lt = m.G23
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	c6 = 0
	Fn8385(m, lu, c6, c6, c6)
	a = m.M
	t = l0
	w = l1
	r = b
	x = 97
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = N
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < en {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = en + 1
b2:
	eo = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	s = m.Env.PyObject_VectorcallMethod(m, kj, b+160, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
	ep = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ep {
		goto aI
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eq
	if eq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if s != 0 {
		goto b3
	}
	f = n
	y = 74
	g = o
	h = p
	goto d
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ai
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bR == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < el {
		goto am
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = em
	if em != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bc = b
	goto h
m:
	i = be
	j = 73
	k = bf
	l = bg
	goto a
aJ:
	eg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eg {
		goto aK
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eh
	if eh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	ei = Fn8456(m, l0, bd, b+220)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ej {
		goto aL
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ek
	if ek != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if ei == 1 {
		goto b4
	}
	if ei != 0 {
		be = ah
		bf = ai
		bg = aj
		goto m
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	N = kh
	n = ah
	o = ai
	p = aj
	goto al
bz:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dJ
	ed = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aB
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ka = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = dJ
	kb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ka
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j9
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kb
	kd = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ke
	ee = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aB
	ef = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ef
	kf = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kg
	if l2 != 0 {
		ca = eb
		cb = ec
		cc = ed
		ar = ee
		bC = ef
		goto aD
	}
	bD = eb
	bE = ec
	bF = ed
	aI = ee
	goto o
by:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	if l2 != 0 {
		goto b5
	}
	i = cR
	j = 80
	k = cS
	l = cT
	goto a
bx:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d8
	if l2 == d8 {
		be = cO
		bf = cP
		bg = cQ
		goto m
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < d9 {
		N = l2
		n = cO
		o = cP
		p = cQ
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d9 + 1
	N = l2
	n = cO
	o = cP
	p = cQ
	goto al
aM:
	jT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(jT)+16))
	if bQ != 0 {
		goto b6
	}
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2 + 88341
	jU = m.G15
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, d2+76502, b+80)
	a = m.M
	be = ah
	bf = ai
	bg = aj
	goto m
b7:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+220))
	d0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < d0 {
		goto aN
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = d1
	if d1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	ah = aM
	ai = aN
	aj = aO
	goto aM
bw:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	if l2 != 0 {
		ah = dX
		ai = dY
		aj = dZ
		goto aM
	}
	i = dX
	j = 72
	k = dY
	l = dZ
	goto a
bv:
	jF = m.G5
	if l2 == jF {
		goto b8
	}
	dK = 70
	if l2 == 0 {
		t = l0
		w = l1
		r = b
		x = dK
		goto b
	}
	jG = m.G1
	jH = m.G10
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	m.Env.PyErr_SetString(m, jI, jG+77816)
	a = m.M
	t = l0
	w = l1
	r = b
	x = dK
	goto b
b8:
	jJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cI = jJ
b9:
	aA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if aA == 0 {
		goto ca
	}
	jK = m.G5
	if aA != jK {
		goto cb
	}
ca:
	dL = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if dL != 0 {
		cI = dL
		goto b9
	}
	cJ = 0
	aM = cJ
	aN = cJ
	aO = cJ
cc:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(jM)+84))
	if ag != 0 {
		goto cd
	}
	dO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dO + 50836
	jN = m.G15
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, dO+76502, b+64)
	a = m.M
	i = aM
	j = 72
	k = aN
	l = aO
	goto a
cb:
	dM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dM {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dM + 1
ce:
	cK = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < dN {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = dN + 1
cf:
	jL = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	aM = aA
	aN = cK
	aO = jL
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ag
	dP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dP {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dP + 1
cg:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jQ
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ag
	aP = m.Env.PyObject_VectorcallMethod(m, jS, b+160, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aP
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dQ {
		goto aO
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dR
	if dR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if aP == 0 {
		i = aM
		j = 72
		k = aN
		l = aO
		goto a
	}
	dS = Fn8456(m, l0, aP, b+220)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dT {
		goto aP
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dU
	if dU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if dS == 1 {
		goto ch
	}
	if dS == 0 {
		goto b7
	}
	f = aM
	y = 72
	g = aN
	h = aO
	goto d
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aN
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bP == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dV {
		goto an
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = dW
	if dW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bc = b
	goto h
b6:
	jX = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[159])))
	jY = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if d4 == 0 {
		goto ci
	}
	jZ = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, bQ, d3)
	a = m.M
	V = jZ
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	if V != 0 {
		goto ck
	}
	f = ah
	y = 73
	g = ai
	h = aj
	goto d
ci:
	j0 = m.Env.PyObject_GetAttr(m, bQ, d3)
	a = m.M
	V = j0
	goto cj
ck:
	j1 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[160])))
	j2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(j2)+64))
	if d6 == 0 {
		goto cl
	}
	j3 = m.G1
	j4 = m.Env.Py_EnterRecursiveCall(m, j3+19140)
	a = m.M
	if j4 != 0 {
		goto ao
	}
	d7 = 0
	cM = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, V, d5, d7)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cM == d7 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cM
	bd = cM
	goto aJ
cl:
	cN = m.Env.PyObject_Call(m, V, d5, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
	if cN != 0 {
		bd = cN
		goto aJ
	}
	be = ah
	bf = ai
	bg = aj
	goto m
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	be = ah
	bf = ai
	bg = aj
	goto m
cm:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 != 0 {
		goto ao
	}
	j6 = m.G1
	j7 = m.G12
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	m.Env.PyErr_SetString(m, j8, j6+55227)
	a = m.M
	goto ao
b5:
	ea = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ea {
		c0 = l2
		aV = cR
		aW = cS
		aX = cT
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ea + 1
	c0 = l2
	aV = cR
	aW = cS
	aX = cT
	goto ag
b3:
	er = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kk = m.G21
	if er == kk {
		goto cn
	}
	kl = m.G20
	if er != kl {
		goto co
	}
	es = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if es != 2 {
		bh = es
		goto aQ
	}
	et = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eu {
		ev = et
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eu + 1
	km = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ev = km
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ew {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ew + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bT
	bk = bS
	bl = bT
aR:
	eD = *(*int32)(unsafe.Add(a, uint32(s)))
	if eD <= 1073741823 {
		goto cr
	}
	ak = bk
	bn = b + 212
	bo = bl
q:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = cW
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cW
	eU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eU {
		O = ak
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eU + 1
	kB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	O = kB
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	eV = 75
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[161])))
	eW = Fn8466(m, O, kD)
	a = m.M
	if eW < 0 {
		i = n
		j = eV
		k = o
		l = p
		goto a
	}
	if eW == 0 {
		goto ct
	}
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[154])))
	eX = Fn8466(m, O, kF)
	a = m.M
	if eX < 0 {
		i = n
		j = eV
		k = o
		l = p
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eY {
		goto aS
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eZ
	if eZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aS:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e0
	if eX == e0 {
		goto aT
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e1
	kG = m.G1
	e2 = 77
	kH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = m.Env.PyObject_Repr(m, kH)
	a = m.M
	if bp == e1 {
		f = n
		y = e2
		g = o
		h = p
		goto d
	}
	kI = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[162])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	kK = m.G17
	if kJ != kK {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = bp
cv:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[163])))
	aR = m.Env.PyUnicode_Concat(m, kM, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aR
	if aR != 0 {
		goto cw
	}
	i = n
	j = 77
	k = o
	l = p
	goto a
aU:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	ak = eQ
	bn = eR
	bo = eT
	goto q
cr:
	eO = eD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eO
	eP = b + 212
	if eO != 0 {
		ak = bk
		bn = eP
		bo = bl
		goto q
	}
	eQ = bk
	eR = eP
	eS = s
	eT = bl
	goto aU
co:
	E = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = E
	bU = 74
	if E == 0 {
		i = n
		j = bU
		k = o
		l = p
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eE {
		goto aV
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eF
	if eF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aV:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cU
	ku = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ku)+112))
	aQ = m.T0[cV].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aQ
	if aQ == cU {
		eG = cU
		goto cx
	}
	bm = m.T0[cV].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bm
	if bm != 0 {
		goto cy
	}
	eG = 1
cx:
	eH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eH {
		goto aW
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eI
	if eI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	kv = Fn8463(m)
	a = m.M
	if kv != 0 {
		i = n
		j = bU
		k = o
		l = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eG
	eJ = m.G1
	if aQ != 0 {
		goto cz
	}
	eK = 30144
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eJ + eK
	kw = m.G25
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, eJ+59132, b+144)
	a = m.M
	i = n
	j = bU
	k = o
	l = p
	goto a
cB:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bi
	eB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eB {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eB + 1
cC:
	bj = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bj
	eC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eC {
		bk = bi
		bl = bj
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eC + 1
	bk = bi
	bl = bj
	goto aR
aQ:
	if bh < 3 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	kn = m.G1
	ko = m.G25
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_Format(m, kp, kn+122481, b+112)
	a = m.M
	i = n
	j = 74
	k = o
	l = p
	goto a
cn:
	ex = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ex == 2 {
		goto cB
	}
	bh = ex
	goto aQ
cD:
	ey = 74
	if bh < 0 {
		i = n
		j = ey
		k = o
		l = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	ez = m.G1
	if bh != 0 {
		goto cE
	}
	eA = 30144
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ez + eA
	kr = m.G25
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_Format(m, ks, ez+59132, b+128)
	a = m.M
	i = n
	j = ey
	k = o
	l = p
	goto a
cE:
	eA = 122975
	goto cF
cy:
	kz = m.T0[cV].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	kA = Fn8464(m, kz)
	a = m.M
	if kA < 0 {
		i = n
		j = bU
		k = o
		l = p
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(E)))
	if eL <= 1073741823 {
		goto cG
	}
	ak = aQ
	bn = b + 204
	bo = bm
	goto q
cz:
	eK = 122975
	goto cA
cG:
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eM
	eN = b + 204
	if eM == 0 {
		eQ = aQ
		eR = eN
		eS = E
		eT = bm
		goto aU
	}
	ak = aQ
	bn = eN
	bo = bm
	goto q
aT:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(kP)+16))
	if al != 0 {
		goto cH
	}
	fd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fd + 88341
	kQ = m.G15
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_Format(m, kR, fd+76502, b+96)
	a = m.M
	i = n
	j = 80
	k = o
	l = p
	goto a
ct:
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fb {
		goto aX
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fc
	if fc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	goto aT
cu:
	cX = Fn8467(m, bp, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cX
	if cX == 0 {
		f = n
		y = e2
		g = o
		h = p
		goto d
	}
	bq = cX
	goto cv
cw:
	e3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < e3 {
		goto aY
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = e4
	if e4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aY:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aR
	kN = m.G6
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	aS = Fn8349(m, kO, b+164, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aS
	Fn8336(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bV
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e5 {
		goto aZ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e6
	if e6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aZ:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e7
	e8 = 76
	if aS == e7 {
		i = n
		j = e8
		k = o
		l = p
		goto a
	}
	cY = 0
	Fn8385(m, aS, cY, cY, cY)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e9 {
		goto a0
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fa
	if fa != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	i = n
	j = e8
	k = o
	l = p
	goto a
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = al
	fe = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fe {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fe + 1
cI:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kT = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	kU = m.G36
	if kT != kU {
		goto cJ
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ff {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ff + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aT
	br = aT
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = al
	aU = m.Env.PyObject_VectorcallMethod(m, kW, b+160, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aU
	fg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fg {
		goto a1
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fh
	if fh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fi {
		goto a2
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fj
	if fj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a2:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fk
	fl = 80
	if aU == fk {
		i = n
		j = fl
		k = o
		l = p
		goto a
	}
	fm = Fn8456(m, l0, aU, b+220)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fn {
		goto a3
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fo
	if fo != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if fm == 1 {
		goto cM
	}
	if fm != 0 {
		i = n
		j = fl
		k = o
		l = p
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	c0 = kX
	aV = n
	aW = o
	aX = p
	goto ag
cJ:
	cZ = m.Env.PyNumber_Long(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cZ
	if cZ != 0 {
		br = cZ
		goto cL
	}
	i = n
	j = 80
	k = o
	l = p
	goto a
cM:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bW == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fp {
		goto ap
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fq
	if fq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	bc = b
	goto h
bU:
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB == 0 {
		goto a4
	}
	k0 = m.G11
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_GivenExceptionMatches(m, fB, k1)
	a = m.M
	if k2 != 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	t = l0
	w = l1
	r = b
	x = 95
	goto b
a4:
	c2 = Fn8355(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c2
	if c2 == 0 {
		t = l0
		w = l1
		r = b
		x = 95
		goto b
	}
	aC = c2
	goto bW
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
bX:
	k6 = m.Env.PyObject_GetAttr(m, aC, fC)
	a = m.M
	P = k6
	goto bY
bZ:
	bX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fI {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fI + 1
cO:
	fJ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fJ + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bY
	fK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fK {
		goto a5
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fL
	if fL != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a5:
	fM = b + 160
	bt = bY
	aY = bX
	fN = 2
	goto b0
r:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fY {
		fZ = aZ
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fY + 1
	lv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fZ = lv
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fZ
	if bZ == 0 {
		aL = l0
		bb = b
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < f0 {
		aL = l0
		bb = b
		goto e
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = f1
	if f1 != 0 {
		aL = l0
		bb = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	aL = l0
	bb = b
	goto e
p:
	fU = 96
	W = m.Env.PyObject_RichCompare(m, am, aD, int32(2))
	a = m.M
	if W == 0 {
		t = l0
		w = l1
		r = b
		x = fU
		goto b
	}
	lk = m.G31
	if W == lk {
		goto a6
	}
	ll = m.G30
	if W == ll {
		goto a6
	}
	lm = m.G5
	if W != lm {
		goto cR
	}
a6:
	ln = m.G31
	c5 = base.B2i32(W == ln)
cS:
	fV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fV {
		goto a7
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fW
	if fW != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a7:
	if c5 < 0 {
		t = l0
		w = l1
		r = b
		x = fU
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if c5 == 0 {
		aZ = fX
		goto r
	}
	aE = fX
	goto l
b1:
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ld = m.G35
	if c3 == ld {
		goto p
	}
	le = m.G36
	if c3 != le {
		goto cT
	}
	if am == aD {
		aE = L
		goto l
	}
	goto p
cT:
	lf = m.G37
	if c3 != lf {
		goto p
	}
	if am == aD {
		aE = L
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if c4 != lg {
		aZ = L
		goto r
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if lh != li {
		aZ = L
		goto r
	}
	if c4 == 1 {
		aE = L
		goto l
	}
	fT = 16
	lj = m.Env.Memcmp(m, am+fT, aD+fT, c4)
	a = m.M
	if lj == 0 {
		aE = L
		goto l
	}
	aZ = L
	goto r
cR:
	lo = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	c5 = lo
	goto cS
aH:
	c7 = 0
	Fn8385(m, aE, c7, c7, c7)
	a = m.M
	t = l0
	w = l1
	r = b
	x = 98
	goto b
bR:
	lz = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+84))
	if -1 < lA {
		goto s
	}
	if -1 < gf {
		goto s
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if lB&1073741824 == 0 {
		goto s
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if lC&64 == 0 {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)+172))
	if c8 == 0 {
		goto cU
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if gg < 1 {
		av = l0
		af = l1
		aw = b
		bO = f
		ax = y
		ay = g
		az = h
		goto i
	}
	c9 = c8 + 16
	gh = gg
cV:
	lD = *(*int32)(unsafe.Add(a, uint32(c9)))
	if lD == an {
		goto af
	}
	gi = gh + -1
	if gi == 0 {
		av = l0
		af = l1
		aw = b
		bO = f
		ax = y
		ay = g
		az = h
		goto i
	}
	c9 = c9 + 4
	gh = gi
	goto cV
s:
	lF = m.Env.PyErr_GivenExceptionMatches(m, aF, an)
	a = m.M
	db = lF
	goto aE
cU:
	da = aF
cW:
	if da == 0 {
		goto cX
	}
	gj = *(*int32)(unsafe.Add(a, uint32(da)+128))
	if gj != an {
		da = gj
		goto cW
	}
	goto af
cX:
	lE = m.G14
	db = base.B2i32(an == lE)
	goto aE
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ao
	gp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gp {
		gq = gm
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gp + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gq = lJ
cY:
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+68))
	if gr == 0 {
		gs = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = gs + 23221
		lK = m.G15
		lL = *(*int32)(unsafe.Add(a, uint32(lK)))
		lM = m.Env.PyErr_Format(m, lL, gs+76502, b+16)
		a = m.M
		z = l0
		d = b
		v = c
		A = f
		B = 82
		C = g
		D = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gr
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ao
	b4 = m.Env.PyObject_VectorcallMethod(m, lO, b+160, int32(-2147483646), int32(0))
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gt {
		goto a8
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gu
	if gu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if b4 == 0 {
		z = l0
		d = b
		v = c
		A = f
		B = 82
		C = g
		D = h
		goto c
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gv {
		goto a9
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gw
	if gw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
a9:
	gx = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	lP = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dd = lP
cZ:
	aG = *(*int32)(unsafe.Add(a, uint32(dd)))
	if aG == 0 {
		goto c0
	}
	lQ = m.G5
	if aG != lQ {
		goto c1
	}
c0:
	gy = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if gy != 0 {
		dd = gy
		goto cZ
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = de
	gB = de
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gB
	lS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(lS)+68))
	if ap != 0 {
		goto c3
	}
	gC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gC + 23221
	lT = m.G15
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, gC+76502, b+32)
	a = m.M
	aa = f
	ab = 84
	ac = g
	ad = h
	goto f
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aG
	gz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gz {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gz + 1
c4:
	df = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = df
	gA = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gA {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gA + 1
c5:
	lR = m.Env.PyException_GetTraceback(m, aG)
	a = m.M
	gB = lR
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ap
	gD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gD {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gD + 1
c6:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gE
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ap
	bu = m.Env.PyObject_VectorcallMethod(m, lX, b+160, int32(-2147483647), gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bu
	gF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gF {
		goto ba
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gG
	if gG != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ba:
	if bu == 0 {
		F = l0
		Q = l1
		q = b
		G = c
		H = f
		as = 84
		I = g
		J = h
		goto k
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gH {
		goto bb
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gI
	if gI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bb:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
	gJ = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[149])))
	dh = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[167])))
	lZ = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, lY, dh, lZ)
	a = m.M
	if bv == dg {
		goto c7
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gK {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gK + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bv
	aq = bv
c9:
	l6 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	l7 = m.G43
	if l6 == l7 {
		goto da
	}
	bw = aq
	gQ = gx
	a0 = 0
	gR = -2147483648
db:
	l8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a0
	l9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[168])))
	if aH == 0 {
		a1 = f
		a2 = g
		a3 = h
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gS {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gS + 1
dc:
	gT = m.Env.PyObject_Vectorcall(m, bw, gQ, gR, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gT
	if a0 == 0 {
		goto aq
	}
	gU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gU {
		goto aq
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gV
	if gV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gW {
		goto bc
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gX
	if gX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bc:
	gY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gY {
		goto bd
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gZ
	if gZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bd:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g0
	if gT == g0 {
		a1 = f
		a2 = g
		a3 = h
		goto g
	}
	ma = m.G1
	b7 = 85
	bx = *(*int32)(unsafe.Add(a, uint32(b)+216))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[169])))
	X = Fn8460(m, bx, mb)
	a = m.M
	if X == 0 {
		aa = f
		ab = b7
		ac = g
		ad = h
		goto f
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[170])))
	Y = Fn8460(m, bx, md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Y
	if Y == 0 {
		goto av
	}
	me = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mf = m.G43
	if me == mf {
		goto dd
	}
	by = Y
	g5 = gx
	dk = 0
	g6 = -2147483648
de:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dk
	bz = Fn8349(m, by, g5, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bz
	Fn8336(m, dk)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g7 {
		goto be
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = g8
	if g8 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
be:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g9
	if bz == g9 {
		goto av
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ha {
		goto bf
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hb
	if hb != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hc {
		goto bg
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hd
	if hd != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bg:
	Fn8465(m, l1, b+180, b+176, b+172)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(mg)+68))
	if bA != 0 {
		goto df
	}
	he = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = he + 23221
	mh = m.G15
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_Format(m, mi, he+76502, b+48)
	a = m.M
	bD = f
	bE = g
	bF = h
	aI = X
	goto o
c7:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto bh
	}
	l3 = m.G11
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, gL, l4)
	a = m.M
	if l5 != 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	a1 = f
	a2 = g
	a3 = h
	goto g
bh:
	di = Fn8355(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = di
	if di == 0 {
		a1 = f
		a2 = g
		a3 = h
		goto g
	}
	aq = di
	goto c9
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
da:
	b5 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gM {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gM + 1
dh:
	gN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gN {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gN + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b6
	gO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gO {
		goto bi
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gP
	if gP != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bi:
	bw = b6
	gQ = b + 160
	a0 = b5
	gR = 1
	goto db
dd:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < g1 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = g1 + 1
dj:
	g2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < g2 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = g2 + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b8
	g3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g3 {
		goto bj
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g4
	if g4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bj:
	by = b8
	g5 = b + 160
	dk = dj
	g6 = 1
	goto de
df:
	hf = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hf {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hf + 1
dl:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[171])))
	bB = m.Env.PyObject_VectorcallMethod(m, ml, b+160, int32(-2147483647), b9)
	a = m.M
	Fn8336(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	if bB == b9 {
		bD = f
		bE = g
		bF = h
		aI = X
		goto o
	}
	hg = Fn8456(m, l0, bB, b+220)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hh {
		goto bk
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hi
	if hi != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if hg == 1 {
		goto bQ
	}
	if hg != 0 {
		bD = f
		bE = g
		bF = h
		aI = X
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hj = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hj {
		goto bl
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = hk
	if hk != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	mm = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ca = f
	cb = g
	cc = h
	ar = X
	bC = mm
	goto aD
bO:
	mD = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	dp = mD
	goto bP
bK:
	mS = *(*int32)(unsafe.Add(a, uint32(at)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(mS)+84))
	if h1&67108864 == 0 {
		goto dm
	}
	mT = Fn8469(m, aK, at)
	a = m.M
	dz = mT
bm:
	if dz == 0 {
		goto n
	}
bn:
	h6 = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = h7
	if h6 == h7 {
		goto Q
	}
	cm = h6
	goto bL
dm:
	mU = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+84))
	if -1 < mV {
		goto t
	}
	if -1 < h1 {
		goto t
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aK)+84))
	if mW&1073741824 == 0 {
		goto t
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if mX&64 == 0 {
		goto t
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aK)+172))
	if dw == 0 {
		goto dn
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if h2 < 1 {
		goto n
	}
	dx = dw + 16
	h3 = h2
do:
	mY = *(*int32)(unsafe.Add(a, uint32(dx)))
	if mY == at {
		goto bn
	}
	h4 = h3 + -1
	if h4 == 0 {
		goto n
	}
	dx = dx + 4
	h3 = h4
	goto do
t:
	m0 = m.Env.PyErr_GivenExceptionMatches(m, aK, at)
	a = m.M
	dz = m0
	goto bm
dn:
	dy = aK
dp:
	if dy == 0 {
		goto dq
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(dy)+128))
	if h5 != at {
		dy = h5
		goto dp
	}
	goto bn
dq:
	mZ = m.G14
	dz = base.B2i32(at == mZ)
	goto bm
bE:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto bo
	}
	m4 = m.G11
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_GivenExceptionMatches(m, il, m5)
	a = m.M
	if m6 != 0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 0
	z = R
	d = e
	v = K
	A = S
	B = 90
	C = T
	D = U
	goto c
bo:
	dB = Fn8355(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = dB
	if dB != 0 {
		au = dB
		goto bG
	}
	z = R
	d = e
	v = K
	A = S
	B = 90
	C = T
	D = U
	goto c
dr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
bH:
	cq = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	im = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < im {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = im + 1
ds:
	in = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < in {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = in + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = cr
	io = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < io {
		goto bp
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ip
	if ip != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bp:
	a4 = cq
	bI = cr
	iq = e + 160
	ir = 1
	goto bI
bJ:
	iD = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[149])))
	dD = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[172])))
	nf = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, ne, dD, nf)
	a = m.M
	if bJ == 0 {
		goto du
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iE {
		a6 = bJ
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iE + 1
	a6 = bJ
bq:
	iG = 0
	nj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8385(m, a6, iG, iG, nj)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iH {
		goto br
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iI
	if iI != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = 0
bs:
	z = R
	d = e
	v = K
	A = S
	B = 93
	C = T
	D = U
	goto c
du:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto bt
	}
	ng = m.G11
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_GivenExceptionMatches(m, iF, nh)
	a = m.M
	if ni != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = 0
	goto bs
bt:
	dE = Fn8355(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = dE
	if dE == 0 {
		goto bs
	}
	a6 = dE
	goto bq
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
bC:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < iY {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = iY + 1
dw:
	bL = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if bL != 0 {
		goto dx
	}
	dG = 0
bu:
	a9 = dG
	dH = ae
	bM = dF
	goto bD
dx:
	iZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iZ {
		dG = bL
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = iZ + 1
	dG = bL
	goto bu
}
func Fn10231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, li, b, c, lj, lk, ll, en, eo, lm, ln, X, ep, eq, lo, lp int32
	var s, er, es, lq, et, lr, ls, lt, lu, lv, eu, ev, ew, ex, ey, ez int32
	var eA, u, lw, lx, ly, lz, eB, eC, lA, lB, lC, cF, cG, cH, eD, eE int32
	var eF, cI, eG, cJ, cK, eH, eI, eJ, cL, eK, lD, lE, lF, ai, eL, eM int32
	var eN, lG, aj, eO, eP, lH, lI, r, eQ, eR, lJ, eS, eT, eU, lK, lL int32
	var cM, eV, cN, eW, eX, eY, lM, Y, eZ, e0, lN, lO, aO, e1, e2, lP int32
	var e3, e4, lQ, cO, Z, lR, e5, cP, e6, cQ, e7, lS, v, w, x, lT int32
	var e8, cR, lU, e9, lV, lW, i, cS, lX, lY, aP, fa, bt, fb, lZ, l3 int32
	var l4, l5, fc, bu, fd, fe, ff, fg, l6, fh, cT, fi, fj, ak, al, am int32
	var l7, fk, l8, fl, l9, ma, fm, cU, mb, fn, mc, bv, fo, fp, md, q int32
	var fq, fr, me, mf, mg, aQ, fs, cV, cW, cX, aR, aa, mh, ft, cY, mi int32
	var fu, mj, mk, t, fv, ml, mm, mn, fw, aS, fx, fy, fz, fA, fB, fC int32
	var mo, mp, mq, mr, ms, mt, cZ, fD, fE, fF, c0, fG, fH, c1, mu, mv int32
	var fI, mw, mx, my, mz, mA, mB, mC, mD, mE, c2, c3, c4, c5, K, aT int32
	var aU, aV, aW, c6, ab, fJ, fK, fL, bw, fM, fN, fO, bx, fP, fQ, fR int32
	var y, c7, mF, fS, fT, fU, c8, fV, aX, fW, c9, fX, fY, by, bz, bA int32
	var fZ, f0, f1, da, an, db, ao, mG, dc, L, mH, f2, aY, f3, bB, f4 int32
	var mI, aZ, bC, bD, ac, f5, f6, mJ, mK, ap, f7, f8, f9, ga, gb, gc int32
	var dd, gd, ge, bE, gf, gg, N, de, gh, aq, gi, ar, gj, e, z, gk int32
	var mL, df, mM, a0, gl, gm, mN, mO, mP, gn, A, mQ, gp, mR, gq, mS int32
	var mT, g, gr, gs, mU, mV, mW, mX, gt, mY, gu, dg, gv, dh, di, gw int32
	var gx, dj, gy, mZ, a1, gz, dk, dl, gA, m0, gB, dm, as, m1, m2, m3 int32
	var bF, dn, gC, do, gD, m4, gE, dp, gF, m5, gG, a2, dq, m6, bG, gH int32
	var gI, m7, m8, bH, gJ, gK, gL, gM, gN, gO, bI, gP, B, gQ, gR, m9 int32
	var gS, dr, gT, gU, ds, gV, gW, gX, bJ, gY, gZ, g0, g1, g2, bK, g3 int32
	var g4, g5, bL, g6, g7, g8, g9, ha, hb, hc, a3, dt, at, au, hd, a4 int32
	var he, bM, hf, hg, hh, hi, hj, hk, hl, na, O, av, bN, hm, hn, ho int32
	var bO, hp, hq, hr, bP, hs, ht, hu, C, du, nb, hv, hw, hx, dv, hy int32
	var a5, hz, dw, hA, bQ, nc, hB, hC, hD, hE, hF, hG, hH, hI, dx, aw int32
	var a6, nd, hJ, ne, dy, nf, hK, hL, hM, bR, hN, hO, hP, hQ, hR, hS int32
	var ax, bS, bT, ng, nh, bU, hT, hU, hV, hW, hX, hY, ay, ni, dz, dA int32
	var nj, hZ, h0, h1, h2, nk, h3, nl, nm, nn, h4, p, h5, dB, dC, a7 int32
	var a8, a9, h6, h7, h8, h9, dD, dE, dF, dG, no, dH, P, np, ia, ba int32
	var ib, bV, ic, nq, bW, bX, bb, ad, id, ie, nr, ns, az, ig, ih, ii int32
	var ij, ik, il, dI, im, in, nt, nu, nv, nw, nx, ny, bY, io, ip, Q int32
	var dJ, iq, aA, ir, aB, is, f, D, it, nz, dK, nA, bc, iu, iv, nB int32
	var nC, nD, iw, E, nE, ix, nF, iy, nG, nH, h, iz, iA, nI, nJ, nK int32
	var nL, iB, nM, iC, dL, iD, dM, dN, iE, iF, dO, iG, nN, bd, iH, dP int32
	var dQ, iI, nO, iJ, dR, aC, nP, nQ, nR, bZ, dS, iK, dT, iL, nS, iM int32
	var dU, iN, nT, iO, be, dV, nU, b0, iP, iQ, nV, nW, b1, iR, iS, iT int32
	var iU, iV, iW, b2, iX, F, iY, iZ, nX, i0, dW, i1, i2, dX, i3, i4 int32
	var i5, b3, i6, i7, i8, i9, ja, b4, jb, jc, jd, b5, nY, je, b6, b7 int32
	var jf, jg, jh, ji, jj, jk, aD, jl, jm, dY, dZ, d0, jn, bf, bg, jo int32
	var b8, jp, jq, jr, js, jt, ju, jv, nZ, aE, aF, b9, jw, jx, jy, ca int32
	var jz, jA, jB, cb, jC, jD, jE, G, d1, n0, jF, jG, jH, d2, jI, bh int32
	var jJ, d3, jK, cc, n1, cd, ce, jL, jM, jN, jO, jP, jQ, aG, cf, cg int32
	var n2, n3, ch, jR, jS, jT, jU, jV, jW, ae, d4, d5, d6, d7, d8, d9 int32
	var ea, jX, jY, bi, bj, n4, jZ, n5, eb, n6, j0, j1, j2, ci, j3, j4 int32
	var j5, j6, j7, j8, aH, cj, ck, n7, n8, cl, j9, ka, kb, kc, kd, ke int32
	var cm, kf, cn, ec, ed, ee, ef, eg, kg, co, n9, cp, cq, kh, ki, kj int32
	var kk, kl, km, cr, kn, ko, kp, cs, kq, kr, ks, ct, kt, ku, bk, oa int32
	var R, bl, aI, aJ, kv, bm, bn, bo, cu, kw, kx, ky, cv, kz, kA, kB int32
	var kC, kD, cw, kE, kF, kG, kH, kI, kJ, ob, af, S, oc, kK, od, oe int32
	var of, og, oh, eh, kL, ei, kM, oi, kN, ej, kO, oj, ok, ek, ol, aK int32
	var kP, kQ, om, on, cx, kR, kS, oo, kT, kU, kV, aL, cy, cz, op, oq int32
	var cA, kW, kX, kY, kZ, k0, k1, el, or, H, I, k2, cB, k3, k4, k5 int32
	var k6, k7, k8, k, l, j, n, o, cC, k9, la, T, U, J, V, W int32
	var cD, lb, lc, aM, bp, ag, bq, br, cE, ld, le, os, ot, ah, aN, bs int32
	var ou, lf, lg int32
	var lh, em int64
	_, _, _, _, _, _ = m8, nh, nW, n3, n8, oq
	d = 0
	li = m.G0
	b = li - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lj {
	case 0:
		goto b3
	case 1:
		goto b4
	case 2:
		goto b5
	case 3:
		goto b6
	default:
		lf = b
		lg = d
	}
b7:
	m.G0 = lf + 64
	return lg
m:
	ou = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	lf = bs
	lg = ou
	goto b7
b:
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = -1
	Fn10033(m, ah)
	a = m.M
	bs = aN
	goto m
c:
	cE = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	if cE == 0 {
		goto t
	}
	ld = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ld {
		goto t
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = le
	if le != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
t:
	os = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	if os == 0 {
		ah = aM
		aN = ag
		goto b
	}
	ot = m.G1
	Fn10202(m)
	a = m.M
	Fn10022(m, ot+14236, bq, br)
	a = m.M
	ah = aM
	aN = ag
	goto b
d:
	cD = *(*int32)(unsafe.Add(a, uint32(J)+44))
	if cD == 0 {
		aM = T
		bp = U
		ag = J
		bq = V
		br = W
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lb {
		aM = T
		bp = U
		ag = J
		bq = V
		br = W
		goto c
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = lc
	if lc != 0 {
		aM = T
		bp = U
		ag = J
		bq = V
		br = W
		goto c
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	aM = T
	bp = U
	ag = J
	bq = V
	br = W
	goto c
a:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if cC == 0 {
		T = k
		U = l
		J = j
		V = n
		W = o
		goto d
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < k9 {
		T = k
		U = l
		J = j
		V = n
		W = o
		goto d
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = la
	if la != 0 {
		T = k
		U = l
		J = j
		V = n
		W = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	T = k
	U = l
	J = j
	V = n
	W = o
	goto d
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cu == 0 {
		goto u
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kw {
		goto u
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kx
	if kx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
u:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ky
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cv == ky {
		goto v
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kz {
		goto v
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kA
	if kA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
v:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kB
	if bl == kB {
		goto w
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kC {
		goto w
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kD
	if kD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
w:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cw == 0 {
		goto x
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kE {
		goto x
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kF
	if kF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
x:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kG
	if bo == kG {
		goto y
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kH {
		goto y
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kI
	if kI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
y:
	kJ = *(*int32)(unsafe.Add(a, uint32(R)+88))
	ob = m.G70
	if kJ == 0 {
		H = aI
		I = aJ
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	S = *(*int32)(unsafe.Add(a, uint32(ob)))
	if af == S {
		goto z
	}
	oc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(oc)+84))
	if kK&67108864 == 0 {
		goto b8
	}
	od = Fn10220(m, af, S)
	a = m.M
	ek = od
a0:
	if ek == 0 {
		H = aI
		I = aJ
		goto e
	}
z:
	ol = m.G1
	Fn10022(m, ol+14105, aI, aJ)
	a = m.M
	Fn10204(m, R, b+48, b+40, b+44)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kP {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = kP + 1
b9:
	kQ = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = om
	on = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	cx = m.Env.PyObject_VectorcallMethod(m, on, b+56, int32(-2147483646), int32(0))
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kR {
		goto a1
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kS
	if kS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a1:
	oo = m.G1
	if cx != 0 {
		goto ca
	}
	H = 300
	I = oo + 1667
e:
	k2 = *(*int32)(unsafe.Add(a, uint32(R)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = kv
	if cB == 0 {
		goto A
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < k3 {
		goto A
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = k4
	if k4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
A:
	if bm == 0 {
		goto B
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < k5 {
		goto B
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = k6
	if k6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
B:
	if bn == 0 {
		k = l0
		l = R
		j = b
		n = H
		o = I
		goto a
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < k7 {
		k = l0
		l = R
		j = b
		n = H
		o = I
		goto a
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = k8
	if k8 != 0 {
		k = l0
		l = R
		j = b
		n = H
		o = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	k = l0
	l = R
	j = b
	n = H
	o = I
	goto a
C:
	kg = *(*int32)(unsafe.Add(a, uint32(cn)+92))
	co = *(*int32)(unsafe.Add(a, uint32(kg)))
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(kg))) = n9
	cp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if co == 0 {
		goto D
	}
	kh = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kh {
		goto D
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ki
	if ki != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
D:
	if cq == 0 {
		goto E
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kj {
		goto E
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = kk
	if kk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
E:
	if cp == 0 {
		goto F
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kl {
		goto F
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = km
	if km != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
F:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cr == 0 {
		goto G
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kn {
		goto G
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ko
	if ko != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
G:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kp
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cs == kp {
		goto H
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kq {
		goto H
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kr
	if kr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
H:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ks
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ct == ks {
		goto I
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kt {
		goto I
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ku
	if ku != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
I:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk
	oa = m.G1
	R = cn
	bl = bk
	aI = ec
	aJ = oa + 1667
	kv = ed
	bm = ee
	bn = ef
	bo = eg
	goto aZ
a2:
	Fn10215(m, p, dF, dE, dG)
	a = m.M
	cn = p
	ec = 286
	ed = a7
	ee = a8
	ef = a9
	eg = kf
	goto C
a3:
	kf = 0
	goto a2
a4:
	Fn10204(m, aF, b+4, b+8, b+12)
	a = m.M
	n4 = m.G5
	jZ = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < jZ {
		goto cb
	}
	n5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n5))) = jZ + 1
cb:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n6
	j0 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < j0 {
		goto a5
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = j1
	if j1 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
a5:
	j2 = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	ci = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = jY
	if ci == 0 {
		goto J
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		goto J
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j4
	if j4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	if bj == 0 {
		goto K
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < j5 {
		goto K
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = j6
	if j6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
K:
	if bi == 0 {
		goto L
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < j7 {
		goto L
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = j8
	if j8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
L:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ck == 0 {
		goto a6
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	if n7 == aH {
		goto a6
	}
	n8 = m.Env.PyException_SetTraceback(m, ck, aH)
	a = m.M
a6:
	cl = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	*(*int32)(unsafe.Add(a, uint32(aF)+88)) = ck
	if cl == 0 {
		goto M
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j9 {
		goto M
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ka
	if ka != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
M:
	if cj == 0 {
		goto N
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kb {
		goto N
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kc
	if kc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
N:
	if aH == 0 {
		goto O
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kd {
		goto O
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ke
	if ke != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
O:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	cn = aF
	ec = 291
	ed = dY
	ee = dZ
	ef = d0
	eg = cm
	goto C
n:
	jX = 0
	jY = jF
	bi = jX
	bj = jX
	goto a4
P:
	R = d4
	bl = d5
	aI = d6
	aJ = d7
	kv = d8
	bm = d9
	bn = ea
	bo = 0
	goto aZ
a7:
	jo = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jn
	if b8 == 0 {
		goto Q
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jp {
		goto Q
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jq
	if jq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
Q:
	if bf == 0 {
		goto R
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jr {
		goto R
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = js
	if js != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	if bg == 0 {
		goto S
	}
	jt = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jt {
		goto S
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ju
	if ju != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
S:
	jv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nZ = m.G5
	if jv == nZ {
		goto cc
	}
	aE = 0
	Fn10055(m, jv, aE, aE)
	a = m.M
	aF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b9 == aE {
		goto T
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jw {
		goto T
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jx
	if jx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
T:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jy
	ca = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ca == jy {
		goto U
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jz {
		goto U
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jA
	if jA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
U:
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jB
	cb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cb == jB {
		goto V
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jC {
		goto V
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jD
	if jD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
V:
	jE = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	G = *(*int32)(unsafe.Add(a, uint32(jE)))
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(jE))) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d1
	if G == d1 {
		goto cd
	}
	n0 = m.G5
	if G != n0 {
		goto ce
	}
cd:
	jF = 0
	if G == jF {
		goto n
	}
	jG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jG {
		goto n
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jH
	if jH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto n
a8:
	dD = h5
	dE = h6
	dF = h8
	dG = h9
a9:
	switch dD {
	case 0:
		goto cf
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+88))
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	if Q != 0 {
		goto cg
	}
	iq = 0
	f = iq
	D = iq
W:
	it = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[175])))
	dK = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[176])))
	nA = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, nz, dK, nA)
	a = m.M
	if bc == 0 {
		goto ch
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iu {
		E = bc
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = iu + 1
	E = bc
ba:
	nE = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[177])))
	nF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if iy == 0 {
		goto ci
	}
	nG = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, E, ix)
	a = m.M
	h = nG
cj:
	if h == 0 {
		kf = E
		goto a2
	}
	iz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iz {
		goto bb
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iA
	if iA != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bb:
	if f == h {
		b0 = 1
		goto X
	}
	nI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+84))
	if -1 < nJ {
		goto Y
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if nK&64 == 0 {
		goto Y
	}
	nL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(nL)+84))
	if -1 < iB {
		goto bc
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if nM&64 == 0 {
		goto bc
	}
	iC = 1
	if f == h {
		bd = iC
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if dL == 0 {
		goto ck
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if 1 <= iD {
		goto cl
	}
	iH = 0
cm:
	b0 = iH
X:
	iP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iP {
		goto bd
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iQ
	if iQ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bd:
	if Q == 0 {
		goto be
	}
	nV = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if nV == D {
		goto be
	}
	nW = m.Env.PyException_SetTraceback(m, Q, D)
	a = m.M
be:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = Q
	if b1 == 0 {
		goto Z
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iR {
		goto Z
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iS
	if iS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
Z:
	if f == 0 {
		goto aa
	}
	iT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iT {
		goto aa
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iU
	if iU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	if D == 0 {
		goto ab
	}
	iV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iV {
		goto ab
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iW
	if iW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b2
	if b0 != 0 {
		goto cn
	}
	Fn10215(m, p, dF, dE, dG)
	a = m.M
	cn = p
	ec = 284
	ed = a7
	ee = a8
	ef = a9
	eg = b2
	goto C
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h1
	Fn10204(m, c6, b+16, b+20, b+24)
	a = m.M
	nk = m.G5
	h3 = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < h3 {
		goto co
	}
	nl = m.G5
	*(*int32)(unsafe.Add(a, uint32(nl))) = h3 + 1
co:
	nm = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = nm
	nn = m.G1
	h4 = 0
	p = c6
	h5 = h4
	dB = aT
	dC = nn + 1667
	a7 = aU
	a8 = aV
	a9 = aW
	h6 = d
	h7 = h4
	h8 = d
	h9 = d
	goto a8
o:
	hZ = 0
	h0 = hZ
	h1 = hZ
	h2 = fS
	goto bf
ac:
	Fn10215(m, l1, ao, db, an)
	a = m.M
	nj = m.G1
	d4 = l1
	d5 = dz
	d6 = dA
	d7 = nj + 1667
	d8 = by
	d9 = bz
	ea = bA
	goto P
bg:
	dz = 0
	dA = 286
	goto ac
bh:
	he = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hd
	if bM == 0 {
		goto ad
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hf {
		goto ad
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hg
	if hg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ad:
	if a4 == 0 {
		goto ae
	}
	hh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hh {
		goto ae
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hi
	if hi != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ae:
	if a3 == 0 {
		goto af
	}
	hj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hj {
		goto af
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hk
	if hk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
af:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	na = m.G5
	if hl == na {
		goto cp
	}
	O = 0
	Fn10055(m, hl, O, O)
	a = m.M
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bN == O {
		goto ag
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hm {
		goto ag
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hn
	if hn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ag:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ho
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bO == ho {
		goto ah
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hp {
		goto ah
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hq
	if hq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ah:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hr
	bP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bP == hr {
		goto ai
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hs {
		goto ai
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ht
	if ht != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ai:
	hu = *(*int32)(unsafe.Add(a, uint32(av)+92))
	C = *(*int32)(unsafe.Add(a, uint32(hu)))
	du = 0
	*(*int32)(unsafe.Add(a, uint32(hu))) = du
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
	if C == du {
		goto cq
	}
	nb = m.G5
	if C != nb {
		goto cr
	}
cq:
	hv = 0
	if C == hv {
		goto aj
	}
	hw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hw {
		goto aj
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hx
	if hx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	hI = 0
	dx = hv
	aw = hI
	a6 = hI
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	Fn10204(m, av, b+24, b+28, b+32)
	a = m.M
	nd = m.G5
	hJ = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < hJ {
		goto ct
	}
	ne = m.G5
	*(*int32)(unsafe.Add(a, uint32(ne))) = hJ + 1
ct:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = nf
	hK = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hK {
		goto bi
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = hL
	if hL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bi:
	hM = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = dx
	if bR == 0 {
		goto ak
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hN {
		goto ak
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hO
	if hO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ak:
	if aw == 0 {
		goto al
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hP {
		goto al
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hQ
	if hQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
al:
	if a6 == 0 {
		goto am
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hR {
		goto am
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hS
	if hS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
am:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bT == 0 {
		goto bj
	}
	ng = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	if ng == ax {
		goto bj
	}
	nh = m.Env.PyException_SetTraceback(m, bT, ax)
	a = m.M
bj:
	bU = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = bT
	if bU == 0 {
		goto an
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hT {
		goto an
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hU
	if hU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
an:
	if bS == 0 {
		goto ao
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hV {
		goto ao
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hW
	if hW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ao:
	if ax == 0 {
		goto ap
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hX {
		goto ap
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hY
	if hY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ap:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	ni = m.G1
	d4 = av
	d5 = ay
	d6 = 291
	d7 = ni + 1667
	d8 = dt
	d9 = at
	ea = au
	goto P
bk:
	da = fX
	an = fY
	db = fZ
	ao = f0
bl:
	switch da {
	case 0:
		goto cu
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	de = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	if N != 0 {
		goto cv
	}
	gh = 0
	e = gh
	z = gh
aq:
	gk = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[175])))
	df = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[176])))
	mM = *(*int32)(unsafe.Add(a, uint32(df)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, mL, df, mM)
	a = m.M
	if a0 == 0 {
		goto cw
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gl {
		A = a0
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gl + 1
	A = a0
bm:
	mQ = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[177])))
	mR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if gq == 0 {
		goto cx
	}
	mS = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, A, gp)
	a = m.M
	g = mS
cy:
	if g != 0 {
		goto cz
	}
	dz = A
	dA = 286
	goto ac
g:
	c6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	if K == ab {
		goto ar
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fJ {
		goto ar
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fK
	if fK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fL
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bw == fL {
		goto as
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fM {
		goto as
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fN
	if fN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
as:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fO
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bx == fO {
		goto at
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fP {
		goto at
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fQ
	if fQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
at:
	fR = *(*int32)(unsafe.Add(a, uint32(c6)+92))
	y = *(*int32)(unsafe.Add(a, uint32(fR)))
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(fR))) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c7
	if y == c7 {
		goto cA
	}
	mF = m.G5
	if y != mF {
		goto cB
	}
cA:
	fS = 0
	if y == fS {
		goto o
	}
	fT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fT {
		goto o
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fU
	if fU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto o
au:
	K = 0
	aT = c2
	aU = c3
	aV = c4
	aW = c5
	goto g
bn:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10215(m, aR, mz, mA, mB)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9988(m, mC)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9988(m, mD)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9988(m, mE)
	a = m.M
	c2 = 275
	c3 = cV
	c4 = cW
	c5 = cX
	goto au
p:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c0
	if aQ == c0 {
		K = c0
		aT = fq
		aU = ak
		aV = al
		aW = am
		goto g
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fG {
		goto bo
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fH
	if fH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bo:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	mu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mu
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	mv = m.G5
	fI = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < fI {
		goto cC
	}
	mw = m.G5
	*(*int32)(unsafe.Add(a, uint32(mw))) = fI + 1
cC:
	mx = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mx
	my = m.G31
	fX = 0
	fY = d
	by = ak
	bz = al
	bA = am
	fZ = d
	f0 = d
	f1 = my
	goto bk
cD:
	cZ = fs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fE = cZ
cF:
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fF
	if fF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto p
bp:
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	Fn9988(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9988(m, aa)
	a = m.M
	Fn9988(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn10214(m, aR, b+24, b+20, b+16)
	a = m.M
	Fn10204(m, aR, b+36, b+32, b+28)
	a = m.M
	mh = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[178])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mi = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(mi)+72))
	if fu == aa {
		goto cG
	}
	mj = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, cY, ft)
	a = m.M
	t = mj
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if t == 0 {
		goto bn
	}
	fv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fv {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fv + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	ml = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ml
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[179])))
	fw = 0
	aS = m.Env.PyObject_VectorcallMethod(m, mn, b+56, int32(-2147483646), fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	Fn9988(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fx {
		goto bq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fy
	if fy != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bq:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fz
	if aS == fz {
		goto bn
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fA {
		goto br
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fB
	if fB != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
br:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	mo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10215(m, aR, mo, mp, mq)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10050(m, aR, mr, ms, mt)
	a = m.M
	K = fC
	aT = 272
	aU = cV
	aV = cW
	aW = cX
	goto g
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	fq = 275
	if q == 0 {
		c2 = fq
		c3 = ak
		c4 = al
		c5 = am
		goto au
	}
	fr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fr {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fr + 1
cJ:
	me = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = me
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aQ = m.Env.PyObject_VectorcallMethod(m, mg, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	fs = *(*int32)(unsafe.Add(a, uint32(q)))
	if fs < 1073741824 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto p
cK:
	md = m.Env.PyObject_GetAttr(m, cU, fm)
	a = m.M
	q = md
	goto bs
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bv == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fo {
		goto av
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fp
	if fp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bs = b
	goto m
q:
	l7 = m.G31
	fk = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < fk {
		goto cM
	}
	l8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(l8))) = fk + 1
cM:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fl
	l9 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l9
	ma = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[178])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mb = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if fn == fl {
		goto cK
	}
	mc = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, cU, fm)
	a = m.M
	q = mc
	goto bs
bt:
	eI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eI {
		goto bu
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eJ
	if eJ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if eH != 0 {
		goto cN
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cL
	eK = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lD
	lE = m.G6
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	ai = Fn10021(m, lF, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn9988(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cL
	if ai != 0 {
		goto cO
	}
	aM = l0
	bp = l1
	ag = b
	bq = 264
	br = eK + 1667
	goto c
cP:
	p = l1
	h5 = 1
	dB = eB
	dC = eC
	a7 = ey
	a8 = ez
	a9 = eA
	h6 = cG
	h7 = lz
	h8 = cF
	h9 = cH
	goto a8
b6:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	em = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = em
	eF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = em
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cJ
	if l2 != 0 {
		a3 = cJ
		dt = eD
		at = eE
		au = eF
		hd = cK
		a4 = cI
		goto bh
	}
	fX = 1
	fY = cJ
	by = eD
	bz = eE
	bA = eF
	fZ = cK
	f0 = cI
	f1 = eG
	goto bk
b5:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = lh
	eA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	lw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	lx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = lh
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ly
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lx
	lz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lC
	cF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 == u {
		goto cP
	}
	aD = l1
	jl = eB
	jm = eC
	dY = ey
	dZ = ez
	d0 = eA
	jn = cG
	bf = cF
	bg = cH
	goto a7
b4:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		ak = ev
		al = ew
		am = ex
		goto q
	}
	cV = ev
	cW = ew
	cX = ex
	goto bp
b3:
	lk = m.G5
	if l2 == lk {
		goto cQ
	}
	ll = m.G1
	en = 248
	if l2 != 0 {
		goto cR
	}
	k = l0
	l = l1
	j = b
	n = en
	o = ll + 1667
	goto a
cQ:
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ep + 1
cS:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eq
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	s = m.Env.PyObject_VectorcallMethod(m, lp, b+56, int32(-2147483647), eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	er = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < er {
		goto bv
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = es
	if es != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	lq = m.G1
	et = 263
	if s != 0 {
		goto cT
	}
	k = l0
	l = l1
	j = b
	n = et
	o = lq + 1667
	goto a
cR:
	eo = m.G1
	lm = m.G10
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	m.Env.PyErr_SetString(m, ln, eo+77816)
	a = m.M
	k = l0
	l = l1
	j = b
	n = en
	o = eo + 1667
	goto a
cT:
	lr = m.G31
	if s == lr {
		goto bw
	}
	ls = m.G30
	if s == ls {
		goto bw
	}
	lt = m.G5
	if s != lt {
		goto cU
	}
bw:
	lu = m.G31
	eH = base.B2i32(s == lu)
	goto bt
cU:
	lv = m.G1
	eu = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= eu {
		eH = eu
		goto bt
	}
	k = l0
	l = l1
	j = b
	n = et
	o = lv + 1667
	goto a
cN:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eO {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eO + 1
cV:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eP
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	r = m.Env.PyObject_VectorcallMethod(m, lI, b+56, int32(-2147483647), eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	eQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eQ {
		goto bx
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eR
	if eR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bx:
	lJ = m.G1
	eS = 266
	if r != 0 {
		goto cW
	}
	k = l0
	l = l1
	j = b
	n = eS
	o = lJ + 1667
	goto a
cO:
	eL = 0
	Fn10055(m, ai, eL, eL)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eM {
		goto by
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eN
	if eN != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	lG = m.G1
	T = l0
	U = l1
	J = b
	V = 264
	W = lG + 1667
	goto d
cW:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eT + 1
cX:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eU
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	cM = m.Env.PyObject_VectorcallMethod(m, lL, b+56, int32(-2147483647), eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	eV = *(*int32)(unsafe.Add(a, uint32(r)))
	if eV < 1073741824 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lM = m.G1
	if cM != 0 {
		goto cZ
	}
	k = l0
	l = l1
	j = b
	n = eS
	o = lM + 1667
	goto a
cY:
	cN = eV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN == 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	eX = cN
c1:
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eY
	if eY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto aw
c0:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eW {
		goto aw
	}
	eX = eW
	goto c1
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cM
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	eZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eZ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eZ + 1
c2:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e0
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	aO = m.Env.PyObject_VectorcallMethod(m, lO, b+56, int32(-2147483647), e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	e1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e1 {
		goto bz
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e2
	if e2 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lP = m.G1
	if aO == 0 {
		k = l0
		l = l1
		j = b
		n = 267
		o = lP + 1667
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e3 {
		goto bA
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e4
	if e4 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bA:
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cO = lQ
c3:
	Z = *(*int32)(unsafe.Add(a, uint32(cO)))
	if Z == 0 {
		goto c4
	}
	lR = m.G5
	if Z != lR {
		goto c5
	}
c4:
	e5 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if e5 != 0 {
		cO = e5
		goto c3
	}
	cP = 0
	v = cP
	w = cP
	x = cP
c6:
	lT = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[178])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lU = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if e9 == 0 {
		goto c7
	}
	lV = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, cR, e8)
	a = m.M
	i = lV
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	cS = 270
	if i == 0 {
		c2 = cS
		c3 = v
		c4 = w
		c5 = x
		goto au
	}
	lX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lY = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if lX != lY {
		goto c9
	}
	fa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fa <= bt {
		goto bB
	}
	if bt <= fa>>1 {
		goto bB
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fb {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fb + 1
da:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bt + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(lZ+bt<<2))) = aP
r:
	ff = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ff {
		goto bC
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fg
	if fg != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fh = Fn10201(m, l0, l6, b+52)
	a = m.M
	if fh == 1 {
		goto cL
	}
	if fh != 0 {
		cV = v
		cW = w
		cX = x
		goto bp
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fi = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fi {
		ak = v
		al = w
		am = x
		goto q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = fj
	if fj != 0 {
		ak = v
		al = w
		am = x
		goto q
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	ak = v
	al = w
	am = x
	goto q
c5:
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e6 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = e6 + 1
db:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < e7 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = e7 + 1
dc:
	lS = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	v = Z
	w = cQ
	x = lS
	goto c6
c7:
	lW = m.Env.PyObject_GetAttr(m, cR, e8)
	a = m.M
	i = lW
	goto c8
c9:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	fc = 0
	bu = m.Env.PyObject_VectorcallMethod(m, l5, b+56, int32(-2147483646), fc)
	a = m.M
	if bu == fc {
		K = i
		aT = cS
		aU = v
		aV = w
		aW = x
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fd {
		goto r
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fe
	if fe != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto r
bB:
	l3 = m.Env.PyList_Append(m, i, aP)
	a = m.M
	if 0 <= l3 {
		goto r
	}
	K = i
	aT = cS
	aU = v
	aV = w
	aW = x
	goto g
cG:
	mk = m.Env.PyObject_GetAttr(m, cY, ft)
	a = m.M
	t = mk
	goto cH
cE:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto p
	}
	fE = fD
	goto cF
cB:
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fV {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fV + 1
dd:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if aX != 0 {
		goto de
	}
	c9 = 0
bD:
	h0 = c8
	h1 = c9
	h2 = y
	goto bf
de:
	fW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fW {
		c9 = aX
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fW + 1
	c9 = aX
	goto bD
bE:
	da = 1
	an = aZ
	db = bC
	ao = bD
	goto bl
cu:
	mG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dc = mG
df:
	L = *(*int32)(unsafe.Add(a, uint32(dc)))
	if L == 0 {
		goto dg
	}
	mH = m.G5
	if L != mH {
		goto dh
	}
dg:
	f2 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if f2 != 0 {
		dc = f2
		goto df
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY
	aZ = aY
	bC = aY
	bD = aY
di:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	f5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f5 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = f5 + 1
dj:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f6
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ap = m.Env.PyObject_VectorcallMethod(m, mK, b+56, int32(-2147483647), f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	f7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f7 {
		goto bF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f8
	if f8 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bF:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f9
	if ap == f9 {
		goto bE
	}
	ga = Fn10201(m, l0, ap, b+52)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gb {
		goto bG
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gc
	if gc != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if ga == 1 {
		goto dk
	}
	if ga != 0 {
		goto bE
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gd = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gd {
		goto bH
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ge
	if ge != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	a3 = aZ
	dt = by
	at = bz
	au = bA
	hd = bC
	a4 = bD
	goto bh
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	f3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f3 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = f3 + 1
dl:
	bB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bB
	f4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f4 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = f4 + 1
dm:
	mI = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	aZ = mI
	bC = L
	bD = bB
	goto di
dk:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bz
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bE == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gf {
		goto ax
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gg
	if gg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	bs = b
	goto m
cv:
	aq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gi + 1
dn:
	ar = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	if ar == 0 {
		e = aq
		z = 0
		goto aq
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gj {
		e = aq
		z = ar
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gj + 1
	e = aq
	z = ar
	goto aq
cw:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto do
	}
	mN = m.G11
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, gm, mO)
	a = m.M
	if mP == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	gn = Fn10029(m, df)
	a = m.M
	if gn == 0 {
		goto bg
	}
	A = gn
	goto bm
cx:
	mT = m.Env.PyObject_GetAttr(m, A, gp)
	a = m.M
	g = mT
	goto cy
cz:
	gr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gr {
		goto bI
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gs
	if gs != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bI:
	if e == g {
		bG = 1
		goto ay
	}
	mU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+84))
	if -1 < mV {
		goto az
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if mW&64 == 0 {
		goto az
	}
	mX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(mX)+84))
	if -1 < gt {
		goto bJ
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if mY&64 == 0 {
		goto bJ
	}
	gu = 1
	if e == g {
		a1 = gu
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if dg == 0 {
		goto dp
	}
	gv = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if 1 <= gv {
		goto dq
	}
	gz = 0
dr:
	bG = gz
ay:
	gH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gH {
		goto bK
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gI
	if gI != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bK:
	if N == 0 {
		goto bL
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if m7 == z {
		goto bL
	}
	m8 = m.Env.PyException_SetTraceback(m, N, z)
	a = m.M
bL:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = N
	if bH == 0 {
		goto aA
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gJ {
		goto aA
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gK
	if gK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aA:
	if e == 0 {
		goto aB
	}
	gL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gL {
		goto aB
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gM
	if gM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aB:
	if z == 0 {
		goto aC
	}
	gN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gN {
		goto aC
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gO
	if gO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aC:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	if bG != 0 {
		goto ds
	}
	dz = bI
	dA = 284
	goto ac
az:
	m6 = m.Env.PyErr_GivenExceptionMatches(m, e, g)
	a = m.M
	bG = m6
	goto ay
bJ:
	if gt&67108864 == 0 {
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= dk {
		goto dt
	}
	dq = 0
bM:
	bG = dq
	goto ay
h:
	gz = a1
	goto dr
dp:
	dj = e
du:
	if dj == 0 {
		goto dv
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dj)+128))
	if gy != g {
		dj = gy
		goto du
	}
	a1 = gu
	goto h
dq:
	dh = dg + 16
	di = gv + -1
dw:
	gw = *(*int32)(unsafe.Add(a, uint32(dh)))
	gx = base.B2i32(gw == g)
	if gw == g {
		a1 = gx
		goto h
	}
	if di != 0 {
		dh = dh + 4
		di = di + -1
		goto dw
	}
	a1 = gx
	goto h
dv:
	mZ = m.G14
	a1 = base.B2i32(g == mZ)
	goto h
dt:
	dl = g + 16
	gA = dk
dx:
	m0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if e == m0 {
		goto dy
	}
	gB = gA + -1
	if gB != 0 {
		dl = dl + 4
		gA = gB
		goto dx
	}
	dm = 0
dz:
	as = *(*int32)(unsafe.Add(a, uint32(g+16+dm<<2)))
	m1 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+84))
	if -1 < m2 {
		goto i
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if m3&64 == 0 {
		goto i
	}
	bF = 1
	if e == as {
		a2 = bF
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if dn == 0 {
		goto dA
	}
	gC = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if gC < 1 {
		goto i
	}
	do = dn + 16
	gD = gC
dB:
	m4 = *(*int32)(unsafe.Add(a, uint32(do)))
	if m4 == as {
		a2 = bF
		goto j
	}
	gE = gD + -1
	if gE == 0 {
		goto i
	}
	do = do + 4
	gD = gE
	goto dB
dy:
	dq = 1
	goto bM
j:
	dq = a2
	goto bM
dC:
	a2 = 0
	goto j
i:
	gG = dm + 1
	if gG != dk {
		dm = gG
		goto dz
	}
	goto dC
dA:
	dp = e
dD:
	if dp == 0 {
		goto dE
	}
	gF = *(*int32)(unsafe.Add(a, uint32(dp)+128))
	if gF != as {
		dp = gF
		goto dD
	}
	a2 = bF
	goto j
dE:
	m5 = m.G14
	if as == m5 {
		a2 = bF
		goto j
	}
	goto i
ds:
	gP = m.G1
	Fn10022(m, gP+14105, 284, gP+1667)
	a = m.M
	Fn10204(m, l1, b+44, b+40, b+48)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gQ + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	gR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gR {
		gS = B
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gR + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gS = m9
dG:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gT {
		goto bN
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = gU
	if gU != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gV {
		goto bO
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = gW
	if gW != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bO:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gX
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bJ == gX {
		goto aD
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gY {
		goto aD
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gZ
	if gZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	g0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g0 {
		goto bP
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g1
	if g1 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bP:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g2
	bK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bK == g2 {
		goto aE
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto aE
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aE:
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = db
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g6
	if bL == g6 {
		goto aF
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g7 {
		goto aF
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g8
	if g8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aF:
	if ao == 0 {
		goto aG
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g9 {
		goto aG
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ha
	if ha != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aG:
	if an == 0 {
		goto aH
	}
	hb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hb {
		goto aH
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hc
	if hc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aH:
	da = 0
	goto bl
cp:
	hA = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dt
	nc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nc
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hB
	if bQ == hB {
		goto aI
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hC {
		goto aI
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hD
	if hD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aI:
	if at == 0 {
		goto aJ
	}
	hE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hE {
		goto aJ
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hF
	if hF != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	if au == 0 {
		ah = l0
		aN = b
		goto b
	}
	hG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hG {
		ah = l0
		aN = b
		goto b
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hH
	if hH != 0 {
		ah = l0
		aN = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ah = l0
	aN = b
	goto b
cr:
	dv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hy {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hy + 1
dH:
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if a5 != 0 {
		goto dI
	}
	dw = 0
bQ:
	dx = C
	aw = dv
	a6 = dw
	goto cs
dI:
	hz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hz {
		dw = a5
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hz + 1
	dw = a5
	goto bQ
bR:
	dD = 1
	dE = bW
	dF = bX
	dG = bb
	goto a9
cf:
	no = *(*int32)(unsafe.Add(a, uint32(p)+92))
	dH = no
dJ:
	P = *(*int32)(unsafe.Add(a, uint32(dH)))
	if P == 0 {
		goto dK
	}
	np = m.G5
	if P != np {
		goto dL
	}
dK:
	ia = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if ia != 0 {
		dH = ia
		goto dJ
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bW = ba
	bX = ba
	bb = ba
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	id = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < id {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = id + 1
dN:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ie
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	az = m.Env.PyObject_VectorcallMethod(m, ns, b+56, int32(-2147483647), ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	ig = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ig {
		goto bS
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ih
	if ih != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bS:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ii
	if az == ii {
		goto bR
	}
	ij = Fn10201(m, l0, az, b+52)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ik {
		goto bT
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = il
	if il != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if ij == 1 {
		goto dO
	}
	if ij != 0 {
		goto bR
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	im = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < im {
		goto bU
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = in
	if in != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aD = p
	jl = dB
	jm = dC
	dY = a7
	dZ = a8
	d0 = a9
	jn = bW
	bf = bX
	bg = bb
	goto a7
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	ib = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ib {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ib + 1
dP:
	bV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
	ic = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ic {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ic + 1
dQ:
	nq = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	bW = P
	bX = bV
	bb = nq
	goto dM
dO:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bX
	nt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nt
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a8
	nu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ny
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dC
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h7
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bY == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < io {
		goto aK
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ip
	if ip != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bs = b
	goto m
cg:
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	ir = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ir {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ir + 1
dR:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	if aB == 0 {
		f = aA
		D = 0
		goto W
	}
	is = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < is {
		f = aA
		D = aB
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = is + 1
	f = aA
	D = aB
	goto W
ch:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto dS
	}
	nB = m.G11
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = m.Env.PyErr_GivenExceptionMatches(m, iv, nC)
	a = m.M
	if nD == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	iw = Fn10029(m, dK)
	a = m.M
	if iw == 0 {
		goto a3
	}
	E = iw
	goto ba
ci:
	nH = m.Env.PyObject_GetAttr(m, E, ix)
	a = m.M
	h = nH
	goto cj
Y:
	nU = m.Env.PyErr_GivenExceptionMatches(m, f, h)
	a = m.M
	b0 = nU
	goto X
bc:
	if iB&67108864 == 0 {
		goto Y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= dP {
		goto dT
	}
	dV = 0
bV:
	b0 = dV
	goto X
f:
	iH = bd
	goto cm
ck:
	dO = f
dU:
	if dO == 0 {
		goto dV
	}
	iG = *(*int32)(unsafe.Add(a, uint32(dO)+128))
	if iG != h {
		dO = iG
		goto dU
	}
	bd = iC
	goto f
cl:
	dM = dL + 16
	dN = iD + -1
dW:
	iE = *(*int32)(unsafe.Add(a, uint32(dM)))
	iF = base.B2i32(iE == h)
	if iE == h {
		bd = iF
		goto f
	}
	if dN != 0 {
		dM = dM + 4
		dN = dN + -1
		goto dW
	}
	bd = iF
	goto f
dV:
	nN = m.G14
	bd = base.B2i32(h == nN)
	goto f
dT:
	dQ = h + 16
	iI = dP
dX:
	nO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if f == nO {
		goto dY
	}
	iJ = iI + -1
	if iJ != 0 {
		dQ = dQ + 4
		iI = iJ
		goto dX
	}
	dR = 0
dZ:
	aC = *(*int32)(unsafe.Add(a, uint32(h+16+dR<<2)))
	nP = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+84))
	if -1 < nQ {
		goto k
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if nR&64 == 0 {
		goto k
	}
	bZ = 1
	if f == aC {
		be = bZ
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if dS == 0 {
		goto d0
	}
	iK = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	if iK < 1 {
		goto k
	}
	dT = dS + 16
	iL = iK
d1:
	nS = *(*int32)(unsafe.Add(a, uint32(dT)))
	if nS == aC {
		be = bZ
		goto l
	}
	iM = iL + -1
	if iM == 0 {
		goto k
	}
	dT = dT + 4
	iL = iM
	goto d1
dY:
	dV = 1
	goto bV
l:
	dV = be
	goto bV
d2:
	be = 0
	goto l
k:
	iO = dR + 1
	if iO != dP {
		dR = iO
		goto dZ
	}
	goto d2
d0:
	dU = f
d3:
	if dU == 0 {
		goto d4
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dU)+128))
	if iN != aC {
		dU = iN
		goto d3
	}
	be = bZ
	goto l
d4:
	nT = m.G14
	if aC == nT {
		be = bZ
		goto l
	}
	goto k
cn:
	iX = m.G1
	Fn10022(m, iX+14105, 284, iX+1667)
	a = m.M
	Fn10204(m, p, b+44, b+40, b+48)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iY {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = iY + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	iZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iZ {
		i0 = F
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = iZ + 1
	nX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i0 = nX
d6:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < i1 {
		goto bW
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = i2
	if i2 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bW:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < i3 {
		goto bX
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = i4
	if i4 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bX:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i5
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b3 == i5 {
		goto aL
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i6 {
		goto aL
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i7
	if i7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i8 {
		goto bY
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i9
	if i9 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bY:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ja
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b4 == ja {
		goto aM
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jb {
		goto aM
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jc
	if jc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aM:
	jd = *(*int32)(unsafe.Add(a, uint32(p)+92))
	b5 = *(*int32)(unsafe.Add(a, uint32(jd)))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(jd))) = nY
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = je
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b5 == je {
		goto aN
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jf {
		goto aN
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jg
	if jg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aN:
	if b7 == 0 {
		goto aO
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jh {
		goto aO
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ji
	if ji != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aO:
	if b6 == 0 {
		goto aP
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jj {
		goto aP
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jk
	if jk != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aP:
	dD = 0
	goto a9
cc:
	jK = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(jK)))
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(jK))) = n1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cc == 0 {
		goto aQ
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jL {
		goto aQ
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jM
	if jM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aQ:
	if ce == 0 {
		goto aR
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jN {
		goto aR
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jO
	if jO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aR:
	if cd == 0 {
		goto aS
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jP {
		goto aS
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jQ
	if jQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aS:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cg == 0 {
		goto bZ
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	if n2 == aG {
		goto bZ
	}
	n3 = m.Env.PyException_SetTraceback(m, cg, aG)
	a = m.M
bZ:
	ch = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = cg
	if ch == 0 {
		goto aT
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jR {
		goto aT
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jS
	if jS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aT:
	if cf == 0 {
		goto aU
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jT {
		goto aU
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jU
	if jU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aU:
	if aG == 0 {
		goto aV
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jV {
		goto aV
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jW
	if jW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aV:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	d4 = aD
	d5 = ae
	d6 = jl
	d7 = jm
	d8 = dY
	d9 = dZ
	ea = d0
	goto P
ce:
	d2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jI {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = jI + 1
d7:
	bh = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bh != 0 {
		goto d8
	}
	d3 = 0
b0:
	jY = G
	bi = d3
	bj = d2
	goto a4
d8:
	jJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jJ {
		d3 = bh
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = jJ + 1
	d3 = bh
	goto b0
b8:
	oe = *(*int32)(unsafe.Add(a, uint32(af)+4))
	of = *(*int32)(unsafe.Add(a, uint32(oe)+84))
	if -1 < of {
		goto s
	}
	if -1 < kK {
		goto s
	}
	og = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if og&1073741824 == 0 {
		goto s
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if oh&64 == 0 {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if eh == 0 {
		goto d9
	}
	kL = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if kL < 1 {
		H = aI
		I = aJ
		goto e
	}
	ei = eh + 16
	kM = kL
ea:
	oi = *(*int32)(unsafe.Add(a, uint32(ei)))
	if oi == S {
		goto z
	}
	kN = kM + -1
	if kN == 0 {
		H = aI
		I = aJ
		goto e
	}
	ei = ei + 4
	kM = kN
	goto ea
s:
	ok = m.Env.PyErr_GivenExceptionMatches(m, af, S)
	a = m.M
	ek = ok
	goto a0
d9:
	ej = af
eb:
	if ej == 0 {
		goto ec
	}
	kO = *(*int32)(unsafe.Add(a, uint32(ej)+128))
	if kO != S {
		ej = kO
		goto eb
	}
	goto z
ec:
	oj = m.G14
	ek = base.B2i32(S == oj)
	goto a0
ca:
	kT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kT {
		goto b1
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kU
	if kU != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
b1:
	kV = m.Env.PyThreadState_Get(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cz == 0 {
		goto b2
	}
	op = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if op == aL {
		goto b2
	}
	oq = m.Env.PyException_SetTraceback(m, cz, aL)
	a = m.M
b2:
	cA = *(*int32)(unsafe.Add(a, uint32(kV)+88))
	*(*int32)(unsafe.Add(a, uint32(kV)+88)) = cz
	if cA == 0 {
		goto aW
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kW {
		goto aW
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kX
	if kX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aW:
	if cy == 0 {
		goto aX
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kY {
		goto aX
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kZ
	if kZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aX:
	if aL == 0 {
		goto aY
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < k0 {
		goto aY
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = k1
	if k1 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aY:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = el
	or = m.G1
	H = 301
	I = or + 1667
	goto e
}
