//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p39"
	"unsafe"
)

func Fn572(m *base.Module, l0 int32) int32 {
	a := m.M
	var a2, md, c, bI, me, mf, mg, mh, a3, dD, eD, mi, dE, mj, bJ, eE int32
	var eF, mk, ml, mm, eG, Z, mn, eH, mo, eI, mp, mq, U, dF, aa, eJ int32
	var eK, eL, mr, dG, ms, bK, eM, eN, mt, mu, mv, eO, ab, mw, eP, mx int32
	var eQ, my, mz, aD, eR, eS, mA, mB, cc, cd, eT, eU, eV, eW, a4, bL int32
	var eX, eY, mC, mD, ac, eZ, e0, e1, e2, e3, e4, bM, mE, e5, e6, aE int32
	var mF, e7, e8, mG, mH, e9, at, fa, mI, fb, fc, aF, fd, fe, ff, ce int32
	var mJ, aG, fg, mK, cf, cg, fh, fi, fj, fk, bN, a5, fl, fm, fn, a6 int32
	var fo, fp, fq, fr, fs, ft, fu, ch, ci, mL, dH, aH, mM, fv, dI, fw int32
	var dJ, fx, mN, cj, ck, cl, D, fy, fz, mO, mP, fA, fB, fC, fD, dK int32
	var bO, mQ, fE, fF, dL, mR, dM, cm, cn, fG, co, cp, bP, E, b, s int32
	var ad, a7, d, ae, z, H, V, cq, cr, cs, ct, bQ, af, ag, cu, bR int32
	var e, i, au, mS, mT, fH, mU, dN, fI, dO, fJ, fK, dP, cv, dQ, fL int32
	var mV, mW, mX, fM, fN, fO, fP, fQ, fR, fS, fT, fU, mY, fV, mZ, fW int32
	var m0, m1, m2, fX, m3, m4, m5, m6, a8, fY, fZ, f0, f1, l, ah, f2 int32
	var f3, bS, m7, dR, aI, m8, f4, dS, f5, dT, f6, m9, aJ, A, F, f7 int32
	var f8, na, dU, nb, bT, f9, ga, nc, nd, ne, dV, aK, nf, gb, ng, gc int32
	var nh, ni, ai, gd, ge, gf, nj, nk, a9, bU, gg, gh, dW, dX, gi, gj int32
	var aL, cw, cx, cy, nl, cz, gk, gl, gm, gn, av, nm, gp, gq, aM, nn int32
	var gr, gs, gt, k, gu, no, gv, gw, aN, gx, gy, gz, cA, np, aO, gA int32
	var nq, cB, cC, gB, gC, gD, gE, bV, ba, gF, gG, gH, y, gI, gJ, gK int32
	var gL, gM, gN, gO, bW, nr, dY, aP, ns, gP, dZ, gQ, d0, gR, nt, aw int32
	var n, o, gS, gT, gU, gV, nu, nv, W, gW, gX, nw, nx, ny, nz, gY int32
	var gZ, nA, nB, g0, g1, nC, nD, g2, g3, g4, g5, g6, g7, nE, d1, nF int32
	var bX, g8, g9, nG, nH, nI, ha, aj, nJ, hb, nK, hc, nL, nM, X, ak int32
	var hd, he, nN, nO, cD, cE, hf, hg, hh, hi, bY, bb, hj, hk, nP, nQ int32
	var t, hl, hm, hn, ho, al, hp, nR, nS, hq, hr, cF, hs, nT, ht, d2 int32
	var hu, hv, bZ, nU, nV, nW, nX, d3, hw, hx, nY, nZ, n0, b0, hy, d4 int32
	var hz, d5, hA, hB, G, hC, hD, d6, n1, d7, bc, hE, hF, hG, hH, hI int32
	var n2, hJ, hK, n3, n4, n5, n6, n7, hL, hM, I, hN, hO, hP, h, hQ int32
	var hR, hS, hT, n8, d8, n9, b1, hU, hV, oa, ob, oc, hW, d9, aQ, od int32
	var hX, oe, hY, of, og, g, hZ, h0, b2, oh, h1, oi, oj, ea, h2, ok int32
	var eb, h3, ec, am, ol, om, on, oo, op, cG, h4, h5, oq, h6, or, cH int32
	var ed, h7, h8, h9, ia, ib, b3, ic, id, ee, ef, eg, os, ot, ie, ig int32
	var ou, eh, ih, ov, ei, ii, ej, an, ow, ox, oy, oz, oA, cI, ij, ik int32
	var oB, oC, oD, oE, oF, il, oG, oH, oI, oJ, oK, im, oL, oM, oN, oO int32
	var ao, oP, oQ, oR, oS, oT, cJ, in, io, ek, el, ax, ip, oU, oV, j int32
	var iq, ir, is, em, en, it, cK, iu, iv, iw, ix, iy, iz, oW, iA, oX int32
	var iB, oY, iC, oZ, o0, bd, be, iD, iE, eo, ep, iF, iG, ay, cL, cM int32
	var aR, b4, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var o1, iV, o2, iW, o3, o4, o5, iX, o6, o7, o8, o9, bf, iY, iZ, i0 int32
	var pa, pb, i1, pc, pd, pe, pf, bg, i2, i3, i4, i5, i6, bh, i7, i8 int32
	var u, v, w, x, cN, i9, ja, jb, jc, jd, B, C, bi, cO, je, jf int32
	var cP, jg, jh, ji, bj, bk, bl, bm, pg, jj, ph, pi, pj, jk, pk, pl int32
	var pm, pn, J, jl, jm, jn, jo, po, pp, pq, pr, ps, eq, jp, jq, pt int32
	var er, jr, js, jt, ju, jv, jw, jx, jy, jz, cQ, jA, jB, jC, jD, jE int32
	var jF, jG, jH, jI, jJ, ap, aq, jK, jL, jM, jN, jO, jP, jQ, cR, jR int32
	var jS, jT, jU, jV, jW, p, q, r, cS, jX, jY, bn, bo, bp, jZ, cT int32
	var j0, j1, j2, cU, j3, j4, j5, j6, pu, aS, az, pv, j7, pw, px, py int32
	var pz, pA, es, j8, et, j9, pB, ka, eu, kb, pC, pD, ev, kc, ew, kd int32
	var ke, ex, kf, kg, kh, cV, ki, kj, b5, b6, b7, kk, cW, kl, km, kn int32
	var ko, kp, kq, kr, cX, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, pE, pF, ey, kU, kV, bq, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, kW, kX, kY, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, kZ, k0, f, K, L, aT, N, b8 int32
	var ar, O, br, P, Q, ds, R, S, dt, k1, k2, du, k3, k4, k5, bs int32
	var bt, bu, aU, pG, k6, pH, pI, pJ, k7, pK, pL, pM, pN, T, k8, k9 int32
	var la, lb, lc, pO, pP, pQ, pR, pS, ez, ld, le, pT, eA, lf, dv, lg int32
	var lh, li, lj, b9, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, dw int32
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, aV int32
	var aW, aX, aY, aZ, a0, a1, lK, lL, lM, dx, lN, lO, aA, aB, aC, dy int32
	var Y, as, bv, bw, bx, by, bz, bA, bB, dz, lP, lQ, dA, lR, lS, lT int32
	var lU, dB, lV, lW, dC, lX, lY, lZ, eB, eC, bC, bD, bE, bF, bG, bH int32
	var l1, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc int32
	var pU, pV, ca, cb float64
	_, _, _ = nX, n0, n5
	a2 = 0
	md = m.G0
	c = md - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a2
	bI = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[0])))
	mf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1])))
	mg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[2])))
	mh = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[3])))
	a3 = Fn442(m, bI+776612, a2, me, a2, mf, mg, mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a3
	if a3 != 0 {
		goto b0
	}
	aA = a2
	aB = 302
	aC = 0
d:
	dy = 0
	Y = c
	as = aA
	bv = dy
	bw = a3
	bx = aB
	by = aC
	bz = dy
	bA = dy
	bB = dy
l:
	dz = *(*int32)(unsafe.Add(a, uint32(Y)+76))
	if dz == 0 {
		goto t
	}
	lP = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lP {
		goto t
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lQ
	if lQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
t:
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if dA == 0 {
		goto u
	}
	lR = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lR {
		goto u
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lS
	if lS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	lT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lT {
		goto v
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lU
	if lU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	dB = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	if dB == 0 {
		goto w
	}
	lV = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < lV {
		goto w
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = lW
	if lW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
w:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+64))
	if dC == 0 {
		goto x
	}
	lX = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < lX {
		goto x
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = lY
	if lY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
x:
	lZ = m.G1
	Fn435(m, lZ+276, bx, lZ+2336)
	a = m.M
	eB = Y
	eC = 0
	bC = bv
	bD = bw
	bE = by
	bF = bz
	bG = bA
	bH = bB
aM:
	if bD == 0 {
		goto y
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < l1 {
		goto y
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = l2
	if l2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
y:
	if bF == 0 {
		goto z
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < l3 {
		goto z
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = l4
	if l4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
z:
	if bC == 0 {
		goto A
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < l5 {
		goto A
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = l6
	if l6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
A:
	if bH == 0 {
		goto B
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < l7 {
		goto B
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = l8
	if l8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
B:
	if bG == 0 {
		goto C
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < l9 {
		goto C
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ma
	if ma != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	if bE == 0 {
		goto D
	}
	mb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mb {
		goto D
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mc
	if mc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
D:
	m.G0 = eB + 80
	return eC
b0:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dD
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dD
	eD = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[2])))
	dE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[4])))
	mj = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, mi, dE, mj)
	a = m.M
	if bJ == dD {
		goto b1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eE {
		Z = bJ
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eE + 1
	Z = bJ
aN:
	mn = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[5])))
	mo = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(mo)+72))
	if eI == 0 {
		goto b2
	}
	mp = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, Z, eH)
	a = m.M
	U = mp
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	dF = 0
	aa = 314
	if U == dF {
		aA = Z
		aB = aa
		aC = dF
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eJ {
		goto aO
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eK
	if eK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aO:
	eL = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[2])))
	dG = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[4])))
	ms = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, mr, dG, ms)
	a = m.M
	if bK == 0 {
		goto b4
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eM {
		ab = bK
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eM + 1
	ab = bK
aP:
	mw = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[6])))
	mx = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if eQ == 0 {
		goto b5
	}
	my = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, ab, eP)
	a = m.M
	aD = my
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aD
	if aD == 0 {
		aA = ab
		aB = aa
		aC = dF
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eR {
		goto aQ
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eS
	if eS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aQ:
	mA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	mB = m.G12
	if mA == mB {
		goto b7
	}
	a4 = 0
	bL = U
	eX = c + 56
	eY = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a4
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mD
	ac = Fn445(m, bL, eX, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ac
	if a4 == 0 {
		goto E
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eZ {
		goto E
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e0
	if e0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e1 {
		goto aR
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e2
	if e2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e3 {
		goto aS
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = e4
	if e4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aS:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bM
	if ac == bM {
		dx = bM
		goto n
	}
	mE = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[8])))
	aE = m.Env.X_PyType_Lookup(m, e5, e6)
	a = m.M
	if aE == 0 {
		goto b9
	}
	mF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(mF)+136))
	if e7 != 0 {
		goto ca
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e8 {
		at = aE
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = e8 + 1
	at = aE
aT:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fa
	mI = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[9])))
	aF = m.Env.X_PyType_Lookup(m, fb, fc)
	a = m.M
	if aF == fa {
		goto cb
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+136))
	if fe != 0 {
		goto cc
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ff {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ff + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aF
	aG = aF
	fg = fd
ce:
	mK = m.G12
	if fg == mK {
		goto cf
	}
	bN = aG
	a5 = 0
	fl = c + 56
	fm = -2147483648
cg:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fn
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a5
	a6 = Fn445(m, bN, fl, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a6
	if a5 == fn {
		goto F
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fo {
		goto F
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fp
	if fp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fq {
		goto aU
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fr
	if fr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aU:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fs
	if a6 == fs {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ft {
		goto aV
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fu
	if fu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aV:
	ch = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	ci = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(ci)+92))
	dH = mL
ch:
	aH = *(*int32)(unsafe.Add(a, uint32(dH)))
	if aH == 0 {
		goto ci
	}
	mM = m.G5
	if aH != mM {
		goto cj
	}
ci:
	fv = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if fv != 0 {
		dH = fv
		goto ch
	}
	dI = 0
	cj = dI
	ck = dI
	cl = dI
ck:
	D = Fn573(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = D
	fy = 315
	if D != 0 {
		goto cl
	}
	fF = 0
cm:
	dL = 0
	bq = c
	cY = fF
	cZ = dL
	c0 = a3
	c1 = aa
	c2 = 0
	c3 = cj
	c4 = at
	c5 = a6
	c6 = ci
	c7 = ck
	c8 = cl
	c9 = fy
	da = dL
	db = dL
aW:
	dc = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if dc == 0 {
		goto H
	}
	kW = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < kW {
		goto H
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = kX
	if kX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
H:
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = kY
	if cY == kY {
		f = bq
		K = cZ
		L = c0
		aT = c1
		N = c2
		b8 = c3
		ar = c4
		O = c5
		br = c6
		P = c7
		Q = c8
		ds = c9
		R = da
		S = db
		goto I
	}
	dd = bq
	de = cY
	df = cZ
	dg = c0
	dh = c1
	di = c2
	dj = c3
	dk = c4
	dl = c5
	dm = c6
	dn = c7
	do = c8
	dp = c9
	dq = da
	dr = db
cn:
	kZ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kZ {
		f = dd
		K = df
		L = dg
		aT = dh
		N = di
		b8 = dj
		ar = dk
		O = dl
		br = dm
		P = dn
		Q = do
		ds = dp
		R = dq
		S = dr
		goto I
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = k0
	if k0 != 0 {
		f = dd
		K = df
		L = dg
		aT = dh
		N = di
		b8 = dj
		ar = dk
		O = dl
		br = dm
		P = dn
		Q = do
		ds = dp
		R = dq
		S = dr
		goto I
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	f = dd
	K = df
	L = dg
	aT = dh
	N = di
	b8 = dj
	ar = dk
	O = dl
	br = dm
	P = dn
	Q = do
	ds = dp
	R = dq
	S = dr
I:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if dt == 0 {
		goto J
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < k1 {
		goto J
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = k2
	if k2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
J:
	du = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if du == 0 {
		goto K
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < k3 {
		goto K
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = k4
	if k4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
K:
	k5 = m.G1
	Fn435(m, k5+276, ds, k5+2336)
	a = m.M
	Fn436(m, br, f+76, f+72, f+68)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bu
	aU = m.Env.PyTuple_FromArray(m, f+52, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aU
	if aU == 0 {
		goto L
	}
	pG = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(pG)+64))
	if k6 != 0 {
		goto co
	}
	pH = m.Env.PyObject_Call(m, ar, aU, int32(0))
	a = m.M
	T = pH
aX:
	k8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < k8 {
		goto aY
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = k9
	if k9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aY:
	la = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < la {
		goto aZ
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lb
	if lb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aZ:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = lc
	if T == lc {
		goto L
	}
	pO = m.G18
	if T == pO {
		goto a0
	}
	pP = m.G17
	if T == pP {
		goto a0
	}
	pQ = m.G5
	if T != pQ {
		goto cp
	}
a0:
	pR = m.G18
	ez = base.B2i32(T == pR)
cq:
	ld = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ld {
		goto a1
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = le
	if le != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a1:
	if ez < 0 {
		goto L
	}
	if ez != 0 {
		goto cr
	}
	pT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn474(m, pT, bs, bt, bu)
	a = m.M
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = eA
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = eA
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = eA
L:
	lf = *(*int32)(unsafe.Add(a, uint32(br)+92))
	dv = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = b8
	if dv == 0 {
		goto M
	}
	lg = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lg {
		goto M
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lh
	if lh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
M:
	if Q == 0 {
		goto N
	}
	li = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < li {
		goto N
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lj
	if lj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	b9 = 0
	if P == b9 {
		Y = f
		as = b9
		bv = K
		bw = L
		bx = aT
		by = N
		bz = O
		bA = R
		bB = S
		goto l
	}
	lk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lk {
		Y = f
		as = b9
		bv = K
		bw = L
		bx = aT
		by = N
		bz = O
		bA = R
		bB = S
		goto l
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ll
	if ll != 0 {
		Y = f
		as = b9
		bv = K
		bw = L
		bx = aT
		by = N
		bz = O
		bA = R
		bB = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	Y = f
	as = b9
	bv = K
	bw = L
	bx = aT
	by = N
	bz = O
	bA = R
	bB = S
	goto l
a2:
	lO = 0
	aA = lO
	aB = 314
	aC = lO
	goto d
b1:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto cs
	}
	mk = m.G22
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, eF, ml)
	a = m.M
	if mm == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	eG = Fn452(m, dE)
	a = m.M
	if eG == 0 {
		goto a2
	}
	Z = eG
	goto aN
b2:
	mq = m.Env.PyObject_GetAttr(m, Z, eH)
	a = m.M
	U = mq
	goto b3
a3:
	lN = 0
	aA = lN
	aB = aa
	aC = lN
	goto d
b4:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto ct
	}
	mt = m.G22
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, eN, mu)
	a = m.M
	if mv == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	eO = Fn452(m, dG)
	a = m.M
	if eO == 0 {
		goto a3
	}
	ab = eO
	goto aP
b5:
	mz = m.Env.PyObject_GetAttr(m, ab, eP)
	a = m.M
	aD = mz
	goto b6
b7:
	cc = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eT {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eT + 1
cu:
	eU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eU {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eU + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cd
	eV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eV {
		goto a4
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eW
	if eW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a4:
	a4 = cc
	bL = cd
	eX = c + 52
	eY = 3
	goto b8
n:
	aA = dx
	aB = aa
	aC = 0
	goto d
ca:
	e9 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, aE, ac, e5)
	a = m.M
	if e9 == 0 {
		dx = bM
		goto n
	}
	at = e9
	goto aT
b9:
	mG = m.G4
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	m.Env.PyErr_SetObject(m, mH, e6)
	a = m.M
	aA = bM
	aB = aa
	aC = 0
	goto d
h:
	lK = m.G5
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < lL {
		eB = aV
		eC = lK
		bC = aW
		bD = aX
		bE = aY
		bF = aZ
		bG = a0
		bH = a1
		goto aM
	}
	lM = m.G5
	*(*int32)(unsafe.Add(a, uint32(lM))) = lL + 1
	eB = aV
	eC = lM
	bC = aW
	bD = aX
	bE = aY
	bF = aZ
	bG = a0
	bH = a1
	goto aM
a5:
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
	aV = lC
	aW = lD
	aX = lE
	aY = lF
	aZ = lG
	a0 = lI
	a1 = lJ
	goto h
G:
	ey = 0
	kU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kU {
		dx = ey
		goto n
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kV
	if kV != 0 {
		dx = ey
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aA = ey
	aB = aa
	aC = 0
	goto d
cb:
	pE = m.G4
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	m.Env.PyErr_SetObject(m, pF, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto G
cc:
	ce = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, aF, ac, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ce
	if ce == 0 {
		goto G
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aG = ce
	fg = mJ
	goto ce
cf:
	cf = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fh {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fh + 1
cw:
	fi = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fi {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fi + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cg
	fj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fj {
		goto a6
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fk
	if fk != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a6:
	bN = cg
	a5 = cf
	fl = c + 52
	fm = 1
	goto cg
cj:
	fw = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fw {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fw + 1
cy:
	dJ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < fx {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = fx + 1
cz:
	mN = m.Env.PyException_GetTraceback(m, aH)
	a = m.M
	cj = aH
	ck = mN
	cl = dJ
	goto ck
o:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bP
	E = l0
	b = c
	s = bP
	ad = a3
	a7 = aa
	d = bP
	ae = cj
	z = co
	H = at
	V = a6
	cq = ch
	cr = ch
	cs = ch
	ct = ch
	bQ = ci
	af = ck
	ag = cl
	cu = fy
	bR = cp
	e = bP
	i = bP
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bR != 0 {
		goto cA
	}
	mS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	mT = m.G14
	fH = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if mS != mT {
		goto cB
	}
	if fH <= z {
		goto p
	}
	mU = *(*int32)(unsafe.Add(a, uint32(au)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(mU+z<<2)))
	fI = *(*int32)(unsafe.Add(a, uint32(dN)))
	if fI < 1073741824 {
		fK = fI
		dP = dN
		goto a7
	}
	cv = dN
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	l = cv
	ah = z + 1
cC:
	if s == 0 {
		goto O
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f2 {
		goto O
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f3
	if f3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(bS)+92))
	dR = m7
cD:
	aI = *(*int32)(unsafe.Add(a, uint32(dR)))
	if aI == 0 {
		goto cE
	}
	m8 = m.G5
	if aI != m8 {
		goto cF
	}
cE:
	f4 = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if f4 != 0 {
		dR = f4
		goto cD
	}
	dS = 0
	aJ = dS
	A = dS
	F = dS
cG:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	f8 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[2])))
	dU = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[4])))
	nb = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, na, dU, nb)
	a = m.M
	if bT == f7 {
		goto cH
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < f9 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = f9 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	aK = bT
cJ:
	nf = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[5])))
	ng = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if gc == 0 {
		goto cK
	}
	nh = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, aK, gb)
	a = m.M
	ai = nh
cL:
	if ai == 0 {
		p = d
		q = e
		r = i
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gd {
		goto a9
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ge
	if ge != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a9:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gf
	nj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	nk = m.G12
	if nj == nk {
		goto cM
	}
	aL = ai
	cw = gf
	cx = -2147483646
	cy = cq
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	nl = Fn445(m, aL, cy, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nl
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cz == 0 {
		goto Q
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gk {
		goto Q
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gl
	if gl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gm {
		goto ba
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gn
	if gn != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ba:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		bn = d
		bo = e
		bp = i
		goto q
	}
	nm = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[8])))
	aM = m.Env.X_PyType_Lookup(m, gp, gq)
	a = m.M
	if aM == 0 {
		goto cN
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nn)+136))
	if gr != 0 {
		goto cO
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gs {
		k = aM
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gs + 1
	k = aM
bb:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gu
	no = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[9])))
	aN = m.Env.X_PyType_Lookup(m, gv, gw)
	a = m.M
	if aN == gu {
		goto cP
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+136))
	if gy != 0 {
		goto cQ
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gz {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gz + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = aN
	gA = gx
cS:
	nq = m.G12
	if gA == nq {
		goto cT
	}
	bV = aO
	ba = 0
	gF = -2147483648
	gG = cr
cU:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	y = Fn445(m, bV, gG, gF)
	a = m.M
	if ba == gH {
		goto R
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gI {
		goto R
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gJ
	if gJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gK {
		goto bc
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gL
	if gL != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bc:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gM
	if y == gM {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	gN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gN {
		goto bd
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gO
	if gO != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	dY = nr
cV:
	aP = *(*int32)(unsafe.Add(a, uint32(dY)))
	if aP == 0 {
		goto cW
	}
	ns = m.G5
	if aP != ns {
		goto cX
	}
cW:
	gP = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if gP != 0 {
		dY = gP
		goto cV
	}
	dZ = 0
	aw = dZ
	n = dZ
	o = dZ
cY:
	if i == 0 {
		goto T
	}
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gS {
		goto T
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gT
	if gT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	gU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gU {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gU + 1
cZ:
	gV = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	W = m.Env.PyObject_VectorcallMethod(m, nv, b+52, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	gW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gW {
		goto be
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gX
	if gX != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if W != 0 {
		goto c0
	}
	B = d
	C = e
	bi = 319
m:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cO == 0 {
		goto U
	}
	je = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < je {
		goto U
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jf
	if jf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
U:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cP == 0 {
		goto V
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jg {
		goto V
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jh
	if jh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
V:
	ji = m.G1
	Fn435(m, ji+276, bi, ji+2336)
	a = m.M
	Fn436(m, bW, b+72, b+68, b+64)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	bm = m.Env.PyTuple_FromArray(m, b+52, int32(3))
	a = m.M
	if bm == 0 {
		goto W
	}
	pg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(pg)+64))
	if jj != 0 {
		goto c1
	}
	ph = m.Env.PyObject_Call(m, k, bm, int32(0))
	a = m.M
	J = ph
bf:
	jl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jl {
		goto bg
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jm
	if jm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bg:
	jn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jn {
		goto bh
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jo
	if jo != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bh:
	if J == 0 {
		goto W
	}
	po = m.G18
	if J == po {
		goto bi
	}
	pp = m.G17
	if J == pp {
		goto bi
	}
	pq = m.G5
	if J != pq {
		goto c2
	}
bi:
	pr = m.G18
	eq = base.B2i32(J == pr)
c3:
	jp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jp {
		goto bj
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jq
	if jq != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bj:
	if eq < 0 {
		goto W
	}
	if eq != 0 {
		goto c4
	}
	pt = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn474(m, pt, bj, bk, bl)
	a = m.M
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = er
W:
	jQ = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	cR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = aw
	if cR == 0 {
		goto X
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jR {
		goto X
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = jS
	if jS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
X:
	if o == 0 {
		goto Y
	}
	jT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jT {
		goto Y
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jU
	if jU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if n != 0 {
		goto c5
	}
	p = B
	q = C
	r = y
b:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cS == 0 {
		bn = p
		bo = q
		bp = r
		goto q
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jX {
		bn = p
		bo = q
		bp = r
		goto q
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jY
	if jY != 0 {
		bn = p
		bo = q
		bp = r
		goto q
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	bn = p
	bo = q
	bp = r
q:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jZ
	cT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cT == jZ {
		goto Z
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < j0 {
		goto Z
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = j1
	if j1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
Z:
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j2
	cU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cU == j2 {
		goto aa
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < j3 {
		goto aa
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = j4
	if j4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aa:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	pu = m.G42
	if j6 == j5 {
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	az = *(*int32)(unsafe.Add(a, uint32(pu)))
	if aS == az {
		goto ab
	}
	pv = *(*int32)(unsafe.Add(a, uint32(az)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if j7&67108864 == 0 {
		goto c6
	}
	pw = Fn450(m, aS, az)
	a = m.M
	ev = pw
bk:
	if ev == 0 {
		goto r
	}
ab:
	kc = m.G1
	Fn435(m, kc+276, 317, kc+2336)
	a = m.M
	Fn436(m, bS, b+64, b+68, b+72)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kd = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kd {
		goto bl
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ke
	if ke != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kf = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kf {
		goto bm
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = kg
	if kg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bm:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kh
	cV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cV == kh {
		goto ac
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ki {
		goto ac
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kj
	if kj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	b5 = bn
	b6 = bo
	b7 = bp
c7:
	kk = *(*int32)(unsafe.Add(a, uint32(bS)+92))
	cW = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = aJ
	if cW == 0 {
		goto ad
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kl {
		goto ad
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = km
	if km != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ad:
	if A == 0 {
		goto ae
	}
	kn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kn {
		goto ae
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ko
	if ko != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	if F == 0 {
		s = l
		d = b5
		z = ah
		e = b6
		i = b7
		goto e
	}
	kp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kp {
		s = l
		d = b5
		z = ah
		e = b6
		i = b7
		goto e
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kq
	if kq != 0 {
		s = l
		d = b5
		z = ah
		e = b6
		i = b7
		goto e
	}
	kz = E
	kA = b
	kB = ad
	kC = a7
	kD = b5
	kE = ae
	kF = l
	kG = ah
	kH = H
	kI = V
	kJ = cq
	kK = cr
	kL = cs
	kM = ct
	kN = bQ
	kO = af
	kP = ag
	kQ = cu
	kR = bR
	kS = b6
	kT = b7
c8:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	E = kz
	b = kA
	s = kF
	ad = kB
	a7 = kC
	d = kD
	ae = kE
	z = kG
	H = kH
	V = kI
	cq = kJ
	cr = kK
	cs = kL
	ct = kM
	bQ = kN
	af = kO
	ag = kP
	cu = kQ
	bR = kR
	e = kS
	i = kT
	goto e
bn:
	if 1073741823 < dM {
		co = cm
		cp = cn
		goto o
	}
	fG = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fG
	if fG != 0 {
		co = cm
		cp = cn
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	co = cm
	cp = cn
	goto o
c9:
	mR = *(*int32)(unsafe.Add(a, uint32(D)))
	dM = mR
	cm = -1
	cn = fE
	goto bn
cl:
	fz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mO = m.G14
	if fz == mO {
		goto da
	}
	mP = m.G13
	if fz != mP {
		goto db
	}
da:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	fA = 0
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fB {
		co = fA
		cp = fA
		goto o
	}
	fC = fB + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = fC
	fD = 0
	dM = fC
	cm = fD
	cn = fD
	goto bn
db:
	dK = m.Env.PyObject_GetIter(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dK
	if dK == 0 {
		bO = 0
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = bO
		dd = c
		de = D
		df = bO
		dg = a3
		dh = aa
		di = bO
		dj = cj
		dk = at
		dl = a6
		dm = ci
		dn = ck
		do = cl
		dp = 315
		dq = bO
		dr = bO
		goto cn
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(mQ)+112))
	if fE != 0 {
		goto c9
	}
	fF = D
	goto cm
p:
	fM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fM {
		goto bo
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fN
	if fN != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bo:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fO
	if ag == fO {
		goto af
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fP {
		goto af
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fQ
	if fQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
af:
	if ae == 0 {
		goto ag
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fR {
		goto ag
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fS
	if fS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	if af == 0 {
		goto ah
	}
	fT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fT {
		goto ah
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fU
	if fU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	mY = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[12])))
	mZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(mZ)+64))
	if fW != 0 {
		goto dc
	}
	m0 = m.Env.PyObject_Call(m, H, fV, int32(0))
	a = m.M
	a8 = m0
bp:
	fY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fY {
		goto bq
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fZ
	if fZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bq:
	if a8 != 0 {
		goto dd
	}
	Y = b
	as = 0
	bv = s
	bw = ad
	bx = a7
	by = d
	bz = V
	bA = e
	bB = i
	goto l
cA:
	dQ = m.T0[bR].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dQ
	if dQ != 0 {
		l = dQ
		ah = z
		goto cC
	}
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto p
	}
	mV = m.G25
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = Fn473(m, fL, mW)
	a = m.M
	if mX != 0 {
		goto de
	}
	bq = b
	cY = 0
	cZ = s
	c0 = ad
	c1 = a7
	c2 = d
	c3 = ae
	c4 = H
	c5 = V
	c6 = bQ
	c7 = af
	c8 = ag
	c9 = cu
	da = e
	db = i
	goto aW
a7:
	*(*int32)(unsafe.Add(a, uint32(dP))) = fK + 1
	cv = dP
	goto a8
cB:
	if fH <= z {
		goto p
	}
	dO = *(*int32)(unsafe.Add(a, uint32(au+z<<2+16)))
	fJ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < fJ {
		cv = dO
		goto a8
	}
	fK = fJ
	dP = dO
	goto a7
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
dc:
	m1 = m.G1
	m2 = m.Env.Py_EnterRecursiveCall(m, m1+12782)
	a = m.M
	if m2 != 0 {
		goto br
	}
	fX = m.T0[fW].(func(*base.Module, int32, int32, int32) int32)(m, H, fV, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fX != 0 {
		a8 = fX
		goto bp
	}
	m3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m3 != 0 {
		goto br
	}
	m4 = m.G1
	m5 = m.G20
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m.Env.PyErr_SetString(m, m6, m4+51519)
	a = m.M
br:
	a8 = 0
	goto bp
dd:
	f0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f0 {
		aV = b
		aW = s
		aX = ad
		aY = d
		aZ = V
		a0 = e
		a1 = i
		goto h
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f1
	if f1 != 0 {
		aV = b
		aW = s
		aX = ad
		aY = d
		aZ = V
		a0 = e
		a1 = i
		goto h
	}
	lC = b
	lD = s
	lE = ad
	lF = d
	lG = V
	lH = a8
	lI = e
	lJ = i
	goto a5
cF:
	f5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f5 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = f5 + 1
df:
	dT = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < f6 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = f6 + 1
dg:
	m9 = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aJ = aI
	A = dT
	F = m9
	goto cG
r:
	kr = *(*int32)(unsafe.Add(a, uint32(bS)+92))
	cX = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = aJ
	if cX == 0 {
		goto ai
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ks {
		goto ai
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kt
	if kt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ai:
	if A == 0 {
		goto aj
	}
	ku = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ku {
		goto aj
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kv
	if kv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	kw = 0
	if F == kw {
		goto ak
	}
	kx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kx {
		goto ak
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ky
	if ky != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	bq = b
	cY = kw
	cZ = l
	c0 = ad
	c1 = a7
	c2 = bn
	c3 = ae
	c4 = H
	c5 = V
	c6 = bQ
	c7 = af
	c8 = ag
	c9 = 317
	da = bo
	db = bp
	goto aW
cH:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto bs
	}
	nc = m.G22
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, ga, nd)
	a = m.M
	if ne != 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	p = d
	q = e
	r = i
	goto b
bs:
	dV = Fn452(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dV
	if dV == 0 {
		p = d
		q = e
		r = i
		goto b
	}
	aK = dV
	goto cJ
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
cK:
	ni = m.Env.PyObject_GetAttr(m, aK, gb)
	a = m.M
	ai = ni
	goto cL
cM:
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	bU = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gg {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gg + 1
di:
	gh = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gh {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gh + 1
dj:
	dW = 3
	dX = b + 52
	gi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gi {
		aL = bU
		cw = a9
		cx = dW
		cy = dX
		goto P
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gj
	if gj != 0 {
		aL = bU
		cw = a9
		cx = dW
		cy = dX
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aL = bU
	cw = a9
	cx = dW
	cy = dX
	goto P
i:
	if A == 0 {
		goto al
	}
	jK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jK {
		goto al
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jL
	if jL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	if aJ == 0 {
		goto am
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jM {
		goto am
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jN
	if jN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	if F == 0 {
		s = l
		d = ap
		z = ah
		e = aq
		i = y
		goto e
	}
	jO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jO {
		s = l
		d = ap
		z = ah
		e = aq
		i = y
		goto e
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jP
	if jP != 0 {
		s = l
		d = ap
		z = ah
		e = aq
		i = y
		goto e
	}
	kz = E
	kA = b
	kB = ad
	kC = a7
	kD = ap
	kE = ae
	kF = l
	kG = ah
	kH = H
	kI = V
	kJ = cq
	kK = cr
	kL = cs
	kM = ct
	kN = bQ
	kO = af
	kP = ag
	kQ = cu
	kR = bR
	kS = aq
	kT = y
	goto c8
bt:
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
	ap = jH
	aq = jI
	goto i
c:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN == 0 {
		goto an
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < i9 {
		goto an
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ja
	if ja != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
an:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jb
	if w == jb {
		B = u
		C = v
		bi = x
		goto m
	}
	jc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jc {
		B = u
		C = v
		bi = x
		goto m
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jd
	if jd != 0 {
		B = u
		C = v
		bi = x
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	B = u
	C = v
	bi = x
	goto m
bu:
	g3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g3 {
		goto bv
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g4
	if g4 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bv:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g5
	if g2 == g5 {
		em = d
		en = e
		goto bw
	}
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g6
	g7 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[2])))
	d1 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[4])))
	nF = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, nE, d1, nF)
	a = m.M
	if bX == g6 {
		goto dk
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g8 {
		aj = bX
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = g8 + 1
	aj = bX
bx:
	nJ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[13])))
	nK = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if hc == 0 {
		goto dl
	}
	nL = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, aj, hb)
	a = m.M
	X = nL
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	ak = 322
	if X == 0 {
		u = d
		v = e
		w = aj
		x = ak
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hd {
		goto by
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = he
	if he != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
by:
	nN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nO = m.G12
	if nN == nO {
		goto dn
	}
	bY = X
	bb = 0
	hj = -2147483646
	hk = cs
do:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nQ
	t = Fn445(m, bY, hk, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	if bb == 0 {
		goto ao
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hl {
		goto ao
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hm
	if hm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hn {
		goto bz
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ho
	if ho != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bz:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	if t == al {
		u = d
		v = e
		w = al
		x = ak
		goto c
	}
	hp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	nR = m.G13
	if hp == nR {
		goto dp
	}
	nS = m.G14
	if hp != nS {
		goto dq
	}
	hq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hq != 2 {
		bZ = hq
		goto bA
	}
	hr = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hs {
		ht = hr
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hs + 1
	nT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ht = nT
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	d2 = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < hu {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = hu + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d2
	d5 = cF
bB:
	hA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hA {
		goto bC
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hB
	if hB != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	I = d5
ap:
	if e == 0 {
		goto aq
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hN {
		goto aq
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hO
	if hO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hP
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d == hP {
		goto ar
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hQ {
		goto ar
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hR
	if hR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hS
	hT = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[2])))
	d8 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[4])))
	n9 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, n8, d8, n9)
	a = m.M
	if b1 == hS {
		goto dt
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hU {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hU + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	aQ = b1
dv:
	od = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[15])))
	oe = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if hY == 0 {
		goto dw
	}
	of = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, aQ, hX)
	a = m.M
	g = of
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	if g != 0 {
		goto dy
	}
	B = h
	C = I
	bi = 324
	goto m
cN:
	nC = m.G4
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	m.Env.PyErr_SetObject(m, nD, gq)
	a = m.M
	p = d
	q = e
	r = i
	goto b
cO:
	gt = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, aM, av, gp)
	a = m.M
	if gt == 0 {
		p = d
		q = e
		r = i
		goto b
	}
	k = gt
	goto bb
S:
	g0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g0 {
		p = d
		q = e
		r = i
		goto b
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g1
	if g1 != 0 {
		p = d
		q = e
		r = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = d
	q = e
	r = i
	goto b
cP:
	nA = m.G4
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	m.Env.PyErr_SetObject(m, nB, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto S
cQ:
	cA = m.T0[gy].(func(*base.Module, int32, int32, int32) int32)(m, aN, av, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	if cA == 0 {
		goto S
	}
	np = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aO = cA
	gA = np
	goto cS
cT:
	cB = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gB {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gB + 1
dz:
	gC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gC {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gC + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	gD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gD {
		goto bD
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gE
	if gE != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bD:
	bV = cC
	ba = cB
	gF = 1
	gG = b + 52
	goto cU
cX:
	gQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gQ {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gQ + 1
dB:
	d0 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < gR {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = gR + 1
dC:
	nt = m.Env.PyException_GetTraceback(m, aP)
	a = m.M
	aw = aP
	n = nt
	o = d0
	goto cY
c0:
	nw = m.G18
	if W == nw {
		goto bE
	}
	nx = m.G17
	if W == nx {
		goto bE
	}
	ny = m.G5
	if W != ny {
		goto dD
	}
bE:
	nz = m.G18
	g2 = base.B2i32(W == nz)
	goto bu
dD:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if gY <= gZ {
		g2 = gZ
		goto bu
	}
	u = d
	v = e
	w = gY
	x = 319
	goto c
bF:
	u = d
	v = e
	w = 0
	x = 322
	goto c
bG:
	u = h
	v = I
	w = i7
	x = i8
	goto c
j:
	i7 = bh
	i8 = 324
	goto bG
dE:
	i6 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = i6
	if i6 != 0 {
		ap = h
		aq = I
		goto i
	}
	jH = h
	jI = I
	jJ = bf
	goto bt
as:
	i2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i2 {
		goto bH
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i3
	if i3 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bH:
	if bg != 0 {
		goto dF
	}
	p = em
	q = en
	r = y
	goto b
dG:
	pa = m.G1
	pb = m.Env.Py_EnterRecursiveCall(m, pa+12782)
	a = m.M
	if pb != 0 {
		goto bI
	}
	i1 = m.T0[iB].(func(*base.Module, int32, int32, int32) int32)(m, k, iA, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if i1 != 0 {
		bg = i1
		goto as
	}
	pc = m.Env.PyErr_Occurred(m)
	a = m.M
	if pc != 0 {
		goto bI
	}
	pd = m.G1
	pe = m.G20
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	m.Env.PyErr_SetString(m, pf, pd+51519)
	a = m.M
bI:
	bg = 0
	goto as
dH:
	iC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iC {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iC + 1
dI:
	oZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	o0 = m.G12
	if oZ == o0 {
		goto dJ
	}
	ay = 0
	cL = -2147483646
	cM = ct
	aR = E
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	b4 = Fn445(m, aR, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	if ay == 0 {
		goto au
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iH {
		goto au
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iI
	if iI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iJ {
		goto bJ
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iK
	if iK != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bJ:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iL
	if b4 != 0 {
		goto dK
	}
	i7 = iL
	i8 = 326
	goto bG
bw:
	it = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	cK = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(it))) = aw
	if cK == 0 {
		goto av
	}
	iu = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iu {
		goto av
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iv
	if iv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
av:
	if o == 0 {
		goto aw
	}
	iw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iw {
		goto aw
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ix
	if ix != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	if n == 0 {
		goto ax
	}
	iy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iy {
		goto ax
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iz
	if iz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	oW = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[12])))
	oX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(oX)+64))
	if iB != 0 {
		goto dG
	}
	oY = m.Env.PyObject_Call(m, k, iA, int32(0))
	a = m.M
	bg = oY
	goto as
dk:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dL
	}
	nG = m.G22
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = m.Env.PyErr_GivenExceptionMatches(m, g9, nH)
	a = m.M
	if nI == 0 {
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	ha = Fn452(m, d1)
	a = m.M
	if ha == 0 {
		goto bF
	}
	aj = ha
	goto bx
dl:
	nM = m.Env.PyObject_GetAttr(m, aj, hb)
	a = m.M
	X = nM
	goto dm
dn:
	cD = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < hf {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = hf + 1
dM:
	hg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hg {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = hg + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	hh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hh {
		goto bK
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hi
	if hi != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bK:
	bY = cE
	bb = cD
	hj = 3
	hk = b + 52
	goto do
dq:
	G = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if G == 0 {
		u = d
		v = e
		w = al
		x = ak
		goto c
	}
	hC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hC {
		goto bL
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hD
	if hD != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bL:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d6
	n1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(n1)+112))
	bc = m.T0[d7].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	if bc == d6 {
		hF = d6
		goto dO
	}
	hE = m.T0[d7].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hE
	if hE != 0 {
		goto dP
	}
	hF = 1
dO:
	hG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hG {
		goto bM
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hH
	if hH != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bM:
	hI = 0
	n2 = Fn547(m)
	a = m.M
	if n2 != 0 {
		u = d
		v = e
		w = hI
		x = ak
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hF
	hJ = m.G1
	if bc != 0 {
		goto dQ
	}
	hK = 27635
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hJ + hK
	n3 = m.G9
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_Format(m, n4, hJ+53039, b+32)
	a = m.M
	u = d
	v = e
	w = hI
	x = ak
	goto c
dS:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	hy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hy {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = hy + 1
dT:
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	hz = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hz {
		d5 = b0
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = hz + 1
	d5 = b0
	goto bB
bA:
	if bZ < 3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	nU = m.G1
	nV = m.G9
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_Format(m, nW, nU+124945, b)
	a = m.M
	u = d
	v = e
	w = al
	x = ak
	goto c
dp:
	hv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hv == 2 {
		goto dS
	}
	bZ = hv
	goto bA
dU:
	d3 = 0
	if bZ < d3 {
		u = d
		v = e
		w = d3
		x = ak
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bZ
	hw = m.G1
	if bZ == 1 {
		goto dV
	}
	hx = 27635
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hw + hx
	nY = m.G9
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_Format(m, nZ, hw+53039, b+16)
	a = m.M
	u = d
	v = e
	w = d3
	x = ak
	goto c
dV:
	hx = 125320
	goto dW
dP:
	n6 = m.T0[d7].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	n7 = Fn550(m, n6)
	a = m.M
	if 0 <= n7 {
		goto dX
	}
	u = d
	v = e
	w = G
	x = ak
	goto c
dQ:
	hK = 125320
	goto dR
dX:
	hL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hL {
		I = bc
		goto ap
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hM
	if hM != 0 {
		I = bc
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	I = bc
	goto ap
dt:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto bN
	}
	oa = m.G22
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = m.Env.PyErr_GivenExceptionMatches(m, hV, ob)
	a = m.M
	if oc != 0 {
		goto dY
	}
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hW
	bh = hW
	goto j
bN:
	d9 = Fn452(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d9
	if d9 == 0 {
		bh = al
		goto j
	}
	aQ = d9
	goto dv
dY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bN
dw:
	og = m.Env.PyObject_GetAttr(m, aQ, hX)
	a = m.M
	g = og
	goto dx
dy:
	hZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hZ {
		goto bO
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h0
	if h0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	oh = m.G10
	if b2 != oh {
		goto dZ
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oi = m.G10
	if h1 != oi {
		goto d0
	}
	pU = *(*float64)(unsafe.Add(a, uint32(h)+8))
	pV = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_eq(pU, pV) != 0 {
		goto f
	}
	j = 1
a:
	iq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iq {
		goto bP
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ir
	if ir != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bP:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = is
	if j == is {
		goto dH
	}
	em = h
	en = I
	goto bw
f:
	j = 0
	goto a
d1:
	oU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	oV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = base.B2i32(oU-oV != 0)
	goto a
g:
	ip = 0
	if ax < ip {
		bh = ip
		goto j
	}
	j = ax
	goto a
ay:
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	ax = el
	goto g
k:
	ao = m.Env.PyObject_RichCompare(m, h, g, int32(3))
	a = m.M
	if ao == 0 {
		bh = al
		goto j
	}
	oP = m.G18
	if ao == oP {
		goto bQ
	}
	oQ = m.G17
	if ao == oQ {
		goto bQ
	}
	oR = m.G5
	if ao != oR {
		goto d2
	}
bQ:
	oS = m.G18
	cJ = base.B2i32(ao == oS)
d3:
	in = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < in {
		ax = cJ
		goto g
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = io
	if io != 0 {
		ax = cJ
		goto g
	}
	ek = ao
	el = cJ
	goto ay
dZ:
	oq = m.G26
	if b2 != oq {
		goto d4
	}
	if h == g {
		goto f
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	or = m.G26
	if h6 != or {
		goto d5
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cH != ed {
		goto d6
	}
	b3 = int32(uint32(cH) >> 3)
d7:
	if b3 != 0 {
		goto d8
	}
	j = 0
	goto a
d0:
	oj = m.G26
	if h1 != oj {
		goto k
	}
	ca = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(ea) {
		goto d9
	}
	h2 = 1
	ok = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_eq(ca, base.F64_convert_i32_s(ok*(h2-ea&3))) != 0 {
		goto f
	}
	j = h2
	goto a
d9:
	eb = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ca)<<1) {
		j = eb
		goto a
	}
	h3 = ea & 3
	if base.F64_ge(ca, float64(0)) == 0 {
		goto ea
	}
	ec = 1
	if uint32(ec) < uint32(h3) {
		j = ec
		goto a
	}
	if base.F64_lt(ca, float64(1.073741824e+09)) != 0 {
		j = ec
		goto a
	}
eb:
	am = m.Env.PyObject_RichCompare(m, h, g, int32(3))
	a = m.M
	if am == 0 {
		bh = al
		goto j
	}
	ol = m.G18
	if am == ol {
		goto bR
	}
	om = m.G17
	if am == om {
		goto bR
	}
	on = m.G5
	if am != on {
		goto ec
	}
bR:
	oo = m.G18
	cG = base.B2i32(am == oo)
ed:
	h4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < h4 {
		ax = cG
		goto g
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h5
	if h5 == 0 {
		ek = am
		el = cG
		goto ay
	}
	ax = cG
	goto g
ea:
	if h3 == 0 {
		j = eb
		goto a
	}
	if base.F64_gt(ca, float64(-1.073741824e+09)) != 0 {
		j = eb
		goto a
	}
	goto eb
ec:
	op = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	cG = op
	goto ed
d4:
	oB = m.G27
	if b2 != oB {
		goto ee
	}
	if h == g {
		goto f
	}
	oC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oD = m.G27
	if oC != oD {
		goto k
	}
	oE = m.Env.PyUnicode_Equal(m, h, g)
	a = m.M
	j = base.B2i32(oE == 0)
	goto a
d5:
	ou = m.G10
	if h6 != ou {
		goto k
	}
	cb = *(*float64)(unsafe.Add(a, uint32(g)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(eh) {
		goto ef
	}
	ih = 1
	ov = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_ne(cb, base.F64_convert_i32_s(ov*(ih-eh&3))) != 0 {
		j = ih
		goto a
	}
	goto f
d6:
	h7 = 3
	h8 = cH & h7
	if h8 != ed&h7 {
		j = 1
		goto a
	}
	h9 = 1
	ia = 3
	ib = int32(uint32(cH) >> (uint(ia) % 32))
	if base.B2i32(ib-int32(uint32(ed)>>(uint(ia)%32)) != 0)&base.B2i32(h8 != h9) != 0 {
		j = h9
		goto a
	}
	b3 = ib
	goto d7
d8:
	if b3 == 1 {
		goto d1
	}
	ic = b3 << 2
	id = 8
	ee = b3
	ef = g + ic + id
	eg = h + ic + id
eg:
	os = *(*int32)(unsafe.Add(a, uint32(eg)))
	ot = *(*int32)(unsafe.Add(a, uint32(ef)))
	ie = os - ot
	if uint32(ee) < 2 {
		goto eh
	}
	ig = -4
	if ie == 0 {
		ee = ee + -1
		ef = ef + ig
		eg = eg + ig
		goto eg
	}
eh:
	j = base.B2i32(ie != 0)
	goto a
ef:
	ei = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(cb)<<1) {
		j = ei
		goto a
	}
	ii = eh & 3
	if base.F64_ge(cb, float64(0)) == 0 {
		goto ei
	}
	ej = 1
	if uint32(ej) < uint32(ii) {
		j = ej
		goto a
	}
	if base.F64_lt(cb, float64(1.073741824e+09)) != 0 {
		j = ej
		goto a
	}
ej:
	an = m.Env.PyObject_RichCompare(m, h, g, int32(3))
	a = m.M
	if an == 0 {
		bh = al
		goto j
	}
	ow = m.G18
	if an == ow {
		goto bS
	}
	ox = m.G17
	if an == ox {
		goto bS
	}
	oy = m.G5
	if an != oy {
		goto ek
	}
bS:
	oz = m.G18
	cI = base.B2i32(an == oz)
el:
	ij = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ij {
		ax = cI
		goto g
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ik
	if ik == 0 {
		ek = an
		el = cI
		goto ay
	}
	ax = cI
	goto g
ei:
	if ii == 0 {
		j = ei
		goto a
	}
	if base.F64_gt(cb, float64(-1.073741824e+09)) != 0 {
		j = ei
		goto a
	}
	goto ej
ek:
	oA = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	cI = oA
	goto el
ee:
	oF = m.G31
	if b2 != oF {
		goto em
	}
	if h == g {
		goto f
	}
	il = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oG = m.G31
	if il != oG {
		goto en
	}
	oH = Fn574(m, h, g)
	a = m.M
	j = oH
	goto a
em:
	oK = m.G32
	if b2 != oK {
		goto k
	}
	if h == g {
		goto f
	}
	im = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oL = m.G32
	if im != oL {
		goto eo
	}
	oM = Fn576(m, h, g)
	a = m.M
	j = oM
	goto a
en:
	oI = m.G32
	if il != oI {
		goto k
	}
	oJ = Fn575(m, h, g)
	a = m.M
	j = oJ
	goto a
eo:
	oN = m.G31
	if im != oN {
		goto k
	}
	oO = Fn577(m, h, g)
	a = m.M
	j = oO
	goto a
d2:
	oT = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	cJ = oT
	goto d3
dJ:
	bd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iD {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = iD + 1
ep:
	iE = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iE {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = iE + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	eo = 3
	ep = b + 52
	iF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iF {
		ay = bd
		cL = eo
		cM = ep
		aR = be
		goto at
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iG
	if iG != 0 {
		ay = bd
		cL = eo
		cM = ep
		aR = be
		goto at
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ay = bd
	cL = eo
	cM = ep
	aR = be
	goto at
dK:
	iM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iM {
		goto bT
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iN
	if iN != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bT:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iO
	if o == iO {
		goto az
	}
	iP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iP {
		goto az
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iQ
	if iQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	if aw == 0 {
		goto aA
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iR {
		goto aA
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iS
	if iS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aA:
	if n == 0 {
		goto aB
	}
	iT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iT {
		goto aB
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iU
	if iU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aB:
	o1 = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[12])))
	o2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(o2)+64))
	if iW != 0 {
		goto er
	}
	o3 = m.Env.PyObject_Call(m, k, iV, int32(0))
	a = m.M
	bf = o3
bU:
	iY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iY {
		goto bV
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iZ
	if iZ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bV:
	if bf != 0 {
		goto es
	}
	p = h
	q = I
	r = y
	goto b
er:
	o4 = m.G1
	o5 = m.Env.Py_EnterRecursiveCall(m, o4+12782)
	a = m.M
	if o5 != 0 {
		goto bW
	}
	iX = m.T0[iW].(func(*base.Module, int32, int32, int32) int32)(m, k, iV, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iX != 0 {
		bf = iX
		goto bU
	}
	o6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o6 != 0 {
		goto bW
	}
	o7 = m.G1
	o8 = m.G20
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	m.Env.PyErr_SetString(m, o9, o7+51519)
	a = m.M
bW:
	bf = 0
	goto bU
es:
	i0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if i0 <= 1073741823 {
		goto dE
	}
	ap = h
	aq = I
	goto i
dF:
	i4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < i4 {
		goto bX
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = i5
	if i5 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bX:
	b5 = em
	b6 = en
	b7 = y
	goto c7
c1:
	pi = m.G1
	pj = m.Env.Py_EnterRecursiveCall(m, pi+12782)
	a = m.M
	if pj != 0 {
		goto bY
	}
	jk = m.T0[jj].(func(*base.Module, int32, int32, int32) int32)(m, k, bm, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jk != 0 {
		J = jk
		goto bf
	}
	pk = m.Env.PyErr_Occurred(m)
	a = m.M
	if pk != 0 {
		goto bY
	}
	pl = m.G1
	pm = m.G20
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	m.Env.PyErr_SetString(m, pn, pl+51519)
	a = m.M
bY:
	J = 0
	goto bf
c2:
	ps = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	eq = ps
	goto c3
c4:
	if bj == 0 {
		goto aC
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jr {
		goto aC
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = js
	if js != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aC:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jt
	if bk == jt {
		goto aD
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ju {
		goto aD
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jv
	if jv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aD:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jw
	if bl == jw {
		goto aE
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jx {
		goto aE
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jy
	if jy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aE:
	jz = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	cQ = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = aw
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jA
	if cQ == jA {
		goto aF
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jB {
		goto aF
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jC
	if jC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aF:
	if o == 0 {
		goto aG
	}
	jD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jD {
		goto aG
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jE
	if jE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	if n == 0 {
		ap = B
		aq = C
		goto i
	}
	jF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jF {
		ap = B
		aq = C
		goto i
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jG
	if jG != 0 {
		ap = B
		aq = C
		goto i
	}
	jH = B
	jI = C
	jJ = n
	goto bt
c5:
	jV = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(jV <= 1073741823) {
		p = B
		q = C
		r = y
		goto b
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jW
	if jW != 0 {
		p = B
		q = C
		r = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = B
	q = C
	r = y
	goto b
c6:
	px = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	py = *(*int32)(unsafe.Add(a, uint32(px)+84))
	if -1 < py {
		goto s
	}
	if -1 < j7 {
		goto s
	}
	pz = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if pz&1073741824 == 0 {
		goto s
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if pA&64 == 0 {
		goto s
	}
	es = *(*int32)(unsafe.Add(a, uint32(aS)+172))
	if es == 0 {
		goto et
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if j8 < 1 {
		goto r
	}
	et = es + 16
	j9 = j8
eu:
	pB = *(*int32)(unsafe.Add(a, uint32(et)))
	if pB == az {
		goto ab
	}
	ka = j9 + -1
	if ka == 0 {
		goto r
	}
	et = et + 4
	j9 = ka
	goto eu
s:
	pD = m.Env.PyErr_GivenExceptionMatches(m, aS, az)
	a = m.M
	ev = pD
	goto bk
et:
	eu = aS
ev:
	if eu == 0 {
		goto ew
	}
	kb = *(*int32)(unsafe.Add(a, uint32(eu)+128))
	if kb != az {
		eu = kb
		goto ev
	}
	goto ab
ew:
	pC = m.G24
	ev = base.B2i32(az == pC)
	goto bk
cr:
	if bs == 0 {
		goto aH
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lm {
		goto aH
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ln
	if ln != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aH:
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = lo
	if bt == lo {
		goto aI
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lp {
		goto aI
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lq
	if lq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aI:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = lr
	if bu == lr {
		goto aJ
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ls {
		goto aJ
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lt
	if lt != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aJ:
	lu = *(*int32)(unsafe.Add(a, uint32(br)+92))
	dw = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = b8
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = lv
	if dw == lv {
		goto aK
	}
	lw = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lw {
		goto aK
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lx
	if lx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aK:
	if Q == 0 {
		goto aL
	}
	ly = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ly {
		goto aL
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lz
	if lz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	if P == 0 {
		aV = f
		aW = K
		aX = L
		aY = N
		aZ = O
		a0 = R
		a1 = S
		goto h
	}
	lA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lA {
		aV = f
		aW = K
		aX = L
		aY = N
		aZ = O
		a0 = R
		a1 = S
		goto h
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lB
	if lB != 0 {
		aV = f
		aW = K
		aX = L
		aY = N
		aZ = O
		a0 = R
		a1 = S
		goto h
	}
	lC = f
	lD = K
	lE = L
	lF = N
	lG = O
	lH = P
	lI = R
	lJ = S
	goto a5
co:
	pI = m.G1
	pJ = m.Env.Py_EnterRecursiveCall(m, pI+12782)
	a = m.M
	if pJ != 0 {
		goto bZ
	}
	k7 = m.T0[k6].(func(*base.Module, int32, int32, int32) int32)(m, ar, aU, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if k7 != 0 {
		T = k7
		goto aX
	}
	pK = m.Env.PyErr_Occurred(m)
	a = m.M
	if pK != 0 {
		goto bZ
	}
	pL = m.G1
	pM = m.G20
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	m.Env.PyErr_SetString(m, pN, pL+51519)
	a = m.M
bZ:
	T = 0
	goto aX
cp:
	pS = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	ez = pS
	goto cq
}
func Fn625(m *base.Module, l0 int32) int32 {
	Fn619(m, l0)
	return 0
}
func Fn4873(m *base.Module, l0 int32) int32 {
	a := m.M
	var jW, b, jX, dh, jY, jZ, j0, di, dj, bZ, b0, dk, dl, dm, dn, do int32
	var dp, cl, j1, j2, j3, j4, cm, dq, cn, dr, j5, ds, co, j6, cp, j7 int32
	var dt, cq, du, dv, cr, dw, dx, cs, x, by, dy, dz, ct, j8, j9, aU int32
	var b1, at, ka, kb, dA, dB, kc, dC, dD, cu, bz, kd, ke, cv, b2, cw int32
	var cx, b3, b4, cy, b5, cz, cA, kf, kg, dE, dF, b6, kh, b7, dG, dH int32
	var ki, dI, dJ, kj, au, dK, kk, dL, kl, dM, km, dN, kn, dO, ko, dP int32
	var kp, dQ, dR, dS, cB, b8, kq, kr, ks, dT, b9, kt, dU, ku, dV, kv int32
	var dW, kw, dX, bA, dY, dZ, d0, d1, kx, ky, d2, kz, kA, kB, cC, kC int32
	var d3, kD, kE, kF, cD, kG, kH, kI, kJ, cE, kK, kL, d4, kM, kN, ad int32
	var cF, kO, kP, kQ, kR, am, bB, kS, kT, aV, d5, kU, kV, kW, d6, d7 int32
	var bC, kX, kY, aW, d8, kZ, k0, k1, d9, ea, bD, k2, k3, aX, eb, k4 int32
	var k5, k6, ec, ed, bE, k7, k8, aY, ee, k9, la, lb, ef, eg, eh, lc int32
	var cG, ld, av, ei, le, ej, aZ, ek, lf, lg, lh, el, em, en, eo, ep int32
	var li, cH, lj, aw, eq, lk, er, a0, es, ll, lm, ln, et, eu, ev, ew int32
	var ax, lo, lp, lq, lr, ls, lt, lu, ex, a1, a2, lv, lw, lx, ly, lz int32
	var lA, cI, ey, a3, lB, lC, lD, ez, eA, eB, eC, eD, ca, lE, lF, cJ int32
	var lG, r, cb, eE, eF, eG, an, eH, a4, eI, lH, lI, lJ, eJ, eK, a5 int32
	var eL, lK, lL, lM, eM, eN, a6, eO, lN, lO, lP, eP, eQ, a7, eR, lQ int32
	var lR, lS, eS, eT, eU, eV, eW, lT, cK, lU, ay, eX, lV, eY, a8, eZ int32
	var lW, lX, lY, e0, e1, e2, e3, cL, lZ, l1, l2, az, e4, l3, e5, a9 int32
	var e6, l4, l5, l6, e7, e8, e9, fa, cM, l7, l8, l9, aA, fb, ma, fc int32
	var ba, fd, mb, mc, md, fe, ff, fg, fh, cc, me, mf, mg, fi, mh, K int32
	var fj, fk, cd, fl, bb, fm, mi, mj, mk, fn, fo, bc, fp, ml, mm, mn int32
	var fq, fr, fs, ft, cN, mo, mp, mq, aB, fu, mr, fv, bd, fw, ms, mt int32
	var mu, fx, fy, fz, fA, ce, mv, mw, mx, my, L, fB, fC, cf, fD, be int32
	var fE, mz, mA, mB, fF, fG, bf, fH, mC, mD, mE, fI, fJ, fK, fL, cO int32
	var mF, mG, fM, mH, aC, fN, mI, fO, bg, fP, mJ, mK, mL, fQ, fR, fS int32
	var fT, cP, mM, mN, fU, mO, aD, fV, mP, fW, bh, fX, mQ, mR, mS, fY int32
	var fZ, f0, f1, cg, mT, mU, mV, mW, N, f2, f3, ch, f4, bi, f5, mX int32
	var mY, mZ, f6, f7, bj, f8, m0, m1, m2, f9, ga, gb, gc, cQ, m3, m4 int32
	var gd, m5, aE, ge, m6, gf, bk, gg, m7, m8, m9, gh, gi, gj, gk, cR int32
	var na, nb, gl, nc, aF, gm, nd, gn, bl, gp, ne, nf, ng, gq, gr, gs int32
	var gt, cS, nh, ni, gu, nj, aG, gv, nk, gw, bm, gx, nl, nm, nn, gy int32
	var gz, gA, gB, cT, no, np, gC, nq, aH, gD, nr, gE, bn, gF, ns, nt int32
	var nu, gG, gH, gI, gJ, cU, nv, nw, gK, nx, aI, gL, ny, gM, bo, gN int32
	var nz, nA, nB, gO, gP, gQ, gR, nC, nD, O, nE, nF, nG, nH, gS, gT int32
	var gU, gV, gW, gX, nI, cV, nJ, aJ, gY, nK, nL, bp, gZ, g0, nM, nN int32
	var nO, g1, g2, g3, g4, cW, nP, nQ, nR, aK, g5, nS, g6, bq, g7, nT int32
	var nU, nV, g8, g9, ha, hb, nW, nX, aL, cX, hc, nY, nZ, br, q, hd int32
	var he, hf, hg, hh, hi, P, hj, hk, hl, hm, y, aM, hn, cY, ho, n0 int32
	var n1, f, hp, n2, n3, hq, hr, g, hs, ht, n4, n5, n6, hu, hv, n7 int32
	var n8, n9, hw, hx, oa, ob, oc, hy, hz, od, oe, of, hA, hB, og, oh int32
	var oi, hC, hD, oj, ok, ol, hE, hF, om, on, oo, op, oq, or, hG, os int32
	var ot, hH, hI, hJ, hK, ae, hL, hM, ou, ov, ow, bF, ox, oy, oz, oA int32
	var ao, oB, bG, aN, hN, hO, oC, oD, oE, hP, oF, oG, hQ, hR, hS, oH int32
	var oI, aO, oJ, hT, oK, oL, oM, hU, hV, hW, hX, hY, hZ, h0, h1, s int32
	var h2, bH, h3, oN, oO, oP, h4, h5, oQ, oR, oS, h6, h7, oT, oU, oV int32
	var h8, h9, oW, oX, oY, ia, bI, oZ, o0, o1, o2, af, o3, o4, cZ, ib int32
	var bJ, ic, id, o5, o6, o7, ie, ig, h, ih, ci, o8, o9, pa, pb, ii int32
	var pc, pd, pe, pf, c0, pg, ph, pi, pj, k, ij, aP, ik, pk, pl, pm int32
	var il, im, pn, po, pp, in, io, pq, pr, ps, ip, iq, pt, pu, pv, ir int32
	var is, pw, px, py, it, iu, pz, pA, pB, iv, bK, pC, pD, pE, pF, ag int32
	var iw, pG, ix, iy, iz, iA, iB, iC, iD, iE, pH, pI, pJ, iF, iG, G int32
	var c1, iH, pK, pL, pM, iI, pN, pO, pP, bL, pQ, pR, pS, pT, ap, pU int32
	var bM, iJ, iK, pV, pW, pX, iL, iM, H, iN, c2, iO, pY, pZ, p0, iP int32
	var iQ, p1, p2, p3, iR, bN, p4, p5, p6, p7, aq, p8, bO, c3, iS, p9 int32
	var qa, qb, iT, iU, qc, qd, ar, qe, iV, qf, iW, qg, qh, as, iX, iY int32
	var c4, iZ, qi, qj, bs, bt, i0, i1, i2, i3, qk, bu, i4, i5, ql, bv int32
	var i6, i7, i8, i9, qm, qn, qo, ja, jb, qp, qq, ah, cj, I, jc, jd int32
	var qr, qs, qt, je, jf, qu, qv, qw, jg, bP, qx, qy, qz, qA, aQ, jh int32
	var qB, bQ, bw, ji, jj, jk, jl, jm, jn, qC, qD, qE, jo, jp, bx, jq int32
	var jr, qF, qG, qH, js, jt, c5, c6, c7, c8, ju, ai, aj, ak, jv, c9 int32
	var jw, t, u, v, w, z, A, B, C, jx, i, j, jy, l, n, o int32
	var p, jz, D, E, F, Q, R, S, T, jA, U, J, V, W, X, Y int32
	var jB, jC, bR, bS, bT, bU, bV, jD, jE, bW, bX, bY, aR, jF, jG, Z int32
	var aa, ab, jH, jI, aS, aT, jJ, jK, ac, da, db, jL, jM, qI, qJ, qK int32
	var dc, dd, jN, jO, jP, jQ, d, c, e, qL, jR, qM, qN, de, jS, ck int32
	var qO, jT, jU, qP, qQ, qR, qS, al, qT, qU, jV, df, dg int32
	var qV int64
	_, _, _, _, _, _, _, _ = j5, oB, oJ, o3, pG, pU, p8, qB
	jW = m.G0
	b = jW - 256
	m.G0 = b
	jX = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[16])))
	if dh == 0 {
		goto ba
	}
	if dh != l0 {
		goto bb
	}
	df = 0
	dg = b
y:
	m.G0 = dg + 256
	return df
ba:
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < di {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = di + 1
bc:
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[16]))) = l0
	bZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[17]))) = bZ
	b0 = 0
	if bZ == b0 {
		ac = b0
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dk {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dk + 1
bd:
	dl = m.G1
	dm = m.Env.PyImport_AddModuleRef(m, dl+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[18]))) = dm
	if dm == 0 {
		ac = b0
		goto h
	}
	dn = m.G1
	do = m.Env.PyImport_AddModuleRef(m, dn+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[19]))) = do
	if do == 0 {
		ac = b0
		goto h
	}
	dp = 0
	cl = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[16])))
	j2 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[18])))
	j3 = m.Env.PyObject_SetAttrString(m, j1, cl+95811, j2)
	a = m.M
	if j3 < dp {
		ac = dp
		goto h
	}
	j4 = m.G7
	cm = *(*int32)(unsafe.Add(a, uint32(j4)))
	if cm&-65536 == 51314688 {
		goto be
	}
	dq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cm) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cm)>>(uint(dq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cn + 23979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn + 54375
	dr = b + 48
	j5 = m.Env.PyOS_snprintf(m, dr, int32(200), cn+72655, b+dq)
	a = m.M
	ds = 1
	co = 0
	j6 = m.Env.PyErr_WarnEx(m, co, dr, ds)
	a = m.M
	if j6 < co {
		d = ds
		c = b
		e = co
		goto a
	}
be:
	cp = 0
	j7 = m.G1
	dt = m.Env.PyTuple_New(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[20]))) = dt
	if dt == cp {
		ac = cp
		goto h
	}
	cq = 0
	du = m.G1
	dv = m.Env.PyBytes_FromStringAndSize(m, du+125320, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[21]))) = dv
	if dv == cq {
		ac = cq
		goto h
	}
	cr = 0
	dw = m.G1
	dx = m.Env.PyUnicode_FromStringAndSize(m, dw+125320, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[22]))) = dx
	if dx == cr {
		ac = cr
		goto h
	}
	cs = 0
	x = m.Env.PyBytes_FromStringAndSize(m, cs, int32(4430))
	a = m.M
	if x == cs {
		d = 1
		c = b
		e = cs
		goto a
	}
	by = x + 16
	dy = 0
	dz = dy
	ct = dy
bf:
	j8 = m.G1
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(j8+351824+ct))))
	aU = dz
	b1 = j9 | 65280
	at = ct + 1
bg:
	if b1&1 == 0 {
		goto bh
	}
	ka = m.G1
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ka+351824+at))))
	*(*uint8)(unsafe.Add(a, uint32(by+aU))) = uint8(kb)
	dA = 1
	b3 = aU + dA
	b4 = at + dA
bi:
	if 4430 <= uint32(b3) {
		goto bj
	}
	if b1&512 == 0 {
		dz = b3
		ct = b4
		goto bf
	}
	aU = b3
	b1 = int32(uint32(b1) >> 1)
	at = b4
	goto bg
bb:
	jY = m.G1
	jZ = m.G6
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetString(m, j0, jY+120490)
	a = m.M
	df = -1
	dg = b
	goto y
i:
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[16])))
	if qU != 0 {
		goto bk
	}
	jV = -1
bl:
	df = jV
	dg = al
	goto y
a:
	qL = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[16])))
	if jR == 0 {
		goto bm
	}
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[17])))
	if e^1|base.B2i32(qN == 0) != 0 {
		ck = jR
		goto bn
	}
	de = m.G1
	Fn4890(m, de+23974, d, de+2233)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[16])))
	if jS == 0 {
		al = c
		goto i
	}
	ck = jS
bn:
	qO = m.G1
	*(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[16]))) = 0
	jT = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jT {
		al = c
		goto i
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jU
	if jU != 0 {
		al = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	al = c
	goto i
z:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = jP
	c = b
	e = jQ
	goto a
bo:
	qI = m.G1
	qJ = m.G6
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	m.Env.PyErr_SetString(m, qK, qI+71636)
	a = m.M
	dc = 1
	dd = 0
	jN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jN {
		d = dc
		c = b
		e = dd
		goto a
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jO
	if jO != 0 {
		d = dc
		c = b
		e = dd
		goto a
	}
	jP = dc
	jQ = dd
	goto z
m:
	da = 1
	db = 0
	jL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jL {
		d = da
		c = b
		e = db
		goto a
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jM
	if jM == 0 {
		jP = da
		jQ = db
		goto z
	}
	d = da
	c = b
	e = db
	goto a
h:
	d = 1
	c = b
	e = ac
	goto a
bj:
	if b4 != 2561 {
		goto bo
	}
	cy = 0
	b5 = cy
	cz = cy
	cA = cy
bp:
	kf = m.G1
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(kf+351024+b5))))
	dE = kg & 1023
	dF = 0
	b6 = m.Env.PyUnicode_DecodeUTF8(m, by+cz, dE, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6
	if b6 == dF {
		b7 = b6
		goto A
	}
	if uint32(cA) < 40 {
		b7 = b6
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b7 = kh
A:
	if b7 != 0 {
		goto bq
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto B
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	d = 1
	c = b
	e = 0
	goto a
bh:
	dB = at + 2
	kc = m.G1
	dC = kc + 351824 + at
	dD = int32(*(*int8)(unsafe.Add(a, uint32(dC))))
	cu = dD & 255
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(dC+1))))
	if dD <= -1 {
		goto br
	}
	cv = dB
	b2 = bz
	cw = cu
C:
	cx = b2 + 3
	if cx == 0 {
		goto bs
	}
	base.MemoryCopy(m, by+aU, by+(aU-(cw+b2))+-3, cx)
bs:
	b3 = cx + aU
	b4 = cv
	goto bi
br:
	if !(base.I32_extend8_s(bz) < 0) {
		cv = dB
		b2 = bz & 31
		cw = bz<<2&384 + cu
		goto C
	}
	kd = m.G1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd+351824+at+2))))
	cv = at + 3
	b2 = ke
	cw = bz<<7&16256 + cu
	goto C
bt:
	kj = m.G1
	au = by + dI
	dK = m.Env.PyBytes_FromStringAndSize(m, au, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[23]))) = dK
	if dK == 0 {
		goto m
	}
	kk = m.G1
	dL = m.Env.PyBytes_FromStringAndSize(m, au+62, int32(435))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[24]))) = dL
	if dL == 0 {
		goto m
	}
	kl = m.G1
	dM = m.Env.PyBytes_FromStringAndSize(m, au+497, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[25]))) = dM
	if dM == 0 {
		goto m
	}
	km = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, au+504, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[26]))) = dN
	if dN == 0 {
		goto m
	}
	kn = m.G1
	dO = m.Env.PyBytes_FromStringAndSize(m, au+509, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[27]))) = dO
	if dO == 0 {
		goto m
	}
	ko = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, au+543, int32(131))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[28]))) = dP
	if dP == 0 {
		goto m
	}
	kp = m.G1
	dQ = m.Env.PyBytes_FromStringAndSize(m, au+674, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[29]))) = dQ
	if dQ == 0 {
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dR {
		goto D
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dS
	if dS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	cB = 156
bu:
	b8 = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq+992500+cB)))
	ks = m.Env.PyObject_Hash(m, kr)
	a = m.M
	if ks == -1 {
		ac = b8
		goto h
	}
	dT = cB + 4
	if dT != 976 {
		cB = dT
		goto bu
	}
	b9 = 1
	kt = m.G1
	dU = m.Env.PyLong_FromLong(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[30]))) = dU
	if dU == 0 {
		d = b9
		c = b
		e = b8
		goto a
	}
	ku = m.G1
	dV = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[31]))) = dV
	if dV == 0 {
		d = b9
		c = b
		e = b8
		goto a
	}
	kv = m.G1
	dW = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[32]))) = dW
	if dW == 0 {
		d = b9
		c = b
		e = b8
		goto a
	}
	kw = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = kw
	dX = 1
	bA = m.Env.PyTuple_Pack(m, dX, b)
	a = m.M
	if bA == 0 {
		goto bv
	}
	dY = m.G1
	dZ = Fn4874(m, 0, dY+838368, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[33]))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < d0 {
		d2 = dZ
		goto bw
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = d1
	if d1 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bx:
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[33])))
	d2 = ky
bw:
	if d2 != 0 {
		goto by
	}
bv:
	kz = m.Env.PyErr_Occurred(m)
	a = m.M
	if kz != 0 {
		ac = dX
		goto h
	}
by:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA != 0 {
		goto g
	}
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB != 0 {
		goto g
	}
	cC = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[33])))
	d3 = Fn4874(m, kC, cC+838456, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[34]))) = d3
	if d3 != 0 {
		goto bz
	}
	kD = m.Env.PyErr_Occurred(m)
	a = m.M
	if kD != 0 {
		goto g
	}
bz:
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[35])))
	if kF == 0 {
		goto bA
	}
	cD = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[16])))
	kH = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[36])))
	kI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[37])))
	kJ = m.Env.PyObject_SetAttr(m, kG, kH, kI)
	a = m.M
	if kJ < 0 {
		goto g
	}
bA:
	cE = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cE == 0 {
		goto g
	}
	kK = m.G1
	kL = m.Env.PyDict_GetItemString(m, cE, kK+23979)
	a = m.M
	if kL != 0 {
		goto bB
	}
	d4 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[16])))
	kN = m.Env.PyDict_SetItemString(m, cE, d4+23979, kM)
	a = m.M
	if kN < 0 {
		goto g
	}
bB:
	ad = m.G1
	cF = m.G16
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[38]))) = cF
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[39]))) = cF
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[40]))) = cF
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[41]))) = ad + 993432
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[42]))) = ad + 993340
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[43]))) = ad + 993280
	kO = Fn4875(m)
	a = m.M
	if kO < 0 {
		goto g
	}
	kP = Fn4876(m)
	a = m.M
	if kP < 0 {
		goto g
	}
	kQ = Fn4877(m)
	a = m.M
	if kQ < 0 {
		goto g
	}
	kR = Fn4878(m)
	a = m.M
	if kR < 0 {
		goto g
	}
	am = 1
	bB = 0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[44])))
	aV = Fn4879(m, kT, bB, bB, bB, bB)
	a = m.M
	if aV != 0 {
		goto bC
	}
	d = 5
	c = b
	e = am
	goto a
bq:
	ki = m.G1
	*(*int32)(unsafe.Add(a, uint32(ki+992500+b5+156))) = b7
	dI = cz + dE
	dJ = cA + 1
	if dJ != 198 {
		b5 = b5 + 4
		cz = dI
		cA = dJ
		goto bp
	}
	goto bt
g:
	ac = 1
	goto h
bC:
	d5 = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[17])))
	kV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[44])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, aV)
	a = m.M
	if 0 <= kW {
		goto bD
	}
	Q = 5
	R = aV
	S = bB
	T = 0
j:
	jA = 0
	U = Q
	J = R
	V = jA
	W = S
	X = T
	Y = jA
k:
	jB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jB {
		goto E
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jC
	if jC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	if V == 0 {
		bW = U
		bX = W
		bY = X
		aR = Y
		goto p
	}
	bR = U
	bS = V
	bT = W
	bU = X
	bV = Y
F:
	jD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jD {
		bW = bR
		bX = bT
		bY = bU
		aR = bV
		goto p
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jE
	if jE != 0 {
		bW = bR
		bX = bT
		bY = bU
		aR = bV
		goto p
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	bW = bR
	bX = bT
	bY = bU
	aR = bV
p:
	if aR == 0 {
		goto q
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jF {
		goto q
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jG
	if jG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
q:
	if bY == 0 {
		aS = bW
		aT = bX
		goto r
	}
	Z = bW
	aa = bX
	ab = bY
n:
	jH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jH {
		aS = Z
		aT = aa
		goto r
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jI
	if jI != 0 {
		aS = Z
		aT = aa
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	aS = Z
	aT = aa
r:
	if aT == 0 {
		d = aS
		c = b
		e = am
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jJ {
		d = aS
		c = b
		e = am
		goto a
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jK
	if jK != 0 {
		d = aS
		c = b
		e = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	d = aS
	c = b
	e = am
	goto a
bD:
	d6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d6 {
		goto G
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d7
	if d7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
G:
	bC = 0
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[45])))
	aW = Fn4879(m, kY, bC, bC, bC, bC)
	a = m.M
	if aW == 0 {
		d = 6
		c = b
		e = am
		goto a
	}
	d8 = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[17])))
	k0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[45])))
	k1 = m.Env.PyDict_SetItem(m, kZ, k0, aW)
	a = m.M
	if !(0 <= k1) {
		Q = 6
		R = aW
		S = bC
		T = 0
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d9 {
		goto H
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ea
	if ea != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
H:
	bD = 0
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[46])))
	aX = Fn4879(m, k3, bD, bD, bD, bD)
	a = m.M
	if aX == 0 {
		d = 7
		c = b
		e = am
		goto a
	}
	eb = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[17])))
	k5 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[46])))
	k6 = m.Env.PyDict_SetItem(m, k4, k5, aX)
	a = m.M
	if !(0 <= k6) {
		Q = 7
		R = aX
		S = bD
		T = 0
		goto j
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ec {
		goto I
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ed
	if ed != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
I:
	bE = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[47])))
	aY = Fn4879(m, k8, bE, bE, bE, bE)
	a = m.M
	if aY == 0 {
		d = 8
		c = b
		e = am
		goto a
	}
	ee = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[17])))
	la = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[47])))
	lb = m.Env.PyDict_SetItem(m, k9, la, aY)
	a = m.M
	if !(0 <= lb) {
		Q = 8
		R = aY
		S = bE
		T = 0
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ef {
		goto J
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eg
	if eg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
J:
	eh = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lc
	cG = 0
	ld = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[49])))
	av = Fn4879(m, ld, b+48, 1, cG, cG)
	a = m.M
	if av == 0 {
		d = 9
		c = b
		e = 1
		goto a
	}
	ei = 9
	le = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[48])))
	aZ = Fn4880(m, av, ej)
	a = m.M
	if aZ == 0 {
		D = ei
		E = av
		F = cG
		goto e
	}
	ek = 0
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[17])))
	lh = m.Env.PyDict_SetItem(m, lg, ej, aZ)
	a = m.M
	if lh < ek {
		l = ei
		n = av
		o = aZ
		p = ek
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < el {
		goto K
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = em
	if em != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
K:
	en = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	ep = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = li
	cH = 0
	lj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[51])))
	aw = Fn4879(m, lj, b+48, 1, cH, cH)
	a = m.M
	if aw != 0 {
		goto bE
	}
	d = 10
	c = b
	e = 1
	goto a
e:
	Q = D
	R = E
	S = F
	T = 0
	goto j
c:
	jz = 0
	U = l
	J = n
	V = o
	W = p
	X = jz
	Y = jz
	goto k
bE:
	eq = 10
	lk = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[50])))
	a0 = Fn4880(m, aw, er)
	a = m.M
	if a0 == 0 {
		D = eq
		E = aw
		F = cH
		goto e
	}
	es = 0
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[17])))
	ln = m.Env.PyDict_SetItem(m, lm, er, a0)
	a = m.M
	if ln < es {
		l = eq
		n = aw
		o = a0
		p = es
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < et {
		goto M
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eu
	if eu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	ev = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ev {
		goto N
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ew
	if ew != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	ax = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[58])))
	ex = 0
	a1 = Fn4879(m, lu, b+48, 6, ex, ex)
	a = m.M
	if a1 == 0 {
		d = 11
		c = b
		e = 1
		goto a
	}
	a2 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lA
	cI = 0
bF:
	ey = *(*int32)(unsafe.Add(a, uint32(b+48+cI)))
	a3 = Fn4880(m, a1, ey)
	a = m.M
	if a3 == 0 {
		goto O
	}
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[17])))
	lD = m.Env.PyDict_SetItem(m, lC, ey, a3)
	a = m.M
	if lD < 0 {
		goto O
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ez {
		goto P
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eA
	if eA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	eB = cI + 4
	if eB != 24 {
		cI = eB
		goto bF
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eC {
		goto Q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eD
	if eD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Q:
	ca = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lE
	qV = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = qV
	lF = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lF
	cJ = 0
	lG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[62])))
	r = Fn4879(m, lG, b+48, 4, cJ, cJ)
	a = m.M
	if r != 0 {
		goto bG
	}
	d = 13
	c = b
	e = 1
	goto a
b:
	jy = 0
	Q = i
	R = j
	S = jy
	T = jy
	goto j
f:
	jx = 0
	U = z
	J = A
	V = B
	W = jx
	X = C
	Y = jx
	goto k
R:
	gV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gV {
		goto S
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gW
	if gW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	if gU == 0 {
		goto o
	}
	gX = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nI
	cV = 0
	nJ = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[64])))
	aJ = Fn4879(m, nJ, b+48, 1, cV, cV)
	a = m.M
	if aJ != 0 {
		goto bH
	}
	d = 36
	c = b
	e = 1
	goto a
O:
	l = 11
	n = a1
	o = a3
	p = 0
	goto c
bG:
	cb = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[61])))
	eF = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[65])))
	eG = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[60])))
	an = 13
	eH = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[59])))
	a4 = Fn4880(m, r, eH)
	a = m.M
	if a4 == 0 {
		D = an
		E = r
		F = cJ
		goto e
	}
	eI = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[17])))
	lJ = m.Env.PyDict_SetItem(m, lI, eH, a4)
	a = m.M
	if lJ < eI {
		l = an
		n = r
		o = a4
		p = eI
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
T:
	a5 = Fn4880(m, r, eG)
	a = m.M
	if a5 == 0 {
		i = an
		j = r
		goto b
	}
	eL = 0
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[17])))
	lM = m.Env.PyDict_SetItem(m, lL, eG, a5)
	a = m.M
	if lM < eL {
		l = an
		n = r
		o = a5
		p = eL
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eM {
		goto U
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eN
	if eN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
U:
	a6 = Fn4880(m, r, eF)
	a = m.M
	if a6 == 0 {
		i = an
		j = r
		goto b
	}
	eO = 0
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[17])))
	lP = m.Env.PyDict_SetItem(m, lO, eF, a6)
	a = m.M
	if lP < eO {
		l = an
		n = r
		o = a6
		p = eO
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eP {
		goto V
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eQ
	if eQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	a7 = Fn4880(m, r, eE)
	a = m.M
	if a7 == 0 {
		i = an
		j = r
		goto b
	}
	eR = 0
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[17])))
	lS = m.Env.PyDict_SetItem(m, lR, eE, a7)
	a = m.M
	if lS < eR {
		l = an
		n = r
		o = a7
		p = eR
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eS {
		goto W
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eT
	if eT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	eU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eU {
		goto X
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eV
	if eV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	eW = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lT
	cK = 0
	lU = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[67])))
	ay = Fn4879(m, lU, b+48, 1, cK, cK)
	a = m.M
	if ay == 0 {
		d = 19
		c = b
		e = 1
		goto a
	}
	eX = 19
	lV = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[66])))
	a8 = Fn4880(m, ay, eY)
	a = m.M
	if a8 == 0 {
		D = eX
		E = ay
		F = cK
		goto e
	}
	eZ = 0
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[17])))
	lY = m.Env.PyDict_SetItem(m, lX, eY, a8)
	a = m.M
	if lY < eZ {
		l = eX
		n = ay
		o = a8
		p = eZ
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e0 {
		goto Y
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e1
	if e1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Y:
	e2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e2 {
		goto Z
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = e3
	if e3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Z:
	cL = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lZ
	l1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[69])))
	l2 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[70])))
	az = Fn4879(m, l1, b+48, 1, l2, 2)
	a = m.M
	if az == 0 {
		d = 21
		c = b
		e = 1
		goto a
	}
	e4 = 21
	l3 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[68])))
	a9 = Fn4880(m, az, e5)
	a = m.M
	if a9 == 0 {
		i = e4
		j = az
		goto b
	}
	e6 = 0
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[17])))
	l6 = m.Env.PyDict_SetItem(m, l5, e5, a9)
	a = m.M
	if l6 < e6 {
		l = e4
		n = az
		o = a9
		p = e6
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e7 {
		goto aa
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8
	if e8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aa:
	e9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e9 {
		goto ab
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fa
	if fa != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ab:
	cM = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[72])))
	l9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[73])))
	aA = Fn4879(m, l8, b+48, 1, l9, 2)
	a = m.M
	if aA == 0 {
		d = 22
		c = b
		e = 1
		goto a
	}
	fb = 22
	ma = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[71])))
	ba = Fn4880(m, aA, fc)
	a = m.M
	if ba == 0 {
		i = fb
		j = aA
		goto b
	}
	fd = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[17])))
	md = m.Env.PyDict_SetItem(m, mc, fc, ba)
	a = m.M
	if md < fd {
		l = fb
		n = aA
		o = ba
		p = fd
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fe {
		goto ac
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ff
	if ff != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ac:
	fg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fg {
		goto ad
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fh
	if fh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ad:
	cc = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[76])))
	fi = 2
	mh = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[77])))
	K = Fn4879(m, mg, b+48, fi, mh, fi)
	a = m.M
	if K == 0 {
		d = 23
		c = b
		e = 1
		goto a
	}
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[75])))
	cd = 23
	fl = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[74])))
	bb = Fn4880(m, K, fl)
	a = m.M
	if bb == 0 {
		i = cd
		j = K
		goto b
	}
	fm = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[17])))
	mk = m.Env.PyDict_SetItem(m, mj, fl, bb)
	a = m.M
	if mk < fm {
		l = cd
		n = K
		o = bb
		p = fm
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fn {
		goto ae
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fo
	if fo != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ae:
	bc = Fn4880(m, K, fk)
	a = m.M
	if bc == 0 {
		i = cd
		j = K
		goto b
	}
	fp = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[17])))
	mn = m.Env.PyDict_SetItem(m, mm, fk, bc)
	a = m.M
	if mn < fp {
		z = cd
		A = K
		B = bc
		C = fp
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
af:
	fs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fs {
		goto ag
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ft
	if ft != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	cN = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[47])))
	mq = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[79])))
	aB = Fn4879(m, mp, b+48, 1, mq, 2)
	a = m.M
	if aB == 0 {
		d = 24
		c = b
		e = 1
		goto a
	}
	fu = 24
	mr = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[78])))
	bd = Fn4880(m, aB, fv)
	a = m.M
	if bd == 0 {
		i = fu
		j = aB
		goto b
	}
	fw = 0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[17])))
	mu = m.Env.PyDict_SetItem(m, mt, fv, bd)
	a = m.M
	if mu < fw {
		z = fu
		A = aB
		B = bd
		C = fw
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fx {
		goto ah
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fy
	if fy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ah:
	fz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fz {
		goto ai
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fA
	if fA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ai:
	ce = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[82])))
	my = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[83])))
	L = Fn4879(m, mx, b+48, 2, my, 1)
	a = m.M
	if L == 0 {
		d = 25
		c = b
		e = 1
		goto a
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[81])))
	cf = 25
	fD = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[80])))
	be = Fn4880(m, L, fD)
	a = m.M
	if be == 0 {
		i = cf
		j = L
		goto b
	}
	fE = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[17])))
	mB = m.Env.PyDict_SetItem(m, mA, fD, be)
	a = m.M
	if mB < fE {
		l = cf
		n = L
		o = be
		p = fE
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fF {
		goto aj
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fG
	if fG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aj:
	bf = Fn4880(m, L, fC)
	a = m.M
	if bf == 0 {
		i = cf
		j = L
		goto b
	}
	fH = 0
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[17])))
	mE = m.Env.PyDict_SetItem(m, mD, fC, bf)
	a = m.M
	if mE < fH {
		z = cf
		A = L
		B = bf
		C = fH
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fI {
		goto ak
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fJ
	if fJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ak:
	fK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fK {
		goto al
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fL
	if fL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	cO = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[85])))
	fM = 1
	mH = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[86])))
	aC = Fn4879(m, mG, b+48, fM, mH, fM)
	a = m.M
	if aC == 0 {
		d = 26
		c = b
		e = 1
		goto a
	}
	fN = 26
	mI = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[84])))
	bg = Fn4880(m, aC, fO)
	a = m.M
	if bg == 0 {
		i = fN
		j = aC
		goto b
	}
	fP = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[17])))
	mL = m.Env.PyDict_SetItem(m, mK, fO, bg)
	a = m.M
	if mL < fP {
		z = fN
		A = aC
		B = bg
		C = fP
		goto f
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fQ {
		goto am
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fR
	if fR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
am:
	fS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fS {
		goto an
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fT
	if fT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	cP = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[88])))
	fU = 1
	mO = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[89])))
	aD = Fn4879(m, mN, b+48, fU, mO, fU)
	a = m.M
	if aD == 0 {
		d = 27
		c = b
		e = 1
		goto a
	}
	fV = 27
	mP = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[87])))
	bh = Fn4880(m, aD, fW)
	a = m.M
	if bh == 0 {
		i = fV
		j = aD
		goto b
	}
	fX = 0
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[17])))
	mS = m.Env.PyDict_SetItem(m, mR, fW, bh)
	a = m.M
	if mS < fX {
		z = fV
		A = aD
		B = bh
		C = fX
		goto f
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fY {
		goto ao
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fZ
	if fZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ao:
	f0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f0 {
		goto ap
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f1
	if f1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ap:
	cg = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[92])))
	mW = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[93])))
	N = Fn4879(m, mV, b+48, 2, mW, 1)
	a = m.M
	if N == 0 {
		d = 28
		c = b
		e = 1
		goto a
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[91])))
	ch = 28
	f4 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[90])))
	bi = Fn4880(m, N, f4)
	a = m.M
	if bi == 0 {
		i = ch
		j = N
		goto b
	}
	f5 = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[17])))
	mZ = m.Env.PyDict_SetItem(m, mY, f4, bi)
	a = m.M
	if mZ < f5 {
		l = ch
		n = N
		o = bi
		p = f5
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f6 {
		goto aq
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f7
	if f7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aq:
	bj = Fn4880(m, N, f3)
	a = m.M
	if bj == 0 {
		i = ch
		j = N
		goto b
	}
	f8 = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[17])))
	m2 = m.Env.PyDict_SetItem(m, m1, f3, bj)
	a = m.M
	if m2 < f8 {
		z = ch
		A = N
		B = bj
		C = f8
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f9 {
		goto ar
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ga
	if ga != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ar:
	gb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gb {
		goto as
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gc
	if gc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	cQ = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[95])))
	gd = 1
	m5 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[96])))
	aE = Fn4879(m, m4, b+48, gd, m5, gd)
	a = m.M
	if aE == 0 {
		d = 29
		c = b
		e = 1
		goto a
	}
	ge = 29
	m6 = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[94])))
	bk = Fn4880(m, aE, gf)
	a = m.M
	if bk == 0 {
		i = ge
		j = aE
		goto b
	}
	gg = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[17])))
	m9 = m.Env.PyDict_SetItem(m, m8, gf, bk)
	a = m.M
	if m9 < gg {
		z = ge
		A = aE
		B = bk
		C = gg
		goto f
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gh {
		goto at
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gi
	if gi != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
at:
	gj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gj {
		goto au
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gk
	if gk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
au:
	cR = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[98])))
	gl = 1
	nc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[99])))
	aF = Fn4879(m, nb, b+48, gl, nc, gl)
	a = m.M
	if aF == 0 {
		d = 30
		c = b
		e = 1
		goto a
	}
	gm = 30
	nd = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[97])))
	bl = Fn4880(m, aF, gn)
	a = m.M
	if bl == 0 {
		i = gm
		j = aF
		goto b
	}
	gp = 0
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[17])))
	ng = m.Env.PyDict_SetItem(m, nf, gn, bl)
	a = m.M
	if ng < gp {
		z = gm
		A = aF
		B = bl
		C = gp
		goto f
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gq {
		goto av
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gr
	if gr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
av:
	gs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gs {
		goto aw
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gt
	if gt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aw:
	cS = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[101])))
	gu = 1
	nj = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[102])))
	aG = Fn4879(m, ni, b+48, gu, nj, gu)
	a = m.M
	if aG == 0 {
		d = 31
		c = b
		e = 1
		goto a
	}
	gv = 31
	nk = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[100])))
	bm = Fn4880(m, aG, gw)
	a = m.M
	if bm == 0 {
		i = gv
		j = aG
		goto b
	}
	gx = 0
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[17])))
	nn = m.Env.PyDict_SetItem(m, nm, gw, bm)
	a = m.M
	if nn < gx {
		z = gv
		A = aG
		B = bm
		C = gx
		goto f
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gy {
		goto ax
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gz
	if gz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ax:
	gA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gA {
		goto ay
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gB
	if gB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ay:
	cT = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = no
	np = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[104])))
	gC = 1
	nq = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[105])))
	aH = Fn4879(m, np, b+48, gC, nq, gC)
	a = m.M
	if aH == 0 {
		d = 32
		c = b
		e = 1
		goto a
	}
	gD = 32
	nr = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[103])))
	bn = Fn4880(m, aH, gE)
	a = m.M
	if bn == 0 {
		i = gD
		j = aH
		goto b
	}
	gF = 0
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[17])))
	nu = m.Env.PyDict_SetItem(m, nt, gE, bn)
	a = m.M
	if nu < gF {
		z = gD
		A = aH
		B = bn
		C = gF
		goto f
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gG {
		goto az
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gH
	if gH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
az:
	gI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gI {
		goto aA
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gJ
	if gJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aA:
	cU = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[107])))
	gK = 1
	nx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[108])))
	aI = Fn4879(m, nw, b+48, gK, nx, gK)
	a = m.M
	if aI == 0 {
		d = 33
		c = b
		e = 1
		goto a
	}
	gL = 33
	ny = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[106])))
	bo = Fn4880(m, aI, gM)
	a = m.M
	if bo == 0 {
		i = gL
		j = aI
		goto b
	}
	gN = 0
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[17])))
	nB = m.Env.PyDict_SetItem(m, nA, gM, bo)
	a = m.M
	if nB < gN {
		z = gL
		A = aI
		B = bo
		C = gN
		goto f
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gO {
		goto aB
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gP
	if gP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aB:
	gQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gQ {
		goto aC
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gR
	if gR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aC:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[52])))
	O = Fn4881(m, nD)
	a = m.M
	if O == 0 {
		d = 35
		c = b
		e = 1
		goto a
	}
	nE = m.G18
	if O == nE {
		goto aD
	}
	nF = m.G17
	if O == nF {
		goto aD
	}
	nG = m.G5
	if O != nG {
		goto bI
	}
aD:
	nH = m.G18
	gU = base.B2i32(O == nH)
	goto R
bI:
	gS = 0
	gT = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if gS <= gT {
		gU = gT
		goto R
	}
	Q = 35
	R = O
	S = gS
	T = 0
	goto j
d:
	U = t
	J = P
	V = aM
	W = u
	X = v
	Y = w
	goto k
aE:
	jw = 0
	t = y
	u = jw
	v = f
	w = jw
	goto d
s:
	t = 61
	u = 0
	v = f
	w = c9
	goto d
o:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto bJ
	}
	d = 65
	c = b
	e = 1
	goto a
bH:
	gY = 36
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[63])))
	bp = Fn4880(m, aJ, nL)
	a = m.M
	if bp == 0 {
		D = gY
		E = aJ
		F = cV
		goto e
	}
	gZ = 0
	g0 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[17])))
	nN = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[109])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, bp)
	a = m.M
	if nO < gZ {
		z = gY
		A = aJ
		B = bp
		C = gZ
		goto f
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g1 {
		goto aF
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g2
	if g2 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aF:
	g3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g3 {
		goto aG
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g4
	if g4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aG:
	cW = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[111])))
	nR = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[112])))
	aK = Fn4879(m, nQ, b+48, 1, nR, 2)
	a = m.M
	if aK == 0 {
		d = 38
		c = b
		e = 1
		goto a
	}
	g5 = 38
	nS = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[110])))
	bq = Fn4880(m, aK, g6)
	a = m.M
	if bq == 0 {
		i = g5
		j = aK
		goto b
	}
	g7 = 0
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[17])))
	nV = m.Env.PyDict_SetItem(m, nU, g6, bq)
	a = m.M
	if nV < g7 {
		z = g5
		A = aK
		B = bq
		C = g7
		goto f
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g8 {
		goto aH
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g9
	if g9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aH:
	ha = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ha {
		goto aI
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hb
	if hb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aI:
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[109])))
	aL = Fn4881(m, nX)
	a = m.M
	if aL == 0 {
		d = 40
		c = b
		e = 1
		goto a
	}
	cX = 0
	hc = 40
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[55])))
	br = Fn4881(m, nZ)
	a = m.M
	if br == cX {
		D = hc
		E = aL
		F = cX
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	q = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if q == 0 {
		hd = 0
		U = hc
		J = aL
		V = br
		W = cX
		X = hd
		Y = hd
		goto k
	}
	he = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < he {
		goto aJ
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hf
	if hf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aJ:
	hg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hg {
		goto aK
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hh
	if hh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aK:
	hi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hi {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = hi + 1
bK:
	P = Fn4882(m, q)
	a = m.M
	if P == 0 {
		hj = 0
		bR = 40
		bS = q
		bT = hj
		bU = hj
		bV = q
		goto F
	}
	hk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hk {
		goto aL
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hl
	if hl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aL:
	hm = 0
	y = 40
	aM = Fn4883(m, P)
	a = m.M
	if aM == 0 {
		hn = 0
		U = y
		J = P
		V = hn
		W = hm
		X = hn
		Y = q
		goto k
	}
	cY = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[113])))
	n0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[114])))
	n1 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[115])))
	f = Fn4884(m, aM, P, ho, ho, n0, n1)
	a = m.M
	if f == 0 {
		t = y
		u = hm
		v = 0
		w = q
		goto d
	}
	if P == q {
		goto bL
	}
	hp = 0
	n2 = m.G1
	n3 = m.Env.PyDict_SetItemString(m, f, n2+96764, q)
	a = m.M
	if !(hp <= n3) {
		t = y
		u = hp
		v = f
		w = q
		goto d
	}
bL:
	hq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hq {
		goto aM
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hr
	if hr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		goto aE
	}
	hs = 0
	ht = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[116])))
	n5 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[117])))
	n6 = m.Env.PyDict_SetItem(m, g, n4, n5)
	a = m.M
	if n6 < hs {
		t = y
		u = hs
		v = f
		w = g
		goto d
	}
	hu = 0
	hv = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[118])))
	n8 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[119])))
	n9 = m.Env.PyDict_SetItem(m, g, n7, n8)
	a = m.M
	if n9 < hu {
		t = y
		u = hu
		v = f
		w = g
		goto d
	}
	hw = 0
	hx = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[120])))
	ob = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[121])))
	oc = m.Env.PyDict_SetItem(m, g, oa, ob)
	a = m.M
	if oc < hw {
		t = y
		u = hw
		v = f
		w = g
		goto d
	}
	hy = 0
	hz = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[122])))
	oe = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[123])))
	of = m.Env.PyDict_SetItem(m, g, od, oe)
	a = m.M
	if of < hy {
		t = y
		u = hy
		v = f
		w = g
		goto d
	}
	hA = 0
	hB = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[124])))
	oh = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[125])))
	oi = m.Env.PyDict_SetItem(m, g, og, oh)
	a = m.M
	if oi < hA {
		t = y
		u = hA
		v = f
		w = g
		goto d
	}
	hC = 0
	hD = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[126])))
	ok = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[127])))
	ol = m.Env.PyDict_SetItem(m, g, oj, ok)
	a = m.M
	if ol < hC {
		t = y
		u = hC
		v = f
		w = g
		goto d
	}
	hE = 0
	hF = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[128])))
	on = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[129])))
	oo = m.Env.PyDict_SetItem(m, g, om, on)
	a = m.M
	if oo < hE {
		t = y
		u = hE
		v = f
		w = g
		goto d
	}
	op = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oq = m.G16
	or = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[130])))
	if op != oq {
		goto bM
	}
	os = m.Env.PyDict_SetItem(m, f, hG, g)
	a = m.M
	hH = os
bN:
	hI = 0
	if hH < hI {
		t = y
		u = hI
		v = f
		w = g
		goto d
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hJ {
		goto aN
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hK
	if hK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae != 0 {
		goto bO
	}
	hL = 0
	t = 61
	u = hL
	v = f
	w = hL
	goto d
bM:
	ot = m.Env.PyObject_SetItem(m, f, hG, g)
	a = m.M
	hH = ot
	goto bN
bO:
	hM = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[131])))
	ov = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[132])))
	ow = m.Env.PyDict_SetItem(m, ae, ou, ov)
	a = m.M
	if ow < 0 {
		c9 = ae
		goto s
	}
	bF = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[133])))
	oy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[114])))
	oz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[17])))
	oA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[134])))
	ao = Fn4885(m, bF+838272, 2, ox, oy, oz, oA)
	a = m.M
	if ao == 0 {
		c9 = ae
		goto s
	}
	oB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = ae
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bG {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG + 1
	if bG == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG
	if bG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	aN = Fn4886(m, ao)
	a = m.M
	if aN == 0 {
		t = 61
		u = ao
		v = f
		w = 0
		goto d
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hN {
		goto aO
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hO
	if hO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aO:
	oC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oD = m.G16
	oE = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[135])))
	if oC != oD {
		goto bP
	}
	oF = m.Env.PyDict_SetItem(m, f, hP, aN)
	a = m.M
	hQ = oF
bQ:
	if hQ < 0 {
		c9 = aN
		goto s
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hR {
		goto aP
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hS
	if hS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aP:
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[113])))
	aO = Fn4887(m, aM, oI, P, f)
	a = m.M
	if aO == 0 {
		goto aE
	}
	oJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	hT = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[17])))
	oL = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[113])))
	oM = m.Env.PyDict_SetItem(m, oK, oL, aO)
	a = m.M
	if 0 <= oM {
		goto bR
	}
	t = y
	u = 0
	v = f
	w = aO
	goto d
bP:
	oG = m.Env.PyObject_SetItem(m, f, hP, aN)
	a = m.M
	hQ = oG
	goto bQ
bR:
	hU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hU {
		goto aQ
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hV
	if hV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aQ:
	hW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hW {
		goto aR
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hX
	if hX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aR:
	hY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hY {
		goto aS
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hZ
	if hZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aS:
	h0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h0 {
		goto o
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h1
	if h1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto o
bJ:
	h2 = 0
	bH = 65
	h3 = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[136])))
	oO = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[137])))
	oP = m.Env.PyDict_SetItem(m, s, oN, oO)
	a = m.M
	if oP < h2 {
		D = bH
		E = s
		F = h2
		goto e
	}
	h4 = 0
	h5 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[138])))
	oR = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[139])))
	oS = m.Env.PyDict_SetItem(m, s, oQ, oR)
	a = m.M
	if oS < h4 {
		D = bH
		E = s
		F = h4
		goto e
	}
	h6 = 0
	h7 = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[140])))
	oU = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[141])))
	oV = m.Env.PyDict_SetItem(m, s, oT, oU)
	a = m.M
	if oV < h6 {
		D = bH
		E = s
		F = h6
		goto e
	}
	h8 = 0
	h9 = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[131])))
	oX = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[142])))
	oY = m.Env.PyDict_SetItem(m, s, oW, oX)
	a = m.M
	if oY < h8 {
		D = bH
		E = s
		F = h8
		goto e
	}
	ia = 0
	bI = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[143])))
	o0 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[114])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[17])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[144])))
	af = Fn4885(m, bI+838288, ia, oZ, o0, o1, o2)
	a = m.M
	if af == 0 {
		Q = bH
		R = s
		S = 0
		T = ia
		goto j
	}
	o3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	o4 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = cZ
	ib = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ib {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ib + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = s
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ + 1
	if bJ == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	ic = 0
	id = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[17])))
	o6 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[143])))
	o7 = m.Env.PyDict_SetItem(m, o5, o6, af)
	a = m.M
	if ic <= o7 {
		goto bT
	}
	ai = 65
	aj = af
	ak = ic
l:
	jv = 0
	bR = ai
	bS = aj
	bT = jv
	bU = jv
	bV = ak
	goto F
bT:
	ie = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ie {
		goto aT
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ig
	if ig != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aT:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		d = 85
		c = b
		e = 1
		goto a
	}
	ih = 0
	ci = 85
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[146])))
	pa = m.G18
	pb = m.Env.PyDict_SetItem(m, h, o9, pa)
	a = m.M
	if pb < ih {
		ai = ci
		aj = h
		ak = ih
		goto l
	}
	ii = 0
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[140])))
	pe = m.G5
	pf = m.Env.PyDict_SetItem(m, h, pd, pe)
	a = m.M
	if pf < ii {
		ai = ci
		aj = h
		ak = ii
		goto l
	}
	c0 = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[147])))
	pi = m.G17
	pj = m.Env.PyDict_SetItem(m, h, ph, pi)
	a = m.M
	if pj < c0 {
		ai = ci
		aj = h
		ak = c0
		goto l
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		ai = ci
		aj = h
		ak = c0
		goto l
	}
	ij = 0
	aP = 85
	ik = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[136])))
	pl = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[148])))
	pm = m.Env.PyDict_SetItem(m, k, pk, pl)
	a = m.M
	if pm < ij {
		l = aP
		n = k
		o = h
		p = ij
		goto c
	}
	il = 0
	im = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[138])))
	po = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[139])))
	pp = m.Env.PyDict_SetItem(m, k, pn, po)
	a = m.M
	if pp < il {
		l = aP
		n = k
		o = h
		p = il
		goto c
	}
	in = 0
	io = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[146])))
	pr = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[132])))
	ps = m.Env.PyDict_SetItem(m, k, pq, pr)
	a = m.M
	if ps < in {
		l = aP
		n = k
		o = h
		p = in
		goto c
	}
	ip = 0
	iq = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[140])))
	pu = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[141])))
	pv = m.Env.PyDict_SetItem(m, k, pt, pu)
	a = m.M
	if pv < ip {
		l = aP
		n = k
		o = h
		p = ip
		goto c
	}
	ir = 0
	is = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[147])))
	px = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[132])))
	py = m.Env.PyDict_SetItem(m, k, pw, px)
	a = m.M
	if py < ir {
		l = aP
		n = k
		o = h
		p = ir
		goto c
	}
	it = 0
	iu = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[131])))
	pA = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[132])))
	pB = m.Env.PyDict_SetItem(m, k, pz, pA)
	a = m.M
	if pB < it {
		l = aP
		n = k
		o = h
		p = it
		goto c
	}
	iv = 0
	bK = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[149])))
	pD = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[114])))
	pE = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[17])))
	pF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[150])))
	ag = Fn4885(m, bK+838304, iv, pC, pD, pE, pF)
	a = m.M
	if ag == 0 {
		iw = 0
		U = aP
		J = k
		V = h
		W = iw
		X = iw
		Y = iv
		goto k
	}
	pG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+68)) = h
	ix = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ix {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ix + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = k
	iy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iy {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iy + 1
bV:
	iz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iz {
		goto aU
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iA
	if iA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aU:
	iB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iB {
		goto aV
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iC
	if iC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aV:
	iD = 0
	iE = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[17])))
	pI = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[149])))
	pJ = m.Env.PyDict_SetItem(m, pH, pI, ag)
	a = m.M
	if !(iD <= pJ) {
		Z = 85
		aa = iD
		ab = ag
		goto n
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iF {
		goto aW
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iG
	if iG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		d = 193
		c = b
		e = 1
		goto a
	}
	c1 = 193
	iH = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[136])))
	pL = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[148])))
	pM = m.Env.PyDict_SetItem(m, G, pK, pL)
	a = m.M
	if !(0 <= pM) {
		Z = c1
		aa = 0
		ab = G
		goto n
	}
	iI = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[131])))
	pO = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[151])))
	pP = m.Env.PyDict_SetItem(m, G, pN, pO)
	a = m.M
	if !(0 <= pP) {
		Z = c1
		aa = 0
		ab = G
		goto n
	}
	bL = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[152])))
	pR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[114])))
	pS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[17])))
	pT = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[153])))
	ap = Fn4885(m, bL+838320, 0, pQ, pR, pS, pT)
	a = m.M
	if ap == 0 {
		Z = c1
		aa = 0
		ab = G
		goto n
	}
	pU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = G
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bM + 1
	if bM == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bM
	if bM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	iJ = 0
	iK = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[17])))
	pW = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[152])))
	pX = m.Env.PyDict_SetItem(m, pV, pW, ap)
	a = m.M
	if !(iJ <= pX) {
		Q = 193
		R = ap
		S = iJ
		T = 0
		goto j
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iL {
		goto aX
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iM
	if iM != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aX:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		d = 208
		c = b
		e = 1
		goto a
	}
	iN = 0
	c2 = 208
	iO = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[154])))
	pZ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[71])))
	p0 = m.Env.PyDict_SetItem(m, H, pY, pZ)
	a = m.M
	if p0 < iN {
		D = c2
		E = H
		F = iN
		goto e
	}
	iP = 0
	iQ = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[131])))
	p2 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[155])))
	p3 = m.Env.PyDict_SetItem(m, H, p1, p2)
	a = m.M
	if p3 < iP {
		D = c2
		E = H
		F = iP
		goto e
	}
	iR = 0
	bN = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[156])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[114])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[17])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[157])))
	aq = Fn4885(m, bN+838336, iR, p4, p5, p6, p7)
	a = m.M
	if aq != 0 {
		goto bW
	}
	c5 = c2
	c6 = H
	c7 = 0
	c8 = iR
aY:
	ju = 0
	U = c5
	J = c6
	V = ju
	W = c7
	X = ju
	Y = c8
	goto k
aZ:
	d = 234
	c = b
	e = 1
	goto a
bW:
	p8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = H
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bO + 1
	if bO == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	c3 = 0
	iS = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[17])))
	qa = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[156])))
	qb = m.Env.PyDict_SetItem(m, p9, qa, aq)
	a = m.M
	if !(c3 <= qb) {
		Z = 208
		aa = c3
		ab = aq
		goto n
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iT {
		goto a0
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iU
	if iU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a0:
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[45])))
	ar = Fn4881(m, qd)
	a = m.M
	if ar == 0 {
		d = 231
		c = b
		e = 1
		goto a
	}
	qe = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[158])))
	qf = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if iW == 0 {
		goto bX
	}
	qg = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, ar, iV)
	a = m.M
	as = qg
bY:
	if as != 0 {
		goto bZ
	}
	Z = 231
	aa = c3
	ab = ar
	goto n
bX:
	qh = m.Env.PyObject_GetAttr(m, ar, iV)
	a = m.M
	as = qh
	goto bY
bZ:
	iX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iX {
		goto a1
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iY
	if iY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a1:
	c4 = 0
	iZ = 231
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[53])))
	bs = Fn4881(m, qj)
	a = m.M
	if bs == c4 {
		D = iZ
		E = as
		F = c4
		goto e
	}
	bt = Fn4888(m, as, bs)
	a = m.M
	if bt == 0 {
		Q = iZ
		R = as
		S = c4
		T = bs
		goto j
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < i0 {
		goto a2
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = i1
	if i1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a2:
	i2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < i2 {
		goto a3
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = i3
	if i3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	qk = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qk
	bu = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bu == 0 {
		ai = 231
		aj = bt
		ak = 0
		goto l
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < i4 {
		goto a4
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = i5
	if i5 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a4:
	ql = m.G16
	bv = Fn4888(m, ql, bu)
	a = m.M
	if bv == 0 {
		Z = 231
		aa = 0
		ab = bu
		goto n
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < i6 {
		goto a5
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = i7
	if i7 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a5:
	i8 = 0
	i9 = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[17])))
	qn = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[159])))
	qo = m.Env.PyDict_SetItem(m, qm, qn, bv)
	a = m.M
	if !(i8 <= qo) {
		ai = 231
		aj = bv
		ak = i8
		goto l
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ja {
		goto a6
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jb
	if jb != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a6:
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[84])))
	ah = Fn4881(m, qq)
	a = m.M
	if ah == 0 {
		goto aZ
	}
	cj = 234
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		i = cj
		j = ah
		goto b
	}
	jc = 0
	jd = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[136])))
	qs = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[148])))
	qt = m.Env.PyDict_SetItem(m, I, qr, qs)
	a = m.M
	if qt < jc {
		c5 = cj
		c6 = ah
		c7 = jc
		c8 = I
		goto aY
	}
	je = 0
	jf = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[131])))
	qv = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[160])))
	qw = m.Env.PyDict_SetItem(m, I, qu, qv)
	a = m.M
	if qw < je {
		c5 = cj
		c6 = ah
		c7 = je
		c8 = I
		goto aY
	}
	jg = 0
	bP = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[161])))
	qy = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[114])))
	qz = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[17])))
	qA = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[162])))
	aQ = Fn4885(m, bP+838352, jg, qx, qy, qz, qA)
	a = m.M
	if aQ == 0 {
		jh = 0
		U = cj
		J = ah
		V = jh
		W = jh
		X = jg
		Y = I
		goto k
	}
	qB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = I
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ + 1
	if bQ == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	bw = Fn4889(m, ah, b+52, -2147483647)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ji {
		goto a7
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jj
	if jj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a7:
	jk = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jk {
		goto a8
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jl
	if jl != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a8:
	if bw == 0 {
		goto aZ
	}
	jm = 0
	jn = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[17])))
	qD = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[161])))
	qE = m.Env.PyDict_SetItem(m, qC, qD, bw)
	a = m.M
	if !(jm <= qE) {
		ai = 234
		aj = bw
		ak = jm
		goto l
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jo {
		goto a9
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jp
	if jp != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a9:
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		goto g
	}
	jq = 0
	jr = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[17])))
	qG = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[163])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, bx)
	a = m.M
	if !(jq <= qH) {
		ai = 1
		aj = bx
		ak = jq
		goto l
	}
	js = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < js {
		al = b
		goto i
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jt
	if jt != 0 {
		al = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	al = b
	goto i
bm:
	qP = m.Env.PyErr_Occurred(m)
	a = m.M
	if qP != 0 {
		al = c
		goto i
	}
	qQ = m.G1
	qR = m.G3
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	m.Env.PyErr_SetString(m, qS, qQ+23974)
	a = m.M
	al = c
	goto i
bk:
	jV = 0
	goto bl
}
func Fn4976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, jM, b, dz, jN, dA, jO, dB, jP, jQ, U, dC, I, aH, dD, dE int32
	var jR, jS, jT, dF, dG, jU, jV, jW, dH, dI, jX, jY, jZ, dJ, dK, j0 int32
	var j1, j2, cm, a1, j3, j4, j5, j6, f, dL, cn, dM, dN, dO, j7, dP int32
	var j8, dQ, j9, ka, n, bB, a2, co, kb, dR, kc, kd, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, bC, dS, dT, kn, J, x, bD, dU, bE, dV, dW int32
	var cp, ko, kp, kq, kr, ks, kt, ku, cq, kv, kw, dX, dY, dZ, kx, ky int32
	var d0, kz, cr, d1, d2, kA, bF, d3, d4, a3, kB, aI, bG, d5, d6, d7 int32
	var kC, d8, kD, d9, kE, kF, ea, eb, ec, ed, ee, kG, ef, kH, eg, kI int32
	var kJ, eh, cs, kK, ei, kL, ej, kM, kN, V, ek, kO, el, kP, em, kQ int32
	var kR, en, eo, ep, eq, ct, er, kS, cu, kT, a4, es, et, kU, kV, kW int32
	var eu, cv, W, kX, kY, cw, bH, ev, ew, ex, ey, a5, ez, eA, kZ, k0 int32
	var X, eB, eC, bI, eD, eE, eF, eG, eH, eI, eJ, cx, eK, eL, k1, k2 int32
	var k3, k4, eM, eN, eO, k5, eP, k6, eQ, k7, k8, y, eR, k9, la, lb int32
	var lc, eS, eT, eU, eV, eW, cy, eX, ld, le, K, eY, lf, lg, bJ, cz int32
	var eZ, e0, e1, e2, e3, cA, a6, e4, a7, e5, e6, cB, e7, e8, e9, fa int32
	var fb, fc, fd, cC, z, lh, li, lj, a8, lk, ll, Y, cD, lm, fe, ln int32
	var ff, lo, lp, cE, fg, fh, lq, lr, aJ, cF, ls, lt, aK, cG, fi, fj int32
	var cH, cI, fk, fl, bK, a9, bL, lu, lv, lw, ba, fm, fn, fo, cJ, fp int32
	var fq, fr, fs, ft, cK, lx, ly, L, fu, lz, lA, cL, bM, fv, fw, fx int32
	var fy, fz, fA, bb, lB, o, lC, fB, fC, fD, fE, bN, lD, lE, bc, lF int32
	var lG, aL, cM, fF, fG, cN, cO, fH, fI, bd, bO, bP, lH, Z, fJ, lI int32
	var g, fK, fL, cP, fM, fN, ah, cQ, lJ, lK, N, cR, lL, lM, p, lN int32
	var lO, O, cS, lP, fO, lQ, fP, lR, lS, P, fQ, lT, fR, lU, fS, lV int32
	var lW, aa, lX, fT, lY, fU, lZ, l5, ai, l6, l7, cT, cU, fV, fW, fX int32
	var fY, fZ, aM, bQ, f0, l8, l9, aj, f1, aN, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ma, mb, cV, bR, ge, gf, gg, gh, gi, gj int32
	var be, mc, md, me, ak, mf, gk, gl, gm, gn, cW, mg, gp, mh, gq, mi int32
	var mj, gr, gs, gt, gu, al, gv, mk, ml, ab, mm, j, bf, gw, aO, gx int32
	var aP, gy, bg, bS, mn, mo, cX, mp, cY, gz, gA, bT, gB, h, gC, mq int32
	var mr, ms, mt, gD, gE, bU, mu, mv, mw, gF, mx, gG, my, gH, mz, mA int32
	var am, gI, mB, bh, gJ, mC, gK, mD, mE, Q, gL, gM, cZ, gN, gO, aQ int32
	var an, gP, mF, gQ, mG, mH, c0, ac, mI, gR, gS, aR, mJ, mK, mL, mM int32
	var mN, R, i, bV, gT, aS, gU, aT, gV, bi, bW, mO, mP, aU, mQ, gW int32
	var gX, bX, mR, c1, gY, mS, ad, mT, mU, c2, c3, gZ, g0, g1, g2, g3 int32
	var bj, c4, g4, bk, g5, g6, g7, g8, mV, g9, mW, c5, ha, hb, c6, hc int32
	var hd, c7, he, hf, mX, mY, mZ, m0, m1, m2, c8, bY, hg, hh, hi, hj int32
	var hk, hl, bl, m3, m4, m5, c, m6, hm, hn, ho, hp, hq, hr, hs, m7 int32
	var ht, m8, hu, m9, na, hv, hw, bZ, nb, nc, hx, c9, nd, hy, ne, hz int32
	var nf, ng, ao, nh, hA, ni, hB, nj, nk, ap, nl, hC, nm, hD, nn, no int32
	var aV, da, np, nq, aW, db, hE, hF, dc, dd, hG, hH, b0, bm, b1, nr int32
	var ns, nt, aq, hI, hJ, hK, hL, hM, hN, de, hO, hP, df, nu, hQ, nv int32
	var hR, nw, nx, hS, hT, hU, hV, b2, dg, ny, nz, ae, nA, nB, dh, di int32
	var hW, hX, hY, hZ, bn, h0, h1, nC, ar, nD, h2, h3, h4, nE, h5, nF int32
	var h6, nG, nH, h7, h8, h9, ia, ib, nI, ic, nJ, id, nK, nL, nM, nN int32
	var ie, ig, nO, ih, nP, nQ, bo, bp, ii, bq, br, bs, b3, b4, nR, nS int32
	var nT, aX, ij, bt, ik, nU, nV, nW, b5, il, b6, nX, nY, q, nZ, im int32
	var n0, in, n1, n2, aY, io, ip, n3, n4, iq, n5, ir, n6, n7, k, dj int32
	var n8, is, it, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, b7, ok int32
	var b8, dk, iu, A, ol, iv, om, iw, ix, b9, iy, iz, iA, iB, iC, af int32
	var on, oo, dl, dm, iD, iE, iF, iG, bu, dn, iH, iI, op, iJ, iK, iL int32
	var iM, ca, iN, iO, oq, iP, or, do, iQ, iR, dp, iS, iT, dq, iU, iV int32
	var iW, iX, iY, iZ, os, ot, ou, ov, dr, ds, dt, i0, cb, cc, cd, ce int32
	var cf, as, ow, i1, i2, ox, oy, oz, oA, oB, oC, aZ, du, oD, oE, oF int32
	var i3, dv, dw, dx, cg, bv, bw, bx, by, bz, bA, i4, i5, i6, i7, i8 int32
	var i9, ja, jb, jc, ag, d, e, S, at, au, B, C, r, s, T, t int32
	var D, u, E, F, v, w, G, H, ch, jd, je, ci, jf, jg, cj, jh int32
	var ji, ck, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, dy, av, aw, ax, ay, az, aA, aB, jy, jz, a0, cl, aC, aD, aE int32
	var aF, aG, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	l = 0
	jM = m.G0
	b = jM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dz {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dz + 1
bh:
	jN = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[164])))
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if dB == 0 {
		goto bi
	}
	jP = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, l0, dA)
	a = m.M
	U = jP
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	dC = 0
	if U != 0 {
		goto bk
	}
	at = dC
	au = 114
d:
	B = 0
	C = l0
	r = B
	s = at
	T = au
	t = B
	D = B
	u = B
	E = B
	F = B
	v = B
	w = B
	G = B
	H = B
b:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ch == 0 {
		goto l
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jd {
		goto l
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = je
	if je != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
l:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ci == 0 {
		goto m
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jf {
		goto m
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jg
	if jg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
m:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cj == 0 {
		goto n
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jh {
		goto n
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ji
	if ji != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
n:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ck == 0 {
		goto o
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jj {
		goto o
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jk
	if jk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	jl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jl {
		goto p
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jm
	if jm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	jn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jn {
		goto q
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jo
	if jo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	jp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jp {
		goto r
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jq
	if jq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	jr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jr {
		goto s
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = js
	if js != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	jt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jt {
		goto t
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ju
	if ju != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	jv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jv {
		goto u
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jw
	if jw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	jx = m.G1
	Fn4890(m, jx+16388, T, jx+2233)
	a = m.M
	dy = 0
	if U == dy {
		a0 = C
		cl = dy
		aC = D
		aD = E
		aE = F
		aF = G
		aG = H
		goto v
	}
	av = C
	aw = dy
	ax = D
	ay = E
	az = F
	aA = G
	aB = H
g:
	jy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jy {
		a0 = av
		cl = aw
		aC = ax
		aD = ay
		aE = az
		aF = aA
		aG = aB
		goto v
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jz
	if jz != 0 {
		a0 = av
		cl = aw
		aC = ax
		aD = ay
		aE = az
		aF = aA
		aG = aB
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	a0 = av
	cl = aw
	aC = ax
	aD = ay
	aE = az
	aF = aA
	aG = aB
v:
	if aC == 0 {
		goto w
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jA {
		goto w
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jB
	if jB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
w:
	if aE == 0 {
		goto x
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jC {
		goto x
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jD
	if jD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
x:
	if aD == 0 {
		goto y
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jE {
		goto y
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jF
	if jF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	if aF == 0 {
		goto z
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jG {
		goto z
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jH
	if jH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
z:
	if aG == 0 {
		goto A
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jI {
		goto A
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jJ
	if jJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
A:
	jK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jK {
		goto O
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jL
	if jL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
O:
	m.G0 = b + 96
	return cl
bi:
	jQ = m.Env.PyObject_GetAttr(m, l0, dA)
	a = m.M
	U = jQ
	goto bj
bk:
	I = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	aH = 118
	if I == 0 {
		at = dC
		au = aH
		goto d
	}
	dD = 0
	dE = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[165])))
	jS = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[113])))
	jT = m.Env.PyDict_SetItem(m, I, jR, jS)
	a = m.M
	if jT < dD {
		at = dD
		au = aH
		goto d
	}
	dF = 0
	dG = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[166])))
	jV = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[53])))
	jW = m.Env.PyDict_SetItem(m, I, jU, jV)
	a = m.M
	if jW < dF {
		at = dF
		au = aH
		goto d
	}
	dH = 0
	dI = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[167])))
	jY = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[53])))
	jZ = m.Env.PyDict_SetItem(m, I, jX, jY)
	a = m.M
	if jZ < dH {
		at = dH
		au = aH
		goto d
	}
	dJ = 0
	dK = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[131])))
	j1 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[142])))
	j2 = m.Env.PyDict_SetItem(m, I, j0, j1)
	a = m.M
	if j2 < dJ {
		at = dJ
		au = aH
		goto d
	}
	cm = 0
	a1 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[168])))
	j4 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[114])))
	j5 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[17])))
	j6 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[169])))
	f = Fn4885(m, a1+839736, cm, j3, j4, j5, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	if f == cm {
		at = cm
		au = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = I
	dL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dL {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dL + 1
	cn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dM {
		goto B
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = dN
	if dN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
B:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dO
	j7 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[170])))
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if dQ == dO {
		goto bl
	}
	j9 = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, l0, dP)
	a = m.M
	n = j9
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	bB = 0
	a2 = 123
	if n == bB {
		d = bB
		e = a2
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kb = m.G27
	if co != kb {
		goto bn
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dR + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dS {
		goto P
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	kn = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[171])))
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bD != 0 {
		goto bq
	}
	dU = *(*int32)(unsafe.Add(a, uint32(J)))
	if dU < 1073741824 {
		dW = dU
		cp = J
		goto Q
	}
	a3 = J
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	kB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aI = a3
	bG = kB
br:
	d5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d5 {
		goto R
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = d6
	if d6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
R:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d7
	kC = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[170])))
	kD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(kD)+76))
	if d9 == d7 {
		goto bs
	}
	kE = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, f, d8, aI)
	a = m.M
	ea = kE
bt:
	eb = 0
	if ea < eb {
		d = eb
		e = a2
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ec {
		goto S
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ed
	if ed != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ee
	kG = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[164])))
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(kH)+76))
	if eg == ee {
		goto bu
	}
	kI = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, l0, ef, f)
	a = m.M
	eh = kI
bv:
	cs = 0
	if cs <= eh {
		goto bw
	}
	d = cs
	e = 125
a:
	S = 0
	C = l0
	r = S
	s = d
	T = e
	t = S
	D = f
	u = S
	E = S
	F = S
	v = S
	w = S
	G = S
	H = S
	goto b
bl:
	ka = m.Env.PyObject_GetAttr(m, l0, dP)
	a = m.M
	n = ka
	goto bm
bn:
	kc = m.G26
	if co != kc {
		goto bx
	}
	kd = m.G26
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+44))
	kf = m.T0[ke].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	bC = kf
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	if bC == 0 {
		d = bB
		e = a2
		goto a
	}
	goto bp
bx:
	kg = m.G10
	if co == kg {
		kh = m.G10
		ki = *(*int32)(unsafe.Add(a, uint32(kh)+44))
		kj = m.T0[ki].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		bC = kj
		goto T
	}
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[22])))
	km = m.Env.PyObject_Format(m, n, kl)
	a = m.M
	bC = km
	goto T
by:
	if bD <= bE^2147483647 {
		goto bz
	}
	ko = m.G1
	kp = m.G34
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	m.Env.PyErr_SetString(m, kq, ko+13899)
	a = m.M
U:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d4
	d = d4
	e = a2
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(cp))) = dW + 1
	a3 = cp
	goto C
bq:
	bE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if bE != 0 {
		goto by
	}
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= dV {
		a3 = x
		goto C
	}
	dW = dV
	cp = x
	goto Q
bz:
	if x == J {
		goto c
	}
	kr = *(*int32)(unsafe.Add(a, uint32(x)))
	if kr != 1 {
		goto c
	}
	ks = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ks != -1 {
		goto c
	}
	kt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ku = m.G27
	if kt != ku {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cq&3 != 0 {
		goto c
	}
	kv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kw = m.G27
	if kv != kw {
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dY = 2
	dZ = 7
	if uint32(int32(uint32(cq)>>(uint(dY)%32))&dZ) < uint32(int32(uint32(dX)>>(uint(dY)%32))&dZ) {
		goto c
	}
	if cq&64 == 0 {
		goto bA
	}
	if dX&64 == 0 {
		goto c
	}
bA:
	kx = m.Env.PyUnicode_Resize(m, b+92, bE+bD)
	a = m.M
	if kx != 0 {
		goto U
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d0 = 0
	kz = m.Env.PyUnicode_CopyCharacters(m, ky, bD, J, d0, bE)
	a = m.M
	if kz < d0 {
		goto U
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d1 {
		a3 = cr
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d1 + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bF = d2
	d3 = d2
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bF
	if bF == 0 {
		d = bB
		e = a2
		goto a
	}
	aI = bF
	bG = d3
	goto br
c:
	kA = m.Env.PyUnicode_Concat(m, x, J)
	a = m.M
	bF = kA
	d3 = x
	goto bB
bs:
	kF = m.Env.PyObject_SetAttr(m, f, d8, aI)
	a = m.M
	ea = kF
	goto bt
bu:
	kJ = m.Env.PyObject_SetAttr(m, l0, ef, f)
	a = m.M
	eh = kJ
	goto bv
bw:
	kK = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[172])))
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if ej == 0 {
		goto bC
	}
	kM = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, l1, ei)
	a = m.M
	V = kM
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	ek = 126
	if V == 0 {
		d = cs
		e = ek
		goto a
	}
	kO = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[116])))
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	em = *(*int32)(unsafe.Add(a, uint32(kP)+76))
	if em == 0 {
		goto bE
	}
	kQ = m.T0[em].(func(*base.Module, int32, int32, int32) int32)(m, l0, el, V)
	a = m.M
	en = kQ
bF:
	eo = 0
	if en < eo {
		d = eo
		e = ek
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ep {
		goto V
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eq
	if eq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	er = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[17])))
	cu = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[143])))
	kT = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, kS, cu, kT)
	a = m.M
	if a4 == ct {
		goto bG
	}
	es = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < es {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = es + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	W = a4
bI:
	kX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kY = m.G12
	if kX == kY {
		goto bJ
	}
	a5 = W
	ez = b | 4
	eA = -2147483647
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = kZ
	k0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if X == 0 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eB + 1
bL:
	eC = m.Env.PyObject_Vectorcall(m, a5, ez, eA, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eC
	bI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bI == 0 {
		goto E
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eD {
		goto E
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eE
	if eE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eF {
		goto W
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eG
	if eG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eH {
		goto X
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eI
	if eI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
X:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eJ
	if eC == eJ {
		goto D
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eK = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eK {
		goto Y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = eL
	if eL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	k1 = m.G18
	if l4 == k1 {
		goto Z
	}
	k2 = m.G17
	if l4 == k2 {
		goto Z
	}
	k3 = m.G5
	if l4 != k3 {
		goto bM
	}
Z:
	k4 = m.G18
	eO = base.B2i32(l4 == k4)
bN:
	if eO != 0 {
		goto aa
	}
	k5 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[174])))
	k6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if eQ == 0 {
		goto bO
	}
	k7 = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, l1, eP)
	a = m.M
	y = k7
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	eR = 130
	if y != 0 {
		goto bQ
	}
	d = 0
	e = eR
	goto a
bC:
	kN = m.Env.PyObject_GetAttr(m, l1, ei)
	a = m.M
	V = kN
	goto bD
bE:
	kR = m.Env.PyObject_SetAttr(m, l0, el, V)
	a = m.M
	en = kR
	goto bF
D:
	d = 0
	e = 128
	goto a
bG:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto ab
	}
	kU = m.G22
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, et, kV)
	a = m.M
	if kW != 0 {
		goto bR
	}
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eu
	d = eu
	e = 128
	goto a
ab:
	cv = Fn4892(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	if cv == 0 {
		goto D
	}
	W = cv
	goto bI
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bJ:
	cw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cw
	bH = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ev {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ev + 1
bS:
	ew = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ew {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ew + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	ex = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ex {
		goto ac
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ey
	if ey != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	a5 = bH
	ez = b
	eA = 2
	goto bK
bM:
	eM = 0
	eN = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if eM <= eN {
		eO = eN
		goto bN
	}
	d = eM
	e = 130
	goto a
aa:
	z = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[175])))
	lj = m.Env.PyObject_HasAttrWithError(m, l0, li)
	a = m.M
	switch lj + 1 {
	case 0:
		C = l0
		r = z
		s = z
		T = 134
		t = z
		D = f
		u = z
		E = z
		F = z
		v = z
		w = z
		G = z
		H = z
		goto b
	case 1:
		goto ad
	default:
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[47])))
	Y = Fn4881(m, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	cD = 135
	if Y == a8 {
		d = a8
		e = cD
		goto a
	}
	lm = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[176])))
	ln = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if ff == 0 {
		goto bU
	}
	lo = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, Y, fe)
	a = m.M
	cE = lo
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cE
	if cE == 0 {
		d = a8
		e = cD
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fg {
		goto ae
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fh
	if fh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[78])))
	aJ = Fn4881(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	if aJ != 0 {
		goto bW
	}
	d = a8
	e = 137
	goto a
bO:
	k8 = m.Env.PyObject_GetAttr(m, l1, eP)
	a = m.M
	y = k8
	goto bP
bQ:
	k9 = m.G18
	if y == k9 {
		goto af
	}
	la = m.G17
	if y == la {
		goto af
	}
	lb = m.G5
	if y != lb {
		goto bX
	}
af:
	lc = m.G18
	eU = base.B2i32(y == lc)
bY:
	eV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eV {
		goto ag
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eW
	if eW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	if eU == cy {
		goto aa
	}
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eX
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[97])))
	K = Fn4881(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	eY = 131
	if K == eX {
		d = cy
		e = eY
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lg = m.G12
	if lf == lg {
		goto bZ
	}
	e3 = b + 4
	cA = 0
	a6 = K
	e4 = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	a7 = Fn4889(m, a6, e3, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn4872(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ah:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	if a7 == cB {
		d = cB
		e = eY
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e7 {
		goto ai
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e8
	if e8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ai:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e9
	fa = m.G17
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < fb {
		fd = fa
		goto b1
	}
	fc = m.G17
	*(*int32)(unsafe.Add(a, uint32(fc))) = fb + 1
	fd = fc
b1:
	cC = 0
	av = l0
	aw = fd
	ax = f
	ay = cC
	az = e9
	aA = cC
	aB = cC
	goto g
bX:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if eT < eS {
		d = eS
		e = eR
		goto a
	}
	eU = eT
	goto bY
bZ:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eZ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eZ + 1
b2:
	e0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e0 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto aj
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	e3 = b
	cA = cz
	a6 = bJ
	e4 = 2
	goto b0
ad:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[94])))
	L = Fn4881(m, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	fu = 140
	if L == cK {
		d = cK
		e = fu
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lA = m.G12
	if lz == lA {
		goto b4
	}
	fz = -2147483647
	fA = b + 4
	bb = L
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	lB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = lB
	o = Fn4889(m, bb, fA, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	lC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4872(m, lC)
	a = m.M
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fC {
		goto ak
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fD
	if fD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ak:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fE
	if o == fE {
		d = fB
		e = fu
		goto a
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[90])))
	bc = Fn4881(m, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	if bc == bN {
		jc = bN
		goto b6
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	lG = m.G12
	if lF == lG {
		goto b7
	}
	bd = 0
	bO = b | 4
	bP = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	lH = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if Z == 0 {
		goto b8
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fJ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fJ + 1
b9:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = m.Env.PyObject_Vectorcall(m, lI, bO, bP, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	Fn4872(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fK {
		goto al
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fL
	if fL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fM = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fM {
		goto am
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = fN
	if fN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
am:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if g != 0 {
		goto ca
	}
b8:
	jc = 0
b6:
	ag = 0
	C = l0
	r = ag
	s = jc
	T = 141
	t = ag
	D = f
	u = ag
	E = ag
	F = o
	v = ag
	w = ag
	G = ag
	H = ag
	goto b
bU:
	lp = m.Env.PyObject_GetAttr(m, Y, fe)
	a = m.M
	cE = lp
	goto bV
bW:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ls = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	lt = m.G12
	if ls == lt {
		goto cb
	}
	bK = b + 4
	a9 = 0
	bL = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lv
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	lw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ba = Fn4889(m, lw, bK, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	Fn4872(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fm {
		goto an
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fn
	if fn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fo
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fp = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fp {
		goto ao
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fq
	if fq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ao:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fr
	if ba == fr {
		d = fo
		e = cD
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fs {
		goto ap
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ft
	if ft != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto ad
cb:
	aK = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fi + 1
cc:
	fj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fj {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fj + 1
cd:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cG
	cI = 3
	fk = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fk {
		bK = b
		a9 = aK
		bL = cI
		goto G
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = fl
	if fl != 0 {
		bK = b
		a9 = aK
		bL = cI
		goto G
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	bK = b
	a9 = aK
	bL = cI
	goto G
b4:
	cL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cL
	bM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fv {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fv + 1
ce:
	fw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fw {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fw + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fx {
		goto aq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	fz = 2
	fA = b
	bb = bM
	goto b5
b7:
	aL = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	cM = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fF {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fF + 1
cg:
	fG = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fG + 1
ch:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cM
	cO = 2
	fH = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fH {
		bd = aL
		bO = b
		bP = cO
		goto F
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = fI
	if fI != 0 {
		bd = aL
		bO = b
		bP = cO
		goto F
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	bd = aL
	bO = b
	bP = cO
	goto F
ca:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[106])))
	N = Fn4881(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	if N == cQ {
		dv = ah
		goto H
	}
	cR = 152
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[50])))
	p = Fn4881(m, lM)
	a = m.M
	if p == 0 {
		dw = ah
		dx = cR
		goto I
	}
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[103])))
	O = Fn4881(m, lO)
	a = m.M
	if O != 0 {
		goto ci
	}
	cS = 0
	bv = p
	bw = ah
	bx = 153
	by = cS
	bz = cS
	bA = cS
h:
	i4 = bv
	i5 = bw
	i6 = bx
	i7 = by
	i8 = bz
	i9 = bA
	ja = 0
cj:
	jb = 0
	C = l0
	r = i4
	s = i5
	T = i6
	t = i7
	D = f
	u = i8
	E = g
	F = o
	v = i9
	w = ja
	G = jb
	H = jb
	goto b
I:
	cg = 0
	bv = cg
	bw = dw
	bx = dx
	by = cg
	bz = cg
	bA = cg
	goto h
H:
	dw = dv
	dx = 150
	goto I
ci:
	lP = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[124])))
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if fP == 0 {
		goto ck
	}
	lR = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, l0, fO)
	a = m.M
	P = lR
cl:
	if P != 0 {
		goto cm
	}
	fQ = 0
	bv = p
	bw = ah
	bx = 157
	by = fQ
	bz = fQ
	bA = O
	goto h
ck:
	lS = m.Env.PyObject_GetAttr(m, l0, fO)
	a = m.M
	P = lS
	goto cl
cm:
	lT = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[179])))
	lU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if fS == 0 {
		goto cn
	}
	lV = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, l1, fR)
	a = m.M
	aa = lV
co:
	if aa != 0 {
		goto cp
	}
	bv = p
	bw = ah
	bx = 158
	by = 0
	bz = P
	bA = O
	goto h
cn:
	lW = m.Env.PyObject_GetAttr(m, l1, fR)
	a = m.M
	aa = lW
	goto co
cp:
	lX = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[180])))
	lY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if fU == 0 {
		goto cq
	}
	lZ = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, l1, fT)
	a = m.M
	ai = lZ
cr:
	if ai != 0 {
		goto cs
	}
	bv = p
	bw = ah
	bx = 159
	by = aa
	bz = P
	bA = O
	goto h
cq:
	l5 = m.Env.PyObject_GetAttr(m, l1, fT)
	a = m.M
	ai = l5
	goto cr
cs:
	l6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l7 = m.G12
	if l6 == l7 {
		goto ct
	}
	fZ = b | 4
	aM = p
	bQ = 0
	f0 = -2147483647
cu:
	l8 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	l9 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[181])))
	if aj != 0 {
		goto cv
	}
	i4 = aM
	i5 = ai
	i6 = cR
	i7 = aa
	i8 = P
	i9 = O
	ja = bQ
	goto cj
ct:
	cT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fV {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fV + 1
cw:
	fW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fW {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fW + 1
cx:
	fX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fX {
		goto ar
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fY
	if fY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	fZ = b
	aM = cT
	bQ = cU
	f0 = 2
	goto cu
cv:
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f1 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = f1 + 1
cy:
	aN = m.Env.PyObject_Vectorcall(m, aM, fZ, f0, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	Fn4872(m, bQ)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f2 {
		goto as
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f3
	if f3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	f4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f4 {
		goto at
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f5
	if f5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f6 {
		goto au
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f7
	if f7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	ga = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ga {
		goto aw
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gb
	if gb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aw:
	gc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gc {
		goto ax
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gd
	if gd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ax:
	if aN == 0 {
		i3 = cR
		goto cz
	}
	ma = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mb = m.G12
	if ma == mb {
		goto cA
	}
	gi = b + 4
	gj = -2147483646
	be = N
cB:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = mc
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = me
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	ak = Fn4889(m, be, gi, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	mf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4872(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gk {
		goto ay
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gl
	if gl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gm {
		goto az
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gn
	if gn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
az:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	if ak == cW {
		dv = cW
		goto H
	}
	mg = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[182])))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mh)+76))
	if gq == 0 {
		goto cC
	}
	mi = m.T0[gq].(func(*base.Module, int32, int32, int32) int32)(m, l0, gp, ak)
	a = m.M
	gr = mi
cD:
	gs = 0
	if gr < gs {
		dv = gs
		goto H
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gt {
		goto aA
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gu
	if gu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aA:
	al = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4977(m, al, b+76, b+72, b+68)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gv {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gv + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[183])))
	ab = m.Env.PyObject_VectorcallMethod(m, ml, b, int32(-2147483646), int32(0))
	a = m.M
	Fn4872(m, g)
	a = m.M
	if ab != 0 {
		goto cF
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4872(m, mm)
	a = m.M
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	Fn4872(m, j)
	a = m.M
	Fn4872(m, j)
	a = m.M
	Fn4872(m, j)
	a = m.M
	Fn4872(m, j)
	a = m.M
	Fn4872(m, j)
	a = m.M
	Fn4872(m, j)
	a = m.M
	Fn4872(m, j)
	a = m.M
	Fn4872(m, j)
	a = m.M
	Fn4872(m, j)
	a = m.M
	Fn4872(m, j)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(al)+88))
	*(*int32)(unsafe.Add(a, uint32(al)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	if bf != 0 {
		goto cG
	}
	gw = 0
	bg = gw
	bS = gw
J:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[68])))
	cX = Fn4881(m, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
	if cX != 0 {
		goto cH
	}
	du = 166
aB:
	oD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4979(m, al, oD, oE, oF)
	a = m.M
	i3 = du
cz:
	dw = 0
	dx = i3
	goto I
cA:
	cV = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
	bR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ge {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ge + 1
cI:
	gf = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gf {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gf + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR
	gg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gg {
		goto aC
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gh
	if gh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aC:
	gi = b
	gj = 3
	be = bR
	goto cB
cC:
	mj = m.Env.PyObject_SetAttr(m, l0, gp, ak)
	a = m.M
	gr = mj
	goto cD
i:
	cf = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	ow = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4872(m, ow)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	Fn4872(m, ce)
	a = m.M
	Fn4872(m, cd)
	a = m.M
	Fn4872(m, cb)
	a = m.M
	Fn4981(m, cf, b+52, b+48, b+44)
	a = m.M
	Fn4978(m, cf, b+64, b+60, b+56)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i1 {
		goto aD
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i2
	if i2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	ox = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4979(m, cf, ox, oy, oz)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4915(m, cf, oA, oB, oC)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	du = cc
	goto aB
K:
	i0 = 0
	cb = ds
	cc = dt
	cd = i0
	ce = i0
	goto i
aE:
	if ik == 0 {
		goto cK
	}
	nU = m.Env.PyThreadState_Get(m)
	a = m.M
	nV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4915(m, nU, nV, h, nW)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	ds = b5
	dt = 168
	goto K
cF:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	mu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4872(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bU
	mv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4872(m, mv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	mw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4872(m, mw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	gF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gF {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gF + 1
cL:
	mx = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[36])))
	my = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if gH == 0 {
		goto cM
	}
	mz = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, l0, gG)
	a = m.M
	am = mz
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	gI = 0
	if am == gI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	mB = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	if bh == 0 {
		goto aF
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gJ {
		gK = bh
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gJ + 1
	mC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gK = mC
cO:
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[185])))
	Q = m.Env.PyObject_VectorcallMethod(m, mE, b, int32(-2147483647), gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn4872(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gL {
		goto aG
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gM
	if gM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gN = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gN {
		goto aH
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gO
	if gO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if Q != 0 {
		goto cP
	}
aF:
	aQ = 0
	C = l0
	r = aQ
	s = gI
	T = 172
	t = aQ
	D = f
	u = aQ
	E = g
	F = o
	v = aQ
	w = aQ
	G = ab
	H = aQ
	goto b
cG:
	aO = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	gx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gx {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gx + 1
cQ:
	aP = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	if aP == 0 {
		bg = aO
		bS = 0
		goto J
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gy {
		bg = aO
		bS = aP
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gy + 1
	bg = aO
	bS = aP
	goto J
cH:
	mp = Fn4914(m, bg, cX)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gz = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gz {
		goto aI
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = gA
	if gA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aI:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	Fn4915(m, al, bg, bf, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	if mp == 0 {
		du = 165
		goto aB
	}
	gB = m.G1
	Fn4890(m, gB+16388, 165, gB+2233)
	a = m.M
	Fn4978(m, al, b+84, b+80, b+88)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gC {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gC + 1
cR:
	mq = m.G18
	if l2 == mq {
		goto aJ
	}
	mr = m.G17
	if l2 == mr {
		goto aJ
	}
	ms = m.G5
	if l2 != ms {
		goto cS
	}
aJ:
	mt = m.G18
	ik = base.B2i32(l2 == mt)
	goto aE
cS:
	gD = 0
	gE = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if gD <= gE {
		ik = gE
		goto aE
	}
	ds = gD
	dt = 167
	goto K
cM:
	mA = m.Env.PyObject_GetAttr(m, l0, gG)
	a = m.M
	am = mA
	goto cN
cP:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4977(m, an, b+68, b+72, b+76)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	gP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gP {
		gQ = g
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gP + 1
	mF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gQ = mF
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b))) = gQ
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[186])))
	c0 = 0
	ac = m.Env.PyObject_VectorcallMethod(m, mH, b, int32(-2147483646), c0)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4872(m, mI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	if ac == c0 {
		goto cU
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gR {
		goto aK
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gS
	if gS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aK:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4872(m, mJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	mK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4872(m, mK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	mL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4872(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[57])))
	R = Fn4881(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	if R != 0 {
		goto cV
	}
	ij = aR
cW:
	bt = 0
	C = l0
	r = bt
	s = ij
	T = 182
	t = bt
	D = f
	u = bt
	E = g
	F = o
	v = bt
	w = bt
	G = ac
	H = Q
	goto b
j:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4979(m, an, nR, nS, nT)
	a = m.M
	aX = 0
	C = l0
	r = aX
	s = aX
	T = b4
	t = aX
	D = f
	u = aX
	E = g
	F = o
	v = aX
	w = aX
	G = ab
	H = Q
	goto b
cV:
	m1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m2 = m.G12
	if m1 == m2 {
		goto cX
	}
	hk = -2147483646
	hl = b + 4
	bl = R
cY:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m5
	c = Fn4889(m, bl, hl, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4872(m, m6)
	a = m.M
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hn {
		goto aL
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ho
	if ho != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aL:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hp
	if c == hp {
		ij = hm
		goto cW
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hq {
		goto aM
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hr
	if hr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aM:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hs
	m7 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[120])))
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(m8)+76))
	if hu == hs {
		goto cZ
	}
	m9 = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, c, ht, ac)
	a = m.M
	hv = m9
c0:
	hw = 0
	if hw <= hv {
		goto c1
	}
	bq = hw
	br = 184
	bs = 0
k:
	b3 = 0
	C = c
	r = b3
	s = bq
	T = br
	t = bs
	D = f
	u = b3
	E = g
	F = o
	v = b3
	w = b3
	G = ac
	H = Q
	goto b
cU:
	i = 0
	Fn4872(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	Fn4872(m, i)
	a = m.M
	Fn4872(m, i)
	a = m.M
	Fn4872(m, i)
	a = m.M
	Fn4872(m, i)
	a = m.M
	Fn4872(m, i)
	a = m.M
	Fn4872(m, i)
	a = m.M
	Fn4872(m, i)
	a = m.M
	Fn4872(m, i)
	a = m.M
	Fn4872(m, i)
	a = m.M
	Fn4872(m, i)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(an)+88))
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	if bV != 0 {
		goto c2
	}
	gT = 0
	bi = gT
	bW = gT
L:
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[91])))
	aU = Fn4881(m, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	if aU != 0 {
		goto c3
	}
	b4 = 176
	goto j
c2:
	aS = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	gU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gU {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gU + 1
c4:
	aT = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	if aT == 0 {
		bi = aS
		bW = 0
		goto L
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gV {
		bi = aS
		bW = aT
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gV + 1
	bi = aS
	bW = aT
	goto L
c3:
	mQ = Fn4914(m, bi, aU)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gW {
		goto aN
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gX
	if gX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aN:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	mR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4915(m, an, bi, mR, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	if mQ == 0 {
		b4 = 175
		goto j
	}
	c1 = m.G1
	Fn4890(m, c1+16388, 175, c1+2233)
	a = m.M
	Fn4978(m, an, b+84, b+92, b+88)
	a = m.M
	gY = 177
	mS = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[97])))
	ad = Fn4881(m, mS)
	a = m.M
	if ad == 0 {
		b4 = gY
		goto j
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mU = m.G12
	if mT == mU {
		goto c5
	}
	g3 = b + 4
	bj = ad
	c4 = 0
	g4 = -2147483647
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = c4
	bk = Fn4889(m, bj, g3, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	Fn4872(m, c4)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g5 {
		goto aO
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g6
	if g6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aO:
	if bk == 0 {
		b4 = gY
		goto j
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g7 {
		goto aP
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g8
	if g8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	mV = m.G17
	g9 = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < g9 {
		goto c7
	}
	mW = m.G17
	*(*int32)(unsafe.Add(a, uint32(mW))) = g9 + 1
c7:
	Fn4872(m, 0)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ha = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ha {
		goto aQ
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = hb
	if hb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hc = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hc {
		goto aR
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = hd
	if hd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	he = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < he {
		goto aS
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = hf
	if hf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	mX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4979(m, an, mX, mY, mZ)
	a = m.M
	m0 = m.G17
	av = l0
	aw = m0
	ax = f
	ay = g
	az = o
	aA = ab
	aB = Q
	goto g
c5:
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gZ {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = gZ + 1
c8:
	g0 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < g0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = g0 + 1
c9:
	g1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g1 {
		goto aT
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g2
	if g2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	g3 = b
	bj = c2
	c4 = c3
	g4 = 2
	goto c6
cX:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	bY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hg {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hg + 1
da:
	hh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hh {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = hh + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	hi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hi {
		goto aU
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hj
	if hj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aU:
	hk = 3
	hl = b
	bl = bY
	goto cY
cZ:
	na = m.Env.PyObject_SetAttr(m, c, ht, ac)
	a = m.M
	hv = na
	goto c0
c1:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[75])))
	hx = Fn4881(m, nc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hx
	c9 = 185
	if hx == bZ {
		ii = c9
		goto aV
	}
	nd = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[188])))
	ne = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if hz == 0 {
		goto dc
	}
	nf = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, c, hy)
	a = m.M
	ao = nf
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	if ao == 0 {
		goto aW
	}
	nh = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[170])))
	ni = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(ni)+72))
	if hB == 0 {
		goto de
	}
	nj = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, c, hA)
	a = m.M
	ap = nj
df:
	if ap == 0 {
		goto aW
	}
	nl = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[189])))
	nm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hD == 0 {
		goto dg
	}
	nn = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l1, hC)
	a = m.M
	aV = nn
dh:
	if aV != 0 {
		goto di
	}
	bq = ap
	br = 186
	bs = bZ
	goto k
aV:
	bq = 0
	br = ii
	bs = bZ
	goto k
dc:
	ng = m.Env.PyObject_GetAttr(m, c, hy)
	a = m.M
	ao = ng
	goto dd
aW:
	ii = 186
	goto aV
de:
	nk = m.Env.PyObject_GetAttr(m, c, hA)
	a = m.M
	ap = nk
	goto df
dg:
	no = m.Env.PyObject_GetAttr(m, l1, hC)
	a = m.M
	aV = no
	goto dh
di:
	da = *(*int32)(unsafe.Add(a, uint32(b)+92))
	np = *(*int32)(unsafe.Add(a, uint32(da)+4))
	nq = m.G12
	if np == nq {
		goto dj
	}
	b0 = b | 4
	bm = 0
	b1 = -2147483641
M:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ns
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	nt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aq = Fn4889(m, nt, b0, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	Fn4872(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hI {
		goto aX
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hJ
	if hJ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hK {
		goto aY
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hL
	if hL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aY:
	hM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hM {
		goto aZ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hN
	if hN != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aZ:
	de = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hO = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hO {
		goto a0
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = hP
	if hP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
a0:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = df
	if aq == df {
		bo = df
		bp = c9
		goto e
	}
	nu = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[128])))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(nv)+76))
	if hR == 0 {
		goto dk
	}
	nw = m.T0[hR].(func(*base.Module, int32, int32, int32) int32)(m, c, hQ, aq)
	a = m.M
	hS = nw
dl:
	hT = 0
	if hS < hT {
		bo = hT
		bp = c9
		goto e
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hU {
		goto a1
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hV
	if hV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a1:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	dg = 188
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[60])))
	ae = Fn4881(m, nz)
	a = m.M
	if ae == b2 {
		bo = b2
		bp = dg
		goto e
	}
	nA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	nB = m.G12
	if nA == nB {
		goto dm
	}
	bn = ae
	h0 = b + 4
	h1 = -2147483646
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	nC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = nC
	ar = Fn4889(m, bn, h0, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	nD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4872(m, nD)
	a = m.M
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h3 {
		goto a2
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = h4
	if h4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a2:
	if ar == 0 {
		bo = h2
		bp = dg
		goto e
	}
	nE = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[126])))
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(nF)+76))
	if h6 == 0 {
		goto do
	}
	nG = m.T0[h6].(func(*base.Module, int32, int32, int32) int32)(m, c, h5, ar)
	a = m.M
	h7 = nG
dp:
	h8 = 0
	if h7 < h8 {
		bo = h8
		bp = dg
		goto e
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h9 {
		goto a3
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ia
	if ia != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ib
	nI = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[118])))
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	id = *(*int32)(unsafe.Add(a, uint32(nJ)+76))
	if id == ib {
		goto dq
	}
	nK = m.G18
	nL = m.T0[id].(func(*base.Module, int32, int32, int32) int32)(m, c, ic, nK)
	a = m.M
	ie = nL
dr:
	ig = 0
	if ig <= ie {
		goto ds
	}
	bq = ig
	br = 189
	bs = 0
	goto k
dj:
	aW = *(*int32)(unsafe.Add(a, uint32(da)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	db = *(*int32)(unsafe.Add(a, uint32(da)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hE {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hE + 1
dt:
	hF = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hF {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hF + 1
du:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = db
	dd = 8
	hG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hG {
		b0 = b
		bm = aW
		b1 = dd
		goto M
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = hH
	if hH != 0 {
		b0 = b
		bm = aW
		b1 = dd
		goto M
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	b0 = b
	bm = aW
	b1 = dd
	goto M
e:
	bq = bo
	br = bp
	bs = 0
	goto k
dk:
	nx = m.Env.PyObject_SetAttr(m, c, hQ, aq)
	a = m.M
	hS = nx
	goto dl
dm:
	dh = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hW {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = hW + 1
dv:
	hX = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hX {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hX + 1
dw:
	hY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hY {
		goto a4
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hZ
	if hZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a4:
	bn = di
	h0 = b
	h1 = 3
	goto dn
do:
	nH = m.Env.PyObject_SetAttr(m, c, h5, ar)
	a = m.M
	h7 = nH
	goto dp
dq:
	nM = m.G18
	nN = m.Env.PyObject_SetAttr(m, c, ic, nM)
	a = m.M
	ie = nN
	goto dr
ds:
	nO = m.G18
	ih = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < ih {
		goto dx
	}
	nP = m.G18
	*(*int32)(unsafe.Add(a, uint32(nP))) = ih + 1
dx:
	Fn4872(m, 0)
	a = m.M
	nQ = m.G18
	av = c
	aw = nQ
	ax = f
	ay = g
	az = o
	aA = ac
	aB = Q
	goto g
cK:
	il = 0
	b6 = 169
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[97])))
	q = Fn4881(m, nY)
	a = m.M
	if q != 0 {
		goto dy
	}
	dr = 0
a5:
	cb = dr
	cc = b6
	cd = 0
	ce = il
	goto i
dy:
	nZ = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[191])))
	n0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	in = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if in == 0 {
		goto dz
	}
	n1 = m.T0[in].(func(*base.Module, int32, int32) int32)(m, h, im)
	a = m.M
	aY = n1
dA:
	if aY == 0 {
		dr = q
		goto a5
	}
	io = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < io {
		goto a6
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ip
	if ip != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a6:
	n3 = m.G5
	if aY == n3 {
		goto dB
	}
	n4 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[191])))
	n5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if ir == 0 {
		goto dC
	}
	n6 = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, h, iq)
	a = m.M
	k = n6
dD:
	if k == 0 {
		dr = q
		goto a5
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n8 = m.G27
	if dj != n8 {
		goto dE
	}
	is = *(*int32)(unsafe.Add(a, uint32(k)))
	if is <= 1073741823 {
		goto dF
	}
	A = k
N:
	ol = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iv
	*(*int32)(unsafe.Add(a, uint32(b))) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	om = *(*int32)(unsafe.Add(a, uint32(A)+8))
	iw = 2
	ix = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b9 = Fn4980(m, b, om+iw, ix<<25>>31+int32(uint32(ix)>>(uint(iw)%32))&7)
	a = m.M
	if b9 != 0 {
		goto dG
	}
	cb = q
	cc = b6
	cd = 0
	ce = A
	goto i
dz:
	n2 = m.Env.PyObject_GetAttr(m, h, im)
	a = m.M
	aY = n2
	goto dA
f:
	on = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oo = m.G12
	if on == oo {
		goto dH
	}
	bu = q
	dn = 0
	iH = b + 36
	iI = -2147483646
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	op = Fn4889(m, bu, iH, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = op
	Fn4872(m, dn)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iJ {
		goto a7
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iK
	if iK != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a7:
	iL = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iL {
		goto a8
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iM
	if iM != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a8:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ca != 0 {
		goto dJ
	}
	ds = 0
	dt = b6
	goto K
dB:
	iA = m.G5
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < iB {
		af = iA
		goto f
	}
	iC = m.G5
	*(*int32)(unsafe.Add(a, uint32(iC))) = iB + 1
	af = iC
	goto f
dC:
	n7 = m.Env.PyObject_GetAttr(m, h, iq)
	a = m.M
	k = n7
	goto dD
a9:
	if 1073741823 < dk {
		A = b8
		goto N
	}
	iu = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iu
	if iu != 0 {
		A = b8
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	A = b8
	goto N
dE:
	n9 = m.G26
	if dj != n9 {
		goto dK
	}
	oa = m.G26
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+44))
	oc = m.T0[ob].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b7 = oc
ba:
	if b7 == 0 {
		cb = q
		cc = b6
		cd = k
		ce = il
		goto i
	}
	ok = *(*int32)(unsafe.Add(a, uint32(k)))
	b8 = b7
	dk = ok
	goto a9
dF:
	it = is + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = it
	b8 = k
	dk = it
	goto a9
dK:
	od = m.G10
	if dj == od {
		oe = m.G10
		of = *(*int32)(unsafe.Add(a, uint32(oe)+44))
		og = m.T0[of].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		b7 = og
		goto ba
	}
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[22])))
	oj = m.Env.PyObject_Format(m, k, oi)
	a = m.M
	b7 = oj
	goto ba
dG:
	iy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iy {
		af = b9
		goto f
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iz
	if iz != 0 {
		af = b9
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	af = b9
	goto f
dH:
	dl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < iD {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = iD + 1
dL:
	iE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < iE {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = iE + 1
dM:
	iF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iF {
		goto bb
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iG
	if iG != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bb:
	bu = dl
	dn = dm
	iH = b + 32
	iI = 3
	goto dI
dJ:
	iN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iN {
		goto bc
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iO
	if iO != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	oq = m.G17
	iP = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < iP {
		goto dN
	}
	or = m.G17
	*(*int32)(unsafe.Add(a, uint32(or))) = iP + 1
dN:
	do = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iQ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < iQ {
		goto bd
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = iR
	if iR != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iS = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < iS {
		goto be
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = iT
	if iT != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iU = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iU {
		goto bf
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = iV
	if iV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bf:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iX {
		goto bg
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iY
	if iY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bg:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iZ
	os = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ou = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4979(m, al, os, ot, ou)
	a = m.M
	ov = m.G17
	av = l0
	aw = ov
	ax = f
	ay = g
	az = o
	aA = iW
	aB = iZ
	goto g
}
func Fn6075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ht, b, aM, hu, cw, bs, bt, cx, bu, cy, bv, cz, bw, cA, bx, cB int32
	var by, cC, hv, hw, cD, aN, cE, ae, cF, hx, cG, hy, cH, af, hz, bz int32
	var hA, bA, hB, bB, hC, bC, aO, cI, cJ, aP, cK, bD, bE, bF, cL, bG int32
	var cM, bH, cN, bI, cO, aQ, cP, bJ, hD, cQ, hE, cR, au, hF, cS, cT int32
	var hG, hH, hI, z, L, cU, cV, bK, j, bL, cW, hJ, bM, hK, av, cX int32
	var cY, hL, hM, hN, aR, bN, bO, A, hO, hP, aS, aT, cZ, c0, c1, c2 int32
	var c3, ag, aw, c4, c5, d, c6, c7, bP, c8, c9, da, db, hQ, bQ, hR int32
	var ax, dc, dd, hS, hT, hU, de, w, hV, df, hW, dg, hX, hY, N, bR int32
	var dh, di, dj, dk, dl, hZ, B, dm, h0, h1, bS, dn, do, dp, dq, dr int32
	var ds, dt, du, h2, O, dv, h3, h4, bT, dw, dx, dy, dz, dA, c, dB int32
	var h5, h6, h7, dC, h8, dD, h9, ia, P, dE, dF, dG, dH, ib, ic, id int32
	var ie, ig, dI, dJ, ih, bU, ii, ay, dK, dL, ij, ik, il, dM, bV, C int32
	var im, dN, in, dO, io, ip, ah, iq, ir, aU, bW, dP, dQ, dR, dS, az int32
	var ai, dT, dU, aA, dV, dW, dX, dY, dZ, d0, d1, bX, d2, d3, d4, is int32
	var d5, it, d6, iu, iv, o, n, d7, iw, ix, aj, d8, bY, d9, ea, eb int32
	var aV, iy, ec, ed, Q, iz, ee, ef, iA, iB, eg, i, eh, iC, ei, ej int32
	var R, bZ, ek, el, b0, iD, D, b1, iE, aW, b2, em, en, eo, ep, eq int32
	var aB, er, es, et, aX, aY, eu, ev, ew, ex, ey, ez, b3, eA, eB, eC int32
	var aZ, iF, b4, S, iG, eD, b5, eE, b6, eF, iH, T, r, s, eG, iI int32
	var eH, iJ, eI, iK, iL, x, U, eJ, iM, iN, iO, E, eK, iP, iQ, ak int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var iR, e1, iS, e2, iT, a0, e3, e4, V, a1, e5, e6, F, aC, a2, e7 int32
	var e8, e9, fa, fb, b7, b8, b9, al, iU, fc, iV, iW, iX, fd, iY, iZ int32
	var i0, i1, p, fe, ff, fg, fh, i2, i3, i4, i5, i6, ca, fi, fj, i7 int32
	var cb, fk, a3, fl, fm, fn, fo, aD, fp, fq, i8, i9, fr, ja, jb, jc int32
	var jd, am, fs, ft, fu, fv, je, jf, cc, fw, fx, fy, k, fz, cd, jg int32
	var jh, t, fA, fB, fC, fD, ji, jj, jk, jl, fE, fF, fG, fH, fI, ce int32
	var fJ, jm, jn, y, cf, fK, jo, jp, jq, jr, js, an, aE, fL, fM, cg int32
	var ch, fN, fO, W, aF, a4, a5, ci, fP, fQ, fR, fS, fT, q, fU, fV int32
	var jt, cj, ju, aG, fW, fX, jv, jw, jx, fY, ck, X, jy, fZ, jz, f0 int32
	var jA, jB, l, f1, f2, f3, f4, jC, jD, jE, f5, jF, cl, jG, aH, f6 int32
	var f7, jH, jI, jJ, f8, u, jK, f9, jL, ga, jM, jN, ao, gb, jO, jP int32
	var cm, cn, gc, gd, ge, gf, aI, ap, gg, gh, co, gi, gj, gk, gl, gm int32
	var gn, jQ, jR, a6, cp, gp, gq, gr, gs, gt, aq, gu, gv, jS, Y, gw int32
	var jT, jU, cq, gx, gy, gz, gA, gB, gC, aJ, gD, cr, cs, ct, cu, gE int32
	var gF, G, H, I, J, K, gG, gH, a7, a8, a9, ba, gI, e, f, g int32
	var h, Z, aa, ab, ac, ad, bb, gJ, gK, gL, gM, gN, aK, gO, bc, gP int32
	var gQ, bd, gR, gS, gT, gU, gV, ar, as, at, v, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, be, g4, g5, bf, g6, g7, bg, g8, g9, bh, ha, hb, bi int32
	var hc, hd, bj, he, hf, bk, bl, jV, jW, jX, bm, hg, hh, bn, hi, hj int32
	var bo, hk, hl, bp, hm, hn, bq, ho, hp, br, hq, hr, hs, aL int32
	var cv, jY, jZ, j0 int64
	_, _, _, _, _ = hF, hI, jq, jE, jX
	ht = m.G0
	b = ht - 176
	m.G0 = b
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cv
	aM = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hu
	jY = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j0
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto V
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs < 0 {
		goto j
	}
	if bs == 0 {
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
		goto a8
	default:
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 78385
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 27635
	hF = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto ba
	}
	cS = au + 6745
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	if l2 < 4 {
		goto bc
	}
	cT = 6
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	hG = m.G15
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, au+124861, b)
	a = m.M
e:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bn == 0 {
		goto k
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hi {
		goto k
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hj
	if hj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
k:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bo == 0 {
		goto l
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hk {
		goto l
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hl
	if hl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
l:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bp == 0 {
		goto m
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hm {
		goto m
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hn
	if hn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bq == 0 {
		goto n
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ho {
		goto n
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hp
	if hp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if br == 0 {
		goto o
	}
	hq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hq {
		goto o
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hr
	if hr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
o:
	hs = m.G1
	Fn5700(m, hs+78334, 1711, hs+3818)
	a = m.M
	aL = 0
f:
	m.G0 = b + 176
	return aL
j:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bm == 0 {
		goto e
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hg {
		goto e
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hh
	if hh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl + 78385
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl + 27635
	jV = m.G15
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.Env.PyErr_Format(m, jW, bl+124861, b+64)
	a = m.M
	goto j
b:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bL
	cW = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[197])))
	bM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[198])))
	hK = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hJ, bM, hK)
	a = m.M
	if av == bL {
		goto be
	}
	cX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cX + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	A = av
bg:
	hO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hP = m.G12
	if hO == hP {
		goto bh
	}
	c3 = b + 100
	ag = 0
	aw = A
	c4 = -2147483648
bi:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	d = Fn5687(m, aw, c3, c4)
	a = m.M
	if ag == c5 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bP
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if d != 0 {
		goto bj
	}
	da = 0
	e = da
	f = bP
	g = da
	h = 1724
a:
	Z = e
	aa = f
	ab = 0
	ac = g
	ad = h
c:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bb == 0 {
		goto q
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gJ {
		goto q
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gK
	if gK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
q:
	gL = ac
	gM = Z
	gN = aa
	aK = ab
	gO = ad
bk:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bc == 0 {
		goto r
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gP {
		goto r
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gQ
	if gQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bd == 0 {
		goto s
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gR {
		goto s
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gS
	if gS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
s:
	if aK == 0 {
		goto t
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gT {
		goto t
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gU
	if gU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
t:
	gV = m.G1
	Fn5700(m, gV+78334, gO, gV+3818)
	a = m.M
	ar = gL
	as = gM
	at = gN
	v = 0
ad:
	if as == 0 {
		goto u
	}
	gW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gW {
		goto u
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gX
	if gX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if at == 0 {
		goto v
	}
	gY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gY {
		goto v
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gZ
	if gZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	if ar == 0 {
		goto w
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g0 {
		goto w
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g1
	if g1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g2 {
		goto x
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g3
	if g3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	be = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if be == 0 {
		goto y
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g4 {
		goto y
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g5
	if g5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
y:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bf == 0 {
		goto z
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g6 {
		goto z
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g7
	if g7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
z:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bg == 0 {
		goto A
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < g8 {
		goto A
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g9
	if g9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
A:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bh == 0 {
		goto B
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ha {
		goto B
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hb
	if hb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bi == 0 {
		goto C
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hc {
		goto C
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hd
	if hd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
C:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj == 0 {
		aL = v
		goto f
	}
	he = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < he {
		aL = v
		goto f
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hf
	if hf != 0 {
		aL = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aL = v
	goto f
V:
	bC = 0
	switch l2 + -4 {
	case 0:
		bD = bC
		bE = bC
		goto ae
	case 1:
		cJ = bC
		goto af
	case 2:
		goto bl
	default:
		goto a9
	}
W:
	hv = m.G1
	hw = Fn5903(m, l3, l1+l2<<2, b+96, b+128, l2, bs, hv+78385)
	a = m.M
	if hw < 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cD != 0 {
		ae = cD
		goto bm
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cE {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cE + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	ae = aN
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cF != 0 {
		af = cF
		goto bo
	}
	hx = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < cG {
		goto bp
	}
	hy = m.G5
	*(*int32)(unsafe.Add(a, uint32(hy))) = cG + 1
bp:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cH
	af = cH
bo:
	if 3 < uint32(l2) {
		z = ae
		L = af
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if hz != 0 {
		goto bq
	}
	bk = l2
	goto g
X:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cC + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	goto W
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cB {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cB + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	goto X
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cA {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cA + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bw
	goto Y
aa:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cz {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cz + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	goto Z
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cy {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cy + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	goto aa
a8:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cx {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cx + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	goto ab
bq:
	bz = l2 + 1
	if bz == 4 {
		z = ae
		L = af
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b+128+bz<<2)))
	if hA == 0 {
		bk = bz
		goto g
	}
	bA = l2 + 2
	if bA == 4 {
		z = ae
		L = af
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b+128+bA<<2)))
	if hB == 0 {
		bk = bA
		goto g
	}
	bB = l2 + 3
	if bB == 4 {
		z = ae
		L = af
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b+128+bB<<2)))
	if hC == 0 {
		bk = bB
		goto g
	}
	z = ae
	L = af
	goto b
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cL + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cM {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cM + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cN {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cN + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cO {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cO + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	if bD != 0 {
		bJ = bD
		goto bB
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cP {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cP + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	bJ = aQ
bB:
	if bE != 0 {
		z = bJ
		L = bE
		goto b
	}
	hD = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < cQ {
		goto bD
	}
	hE = m.G5
	*(*int32)(unsafe.Add(a, uint32(hE))) = cQ + 1
bD:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	z = bJ
	L = cR
	goto b
af:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cK {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cK + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	bD = aP
	bE = cJ
	goto ae
bl:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cI + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aO
	cJ = aO
	goto af
ba:
	cS = au + 7219
	goto bb
bc:
	cT = 4
	goto bd
be:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ag
	}
	hL = m.G22
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_GivenExceptionMatches(m, cY, hM)
	a = m.M
	if hN != 0 {
		goto bG
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	e = aR
	f = aR
	g = aR
	h = 1724
	goto a
ag:
	bN = Fn5703(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	if bN != 0 {
		A = bN
		goto bg
	}
	bO = 0
	e = bO
	f = bO
	g = bO
	h = 1724
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bh:
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cZ {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cZ + 1
bH:
	c0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = c0 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aT
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c1 {
		goto ah
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c2
	if c2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	c3 = b + 96
	ag = aS
	aw = aT
	c4 = 1
	goto bi
bj:
	db = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[197])))
	bQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[199])))
	hR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hQ, bQ, hR)
	a = m.M
	if ax == 0 {
		goto bJ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dc {
		w = ax
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dc + 1
	w = ax
ai:
	hV = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[200])))
	hW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if dg == 0 {
		goto bK
	}
	hX = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, w, df)
	a = m.M
	N = hX
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	if N != 0 {
		goto bM
	}
	bR = 0
	G = bR
	H = bR
	I = bR
	J = w
	K = 1726
d:
	gG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gG {
		a7 = G
		a8 = H
		a9 = I
		ba = K
		goto D
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gH
	if gH != 0 {
		a7 = G
		a8 = H
		a9 = I
		ba = K
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	a7 = G
	a8 = H
	a9 = I
	ba = K
D:
	Z = d
	aa = a8
	ab = a9
	ac = a7
	ad = ba
	goto c
aj:
	e = d
	f = bP
	g = 0
	h = 1726
	goto a
bJ:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bN
	}
	hS = m.G22
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_GivenExceptionMatches(m, dd, hT)
	a = m.M
	if hU == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	de = Fn5703(m, bQ)
	a = m.M
	if de == 0 {
		goto aj
	}
	w = de
	goto ai
bK:
	hY = m.Env.PyObject_GetAttr(m, w, df)
	a = m.M
	N = hY
	goto bL
ak:
	e = d
	f = c
	g = 0
	h = gI
	goto a
al:
	Z = d
	aa = c
	ab = 0
	ac = q
	ad = 1747
	goto c
bM:
	dh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dh {
		goto am
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = di
	if di != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	dj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dj {
		goto an
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dk
	if dk != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if z != N {
		goto bO
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dl + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	hZ = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	if B == 0 {
		ds = d
		goto bQ
	}
	dm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dm {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dm + 1
bR:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[202])))
	bS = m.Env.PyObject_VectorcallMethod(m, h1, b+96, int32(-2147483646), B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bS
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	dp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dp {
		goto ap
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dq
	if dq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dr
	if bS != 0 {
		c = bS
		goto aq
	}
	ds = dr
bQ:
	dt = 0
	cr = dt
	cs = dt
	ct = ds
	cu = 1727
bS:
	gE = 0
	if ct != 0 {
		G = cr
		H = cs
		I = gE
		J = ct
		K = cu
		goto d
	}
	a7 = cr
	a8 = cs
	a9 = gE
	ba = cu
	goto D
ar:
	G = q
	H = c
	I = 0
	J = l
	K = 1751
	goto d
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gF {
		ar = q
		as = d
		at = c
		v = aJ
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gF + 1
	ar = q
	as = d
	at = c
	v = aJ
	goto ad
aq:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dB
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[203])))
	if h6 == dB {
		goto as
	}
	h7 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[204])))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if dD == 0 {
		goto bU
	}
	h9 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	P = h9
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = P
	dE = 1731
	if P == 0 {
		gI = dE
		goto ak
	}
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dF {
		goto at
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dG
	if dG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dH
	ib = m.G5
	if P != ib {
		goto as
	}
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[205])))
	ie = m.G57
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	dI = 0
	Fn5735(m, ig, id, dI, dI)
	a = m.M
	e = d
	f = c
	g = dH
	h = dE
	goto a
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < du {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = du + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	h2 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[201])))
	if O == 0 {
		goto bX
	}
	dv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dv {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dv + 1
bY:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[206])))
	bT = m.Env.PyObject_VectorcallMethod(m, h4, b+96, int32(-2147483645), O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bT
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto au
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dx
	if dx != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dy {
		goto av
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dz
	if dz != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	if bT != 0 {
		c = bT
		goto aq
	}
bX:
	dA = 0
	e = d
	f = dA
	g = dA
	h = 1729
	goto a
as:
	dJ = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[197])))
	bU = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[207])))
	ii = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, ih, bU, ii)
	a = m.M
	if ay == 0 {
		goto bZ
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dK {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dK + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ay
	C = ay
b1:
	im = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[208])))
	in = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if dO == 0 {
		goto b2
	}
	io = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, j, dN)
	a = m.M
	ah = io
b3:
	if ah != 0 {
		goto b4
	}
	e = d
	f = c
	g = 0
	h = 1732
	goto a
bU:
	ia = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	P = ia
	goto bV
b5:
	d2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d2 {
		goto aw
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d3
	if d3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aw:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d4
	is = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[209])))
	it = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if d6 == d4 {
		goto b6
	}
	iu = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, j, d5)
	a = m.M
	o = iu
b7:
	n = 1734
	if o == 0 {
		gI = n
		goto ak
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d7 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	aj = m.Env.PyObject_VectorcallMethod(m, ix, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	d8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if d8 < 1073741824 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
E:
	aV = 0
	if aj == aV {
		e = d
		f = c
		g = aV
		h = n
		goto a
	}
	iy = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[211])))
	Q = m.Env.X_PyType_Lookup(m, ec, ed)
	a = m.M
	if Q == 0 {
		goto ca
	}
	iz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(iz)+136))
	if ee != 0 {
		goto cb
	}
	ef = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ef {
		i = Q
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ef + 1
	i = Q
ax:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eh
	iC = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[212])))
	R = m.Env.X_PyType_Lookup(m, ei, ej)
	a = m.M
	if R == eh {
		goto cc
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(bZ)+136))
	if ek != 0 {
		goto cd
	}
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		D = R
		b1 = bZ
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = el + 1
	D = R
	b1 = bZ
ay:
	iE = m.G12
	if b1 == iE {
		goto ce
	}
	eq = 0
	aB = D
	er = b + 100
	es = -2147483648
cf:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eq
	aX = Fn5687(m, aB, er, es)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aY == et {
		goto F
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eu {
		goto F
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ev
	if ev != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ew {
		goto az
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ex
	if ex != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	if aX == 0 {
		goto G
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aA:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	eA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eA {
		goto aB
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = eB
	if eB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aB:
	eC = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	b4 = iF
cg:
	S = *(*int32)(unsafe.Add(a, uint32(b4)))
	if S == 0 {
		goto ch
	}
	iG = m.G5
	if S != iG {
		goto ci
	}
ch:
	eD = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if eD != 0 {
		b4 = eD
		goto cg
	}
	b5 = 0
	T = b5
	r = b5
	s = b5
cj:
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eG + 1
ck:
	iI = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[204])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eI == 0 {
		goto cl
	}
	iK = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, c, eH)
	a = m.M
	x = iK
cm:
	if x != 0 {
		goto cn
	}
	V = 1736
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a1 == 0 {
		F = j
		aC = V
		goto h
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e5 {
		F = j
		aC = V
		goto h
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e6
	if e6 != 0 {
		F = j
		aC = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	F = j
	aC = V
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a2 == 0 {
		goto I
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e7 {
		goto I
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e8
	if e8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	if F == 0 {
		goto J
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e9 {
		goto J
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fa
	if fa != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	fb = m.G1
	Fn5700(m, fb+78334, aC, fb+3818)
	a = m.M
	Fn6011(m, aZ, b+168, b+164, b+172)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	al = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if al == 0 {
		goto K
	}
	iU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(iU)+64))
	if fc != 0 {
		goto co
	}
	iV = m.Env.PyObject_Call(m, i, al, int32(0))
	a = m.M
	p = iV
aC:
	fe = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fe {
		goto aD
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ff
	if ff != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	fg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fh
	if fh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aE:
	if p == 0 {
		goto K
	}
	i2 = m.G18
	if p == i2 {
		goto aF
	}
	i3 = m.G17
	if p == i3 {
		goto aF
	}
	i4 = m.G5
	if p != i4 {
		goto cp
	}
aF:
	i5 = m.G18
	ca = base.B2i32(p == i5)
cq:
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fi {
		goto aG
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fj
	if fj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aG:
	if ca < 0 {
		goto K
	}
	if ca != 0 {
		goto cr
	}
	i7 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5725(m, i7, b7, b8, b9)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cb
K:
	fk = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = T
	if a3 == 0 {
		goto L
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fl {
		goto L
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fm
	if fm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
L:
	if r == 0 {
		goto M
	}
	fn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fn {
		goto M
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fo
	if fo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	aD = 0
	if s == aD {
		e = d
		f = c
		g = aD
		h = n
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fp {
		e = d
		f = c
		g = aD
		h = n
		goto a
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fq
	if fq != 0 {
		e = d
		f = c
		g = aD
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = d
	f = c
	g = aD
	h = n
	goto a
N:
	gL = 0
	gM = d
	gN = c
	aK = bX
	gO = 1732
	goto bk
bZ:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto aH
	}
	ij = m.G22
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, dL, ik)
	a = m.M
	if il != 0 {
		goto cs
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dM
	bX = dM
	goto N
aH:
	bV = Fn5703(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bV
	if bV != 0 {
		C = bV
		goto b1
	}
	bX = 0
	goto N
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
b2:
	ip = m.Env.PyObject_GetAttr(m, j, dN)
	a = m.M
	ah = ip
	goto b3
b4:
	iq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ir = m.G12
	if iq == ir {
		goto ct
	}
	az = C
	ai = 0
	dT = b + 96 | 4
	dU = -2147483645
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	aA = Fn5687(m, az, dT, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aA
	if ai == 0 {
		goto O
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dV {
		goto O
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dW
	if dW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
O:
	dX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dX {
		goto aI
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dY
	if dY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aI:
	dZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dZ {
		goto aJ
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d0
	if d0 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aJ:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d1
	if aA != 0 {
		goto b5
	}
	bX = d1
	goto N
ct:
	aU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dP {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dP + 1
cv:
	dQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dQ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dQ + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto aK
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dS
	if dS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	az = aU
	ai = bW
	dT = b + 96
	dU = 4
	goto cu
b6:
	iv = m.Env.PyObject_GetAttr(m, j, d5)
	a = m.M
	o = iv
	goto b7
b9:
	bY = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY == 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ea = bY
cy:
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eb
	if eb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto E
cx:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto E
	}
	ea = d9
	goto cy
cb:
	eg = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, Q, aj, ec)
	a = m.M
	if eg == 0 {
		e = d
		f = c
		g = aV
		h = n
		goto a
	}
	i = eg
	goto ax
ca:
	iA = m.G4
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	m.Env.PyErr_SetObject(m, iB, ed)
	a = m.M
	e = d
	f = c
	g = aV
	h = n
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fz {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fz + 1
cz:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	t = m.Env.PyObject_VectorcallMethod(m, jh, b+96, int32(-2147483647), cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fC
	fD = 1744
	if t == fC {
		Z = d
		aa = c
		ab = cd
		ac = k
		ad = fD
		goto c
	}
	ji = m.G18
	if t == ji {
		goto aM
	}
	jj = m.G17
	if t == jj {
		goto aM
	}
	jk = m.G5
	if t != jk {
		goto cA
	}
aM:
	jl = m.G18
	fG = base.B2i32(t == jl)
cB:
	fH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fH {
		goto aN
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fI
	if fI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	if fG == ce {
		goto cC
	}
	q = k
cD:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fU
	fV = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[197])))
	cj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[214])))
	ju = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jt, cj, ju)
	a = m.M
	if aG == fU {
		goto cE
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fW {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fW + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	X = aG
cG:
	jy = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[215])))
	jz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if f0 == 0 {
		goto cH
	}
	jA = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, X, fZ)
	a = m.M
	l = jA
cI:
	if l == 0 {
		goto al
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f1 {
		goto aO
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f2
	if f2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aO:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f3
	if q != 0 {
		goto cJ
	}
	f4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f4 + 85598
	jC = m.G41
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_Format(m, jD, f4+9038, b+48)
	a = m.M
	G = 0
	H = c
	I = f3
	J = l
	K = 1749
	goto d
cr:
	Fn5650(m, b7)
	a = m.M
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fy
	Fn5650(m, b8)
	a = m.M
	Fn5650(m, b9)
	a = m.M
	Fn6015(m, aZ, r, T, s)
	a = m.M
	k = fy
	goto i
G:
	cc = 0
	fw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fw {
		e = d
		f = c
		g = cc
		h = n
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fx
	if fx != 0 {
		e = d
		f = c
		g = cc
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = d
	f = c
	g = cc
	h = n
	goto a
cc:
	je = m.G4
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	m.Env.PyErr_SetObject(m, jf, ej)
	a = m.M
	goto G
cd:
	b0 = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, R, aj, ei)
	a = m.M
	if b0 == 0 {
		goto G
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	D = b0
	b1 = iD
	goto ay
ce:
	aW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	em = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < em {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = em + 1
cK:
	en = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < en {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = en + 1
cL:
	eo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eo {
		goto aP
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ep
	if ep != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aP:
	eq = aW
	aB = b2
	er = b + 96
	es = 1
	goto cf
ci:
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eE {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eE + 1
cM:
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eF {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eF + 1
cN:
	iH = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	r = b6
	s = iH
	goto cj
cl:
	iL = m.Env.PyObject_GetAttr(m, c, eH)
	a = m.M
	x = iL
	goto cm
P:
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fs {
		goto aQ
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ft
	if ft != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aQ:
	if am == 0 {
		e = d
		f = c
		g = ak
		h = n
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fu {
		k = ak
		goto i
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fv
	if fv != 0 {
		k = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	k = ak
	goto i
cO:
	i8 = m.G1
	i9 = m.Env.Py_EnterRecursiveCall(m, i8+12782)
	a = m.M
	if i9 != 0 {
		goto aR
	}
	fr = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, i, e1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fr != 0 {
		am = fr
		goto P
	}
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja != 0 {
		goto aR
	}
	jb = m.G1
	jc = m.G20
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	m.Env.PyErr_SetString(m, jd, jb+51519)
	a = m.M
aR:
	am = 0
	goto P
cn:
	U = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	if U != 0 {
		goto cP
	}
	a0 = 1737
cQ:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e3 {
		V = a0
		goto H
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e4
	if e4 != 0 {
		V = a0
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	V = a0
	goto H
cP:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eJ {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eJ + 1
cR:
	iM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(iM))) = c
	iN = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	iO = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = E
	if E == 0 {
		goto cS
	}
	eK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eK {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eK + 1
cT:
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[217])))
	ak = m.Env.PyObject_VectorcallMethod(m, iQ, b+96, int32(-2147483645), E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aS
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aS:
	eN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eN {
		goto aT
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eO
	if eO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aT:
	eP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eP {
		goto aU
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eQ
	if eQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eS {
		goto aV
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eT
	if eT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if ak != 0 {
		goto cU
	}
	F = eR
	aC = 1735
	goto h
cS:
	a0 = 1735
	goto cQ
cU:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eU
	if r == eU {
		goto Q
	}
	eV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eV {
		goto Q
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eW
	if eW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if T == 0 {
		goto R
	}
	eX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eX {
		goto R
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eY
	if eY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	if s == 0 {
		goto S
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eZ {
		goto S
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e0
	if e0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	iR = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[218])))
	iS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(iS)+64))
	if e2 != 0 {
		goto cO
	}
	iT = m.Env.PyObject_Call(m, i, e1, int32(0))
	a = m.M
	am = iT
	goto P
co:
	iW = m.G1
	iX = m.Env.Py_EnterRecursiveCall(m, iW+12782)
	a = m.M
	if iX != 0 {
		goto aW
	}
	fd = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, i, al, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fd != 0 {
		p = fd
		goto aC
	}
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY != 0 {
		goto aW
	}
	iZ = m.G1
	i0 = m.G20
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	m.Env.PyErr_SetString(m, i1, iZ+51519)
	a = m.M
aW:
	p = 0
	goto aC
cp:
	i6 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	ca = i6
	goto cq
cA:
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fF < fE {
		Z = d
		aa = c
		ab = fE
		ac = k
		ad = fD
		goto c
	}
	fG = fF
	goto cB
cC:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fJ
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[219])))
	y = Fn5681(m, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = y
	cf = 1745
	if y == fJ {
		Z = d
		aa = c
		ab = ce
		ac = k
		ad = cf
		goto c
	}
	if k == 0 {
		fK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fK + 85598
		jo = m.G41
		jp = *(*int32)(unsafe.Add(a, uint32(jo)))
		jq = m.Env.PyErr_Format(m, jp, fK+9038, b+32)
		a = m.M
		e = d
		f = c
		g = 0
		h = cf
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	js = m.G12
	if jr == js {
		goto cV
	}
	W = y
	aF = 0
	a4 = -2147483646
	a5 = eC
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	ci = Fn5687(m, W, a5, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	Fn5650(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fP {
		goto aX
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fQ
	if fQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aX:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fR
	if ci == fR {
		e = d
		f = c
		g = k
		h = cf
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fS {
		goto aY
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fT
	if fT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	q = ci
	goto cD
cV:
	an = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fL {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fL + 1
cW:
	fM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fM {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fM + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	cg = 3
	ch = b + 96
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fN {
		W = an
		aF = aE
		a4 = cg
		a5 = ch
		goto T
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fO
	if fO != 0 {
		W = an
		aF = aE
		a4 = cg
		a5 = ch
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	W = an
	aF = aE
	a4 = cg
	a5 = ch
	goto T
cE:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto aZ
	}
	jv = m.G22
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, fX, jw)
	a = m.M
	if jx != 0 {
		goto cY
	}
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fY
	Z = d
	aa = c
	ab = fY
	ac = q
	ad = 1747
	goto c
aZ:
	ck = Fn5703(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	if ck == 0 {
		goto al
	}
	X = ck
	goto cG
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cH:
	jB = m.Env.PyObject_GetAttr(m, X, fZ)
	a = m.M
	l = jB
	goto cI
cJ:
	f5 = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[197])))
	cl = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[220])))
	jG = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jF, cl, jG)
	a = m.M
	if aH == 0 {
		goto cZ
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f6 {
		u = aH
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = f6 + 1
	u = aH
a0:
	jK = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[221])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(jL)+72))
	if ga == 0 {
		goto c0
	}
	jM = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, c, f9)
	a = m.M
	ao = jM
c1:
	gb = 1751
	if ao == 0 {
		G = q
		H = c
		I = u
		J = l
		K = gb
		goto d
	}
	jO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jP = m.G12
	if jO == jP {
		goto c2
	}
	aI = u
	ap = 0
	gg = -2147483647
	gh = eC
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	co = Fn5687(m, aI, gh, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	if ap == 0 {
		goto U
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gi {
		goto U
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gj
	if gj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
U:
	gk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gk {
		goto a1
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gl
	if gl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a1:
	gm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gm {
		goto a2
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gn
	if gn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a2:
	if co != 0 {
		goto c4
	}
	G = q
	H = c
	I = 0
	J = l
	K = gb
	goto d
cZ:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto c5
	}
	jH = m.G22
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_GivenExceptionMatches(m, f7, jI)
	a = m.M
	if jJ == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	f8 = Fn5703(m, cl)
	a = m.M
	if f8 == 0 {
		goto ar
	}
	u = f8
	goto a0
c0:
	jN = m.Env.PyObject_GetAttr(m, c, f9)
	a = m.M
	ao = jN
	goto c1
c2:
	cm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gc {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gc + 1
c6:
	gd = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gd {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gd + 1
c7:
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto a3
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gf
	if gf != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a3:
	aI = cm
	ap = cn
	gg = 2
	gh = b + 96
	goto c3
c4:
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jR = m.G12
	if jQ == jR {
		goto c8
	}
	gt = 0
	aq = l
	gu = -2147483646
	gv = b + 96 | 4
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gt
	jS = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[222])))
	if Y == 0 {
		gD = aq
		goto da
	}
	gw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gw {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gw + 1
db:
	jT = m.Env.PyObject_Vectorcall(m, aq, gv, gu, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5650(m, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gx = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gx {
		goto a4
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gy
	if gy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gz {
		goto a5
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gA
	if gA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a5:
	gB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gB {
		goto a6
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gC
	if gC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a6:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aJ != 0 {
		goto bT
	}
	gD = 0
da:
	cr = q
	cs = c
	ct = gD
	cu = 1747
	goto bS
c8:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a6
	cp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gp {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gp + 1
dc:
	gq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gq {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gq + 1
dd:
	gr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gr {
		goto a7
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gs
	if gs != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a7:
	gt = a6
	aq = cp
	gu = 3
	gv = b + 96
	goto c9
}
func Fn8515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32, l27 int32, l28 int32, l29 int32, l30 int32, l31 int32, l32 int32, l33 int32, l34 int32, l35 int32, l36 int32) int32 {
	a := m.M
	var pB, b, hb, hc, hd, he, hf, hg, pC, pD, pE, pF, hh, pG, an, hi int32
	var pH, hj, pI, pJ, P, pK, pL, fW, fX, hk, hl, hm, hn, eM, bt, ho int32
	var hp, fY, pM, pN, ao, hq, cq, hr, hs, ht, hu, hv, hw, hx, I, fZ int32
	var hy, hz, ap, hA, pO, pP, pQ, pR, hB, pS, pT, j, pU, hC, hD, hE int32
	var pV, f0, pW, cr, hF, hG, pX, pY, pZ, p0, p1, hH, C, hI, p2, f1 int32
	var p3, cs, hJ, hK, p4, p5, p6, p7, p8, hL, aq, p9, qa, f2, f3, hM int32
	var hN, hO, hP, hQ, ar, hR, bu, f4, qb, qc, as, hS, eN, hT, hU, hV int32
	var hW, hX, hY, hZ, h0, f5, h1, h2, h3, qd, at, h4, h5, h6, h7, h8 int32
	var qe, h9, ia, qf, f6, qg, ct, ib, ic, qh, qi, qj, id, au, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, ip, c, d, qk, ql, qm, qn, iq int32
	var qo, qp, k, qq, ir, is, it, qr, f7, qs, cu, iu, iv, qt, qu, qv int32
	var qw, qx, iw, D, ix, qy, f8, qz, cv, iy, iz, qA, qB, qC, qD, qE int32
	var iA, av, qF, qG, f9, ga, iB, iC, iD, iE, iF, iG, aw, bv, gb, qH int32
	var qI, ax, iH, eO, iI, iJ, iK, iL, iM, iN, iO, iP, gc, iQ, iR, iS int32
	var qJ, bw, iT, iU, iV, iW, iX, qK, iY, iZ, qL, gd, qM, cw, i0, i1 int32
	var qN, qO, qP, i2, ay, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var e, f, qQ, qR, qS, qT, je, qU, bx, qV, jf, qW, qX, qY, qZ, Q int32
	var q0, q1, ge, gf, jg, jh, ji, jj, by, jk, jl, eP, gg, q2, q3, az int32
	var jm, cx, jn, jo, jp, jq, jr, js, jt, q4, cy, gh, ju, q5, jv, jw int32
	var eQ, jx, jy, jz, jA, jB, q6, q7, q8, q9, jC, ra, rb, aA, jD, jE int32
	var jF, jG, jH, rc, gi, rd, cz, jI, jJ, re, rf, rg, rh, ri, jK, E int32
	var jL, rj, gj, rk, cA, jM, jN, rl, rm, rn, ro, rp, jO, aB, rq, rr int32
	var gk, gl, jP, jQ, jR, jS, bz, jT, aC, jU, gm, rs, rt, aD, jV, eR int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, gn, j4, j5, j6, eS, j7, j8, j9 int32
	var ru, rv, ka, rw, kb, rx, ry, kc, rz, rA, rB, rC, h, g, rD, rE int32
	var rF, rG, kd, rH, aE, rI, ke, rJ, rK, rL, rM, kf, R, rN, rO, gp int32
	var gq, kg, kh, ki, kj, eT, kk, kl, bA, gr, rP, rQ, aF, km, cB, kn int32
	var ko, kp, kq, kr, ks, kt, eU, ku, eV, kv, rR, kw, kx, gs, eW, eX int32
	var cC, eY, rS, ky, rT, gt, rU, cD, kz, kA, rV, rW, rX, rY, rZ, kB int32
	var l, kC, eZ, kD, r0, kE, kF, cE, r1, r2, kG, kH, kI, kJ, aG, kK int32
	var r3, cF, r4, r5, r6, r7, r8, F, kL, kM, r9, sa, gu, sb, sc, sd int32
	var se, cG, kN, kO, kP, sf, kQ, sg, sh, kR, si, kS, bB, kT, kU, sj int32
	var sk, sl, S, kV, kW, kX, sm, sn, kY, so, sp, aH, kZ, k0, k1, sq int32
	var gv, sr, cH, k2, k3, ss, st, su, sv, sw, k4, aI, sx, sy, gw, gx int32
	var k5, k6, k7, k8, k9, aJ, bC, la, lb, sz, aK, lc, e0, ld, le, lf int32
	var lg, lh, li, lj, lk, ll, lm, e1, ln, lo, lp, lq, lr, gy, ls, lt int32
	var sA, sB, sC, sD, lu, lv, sE, lw, lx, sF, gz, sG, cI, ly, lz, lA int32
	var sH, sI, sJ, sK, sL, gA, sM, cJ, gB, lB, lC, lD, lE, lF, lG, lH int32
	var i, sN, sO, sP, sQ, lI, lJ, sR, lK, lL, sS, gC, sT, cK, lM, lN int32
	var lO, sU, sV, sW, sX, sY, gD, sZ, cL, gE, lP, lQ, s0, gF, s1, cM int32
	var lR, lS, s2, s3, s4, s5, s6, lT, G, lU, s7, gG, s8, cN, lV, lW int32
	var s9, ta, tb, tc, td, lX, J, te, tf, tg, th, lY, lZ, ma, mb, e2 int32
	var ti, tj, tk, tl, cO, tm, mc, e3, md, tn, me, mf, e4, mg, mh, mi int32
	var mj, mk, ml, to, gH, tp, cP, mm, mn, tq, tr, ts, tt, tu, mo, aL int32
	var mp, mq, mr, tv, ms, mt, mu, mv, mw, mx, my, mz, mA, tw, tx, mB int32
	var mC, mD, n, mE, mF, ty, gI, tz, cQ, mG, mH, tA, tB, tC, tD, tE int32
	var mI, aM, mJ, mK, mL, tF, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV int32
	var mW, mX, K, tG, tH, tI, tJ, mY, tK, tL, bD, tM, mZ, m0, tN, gJ int32
	var tO, cR, m1, m2, tP, tQ, tR, tS, tT, m3, H, m4, tU, gK, tV, cS int32
	var m5, m6, tW, tX, tY, tZ, t0, m7, aN, t1, t2, gL, gM, m8, m9, na int32
	var nb, nc, bE, nd, aO, gN, t3, t4, aP, ne, e5, nf, ng, nh, ni, nj int32
	var nk, nl, nm, gO, nn, no, np, t5, nq, nr, ns, bF, nt, t6, gP, t7 int32
	var cT, nu, nv, t8, t9, ua, ub, uc, nw, L, ud, nx, ue, ny, uf, ug int32
	var N, gQ, gR, nz, nA, uh, ui, gS, gT, nB, nC, nD, nE, nF, aQ, bG int32
	var nG, uj, aR, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, uk, gU int32
	var gV, nS, nT, nU, nV, nW, nX, nY, nZ, e6, e7, n0, gW, gX, cU, n1 int32
	var n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, bH, bI, T, oc, e8, od int32
	var oe, gY, gZ, cV, g0, g1, g2, cW, of, og, oh, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, g3, bJ, g4, oi, oj, ok, cX, ol int32
	var om, on, oo, op, oq, g5, or, g6, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, O, b4, b5, b6 int32
	var b7, os, ul, ot, fm, ou, ov, aS, ow, ox, oy, oz, oA, oB, fn, g7 int32
	var g8, g9, oC, oD, oE, oF, fo, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, oG, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, oH, oI, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW int32
	var oX, oY, oZ, o0, o1, o2, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, o3, o4, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, o5, o6, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, o7, o8, ek, el, em, en int32
	var eo, ep, eq, er, es, fV, et, eu, ev, ew, o9, ha, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, pa, pb, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, pc, pd, pe, pf, pg, ph, pi int32
	var pj, pk, pl, pm, pn, bn, bo, bp, bq, br, bs, eL, po, pp, pq, pr int32
	var ps, pt, pu, pv, pw, px, py, pz int32
	var pA int64
	_, _ = r1, si
	pB = m.G0
	b = pB - 160
	m.G0 = b
	hb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < hb {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = hb + 1
b4:
	hc = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hc {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hc + 1
b5:
	hd = *(*int32)(unsafe.Add(a, uint32(l14)))
	if 1073741823 < hd {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l14))) = hd + 1
b6:
	he = *(*int32)(unsafe.Add(a, uint32(l15)))
	if 1073741823 < he {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l15))) = he + 1
b7:
	hf = *(*int32)(unsafe.Add(a, uint32(l32)))
	if 1073741823 < hf {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l32))) = hf + 1
b8:
	hg = *(*int32)(unsafe.Add(a, uint32(l33)))
	if 1073741823 < hg {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l33))) = hg + 1
b9:
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[223])))
	pE = m.Env.PyDict_Pop(m, l36, pD, b)
	a = m.M
	if pE != 0 {
		goto ca
	}
	pF = m.G5
	hh = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < hh {
		goto P
	}
	pG = m.G5
	*(*int32)(unsafe.Add(a, uint32(pG))) = hh + 1
P:
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[224])))
	pQ = m.Env.PyDict_Pop(m, l36, pP, b)
	a = m.M
	if pQ != 0 {
		goto cb
	}
	pR = m.G5
	hB = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < hB {
		goto cc
	}
	pS = m.G5
	*(*int32)(unsafe.Add(a, uint32(pS))) = hB + 1
cc:
	pT = m.G5
	c = l32
	d = pT
r:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[228])))
	qm = m.Env.PyDict_Pop(m, l36, ql, b)
	a = m.M
	if qm != 0 {
		goto cd
	}
	qn = m.G5
	iq = *(*int32)(unsafe.Add(a, uint32(qn)))
	if 1073741823 < iq {
		goto ce
	}
	qo = m.G5
	*(*int32)(unsafe.Add(a, uint32(qo))) = iq + 1
ce:
	qp = m.G5
	e = l33
	f = qp
s:
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[229])))
	qS = m.Env.PyDict_Pop(m, l36, qR, b)
	a = m.M
	if qS != 0 {
		goto cf
	}
	qT = m.G5
	je = *(*int32)(unsafe.Add(a, uint32(qT)))
	if 1073741823 < je {
		goto Q
	}
	qU = m.G5
	*(*int32)(unsafe.Add(a, uint32(qU))) = je + 1
Q:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[230])))
	q8 = m.Env.PyDict_Pop(m, l36, q7, b)
	a = m.M
	if q8 != 0 {
		goto cg
	}
	q9 = m.G5
	jC = *(*int32)(unsafe.Add(a, uint32(q9)))
	if 1073741823 < jC {
		goto ch
	}
	ra = m.G5
	*(*int32)(unsafe.Add(a, uint32(ra))) = jC + 1
ch:
	rb = m.G5
	h = rb
	g = l15
f:
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[231])))
	rF = m.Env.PyDict_Pop(m, l36, rE, b)
	a = m.M
	if rF != 0 {
		goto ci
	}
	rG = m.G5
	kd = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < kd {
		goto R
	}
	rH = m.G5
	*(*int32)(unsafe.Add(a, uint32(rH))) = kd + 1
R:
	rS = *(*int32)(unsafe.Add(a, uint32(l36)+8))
	if rS == 0 {
		goto h
	}
	ky = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[225])))
	gt = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[226])))
	rU = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, rT, gt, rU)
	a = m.M
	if cD == 0 {
		goto cj
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kz {
		l = cD
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kz + 1
	l = cD
S:
	kC = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[232])))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[233])))
	if kD < 1 {
		goto T
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(eZ)+16))
	if r0 != 16 {
		goto T
	}
	kE = m.G1
	kF = kD + -1
	*(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[233]))) = kF
	cE = *(*int32)(unsafe.Add(a, uint32(kE+1028580+kF<<2)+2472))
	pA = 0
	*(*int64)(unsafe.Add(a, uint32(cE)+8)) = pA
	*(*int64)(unsafe.Add(a, uint32(cE))) = pA
	r1 = m.Env.PyObject_Init(m, cE, eZ)
	a = m.M
	m.Env.PyObject_GC_Track(m, cE)
	a = m.M
	aG = cE
ck:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = l36
	kK = *(*int32)(unsafe.Add(a, uint32(l36)))
	if 1073741823 < kK {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l36))) = kK + 1
cl:
	r3 = m.G2
	cF = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[234])))
	r5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[235])))
	r6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[236])))
	r7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[237])))
	r8 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[238])))
	F = Fn8500(m, r4, r3+4510, r5, aG, r6, r7, r8)
	a = m.M
	if F == 0 {
		cG = aG
		goto t
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kL {
		goto U
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kM
	if kM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+60)))
	sa = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+60)) = uint8(sa)
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = gu
	if r9 == gu {
		goto cm
	}
	sb = m.G1
	sc = m.G9
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	m.Env.PyErr_SetString(m, sd, sb+54900)
	a = m.M
	se = m.G5
	gZ = F
	cV = se
	g0 = gu
	g1 = 1487
V:
	g2 = 0
	cY = l4
	cZ = l5
	c0 = l14
	c1 = g
	c2 = c
	c3 = e
	c4 = g2
	c5 = gZ
	c6 = cV
	c7 = g2
	c8 = g0
	c9 = g2
	da = l
	db = cV
	dc = g1
	dd = cV
	de = h
	df = f
	dg = d
W:
	oH = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < oH {
		b8 = cY
		b9 = cZ
		ca = c0
		cb = c1
		cc = c2
		cd = c3
		ce = c4
		cf = c6
		cg = c7
		ch = c8
		ci = c9
		cj = da
		ck = db
		cl = dc
		cm = dd
		cn = de
		co = df
		cp = dg
		goto i
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = oI
	if oI != 0 {
		b8 = cY
		b9 = cZ
		ca = c0
		cb = c1
		cc = c2
		cd = c3
		ce = c4
		cf = c6
		cg = c7
		ch = c8
		ci = c9
		cj = da
		ck = db
		cl = dc
		cm = dd
		cn = de
		co = df
		cp = dg
		goto i
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	b8 = cY
	b9 = cZ
	ca = c0
	cb = c1
	cc = c2
	cd = c3
	ce = c4
	cf = c6
	cg = c7
	ch = c8
	ci = c9
	cj = da
	ck = db
	cl = dc
	cm = dd
	cn = de
	co = df
	cp = dg
i:
	if cg == 0 {
		aT = b8
		aU = b9
		aV = ca
		aW = cb
		aX = cc
		aY = cd
		aZ = ce
		a0 = cf
		a1 = ch
		a2 = ci
		a3 = cj
		a4 = ck
		a5 = cl
		a6 = cm
		a7 = cn
		a8 = co
		a9 = cp
		goto g
	}
	dh = b8
	di = b9
	dj = ca
	dk = cb
	dl = cc
	dm = cd
	dn = ce
	do = cf
	dp = cg
	dq = ch
	dr = ci
	ds = cj
	dt = ck
	du = cl
	dv = cm
	dw = cn
	dx = co
	dy = cp
X:
	oJ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < oJ {
		aT = dh
		aU = di
		aV = dj
		aW = dk
		aX = dl
		aY = dm
		aZ = dn
		a0 = do
		a1 = dq
		a2 = dr
		a3 = ds
		a4 = dt
		a5 = du
		a6 = dv
		a7 = dw
		a8 = dx
		a9 = dy
		goto g
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = oK
	if oK != 0 {
		aT = dh
		aU = di
		aV = dj
		aW = dk
		aX = dl
		aY = dm
		aZ = dn
		a0 = do
		a1 = dq
		a2 = dr
		a3 = ds
		a4 = dt
		a5 = du
		a6 = dv
		a7 = dw
		a8 = dx
		a9 = dy
		goto g
	}
	oL = dh
	oM = di
	oN = dj
	oO = dk
	oP = dl
	oQ = dm
	oR = dn
	oS = do
	oT = dp
	oU = dq
	oV = dr
	oW = ds
	oX = dt
	oY = du
	oZ = dv
	o0 = dw
	o1 = dx
	o2 = dy
cn:
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
	aT = oL
	aU = oM
	aV = oN
	aW = oO
	aX = oP
	aY = oQ
	aZ = oR
	a0 = oS
	a1 = oU
	a2 = oV
	a3 = oW
	a4 = oX
	a5 = oY
	a6 = oZ
	a7 = o0
	a8 = o1
	a9 = o2
g:
	if a2 == 0 {
		dz = aT
		dA = aU
		dB = aV
		dC = aW
		dD = aX
		dE = aY
		dF = aZ
		dG = a0
		dH = a1
		dI = a3
		dJ = a4
		dK = a5
		dL = a6
		dM = a7
		dN = a8
		dO = a9
		goto u
	}
	fp = aT
	fq = aU
	fr = aV
	fs = aW
	ft = aX
	fu = aY
	fv = aZ
	fw = a0
	fx = a1
	fy = a2
	fz = a3
	fA = a4
	fB = a5
	fC = a6
	fD = a7
	fE = a8
	fF = a9
co:
	o3 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < o3 {
		dz = fp
		dA = fq
		dB = fr
		dC = fs
		dD = ft
		dE = fu
		dF = fv
		dG = fw
		dH = fx
		dI = fz
		dJ = fA
		dK = fB
		dL = fC
		dM = fD
		dN = fE
		dO = fF
		goto u
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = o4
	if o4 != 0 {
		dz = fp
		dA = fq
		dB = fr
		dC = fs
		dD = ft
		dE = fu
		dF = fv
		dG = fw
		dH = fx
		dI = fz
		dJ = fA
		dK = fB
		dL = fC
		dM = fD
		dN = fE
		dO = fF
		goto u
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
	dz = fp
	dA = fq
	dB = fr
	dC = fs
	dD = ft
	dE = fu
	dF = fv
	dG = fw
	dH = fx
	dI = fz
	dJ = fA
	dK = fB
	dL = fC
	dM = fD
	dN = fE
	dO = fF
u:
	if dI == 0 {
		d5 = dz
		d6 = dA
		d7 = dB
		d8 = dC
		d9 = dD
		ea = dE
		eb = dF
		ec = dG
		ed = dH
		ee = dJ
		ef = dK
		eg = dL
		eh = dM
		ei = dN
		ej = dO
		goto v
	}
	dP = dz
	dQ = dA
	dR = dB
	dS = dC
	dT = dD
	dU = dE
	dV = dF
	dW = dG
	dX = dH
	dY = dI
	dZ = dJ
	d0 = dK
	d1 = dL
	d2 = dM
	d3 = dN
	d4 = dO
Y:
	o5 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < o5 {
		d5 = dP
		d6 = dQ
		d7 = dR
		d8 = dS
		d9 = dT
		ea = dU
		eb = dV
		ec = dW
		ed = dX
		ee = dZ
		ef = d0
		eg = d1
		eh = d2
		ei = d3
		ej = d4
		goto v
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = o6
	if o6 != 0 {
		d5 = dP
		d6 = dQ
		d7 = dR
		d8 = dS
		d9 = dT
		ea = dU
		eb = dV
		ec = dW
		ed = dX
		ee = dZ
		ef = d0
		eg = d1
		eh = d2
		ei = d3
		ej = d4
		goto v
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	d5 = dP
	d6 = dQ
	d7 = dR
	d8 = dS
	d9 = dT
	ea = dU
	eb = dV
	ec = dW
	ed = dX
	ee = dZ
	ef = d0
	eg = d1
	eh = d2
	ei = d3
	ej = d4
v:
	if eb == 0 {
		ek = d5
		el = d6
		em = d7
		en = d8
		eo = d9
		ep = ea
		eq = ec
		er = ed
		es = ee
		fV = ef
		et = eg
		eu = eh
		ev = ei
		ew = ej
		goto w
	}
	fG = d5
	fH = d6
	fI = d7
	fJ = d8
	fK = d9
	fL = ea
	fM = eb
	fN = ec
	fO = ed
	fP = ee
	fQ = ef
	fR = eg
	fS = eh
	fT = ei
	fU = ej
cp:
	o7 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < o7 {
		ek = fG
		el = fH
		em = fI
		en = fJ
		eo = fK
		ep = fL
		eq = fN
		er = fO
		es = fP
		fV = fQ
		et = fR
		eu = fS
		ev = fT
		ew = fU
		goto w
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = o8
	if o8 != 0 {
		ek = fG
		el = fH
		em = fI
		en = fJ
		eo = fK
		ep = fL
		eq = fN
		er = fO
		es = fP
		fV = fQ
		et = fR
		eu = fS
		ev = fT
		ew = fU
		goto w
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
	ek = fG
	el = fH
	em = fI
	en = fJ
	eo = fK
	ep = fL
	eq = fN
	er = fO
	es = fP
	fV = fQ
	et = fR
	eu = fS
	ev = fT
	ew = fU
w:
	o9 = m.G1
	Fn8325(m, o9+70593, fV, o9+2515)
	a = m.M
	ha = 0
	if eq == ha {
		ba = ek
		bb = el
		bc = em
		bd = en
		be = eo
		bf = ep
		bg = ha
		bh = er
		bi = es
		bj = et
		bk = eu
		bl = ev
		bm = ew
		goto x
	}
	ex = ek
	ey = el
	ez = em
	eA = en
	eB = eo
	eC = ep
	eD = eq
	eE = ha
	eF = er
	eG = es
	eH = et
	eI = eu
	eJ = ev
	eK = ew
Z:
	pa = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < pa {
		ba = ex
		bb = ey
		bc = ez
		bd = eA
		be = eB
		bf = eC
		bg = eE
		bh = eF
		bi = eG
		bj = eH
		bk = eI
		bl = eJ
		bm = eK
		goto x
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = pb
	if pb != 0 {
		ba = ex
		bb = ey
		bc = ez
		bd = eA
		be = eB
		bf = eC
		bg = eE
		bh = eF
		bi = eG
		bj = eH
		bk = eI
		bl = eJ
		bm = eK
		goto x
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	ba = ex
	bb = ey
	bc = ez
	bd = eA
	be = eB
	bf = eC
	bg = eE
	bh = eF
	bi = eG
	bj = eH
	bk = eI
	bl = eJ
	bm = eK
x:
	if bm == 0 {
		goto y
	}
	pc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pc {
		goto y
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pd
	if pd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
y:
	if bl == 0 {
		goto z
	}
	pe = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pe {
		goto z
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pf
	if pf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
z:
	if bi == 0 {
		goto A
	}
	pg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < pg {
		goto A
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ph
	if ph != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
A:
	if bk == 0 {
		goto B
	}
	pi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < pi {
		goto B
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = pj
	if pj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	if bj == 0 {
		goto C
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < pk {
		goto C
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = pl
	if pl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
C:
	if bh == 0 {
		bn = ba
		bo = bb
		bp = bc
		bq = bd
		br = be
		bs = bf
		eL = bg
		goto j
	}
	pm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < pm {
		bn = ba
		bo = bb
		bp = bc
		bq = bd
		br = be
		bs = bf
		eL = bg
		goto j
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = pn
	if pn != 0 {
		bn = ba
		bo = bb
		bp = bc
		bq = bd
		br = be
		bs = bf
		eL = bg
		goto j
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	bn = ba
	bo = bb
	bp = bc
	bq = bd
	br = be
	bs = bf
	eL = bg
j:
	po = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < po {
		goto aa
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = pp
	if pp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aa:
	pq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pq {
		goto ab
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = pr
	if pr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ab:
	ps = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ps {
		goto ac
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = pt
	if pt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ac:
	pu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pu {
		goto ad
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pv
	if pv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ad:
	pw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < pw {
		goto ae
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = px
	if px != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ae:
	py = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < py {
		goto af
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = pz
	if pz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
af:
	m.G0 = b + 160
	return eL
b:
	if ab == 0 {
		b8 = U
		b9 = V
		ca = W
		cb = X
		cc = Y
		cd = Z
		ce = aa
		cf = ac
		cg = ad
		ch = ae
		ci = af
		cj = ag
		ck = ah
		cl = ai
		cm = aj
		cn = ak
		co = al
		cp = am
		goto i
	}
	cY = U
	cZ = V
	c0 = W
	c1 = X
	c2 = Y
	c3 = Z
	c4 = aa
	c5 = ab
	c6 = ac
	c7 = ad
	c8 = ae
	c9 = af
	da = ag
	db = ah
	dc = ai
	dd = aj
	de = ak
	df = al
	dg = am
	goto W
a:
	oG = m.G1
	Fn8325(m, oG+70593, u, oG+2515)
	a = m.M
	ex = o
	ey = p
	ez = q
	eA = r
	eB = s
	eC = t
	eD = v
	eE = 0
	eF = w
	eG = x
	eH = y
	eI = z
	eJ = A
	eK = B
	goto Z
ag:
	fo = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = l32
	t = l33
	u = oC
	v = oD
	w = oE
	x = fo
	y = oF
	z = fo
	A = fo
	B = fo
	goto a
D:
	oC = g7
	oD = g8
	oE = g9
	oF = 0
	goto ag
ah:
	fn = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = ox
	t = l33
	u = oy
	v = oz
	w = oA
	x = fn
	y = fn
	z = fn
	A = fn
	B = oB
	goto a
ai:
	ox = l32
	oy = 1441
	oz = ow
	oA = hC
	oB = j
	goto ah
aj:
	aS = 0
	fp = l4
	fq = l5
	fr = l14
	fs = l15
	ft = l32
	fu = l33
	fv = aS
	fw = ov
	fx = aS
	fy = C
	fz = aS
	fA = aS
	fB = 1443
	fC = aS
	fD = aS
	fE = aS
	fF = j
	goto co
k:
	os = *(*int32)(unsafe.Add(a, uint32(b1)))
	ul = m.G5
	if os <= 1073741823 {
		goto cq
	}
	aT = l4
	aU = bW
	aV = bX
	aW = bY
	aX = bZ
	aY = b0
	aZ = 0
	a0 = ul
	a1 = 0
	a2 = b2
	a3 = b3
	a4 = O
	a5 = b4
	a6 = O
	a7 = b5
	a8 = b6
	a9 = b7
	goto g
d:
	bW = bK
	bX = bL
	bY = bM
	bZ = bN
	b0 = bO
	b1 = bP
	b2 = bQ
	b3 = 0
	O = bR
	b4 = bS
	b5 = bT
	b6 = bU
	b7 = bV
	goto k
ak:
	g6 = 0
	bK = l5
	bL = l14
	bM = l15
	bN = l32
	bO = l33
	bP = l32
	bQ = g6
	bR = g6
	bS = h8
	bT = g6
	bU = or
	bV = j
	goto d
al:
	or = 0
	goto ak
am:
	g5 = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = c
	t = om
	u = on
	v = oo
	w = op
	x = g5
	y = g5
	z = g5
	A = oq
	B = d
	goto a
an:
	om = l33
	on = 1451
	oo = ol
	op = ir
	oq = k
	goto am
ao:
	cX = 0
	dP = l4
	dQ = l5
	dR = l14
	dS = l15
	dT = c
	dU = l33
	dV = cX
	dW = ok
	dX = cX
	dY = D
	dZ = cX
	d0 = 1453
	d1 = cX
	d2 = cX
	d3 = k
	d4 = d
	goto Y
ap:
	oj = 0
	bK = l5
	bL = l14
	bM = l15
	bN = c
	bO = l33
	bP = l33
	bQ = oj
	bR = oi
	bS = iX
	bT = oj
	bU = k
	bV = d
	goto d
aq:
	oi = 0
	goto ap
ar:
	o = l4
	p = l5
	q = l14
	r = l15
	s = c
	t = e
	u = 1471
	v = g4
	w = jE
	x = g4
	y = 0
	z = aA
	A = f
	B = d
	goto a
as:
	bJ = 0
	cY = l4
	cZ = l5
	c0 = l14
	c1 = l15
	c2 = c
	c3 = e
	c4 = bJ
	c5 = E
	c6 = g3
	c7 = bJ
	c8 = bJ
	c9 = bJ
	da = bJ
	db = g3
	dc = 1473
	dd = bJ
	de = aA
	df = f
	dg = d
	goto W
l:
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
	o = l4
	p = l5
	q = fb
	r = fc
	s = fd
	t = fe
	u = ff
	v = fg
	w = 0
	x = fh
	y = fi
	z = fj
	A = fk
	B = fl
	goto a
ca:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an == 0 {
		hi = m.G1
		Fn8325(m, hi+70593, 1435, hi+2515)
		a = m.M
		bn = l4
		bo = l5
		bp = l14
		bq = l15
		br = l32
		bs = l33
		eL = 0
		goto j
	}
	pH = m.G5
	if an == pH {
		goto P
	}
	hj = 1437
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[239])))
	P = Fn8299(m, pJ)
	a = m.M
	if P == 0 {
		g7 = hj
		g8 = an
		g9 = 0
		goto D
	}
	pK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	pL = m.G12
	if pK == pL {
		goto cr
	}
	eM = 0
	bt = P
	ho = b + 4
	hp = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b))) = eM
	fY = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pN
	ao = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[242])))
	if ao == 0 {
		hw = eM
		hx = bt
		goto ct
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hq {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = hq + 1
cu:
	cq = m.Env.PyObject_Vectorcall(m, bt, ho, hp, ao)
	a = m.M
	Fn8281(m, eM)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hr {
		goto at
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hs
	if hs != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
at:
	ht = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ht {
		goto au
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hu
	if hu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
au:
	if cq != 0 {
		goto cv
	}
	hv = 0
	hw = hv
	hx = hv
ct:
	I = 0
	U = l4
	V = l5
	W = l14
	X = l15
	Y = l32
	Z = l33
	aa = I
	ab = hw
	ac = an
	ad = hx
	ae = I
	af = I
	ag = I
	ah = I
	ai = 1437
	aj = I
	ak = I
	al = I
	am = I
	goto b
cr:
	fW = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < hk {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = hk + 1
cw:
	hl = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < hl {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = hl + 1
cx:
	hm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hm {
		goto av
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hn
	if hn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	eM = fX
	bt = fW
	ho = b
	hp = 2
	goto cs
cv:
	fZ = 0
	Fn8359(m, cq, fZ, fZ)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hy {
		g7 = hj
		g8 = an
		g9 = fZ
		goto D
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hz
	ap = 0
	hA = 1437
	if hz == ap {
		fa = cq
		fb = l14
		fc = l15
		fd = l32
		fe = l33
		ff = hA
		fg = an
		fh = ap
		fi = ap
		fj = ap
		fk = ap
		fl = ap
		goto l
	}
	oC = hA
	oD = an
	oE = 0
	oF = ap
	goto ag
cb:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	pU = m.G5
	hC = 0
	if j == 0 {
		g7 = 1439
		g8 = pU
		g9 = hC
		goto D
	}
	hD = m.G5
	if j == hD {
		c = l32
		d = hD
		goto r
	}
	hE = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[225])))
	f0 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[226])))
	pW = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, pV, f0, pW)
	a = m.M
	if cr == 0 {
		goto cy
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hF {
		C = cr
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hF + 1
	C = cr
aw:
	hI = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[225])))
	f1 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[227])))
	p3 = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, p2, f1, p3)
	a = m.M
	if cs == 0 {
		goto cz
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hJ {
		aq = cs
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hJ + 1
	aq = cs
ax:
	p9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	qa = m.G12
	if p9 == qa {
		goto cA
	}
	hQ = -2147483646
	ar = 0
	hR = b | 4
	bu = C
cB:
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	f4 = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qb
	qc = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qc
	as = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[245])))
	if as == 0 {
		h1 = aq
		h2 = ar
		h3 = bu
		goto cC
	}
	hS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hS {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hS + 1
cD:
	eN = m.Env.PyObject_Vectorcall(m, bu, hR, hQ, as)
	a = m.M
	if ar == 0 {
		goto E
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hT {
		goto E
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hU
	if hU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	hV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hV {
		goto ay
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hW
	if hW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ay:
	hX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hX {
		goto az
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hY
	if hY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	hZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hZ {
		goto aA
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h0
	if h0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aA:
	if eN != 0 {
		goto cE
	}
	f5 = 0
	h1 = f5
	h2 = f5
	h3 = f5
cC:
	qd = m.G5
	at = 0
	U = l4
	V = l5
	W = l14
	X = l15
	Y = l32
	Z = l33
	aa = at
	ab = h1
	ac = qd
	ad = h2
	ae = at
	af = h3
	ag = at
	ah = at
	ai = 1441
	aj = at
	ak = at
	al = at
	am = j
	goto b
cy:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto cF
	}
	pX = m.G22
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = m.G5
	p0 = m.Env.PyErr_GivenExceptionMatches(m, hG, pY)
	a = m.M
	if p0 == 0 {
		ow = pZ
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	p1 = m.G5
	hH = Fn8328(m, f0)
	a = m.M
	if hH == 0 {
		ow = p1
		goto ai
	}
	C = hH
	goto aw
cz:
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto cG
	}
	p4 = m.G22
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.G5
	p7 = m.Env.PyErr_GivenExceptionMatches(m, hK, p5)
	a = m.M
	if p7 == 0 {
		ov = p6
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	p8 = m.G5
	hL = Fn8328(m, f1)
	a = m.M
	if hL == 0 {
		ov = p8
		goto aj
	}
	aq = hL
	goto ax
cA:
	f2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < hM {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = hM + 1
cH:
	hN = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < hN {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = hN + 1
cI:
	hO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hO {
		goto aB
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hP
	if hP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	hQ = 3
	ar = f3
	hR = b
	bu = f2
	goto cB
cE:
	h4 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < h4 {
		goto aC
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = h5
	if h5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
aC:
	h6 = *(*int32)(unsafe.Add(a, uint32(l32)))
	if 1073741823 < h6 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l32))) = h6 + 1
cJ:
	h7 = 0
	h8 = 1446
	qe = m.G5
	h9 = Fn8502(m, l32, qe)
	a = m.M
	if h9 < h7 {
		or = h7
		goto ak
	}
	if h9 != 0 {
		ik = 0
		goto aD
	}
	ia = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[225])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[246])))
	qg = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, qf, f6, qg)
	a = m.M
	if ct == 0 {
		goto cK
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ib {
		au = ct
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ib + 1
	au = ct
aE:
	ie = 0
	ig = Fn8502(m, l32, au)
	a = m.M
	if ie <= ig {
		goto cL
	}
	ih = 0
	bK = l5
	bL = l14
	bM = l15
	bN = l32
	bO = l33
	bP = l32
	bQ = au
	bR = ih
	bS = h8
	bT = ih
	bU = ie
	bV = j
	goto d
aD:
	il = *(*int32)(unsafe.Add(a, uint32(l32)))
	if 1073741823 < il {
		goto aF
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(l32))) = im
	if im != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l32)
	a = m.M
aF:
	if ik != 0 {
		c = l32
		d = j
		goto r
	}
	in = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < in {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = in + 1
cM:
	io = *(*int32)(unsafe.Add(a, uint32(l32)))
	if 1073741823 < io {
		goto aG
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l32))) = ip
	if ip != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l32)
	a = m.M
aG:
	c = j
	d = j
	goto r
cK:
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic == 0 {
		goto cN
	}
	qh = m.G22
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_GivenExceptionMatches(m, ic, qi)
	a = m.M
	if qj == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	id = Fn8328(m, f6)
	a = m.M
	if id == 0 {
		goto al
	}
	au = id
	goto aE
cL:
	ii = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ii {
		goto aH
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ij
	if ij != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	ik = base.B2i32(ig == 0)
	goto aD
cd:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	qq = m.G5
	ir = 0
	if k == 0 {
		ox = c
		oy = 1449
		oz = qq
		oA = ir
		oB = d
		goto ah
	}
	is = m.G5
	if k == is {
		e = l33
		f = is
		goto s
	}
	it = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[225])))
	f7 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[226])))
	qs = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, qr, f7, qs)
	a = m.M
	if cu == 0 {
		goto cO
	}
	iu = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iu {
		D = cu
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = iu + 1
	D = cu
aI:
	ix = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[225])))
	f8 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[227])))
	qz = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, qy, f8, qz)
	a = m.M
	if cv == 0 {
		goto cP
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iy {
		av = cv
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = iy + 1
	av = cv
aJ:
	qF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	qG = m.G12
	if qF == qG {
		goto cQ
	}
	iF = -2147483646
	iG = b | 4
	aw = 0
	bv = D
cR:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	gb = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qI
	ax = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[245])))
	if ax == 0 {
		iQ = av
		iR = aw
		iS = bv
		goto cS
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iH {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = iH + 1
cT:
	eO = m.Env.PyObject_Vectorcall(m, bv, iG, iF, ax)
	a = m.M
	if aw == 0 {
		goto F
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iI {
		goto F
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iJ
	if iJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
F:
	iK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iK {
		goto aK
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iL
	if iL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aK:
	iM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iM {
		goto aL
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iN
	if iN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	iO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iO {
		goto aM
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iP
	if iP != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aM:
	if eO != 0 {
		goto cU
	}
	gc = 0
	iQ = gc
	iR = gc
	iS = gc
cS:
	qJ = m.G5
	bw = 0
	U = l4
	V = l5
	W = l14
	X = l15
	Y = c
	Z = l33
	aa = bw
	ab = iQ
	ac = qJ
	ad = bw
	ae = bw
	af = iR
	ag = iS
	ah = bw
	ai = 1451
	aj = bw
	ak = bw
	al = k
	am = d
	goto b
cO:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto cV
	}
	qt = m.G22
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.G5
	qw = m.Env.PyErr_GivenExceptionMatches(m, iv, qu)
	a = m.M
	if qw == 0 {
		ol = qv
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	qx = m.G5
	iw = Fn8328(m, f7)
	a = m.M
	if iw == 0 {
		ol = qx
		goto an
	}
	D = iw
	goto aI
cP:
	iz = m.Env.PyErr_Occurred(m)
	a = m.M
	if iz == 0 {
		goto cW
	}
	qA = m.G22
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = m.G5
	qD = m.Env.PyErr_GivenExceptionMatches(m, iz, qB)
	a = m.M
	if qD == 0 {
		ok = qC
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	qE = m.G5
	iA = Fn8328(m, f8)
	a = m.M
	if iA == 0 {
		ok = qE
		goto ao
	}
	av = iA
	goto aJ
cQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(D)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < iB {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = iB + 1
cX:
	iC = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < iC {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = iC + 1
cY:
	iD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iD {
		goto aN
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iE
	if iE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	iF = 3
	iG = b
	aw = ga
	bv = f9
	goto cR
cU:
	iT = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < iT {
		goto aO
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = iU
	if iU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
aO:
	iV = *(*int32)(unsafe.Add(a, uint32(l33)))
	if 1073741823 < iV {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(l33))) = iV + 1
cZ:
	iW = 0
	iX = 1456
	qK = m.G5
	iY = Fn8502(m, l33, qK)
	a = m.M
	if iY < iW {
		oi = iW
		goto ap
	}
	if iY != 0 {
		i8 = 0
		goto aP
	}
	iZ = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[225])))
	gd = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[246])))
	qM = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, qL, gd, qM)
	a = m.M
	if cw == 0 {
		goto c0
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < i0 {
		ay = cw
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = i0 + 1
	ay = cw
aQ:
	i3 = 0
	i4 = Fn8502(m, l33, ay)
	a = m.M
	if i3 <= i4 {
		goto c1
	}
	i5 = 0
	bW = l5
	bX = l14
	bY = l15
	bZ = c
	b0 = l33
	b1 = l33
	b2 = i5
	b3 = ay
	O = i3
	b4 = iX
	b5 = i5
	b6 = k
	b7 = d
	goto k
aP:
	i9 = *(*int32)(unsafe.Add(a, uint32(l33)))
	if 1073741823 < i9 {
		goto aR
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(l33))) = ja
	if ja != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l33)
	a = m.M
aR:
	if i8 != 0 {
		e = l33
		f = k
		goto s
	}
	jb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jb {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jb + 1
c2:
	jc = *(*int32)(unsafe.Add(a, uint32(l33)))
	if 1073741823 < jc {
		goto aS
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(l33))) = jd
	if jd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, l33)
	a = m.M
aS:
	e = k
	f = k
	goto s
c0:
	i1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i1 == 0 {
		goto c3
	}
	qN = m.G22
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = m.Env.PyErr_GivenExceptionMatches(m, i1, qO)
	a = m.M
	if qP == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	i2 = Fn8328(m, gd)
	a = m.M
	if i2 == 0 {
		goto aq
	}
	ay = i2
	goto aQ
c1:
	i6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i6 {
		goto aT
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i7
	if i7 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aT:
	i8 = base.B2i32(i4 == 0)
	goto aP
cf:
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	qV = m.G5
	jf = 0
	if bx == 0 {
		om = e
		on = 1459
		oo = qV
		op = jf
		oq = f
		goto am
	}
	qW = m.G5
	if bx == qW {
		goto Q
	}
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[239])))
	qZ = m.G5
	Q = Fn8299(m, qY)
	a = m.M
	if Q == 0 {
		jz = qZ
		jA = jf
		goto aU
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	q1 = m.G12
	if q0 == q1 {
		goto c4
	}
	by = Q
	jk = b + 4
	jl = -2147483647
	eP = 0
c5:
	*(*int32)(unsafe.Add(a, uint32(b))) = eP
	gg = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q2
	q3 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q3
	az = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[242])))
	if az == 0 {
		js = by
		jt = eP
		goto c6
	}
	jm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jm {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = jm + 1
c7:
	cx = m.Env.PyObject_Vectorcall(m, by, jk, jl, az)
	a = m.M
	Fn8281(m, eP)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jn {
		goto aV
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jo
	if jo != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aV:
	jp = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jp {
		goto aW
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jq
	if jq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aW:
	if cx != 0 {
		goto c8
	}
	jr = 0
	js = jr
	jt = jr
c6:
	q4 = m.G5
	cy = 0
	b8 = l4
	b9 = l5
	ca = l14
	cb = l15
	cc = c
	cd = e
	ce = cy
	cf = q4
	cg = js
	ch = cy
	ci = cy
	cj = jt
	ck = bx
	cl = 1461
	cm = cy
	cn = cy
	co = f
	cp = d
	goto i
aU:
	jB = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = c
	t = e
	u = 1461
	v = jz
	w = jA
	x = bx
	y = jB
	z = jB
	A = f
	B = d
	goto a
c4:
	ge = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < jg {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = jg + 1
c9:
	jh = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < jh {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = jh + 1
da:
	ji = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ji {
		goto aX
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jj
	if jj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aX:
	by = ge
	jk = b
	jl = 2
	eP = gf
	goto c5
c8:
	gh = 0
	Fn8359(m, cx, gh, gh)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(cx)))
	q5 = m.G5
	if 1073741823 < ju {
		jz = q5
		jA = gh
		goto aU
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jv
	jw = m.G5
	eQ = 0
	jx = 1461
	if jv == eQ {
		fa = cx
		fb = l14
		fc = l15
		fd = c
		fe = e
		ff = jx
		fg = jw
		fh = bx
		fi = eQ
		fj = eQ
		fk = f
		fl = d
		goto l
	}
	jy = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = c
	t = e
	u = jx
	v = jw
	w = jy
	x = bx
	y = eQ
	z = jy
	A = f
	B = d
	goto a
cg:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	jD = m.G5
	jE = 0
	if aA == 0 {
		jF = 0
		o = l4
		p = l5
		q = l14
		r = l15
		s = c
		t = e
		u = 1469
		v = jD
		w = jE
		x = jD
		y = jF
		z = jF
		A = f
		B = d
		goto a
	}
	jG = m.G5
	if aA == jG {
		h = jG
		g = l15
		goto f
	}
	jH = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[225])))
	gi = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[226])))
	rd = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, rc, gi, rd)
	a = m.M
	if cz == 0 {
		goto db
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jI {
		E = cz
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = jI + 1
	E = cz
aY:
	jL = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[225])))
	gj = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[227])))
	rk = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, rj, gj, rk)
	a = m.M
	if cA == 0 {
		goto dc
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jM {
		aB = cA
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jM + 1
	aB = cA
aZ:
	rq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	rr = m.G12
	if rq == rr {
		goto dd
	}
	bz = E
	jT = -2147483646
	aC = 0
	jU = b | 4
de:
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	gm = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rt
	aD = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[245])))
	if aD == 0 {
		j4 = bz
		j5 = aC
		j6 = aB
		goto df
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jV {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = jV + 1
dg:
	eR = m.Env.PyObject_Vectorcall(m, bz, jU, jT, aD)
	a = m.M
	if aC == 0 {
		goto G
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jW {
		goto G
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jX
	if jX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	jY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jY {
		goto a0
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jZ
	if jZ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a0:
	j0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j0 {
		goto a1
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j1
	if j1 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	j2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < j2 {
		goto a2
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = j3
	if j3 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a2:
	if eR != 0 {
		goto dh
	}
	gn = 0
	j4 = gn
	j5 = gn
	j6 = gn
df:
	eS = 0
	j7 = m.G5
	U = l4
	V = l5
	W = l14
	X = l15
	Y = c
	Z = e
	aa = eS
	ab = j4
	ac = j7
	ad = j5
	ae = eS
	af = eS
	ag = j6
	ah = j7
	ai = 1471
	aj = eS
	ak = aA
	al = f
	am = d
	goto b
db:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ == 0 {
		goto di
	}
	re = m.G22
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.G5
	rh = m.Env.PyErr_GivenExceptionMatches(m, jJ, rf)
	a = m.M
	if rh == 0 {
		g4 = rg
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	ri = m.G5
	jK = Fn8328(m, gi)
	a = m.M
	if jK == 0 {
		g4 = ri
		goto ar
	}
	E = jK
	goto aY
dc:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN == 0 {
		goto dj
	}
	rl = m.G22
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = m.G5
	ro = m.Env.PyErr_GivenExceptionMatches(m, jN, rm)
	a = m.M
	if ro == 0 {
		g3 = rn
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	rp = m.G5
	jO = Fn8328(m, gj)
	a = m.M
	if jO == 0 {
		g3 = rp
		goto as
	}
	aB = jO
	goto aZ
dd:
	gk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < jP {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = jP + 1
dk:
	jQ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < jQ {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = jQ + 1
dl:
	jR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jR {
		goto a3
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jS
	if jS != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a3:
	bz = gk
	jT = 3
	aC = gl
	jU = b
	goto de
dh:
	j8 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < j8 {
		goto a4
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = j9
	if j9 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
a4:
	ru = m.G17
	if aA != ru {
		h = aA
		g = l15
		goto f
	}
	rv = m.G18
	ka = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < ka {
		goto dm
	}
	rw = m.G18
	*(*int32)(unsafe.Add(a, uint32(rw))) = ka + 1
dm:
	kb = *(*int32)(unsafe.Add(a, uint32(l15)))
	rx = m.G18
	ry = m.G17
	if 1073741823 < kb {
		h = ry
		g = rx
		goto f
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(l15))) = kc
	rz = m.G18
	rA = m.G17
	if kc != 0 {
		h = rA
		g = rz
		goto f
	}
	m.Env.X_Py_Dealloc(m, l15)
	a = m.M
	rB = m.G18
	rC = m.G17
	h = rC
	g = rB
	goto f
ci:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	rI = m.G5
	ke = 0
	if aE != 0 {
		goto dn
	}
	eW = 1479
	eX = ke
	cC = rI
	eY = 0
H:
	o = l4
	p = l5
	q = l14
	r = g
	s = c
	t = e
	u = eW
	v = cC
	w = eX
	x = cC
	y = eY
	z = h
	A = f
	B = d
	goto a
dn:
	rJ = m.G5
	if aE == rJ {
		goto R
	}
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[239])))
	rM = m.G5
	kf = 1481
	R = Fn8299(m, rL)
	a = m.M
	if R == 0 {
		eW = kf
		eX = ke
		cC = rM
		eY = aE
		goto H
	}
	rN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	rO = m.G12
	if rN == rO {
		goto do
	}
	eT = 0
	kk = b + 4
	kl = -2147483647
	bA = R
dp:
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	gr = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rP
	rQ = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = rQ
	aF = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[242])))
	if aF == 0 {
		ks = eT
		kt = bA
		goto dq
	}
	km = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < km {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = km + 1
dr:
	cB = m.Env.PyObject_Vectorcall(m, bA, kk, kl, aF)
	a = m.M
	Fn8281(m, eT)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kn {
		goto a5
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ko
	if ko != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a5:
	kp = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < kp {
		goto a6
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = kq
	if kq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a6:
	if cB != 0 {
		goto ds
	}
	kr = 0
	ks = kr
	kt = kr
dq:
	eU = 0
	ku = m.G5
	U = l4
	V = l5
	W = l14
	X = g
	Y = c
	Z = e
	aa = eU
	ab = ks
	ac = ku
	ad = eU
	ae = eU
	af = kt
	ag = eU
	ah = ku
	ai = 1481
	aj = aE
	ak = h
	al = f
	am = d
	goto b
do:
	gp = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(R)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < kg {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = kg + 1
dt:
	kh = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < kh {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = kh + 1
du:
	ki = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ki {
		goto a7
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kj
	if kj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a7:
	eT = gq
	kk = b
	kl = 2
	bA = gp
	goto dp
ds:
	eV = 0
	Fn8359(m, cB, eV, eV)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(cB)))
	rR = m.G5
	if 1073741823 < kv {
		eW = kf
		eX = eV
		cC = rR
		eY = aE
		goto H
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kw
	kx = 1481
	gs = m.G5
	if kw == 0 {
		fa = cB
		fb = l14
		fc = g
		fd = c
		fe = e
		ff = kx
		fg = gs
		fh = gs
		fi = aE
		fj = h
		fk = f
		fl = d
		goto l
	}
	eW = kx
	eX = eV
	cC = gs
	eY = aE
	goto H
a8:
	o = l4
	p = l5
	q = l14
	r = g
	s = c
	t = e
	u = og
	v = e9
	w = oh
	x = e9
	y = e9
	z = h
	A = f
	B = d
	goto a
a9:
	og = 1484
	oh = 0
	e9 = of
	goto a8
I:
	dP = l4
	dQ = l5
	dR = l14
	dS = g
	dT = c
	dU = e
	dV = 0
	dW = cW
	dX = 0
	dY = l
	dZ = cW
	d0 = kN
	d1 = cW
	d2 = h
	d3 = f
	d4 = d
	goto Y
ba:
	gY = 0
	dh = l4
	di = l5
	dj = l14
	dk = g
	dl = c
	dm = e
	dn = gY
	do = e8
	dp = od
	dq = gY
	dr = gY
	ds = l
	dt = e8
	du = oe
	dv = e8
	dw = h
	dx = f
	dy = d
	goto X
bb:
	e8 = oc
	od = aH
	oe = 1488
	goto ba
m:
	sN = m.G18
	if l4 == sN {
		goto bc
	}
	sO = m.G17
	if l4 == sO {
		goto bc
	}
	sP = m.G5
	if l4 != sP {
		goto dv
	}
bc:
	sQ = m.G18
	lK = base.B2i32(l4 == sQ)
dw:
	if lK == 0 {
		goto c
	}
	lL = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[225])))
	gC = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[246])))
	sT = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, sS, gC, sT)
	a = m.M
	if cK == 0 {
		goto dx
	}
	lM = *(*int32)(unsafe.Add(a, uint32(cK)))
	if lM < 1073741824 {
		goto dy
	}
	if l4 != cK {
		goto J
	}
c:
	mk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < mk {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = mk + 1
dz:
	ml = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[225])))
	gH = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[246])))
	tp = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	cP = m.Env.X_PyDict_GetItem_KnownHash(m, to, gH, tp)
	a = m.M
	if cP == 0 {
		goto dA
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mm {
		aL = cP
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = mm + 1
	aL = cP
bd:
	mp = 0
	mq = Fn8502(m, l5, aL)
	a = m.M
	mr = 1501
	tv = m.G5
	if mp <= mq {
		goto dB
	}
	bW = l5
	bX = i
	bY = g
	bZ = c
	b0 = e
	b1 = l5
	b2 = mp
	b3 = aL
	O = tv
	b4 = mr
	b5 = h
	b6 = f
	b7 = d
	goto k
n:
	lF = *(*int32)(unsafe.Add(a, uint32(l36)))
	if 1073741823 < lF {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(l36))) = lF + 1
dC:
	lG = *(*int32)(unsafe.Add(a, uint32(l14)))
	if 1073741823 < lG {
		i = l36
		goto m
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(l14))) = lH
	if lH != 0 {
		i = l36
		goto m
	}
	m.Env.X_Py_Dealloc(m, l14)
	a = m.M
	i = l36
	goto m
be:
	og = 1491
	oh = lD
	e9 = lE
	goto a8
bf:
	lD = 0
	lE = lC
	goto be
h:
	i = l14
	goto m
cj:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA == 0 {
		goto dD
	}
	rV = m.G22
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = m.G5
	rY = m.Env.PyErr_GivenExceptionMatches(m, kA, rW)
	a = m.M
	if rY == 0 {
		of = rX
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	rZ = m.G5
	kB = Fn8328(m, gt)
	a = m.M
	if kB == 0 {
		of = rZ
		goto a9
	}
	l = kB
	goto S
cm:
	kR = m.G5
	si = Fn8341(m, F, kR, b)
	a = m.M
	kS = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+60)) = uint8(kS)
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	if bB != 0 {
		goto dE
	}
	gZ = F
	cV = kR
	g0 = kS
	g1 = 1487
	goto V
t:
	kN = 1487
	kO = m.G1
	Fn8325(m, kO+34621, kN, kO+2515)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(cG)))
	sf = m.G5
	if 1073741823 < kP {
		cW = sf
		goto I
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kQ
	sg = m.G5
	if kQ != 0 {
		cW = sg
		goto I
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	sh = m.G5
	cW = sh
	goto I
T:
	r2 = *(*int32)(unsafe.Add(a, uint32(eZ)+152))
	kG = m.T0[r2].(func(*base.Module, int32, int32) int32)(m, eZ, 0)
	a = m.M
	if kG != 0 {
		aG = kG
		goto ck
	}
	kH = m.G5
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < kI {
		cG = kH
		goto t
	}
	kJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kI + 1
	cG = kJ
	goto t
dE:
	kT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kT {
		goto bg
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kU
	if kU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bg:
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[251])))
	sl = m.G5
	S = m.Env.PyUnicode_Join(m, sk, bB)
	a = m.M
	if S == 0 {
		e8 = sl
		od = bB
		oe = 1487
		goto ba
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kV {
		goto bh
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kW
	if kW != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bh:
	kX = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sn
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	kY = *(*int32)(unsafe.Add(a, uint32(S)+16))
	so = *(*int32)(unsafe.Add(a, uint32(S)+8))
	sp = m.G5
	aH = Fn8517(m, b+148, so+123, kY<<25>>31+int32(uint32(kY)>>2)&7)
	a = m.M
	if aH == 0 {
		gZ = S
		cV = sp
		g0 = 0
		g1 = 1485
		goto V
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kZ {
		goto bi
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = k0
	if k0 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bi:
	k1 = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[225])))
	gv = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[227])))
	sr = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, sq, gv, sr)
	a = m.M
	if cH == 0 {
		goto dF
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k2 {
		aI = cH
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = k2 + 1
	aI = cH
bj:
	sx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	sy = m.G12
	if sx == sy {
		goto dG
	}
	k9 = b | 4
	aJ = 0
	bC = l
	la = -2147483646
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	lb = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sz
	aK = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[245])))
	if aK == 0 {
		ln = aI
		lo = aH
		lp = aJ
		lq = bC
		goto dI
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lc {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = lc + 1
dJ:
	e0 = m.Env.PyObject_Vectorcall(m, bC, k9, la, aK)
	a = m.M
	if aJ == 0 {
		goto K
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ld {
		goto K
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = le
	if le != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	lf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lf {
		goto bk
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lg
	if lg != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bk:
	lh = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lh {
		goto bl
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = li
	if li != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bl:
	lj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lj {
		goto bm
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lk
	if lk != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bm:
	ll = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ll {
		goto bn
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = lm
	if lm != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bn:
	if e0 != 0 {
		goto dK
	}
	e1 = 0
	ln = e1
	lo = e1
	lp = e1
	lq = e1
dI:
	lr = 0
	gy = m.G5
	U = l4
	V = l5
	W = l14
	X = g
	Y = c
	Z = e
	aa = lr
	ab = ln
	ac = gy
	ad = lo
	ae = lr
	af = lp
	ag = lq
	ah = gy
	ai = 1484
	aj = gy
	ak = h
	al = f
	am = d
	goto b
dF:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 == 0 {
		goto dL
	}
	ss = m.G22
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.G5
	sv = m.Env.PyErr_GivenExceptionMatches(m, k3, st)
	a = m.M
	if sv == 0 {
		oc = su
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	sw = m.G5
	k4 = Fn8328(m, gv)
	a = m.M
	if k4 == 0 {
		oc = sw
		goto bb
	}
	aI = k4
	goto bj
dG:
	gw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < k5 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = k5 + 1
dM:
	k6 = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < k6 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = k6 + 1
dN:
	k7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < k7 {
		goto bo
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = k8
	if k8 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bo:
	k9 = b
	aJ = gx
	bC = gw
	la = 3
	goto dH
dK:
	ls = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ls {
		goto bp
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = lt
	if lt != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
bp:
	sA = m.G18
	if l14 == sA {
		goto bq
	}
	sB = m.G17
	if l14 == sB {
		goto bq
	}
	sC = m.G5
	if l14 != sC {
		goto dO
	}
bq:
	sD = m.G18
	lw = base.B2i32(l14 == sD)
dP:
	if lw == 0 {
		goto n
	}
	lx = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[225])))
	gz = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[246])))
	sG = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, sF, gz, sG)
	a = m.M
	if cI == 0 {
		goto dQ
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cI)))
	if ly < 1073741824 {
		goto dR
	}
	if l14 == cI {
		goto n
	}
	goto h
dO:
	lu = 0
	lv = m.Env.PyObject_IsTrue(m, l14)
	a = m.M
	sE = m.G5
	if lv < lu {
		lD = lu
		lE = sE
		goto be
	}
	lw = lv
	goto dP
br:
	if 1073741823 < gB {
		goto bs
	}
	lB = gB + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lB
	if lB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	if l14 == cJ {
		goto n
	}
	goto h
dQ:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto dS
	}
	sH = m.G22
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.G5
	sK = m.Env.PyErr_GivenExceptionMatches(m, lA, sI)
	a = m.M
	if sK == 0 {
		lC = sJ
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	sL = m.G5
	gA = Fn8328(m, gz)
	a = m.M
	if gA == 0 {
		lC = sL
		goto bf
	}
	sM = *(*int32)(unsafe.Add(a, uint32(gA)))
	cJ = gA
	gB = sM
	goto br
dR:
	lz = ly + 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lz
	cJ = cI
	gB = lz
	goto br
bs:
	if l14 == cJ {
		goto n
	}
	goto h
e:
	o = l4
	p = l5
	q = i
	r = g
	s = c
	t = e
	u = bH
	v = T
	w = bI
	x = T
	y = T
	z = h
	A = f
	B = d
	goto a
dv:
	lI = 0
	lJ = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	sR = m.G5
	if lI <= lJ {
		lK = lJ
		goto dw
	}
	bH = 1495
	bI = lI
	T = sR
	goto e
bt:
	bH = 1496
	bI = 0
	T = ob
	goto e
bu:
	bH = 1497
	bI = 0
	T = oa
	goto e
bv:
	bK = l5
	bL = i
	bM = g
	bN = c
	bO = e
	bP = G
	bQ = 0
	bR = n9
	bS = 1497
	bT = h
	bU = f
	bV = d
	goto d
J:
	lQ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[225])))
	gF = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[254])))
	s1 = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, s0, gF, s1)
	a = m.M
	if cM == 0 {
		goto dT
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lR {
		G = cM
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = lR + 1
	G = cM
bw:
	lU = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[225])))
	gG = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[255])))
	s8 = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, s7, gG, s8)
	a = m.M
	if cN == 0 {
		goto dU
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lV {
		J = cN
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = lV + 1
	J = cN
bx:
	te = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(te)+87)))
	if tf&16 != 0 {
		goto by
	}
	tg = m.Env.PyObject_IsInstance(m, l4, G)
	a = m.M
	if tg != 0 {
		goto by
	}
	th = m.Env.PyObject_IsInstance(m, l4, J)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lY {
		goto bz
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lZ
	if lZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bz:
	ma = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ma {
		goto bA
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mb
	if mb != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bA:
	if th != 0 {
		goto c
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tj
	tk = m.G15
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	cO = Fn8310(m, tl, b+4, -2147483647, e2)
	a = m.M
	tm = m.G5
	mc = 1499
	if cO == e2 {
		bH = mc
		bI = e2
		T = tm
		goto e
	}
	e3 = 0
	Fn8359(m, cO, e3, e3)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(cO)))
	tn = m.G5
	if 1073741823 < md {
		bH = mc
		bI = e3
		T = tn
		goto e
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = me
	mf = 1499
	e4 = m.G5
	if me == 0 {
		fa = cO
		fb = i
		fc = g
		fd = c
		fe = e
		ff = mf
		fg = e4
		fh = e4
		fi = e4
		fj = h
		fk = f
		fl = d
		goto l
	}
	bH = mf
	bI = e3
	T = e4
	goto e
bB:
	if 1073741823 < gE {
		goto bC
	}
	lP = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lP
	if lP != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	if l4 != cL {
		goto J
	}
	goto c
dx:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO == 0 {
		goto dV
	}
	sU = m.G22
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = m.G5
	sX = m.Env.PyErr_GivenExceptionMatches(m, lO, sV)
	a = m.M
	if sX == 0 {
		ob = sW
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dV:
	sY = m.G5
	gD = Fn8328(m, gC)
	a = m.M
	if gD == 0 {
		ob = sY
		goto bt
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(gD)))
	cL = gD
	gE = sZ
	goto bB
dy:
	lN = lM + 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lN
	cL = cK
	gE = lN
	goto bB
bC:
	if l4 == cL {
		goto c
	}
	goto J
dT:
	lS = m.Env.PyErr_Occurred(m)
	a = m.M
	if lS == 0 {
		goto dW
	}
	s2 = m.G22
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = m.G5
	s5 = m.Env.PyErr_GivenExceptionMatches(m, lS, s3)
	a = m.M
	if s5 == 0 {
		oa = s4
		goto bu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	s6 = m.G5
	lT = Fn8328(m, gF)
	a = m.M
	if lT == 0 {
		oa = s6
		goto bu
	}
	G = lT
	goto bw
dU:
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW == 0 {
		goto dX
	}
	s9 = m.G22
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.G5
	tc = m.Env.PyErr_GivenExceptionMatches(m, lW, ta)
	a = m.M
	if tc == 0 {
		n9 = tb
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	td = m.G5
	lX = Fn8328(m, gG)
	a = m.M
	if lX == 0 {
		n9 = td
		goto bv
	}
	J = lX
	goto bx
by:
	mg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mg {
		goto bD
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mh
	if mh != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bD:
	mi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mi {
		goto c
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mj
	if mj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
bE:
	bK = l5
	bL = i
	bM = g
	bN = c
	bO = e
	bP = l5
	bQ = n6
	bR = n7
	bS = n8
	bT = h
	bU = f
	bV = d
	goto d
bF:
	n6 = 0
	n7 = n5
	n8 = 1501
	goto bE
dA:
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn == 0 {
		goto dY
	}
	tq = m.G22
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = m.G5
	tt = m.Env.PyErr_GivenExceptionMatches(m, mn, tr)
	a = m.M
	if tt == 0 {
		n5 = ts
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dY:
	tu = m.G5
	mo = Fn8328(m, gH)
	a = m.M
	if mo == 0 {
		n5 = tu
		goto bF
	}
	aL = mo
	goto bd
dB:
	ms = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ms {
		goto bG
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mt
	if mt != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bG:
	if mq != 0 {
		goto dZ
	}
	mu = 0
	mv = m.G5
	mw = Fn8502(m, l5, mv)
	a = m.M
	if mw < mu {
		n6 = mu
		n7 = mv
		n8 = mr
		goto bE
	}
	mx = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < mx {
		goto bH
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = my
	if my != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
bH:
	if mw != 0 {
		goto o
	}
	n = l5
p:
	mE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < mE {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = mE + 1
d0:
	mF = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[225])))
	gI = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[246])))
	tz = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	cQ = m.Env.X_PyDict_GetItem_KnownHash(m, ty, gI, tz)
	a = m.M
	if cQ == 0 {
		goto d1
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < mG {
		aM = cQ
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = mG + 1
	aM = cQ
bI:
	mJ = 0
	mK = Fn8502(m, l4, aM)
	a = m.M
	mL = 1504
	tF = m.G5
	if mJ <= mK {
		goto d2
	}
	bW = n
	bX = i
	bY = g
	bZ = c
	b0 = e
	b1 = l4
	b2 = mJ
	b3 = aM
	O = tF
	b4 = mL
	b5 = h
	b6 = f
	b7 = d
	goto k
o:
	tw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(tw)+87)))
	if tx&16 != 0 {
		goto d3
	}
	n = l5
	goto p
dZ:
	mz = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < mz {
		goto o
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = mA
	if mA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	goto o
d3:
	mB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < mB {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = mB + 1
d4:
	mC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < mC {
		n = l2
		goto p
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = mD
	if mD != 0 {
		n = l2
		goto p
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	n = l2
	goto p
bJ:
	bK = n
	bL = i
	bM = g
	bN = c
	bO = e
	bP = l4
	bQ = n2
	bR = n3
	bS = n4
	bT = h
	bU = f
	bV = d
	goto d
bK:
	n2 = 0
	n3 = n1
	n4 = 1504
	goto bJ
d1:
	mH = m.Env.PyErr_Occurred(m)
	a = m.M
	if mH == 0 {
		goto d5
	}
	tA = m.G22
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = m.G5
	tD = m.Env.PyErr_GivenExceptionMatches(m, mH, tB)
	a = m.M
	if tD == 0 {
		n1 = tC
		goto bK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	tE = m.G5
	mI = Fn8328(m, gI)
	a = m.M
	if mI == 0 {
		n1 = tE
		goto bK
	}
	aM = mI
	goto bI
d2:
	mM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < mM {
		goto bL
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mN
	if mN != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bL:
	if mK != 0 {
		goto d6
	}
	mO = 0
	mP = m.G5
	mQ = Fn8502(m, l4, mP)
	a = m.M
	if mQ < mO {
		n2 = mO
		n3 = mP
		n4 = mL
		goto bJ
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < mR {
		goto bM
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = mS
	if mS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
bM:
	if mQ != 0 {
		goto q
	}
	K = l4
L:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[257])))
	tI = m.Env.PyDict_Pop(m, l36, tH, b)
	a = m.M
	if tI != 0 {
		goto d7
	}
	tJ = m.G5
	mY = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if 1073741823 < mY {
		goto d8
	}
	tK = m.G5
	*(*int32)(unsafe.Add(a, uint32(tK))) = mY + 1
d8:
	tL = m.G5
	bF = tL
bN:
	nt = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[225])))
	gP = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[258])))
	t7 = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, t6, gP, t7)
	a = m.M
	if cT == 0 {
		goto d9
	}
	nu = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nu {
		L = cT
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = nu + 1
	L = cT
bO:
	ud = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[259])))
	ue = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ny = *(*int32)(unsafe.Add(a, uint32(ue)+72))
	if ny == 0 {
		goto ea
	}
	uf = m.T0[ny].(func(*base.Module, int32, int32) int32)(m, L, nx)
	a = m.M
	N = uf
eb:
	gQ = m.G5
	if N != 0 {
		goto ec
	}
	gR = 0
	dh = K
	di = n
	dj = i
	dk = g
	dl = c
	dm = e
	dn = gR
	do = gQ
	dp = L
	dq = bF
	dr = gR
	ds = gR
	dt = gQ
	du = 1515
	dv = gQ
	dw = h
	dx = f
	dy = d
	goto X
q:
	mV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < mV {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = mV + 1
ed:
	mW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < mW {
		K = l2
		goto L
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = mX
	if mX != 0 {
		K = l2
		goto L
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	K = l2
	goto L
d6:
	mT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < mT {
		goto q
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = mU
	if mU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	goto q
M:
	o = K
	p = n
	q = i
	r = g
	s = c
	t = e
	u = gW
	v = cU
	w = gX
	x = cU
	y = cU
	z = h
	A = f
	B = d
	goto a
bP:
	gW = 1509
	gX = bD
	cU = n0
	goto M
bQ:
	fG = K
	fH = n
	fI = i
	fJ = g
	fK = c
	fL = e
	fM = H
	fN = e7
	fO = bD
	fP = e7
	fQ = 1511
	fR = e7
	fS = h
	fT = f
	fU = d
	goto cp
bR:
	U = K
	V = n
	W = i
	X = g
	Y = c
	Z = e
	aa = nT
	ab = nU
	ac = e6
	ad = nV
	ae = nW
	af = nX
	ag = nY
	ah = e6
	ai = nZ
	aj = e6
	ak = h
	al = f
	am = d
	goto b
d7:
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	tM = m.G5
	if bD == 0 {
		gW = 1507
		gX = 0
		cU = tM
		goto M
	}
	mZ = m.G5
	if bD == mZ {
		bF = mZ
		goto bN
	}
	m0 = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[225])))
	gJ = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[226])))
	tO = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	cR = m.Env.X_PyDict_GetItem_KnownHash(m, tN, gJ, tO)
	a = m.M
	if cR == 0 {
		goto ee
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < m1 {
		H = cR
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = m1 + 1
	H = cR
bS:
	m4 = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[225])))
	gK = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[227])))
	tV = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, tU, gK, tV)
	a = m.M
	if cS == 0 {
		goto ef
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < m5 {
		aN = cS
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = m5 + 1
	aN = cS
bT:
	t1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	t2 = m.G12
	if t1 == t2 {
		goto eg
	}
	nc = -2147483646
	bE = H
	nd = b | 4
	aO = 0
eh:
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	gN = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t3
	t4 = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t4
	aP = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[245])))
	if aP == 0 {
		nn = bE
		no = aN
		np = aO
		goto ei
	}
	ne = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ne {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ne + 1
ej:
	e5 = m.Env.PyObject_Vectorcall(m, bE, nd, nc, aP)
	a = m.M
	if aO == 0 {
		goto N
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nf {
		goto N
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ng
	if ng != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	nh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nh {
		goto bU
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ni
	if ni != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bU:
	nj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nj {
		goto bV
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nk
	if nk != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bV:
	nl = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nl {
		goto bW
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nm
	if nm != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bW:
	if e5 != 0 {
		goto ek
	}
	gO = 0
	nn = gO
	no = gO
	np = gO
ei:
	t5 = m.G5
	nq = 0
	nT = nn
	nU = no
	nV = nq
	nW = bD
	nX = nq
	nY = np
	nZ = 1509
	e6 = t5
	goto bR
ee:
	m2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m2 == 0 {
		goto el
	}
	tP = m.G22
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	tR = m.G5
	tS = m.Env.PyErr_GivenExceptionMatches(m, m2, tQ)
	a = m.M
	if tS == 0 {
		n0 = tR
		goto bP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
el:
	tT = m.G5
	m3 = Fn8328(m, gJ)
	a = m.M
	if m3 == 0 {
		n0 = tT
		goto bP
	}
	H = m3
	goto bS
ef:
	m6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m6 == 0 {
		goto em
	}
	tW = m.G22
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.G5
	tZ = m.Env.PyErr_GivenExceptionMatches(m, m6, tX)
	a = m.M
	if tZ == 0 {
		e7 = tY
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
em:
	t0 = m.G5
	m7 = Fn8328(m, gK)
	a = m.M
	if m7 == 0 {
		e7 = t0
		goto bQ
	}
	aN = m7
	goto bT
eg:
	gL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < m8 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = m8 + 1
en:
	m9 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < m9 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = m9 + 1
eo:
	na = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < na {
		goto bX
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nb
	if nb != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bX:
	nc = 3
	bE = gL
	nd = b
	aO = gM
	goto eh
ek:
	nr = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < nr {
		goto bY
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = ns
	if ns != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bY:
	bF = bD
	goto bN
bZ:
	gW = 1515
	gX = bF
	cU = nS
	goto M
d9:
	nv = m.Env.PyErr_Occurred(m)
	a = m.M
	if nv == 0 {
		goto ep
	}
	t8 = m.G22
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.G5
	ub = m.Env.PyErr_GivenExceptionMatches(m, nv, t9)
	a = m.M
	if ub == 0 {
		nS = ua
		goto bZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ep:
	uc = m.G5
	nw = Fn8328(m, gP)
	a = m.M
	if nw == 0 {
		nS = uc
		goto bZ
	}
	L = nw
	goto bO
ea:
	ug = m.Env.PyObject_GetAttr(m, L, nx)
	a = m.M
	N = ug
	goto eb
ec:
	nz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nz {
		goto b0
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nA
	if nA != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
b0:
	uh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ui = m.G12
	if uh == ui {
		goto eq
	}
	nF = b | 4
	aQ = 0
	bG = N
	nG = -2147483647
er:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l35
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l34
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l31
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l29
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l28
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l27
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l26
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l25
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l24
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l22
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l23
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l20
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l19
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l21
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l13
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l12
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l11
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l10
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	uj = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[261])))
	if aR == 0 {
		nQ = aQ
		nR = bG
		goto es
	}
	nH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nH {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = nH + 1
et:
	nI = m.Env.PyObject_Vectorcall(m, bG, nF, nG, aR)
	a = m.M
	if aQ == 0 {
		goto O
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nJ {
		goto O
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nK
	if nK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
O:
	nL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nL {
		goto b1
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = nM
	if nM != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b1:
	nN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nN {
		goto b2
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = nO
	if nO != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
b2:
	if nI != 0 {
		goto eu
	}
	nP = 0
	nQ = nP
	nR = nP
es:
	uk = m.G5
	gU = 0
	nT = nQ
	nU = nR
	nV = gU
	nW = bF
	nX = gU
	nY = gU
	nZ = 1515
	e6 = uk
	goto bR
eq:
	gS = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	nB = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nB {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = nB + 1
ev:
	nC = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < nC {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(gS))) = nC + 1
ew:
	nD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < nD {
		goto b3
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = nE
	if nE != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b3:
	nF = b
	aQ = gT
	bG = gS
	nG = 2
	goto er
eu:
	gV = m.G5
	ex = K
	ey = n
	ez = i
	eA = g
	eB = c
	eC = e
	eD = gV
	eE = nI
	eF = bF
	eG = gV
	eH = gV
	eI = h
	eJ = f
	eK = d
	goto Z
cq:
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ot
	fm = 0
	ou = m.G5
	if ot != 0 {
		aT = l4
		aU = bW
		aV = bX
		aW = bY
		aX = bZ
		aY = b0
		aZ = fm
		a0 = ou
		a1 = fm
		a2 = b2
		a3 = b3
		a4 = O
		a5 = b4
		a6 = O
		a7 = b5
		a8 = b6
		a9 = b7
		goto g
	}
	oL = l4
	oM = bW
	oN = bX
	oO = bY
	oP = bZ
	oQ = b0
	oR = fm
	oS = ou
	oT = b1
	oU = fm
	oV = b2
	oW = b3
	oX = O
	oY = b4
	oZ = O
	o0 = b5
	o1 = b6
	o2 = b7
	goto cn
}
