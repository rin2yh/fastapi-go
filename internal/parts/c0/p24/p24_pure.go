//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p23"
	"unsafe"
)

func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var oJ, b, fK, fL, fM, oK, d2, oL, bW, fN, fO, oM, oN, oO, fP, X int32
	var oP, oQ, d3, d4, fQ, fR, fS, fT, bX, fU, bE, fV, c, fW, fX, fY int32
	var fZ, a6, d5, f0, f1, oR, oS, f2, f3, oT, f4, oU, d6, oV, bY, f5 int32
	var f6, oW, oX, oY, oZ, o0, f7, Y, o1, o2, d7, d8, f8, f9, ga, gb int32
	var gc, gd, bZ, bF, ge, gf, gg, gh, gi, gj, o3, o4, gk, o5, gl, o6 int32
	var e, o7, gm, o8, gn, o9, pa, E, gp, pb, pc, pd, pe, gq, gr, gs int32
	var gt, gu, pf, gv, pg, gw, ph, pi, F, pj, pk, pl, pm, gx, gy, gz int32
	var gA, gB, gC, gD, d9, gE, pn, po, gF, v, gG, gH, gI, gJ, gK, ea int32
	var pp, pq, pr, ps, gL, gM, gN, gO, gP, gQ, gR, c9, pt, pu, K, gS int32
	var gT, pv, pw, px, py, gU, gV, gW, gX, gY, gZ, pz, g0, pA, g1, pB int32
	var pC, an, pD, g2, pE, g3, pF, pG, a7, g4, eb, g5, g6, g7, g8, g9 int32
	var ha, da, pH, pI, L, pJ, pK, pL, pM, hb, hc, hd, db, pN, pO, N int32
	var pP, pQ, pR, pS, he, hf, hg, hh, hi, dc, pT, pU, ao, pV, pW, ec int32
	var ed, hj, hk, hl, hm, hn, ee, b0, ho, ef, hp, hq, hr, hs, ht, b1 int32
	var hu, hv, hw, hx, pX, pY, b2, dd, hy, pZ, p0, eg, hz, hA, hB, de int32
	var df, p1, p2, ap, p3, p4, eh, ei, hC, hD, hE, hF, ej, b3, hG, hH int32
	var ek, hI, hJ, a8, bG, O, hK, a9, ba, dg, f, p5, hL, p6, hM, p7 int32
	var p8, P, dh, p9, hN, qa, hO, qb, qc, G, hP, hQ, di, hR, qd, hS int32
	var hT, el, dj, hU, d, hV, hW, b4, qe, hX, qf, hY, qg, qh, aq, hZ int32
	var qi, em, qj, b5, h0, h1, qk, ql, qm, h2, bb, h3, h4, h5, h6, h7 int32
	var h8, qn, h9, qo, ia, qp, qq, ar, qr, ib, qs, ic, qt, qu, bc, id int32
	var ie, en, ig, ih, ii, ij, ik, il, im, qv, qw, qx, in, qy, io, ip int32
	var iq, qz, qA, qB, qC, ir, is, it, qD, iu, qE, iv, qF, qG, H, qH int32
	var iw, qI, ix, qJ, qK, I, iy, iz, iA, qL, iB, iC, eo, dk, iD, J int32
	var iE, iF, b6, qM, ep, iG, qN, qO, dl, iH, iI, as, qP, qQ, at, qR int32
	var qS, eq, er, iJ, iK, iL, iM, es, b7, iN, iO, qT, qU, Z, iP, iQ int32
	var iR, iS, qV, qW, b8, iT, iU, iV, iW, et, iX, qX, iY, iZ, i0, qY int32
	var i1, qZ, i2, q0, q1, au, q2, i3, q3, i4, q4, q5, bd, i5, bH, i6 int32
	var i7, i8, i9, ja, q6, q7, aa, jb, jc, jd, je, jf, jg, eu, jh, q8 int32
	var ji, jj, dm, ev, jk, A, jl, jm, b9, jn, jo, jp, q9, jq, ra, jr int32
	var rb, rc, bI, ca, rd, re, js, ab, jt, ju, ew, jv, jw, rf, rg, cb int32
	var ex, jx, jy, jz, dn, jA, rh, ri, rj, rk, jB, jC, jD, rl, jE, rm int32
	var jF, rn, ro, av, rp, jG, rq, jH, rr, rs, be, jI, jJ, bJ, ey, jK int32
	var jL, jM, jN, ez, jO, rt, ru, ac, jP, jQ, jR, jS, jT, jU, rv, jV int32
	var jW, eA, do, jX, B, jY, jZ, cc, j0, j1, j2, rw, j3, rx, j4, ry int32
	var rz, bK, eB, rA, rB, j5, ad, j6, j7, eC, j8, j9, rC, rD, cd, eD int32
	var ka, kb, kc, dp, kd, ke, rE, rF, aw, rG, rH, eE, eF, kf, kg, kh int32
	var ki, eG, ce, kj, kk, z, kl, km, eH, rI, rJ, ax, rK, rL, eI, eJ int32
	var kn, ko, kp, kq, kr, eK, cf, ks, C, kt, ku, eL, rM, rN, ae, rO int32
	var kv, rP, kw, rQ, rR, bL, rS, rT, eM, eN, kx, ky, kz, kA, eO, cg int32
	var kB, kC, x, kD, kE, kF, kG, eP, kH, rU, rV, kI, kJ, dq, kK, rW int32
	var kL, eQ, kM, kN, ch, rX, rY, rZ, r0, eR, kO, kP, kQ, r1, r2, r3 int32
	var dr, kR, eS, kS, kT, eT, kU, ci, cj, kV, kW, D, kX, kY, r4, eU int32
	var ay, ck, kZ, r5, r6, k0, k1, k2, k3, k4, i, h, k5, k6, k7, k8 int32
	var k9, r7, r8, az, r9, sa, eV, eW, la, lb, lc, ld, cl, le, eX, lf int32
	var g, lg, lh, sb, li, sc, lj, sd, se, aA, sf, lk, sg, ll, sh, si int32
	var bf, lm, ln, lo, lp, lq, lr, sj, ds, sk, ls, sl, sm, aB, sn, lt int32
	var so, lu, sp, sq, bg, lv, lw, lx, ly, lz, lA, lB, sr, ss, af, cm int32
	var st, su, eY, eZ, lC, lD, lE, lF, lG, e0, lH, cn, sv, sw, ag, lI int32
	var lJ, lK, lL, lM, lN, sx, sy, bM, lO, lP, lQ, lR, sz, lS, sA, lT int32
	var sB, sC, aC, sD, lU, sE, lV, sF, sG, bh, lW, e1, lX, lY, lZ, l3 int32
	var w, sH, l4, sI, l5, sJ, sK, bi, y, sL, sM, l6, l7, l8, sN, dt int32
	var sO, du, sP, l9, sQ, sR, ma, sS, mb, sT, mc, sU, sV, ah, sW, md int32
	var sX, me, sY, sZ, aD, s0, mf, s1, mg, s2, s3, mh, mi, mj, s4, mk int32
	var s5, ml, s6, s7, mm, mn, mo, mp, s8, mq, s9, ta, mr, tb, ms, tc int32
	var td, bj, mt, te, tf, mu, mv, mw, tg, dv, th, dw, ti, mx, tj, tk int32
	var my, tl, ai, mz, tm, dx, mA, aj, tn, mB, to, mC, tp, tq, mD, mE int32
	var mF, tr, mG, ts, mH, tt, tu, mI, mJ, tv, mK, tw, tx, mL, mM, mN int32
	var mO, mP, j, u, ty, mQ, tz, mR, tA, tB, bk, tC, tD, mS, mT, mU int32
	var mV, tE, dy, tF, dz, tG, tH, aE, tI, mW, tJ, mX, tK, tL, bl, bm int32
	var mY, mZ, m0, m1, tM, m2, tN, m3, tO, tP, m4, m5, m6, m7, tQ, tR int32
	var bn, tS, m8, tT, m9, tU, tV, bo, bp, na, nb, nc, nd, ne, tW, nf int32
	var tX, ng, tY, tZ, nh, ni, nj, nk, t0, nl, t1, nm, t2, t3, aF, t4 int32
	var nn, t5, no, t6, t7, np, nq, nr, t8, t9, aG, ua, ub, e2, e3, ns int32
	var nt, nu, nv, co, nw, e4, nx, ak, ny, nz, nA, nB, uc, ud, bN, nC int32
	var nD, nE, nF, nG, e5, dA, dB, dC, nH, nI, dD, dE, cp, cq, nJ, nK int32
	var nL, nM, ue, nN, nO, uf, ug, uh, cr, cs, ct, cu, cv, cw, dF, nP int32
	var dG, dH, dI, dJ, dK, nQ, nR, nS, cx, dL, dM, dN, e6, e7, nT, cy int32
	var cz, cA, cB, cC, cD, e8, e9, fa, fb, fc, nU, nV, nW, nX, nY, nZ int32
	var n0, fd, fe, ff, fg, fh, fi, fj, n1, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, fk, cE, fl, fm, fn, fo, fp, fq, fr, fs, n2, n3, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, dO, dP, dQ, n4, n5, n6, n7, fC, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, n8, n9, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, aQ, aR, aS, aT, aU, aV, aW, aX, oa, ob, cN, cO, cP, cQ int32
	var cR, cS, cT, Q, R, S, T, U, V, W, oc, od, al, am, fD, oe int32
	var fE, fF, fG, of, og, oh, oi, oj, ok, ol, dR, om, on, oo, op, oq int32
	var or, k, l, n, o, p, q, r, s, t, os, dS, dT, dU, cU, dV int32
	var dW, dX, dY, dZ, ui, bO, bP, bQ, bR, bS, cV, bT, bU, bV, cW, ot int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var ou, ov, bz, c5, bA, c6, c7, bB, bC, ow, ox, oy, oz, oA, oB, oC int32
	var oD, oE, fH, oF, uj, d0, fI, fJ, d1, oG, bD, c8, oH, oI int32
	_, _, _ = r0, r3, uh
	oJ = m.G0
	b = oJ - 64
	m.G0 = b
	fK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fK {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fK + 1
b4:
	fL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fL {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fL + 1
b5:
	fM = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[0])))
	d2 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[1])))
	oL = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, oK, d2, oL)
	a = m.M
	if bW == 0 {
		goto b6
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fN {
		X = bW
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fN + 1
	X = bW
U:
	oP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	oQ = m.G43
	if oP == oQ {
		goto b7
	}
	bX = X
	fU = b + 52
	bE = 0
	fV = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	c = Fn400(m, bX, fU, fV)
	a = m.M
	if bE == 0 {
		goto x
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fW {
		goto x
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fX
	if fX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
x:
	fY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fY {
		goto V
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fZ
	if fZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
V:
	a6 = 0
	if c != 0 {
		goto b9
	}
	d5 = 0
	om = a6
	on = d5
	oo = 1207
	op = d5
	oq = d5
ca:
	or = 0
	k = l2
	l = l1
	n = or
	o = om
	p = on
	q = or
	r = oo
	s = op
	t = oq
a:
	os = m.G1
	Fn389(m, os+115276, r, os+2451)
	a = m.M
	dS = 0
	dT = k
	dU = l
	cU = n
	dV = o
	dW = p
	dX = q
	dY = s
	dZ = t
W:
	if cU != 0 {
		goto cb
	}
	cX = dS
	cY = dY
	cZ = dT
	c0 = dZ
	c1 = dU
	c2 = dV
	c3 = dW
	c4 = dX
y:
	if c4 == 0 {
		bz = cY
		c5 = cZ
		bA = c0
		c6 = c1
		c7 = cX
		bB = c2
		bC = c3
		goto z
	}
	aY = cY
	aZ = cZ
	a0 = c0
	a1 = c1
	a2 = cX
	a3 = c2
	a4 = c3
	a5 = c4
j:
	ou = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ou {
		bz = aY
		c5 = aZ
		bA = a0
		c6 = a1
		c7 = a2
		bB = a3
		bC = a4
		goto z
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ov
	if ov != 0 {
		bz = aY
		c5 = aZ
		bA = a0
		c6 = a1
		c7 = a2
		bB = a3
		bC = a4
		goto z
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	bz = aY
	c5 = aZ
	bA = a0
	c6 = a1
	c7 = a2
	bB = a3
	bC = a4
z:
	if bB == 0 {
		goto A
	}
	ow = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ow {
		goto A
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ox
	if ox != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
A:
	if bA == 0 {
		goto B
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < oy {
		goto B
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = oz
	if oz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
B:
	if bz == 0 {
		goto C
	}
	oA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < oA {
		goto C
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = oB
	if oB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
C:
	if bC == 0 {
		goto D
	}
	oC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < oC {
		goto D
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = oD
	if oD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
D:
	if c6 == 0 {
		bD = c5
		c8 = c7
		goto m
	}
	oE = c5
	fH = c6
	oF = c7
cc:
	uj = *(*int32)(unsafe.Add(a, uint32(fH)))
	d0 = oE
	fI = uj
	fJ = fH
	d1 = oF
cd:
	if 1073741823 < fI {
		bD = d0
		c8 = d1
		goto m
	}
	oG = fI + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = oG
	if oG != 0 {
		bD = d0
		c8 = d1
		goto m
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	bD = d0
	c8 = d1
m:
	oH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < oH {
		goto X
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = oI
	if oI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
X:
	m.G0 = b + 64
	return c8
n:
	if 1073741823 < cW {
		cX = bO
		cY = bP
		cZ = bQ
		c0 = bR
		c1 = bS
		c2 = bT
		c3 = bU
		c4 = bV
		goto y
	}
	ot = cW + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ot
	if ot != 0 {
		cX = bO
		cY = bP
		cZ = bQ
		c0 = bR
		c1 = bS
		c2 = bT
		c3 = bU
		c4 = bV
		goto y
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	cX = bO
	cY = bP
	cZ = bQ
	c0 = bR
	c1 = bS
	c2 = bT
	c3 = bU
	c4 = bV
	goto y
Y:
	dR = 0
	om = dR
	on = dR
	oo = 1207
	op = dR
	oq = dR
	goto ca
b6:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto ce
	}
	oM = m.G11
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	oO = m.Env.PyErr_GivenExceptionMatches(m, fO, oN)
	a = m.M
	if oO == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	fP = Fn411(m, d2)
	a = m.M
	if fP == 0 {
		goto Y
	}
	X = fP
	goto U
b7:
	d3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < fQ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = fQ + 1
cf:
	fR = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < fR {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = fR + 1
cg:
	fS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fS {
		goto Z
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fT
	if fT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	bX = d3
	fU = b + 48
	bE = d4
	fV = 2
	goto b8
b9:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f0 {
		goto aa
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f1
	if f1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aa:
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[2])))
	if c != oS {
		goto ch
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if f2 <= 1073741823 {
		goto ci
	}
	bD = l2
	c8 = c
	goto m
ch:
	oT = m.G5
	if l2 != oT {
		e = l2
		goto ab
	}
	f4 = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[0])))
	d6 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[4])))
	oV = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, oU, d6, oV)
	a = m.M
	if bY == 0 {
		goto cj
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < f5 {
		Y = bY
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = f5 + 1
	Y = bY
ac:
	o1 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	o2 = m.G43
	if o1 == o2 {
		goto ck
	}
	gc = -2147483648
	gd = b + 52
	bZ = Y
	bF = 0
cl:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	gf = Fn400(m, bZ, gd, gc)
	a = m.M
	if bF == ge {
		goto E
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gg {
		goto E
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gh
	if gh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
E:
	gi = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gi {
		goto ad
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gj
	if gj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ad:
	o3 = m.G5
	if gf != 0 {
		goto cm
	}
	gI = o3
	gJ = 0
	gK = 1212
cn:
	ea = 0
	of = gI
	og = ea
	oh = gJ
	oi = gK
	oj = ea
	ok = ea
co:
	ol = 0
	k = of
	l = c
	n = ol
	o = og
	p = oh
	q = ol
	r = oi
	s = oj
	t = ok
	goto a
ci:
	f3 = f2 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f3
	d0 = l2
	fI = f3
	fJ = c
	d1 = c
	goto cd
F:
	fG = 0
	of = fE
	og = a6
	oh = fG
	oi = fF
	oj = fG
	ok = fG
	goto co
ae:
	fE = oe
	fF = 1212
	goto F
b:
	fD = 0
	k = e
	l = c
	n = f
	o = fD
	p = al
	q = d
	r = am
	s = fD
	t = fD
	goto a
af:
	al = 0
	am = 1229
	goto b
c:
	oc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < oc {
		k = e
		l = c
		n = Q
		o = a6
		p = R
		q = S
		r = T
		s = U
		t = V
		goto a
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = od
	if od != 0 {
		k = e
		l = c
		n = Q
		o = a6
		p = R
		q = S
		r = T
		s = U
		t = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	k = e
	l = c
	n = Q
	o = a6
	p = R
	q = S
	r = T
	s = U
	t = V
	goto a
o:
	if cT == 0 {
		k = e
		l = c
		n = cN
		o = a6
		p = cO
		q = cP
		r = cQ
		s = cR
		t = cS
		goto a
	}
	Q = cN
	R = cO
	S = cP
	T = cQ
	U = cR
	V = cS
	W = cT
	goto c
g:
	oa = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < oa {
		cN = aQ
		cO = aR
		cP = aS
		cQ = aT
		cR = aU
		cS = aV
		cT = aX
		goto o
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ob
	if ob != 0 {
		cN = aQ
		cO = aR
		cP = aS
		cQ = aT
		cR = aU
		cS = aV
		cT = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	cN = aQ
	cO = aR
	cP = aS
	cQ = aT
	cR = aU
	cS = aV
	cT = aX
	goto o
p:
	if cL == 0 {
		cN = cF
		cO = cG
		cP = cH
		cQ = cI
		cR = cJ
		cS = cK
		cT = cM
		goto o
	}
	aQ = cF
	aR = cG
	aS = cH
	aT = cI
	aU = cJ
	aV = cK
	aW = cL
	aX = cM
	goto g
h:
	n8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < n8 {
		cF = aH
		cG = aI
		cH = aJ
		cI = aK
		cJ = aL
		cK = aM
		cL = aO
		cM = aP
		goto p
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = n9
	if n9 != 0 {
		cF = aH
		cG = aI
		cH = aJ
		cI = aK
		cJ = aL
		cK = aM
		cL = aO
		cM = aP
		goto p
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	cF = aH
	cG = aI
	cH = aJ
	cI = aK
	cJ = aL
	cK = aM
	cL = aO
	cM = aP
	goto p
ag:
	fC = 0
	aH = f
	aI = fC
	aJ = d
	aK = n4
	aL = fC
	aM = fC
	aN = n5
	aO = n6
	aP = n7
	goto h
q:
	n4 = dO
	n5 = dP
	n6 = 0
	n7 = dQ
	goto ag
ah:
	dO = 1229
	dP = aq
	dQ = 0
	goto q
ai:
	if fz == 0 {
		cF = ft
		cG = fu
		cH = fv
		cI = fw
		cJ = fx
		cK = fy
		cL = fA
		cM = fB
		goto p
	}
	aH = ft
	aI = fu
	aJ = fv
	aK = fw
	aL = fx
	aM = fy
	aN = fz
	aO = fA
	aP = fB
	goto h
G:
	n2 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < n2 {
		goto aj
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = n3
	if n3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aj:
	ft = fl
	fu = fs
	fv = fm
	fw = fn
	fx = fo
	fy = fp
	fz = fq
	fA = fr
	fB = fk
	goto ai
d:
	fk = 0
	cE = bq
	fl = br
	fm = bs
	fn = bt
	fo = bu
	fp = bv
	fq = bw
	fr = bx
	fs = by
	goto G
H:
	n1 = 0
	bq = fd
	br = fe
	bs = ff
	bt = fg
	bu = fh
	bv = fi
	bw = n1
	bx = n1
	by = fj
	goto d
ak:
	fd = nV
	fe = nW
	ff = nX
	fg = nY
	fh = nZ
	fi = n0
	fj = 0
	goto H
I:
	nU = 0
	nV = e9
	nW = fa
	nX = fb
	nY = fc
	nZ = nU
	n0 = nU
	goto ak
k:
	e8 = 0
	bq = cy
	br = cz
	bs = cA
	bt = cB
	bu = e8
	bv = cC
	bw = cD
	bx = e8
	by = e8
	goto d
al:
	al = nT
	am = 1233
	goto b
am:
	e7 = 0
	k = e
	l = c
	n = f
	o = as
	p = e7
	q = d
	r = 1237
	s = e7
	t = e7
	goto a
r:
	e6 = 0
	bO = cx
	bP = e6
	bQ = e
	bR = e6
	bS = c
	cV = cx
	bT = dL
	bU = e6
	bV = dM
	cW = dN
	goto n
an:
	nS = 0
	k = e
	l = c
	n = f
	o = nS
	p = nR
	q = d
	r = 1252
	s = nS
	t = z
	goto a
ao:
	k = e
	l = c
	n = f
	o = 0
	p = nQ
	q = d
	r = 1253
	s = C
	t = z
	goto a
s:
	aQ = f
	aR = dG
	aS = d
	aT = dH
	aU = dI
	aV = dJ
	aW = dK
	aX = 0
	goto g
t:
	dF = 0
	if cr != 0 {
		fk = dF
		cE = cr
		fl = cs
		fm = ct
		fn = cu
		fo = cv
		fp = cw
		fq = dF
		fr = dF
		fs = dF
		goto G
	}
	nP = 0
	k = e
	l = c
	n = cs
	o = nP
	p = nP
	q = ct
	r = cu
	s = cv
	t = cw
	goto a
ap:
	p5 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[5])))
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if hM == 0 {
		goto cp
	}
	p7 = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, c, hL)
	a = m.M
	P = p7
cq:
	if P != 0 {
		goto cr
	}
	dh = 0
	k = e
	l = c
	n = f
	o = a6
	p = dh
	q = dh
	r = 1227
	s = dh
	t = dh
	goto a
cs:
	pp = m.G31
	if v == pp {
		goto aq
	}
	pq = m.G30
	if v == pq {
		goto aq
	}
	pr = m.G5
	if v != pr {
		goto ct
	}
aq:
	ps = m.G31
	gN = base.B2i32(v == ps)
cu:
	if gN == 0 {
		goto cv
	}
	gO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gO {
		oE = e
		fH = c
		oF = v
		goto cc
	}
	gP = gO + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = gP
	gQ = 0
	cx = v
	dL = gQ
	dM = gQ
	dN = gP
	goto r
ab:
	o7 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[3])))
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(o8)+72))
	if gn == 0 {
		goto cw
	}
	o9 = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, l0, gm)
	a = m.M
	E = o9
cx:
	gp = 1214
	if E == 0 {
		fE = e
		fF = gp
		goto F
	}
	pb = m.G31
	if E == pb {
		goto ar
	}
	pc = m.G30
	if E == pc {
		goto ar
	}
	pd = m.G5
	if E != pd {
		goto cy
	}
ar:
	pe = m.G31
	gs = base.B2i32(E == pe)
cz:
	gt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gt {
		goto as
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gu
	if gu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	if gs != 0 {
		goto at
	}
	pf = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[3])))
	pg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(pg)+72))
	if gw == 0 {
		goto cA
	}
	ph = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, c, gv)
	a = m.M
	F = ph
cB:
	if F == 0 {
		fE = e
		fF = gp
		goto F
	}
	pj = m.G31
	if F == pj {
		goto au
	}
	pk = m.G30
	if F == pk {
		goto au
	}
	pl = m.G5
	if F != pl {
		goto cC
	}
au:
	pm = m.G31
	gz = base.B2i32(F == pm)
cD:
	gA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gA {
		goto av
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gB
	if gB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
av:
	if gz != 0 {
		goto at
	}
	f = 0
	goto ap
cj:
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 == 0 {
		goto cE
	}
	oW = m.G11
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = m.G5
	oZ = m.Env.PyErr_GivenExceptionMatches(m, f6, oX)
	a = m.M
	if oZ == 0 {
		oe = oY
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	o0 = m.G5
	f7 = Fn411(m, d6)
	a = m.M
	if f7 == 0 {
		oe = o0
		goto ae
	}
	Y = f7
	goto ac
ck:
	d7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < f8 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = f8 + 1
cF:
	f9 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < f9 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = f9 + 1
cG:
	ga = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ga {
		goto aw
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gb
	if gb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aw:
	gc = 1
	gd = b + 48
	bZ = d7
	bF = d8
	goto cl
cm:
	o4 = m.G5
	gk = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < gk {
		goto ax
	}
	o5 = m.G5
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = gl
	if gl != 0 {
		goto ax
	}
	o6 = m.G5
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
ax:
	e = gf
	goto ab
cw:
	pa = m.Env.PyObject_GetAttr(m, l0, gm)
	a = m.M
	E = pa
	goto cx
at:
	gE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gE {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gE + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	gF = 0
	v = m.Env.PyObject_VectorcallMethod(m, po, b+48, int32(-2147483645), gF)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gG {
		goto ay
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gH
	if gH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ay:
	if v != 0 {
		goto cs
	}
	gI = e
	gJ = gF
	gK = 1215
	goto cn
az:
	d9 = 0
	cr = gC
	cs = d9
	ct = d9
	cu = 1214
	cv = gD
	cw = d9
	goto t
cy:
	gq = 0
	gr = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if gr < gq {
		gC = E
		gD = gq
		goto az
	}
	gs = gr
	goto cz
cA:
	pi = m.Env.PyObject_GetAttr(m, c, gv)
	a = m.M
	F = pi
	goto cB
cC:
	gx = 0
	gy = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if gy < gx {
		gC = F
		gD = gx
		goto az
	}
	gz = gy
	goto cD
e:
	dg = 0
	k = e
	l = c
	n = v
	o = dg
	p = a9
	q = dg
	r = ba
	s = dg
	t = dg
	goto a
ct:
	gL = 0
	gM = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gL <= gM {
		gN = gM
		goto cu
	}
	a9 = gL
	ba = 1216
	goto e
cv:
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gR {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gR + 1
cI:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	K = m.Env.PyObject_VectorcallMethod(m, pu, b+48, int32(-2147483647), c9)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gS {
		goto aA
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gT
	if gT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aA:
	if K == 0 {
		a9 = c9
		ba = 1219
		goto e
	}
	pv = m.G31
	if K == pv {
		goto aB
	}
	pw = m.G30
	if K == pw {
		goto aB
	}
	px = m.G5
	if K != px {
		goto cJ
	}
aB:
	py = m.G31
	gX = base.B2i32(K == py)
cK:
	gY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gY {
		goto aC
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gZ
	if gZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aC:
	if gX == 0 {
		goto cL
	}
	pz = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[8])))
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if g1 == 0 {
		goto cM
	}
	pB = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, l0, g0)
	a = m.M
	an = pB
cN:
	if an == 0 {
		hK = c9
		goto aD
	}
	pD = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[8])))
	pE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(pE)+72))
	if g3 == 0 {
		goto cO
	}
	pF = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, c, g2)
	a = m.M
	a7 = pF
cP:
	g4 = 1221
	eb = 0
	if a7 == eb {
		e9 = an
		fa = v
		fb = eb
		fc = g4
		goto I
	}
	g5 = Fn632(m, an, a7)
	a = m.M
	if 0 <= g5 {
		goto cQ
	}
	cy = an
	cz = v
	cA = eb
	cB = g4
	cC = 0
	cD = a7
	goto k
cJ:
	gU = 0
	gV = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if gU <= gV {
		gX = gV
		goto cK
	}
	gW = 0
	cr = K
	cs = v
	ct = gW
	cu = 1219
	cv = gU
	cw = gW
	goto t
aD:
	a9 = hK
	ba = 1221
	goto e
i:
	O = 0
	if a8 != 0 {
		dS = a8
		dT = e
		dU = c
		cU = v
		dV = O
		dW = O
		dX = O
		dY = O
		dZ = O
		goto W
	}
	k = e
	l = c
	n = v
	o = O
	p = O
	q = O
	r = bG
	s = O
	t = O
	goto a
aE:
	df = 1223
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[9])))
	ap = Fn383(m, p2)
	a = m.M
	if ap != 0 {
		goto cR
	}
	a9 = 0
	ba = df
	goto e
aF:
	hv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hv {
		goto aG
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hw
	if hw != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aG:
	if hu == 0 {
		goto aE
	}
	hx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hx {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hx + 1
cS:
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[10])))
	b2 = Fn383(m, pY)
	a = m.M
	if b2 != 0 {
		goto cT
	}
	dd = 0
	fd = e
	fe = v
	ff = dd
	fg = 1222
	fh = dd
	fi = dd
	fj = dd
	goto H
aH:
	b1 = 0
	ft = v
	fu = b1
	fv = hr
	fw = hs
	fx = b1
	fy = b1
	fz = ht
	fA = b1
	fB = b1
	goto ai
cL:
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hd {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hd + 1
cU:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[7])))
	N = m.Env.PyObject_VectorcallMethod(m, pO, b+48, int32(-2147483647), db)
	a = m.M
	Fn369(m, c)
	a = m.M
	if N != 0 {
		goto cV
	}
	a9 = db
	ba = 1224
	goto e
cM:
	pC = m.Env.PyObject_GetAttr(m, l0, g0)
	a = m.M
	an = pC
	goto cN
cO:
	pG = m.Env.PyObject_GetAttr(m, c, g2)
	a = m.M
	a7 = pG
	goto cP
cQ:
	g6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g6 {
		goto aI
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g7
	if g7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	g8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g8 {
		goto aJ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g9
	if g9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aJ:
	if g5 == 0 {
		goto aE
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ha + 1
cW:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[7])))
	L = m.Env.PyObject_VectorcallMethod(m, pI, b+48, int32(-2147483647), da)
	a = m.M
	Fn369(m, c)
	a = m.M
	if L == da {
		hK = da
		goto aD
	}
	pJ = m.G31
	if L == pJ {
		goto aK
	}
	pK = m.G30
	if L == pK {
		goto aK
	}
	pL = m.G5
	if L != pL {
		goto cX
	}
aK:
	pM = m.G31
	hu = base.B2i32(L == pM)
	goto aF
cX:
	hb = 0
	hc = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if hb <= hc {
		hu = hc
		goto aF
	}
	hr = hb
	hs = 1221
	ht = L
	goto aH
cV:
	pP = m.G31
	if N == pP {
		goto aL
	}
	pQ = m.G30
	if N == pQ {
		goto aL
	}
	pR = m.G5
	if N != pR {
		goto cY
	}
aL:
	pS = m.G31
	hg = base.B2i32(N == pS)
cZ:
	hh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hh {
		goto aM
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hi
	if hi != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aM:
	if hg == 0 {
		f = v
		goto ap
	}
	dc = 1225
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[9])))
	ao = Fn383(m, pU)
	a = m.M
	if ao == 0 {
		a9 = db
		ba = dc
		goto e
	}
	pV = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	pW = m.G43
	if pV == pW {
		goto c0
	}
	hn = b + 52
	ee = 0
	b0 = ao
	ho = -2147483647
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ee
	ef = Fn400(m, b0, hn, ho)
	a = m.M
	Fn369(m, ee)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hp {
		a8 = ef
		bG = dc
		goto i
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hq
	if hq != 0 {
		a8 = ef
		bG = dc
		goto i
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	a8 = ef
	bG = dc
	goto i
cY:
	he = 0
	hf = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if he <= hf {
		hg = hf
		goto cZ
	}
	hr = he
	hs = 1224
	ht = N
	goto aH
c0:
	ec = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < hj {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = hj + 1
c2:
	hk = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hk {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hk + 1
c3:
	hl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hl {
		goto aN
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hm
	if hm != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aN:
	hn = b + 48
	ee = ed
	b0 = ec
	ho = 2
	goto c1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	hy = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
	eg = 0
	hz = m.Env.PyObject_VectorcallMethod(m, p0, b+48, int32(-2147483645), eg)
	a = m.M
	Fn369(m, e)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hA {
		goto aO
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hB
	if hB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aO:
	if hz != 0 {
		de = 0
		dS = hz
		dT = e
		dU = c
		cU = v
		dV = de
		dW = eg
		dX = de
		dY = de
		dZ = de
		goto W
	}
	a9 = eg
	ba = 1222
	goto e
cR:
	p3 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	p4 = m.G43
	if p3 == p4 {
		goto c4
	}
	ej = 0
	b3 = ap
	hG = b + 52
	hH = -2147483647
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ej
	ek = Fn400(m, b3, hG, hH)
	a = m.M
	Fn369(m, ej)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hI {
		a8 = ek
		bG = df
		goto i
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hJ
	if hJ != 0 {
		a8 = ek
		bG = df
		goto i
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	a8 = ek
	bG = df
	goto i
c4:
	eh = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hC {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = hC + 1
c6:
	hD = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < hD {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = hD + 1
c7:
	hE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hE {
		goto aP
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hF
	if hF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aP:
	ej = ei
	b3 = eh
	hG = b + 48
	hH = 2
	goto c5
cp:
	p8 = m.Env.PyObject_GetAttr(m, c, hL)
	a = m.M
	P = p8
	goto cq
cr:
	p9 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[5])))
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(qa)+72))
	if hO == 0 {
		goto c8
	}
	qb = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, l0, hN)
	a = m.M
	G = qb
c9:
	if G != 0 {
		goto da
	}
	hQ = 0
db:
	di = 0
	aH = f
	aI = di
	aJ = di
	aK = 1227
	aL = di
	aM = di
	aN = P
	aO = hQ
	aP = 0
	goto h
c8:
	qc = m.Env.PyObject_GetAttr(m, l0, hN)
	a = m.M
	G = qc
	goto c9
dc:
	if hP == 0 {
		goto dd
	}
	hR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hR {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = hR + 1
de:
	qd = *(*int32)(unsafe.Add(a, uint32(G)))
	el = qd
	dj = P
df:
	if 1073741823 < el {
		d = dj
		goto J
	}
	hU = el + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hU
	if hU != 0 {
		d = dj
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	d = dj
J:
	hV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hV {
		goto aQ
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hW
	if hW != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
	if b4 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	qe = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[13])))
	qf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if hY == 0 {
		goto dg
	}
	qg = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, e, hX)
	a = m.M
	aq = qg
dh:
	if aq == 0 {
		goto af
	}
	hZ = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[0])))
	em = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[14])))
	qj = *(*int32)(unsafe.Add(a, uint32(em)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, qi, em, qj)
	a = m.M
	if b5 == 0 {
		goto di
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h0 {
		bb = b5
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = h0 + 1
	bb = b5
aR:
	h3 = 0
	h4 = Fn393(m, aq, bb)
	a = m.M
	if h3 <= h4 {
		goto dj
	}
	cy = bb
	cz = f
	cA = d
	cB = 1229
	cC = h3
	cD = aq
	goto k
da:
	hP = Fn575(m, P, G)
	a = m.M
	if 0 <= hP {
		goto dc
	}
	hQ = G
	goto db
dd:
	hS = *(*int32)(unsafe.Add(a, uint32(G)))
	if !(hS <= 1073741823) {
		d = G
		goto J
	}
	hT = hS + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = hT
	el = hT
	dj = G
	goto df
dg:
	qh = m.Env.PyObject_GetAttr(m, e, hX)
	a = m.M
	aq = qh
	goto dh
di:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto dk
	}
	qk = m.G11
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_GivenExceptionMatches(m, h1, ql)
	a = m.M
	if qm == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	h2 = Fn411(m, em)
	a = m.M
	if h2 == 0 {
		goto ah
	}
	bb = h2
	goto aR
dj:
	h5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < h5 {
		goto aS
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = h6
	if h6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aS:
	h7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h7 {
		goto aT
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = h8
	if h8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aT:
	if h4 != 0 {
		goto dl
	}
	il = 1
	im = 0
dm:
	qv = m.G5
	qw = m.G30
	qx = m.G31
	in = base.B2i32(l0 == qx) | (base.B2i32(l0 == qw) | base.B2i32(l0 == qv))
	if in != 1 {
		goto dn
	}
	qy = m.G31
	iq = base.B2i32(l0 == qy)
do:
	if iq != 0 {
		goto aU
	}
	qz = m.G31
	if c == qz {
		goto aV
	}
	qA = m.G30
	if c == qA {
		goto aV
	}
	qB = m.G5
	if c != qB {
		goto dp
	}
aV:
	qC = m.G31
	it = base.B2i32(c == qC)
dq:
	if it != 0 {
		goto aU
	}
	qD = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[8])))
	qE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(qE)+72))
	if iv == 0 {
		goto dr
	}
	qF = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, c, iu)
	a = m.M
	H = qF
ds:
	if H != 0 {
		goto dt
	}
	al = 0
	am = 1234
	goto b
dl:
	qn = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[8])))
	qo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if ia == 0 {
		goto du
	}
	qp = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, l0, h9)
	a = m.M
	ar = qp
dv:
	if ar == 0 {
		goto af
	}
	qr = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[8])))
	qs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if ic == 0 {
		goto dw
	}
	qt = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, c, ib)
	a = m.M
	bc = qt
dx:
	id = 1229
	if bc == 0 {
		e9 = ar
		fa = f
		fb = d
		fc = id
		goto I
	}
	ie = 0
	en = Fn632(m, ar, bc)
	a = m.M
	if en < ie {
		cy = ar
		cz = f
		cA = d
		cB = id
		cC = ie
		cD = bc
		goto k
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ig {
		goto aW
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ih
	if ih != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aW:
	ii = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ii {
		goto aX
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ij
	if ij != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aX:
	ik = 0
	il = base.B2i32(en == ik)
	im = base.B2i32(en != ik)
	goto dm
du:
	qq = m.Env.PyObject_GetAttr(m, l0, h9)
	a = m.M
	ar = qq
	goto dv
dw:
	qu = m.Env.PyObject_GetAttr(m, c, ib)
	a = m.M
	bc = qu
	goto dx
dn:
	io = 0
	ip = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if ip < io {
		nT = io
		goto al
	}
	iq = ip
	goto do
aU:
	if in == 0 {
		goto dy
	}
	qX = m.G31
	i0 = base.B2i32(l0 == qX)
dz:
	if i0 != 0 {
		goto dA
	}
	qY = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[5])))
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(qZ)+72))
	if i2 == 0 {
		goto dB
	}
	q0 = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, c, i1)
	a = m.M
	au = q0
dC:
	if au != 0 {
		goto dD
	}
	al = 0
	am = 1241
	goto b
dp:
	ir = 0
	is = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if is < ir {
		nT = ir
		goto al
	}
	it = is
	goto dq
dr:
	qG = m.Env.PyObject_GetAttr(m, c, iu)
	a = m.M
	H = qG
	goto ds
dt:
	qH = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[8])))
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(qI)+72))
	if ix == 0 {
		goto dE
	}
	qJ = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, l0, iw)
	a = m.M
	I = qJ
dF:
	if I != 0 {
		goto dG
	}
	dO = 1234
	dP = H
	dQ = 0
	goto q
dE:
	qK = m.Env.PyObject_GetAttr(m, l0, iw)
	a = m.M
	I = qK
	goto dF
dG:
	iy = 0
	iz = Fn575(m, H, I)
	a = m.M
	if !(iy <= iz) {
		cy = I
		cz = f
		cA = d
		cB = 1234
		cC = iy
		cD = H
		goto k
	}
	if iz == 0 {
		goto dH
	}
	iA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iA {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = iA + 1
dI:
	qL = *(*int32)(unsafe.Add(a, uint32(I)))
	eo = qL
	dk = H
dJ:
	if 1073741823 < eo {
		J = dk
		goto L
	}
	iD = eo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iD
	if iD != 0 {
		J = dk
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = dk
L:
	iE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iE {
		goto aY
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iF
	if iF != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b6 + 1
	if b6 == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if il == 0 {
		goto dK
	}
	as = J
N:
	qP = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[15])))
	at = Fn383(m, qQ)
	a = m.M
	if at == 0 {
		goto am
	}
	qR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	qS = m.G43
	if qR == qS {
		goto dL
	}
	es = 0
	b7 = at
	iN = b + 48 | 4
	iO = -2147483645
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qU
	Z = Fn400(m, b7, iN, iO)
	a = m.M
	Fn369(m, es)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iP {
		goto aZ
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iQ
	if iQ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aZ:
	if Z == 0 {
		goto am
	}
	Fn369(m, f)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iR {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = iR + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	iS = 0
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[17])))
	b8 = m.Env.PyObject_VectorcallMethod(m, qW, b+48, int32(-2147483646), iS)
	a = m.M
	Fn369(m, Z)
	a = m.M
	if b8 != 0 {
		goto dO
	}
	iT = 0
	k = e
	l = c
	n = Z
	o = as
	p = iS
	q = d
	r = 1238
	s = iT
	t = iT
	goto a
dH:
	iB = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(iB <= 1073741823) {
		J = I
		goto L
	}
	iC = iB + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = iC
	eo = iC
	dk = I
	goto dJ
dK:
	qM = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[18])))
	iG = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < iG {
		dl = ep
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = iG + 1
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[18])))
	dl = qO
dP:
	iH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iH {
		as = dl
		goto N
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iI
	if iI != 0 {
		as = dl
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	as = dl
	goto N
dL:
	eq = *(*int32)(unsafe.Add(a, uint32(at)+8))
	er = *(*int32)(unsafe.Add(a, uint32(at)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < iJ {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = iJ + 1
dQ:
	iK = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < iK {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = iK + 1
dR:
	iL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iL {
		goto a0
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iM
	if iM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a0:
	es = er
	b7 = eq
	iN = b + 48
	iO = 4
	goto dM
dO:
	iU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iU {
		goto a1
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iV
	if iV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a1:
	iW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if !(iW <= 1073741823) {
		et = 0
		aY = et
		aZ = e
		a0 = et
		a1 = c
		a2 = b8
		a3 = as
		a4 = et
		a5 = d
		goto j
	}
	iX = iW + 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iX
	cx = b8
	dL = as
	dM = d
	dN = iX
	goto r
dy:
	iY = 0
	iZ = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if iY <= iZ {
		i0 = iZ
		goto dz
	}
	al = iY
	am = 1240
	goto b
dA:
	rh = m.G31
	if c == rh {
		goto a2
	}
	ri = m.G30
	if c == ri {
		goto a2
	}
	rj = m.G5
	if c != rj {
		goto dS
	}
a2:
	rk = m.G31
	jD = base.B2i32(c == rk)
dT:
	if jD != 0 {
		goto dU
	}
	rl = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[5])))
	rm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(rm)+72))
	if jF == 0 {
		goto dV
	}
	rn = m.T0[jF].(func(*base.Module, int32, int32) int32)(m, l0, jE)
	a = m.M
	av = rn
dW:
	if av != 0 {
		goto dX
	}
	al = 0
	am = 1246
	goto b
dB:
	q1 = m.Env.PyObject_GetAttr(m, c, i1)
	a = m.M
	au = q1
	goto dC
dD:
	q2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[19])))
	q3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if i4 == 0 {
		goto dY
	}
	q4 = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, e, i3)
	a = m.M
	bd = q4
dZ:
	if bd != 0 {
		goto d0
	}
	dO = 1241
	dP = au
	dQ = 0
	goto q
dY:
	q5 = m.Env.PyObject_GetAttr(m, e, i3)
	a = m.M
	bd = q5
	goto dZ
d0:
	i5 = 0
	bH = Fn395(m, au, bd, i5)
	a = m.M
	if bH == 0 {
		cy = bd
		cz = f
		cA = d
		cB = 1241
		cC = i5
		cD = au
		goto k
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i6 {
		goto a3
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i7
	if i7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a3:
	i8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < i8 {
		goto a4
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = i9
	if i9 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a4:
	ja = 0
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[18])))
	aa = Fn394(m, bH, q7, 1, ja)
	a = m.M
	if aa == 0 {
		jb = 0
		dG = jb
		dH = 1241
		dI = jb
		dJ = ja
		dK = bH
		goto s
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jc {
		goto a5
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jd
	if jd != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a5:
	je = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < je {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = je + 1
d1:
	jf = 0
	jg = Fn561(m, aa, d)
	a = m.M
	if !(jf <= jg) {
		eu = 0
		bq = aa
		br = f
		bs = d
		bt = 1241
		bu = eu
		bv = jf
		bw = eu
		bx = d
		by = eu
		goto d
	}
	if jg == 0 {
		goto d2
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jh {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = jh + 1
d3:
	q8 = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = aa
	ev = q8
d4:
	if 1073741823 < ev {
		A = dm
		goto O
	}
	jk = ev + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jk
	if jk != 0 {
		A = dm
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = dm
O:
	jl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jl {
		goto a6
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jm
	if jm != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b9 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b9 + 1
	if b9 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	jn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jn {
		goto a7
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jo
	if jo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a7:
	jp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jp {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jp + 1
d5:
	q9 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[13])))
	ra = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(ra)+72))
	if jr == 0 {
		goto d6
	}
	rb = m.T0[jr].(func(*base.Module, int32, int32) int32)(m, e, jq)
	a = m.M
	bI = rb
d7:
	if bI != 0 {
		goto d8
	}
	ca = 0
	aH = f
	aI = ca
	aJ = A
	aK = 1242
	aL = ca
	aM = ca
	aN = c
	aO = ca
	aP = ca
	goto h
d2:
	ji = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ji {
		A = d
		goto O
	}
	jj = ji + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jj
	dm = d
	ev = jj
	goto d4
d6:
	rc = m.Env.PyObject_GetAttr(m, e, jq)
	a = m.M
	bI = rc
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	js = 0
	ab = m.Env.PyObject_VectorcallMethod(m, re, b+48, int32(-2147483645), js)
	a = m.M
	Fn369(m, c)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jt {
		goto a8
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ju
	if ju != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
a8:
	if ab == 0 {
		ew = 0
		k = e
		l = c
		n = f
		o = ew
		p = js
		q = A
		r = 1242
		s = ew
		t = ew
		goto a
	}
	Fn369(m, f)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jv {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = jv + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	jw = 0
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[17])))
	cb = m.Env.PyObject_VectorcallMethod(m, rg, b+48, int32(-2147483646), jw)
	a = m.M
	Fn369(m, ab)
	a = m.M
	if cb == 0 {
		ex = 0
		k = e
		l = c
		n = ab
		o = ex
		p = jw
		q = A
		r = 1243
		s = ex
		t = ex
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jx {
		goto a9
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jy
	if jy != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a9:
	jz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if !(jz <= 1073741823) {
		dn = 0
		aY = dn
		aZ = e
		a0 = dn
		a1 = c
		a2 = cb
		a3 = dn
		a4 = dn
		a5 = A
		goto j
	}
	jA = jz + 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jA
	cx = cb
	dL = 0
	dM = A
	dN = jA
	goto r
dS:
	jB = 0
	jC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if jB <= jC {
		jD = jC
		goto dT
	}
	al = jB
	am = 1245
	goto b
dU:
	ke = 1251
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[21])))
	aw = Fn383(m, rF)
	a = m.M
	if aw != 0 {
		goto ea
	}
	al = 0
	am = ke
	goto b
dV:
	ro = m.Env.PyObject_GetAttr(m, l0, jE)
	a = m.M
	av = ro
	goto dW
dX:
	rp = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[19])))
	rq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(rq)+72))
	if jH == 0 {
		goto eb
	}
	rr = m.T0[jH].(func(*base.Module, int32, int32) int32)(m, e, jG)
	a = m.M
	be = rr
ec:
	jI = 1246
	if be == 0 {
		e9 = av
		fa = f
		fb = d
		fc = jI
		goto I
	}
	jJ = 0
	bJ = Fn395(m, av, be, jJ)
	a = m.M
	if bJ != 0 {
		goto ed
	}
	ey = 0
	bq = av
	br = f
	bs = d
	bt = jI
	bu = ey
	bv = jJ
	bw = ey
	bx = be
	by = ey
	goto d
eb:
	rs = m.Env.PyObject_GetAttr(m, e, jG)
	a = m.M
	be = rs
	goto ec
ed:
	jK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jK {
		goto ba
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jL
	if jL != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ba:
	jM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jM {
		goto bb
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jN
	if jN != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bb:
	ez = 0
	jO = 1246
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[18])))
	ac = Fn394(m, bJ, ru, 1, ez)
	a = m.M
	if ac == ez {
		dO = jO
		dP = bJ
		dQ = ez
		goto q
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jP {
		goto bc
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jQ
	if jQ != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bc:
	jR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jR {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jR + 1
ee:
	jS = 0
	jT = Fn561(m, ac, d)
	a = m.M
	if !(jS <= jT) {
		n4 = jO
		n5 = d
		n6 = ac
		n7 = jS
		goto ag
	}
	if jT == 0 {
		goto ef
	}
	jU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jU {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = jU + 1
eg:
	rv = *(*int32)(unsafe.Add(a, uint32(d)))
	eA = rv
	do = ac
eh:
	if 1073741823 < eA {
		B = do
		goto Q
	}
	jX = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jX
	if jX != 0 {
		B = do
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = do
Q:
	jY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jY {
		goto bd
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jZ
	if jZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bd:
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cc {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cc + 1
	if cc == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cc
	if cc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	j0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j0 {
		goto be
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j1
	if j1 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
be:
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j2 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j2 + 1
ei:
	rw = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[13])))
	rx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(rx)+72))
	if j4 == 0 {
		goto ej
	}
	ry = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, e, j3)
	a = m.M
	bK = ry
ek:
	if bK != 0 {
		goto el
	}
	eB = 0
	fd = l0
	fe = f
	ff = B
	fg = 1247
	fh = eB
	fi = eB
	fj = eB
	goto H
ef:
	jV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jV {
		B = d
		goto Q
	}
	jW = jV + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jW
	eA = jW
	do = d
	goto eh
ej:
	rz = m.Env.PyObject_GetAttr(m, e, j3)
	a = m.M
	bK = rz
	goto ek
el:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	j5 = 0
	ad = m.Env.PyObject_VectorcallMethod(m, rB, b+48, int32(-2147483645), j5)
	a = m.M
	Fn369(m, l0)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < j6 {
		goto bf
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = j7
	if j7 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bf:
	if ad == 0 {
		eC = 0
		k = e
		l = c
		n = f
		o = eC
		p = j5
		q = B
		r = 1247
		s = eC
		t = eC
		goto a
	}
	Fn369(m, f)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < j8 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = j8 + 1
em:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	j9 = 0
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[17])))
	cd = m.Env.PyObject_VectorcallMethod(m, rD, b+48, int32(-2147483646), j9)
	a = m.M
	Fn369(m, ad)
	a = m.M
	if cd == 0 {
		eD = 0
		k = e
		l = c
		n = ad
		o = eD
		p = j9
		q = B
		r = 1248
		s = eD
		t = eD
		goto a
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ka {
		goto bg
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kb
	if kb != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bg:
	kc = *(*int32)(unsafe.Add(a, uint32(cd)))
	if !(kc <= 1073741823) {
		dp = 0
		aY = dp
		aZ = e
		a0 = dp
		a1 = c
		a2 = cd
		a3 = dp
		a4 = dp
		a5 = B
		goto j
	}
	kd = kc + 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = kd
	cx = cd
	dL = 0
	dM = B
	dN = kd
	goto r
ea:
	rG = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	rH = m.G43
	if rG == rH {
		goto en
	}
	eG = 0
	ce = aw
	kj = b + 52
	kk = -2147483647
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eG
	z = Fn400(m, ce, kj, kk)
	a = m.M
	Fn369(m, eG)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kl {
		goto bh
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = km
	if km != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bh:
	eH = 0
	if z == eH {
		al = eH
		am = ke
		goto b
	}
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[21])))
	ax = Fn383(m, rJ)
	a = m.M
	if ax == 0 {
		nR = eH
		goto an
	}
	rK = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	rL = m.G43
	if rK == rL {
		goto ep
	}
	kr = b + 52
	eK = 0
	cf = ax
	ks = -2147483647
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	C = Fn400(m, cf, kr, ks)
	a = m.M
	Fn369(m, eK)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < kt {
		goto bi
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ku
	if ku != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bi:
	eL = 0
	if C == eL {
		nR = eL
		goto an
	}
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[22])))
	ae = Fn383(m, rN)
	a = m.M
	if ae == 0 {
		nQ = eL
		goto ao
	}
	rO = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[19])))
	rP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(rP)+72))
	if kw == 0 {
		goto er
	}
	rQ = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, e, kv)
	a = m.M
	bL = rQ
es:
	if bL != 0 {
		goto et
	}
	nV = ae
	nW = f
	nX = d
	nY = 1253
	nZ = C
	n0 = z
	goto ak
en:
	eE = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kf {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = kf + 1
eu:
	kg = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kg {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kg + 1
ev:
	kh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kh {
		goto bj
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ki
	if ki != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bj:
	eG = eF
	ce = eE
	kj = b + 48
	kk = 2
	goto eo
ep:
	eI = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kn {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kn + 1
ew:
	ko = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < ko {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = ko + 1
ex:
	kp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kp {
		goto bk
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kq
	if kq != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bk:
	kr = b + 48
	eK = eJ
	cf = eI
	ks = 2
	goto eq
er:
	rR = m.Env.PyObject_GetAttr(m, e, kv)
	a = m.M
	bL = rR
	goto es
et:
	rS = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	rT = m.G43
	if rS == rT {
		goto ey
	}
	eO = 0
	cg = ae
	kB = b + 48 | 4
	kC = -2147483645
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	x = Fn400(m, cg, kB, kC)
	a = m.M
	Fn369(m, eO)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kD {
		goto bl
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kE
	if kE != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bl:
	kF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kF {
		goto bm
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kG
	if kG != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bm:
	eP = 0
	if x == eP {
		nQ = eP
		goto ao
	}
	kH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	rU = m.G21
	if kH == rU {
		goto eA
	}
	rV = m.G20
	if kH != rV {
		goto eB
	}
	kI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if kI != 2 {
		ch = kI
		goto bn
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < kK {
		kL = kJ
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = kK + 1
	rW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	kL = rW
eC:
	eQ = *(*int32)(unsafe.Add(a, uint32(kL)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if kM <= 1073741823 {
		kT = kM
		eT = eQ
		kU = dq
		goto bo
	}
	ci = eQ
	cj = dq
bp:
	kV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kV {
		i = ci
		h = cj
		goto u
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kW
	if kW == 0 {
		k2 = ci
		k3 = cj
		k4 = x
		goto bq
	}
	i = ci
	h = cj
u:
	k5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < k5 {
		goto br
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = k6
	if k6 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
br:
	k7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < k7 {
		goto bs
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = k8
	if k8 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bs:
	k9 = 1255
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[21])))
	az = Fn383(m, r8)
	a = m.M
	if az == 0 {
		cp = eP
		cq = k9
		goto v
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	sa = m.G43
	if r9 == sa {
		goto eD
	}
	cl = az
	le = b + 52
	eX = 0
	lf = -2147483648
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eX
	g = Fn400(m, cl, le, lf)
	a = m.M
	Fn369(m, eX)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lg {
		goto bt
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = lh
	if lh != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bt:
	if g != 0 {
		goto eF
	}
	cp = 0
	cq = k9
v:
	k = e
	l = c
	n = f
	o = 0
	p = cp
	q = d
	r = cq
	s = i
	t = h
	goto a
ey:
	eM = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < kx {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = kx + 1
eG:
	ky = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < ky {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = ky + 1
eH:
	kz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kz {
		goto bu
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kA
	if kA != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bu:
	eO = eN
	cg = eM
	kB = b + 48
	kC = 4
	goto ez
bv:
	nK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nK {
		goto bw
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nL
	if nL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bw:
	nM = 1253
	ue = Fn555(m)
	a = m.M
	if ue != 0 {
		cr = ay
		cs = f
		ct = d
		cu = nM
		cv = C
		cw = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nJ
	nN = m.G1
	if ay != 0 {
		goto eI
	}
	nO = 30796
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nN + nO
	uf = m.G25
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	uh = m.Env.PyErr_Format(m, ug, nN+60307, b+32)
	a = m.M
	cr = ay
	cs = f
	ct = d
	cu = nM
	cv = C
	cw = z
	goto t
bq:
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
	i = k2
	h = k3
	goto u
eK:
	kX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kX {
		goto bx
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kY
	if kY != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bx:
	r4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(r4)+112))
	ay = m.T0[eU].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ay != 0 {
		goto eL
	}
	nJ = 0
	goto bv
by:
	dG = 0
	dH = 1253
	dI = C
	dJ = z
	dK = x
	goto s
eB:
	D = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if D != 0 {
		goto eK
	}
	goto by
bo:
	*(*int32)(unsafe.Add(a, uint32(eT))) = kT + 1
	ci = eT
	cj = kU
	goto bp
eM:
	dr = *(*int32)(unsafe.Add(a, uint32(x)+16))
	kR = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < kR {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = kR + 1
eN:
	eS = *(*int32)(unsafe.Add(a, uint32(x)+20))
	kS = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741824 <= kS {
		ci = eS
		cj = dr
		goto bp
	}
	kT = kS
	eT = eS
	kU = dr
	goto bo
bn:
	if ch < 3 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	rX = m.G1
	rY = m.G25
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	r0 = m.Env.PyErr_Format(m, rZ, rX+124907, b)
	a = m.M
	goto by
eA:
	kN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if kN == 2 {
		goto eM
	}
	ch = kN
	goto bn
eO:
	eR = 0
	kO = 1253
	if ch < eR {
		dG = eR
		dH = kO
		dI = C
		dJ = z
		dK = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	kP = m.G1
	if ch == 1 {
		goto eP
	}
	kQ = 30796
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kP + kQ
	r1 = m.G25
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	r3 = m.Env.PyErr_Format(m, r2, kP+60307, b+16)
	a = m.M
	dG = eR
	dH = kO
	dI = C
	dJ = z
	dK = x
	goto s
eP:
	kQ = 125401
	goto eQ
eL:
	ck = m.T0[eU].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ck == 0 {
		nJ = 1
		goto bv
	}
	kZ = 0
	r5 = m.T0[eU].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	r6 = Fn558(m, r5)
	a = m.M
	if !(kZ <= r6) {
		fk = ck
		cE = ay
		fl = f
		fm = d
		fn = 1253
		fo = C
		fp = z
		fq = D
		fr = 0
		fs = kZ
		goto G
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < k0 {
		i = ck
		h = ay
		goto u
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = k1
	if k1 != 0 {
		i = ck
		h = ay
		goto u
	}
	k2 = ck
	k3 = ay
	k4 = D
	goto bq
eD:
	eV = *(*int32)(unsafe.Add(a, uint32(az)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(az)+12))
	la = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < la {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = la + 1
eR:
	lb = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < lb {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = lb + 1
eS:
	lc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lc {
		goto bz
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ld
	if ld != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bz:
	cl = eV
	le = b + 48
	eX = eW
	lf = 1
	goto eE
eF:
	sb = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[23])))
	sc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(sc)+72))
	if lj == 0 {
		goto eT
	}
	sd = m.T0[lj].(func(*base.Module, int32, int32) int32)(m, h, li)
	a = m.M
	aA = sd
eU:
	if aA != 0 {
		goto eV
	}
	cp = g
	cq = 1256
	goto v
eT:
	se = m.Env.PyObject_GetAttr(m, h, li)
	a = m.M
	aA = se
	goto eU
eV:
	sf = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[23])))
	sg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(sg)+72))
	if ll == 0 {
		goto eW
	}
	sh = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, i, lk)
	a = m.M
	bf = sh
eX:
	if bf != 0 {
		goto eY
	}
	dA = 1256
	dB = aA
	dC = 0
S:
	aQ = f
	aR = g
	aS = d
	aT = dA
	aU = i
	aV = h
	aW = dB
	aX = dC
	goto g
eW:
	si = m.Env.PyObject_GetAttr(m, i, lk)
	a = m.M
	bf = si
	goto eX
w:
	k = e
	l = c
	n = f
	o = dD
	p = g
	q = d
	r = dE
	s = i
	t = h
	goto a
bA:
	dD = 0
	dE = 1259
	goto w
bB:
	Q = f
	R = g
	S = d
	T = nH
	U = i
	V = h
	W = nI
	goto c
eY:
	lm = 0
	ln = Fn632(m, aA, bf)
	a = m.M
	if !(lm <= ln) {
		bq = bf
		br = f
		bs = d
		bt = 1256
		bu = i
		bv = h
		bw = lm
		bx = aA
		by = g
		goto d
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lo {
		goto bC
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lp
	if lp != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bC:
	lq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lq {
		goto bD
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lr
	if lr != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bD:
	sj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(sj)+72))
	if ln == 0 {
		goto eZ
	}
	sk = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[24])))
	if ds == 0 {
		goto e0
	}
	sl = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, h, ls)
	a = m.M
	aB = sl
e1:
	if aB != 0 {
		goto e2
	}
	dD = 0
	dE = 1258
	goto w
T:
	k = e
	l = c
	n = f
	o = 0
	p = g
	q = d
	r = e5
	s = y
	t = w
	goto a
bE:
	aQ = f
	aR = g
	aS = d
	aT = 1267
	aU = y
	aV = w
	aW = aD
	aX = nG
	goto g
f:
	ty = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[23])))
	tz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(tz)+72))
	if mR == 0 {
		goto e3
	}
	tA = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, j, mQ)
	a = m.M
	bk = tA
e4:
	if bk != 0 {
		goto e5
	}
	k = e
	l = c
	n = f
	o = 0
	p = g
	q = d
	r = 1278
	s = j
	t = u
	goto a
bF:
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
	j = mO
	u = mP
	goto f
eZ:
	tb = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[23])))
	if ds == 0 {
		goto e6
	}
	tc = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, h, ms)
	a = m.M
	bj = tc
e7:
	if bj != 0 {
		goto e8
	}
	dD = 0
	dE = 1271
	goto w
e0:
	sm = m.Env.PyObject_GetAttr(m, h, ls)
	a = m.M
	aB = sm
	goto e1
e2:
	sn = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[24])))
	so = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(so)+72))
	if lu == 0 {
		goto e9
	}
	sp = m.T0[lu].(func(*base.Module, int32, int32) int32)(m, i, lt)
	a = m.M
	bg = sp
fa:
	lv = 1258
	lw = 0
	if bg != 0 {
		goto fb
	}
	bq = aB
	br = f
	bs = d
	bt = lv
	bu = i
	bv = h
	bw = lw
	bx = 0
	by = g
	goto d
e9:
	sq = m.Env.PyObject_GetAttr(m, i, lt)
	a = m.M
	bg = sq
	goto fa
fb:
	lx = Fn393(m, aB, bg)
	a = m.M
	if !(0 <= lx) {
		bq = aB
		br = f
		bs = d
		bt = lv
		bu = i
		bv = h
		bw = lw
		bx = bg
		by = g
		goto d
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ly {
		goto bG
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lz
	if lz != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bG:
	lA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lA {
		goto bH
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lB
	if lB != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bH:
	if lx == 0 {
		goto fc
	}
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[15])))
	af = Fn383(m, ss)
	a = m.M
	if af == 0 {
		goto bA
	}
	cm = m.Env.PyLong_FromLong(m, im)
	a = m.M
	if cm != 0 {
		goto fd
	}
	nH = 1259
	nI = af
	goto bB
fc:
	sz = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[24])))
	sA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(sA)+72))
	if lT == 0 {
		goto fe
	}
	sB = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, h, lS)
	a = m.M
	aC = sB
ff:
	if aC != 0 {
		goto fg
	}
	dD = 0
	dE = 1262
	goto w
fd:
	st = *(*int32)(unsafe.Add(a, uint32(af)+4))
	su = m.G43
	if st == su {
		goto fh
	}
	lG = b + 48 | 4
	e0 = 0
	lH = -2147483645
	cn = af
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cm
	ag = Fn400(m, cn, lG, lH)
	a = m.M
	Fn369(m, e0)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lI {
		goto bI
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lJ
	if lJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bI:
	lK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lK {
		goto bJ
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = lL
	if lL != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bJ:
	if ag == 0 {
		goto bA
	}
	Fn369(m, f)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lM {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = lM + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	lN = 0
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[17])))
	bM = m.Env.PyObject_VectorcallMethod(m, sy, b+48, int32(-2147483646), lN)
	a = m.M
	Fn369(m, ag)
	a = m.M
	if bM != 0 {
		goto fk
	}
	k = e
	l = c
	n = ag
	o = lN
	p = g
	q = d
	r = 1260
	s = i
	t = h
	goto a
fh:
	eY = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	lC = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < lC {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = lC + 1
fl:
	lD = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < lD {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = lD + 1
fm:
	lE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lE {
		goto bK
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lF
	if lF != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bK:
	lG = b + 48
	e0 = eZ
	lH = 4
	cn = eY
	goto fi
fk:
	lO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lO {
		goto bL
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lP
	if lP != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bL:
	lQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if !(lQ <= 1073741823) {
		aY = i
		aZ = e
		a0 = h
		a1 = c
		a2 = bM
		a3 = 0
		a4 = g
		a5 = d
		goto j
	}
	lR = lQ + 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lR
	bO = bM
	bP = i
	bQ = e
	bR = h
	bS = c
	cV = bM
	bT = 0
	bU = g
	bV = d
	cW = lR
	goto n
fe:
	sC = m.Env.PyObject_GetAttr(m, h, lS)
	a = m.M
	aC = sC
	goto ff
fg:
	sD = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[24])))
	sE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(sE)+72))
	if lV == 0 {
		goto fn
	}
	sF = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, i, lU)
	a = m.M
	bh = sF
fo:
	lW = 1262
	if bh != 0 {
		goto fp
	}
	dA = lW
	dB = aC
	dC = 0
	goto S
fn:
	sG = m.Env.PyObject_GetAttr(m, i, lU)
	a = m.M
	bh = sG
	goto fo
fp:
	e1 = Fn575(m, aC, bh)
	a = m.M
	if e1 < 0 {
		dA = lW
		dB = aC
		dC = bh
		goto S
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lX {
		goto bM
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lY
	if lY != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bM:
	lZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lZ {
		goto bN
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = l3
	if l3 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bN:
	if e1 != 0 {
		goto fq
	}
	w = h
fr:
	sH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(sH)+72))
	sI = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[23])))
	if l4 == 0 {
		goto fs
	}
	sJ = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, w, l5)
	a = m.M
	bi = sJ
ft:
	if e1 != 0 {
		goto fu
	}
	y = i
fv:
	if bi != 0 {
		goto fw
	}
	k = e
	l = c
	n = f
	o = 0
	p = g
	q = d
	r = 1265
	s = y
	t = w
	goto a
fq:
	w = i
	goto fr
fs:
	sK = m.Env.PyObject_GetAttr(m, w, l5)
	a = m.M
	bi = sK
	goto ft
fu:
	y = h
	goto fv
fw:
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[18])))
	l6 = Fn548(m, bi, sM, 1)
	a = m.M
	if !(0 <= l6) {
		Q = f
		R = g
		S = d
		T = 1265
		U = y
		V = w
		W = bi
		goto c
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < l7 {
		goto bO
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = l8
	if l8 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bO:
	sN = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[23])))
	sO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	du = *(*int32)(unsafe.Add(a, uint32(sO)+76))
	if l6 == 0 {
		goto fx
	}
	sP = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[18])))
	if du == 0 {
		goto fy
	}
	sQ = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, g, dt, l9)
	a = m.M
	ma = sQ
fz:
	if 0 <= ma {
		goto fA
	}
	e5 = 1266
	goto T
fx:
	s8 = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[25])))
	if du == 0 {
		goto fB
	}
	s9 = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, g, dt, mq)
	a = m.M
	mr = s9
fC:
	if 0 <= mr {
		j = y
		u = w
		goto f
	}
	e5 = 1269
	goto T
fy:
	sR = m.Env.PyObject_SetAttr(m, g, dt, l9)
	a = m.M
	ma = sR
	goto fz
fA:
	sS = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[23])))
	sT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(sT)+72))
	if mc == 0 {
		goto fD
	}
	sU = m.T0[mc].(func(*base.Module, int32, int32) int32)(m, y, mb)
	a = m.M
	ah = sU
fE:
	if ah != 0 {
		goto fF
	}
	e5 = 1267
	goto T
fD:
	sV = m.Env.PyObject_GetAttr(m, y, mb)
	a = m.M
	ah = sV
	goto fE
fF:
	sW = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[23])))
	sX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	me = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if me == 0 {
		goto fG
	}
	sY = m.T0[me].(func(*base.Module, int32, int32) int32)(m, w, md)
	a = m.M
	aD = sY
fH:
	if aD != 0 {
		goto fI
	}
	Q = f
	R = g
	S = d
	T = 1267
	U = y
	V = w
	W = ah
	goto c
fG:
	sZ = m.Env.PyObject_GetAttr(m, w, md)
	a = m.M
	aD = sZ
	goto fH
fI:
	s0 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[23])))
	s1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(s1)+76))
	if mg == 0 {
		goto fJ
	}
	s2 = m.T0[mg].(func(*base.Module, int32, int32, int32) int32)(m, w, mf, ah)
	a = m.M
	mh = s2
fK:
	if mh < 0 {
		nG = ah
		goto bE
	}
	mi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mi {
		goto bP
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mj
	if mj != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bP:
	s4 = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[23])))
	s5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(s5)+76))
	if ml == 0 {
		goto fL
	}
	s6 = m.T0[ml].(func(*base.Module, int32, int32, int32) int32)(m, y, mk, aD)
	a = m.M
	mm = s6
fM:
	mn = 0
	if mm < mn {
		nG = mn
		goto bE
	}
	mo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mo {
		j = y
		u = w
		goto f
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mp
	if mp == 0 {
		mN = aD
		mO = y
		mP = w
		goto bF
	}
	j = y
	u = w
	goto f
fJ:
	s3 = m.Env.PyObject_SetAttr(m, w, mf, ah)
	a = m.M
	mh = s3
	goto fK
fL:
	s7 = m.Env.PyObject_SetAttr(m, y, mk, aD)
	a = m.M
	mm = s7
	goto fM
fB:
	ta = m.Env.PyObject_SetAttr(m, g, dt, mq)
	a = m.M
	mr = ta
	goto fC
e6:
	td = m.Env.PyObject_GetAttr(m, h, ms)
	a = m.M
	bj = td
	goto e7
e8:
	mt = 0
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[18])))
	mu = Fn548(m, bj, tf, 1)
	a = m.M
	if !(mt <= mu) {
		dA = 1271
		dB = bj
		dC = mt
		goto S
	}
	mv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mv {
		goto bQ
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mw
	if mw != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bQ:
	tg = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[23])))
	th = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(th)+76))
	if mu == 0 {
		goto fN
	}
	ti = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[18])))
	if dw == 0 {
		goto fO
	}
	tj = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, g, dv, mx)
	a = m.M
	my = tj
fP:
	if 0 <= my {
		goto fQ
	}
	cp = g
	cq = 1272
	goto v
fR:
	mM = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = mM
	if mM != 0 {
		j = i
		u = h
		goto f
	}
	mN = aj
	mO = i
	mP = h
	goto bF
fN:
	tv = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[25])))
	if dw == 0 {
		goto fS
	}
	tw = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, g, dv, mK)
	a = m.M
	mL = tw
fT:
	if mL < 0 {
		goto fU
	}
	j = i
	u = h
	goto f
fO:
	tk = m.Env.PyObject_SetAttr(m, g, dv, mx)
	a = m.M
	my = tk
	goto fP
fQ:
	tl = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[25])))
	mz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mz {
		aj = ai
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = mz + 1
	tm = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[25])))
	mA = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mA {
		aj = dx
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = mA + 1
	aj = dx
bR:
	tn = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[23])))
	to = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(to)+76))
	if mC == 0 {
		goto fV
	}
	tp = m.T0[mC].(func(*base.Module, int32, int32, int32) int32)(m, h, mB, ai)
	a = m.M
	mD = tp
fW:
	if 0 <= mD {
		goto fX
	}
	aQ = f
	aR = g
	aS = d
	aT = 1273
	aU = i
	aV = h
	aW = ai
	aX = aj
	goto g
fV:
	tq = m.Env.PyObject_SetAttr(m, h, mB, ai)
	a = m.M
	mD = tq
	goto fW
fX:
	mE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mE {
		goto bS
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mF
	if mF != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bS:
	tr = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[23])))
	ts = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(ts)+76))
	if mH == 0 {
		goto fY
	}
	tt = m.T0[mH].(func(*base.Module, int32, int32, int32) int32)(m, i, mG, aj)
	a = m.M
	mI = tt
fZ:
	if 0 <= mI {
		goto f0
	}
	nH = 1273
	nI = aj
	goto bB
fY:
	tu = m.Env.PyObject_SetAttr(m, i, mG, aj)
	a = m.M
	mI = tu
	goto fZ
f0:
	mJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if mJ <= 1073741823 {
		goto fR
	}
	j = i
	u = h
	goto f
fS:
	tx = m.Env.PyObject_SetAttr(m, g, dv, mK)
	a = m.M
	mL = tx
	goto fT
fU:
	cp = g
	cq = 1275
	goto v
e3:
	tB = m.Env.PyObject_GetAttr(m, j, mQ)
	a = m.M
	bk = tB
	goto e4
e5:
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[25])))
	mS = 0
	mT = Fn548(m, bk, tD, mS)
	a = m.M
	if !(mS <= mT) {
		Q = f
		R = g
		S = d
		T = 1278
		U = j
		V = u
		W = bk
		goto c
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mU {
		goto bT
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mV
	if mV != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bT:
	tE = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[24])))
	tF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(tF)+72))
	if mT == 0 {
		goto f1
	}
	if dz == 0 {
		goto f2
	}
	tG = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, u, dy)
	a = m.M
	aE = tG
f3:
	if aE != 0 {
		goto f4
	}
	k = e
	l = c
	n = f
	o = 0
	p = g
	q = d
	r = 1279
	s = j
	t = u
	goto a
l:
	t0 = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[26])))
	t1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(t1)+72))
	if nm == 0 {
		goto f5
	}
	t2 = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, u, nl)
	a = m.M
	aF = t2
f6:
	if aF != 0 {
		goto f7
	}
	k = e
	l = c
	n = f
	o = 0
	p = g
	q = d
	r = 1283
	s = j
	t = u
	goto a
bU:
	m.Env.X_Py_Dealloc(m, nk)
	a = m.M
	goto l
f1:
	if dz == 0 {
		goto f8
	}
	tQ = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, u, dy)
	a = m.M
	bn = tQ
f9:
	if bn != 0 {
		goto ga
	}
	k = e
	l = c
	n = f
	o = 0
	p = g
	q = d
	r = 1281
	s = j
	t = u
	goto a
f2:
	tH = m.Env.PyObject_GetAttr(m, u, dy)
	a = m.M
	aE = tH
	goto f3
f4:
	tI = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[24])))
	tJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(tJ)+72))
	if mX == 0 {
		goto gb
	}
	tK = m.T0[mX].(func(*base.Module, int32, int32) int32)(m, j, mW)
	a = m.M
	bl = tK
gc:
	if bl != 0 {
		goto gd
	}
	Q = f
	R = g
	S = d
	T = 1279
	U = j
	V = u
	W = aE
	goto c
gb:
	tL = m.Env.PyObject_GetAttr(m, j, mW)
	a = m.M
	bl = tL
	goto gc
gd:
	bm = Fn592(m, aE, bl, 0)
	a = m.M
	if bm == 0 {
		aQ = f
		aR = g
		aS = d
		aT = 1279
		aU = j
		aV = u
		aW = bl
		aX = aE
		goto g
	}
	mY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < mY {
		goto bV
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = mZ
	if mZ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bV:
	m0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < m0 {
		goto bW
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = m1
	if m1 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bW:
	tM = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[24])))
	tN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(tN)+76))
	if m3 == 0 {
		goto ge
	}
	tO = m.T0[m3].(func(*base.Module, int32, int32, int32) int32)(m, g, m2, bm)
	a = m.M
	m4 = tO
gf:
	m5 = 0
	if m5 <= m4 {
		goto gg
	}
	aH = f
	aI = g
	aJ = d
	aK = 1279
	aL = j
	aM = u
	aN = bm
	aO = 0
	aP = m5
	goto h
ge:
	tP = m.Env.PyObject_SetAttr(m, g, m2, bm)
	a = m.M
	m4 = tP
	goto gf
gg:
	m6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < m6 {
		goto l
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = m7
	if m7 == 0 {
		nk = bm
		goto bU
	}
	goto l
f8:
	tR = m.Env.PyObject_GetAttr(m, u, dy)
	a = m.M
	bn = tR
	goto f9
ga:
	tS = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[24])))
	tT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(tT)+72))
	if m9 == 0 {
		goto gh
	}
	tU = m.T0[m9].(func(*base.Module, int32, int32) int32)(m, j, m8)
	a = m.M
	bo = tU
gi:
	if bo != 0 {
		goto gj
	}
	na = 0
gk:
	aH = f
	aI = g
	aJ = d
	aK = 1281
	aL = j
	aM = u
	aN = bn
	aO = na
	aP = 0
	goto h
gh:
	tV = m.Env.PyObject_GetAttr(m, j, m8)
	a = m.M
	bo = tV
	goto gi
gl:
	nb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nb {
		goto bX
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nc
	if nc != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bX:
	nd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nd {
		goto bY
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ne
	if ne != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bY:
	tW = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[24])))
	tX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(tX)+76))
	if ng == 0 {
		goto gm
	}
	tY = m.T0[ng].(func(*base.Module, int32, int32, int32) int32)(m, g, nf, bp)
	a = m.M
	nh = tY
gn:
	if 0 <= nh {
		goto gp
	}
	Q = f
	R = g
	S = d
	T = 1281
	U = j
	V = u
	W = bp
	goto c
gj:
	bp = Fn395(m, bn, bo, 0)
	a = m.M
	if bp != 0 {
		goto gl
	}
	na = bo
	goto gk
gm:
	tZ = m.Env.PyObject_SetAttr(m, g, nf, bp)
	a = m.M
	nh = tZ
	goto gn
gp:
	ni = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ni {
		goto l
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = nj
	if nj != 0 {
		goto l
	}
	nk = bp
	goto bU
f5:
	t3 = m.Env.PyObject_GetAttr(m, u, nl)
	a = m.M
	aF = t3
	goto f6
f7:
	t4 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[26])))
	t5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	no = *(*int32)(unsafe.Add(a, uint32(t5)+76))
	if no == 0 {
		goto gq
	}
	t6 = m.T0[no].(func(*base.Module, int32, int32, int32) int32)(m, g, nn, aF)
	a = m.M
	np = t6
gr:
	if 0 <= np {
		goto gs
	}
	Q = f
	R = g
	S = d
	T = 1283
	U = j
	V = u
	W = aF
	goto c
gq:
	t7 = m.Env.PyObject_SetAttr(m, g, nn, aF)
	a = m.M
	np = t7
	goto gr
gs:
	nq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < nq {
		goto bZ
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = nr
	if nr != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bZ:
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[9])))
	aG = Fn383(m, t9)
	a = m.M
	if aG == 0 {
		goto b0
	}
	ua = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ub = m.G43
	if ua == ub {
		goto gt
	}
	co = aG
	nw = b + 52
	e4 = 0
	nx = -2147483647
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e4
	ak = Fn400(m, co, nw, nx)
	a = m.M
	Fn369(m, e4)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ny {
		goto b1
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = nz
	if nz != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
b1:
	if ak == 0 {
		goto b0
	}
	Fn369(m, f)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < nA {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = nA + 1
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	nB = 0
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[17])))
	bN = m.Env.PyObject_VectorcallMethod(m, ud, b+48, int32(-2147483646), nB)
	a = m.M
	Fn369(m, ak)
	a = m.M
	if bN != 0 {
		goto gw
	}
	k = e
	l = c
	n = ak
	o = nB
	p = g
	q = d
	r = 1285
	s = j
	t = u
	goto a
b0:
	k = e
	l = c
	n = f
	o = 0
	p = g
	q = d
	r = 1284
	s = j
	t = u
	goto a
gt:
	e2 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	ns = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < ns {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = ns + 1
gx:
	nt = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < nt {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = nt + 1
gy:
	nu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nu {
		goto b2
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nv
	if nv != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
b2:
	co = e2
	nw = b + 48
	e4 = e3
	nx = 2
	goto gu
gw:
	nC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < nC {
		goto b3
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nD
	if nD != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b3:
	nE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if !(nE <= 1073741823) {
		aY = j
		aZ = e
		a0 = u
		a1 = c
		a2 = bN
		a3 = 0
		a4 = g
		a5 = d
		goto j
	}
	nF = nE + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = nF
	bO = bN
	bP = j
	bQ = e
	bR = u
	bS = c
	cV = bN
	bT = 0
	bU = g
	bV = d
	cW = nF
	goto n
eI:
	nO = 125401
	goto eJ
cb:
	ui = *(*int32)(unsafe.Add(a, uint32(cU)))
	bO = dS
	bP = dY
	bQ = dT
	bR = dZ
	bS = dU
	cV = cU
	bT = dV
	bU = dW
	bV = dX
	cW = ui
	goto n
}
func Fn1692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+91663)
	a = m.M
	return 0
}
func Fn7423(m *base.Module, l0 int32) int32 {
	a := m.M
	var nP, b, nQ, fV, nR, nS, nT, fW, fX, dp, ef, fY, fZ, f0, f1, f2 int32
	var f3, eg, nU, nV, nW, nX, eh, f4, ei, f5, nY, f6, ej, nZ, f7, n0 int32
	var f8, f9, ga, gb, gc, gd, ge, ek, C, cd, gf, gg, el, n1, n2, bt int32
	var dq, aN, n3, n4, gh, gi, n5, gj, gk, em, ce, n6, n7, en, dr, eo int32
	var ep, ds, dt, eq, er, du, es, n8, n9, gl, gm, dv, oa, dw, gn, gp int32
	var ob, gq, gr, et, dx, gs, oc, gt, gu, eu, ev, gv, gw, gx, gy, gz int32
	var ew, od, oe, of, gA, og, gB, cf, gC, gD, gE, gF, oh, oi, ex, oj int32
	var ok, ol, gG, gH, gI, gJ, gK, gL, gM, om, on, oo, op, oq, or, ey int32
	var os, ot, ou, ov, ez, ow, ox, gN, oy, oz, oA, oB, oC, oD, oE, oF int32
	var oG, oH, aO, eA, oI, oJ, oK, oL, oM, oN, dy, bu, gO, gP, oO, oP int32
	var oQ, gQ, gR, gS, oR, eB, oS, aP, gT, oT, gU, bv, gV, oU, oV, oW int32
	var gW, gX, gY, gZ, g0, oX, eC, oY, aQ, g1, oZ, g2, bw, g3, o0, o1 int32
	var o2, g4, g5, g6, g7, aR, o3, o4, o5, o6, o7, o8, g8, bx, by, o9 int32
	var pa, pb, pc, pd, eD, g9, bz, pe, pf, pg, ha, hb, hc, hd, he, hf int32
	var ph, eE, pi, aS, hg, pj, hh, bA, hi, pk, pl, pm, hj, hk, hl, hm int32
	var eF, pn, po, hn, pp, aT, ho, pq, hp, bB, hq, pr, ps, pt, hr, hs int32
	var ht, hu, pu, pv, Z, pw, px, py, pz, hv, hw, hx, hy, hz, eG, pA int32
	var pB, hA, pC, aU, hB, pD, hC, bC, hD, pE, pF, pG, hE, hF, hG, hH int32
	var hI, pH, pI, cg, pJ, pK, bD, hJ, hK, hL, hM, pL, pM, pN, hN, hO int32
	var hP, pO, pP, ch, pQ, pR, bE, hQ, hR, hS, hT, pS, pT, pU, hU, hV int32
	var ag, eH, hW, hX, pV, pW, pX, ci, pY, pZ, p0, p1, az, p2, cj, hY int32
	var hZ, p3, p4, p5, eI, h0, h1, ah, eJ, h2, h3, p6, p7, p8, ck, p9 int32
	var qa, qb, qc, aA, qd, cl, h4, h5, qe, qf, qg, h6, h7, ai, eK, h8 int32
	var h9, qh, qi, qj, cm, qk, ql, qm, qn, aB, qo, cn, ia, ib, qp, qq int32
	var qr, eL, ic, id, ie, dz, qs, ig, qt, qu, l, R, eM, ih, eN, ii int32
	var qv, qw, qx, ij, ik, qy, qz, qA, qB, qC, qD, il, qE, qF, im, in int32
	var io, ip, iq, qG, qH, qI, S, dA, qJ, eO, qK, qL, aV, ir, qM, qN int32
	var bF, qO, qP, eP, qQ, aW, is, co, it, iu, iv, iw, ix, cp, iy, iz int32
	var bG, iA, iB, iC, iD, iE, iF, qR, qS, qT, iG, iH, iI, iJ, iK, iL int32
	var aj, iM, iN, iO, qU, qV, qW, eQ, cq, qX, qY, qZ, q0, aC, q1, cr int32
	var iP, iQ, q2, q3, q4, iR, iS, iT, q5, q6, cs, bH, iU, iV, eR, iW int32
	var q7, q8, q9, iX, iY, ra, rb, aD, rc, iZ, rd, i0, re, rf, aX, i1 int32
	var i2, n, bI, i3, i4, i5, dB, q, bJ, i6, i7, D, eS, eT, eU, eV int32
	var i8, i9, ja, rg, r, jb, jc, jd, je, jf, jg, jh, rh, ri, ji, jj int32
	var jk, eW, rj, rk, aE, rl, jl, rm, jm, rn, ro, bK, jn, jo, aY, jp int32
	var jq, rp, rq, rr, jr, rs, rt, js, jt, ju, jv, ru, rv, aZ, rw, jw int32
	var jx, rx, ry, rz, jy, jz, jA, jB, jC, jD, jE, jF, rA, rB, a0, jG int32
	var jH, rC, rD, bL, eX, bM, jI, jJ, jK, jL, o, dC, jM, jN, jO, j int32
	var ct, jP, jQ, jR, eY, k, eZ, jS, rE, rF, i, jT, rG, rH, jU, jV int32
	var rI, rJ, jW, jX, jY, rK, rL, jZ, e0, cu, T, j0, j1, rM, rN, rO int32
	var j2, j3, rP, rQ, rR, e1, cv, rS, rT, rU, rV, ak, rW, cw, rX, rY int32
	var rZ, j4, r0, r1, j5, j6, j7, j8, dD, al, j9, ka, r2, r3, r4, e2 int32
	var cx, r5, r6, r7, r8, am, r9, cy, sa, sb, sc, kb, sd, se, kc, kd int32
	var ke, kf, a1, s, kg, kh, sf, sg, sh, ki, kj, si, sj, sk, kk, kl int32
	var sl, sm, sn, km, kn, so, sp, sq, e3, cz, sr, ss, st, su, an, sv int32
	var cA, sw, sx, sy, ko, sz, sA, kp, kq, kr, ks, kt, sB, sC, a2, sD int32
	var ku, kv, sE, sF, sG, kw, kx, ky, kz, kA, kB, kC, kD, sH, sI, a3 int32
	var kE, e4, sJ, sK, bN, bO, kF, kG, kH, kI, e5, kJ, p, kK, kL, kM int32
	var d, cB, kN, kO, f, a4, e6, kP, sL, sM, c, kQ, sN, sO, kR, kS int32
	var ao, kT, kU, sP, sQ, sR, sS, sT, sU, kV, sV, sW, kW, kX, kY, kZ int32
	var sX, sY, k0, k1, k2, sZ, s0, k3, dE, s1, s2, aF, s3, k4, s4, k5 int32
	var s5, s6, aG, k6, k7, s7, s8, s9, k8, ta, tb, k9, la, lb, lc, U int32
	var ld, le, tc, td, te, lf, lg, tf, tg, th, e7, cC, ti, tj, tk, tl int32
	var t, tm, e8, tn, to, lh, tp, tq, li, tr, ts, lj, lk, tt, tu, cD int32
	var tv, tw, tx, ll, ty, tz, lm, ln, lo, lp, aH, lq, lr, tA, tB, tC int32
	var e9, cE, tD, tE, tF, tG, a5, tH, cF, ls, tI, tJ, a6, lt, lu, tK int32
	var tL, tM, lv, tN, tO, lw, lx, ly, lz, lA, tP, tQ, a7, ap, lB, lC int32
	var tR, tS, tT, lD, lE, tU, tV, tW, fa, cG, tX, tY, tZ, t0, a8, t1 int32
	var cH, a9, lF, lG, lH, lI, t2, t3, t4, lJ, t5, t6, lK, lL, lM, lN int32
	var lO, t7, t8, ba, fb, aI, lP, lQ, t9, ua, ub, fc, cI, uc, ud, ue int32
	var uf, bb, ug, cJ, bc, lR, lS, lT, lU, uh, ui, uj, lV, uk, ul, lW int32
	var lX, lY, lZ, E, l1, l2, um, un, uo, l3, l4, up, uq, ur, l5, cK int32
	var us, ut, uu, uv, u, l6, uw, fd, ux, uy, l7, uz, uA, l8, uB, uC int32
	var l9, ma, uD, uE, cL, uF, uG, uH, mb, uI, uJ, mc, md, me, mf, aq int32
	var mg, mh, uK, uL, uM, mi, mj, uN, uO, uP, fe, cM, uQ, uR, uS, uT int32
	var ar, uU, cN, uV, uW, uX, mk, uY, uZ, ml, mm, mn, mo, as, mp, mq int32
	var u0, u1, u2, mr, ms, u3, u4, u5, ff, cO, u6, u7, u8, u9, at, va int32
	var cP, vb, vc, vd, mt, ve, vf, mu, mv, mw, mx, my, aJ, mz, mA, vg int32
	var vh, vi, fg, cQ, vj, vk, vl, vm, au, vn, cR, vo, vp, vq, mB, vr int32
	var vs, mC, mD, mE, mF, vt, vu, bd, vv, mG, mH, vw, vx, vy, mI, mJ int32
	var mK, mL, mM, mN, mO, mP, bP, mQ, mR, vz, vA, vB, fh, mS, mT, mU int32
	var fi, fj, mV, mW, fk, fl, mX, cS, cT, cU, mY, fm, V, W, X, Y int32
	var fn, fo, fp, fq, mZ, be, bf, bg, bh, bi, bj, dF, dG, dH, dI, m0 int32
	var aa, ab, ac, ad, ae, af, m1, m2, m3, m4, m5, fr, fs, ft, fu, fv int32
	var fw, dJ, dK, dL, dM, dN, dO, dP, fx, dQ, dR, dS, dT, dU, dV, dW int32
	var m6, m7, m8, m9, na, nb, nc, nd, ne, F, G, H, I, J, fy, fz int32
	var fA, fB, fC, fD, nf, fE, bQ, bR, bS, bT, bU, bV, v, w, x, y int32
	var z, A, B, bW, bX, bY, bZ, b0, b1, b2, b3, ng, cV, cW, cX, fF int32
	var K, L, N, O, P, Q, fG, nh, ni, aK, aL, aM, av, aw, ax, nj int32
	var nk, nl, nm, cY, fH, fI, fJ, fK, fL, fM, fN, fO, fP, bk, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, nn, no, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, np, nq, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, nr, ns, dh, di, dj, bl, dk, dl, dm, dn int32
	var do, nt, nu, d6, d7, d8, d9, ea, eb, ec, ed, nv, nw, bm, bn, bo int32
	var bp, bq, br, bs, nx, ny, nz, nA, nB, nC, nD, nE, nF, vC, vD, vE int32
	var fQ, fR, nG, nH, nI, nJ, g, e, h, vF, nK, vG, vH, fS, nL, ee int32
	var vI, nM, nN, vJ, vK, vL, vM, ay, vN, vO, nO, fT, fU int32
	var vP, vQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nY, p2, qd, qo, qJ, q1, rw, rW, r9, sv, sD, tm, tH, t1, ug, uw
	_, _, _, _ = uU, va, vn, vv
	nP = m.G0
	b = nP - 256
	m.G0 = b
	nQ = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[27])))
	if fV == 0 {
		goto bP
	}
	if fV != l0 {
		goto bQ
	}
	fT = 0
	fU = b
aa:
	m.G0 = fU + 256
	return fT
bP:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fW {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fW + 1
bR:
	fX = m.G1
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[27]))) = l0
	dp = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[28]))) = dp
	ef = 0
	if dp != 0 {
		goto bS
	}
	g = ef
	e = b
	h = 1
a:
	vF = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[27])))
	if nK == 0 {
		goto bT
	}
	vG = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[28])))
	if g^1|base.B2i32(vH == 0) != 0 {
		ee = nK
		goto bU
	}
	fS = m.G1
	Fn7445(m, fS+56582, h, fS+2426)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[27])))
	if nL == 0 {
		ay = e
		goto h
	}
	ee = nL
bU:
	vI = m.G1
	*(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[27]))) = 0
	nM = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < nM {
		ay = e
		goto h
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = nN
	if nN != 0 {
		ay = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	ay = e
h:
	vN = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[27])))
	if vO != 0 {
		goto bV
	}
	nO = -1
bW:
	fT = nO
	fU = ay
	goto aa
bQ:
	nR = m.G1
	nS = m.G6
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	m.Env.PyErr_SetString(m, nT, nR+123137)
	a = m.M
	fT = -1
	fU = b
	goto aa
bS:
	fY = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fY {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = fY + 1
bX:
	fZ = m.G1
	f0 = m.Env.PyImport_AddModuleRef(m, fZ+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[29]))) = f0
	if f0 == 0 {
		g = ef
		e = b
		h = 1
		goto a
	}
	f1 = m.G1
	f2 = m.Env.PyImport_AddModuleRef(m, f1+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[30]))) = f2
	if f2 == 0 {
		g = ef
		e = b
		h = 1
		goto a
	}
	f3 = 0
	eg = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[27])))
	nV = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[29])))
	nW = m.Env.PyObject_SetAttrString(m, nU, eg+106005, nV)
	a = m.M
	if !(f3 <= nW) {
		g = f3
		e = b
		h = 1
		goto a
	}
	nX = m.G7
	eh = *(*int32)(unsafe.Add(a, uint32(nX)))
	if eh&-65536 == 51314688 {
		goto bY
	}
	f4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eh)>>(uint(f4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ei = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ei + 56587
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ei + 61814
	f5 = b + 48
	nY = m.Env.PyOS_snprintf(m, f5, int32(200), ei+92658, b+f4)
	a = m.M
	f6 = 1
	ej = 0
	nZ = m.Env.PyErr_WarnEx(m, ej, f5, f6)
	a = m.M
	if nZ < ej {
		g = ej
		e = b
		h = f6
		goto a
	}
bY:
	f7 = 0
	n0 = m.G1
	f8 = m.Env.PyTuple_New(m, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[31]))) = f8
	if f8 == 0 {
		g = f7
		e = b
		h = 1
		goto a
	}
	f9 = 0
	ga = m.G1
	gb = m.Env.PyBytes_FromStringAndSize(m, ga+125401, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[32]))) = gb
	if gb == 0 {
		g = f9
		e = b
		h = 1
		goto a
	}
	gc = 0
	gd = m.G1
	ge = m.Env.PyUnicode_FromStringAndSize(m, gd+125401, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[33]))) = ge
	if ge == 0 {
		g = gc
		e = b
		h = 1
		goto a
	}
	ek = 0
	C = m.Env.PyBytes_FromStringAndSize(m, ek, int32(2483))
	a = m.M
	if C == ek {
		g = ek
		e = b
		h = 1
		goto a
	}
	cd = C + 16
	gf = 0
	gg = gf
	el = gf
bZ:
	n1 = m.G1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(n1+409856+el))))
	bt = gg
	dq = n2 | 65280
	aN = el + 1
b0:
	if dq&1 == 0 {
		goto b1
	}
	n3 = m.G1
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(n3+409856+aN))))
	*(*uint8)(unsafe.Add(a, uint32(cd+bt))) = uint8(n4)
	gh = 1
	ds = bt + gh
	dt = aN + gh
b2:
	if 2483 <= uint32(ds) {
		goto b3
	}
	if dq&512 == 0 {
		gg = ds
		el = dt
		goto bZ
	}
	bt = ds
	dq = int32(uint32(dq) >> 1)
	aN = dt
	goto b0
b3:
	if dt != 1797 {
		goto b4
	}
	eq = 0
	er = eq
	du = eq
	es = eq
b5:
	n8 = m.G1
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(n8+409248+du))))
	gl = n9 & 511
	gm = 0
	dv = m.Env.PyUnicode_DecodeUTF8(m, cd+er, gl, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dv
	if dv == gm {
		dw = dv
		goto ab
	}
	if uint32(es) < 29 {
		dw = dv
		goto ab
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dw = oa
ab:
	if dw != 0 {
		goto b6
	}
	gn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gn {
		goto u
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gp
	if gp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	g = 0
	e = b
	h = 1
	goto a
b1:
	gi = aN + 2
	n5 = m.G1
	gj = n5 + 409856 + aN
	gk = int32(*(*int8)(unsafe.Add(a, uint32(gj))))
	em = gk & 255
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(gj+1))))
	if gk <= -1 {
		goto b7
	}
	en = gi
	dr = ce
	eo = em
ac:
	ep = dr + 3
	if ep == 0 {
		goto b8
	}
	base.MemoryCopy(m, cd+bt, cd+(bt-(eo+dr))+-3, ep)
b8:
	ds = ep + bt
	dt = en
	goto b2
b7:
	if !(base.I32_extend8_s(ce) < 0) {
		en = gi
		dr = ce & 31
		eo = ce<<2&384 + em
		goto ac
	}
	n6 = m.G1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(n6+409856+aN+2))))
	en = aN + 3
	dr = n7
	eo = ce<<7&16256 + em
	goto ac
ad:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	g = nI
	e = b
	h = nJ
	goto a
b4:
	vC = m.G1
	vD = m.G6
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	m.Env.PyErr_SetString(m, vE, vC+90949)
	a = m.M
	fQ = 1
	fR = 0
	nG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nG {
		g = fR
		e = b
		h = fQ
		goto a
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nH
	if nH != 0 {
		g = fR
		e = b
		h = fQ
		goto a
	}
	nI = fR
	nJ = fQ
	goto ad
b9:
	et = gq
	dx = -60
ca:
	gs = m.G1
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(gs+409792+dx+60))))
	gt = oc & 127
	gu = m.Env.PyBytes_FromStringAndSize(m, cd+et, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gs+969684+dx+788))) = gu
	if gu != 0 {
		goto cb
	}
	eu = 1
	ev = 0
	gv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gv {
		g = ev
		e = b
		h = eu
		goto a
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gw
	if gw == 0 {
		nI = ev
		nJ = eu
		goto ad
	}
	g = ev
	e = b
	h = eu
	goto a
b6:
	ob = m.G1
	*(*int32)(unsafe.Add(a, uint32(ob+969684+du+192))) = dw
	gq = er + gl
	gr = es + 1
	if gr != 134 {
		er = gq
		du = du + 4
		es = gr
		goto b5
	}
	goto b9
cc:
	gy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gy {
		goto ae
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gz
	if gz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	ew = 192
cd:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od+969684+ew)))
	of = m.Env.PyObject_Hash(m, oe)
	a = m.M
	if of == -1 {
		goto u
	}
	gA = ew + 4
	if gA != 788 {
		ew = gA
		goto cd
	}
	og = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = og
	gB = 1
	cf = m.Env.PyTuple_Pack(m, gB, b)
	a = m.M
	if cf == 0 {
		goto ce
	}
	gC = m.G1
	gD = Fn7424(m, 0, gC+793008, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[34]))) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gE {
		ex = gD
		goto cf
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = gF
	if gF != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
cg:
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[34])))
	ex = oi
cf:
	if ex != 0 {
		gG = ex
		goto af
	}
ce:
	oj = m.Env.PyErr_Occurred(m)
	a = m.M
	if oj == 0 {
		goto ch
	}
	g = gB
	e = b
	h = 1
	goto a
cb:
	gx = dx + 4
	if gx != 0 {
		et = et + gt
		dx = gx
		goto ca
	}
	goto cc
af:
	gH = m.G1
	gI = 0
	gJ = Fn7424(m, gG, gH+793096, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[35]))) = gJ
	if gJ == gI {
		goto ci
	}
	gK = m.G1
	gL = 0
	gM = Fn7424(m, gL, gK+793116, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[36]))) = gM
	if gM != 0 {
		goto cj
	}
ci:
	om = m.Env.PyErr_Occurred(m)
	a = m.M
	if om != 0 {
		goto b
	}
cj:
	on = m.Env.PyErr_Occurred(m)
	a = m.M
	if on != 0 {
		goto b
	}
	oo = m.Env.PyErr_Occurred(m)
	a = m.M
	if oo != 0 {
		goto b
	}
	op = m.Env.PyErr_Occurred(m)
	a = m.M
	if op != 0 {
		goto b
	}
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[37])))
	if or == 0 {
		goto ck
	}
	ey = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[27])))
	ot = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[38])))
	ou = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[39])))
	ov = m.Env.PyObject_SetAttr(m, os, ot, ou)
	a = m.M
	if ov < 0 {
		goto b
	}
ck:
	ez = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ez == 0 {
		goto b
	}
	ow = m.G1
	ox = m.Env.PyDict_GetItemString(m, ez, ow+56587)
	a = m.M
	if ox != 0 {
		goto cl
	}
	gN = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[27])))
	oz = m.Env.PyDict_SetItemString(m, ez, gN+56587, oy)
	a = m.M
	if oz < 0 {
		goto b
	}
cl:
	oA = Fn7425(m)
	a = m.M
	if oA < 0 {
		goto b
	}
	oB = Fn7426(m)
	a = m.M
	if oB < 0 {
		goto b
	}
	oC = Fn7427(m)
	a = m.M
	if oC < 0 {
		goto b
	}
	oD = Fn7428(m)
	a = m.M
	if oD < 0 {
		goto b
	}
	oE = Fn7429(m)
	a = m.M
	if oE < 0 {
		goto b
	}
	oF = Fn7430(m)
	a = m.M
	if oF < 0 {
		goto b
	}
	oG = Fn7431(m)
	a = m.M
	if oG < 0 {
		goto b
	}
	oH = Fn7432(m)
	a = m.M
	if oH < 0 {
		goto b
	}
	aO = 1
	eA = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[28])))
	oJ = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[40])))
	oK = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[41])))
	oL = m.Env.PyDict_SetItem(m, oI, oJ, oK)
	a = m.M
	if 0 <= oL {
		goto cm
	}
	g = aO
	e = b
	h = 3
	goto a
ch:
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[34])))
	gG = ol
	goto af
b:
	nF = 1
	g = nF
	e = b
	h = nF
	goto a
cm:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[42])))
	dy = 0
	bu = Fn7433(m, oN, dy, dy, dy, dy)
	a = m.M
	if bu == 0 {
		g = aO
		e = b
		h = 13
		goto a
	}
	gO = 0
	gP = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[28])))
	oP = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[42])))
	oQ = m.Env.PyDict_SetItem(m, oO, oP, bu)
	a = m.M
	if gO <= oQ {
		goto cn
	}
	av = bu
	aw = 13
	ax = gO
i:
	nj = av
	nk = aw
	nl = 0
	nm = ax
co:
	cY = 0
	fH = nj
	fI = nk
	fJ = cY
	fK = cY
	fL = nl
	fM = nm
	fN = cY
	fO = cY
	fP = cY
ag:
	bk = fH
	b4 = fI
	b5 = fJ
	b6 = 0
	b7 = fK
	b8 = fL
	b9 = fM
	ca = fN
	cb = fO
	cc = fP
p:
	nn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < nn {
		goto ah
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = no
	if no != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ah:
	if b6 == 0 {
		cZ = b4
		c0 = b5
		c1 = b7
		c2 = b8
		c3 = b9
		c4 = ca
		c5 = cb
		c6 = cc
		goto v
	}
	dX = b4
	dY = b5
	dZ = b6
	d0 = b7
	d1 = b8
	d2 = b9
	d3 = ca
	d4 = cb
	d5 = cc
cp:
	np = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < np {
		cZ = dX
		c0 = dY
		c1 = d0
		c2 = d1
		c3 = d2
		c4 = d3
		c5 = d4
		c6 = d5
		goto v
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = nq
	if nq != 0 {
		cZ = dX
		c0 = dY
		c1 = d0
		c2 = d1
		c3 = d2
		c4 = d3
		c5 = d4
		c6 = d5
		goto v
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	cZ = dX
	c0 = dY
	c1 = d0
	c2 = d1
	c3 = d2
	c4 = d3
	c5 = d4
	c6 = d5
v:
	if c4 == 0 {
		dh = aO
		di = b
		dj = cZ
		bl = c0
		dk = c1
		dl = c2
		dm = c3
		dn = c5
		do = c6
		goto w
	}
	c7 = aO
	c8 = b
	c9 = cZ
	da = c0
	db = c1
	dc = c2
	dd = c3
	de = c4
	df = c5
	dg = c6
ai:
	nr = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nr {
		dh = c7
		di = c8
		dj = c9
		bl = da
		dk = db
		dl = dc
		dm = dd
		dn = df
		do = dg
		goto w
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = ns
	if ns != 0 {
		dh = c7
		di = c8
		dj = c9
		bl = da
		dk = db
		dl = dc
		dm = dd
		dn = df
		do = dg
		goto w
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	dh = c7
	di = c8
	dj = c9
	bl = da
	dk = db
	dl = dc
	dm = dd
	dn = df
	do = dg
w:
	if bl == 0 {
		goto x
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < nt {
		goto x
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = nu
	if nu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
x:
	if dk == 0 {
		bm = dh
		bn = di
		bo = dj
		bp = dl
		bq = dm
		br = dn
		bs = do
		goto y
	}
	d6 = dh
	d7 = di
	d8 = dj
	d9 = dk
	ea = dl
	eb = dm
	ec = dn
	ed = do
cq:
	nv = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < nv {
		bm = d6
		bn = d7
		bo = d8
		bp = ea
		bq = eb
		br = ec
		bs = ed
		goto y
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = nw
	if nw != 0 {
		bm = d6
		bn = d7
		bo = d8
		bp = ea
		bq = eb
		br = ec
		bs = ed
		goto y
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	bm = d6
	bn = d7
	bo = d8
	bp = ea
	bq = eb
	br = ec
	bs = ed
y:
	if br == 0 {
		goto z
	}
	nx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nx {
		goto z
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ny
	if ny != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
z:
	if bs == 0 {
		goto A
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < nz {
		goto A
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = nA
	if nA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
A:
	if bp == 0 {
		goto B
	}
	nB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < nB {
		goto B
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = nC
	if nC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
B:
	if bq == 0 {
		g = bm
		e = bn
		h = bo
		goto a
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nD {
		g = bm
		e = bn
		h = bo
		goto a
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nE
	if nE != 0 {
		g = bm
		e = bn
		h = bo
		goto a
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	g = bm
	e = bn
	h = bo
	goto a
cn:
	gQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gQ {
		goto aj
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gR
	if gR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aj:
	gS = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oR
	eB = 0
	oS = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[44])))
	aP = Fn7433(m, oS, b+48, 1, eB, eB)
	a = m.M
	if aP == 0 {
		g = 1
		e = b
		h = 14
		goto a
	}
	gT = 14
	oT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[43])))
	bv = Fn7434(m, aP, gU)
	a = m.M
	if bv == 0 {
		aK = aP
		aL = gT
		aM = eB
		goto j
	}
	gV = 0
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[28])))
	oW = m.Env.PyDict_SetItem(m, oV, gU, bv)
	a = m.M
	if oW < gV {
		V = aP
		W = gT
		X = bv
		Y = gV
		goto f
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gW {
		goto ak
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gX
	if gX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ak:
	gY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gY {
		goto al
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gZ
	if gZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
al:
	g0 = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oX
	eC = 0
	oY = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[46])))
	aQ = Fn7433(m, oY, b+48, 1, eC, eC)
	a = m.M
	if aQ != 0 {
		goto cr
	}
	g = 1
	e = b
	h = 15
	goto a
j:
	nj = aK
	nk = aL
	nl = aM
	nm = 0
	goto co
am:
	av = nh
	aw = ni
	ax = 0
	goto i
d:
	fG = 0
	dX = K
	dY = L
	dZ = N
	d0 = O
	d1 = fG
	d2 = fG
	d3 = P
	d4 = Q
	d5 = fG
	goto cp
n:
	fF = 0
	K = cV
	L = fF
	N = cW
	O = fF
	P = cX
	Q = fF
	goto d
l:
	ng = 0
	bk = bW
	b4 = bX
	b5 = ng
	b6 = bY
	b7 = bZ
	b8 = b0
	b9 = b1
	ca = ng
	cb = b2
	cc = b3
	goto p
c:
	bW = v
	bX = w
	bY = x
	bZ = y
	b0 = z
	b1 = A
	b2 = 0
	b3 = B
	goto l
m:
	v = bQ
	w = bR
	x = bS
	y = bT
	z = bU
	A = bV
	B = 0
	goto c
C:
	bQ = S
	bR = ir
	bS = l
	bT = aV
	bU = fE
	bV = 0
	goto m
D:
	nf = 0
	bW = fy
	bX = fz
	bY = fA
	bZ = nf
	b0 = fB
	b1 = fC
	b2 = nf
	b3 = fD
	goto l
e:
	fy = F
	fz = G
	fA = H
	fB = I
	fC = J
	fD = 0
	goto D
an:
	ne = 0
	bk = m6
	b4 = m7
	b5 = ne
	b6 = m8
	b7 = ne
	b8 = m9
	b9 = na
	ca = nb
	cb = nc
	cc = nd
	goto p
q:
	m6 = dQ
	m7 = dR
	m8 = dS
	m9 = dT
	na = dU
	nb = dV
	nc = 0
	nd = dW
	goto an
ao:
	K = jk
	L = 0
	N = q
	O = r
	P = D
	Q = eW
	goto d
r:
	fx = 0
	bk = dJ
	b4 = dK
	b5 = fx
	b6 = dL
	b7 = dM
	b8 = dN
	b9 = dO
	ca = dP
	cb = fx
	cc = fx
	goto p
E:
	dJ = fr
	dK = fs
	dL = ft
	dM = fu
	dN = 0
	dO = fv
	dP = fw
	goto r
ap:
	m5 = 0
	K = m1
	L = m2
	N = m3
	O = m5
	P = m4
	Q = m5
	goto d
g:
	dJ = aa
	dK = ab
	dL = ac
	dM = ad
	dN = ae
	dO = 0
	dP = af
	goto r
s:
	m0 = 0
	bQ = dF
	bR = dG
	bS = dH
	bT = dI
	bU = m0
	bV = m0
	goto m
k:
	v = be
	w = bf
	x = bg
	y = bh
	z = bi
	A = 0
	B = bj
	goto c
F:
	mZ = 0
	K = fn
	L = mZ
	N = fo
	O = fp
	P = fq
	Q = mZ
	goto d
f:
	F = V
	G = W
	H = X
	I = Y
	J = 0
	goto e
cr:
	g1 = 15
	oZ = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[45])))
	bw = Fn7434(m, aQ, g2)
	a = m.M
	if bw == 0 {
		aK = aQ
		aL = g1
		aM = eC
		goto j
	}
	g3 = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[28])))
	o2 = m.Env.PyDict_SetItem(m, o1, g2, bw)
	a = m.M
	if o2 < g3 {
		V = aQ
		W = g1
		X = bw
		Y = g3
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g4 {
		goto aq
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g5
	if g5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aq:
	g6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g6 {
		goto ar
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g7
	if g7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ar:
	aR = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o4
	vP = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vP
	o5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o6
	o7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[53])))
	g8 = 0
	bx = Fn7433(m, o8, b+48, 7, g8, g8)
	a = m.M
	if bx == 0 {
		g = 1
		e = b
		h = 16
		goto a
	}
	by = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pa
	vQ = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vQ
	pb = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pd
	eD = 0
cs:
	g9 = *(*int32)(unsafe.Add(a, uint32(b+48+eD)))
	bz = Fn7434(m, bx, g9)
	a = m.M
	if bz == 0 {
		goto as
	}
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[28])))
	pg = m.Env.PyDict_SetItem(m, pf, g9, bz)
	a = m.M
	if pg < 0 {
		goto as
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ha {
		goto at
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hb
	if hb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
at:
	hc = eD + 4
	if hc != 28 {
		eD = hc
		goto cs
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hd {
		goto au
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = he
	if he != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
au:
	hf = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ph
	eE = 0
	pi = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[55])))
	aS = Fn7433(m, pi, b+48, 1, eE, eE)
	a = m.M
	if aS != 0 {
		goto ct
	}
	g = 1
	e = b
	h = 17
	goto a
cu:
	if q == n {
		goto cv
	}
	jh = 0
	rh = m.G1
	ri = m.Env.PyDict_SetItemString(m, r, rh+106098, n)
	a = m.M
	if ri < jh {
		aa = n
		ab = dB
		ac = q
		ad = r
		ae = jh
		af = D
		goto g
	}
cv:
	ji = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ji {
		goto av
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jj
	if jj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	jk = 103
	eW = 0
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[42])))
	aE = Fn7435(m, rk)
	a = m.M
	if aE == eW {
		goto ao
	}
	rl = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[56])))
	rm = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(rm)+72))
	if jm == 0 {
		goto cw
	}
	rn = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, aE, jl)
	a = m.M
	bK = rn
cx:
	if bK == 0 {
		K = jk
		L = aE
		N = q
		O = r
		P = D
		Q = eW
		goto d
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jn {
		goto aw
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jo
	if jo != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	aY = Fn7436(m, bK, b+52, -2147483648)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jp {
		goto ax
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jq
	if jq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ax:
	if aY == 0 {
		goto ao
	}
	rp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rq = m.G9
	rr = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[57])))
	if rp != rq {
		goto cy
	}
	rs = m.Env.PyDict_SetItem(m, r, jr, aY)
	a = m.M
	js = rs
cz:
	jt = 0
	if jt <= js {
		goto cA
	}
	fr = aY
	fs = 103
	ft = q
	fu = r
	fv = jt
	fw = D
	goto E
ay:
	dQ = jb
	dR = jc
	dS = jd
	dT = je
	dU = jf
	dV = jg
	dW = 0
	goto q
cB:
	i8 = 0
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[58])))
	rg = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[59])))
	r = Fn7438(m, D, q, ja, ja, rg, i8)
	a = m.M
	if r != 0 {
		goto cu
	}
	jb = n
	jc = dB
	jd = q
	je = i8
	jf = 0
	jg = D
	goto ay
G:
	F = eS
	G = eT
	H = eU
	I = 0
	J = eV
	goto e
az:
	hy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hy {
		goto aA
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hz
	if hz != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aA:
	if hx == 0 {
		goto t
	}
	eG = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[61])))
	hA = 1
	pC = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[62])))
	aU = Fn7433(m, pB, b+48, hA, pC, hA)
	a = m.M
	if aU != 0 {
		goto cC
	}
	g = 1
	e = b
	h = 22
	goto a
as:
	eS = bx
	eT = 16
	eU = bz
	eV = 0
	goto G
ct:
	hg = 17
	pj = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[54])))
	bA = Fn7434(m, aS, hh)
	a = m.M
	if bA == 0 {
		aK = aS
		aL = hg
		aM = eE
		goto j
	}
	hi = 0
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[28])))
	pm = m.Env.PyDict_SetItem(m, pl, hh, bA)
	a = m.M
	if pm < hi {
		V = aS
		W = hg
		X = bA
		Y = hi
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hj {
		goto aB
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hk
	if hk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aB:
	hl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hl {
		goto aC
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hm
	if hm != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aC:
	eF = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[64])))
	hn = 1
	pp = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[65])))
	aT = Fn7433(m, po, b+48, hn, pp, hn)
	a = m.M
	if aT == 0 {
		g = 1
		e = b
		h = 19
		goto a
	}
	ho = 19
	pq = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[63])))
	bB = Fn7434(m, aT, hp)
	a = m.M
	if bB == 0 {
		nh = aT
		ni = ho
		goto am
	}
	hq = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[28])))
	pt = m.Env.PyDict_SetItem(m, ps, hp, bB)
	a = m.M
	if pt < hq {
		V = aT
		W = ho
		X = bB
		Y = hq
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hr {
		goto aD
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hs
	if hs != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aD:
	ht = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ht {
		goto aE
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hu
	if hu != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aE:
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[47])))
	Z = Fn7435(m, pv)
	a = m.M
	if Z == 0 {
		g = 1
		e = b
		h = 21
		goto a
	}
	pw = m.G31
	if Z == pw {
		goto aF
	}
	px = m.G30
	if Z == px {
		goto aF
	}
	py = m.G5
	if Z != py {
		goto cD
	}
aF:
	pz = m.G31
	hx = base.B2i32(Z == pz)
	goto az
cD:
	hv = 0
	hw = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if hv <= hw {
		hx = hw
		goto az
	}
	av = Z
	aw = 21
	ax = hv
	goto i
t:
	hI = 24
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[50])))
	cg = Fn7435(m, pI)
	a = m.M
	if cg != 0 {
		goto cE
	}
	g = 1
	e = b
	h = hI
	goto a
cC:
	hB = 22
	pD = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[60])))
	bC = Fn7434(m, aU, hC)
	a = m.M
	if bC == 0 {
		nh = aU
		ni = hB
		goto am
	}
	hD = 0
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[28])))
	pG = m.Env.PyDict_SetItem(m, pF, hC, bC)
	a = m.M
	if pG < hD {
		V = aU
		W = hB
		X = bC
		Y = hD
		goto f
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hE {
		goto aG
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hF
	if hF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aG:
	hG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hG {
		goto t
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hH
	if hH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto t
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pK
	bD = Fn7436(m, cg, b+52, -2147483647)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hJ {
		goto aH
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hK
	if hK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aH:
	if bD == 0 {
		g = 1
		e = b
		h = hI
		goto a
	}
	hL = 0
	hM = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[28])))
	pM = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[66])))
	pN = m.Env.PyDict_SetItem(m, pL, pM, bD)
	a = m.M
	if !(hL <= pN) {
		av = bD
		aw = 24
		ax = hL
		goto i
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hN {
		goto aI
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hO
	if hO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aI:
	hP = 25
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[50])))
	ch = Fn7435(m, pP)
	a = m.M
	if ch == 0 {
		g = 1
		e = b
		h = hP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pR
	bE = Fn7436(m, ch, b+52, -2147483647)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hQ {
		goto aJ
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hR
	if hR != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aJ:
	if bE == 0 {
		g = 1
		e = b
		h = hP
		goto a
	}
	hS = 0
	hT = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[28])))
	pT = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[67])))
	pU = m.Env.PyDict_SetItem(m, pS, pT, bE)
	a = m.M
	if !(hS <= pU) {
		av = bE
		aw = 25
		ax = hS
		goto i
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hU {
		goto aK
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hV
	if hV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aK:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		g = 1
		e = b
		h = 28
		goto a
	}
	eH = 0
	hW = 28
	hX = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[68])))
	pW = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[69])))
	pX = m.Env.PyDict_SetItem(m, ag, pV, pW)
	a = m.M
	if pX < eH {
		aK = ag
		aL = hW
		aM = eH
		goto j
	}
	ci = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[70])))
	pZ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[59])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[28])))
	p1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[71])))
	az = Fn7437(m, ci+792768, 8, pY, pZ, p0, p1)
	a = m.M
	if az == 0 {
		aK = ag
		aL = hW
		aM = eH
		goto j
	}
	p2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ag
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cj + 1
	if cj == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cj
	if cj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
H:
	hY = 0
	hZ = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[28])))
	p4 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[70])))
	p5 = m.Env.PyDict_SetItem(m, p3, p4, az)
	a = m.M
	if !(hY <= p5) {
		eI = 0
		K = 28
		L = eI
		N = az
		O = eI
		P = hY
		Q = eI
		goto d
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h0 {
		goto aL
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h1
	if h1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aL:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		g = 1
		e = b
		h = 43
		goto a
	}
	eJ = 0
	h2 = 43
	h3 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[68])))
	p7 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[69])))
	p8 = m.Env.PyDict_SetItem(m, ah, p6, p7)
	a = m.M
	if p8 < eJ {
		cV = h2
		cW = ah
		cX = eJ
		goto n
	}
	ck = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[72])))
	qa = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[59])))
	qb = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[28])))
	qc = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[73])))
	aA = Fn7437(m, ck+792784, 8, p9, qa, qb, qc)
	a = m.M
	if aA == 0 {
		cV = h2
		cW = ah
		cX = eJ
		goto n
	}
	qd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = ah
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cl + 1
	if cl == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cl
	if cl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	h4 = 0
	h5 = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[28])))
	qf = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[72])))
	qg = m.Env.PyDict_SetItem(m, qe, qf, aA)
	a = m.M
	if !(h4 <= qg) {
		av = aA
		aw = 43
		ax = h4
		goto i
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h6 {
		goto aM
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h7
	if h7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		g = 1
		e = b
		h = 55
		goto a
	}
	eK = 0
	h8 = 55
	h9 = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[68])))
	qi = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[69])))
	qj = m.Env.PyDict_SetItem(m, ai, qh, qi)
	a = m.M
	if qj < eK {
		aK = ai
		aL = h8
		aM = eK
		goto j
	}
	cm = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[74])))
	ql = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[59])))
	qm = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[28])))
	qn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[75])))
	aB = Fn7437(m, cm+792800, 8, qk, ql, qm, qn)
	a = m.M
	if aB == 0 {
		aK = ai
		aL = h8
		aM = eK
		goto j
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = ai
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cn + 1
	if cn == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cn
	if cn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	ia = 0
	ib = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[28])))
	qq = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[74])))
	qr = m.Env.PyDict_SetItem(m, qp, qq, aB)
	a = m.M
	if !(ia <= qr) {
		eL = 0
		K = 55
		L = eL
		N = aB
		O = eL
		P = ia
		Q = eL
		goto d
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ic {
		goto aN
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = id
	if id != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	ie = 0
	dz = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[31])))
	ig = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[76])))
	qt = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[59])))
	qu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[77])))
	l = Fn7438(m, ie, qs, ig, ig, qt, qu)
	a = m.M
	if l == 0 {
		g = 1
		e = b
		h = 72
		goto a
	}
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		eM = 0
		K = 72
		L = eM
		N = l
		O = eM
		P = ie
		Q = eM
		goto d
	}
	ih = 0
	eN = 72
	ii = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[78])))
	qw = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[79])))
	qx = m.Env.PyDict_SetItem(m, R, qv, qw)
	a = m.M
	if qx < ih {
		V = R
		W = eN
		X = l
		Y = ih
		goto f
	}
	ij = 0
	ik = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[80])))
	qz = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[81])))
	qA = m.Env.PyDict_SetItem(m, R, qy, qz)
	a = m.M
	if qA < ij {
		V = R
		W = eN
		X = l
		Y = ij
		goto f
	}
	qB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qC = m.G9
	qD = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[82])))
	if qB != qC {
		goto cF
	}
	qE = m.Env.PyDict_SetItem(m, l, il, R)
	a = m.M
	im = qE
cG:
	in = 0
	if im < in {
		V = R
		W = eN
		X = l
		Y = in
		goto f
	}
	io = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < io {
		goto aO
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ip
	if ip != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aO:
	iq = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[31])))
	qH = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[76])))
	qI = m.G8
	S = Fn7439(m, qI, qH, qG, l)
	a = m.M
	if S != 0 {
		goto cH
	}
	dA = 0
	K = 72
	L = dA
	N = l
	O = dA
	P = dA
	Q = dA
	goto d
cF:
	qF = m.Env.PyObject_SetItem(m, l, il, R)
	a = m.M
	im = qF
	goto cG
cH:
	qJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eO = 0
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[51])))
	aV = Fn7435(m, qL)
	a = m.M
	if aV == eO {
		V = S
		W = 70
		X = l
		Y = eO
		goto f
	}
	ir = 71
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[43])))
	bF = Fn7435(m, qN)
	a = m.M
	if bF == 0 {
		fE = eO
		goto C
	}
	qO = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qO
	qP = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qP
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eP
	qQ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[83])))
	if aW == 0 {
		bQ = S
		bR = ir
		bS = l
		bT = aV
		bU = eP
		bV = bF
		goto m
	}
	is = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < is {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = is + 1
cI:
	co = m.Env.PyObject_Vectorcall(m, bF, b+52, int32(-2147483648), aW)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < it {
		goto aP
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iu
	if iu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aP:
	iv = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iv {
		goto aQ
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = iw
	if iw != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aQ:
	if co == 0 {
		fE = eP
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ix
	cp = Fn7436(m, co, b+52, -2147483647)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iy {
		goto aR
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iz
	if iz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aR:
	if cp == 0 {
		fE = ix
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp
	bG = Fn7436(m, aV, b+52, -2147483647)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iA {
		goto aS
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iB
	if iB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aS:
	iC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iC {
		goto aT
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iD
	if iD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aT:
	if bG == 0 {
		eS = S
		eT = 70
		eU = l
		eV = 0
		goto G
	}
	iE = 0
	iF = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[28])))
	qS = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[76])))
	qT = m.Env.PyDict_SetItem(m, qR, qS, bG)
	a = m.M
	if !(iE <= qT) {
		jb = S
		jc = 72
		jd = l
		je = 0
		jf = iE
		jg = bG
		goto ay
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iG {
		goto aU
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iH
	if iH != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aU:
	iI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iI {
		goto aV
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iJ
	if iJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	iK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iK {
		goto aW
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iL
	if iL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aW:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		g = 1
		e = b
		h = 83
		goto a
	}
	iM = 0
	iN = 83
	iO = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[68])))
	qV = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[76])))
	qW = m.Env.PyDict_SetItem(m, aj, qU, qV)
	a = m.M
	if qW < iM {
		cV = iN
		cW = aj
		cX = iM
		goto n
	}
	eQ = 0
	cq = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[84])))
	qY = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[59])))
	qZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[28])))
	q0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[85])))
	aC = Fn7437(m, cq+792816, eQ, qX, qY, qZ, q0)
	a = m.M
	if aC == eQ {
		cV = iN
		cW = aj
		cX = eQ
		goto n
	}
	q1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = aj
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cr + 1
	if cr == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cr
	if cr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	iP = 0
	iQ = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[28])))
	q3 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[84])))
	q4 = m.Env.PyDict_SetItem(m, q2, q3, aC)
	a = m.M
	if !(iP <= q4) {
		av = aC
		aw = 83
		ax = iP
		goto i
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iR {
		goto aX
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iS
	if iS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aX:
	iT = 99
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[54])))
	cs = Fn7435(m, q6)
	a = m.M
	if cs == 0 {
		g = 1
		e = b
		h = iT
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bH = Fn7436(m, cs, b+52, -2147483648)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iU {
		goto aY
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iV
	if iV != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aY:
	if bH == 0 {
		g = 1
		e = b
		h = iT
		goto a
	}
	eR = 0
	iW = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[28])))
	q8 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[86])))
	q9 = m.Env.PyDict_SetItem(m, q7, q8, bH)
	a = m.M
	if !(eR <= q9) {
		av = bH
		aw = 99
		ax = eR
		goto i
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iX {
		goto aZ
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iY
	if iY != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aZ:
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[42])))
	aD = Fn7435(m, rb)
	a = m.M
	if aD == 0 {
		g = 1
		e = b
		h = 102
		goto a
	}
	rc = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[87])))
	rd = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if i0 == 0 {
		goto cJ
	}
	re = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, aD, iZ)
	a = m.M
	aX = re
cK:
	if aX != 0 {
		goto cL
	}
	av = aD
	aw = 102
	ax = eR
	goto i
cJ:
	rf = m.Env.PyObject_GetAttr(m, aD, iZ)
	a = m.M
	aX = rf
	goto cK
cL:
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < i1 {
		goto a0
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i2
	if i2 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	n = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if n == 0 {
		bI = 0
		c7 = aO
		c8 = b
		c9 = 102
		da = bI
		db = bI
		dc = bI
		dd = bI
		de = aX
		df = bI
		dg = bI
		goto ai
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i3 {
		goto a1
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i4
	if i4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a1:
	i5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i5 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = i5 + 1
cM:
	dB = 102
	q = Fn7440(m, n)
	a = m.M
	if q == 0 {
		bJ = 0
		fH = n
		fI = dB
		fJ = bJ
		fK = bJ
		fL = bJ
		fM = bJ
		fN = n
		fO = bJ
		fP = bJ
		goto ag
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i6 {
		goto a2
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i7
	if i7 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a2:
	D = Fn7441(m, q)
	a = m.M
	if D != 0 {
		goto cB
	}
	eS = n
	eT = dB
	eU = q
	eV = 0
	goto G
cw:
	ro = m.Env.PyObject_GetAttr(m, aE, jl)
	a = m.M
	bK = ro
	goto cx
cy:
	rt = m.Env.PyObject_SetItem(m, r, jr, aY)
	a = m.M
	js = rt
	goto cz
cA:
	ju = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ju {
		goto a3
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jv
	if jv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a3:
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[58])))
	aZ = Fn7439(m, D, rv, q, r)
	a = m.M
	if aZ == 0 {
		fn = 102
		fo = q
		fp = r
		fq = D
		goto F
	}
	rw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	jw = 0
	jx = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[28])))
	ry = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[58])))
	rz = m.Env.PyDict_SetItem(m, rx, ry, aZ)
	a = m.M
	if !(jw <= rz) {
		fr = aZ
		fs = 102
		ft = q
		fu = r
		fv = jw
		fw = D
		goto E
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jy {
		goto a4
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jz
	if jz != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a4:
	jA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jA {
		goto a5
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jB
	if jB != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a5:
	jC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jC {
		goto a6
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jD
	if jD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a6:
	jE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jE {
		goto a7
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jF
	if jF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a7:
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[49])))
	a0 = Fn7435(m, rB)
	a = m.M
	if a0 == 0 {
		g = 1
		e = b
		h = 106
		goto a
	}
	jG = 106
	jH = 0
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[66])))
	bL = Fn7435(m, rD)
	a = m.M
	if bL == 0 {
		eX = 0
		K = jG
		L = jH
		N = a0
		O = eX
		P = eX
		Q = eX
		goto d
	}
	bM = Fn7442(m, a0, bL)
	a = m.M
	if bM == 0 {
		m1 = jG
		m2 = jH
		m3 = a0
		m4 = bL
		goto ap
	}
	jI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jI {
		goto a8
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jJ
	if jJ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a8:
	jK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jK {
		goto a9
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jL
	if jL != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bM
	o = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if o == 0 {
		dC = 0
		d6 = aO
		d7 = b
		d8 = 106
		d9 = bM
		ea = dC
		eb = dC
		ec = dC
		ed = dC
		goto cq
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jM {
		goto ba
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jN
	if jN != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ba:
	jO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jO {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = jO + 1
cN:
	j = Fn7440(m, o)
	a = m.M
	if j == 0 {
		ct = 0
		c7 = aO
		c8 = b
		c9 = 106
		da = ct
		db = o
		dc = ct
		dd = ct
		de = o
		df = ct
		dg = ct
		goto ai
	}
	jP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jP {
		goto bb
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jQ
	if jQ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bb:
	jR = 106
	eY = 0
	k = Fn7441(m, j)
	a = m.M
	if k == eY {
		m1 = jR
		m2 = eY
		m3 = j
		m4 = o
		goto ap
	}
	eZ = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[88])))
	rE = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[59])))
	rF = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[89])))
	i = Fn7438(m, k, j, jS, jS, rE, rF)
	a = m.M
	if i == 0 {
		K = jR
		L = eY
		N = j
		O = k
		P = o
		Q = 0
		goto d
	}
	if j == o {
		goto cO
	}
	jT = 0
	rG = m.G1
	rH = m.Env.PyDict_SetItemString(m, i, rG+106098, o)
	a = m.M
	if !(jT <= rH) {
		fr = i
		fs = 106
		ft = j
		fu = k
		fv = jT
		fw = o
		goto E
	}
cO:
	jU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jU {
		goto bc
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jV
	if jV != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bc:
	rI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rJ = m.G9
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[90])))
	jY = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[91])))
	if rI != rJ {
		goto cP
	}
	rK = m.Env.PyDict_SetItem(m, i, jY, jX)
	a = m.M
	jZ = rK
cQ:
	e0 = 0
	if e0 <= jZ {
		goto cR
	}
	bQ = i
	bR = 114
	bS = j
	bT = k
	bU = 0
	bV = e0
	goto m
cP:
	rL = m.Env.PyObject_SetItem(m, i, jY, jX)
	a = m.M
	jZ = rL
	goto cQ
cR:
	cu = 116
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		bQ = i
		bR = cu
		bS = j
		bT = k
		bU = 0
		bV = e0
		goto m
	}
	j0 = 0
	j1 = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[92])))
	rN = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[93])))
	rO = m.Env.PyDict_SetItem(m, T, rM, rN)
	a = m.M
	if rO < j0 {
		aa = i
		ab = cu
		ac = j
		ad = k
		ae = j0
		af = T
		goto g
	}
	j2 = 0
	j3 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[94])))
	rQ = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[95])))
	rR = m.Env.PyDict_SetItem(m, T, rP, rQ)
	a = m.M
	if rR < j2 {
		aa = i
		ab = cu
		ac = j
		ad = k
		ae = j2
		af = T
		goto g
	}
	e1 = 0
	cv = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[96])))
	rT = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[59])))
	rU = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[28])))
	rV = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[97])))
	ak = Fn7437(m, cv+792832, e1, rS, rT, rU, rV)
	a = m.M
	if ak == e1 {
		aa = i
		ab = cu
		ac = j
		ad = k
		ae = e1
		af = T
		goto g
	}
	rW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = T
	cw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cw + 1
	if cw == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	rX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rY = m.G9
	rZ = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[98])))
	if rX != rY {
		goto cS
	}
	r0 = m.Env.PyDict_SetItem(m, i, j4, ak)
	a = m.M
	j5 = r0
cT:
	j6 = 0
	if j6 <= j5 {
		goto cU
	}
	v = i
	w = cu
	x = j
	y = k
	z = ak
	A = 0
	B = j6
	goto c
cS:
	r1 = m.Env.PyObject_SetItem(m, i, j4, ak)
	a = m.M
	j5 = r1
	goto cT
cU:
	j7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < j7 {
		goto bd
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j8
	if j8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bd:
	dD = 121
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		dF = i
		dG = dD
		dH = j
		dI = k
		goto s
	}
	j9 = 0
	ka = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[68])))
	r3 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[99])))
	r4 = m.Env.PyDict_SetItem(m, al, r2, r3)
	a = m.M
	if r4 < j9 {
		be = i
		bf = dD
		bg = j
		bh = k
		bi = al
		bj = j9
		goto k
	}
	e2 = 0
	cx = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[100])))
	r6 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[59])))
	r7 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[28])))
	r8 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[101])))
	am = Fn7437(m, cx+792848, e2, r5, r6, r7, r8)
	a = m.M
	if am == e2 {
		be = i
		bf = dD
		bg = j
		bh = k
		bi = al
		bj = e2
		goto k
	}
	r9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = al
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cy + 1
	if cy == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cy
	if cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	sa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sb = m.G9
	sc = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[102])))
	if sa != sb {
		goto cV
	}
	sd = m.Env.PyDict_SetItem(m, i, kb, am)
	a = m.M
	kc = sd
cW:
	kd = 0
	if kc < kd {
		aa = i
		ab = dD
		ac = j
		ad = k
		ae = kd
		af = am
		goto g
	}
	ke = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ke {
		goto be
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kf
	if kf != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
be:
	a1 = 124
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		dF = i
		dG = a1
		dH = j
		dI = k
		goto s
	}
	kg = 0
	kh = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[103])))
	sg = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[104])))
	sh = m.Env.PyDict_SetItem(m, s, sf, sg)
	a = m.M
	if sh < kg {
		aa = i
		ab = a1
		ac = j
		ad = k
		ae = kg
		af = s
		goto g
	}
	ki = 0
	kj = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[105])))
	sj = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[106])))
	sk = m.Env.PyDict_SetItem(m, s, si, sj)
	a = m.M
	if sk < ki {
		aa = i
		ab = a1
		ac = j
		ad = k
		ae = ki
		af = s
		goto g
	}
	kk = 0
	kl = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[107])))
	sm = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[108])))
	sn = m.Env.PyDict_SetItem(m, s, sl, sm)
	a = m.M
	if sn < kk {
		aa = i
		ab = a1
		ac = j
		ad = k
		ae = kk
		af = s
		goto g
	}
	km = 0
	kn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[68])))
	sp = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[69])))
	sq = m.Env.PyDict_SetItem(m, s, so, sp)
	a = m.M
	if sq < km {
		aa = i
		ab = a1
		ac = j
		ad = k
		ae = km
		af = s
		goto g
	}
	e3 = 0
	cz = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[109])))
	ss = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[59])))
	st = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[28])))
	su = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[110])))
	an = Fn7437(m, cz+792864, e3, sr, ss, st, su)
	a = m.M
	if an == e3 {
		aa = i
		ab = a1
		ac = j
		ad = k
		ae = e3
		af = s
		goto g
	}
	sv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = s
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cA + 1
	if cA == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	sw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sx = m.G9
	sy = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[111])))
	if sw != sx {
		goto cX
	}
	sz = m.Env.PyDict_SetItem(m, i, ko, an)
	a = m.M
	kp = sz
cY:
	kq = 0
	if kq <= kp {
		goto cZ
	}
	v = i
	w = a1
	x = j
	y = k
	z = an
	A = 0
	B = kq
	goto c
cV:
	se = m.Env.PyObject_SetItem(m, i, kb, am)
	a = m.M
	kc = se
	goto cW
cX:
	sA = m.Env.PyObject_SetItem(m, i, ko, an)
	a = m.M
	kp = sA
	goto cY
cZ:
	kr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kr {
		goto bf
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ks
	if ks != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bf:
	kt = 106
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[88])))
	a2 = Fn7439(m, k, sC, j, i)
	a = m.M
	if a2 == 0 {
		dF = i
		dG = kt
		dH = j
		dI = k
		goto s
	}
	sD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	ku = 0
	kv = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[28])))
	sF = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[88])))
	sG = m.Env.PyDict_SetItem(m, sE, sF, a2)
	a = m.M
	if sG < ku {
		be = i
		bf = kt
		bg = j
		bh = k
		bi = a2
		bj = ku
		goto k
	}
	kw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kw {
		goto bg
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kx
	if kx != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bg:
	ky = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ky {
		goto bh
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kz
	if kz != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bh:
	kA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kA {
		goto bi
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kB
	if kB != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bi:
	kC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kC {
		goto bj
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kD
	if kD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bj:
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[49])))
	a3 = Fn7435(m, sI)
	a = m.M
	if a3 == 0 {
		g = 1
		e = b
		h = 133
		goto a
	}
	kE = 133
	e4 = 0
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[66])))
	bN = Fn7435(m, sK)
	a = m.M
	if bN == e4 {
		cV = kE
		cW = a3
		cX = e4
		goto n
	}
	bO = Fn7442(m, a3, bN)
	a = m.M
	if bO == 0 {
		fn = kE
		fo = a3
		fp = bN
		fq = e4
		goto F
	}
	kF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kF {
		goto bk
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kG
	if kG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bk:
	kH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kH {
		goto bl
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kI
	if kI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	e5 = 0
	kJ = 133
	p = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if p == e5 {
		aK = bO
		aL = kJ
		aM = e5
		goto j
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kK {
		goto bm
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kL
	if kL != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bm:
	kM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kM {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kM + 1
c0:
	d = Fn7440(m, p)
	a = m.M
	if d == 0 {
		cB = 0
		fH = p
		fI = kJ
		fJ = cB
		fK = p
		fL = e5
		fM = cB
		fN = cB
		fO = cB
		fP = cB
		goto ag
	}
	kN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kN {
		goto bn
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kO
	if kO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bn:
	f = Fn7441(m, d)
	a = m.M
	if f == 0 {
		fn = 133
		fo = d
		fp = p
		fq = 0
		goto F
	}
	a4 = 133
	e6 = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[112])))
	sL = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[59])))
	sM = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[113])))
	c = Fn7438(m, f, d, kP, kP, sL, sM)
	a = m.M
	if c == 0 {
		dF = f
		dG = a4
		dH = d
		dI = p
		goto s
	}
	if d == p {
		goto c1
	}
	kQ = 0
	sN = m.G1
	sO = m.Env.PyDict_SetItemString(m, c, sN+106098, p)
	a = m.M
	if sO < kQ {
		be = f
		bf = a4
		bg = d
		bh = p
		bi = c
		bj = kQ
		goto k
	}
c1:
	kR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kR {
		goto bo
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kS
	if kS != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bo:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		V = f
		W = a4
		X = d
		Y = c
		goto f
	}
	kT = 0
	kU = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[57])))
	sQ = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[114])))
	sR = m.Env.PyDict_SetItem(m, ao, sP, sQ)
	a = m.M
	if sR < kT {
		be = f
		bf = a4
		bg = d
		bh = ao
		bi = c
		bj = kT
		goto k
	}
	sS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sT = m.G9
	sU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[82])))
	if sS != sT {
		goto c2
	}
	sV = m.Env.PyDict_SetItem(m, c, kV, ao)
	a = m.M
	kW = sV
c3:
	kX = 0
	if kW < kX {
		be = f
		bf = a4
		bg = d
		bh = ao
		bi = c
		bj = kX
		goto k
	}
	kY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kY {
		goto bp
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kZ
	if kZ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bp:
	sX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sY = m.G9
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[115])))
	k2 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[91])))
	if sX != sY {
		goto c4
	}
	sZ = m.Env.PyDict_SetItem(m, c, k2, k1)
	a = m.M
	k3 = sZ
c5:
	dE = 0
	if dE <= k3 {
		goto c6
	}
	F = f
	G = 141
	H = d
	I = c
	J = dE
	goto e
c2:
	sW = m.Env.PyObject_SetItem(m, c, kV, ao)
	a = m.M
	kW = sW
	goto c3
c4:
	s0 = m.Env.PyObject_SetItem(m, c, k2, k1)
	a = m.M
	k3 = s0
	goto c5
c6:
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[58])))
	aF = Fn7435(m, s2)
	a = m.M
	if aF == 0 {
		F = f
		G = 143
		H = d
		I = c
		J = dE
		goto e
	}
	s3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[57])))
	s4 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(s4)+72))
	if k5 == 0 {
		goto c7
	}
	s5 = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, aF, k4)
	a = m.M
	aG = s5
c8:
	if aG != 0 {
		goto c9
	}
	bQ = f
	bR = 143
	bS = d
	bT = aF
	bU = c
	bV = dE
	goto m
c7:
	s6 = m.Env.PyObject_GetAttr(m, aF, k4)
	a = m.M
	aG = s6
	goto c8
c9:
	k6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k6 {
		goto bq
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = k7
	if k7 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bq:
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s8 = m.G9
	s9 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[57])))
	if s7 != s8 {
		goto da
	}
	ta = m.Env.PyDict_SetItem(m, c, k8, aG)
	a = m.M
	k9 = ta
db:
	la = 0
	if la <= k9 {
		goto dc
	}
	dQ = f
	dR = 143
	dS = d
	dT = c
	dU = 0
	dV = aG
	dW = la
	goto q
da:
	tb = m.Env.PyObject_SetItem(m, c, k8, aG)
	a = m.M
	k9 = tb
	goto db
dc:
	lb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lb {
		goto br
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lc
	if lc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
br:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		F = f
		G = 145
		H = d
		I = c
		J = 0
		goto e
	}
	ld = 0
	le = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[116])))
	td = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[117])))
	te = m.Env.PyDict_SetItem(m, U, tc, td)
	a = m.M
	if te < ld {
		fm = ld
		goto O
	}
	lf = 0
	lg = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[118])))
	tg = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[95])))
	th = m.Env.PyDict_SetItem(m, U, tf, tg)
	a = m.M
	if th < lf {
		fm = lf
		goto O
	}
	e7 = 0
	cC = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[119])))
	tj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[59])))
	tk = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[28])))
	tl = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[120])))
	t = Fn7437(m, cC+792880, e7, ti, tj, tk, tl)
	a = m.M
	if t == e7 {
		fm = e7
		goto O
	}
	tm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	e8 = 0
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[121])))
	lh = m.Env.PyObject_CallObject(m, to, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = lh
	if lh != 0 {
		goto dd
	}
	dJ = f
	dK = 145
	dL = d
	dM = t
	dN = c
	dO = e8
	dP = U
	goto r
O:
	dQ = f
	dR = 145
	dS = d
	dT = c
	dU = 0
	dV = U
	dW = fm
	goto q
dd:
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[57])))
	li = m.Env.PyObject_GetItem(m, c, tq)
	a = m.M
	if li != 0 {
		lk = li
		goto bs
	}
	tr = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[57])))
	lj = Fn7435(m, ts)
	a = m.M
	if lj != 0 {
		lk = lj
		goto bs
	}
	dJ = f
	dK = 146
	dL = d
	dM = t
	dN = c
	dO = e8
	dP = U
	goto r
bs:
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = U
	tt = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(tt)+8)) = lk
	tu = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = tu + 4686
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cD + 1
	if cD == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	tv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tw = m.G9
	tx = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[98])))
	if tv != tw {
		goto de
	}
	ty = m.Env.PyDict_SetItem(m, c, ll, t)
	a = m.M
	lm = ty
df:
	ln = 0
	if ln <= lm {
		goto dg
	}
	v = f
	w = 145
	x = d
	y = t
	z = c
	A = 0
	B = ln
	goto c
de:
	tz = m.Env.PyObject_SetItem(m, c, ll, t)
	a = m.M
	lm = tz
	goto df
dg:
	lo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < lo {
		goto bt
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = lp
	if lp != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bt:
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		F = f
		G = 151
		H = d
		I = c
		J = 0
		goto e
	}
	lq = 0
	lr = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[68])))
	tB = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[122])))
	tC = m.Env.PyDict_SetItem(m, aH, tA, tB)
	a = m.M
	if tC < lq {
		mX = lq
		goto bu
	}
	e9 = 0
	cE = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[123])))
	tE = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[59])))
	tF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[28])))
	tG = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[124])))
	a5 = Fn7437(m, cE+792896, e9, tD, tE, tF, tG)
	a = m.M
	if a5 == e9 {
		mX = e9
		goto bu
	}
	tH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+76)) = aH
	cF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cF {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cF + 1
	if cF == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Q:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ls
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	a6 = Fn7436(m, tJ, b+52, -2147483647)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lt {
		goto bv
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lu
	if lu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bv:
	if a6 != 0 {
		goto dh
	}
	fy = f
	fz = 151
	fA = d
	fB = c
	fC = 0
	fD = ls
	goto D
o:
	mY = 0
	bW = f
	bX = cS
	bY = d
	bZ = mY
	b0 = c
	b1 = mY
	b2 = cT
	b3 = cU
	goto l
bu:
	cS = 151
	cT = aH
	cU = mX
	goto o
dh:
	tK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tL = m.G9
	tM = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[126])))
	if tK != tL {
		goto di
	}
	tN = m.Env.PyDict_SetItem(m, c, lv, a6)
	a = m.M
	lw = tN
dj:
	lx = 0
	if lx <= lw {
		goto dk
	}
	v = f
	w = 151
	x = d
	y = a6
	z = c
	A = 0
	B = lx
	goto c
di:
	tO = m.Env.PyObject_SetItem(m, c, lv, a6)
	a = m.M
	lw = tO
	goto dj
dk:
	ly = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ly {
		goto bw
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lz
	if lz != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bw:
	lA = 0
	tP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[52])))
	a7 = Fn7435(m, tQ)
	a = m.M
	if a7 == 0 {
		fy = f
		fz = 160
		fA = d
		fB = c
		fC = 0
		fD = lA
		goto D
	}
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		dQ = f
		dR = 160
		dS = d
		dT = c
		dU = 0
		dV = a7
		dW = lA
		goto q
	}
	lB = 0
	lC = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[118])))
	tS = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[67])))
	tT = m.Env.PyDict_SetItem(m, ap, tR, tS)
	a = m.M
	if tT < lB {
		fl = lB
		goto R
	}
	lD = 0
	lE = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[68])))
	tV = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[127])))
	tW = m.Env.PyDict_SetItem(m, ap, tU, tV)
	a = m.M
	if tW < lD {
		fl = lD
		goto R
	}
	fa = 0
	cG = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[128])))
	tY = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[59])))
	tZ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[28])))
	t0 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[129])))
	a8 = Fn7437(m, cG+792912, fa, tX, tY, tZ, t0)
	a = m.M
	if a8 == fa {
		fl = fa
		goto R
	}
	t1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+76)) = ap
	cH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH + 1
	if cH == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH
	if cH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	a9 = Fn7436(m, a7, b+52, -2147483647)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lF {
		goto bx
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lG
	if lG != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bx:
	lH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lH {
		goto by
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lI
	if lI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
by:
	if a9 != 0 {
		goto dl
	}
	F = f
	G = 160
	H = d
	I = c
	J = 0
	goto e
R:
	m6 = f
	m7 = 160
	m8 = d
	m9 = c
	na = 0
	nb = a7
	nc = ap
	nd = fl
	goto an
dl:
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t3 = m.G9
	t4 = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[130])))
	if t2 != t3 {
		goto dm
	}
	t5 = m.Env.PyDict_SetItem(m, c, lJ, a9)
	a = m.M
	lK = t5
dn:
	lL = 0
	if lL <= lK {
		goto do
	}
	v = f
	w = 160
	x = d
	y = a9
	z = c
	A = 0
	B = lL
	goto c
dm:
	t6 = m.Env.PyObject_SetItem(m, c, lJ, a9)
	a = m.M
	lK = t6
	goto dn
do:
	lM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lM {
		goto bz
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lN
	if lN != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bz:
	lO = 0
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[52])))
	ba = Fn7435(m, t8)
	a = m.M
	if ba == 0 {
		fb = 0
		bW = f
		bX = 163
		bY = d
		bZ = fb
		b0 = c
		b1 = fb
		b2 = lO
		b3 = fb
		goto l
	}
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		cS = 163
		cT = lO
		cU = ba
		goto o
	}
	lP = 0
	lQ = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[68])))
	ua = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[66])))
	ub = m.Env.PyDict_SetItem(m, aI, t9, ua)
	a = m.M
	if ub < lP {
		mW = lP
		goto bA
	}
	fc = 0
	cI = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[128])))
	ud = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[59])))
	ue = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[28])))
	uf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[131])))
	bb = Fn7437(m, cI+792928, fc, uc, ud, ue, uf)
	a = m.M
	if bb == fc {
		mW = fc
		goto bA
	}
	ug = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = aI
	cJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cJ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cJ + 1
	if cJ == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cJ
	if cJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = Fn7436(m, ba, b+52, -2147483647)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lR {
		goto bB
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lS
	if lS != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bB:
	lT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lT {
		goto bC
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lU
	if lU != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bC:
	if bc != 0 {
		goto dp
	}
	F = f
	G = 163
	H = d
	I = c
	J = 0
	goto e
bA:
	fk = 0
	bk = f
	b4 = 163
	b5 = aI
	b6 = d
	b7 = fk
	b8 = c
	b9 = fk
	ca = fk
	cb = mW
	cc = ba
	goto p
dp:
	uh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ui = m.G9
	uj = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[130])))
	if uh != ui {
		goto dq
	}
	uk = m.Env.PyDict_SetItem(m, c, lV, bc)
	a = m.M
	lW = uk
dr:
	lX = 0
	if lX <= lW {
		goto ds
	}
	v = f
	w = 163
	x = d
	y = bc
	z = c
	A = 0
	B = lX
	goto c
dq:
	ul = m.Env.PyObject_SetItem(m, c, lV, bc)
	a = m.M
	lW = ul
	goto dr
ds:
	lY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lY {
		goto bD
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lZ
	if lZ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bD:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		F = f
		G = 166
		H = d
		I = c
		J = 0
		goto e
	}
	l1 = 0
	l2 = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118])))
	un = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[132])))
	uo = m.Env.PyDict_SetItem(m, E, um, un)
	a = m.M
	if uo < l1 {
		mV = l1
		goto bE
	}
	l3 = 0
	l4 = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[68])))
	uq = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[127])))
	ur = m.Env.PyDict_SetItem(m, E, up, uq)
	a = m.M
	if ur < l3 {
		mV = l3
		goto bE
	}
	l5 = 0
	cK = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[128])))
	ut = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[59])))
	uu = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[28])))
	uv = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[133])))
	u = Fn7437(m, cK+792944, l5, us, ut, uu, uv)
	a = m.M
	if u != 0 {
		goto dt
	}
	l6 = 0
	bW = f
	bX = 166
	bY = d
	bZ = E
	b0 = c
	b1 = l6
	b2 = l5
	b3 = l6
	goto l
bE:
	v = f
	w = 166
	x = d
	y = E
	z = c
	A = 0
	B = mV
	goto c
dt:
	uw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	fd = 0
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[121])))
	l7 = m.Env.PyObject_CallObject(m, uy, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = l7
	if l7 == 0 {
		v = f
		w = 166
		x = d
		y = E
		z = c
		A = fd
		B = u
		goto c
	}
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[57])))
	l8 = m.Env.PyObject_GetItem(m, c, uA)
	a = m.M
	if l8 != 0 {
		ma = l8
		goto bF
	}
	uB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[57])))
	l9 = Fn7435(m, uC)
	a = m.M
	if l9 != 0 {
		ma = l9
		goto bF
	}
	v = f
	w = 167
	x = d
	y = E
	z = c
	A = fd
	B = u
	goto c
bF:
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = E
	uD = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(uD)+8)) = ma
	uE = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = uE + 4687
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cL + 1
	if cL == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	uF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uG = m.G9
	uH = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[130])))
	if uF != uG {
		goto du
	}
	uI = m.Env.PyDict_SetItem(m, c, mb, u)
	a = m.M
	mc = uI
dv:
	md = 0
	if md <= mc {
		goto dw
	}
	cS = 166
	cT = md
	cU = u
	goto o
du:
	uJ = m.Env.PyObject_SetItem(m, c, mb, u)
	a = m.M
	mc = uJ
	goto dv
dw:
	me = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < me {
		goto bG
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mf
	if mf != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bG:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		F = f
		G = 189
		H = d
		I = c
		J = 0
		goto e
	}
	mg = 0
	mh = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[94])))
	uL = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[66])))
	uM = m.Env.PyDict_SetItem(m, aq, uK, uL)
	a = m.M
	if uM < mg {
		fj = mg
		goto V
	}
	mi = 0
	mj = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[68])))
	uO = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[99])))
	uP = m.Env.PyDict_SetItem(m, aq, uN, uO)
	a = m.M
	if uP < mi {
		fj = mi
		goto V
	}
	fe = 0
	cM = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[134])))
	uR = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[59])))
	uS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[28])))
	uT = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[135])))
	ar = Fn7437(m, cM+792960, fe, uQ, uR, uS, uT)
	a = m.M
	if ar == fe {
		fj = fe
		goto V
	}
	uU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = aq
	cN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cN {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cN + 1
	if cN == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cN
	if cN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	uV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uW = m.G9
	uX = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[136])))
	if uV != uW {
		goto dx
	}
	uY = m.Env.PyDict_SetItem(m, c, mk, ar)
	a = m.M
	ml = uY
dy:
	mm = 0
	if mm <= ml {
		goto dz
	}
	v = f
	w = 189
	x = d
	y = ar
	z = c
	A = 0
	B = mm
	goto c
V:
	cS = 189
	cT = fj
	cU = aq
	goto o
dx:
	uZ = m.Env.PyObject_SetItem(m, c, mk, ar)
	a = m.M
	ml = uZ
	goto dy
dz:
	mn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mn {
		goto bH
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mo
	if mo != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bH:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		F = f
		G = 202
		H = d
		I = c
		J = 0
		goto e
	}
	mp = 0
	mq = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[137])))
	u1 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[99])))
	u2 = m.Env.PyDict_SetItem(m, as, u0, u1)
	a = m.M
	if u2 < mp {
		fi = mp
		goto X
	}
	mr = 0
	ms = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[68])))
	u4 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[69])))
	u5 = m.Env.PyDict_SetItem(m, as, u3, u4)
	a = m.M
	if u5 < mr {
		fi = mr
		goto X
	}
	ff = 0
	cO = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[138])))
	u7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[59])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[28])))
	u9 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[139])))
	at = Fn7437(m, cO+792976, ff, u6, u7, u8, u9)
	a = m.M
	if at == ff {
		fi = ff
		goto X
	}
	va = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = as
	cP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cP {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cP + 1
	if cP == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cP
	if cP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Y:
	vb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vc = m.G9
	vd = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[140])))
	if vb != vc {
		goto dA
	}
	ve = m.Env.PyDict_SetItem(m, c, mt, at)
	a = m.M
	mu = ve
dB:
	mv = 0
	if mv <= mu {
		goto dC
	}
	mw = 0
	bW = f
	bX = 202
	bY = d
	bZ = mw
	b0 = c
	b1 = mw
	b2 = mv
	b3 = at
	goto l
X:
	v = f
	w = 202
	x = d
	y = as
	z = c
	A = 0
	B = fi
	goto c
dA:
	vf = m.Env.PyObject_SetItem(m, c, mt, at)
	a = m.M
	mu = vf
	goto dB
dC:
	mx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mx {
		goto bI
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = my
	if my != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bI:
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		F = f
		G = 227
		H = d
		I = c
		J = 0
		goto e
	}
	mz = 0
	mA = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[68])))
	vh = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[117])))
	vi = m.Env.PyDict_SetItem(m, aJ, vg, vh)
	a = m.M
	if vi < mz {
		mU = mz
		goto bJ
	}
	fg = 0
	cQ = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[141])))
	vk = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[59])))
	vl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[28])))
	vm = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[142])))
	au = Fn7437(m, cQ+792992, fg, vj, vk, vl, vm)
	a = m.M
	if au == fg {
		mU = fg
		goto bJ
	}
	vn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = aJ
	cR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cR {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cR + 1
	if cR == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cR
	if cR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Z:
	vo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vp = m.G9
	vq = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[143])))
	if vo != vp {
		goto dD
	}
	vr = m.Env.PyDict_SetItem(m, c, mB, au)
	a = m.M
	mC = vr
dE:
	mD = 0
	if mD <= mC {
		goto dF
	}
	v = f
	w = 227
	x = d
	y = au
	z = c
	A = 0
	B = mD
	goto c
bJ:
	cS = 227
	cT = mU
	cU = aJ
	goto o
dD:
	vs = m.Env.PyObject_SetItem(m, c, mB, au)
	a = m.M
	mC = vs
	goto dE
dF:
	mE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mE {
		goto bK
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mF
	if mF != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bK:
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[112])))
	bd = Fn7439(m, f, vu, d, c)
	a = m.M
	if bd == 0 {
		V = f
		W = a4
		X = d
		Y = c
		goto f
	}
	vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	mG = 0
	mH = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[28])))
	vx = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[112])))
	vy = m.Env.PyDict_SetItem(m, vw, vx, bd)
	a = m.M
	if vy < mG {
		be = f
		bf = a4
		bg = d
		bh = bd
		bi = c
		bj = mG
		goto k
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mI {
		goto bL
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mJ
	if mJ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bL:
	mK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mK {
		goto bM
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mL
	if mL != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bM:
	mM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mM {
		goto bN
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mN
	if mN != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bN:
	mO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mO {
		goto bO
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mP
	if mP != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bO:
	bP = m.Env.PyDict_New(m)
	a = m.M
	if bP == 0 {
		goto b
	}
	mQ = 0
	mR = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[28])))
	vA = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[144])))
	vB = m.Env.PyDict_SetItem(m, vz, vA, bP)
	a = m.M
	if !(mQ <= vB) {
		fh = 0
		K = 1
		L = fh
		N = bP
		O = fh
		P = mQ
		Q = fh
		goto d
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mS {
		ay = b
		goto h
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mT
	if mT != 0 {
		ay = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	ay = b
	goto h
bT:
	vJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if vJ != 0 {
		ay = e
		goto h
	}
	vK = m.G1
	vL = m.G3
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	m.Env.PyErr_SetString(m, vM, vK+56582)
	a = m.M
	ay = e
	goto h
bV:
	nO = 0
	goto bW
}
func Fn8422(m *base.Module, l0 int32) int32 {
	a := m.M
	var mJ, d, mK, es, mL, mM, mN, et, eu, cG, c9, ev, ew, ex, ey, ez int32
	var eA, da, mO, mP, mQ, mR, db, eB, dc, eC, mS, eD, dd, mT, eE, mU int32
	var eF, eG, eH, eI, eJ, eK, eL, de, p, bP, eM, eN, df, mV, mW, a1 int32
	var cH, aB, mX, mY, eO, eP, mZ, eQ, eR, dg, bQ, m0, m1, dh, cI, di int32
	var dj, cJ, cK, dk, dl, cL, dm, m2, m3, eS, eT, cM, m4, cN, eU, eV int32
	var m5, eW, eX, dn, cO, eY, eZ, e0, do, dp, e1, e2, e3, e4, e5, dq int32
	var e6, m6, m7, m8, e7, E, m9, e8, K, na, e9, nb, fa, nc, fb, nd int32
	var fc, ne, fd, nf, fe, ng, ff, nh, fg, ni, fh, bR, fi, fj, fk, fl int32
	var nj, nk, dr, nl, nm, nn, fm, fn, fo, fp, fq, fr, fs, no, np, nq int32
	var nr, ns, nt, ds, nu, nv, nw, nx, dt, ny, nz, ft, nA, nB, nC, nD int32
	var nE, nF, L, nG, du, nH, nI, nJ, nK, bS, nL, nM, a2, fu, nN, nO int32
	var nP, fv, fw, bT, nQ, nR, a3, fx, nS, nT, nU, fy, fz, bU, nV, nW int32
	var a4, fA, nX, nY, nZ, fB, fC, fD, n0, dv, n1, aC, fE, n2, fF, a5 int32
	var fG, n3, n4, n5, fH, fI, fJ, fK, fL, n6, dw, n7, aD, fM, n8, fN int32
	var a6, fO, n9, oa, ob, fP, fQ, fR, fS, cP, oc, od, oe, dx, of, r int32
	var dy, fT, fU, a7, fV, a8, fW, og, oh, oi, fX, fY, a9, fZ, oj, ok int32
	var ol, f0, f1, ba, f2, om, on, oo, f3, f4, f5, f6, cQ, op, oq, or int32
	var os, I, f7, f8, cR, f9, bb, ga, ot, ou, ov, gb, gc, bc, gd, ow int32
	var ox, oy, ge, gf, gg, gh, dz, oz, oA, gi, oB, aE, gj, oC, gk, bd int32
	var gl, oD, oE, oF, gm, gn, gp, gq, dA, oG, oH, gr, oI, aF, gs, oJ int32
	var gt, be, gu, oK, oL, oM, gv, gw, gx, gy, dB, oN, oO, gz, oP, aG int32
	var gA, oQ, gB, bf, gC, oR, oS, oT, gD, gE, gF, gG, oU, oV, ak, oW int32
	var gH, oX, gI, oY, oZ, aH, gJ, gK, dC, o0, o1, o2, gL, gM, gN, dD int32
	var o3, o4, dE, o5, N, gO, gP, gQ, bg, gR, o6, o7, o8, gS, gT, bh int32
	var gU, gV, o9, pa, pb, gW, gX, gY, gZ, dF, pc, pd, dG, pe, O, g0 int32
	var g1, g2, bi, g3, pf, pg, ph, g4, g5, bj, g6, g7, pi, pj, pk, g8 int32
	var g9, ha, hb, hc, pl, pm, al, pn, hd, po, he, pp, pq, aI, hf, hg int32
	var hh, pr, ps, pt, hi, hj, hk, dH, pu, pv, dI, pw, J, hl, hm, cS int32
	var hn, bk, ho, px, py, pz, hp, hq, bl, hr, pA, pB, pC, hs, ht, hu int32
	var hv, s, hw, cT, hx, pD, pE, pF, hy, hz, pG, pH, pI, hA, hB, pJ int32
	var pK, pL, dJ, bV, pM, pN, pO, pP, am, pQ, bW, dK, hC, pR, pS, pT int32
	var hD, hE, hF, pU, pV, g, P, hG, hH, hI, pW, pX, pY, pZ, p0, p1 int32
	var hJ, p2, p3, hK, hL, hM, hN, p4, p5, hO, hP, hQ, p6, p7, hR, dL int32
	var Q, hS, hT, hU, p8, p9, qa, dM, bX, qb, qc, qd, qe, R, qf, bY int32
	var qg, qh, qi, hV, qj, qk, hW, hX, hY, hZ, dN, S, h0, h1, ql, qm int32
	var qn, dO, bZ, qo, qp, qq, qr, T, qs, b0, qt, qu, qv, h2, qw, qx int32
	var h3, h4, h5, h6, t, h7, cU, h8, qy, qz, qA, h9, ia, qB, qC, qD int32
	var ib, ic, qE, qF, qG, dP, b1, qH, qI, qJ, qK, U, qL, b2, qM, qN int32
	var qO, id, qP, qQ, ie, ig, ih, ii, ij, ik, qR, qS, aJ, qT, il, im int32
	var qU, qV, qW, in, io, ip, iq, qX, qY, an, qZ, ir, q0, is, q1, q2 int32
	var aK, it, iu, iv, dQ, q3, q4, q5, iw, ix, iy, b3, q6, q7, bm, iz int32
	var q8, q9, ra, iA, iB, b4, rb, rc, bn, iC, rd, re, rf, iD, iE, dR int32
	var rg, rh, ri, rj, dS, rk, rl, rm, rn, dT, ro, rp, rq, rr, rs, rt int32
	var aL, ru, rv, bo, bp, iF, iG, iH, iI, cV, iJ, rw, rx, ry, iK, iL int32
	var rz, rA, aM, iM, rB, rC, bq, br, iN, iO, iP, iQ, iR, iS, rD, rE int32
	var rF, iT, iU, iV, rG, rH, bs, dU, iW, rI, rJ, rK, iX, iY, iZ, rL int32
	var rM, f, V, i0, i1, i2, rN, rO, rP, rQ, rR, rS, i3, rT, rU, i4 int32
	var i5, i6, i7, rV, rW, i8, i9, ja, rX, rY, jb, dV, W, jc, jd, je int32
	var rZ, r0, r1, dW, b5, r2, r3, r4, r5, X, r6, b6, r7, r8, r9, jf int32
	var sa, sb, jg, jh, ji, jj, Y, jk, jl, jm, sc, sd, se, dX, b7, sf int32
	var sg, sh, si, Z, sj, b8, sk, sl, sm, jn, sn, so, jo, jp, jq, jr int32
	var u, js, cW, jt, sp, sq, sr, ju, jv, ss, st, su, jw, jx, sv, sw int32
	var sx, dY, b9, sy, sz, sA, sB, aa, sC, ca, sD, sE, sF, jy, sG, sH int32
	var jz, jA, jB, jC, jD, sI, sJ, aN, sK, jE, jF, sL, sM, sN, jG, jH int32
	var jI, jJ, jK, sO, sP, e, ab, jL, jM, jN, sQ, sR, sS, sT, sU, sV int32
	var jO, sW, sX, jP, jQ, jR, jS, sY, sZ, jT, jU, jV, s0, s1, jW, dZ int32
	var ac, jX, jY, jZ, s2, s3, s4, d0, cb, s5, s6, s7, s8, ad, s9, cc int32
	var ta, tb, tc, j0, td, te, j1, j2, j3, j4, v, j5, cX, j6, tf, tg int32
	var th, j7, j8, ti, tj, tk, j9, ka, tl, tm, tn, d1, cd, to, tp, tq int32
	var tr, ae, ts, ce, tt, tu, tv, kb, tw, tx, kc, kd, ke, kf, af, kg int32
	var kh, ki, ty, tz, tA, d2, cf, tB, tC, tD, tE, ag, tF, cg, tG, tH int32
	var tI, kj, tJ, tK, kk, kl, km, kn, ko, tL, tM, aO, tN, kp, kq, tO int32
	var tP, tQ, kr, ks, kt, ku, d3, d4, tR, tS, tT, tU, d5, tV, tW, tX int32
	var tY, kv, tZ, t0, ch, t1, t2, bt, kw, kx, ky, kz, t3, t4, t5, kA int32
	var kB, kC, t6, t7, ci, t8, t9, bu, kD, kE, kF, kG, ua, ub, uc, kH int32
	var kI, ud, ue, ao, d6, d7, uf, ug, aP, uh, ui, bv, bw, kJ, kK, kL int32
	var kM, cj, kN, kO, kP, kQ, uj, uk, bx, kR, kS, kT, kU, ul, um, un int32
	var kV, kW, uo, up, aQ, kX, kY, uq, ur, by, ck, kZ, k0, k1, k2, k3 int32
	var us, ut, bz, k4, k5, k6, k7, uu, uv, uw, k8, k9, ah, la, lb, ux int32
	var uy, uz, lc, ld, uA, uB, uC, d8, cl, uD, uE, uF, uG, ap, uH, cm int32
	var le, lf, uI, uJ, uK, lg, lh, w, d9, cn, uL, uM, uN, uO, q, li int32
	var lj, uP, uQ, uR, lk, ll, uS, uT, uU, lm, ln, uV, uW, uX, ea, lo int32
	var uY, uZ, u0, co, u1, u2, u3, u4, ai, u5, lp, lq, lr, ls, lt, lu int32
	var lv, lw, u6, u7, u8, lx, ly, aj, lz, lA, u9, va, vb, cp, vc, vd int32
	var ve, vf, aq, vg, cq, lB, lC, vh, vi, vj, lD, lE, bA, lF, lG, vk int32
	var vl, vm, lH, lI, eb, lJ, ec, ed, ee, ef, lK, eg, eh, ei, ej, lL int32
	var lM, lN, ar, as, at, au, cY, cZ, c0, c1, lO, lP, lQ, lR, lS, x int32
	var y, z, A, lT, F, G, H, lU, B, C, D, lV, ek, el, em, en int32
	var lW, aR, aS, aT, lX, lY, lZ, l1, l2, l3, l4, l5, l6, l7, l8, l9 int32
	var ma, mb, mc, h, i, j, k, md, av, aw, aU, aV, aW, aX, ax, ay int32
	var az, aA, me, mf, mg, mh, mi, mj, l, n, o, mk, ml, mm, mn, mo int32
	var bB, bC, bD, bE, bF, bG, c2, cr, c3, c4, c5, c6, c7, mp, mq, cs int32
	var ct, cu, cv, cw, cx, mr, ms, cy, cz, cA, cB, cC, bH, bI, bJ, bK int32
	var bL, mt, mu, cD, cE, aY, cF, mv, mw, bM, bN, bO, mx, my, aZ, a0 int32
	var mz, mA, mB, vn, vo, vp, eo, ep, mC, mD, b, c, vq, mE, vr, vs int32
	var eq, mF, c8, vt, mG, mH, vu, vv, vw, vx, vy, vz, mI, er int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mS, pQ, qf, qs, qL, qT, r6, sj, sC, sK, s9, ts, tF, tN, uH, u5
	_ = vg
	mJ = m.G0
	d = mJ - 256
	m.G0 = d
	mK = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[145])))
	if es == 0 {
		goto bB
	}
	if es != l0 {
		goto bC
	}
	er = 0
S:
	m.G0 = d + 256
	return er
bB:
	et = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < et {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = et + 1
bD:
	eu = m.G1
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[145]))) = l0
	cG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[146]))) = cG
	c9 = 0
	if cG != 0 {
		goto bE
	}
	b = c9
	c = 1
a:
	vq = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[145])))
	if mE == 0 {
		goto bF
	}
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[146])))
	if b^1|base.B2i32(vs == 0) != 0 {
		c8 = mE
		goto bG
	}
	eq = m.G1
	Fn8439(m, eq+38016, c, eq+2142)
	a = m.M
	mF = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[145])))
	if mF == 0 {
		goto h
	}
	c8 = mF
bG:
	vt = m.G1
	*(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[145]))) = 0
	mG = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mG {
		goto h
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = mH
	if mH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
h:
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[145])))
	if vz != 0 {
		goto bH
	}
	mI = -1
bI:
	er = mI
	goto S
bC:
	mL = m.G1
	mM = m.G6
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	m.Env.PyErr_SetString(m, mN, mL+122396)
	a = m.M
	er = -1
	goto S
bE:
	ev = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ev {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ev + 1
bJ:
	ew = m.G1
	ex = m.Env.PyImport_AddModuleRef(m, ew+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[147]))) = ex
	if ex == 0 {
		b = c9
		c = 1
		goto a
	}
	ey = m.G1
	ez = m.Env.PyImport_AddModuleRef(m, ey+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[148]))) = ez
	if ez == 0 {
		b = c9
		c = 1
		goto a
	}
	eA = 0
	da = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[145])))
	mP = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[147])))
	mQ = m.Env.PyObject_SetAttrString(m, mO, da+106005, mP)
	a = m.M
	if !(eA <= mQ) {
		b = eA
		c = 1
		goto a
	}
	mR = m.G7
	db = *(*int32)(unsafe.Add(a, uint32(mR)))
	if db&-65536 == 51314688 {
		goto bK
	}
	eB = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(db) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(db)>>(uint(eB)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	dc = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dc + 38021
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dc + 61814
	eC = d + 48
	mS = m.Env.PyOS_snprintf(m, eC, int32(200), dc+92658, d+eB)
	a = m.M
	eD = 1
	dd = 0
	mT = m.Env.PyErr_WarnEx(m, dd, eC, eD)
	a = m.M
	if mT < dd {
		b = dd
		c = eD
		goto a
	}
bK:
	eE = 0
	mU = m.G1
	eF = m.Env.PyTuple_New(m, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[149]))) = eF
	if eF == 0 {
		b = eE
		c = 1
		goto a
	}
	eG = 0
	eH = m.G1
	eI = m.Env.PyBytes_FromStringAndSize(m, eH+125401, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[150]))) = eI
	if eI == 0 {
		b = eG
		c = 1
		goto a
	}
	eJ = 0
	eK = m.G1
	eL = m.Env.PyUnicode_FromStringAndSize(m, eK+125401, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[151]))) = eL
	if eL == 0 {
		b = eJ
		c = 1
		goto a
	}
	de = 0
	p = m.Env.PyBytes_FromStringAndSize(m, de, int32(2632))
	a = m.M
	if p == de {
		b = de
		c = 1
		goto a
	}
	bP = p + 16
	eM = 0
	eN = eM
	df = eM
bL:
	mV = m.G1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(mV+431136+df))))
	a1 = eN
	cH = mW | 65280
	aB = df + 1
bM:
	if cH&1 == 0 {
		goto bN
	}
	mX = m.G1
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(mX+431136+aB))))
	*(*uint8)(unsafe.Add(a, uint32(bP+a1))) = uint8(mY)
	eO = 1
	cJ = a1 + eO
	cK = aB + eO
bO:
	if 2632 <= uint32(cJ) {
		goto bP
	}
	if cH&512 == 0 {
		eN = cJ
		df = cK
		goto bL
	}
	a1 = cJ
	cH = int32(uint32(cH) >> 1)
	aB = cK
	goto bM
bP:
	if cK != 1775 {
		goto bQ
	}
	dk = 0
	dl = dk
	cL = dk
	dm = dk
bR:
	m2 = m.G1
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(m2+430496+cL))))
	eS = m3 & 1023
	eT = 0
	cM = m.Env.PyUnicode_DecodeUTF8(m, bP+dl, eS, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cM
	if cM == eT {
		cN = cM
		goto T
	}
	if uint32(dm) < 22 {
		cN = cM
		goto T
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cN = m4
T:
	if cN != 0 {
		goto bS
	}
	eU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eU {
		goto U
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eV
	if eV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	b = 0
	c = 1
	goto a
bN:
	eP = aB + 2
	mZ = m.G1
	eQ = mZ + 431136 + aB
	eR = int32(*(*int8)(unsafe.Add(a, uint32(eQ))))
	dg = eR & 255
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+1))))
	if eR <= -1 {
		goto bT
	}
	dh = eP
	cI = bQ
	di = dg
V:
	dj = cI + 3
	if dj == 0 {
		goto bU
	}
	base.MemoryCopy(m, bP+a1, bP+(a1-(di+cI))+-3, dj)
bU:
	cJ = dj + a1
	cK = dh
	goto bO
bT:
	if !(base.I32_extend8_s(bQ) < 0) {
		dh = eP
		cI = bQ & 31
		di = bQ<<2&384 + dg
		goto V
	}
	m0 = m.G1
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(m0+431136+aB+2))))
	dh = aB + 3
	cI = m1
	di = bQ<<7&16256 + dg
	goto V
bQ:
	vn = m.G1
	vo = m.G6
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	m.Env.PyErr_SetString(m, vp, vn+90949)
	a = m.M
	eo = 0
	ep = 1
	mC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < mC {
		b = eo
		c = ep
		goto a
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = mD
	if mD != 0 {
		b = eo
		c = ep
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = eo
	c = ep
	goto a
bV:
	dn = eW
	cO = -52
bW:
	eY = m.G1
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY+431072+cO+52))))
	e0 = m.Env.PyBytes_FromStringAndSize(m, bP+dn, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY+976228+cO+828))) = e0
	if e0 != 0 {
		goto bX
	}
	do = 0
	dp = 1
	e1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e1 {
		b = do
		c = dp
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e2
	if e2 != 0 {
		b = do
		c = dp
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = do
	c = dp
	goto a
bS:
	m5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(m5+976228+cL+200))) = cN
	eW = dl + eS
	eX = dm + 1
	if eX != 144 {
		dl = eW
		cL = cL + 4
		dm = eX
		goto bR
	}
	goto bV
bY:
	e4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e4 {
		goto W
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e5
	if e5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	dq = 200
bZ:
	e6 = 1
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6+976228+dq)))
	m8 = m.Env.PyObject_Hash(m, m7)
	a = m.M
	if m8 == -1 {
		goto b0
	}
	e7 = dq + 4
	if e7 != 828 {
		dq = e7
		goto bZ
	}
	E = 0
	m9 = m.G1
	e8 = m.Env.PyLong_FromLong(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[152]))) = e8
	if e8 == E {
		b = E
		c = e6
		goto a
	}
	K = 1
	na = m.G1
	e9 = m.Env.PyLong_FromLong(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[153]))) = e9
	if e9 == 0 {
		b = E
		c = K
		goto a
	}
	nb = m.G1
	fa = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[154]))) = fa
	if fa == 0 {
		b = E
		c = K
		goto a
	}
	nc = m.G1
	fb = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[155]))) = fb
	if fb == 0 {
		b = E
		c = K
		goto a
	}
	nd = m.G1
	fc = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[156]))) = fc
	if fc == 0 {
		b = E
		c = K
		goto a
	}
	ne = m.G1
	fd = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[157]))) = fd
	if fd == 0 {
		b = E
		c = K
		goto a
	}
	nf = m.G1
	fe = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[158]))) = fe
	if fe == 0 {
		b = E
		c = K
		goto a
	}
	ng = m.G1
	ff = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[159]))) = ff
	if ff == 0 {
		b = E
		c = K
		goto a
	}
	nh = m.G1
	fg = m.Env.PyLong_FromLong(m, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[160]))) = fg
	if fg == 0 {
		b = E
		c = K
		goto a
	}
	ni = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = ni
	fh = 1
	bR = m.Env.PyTuple_Pack(m, fh, d)
	a = m.M
	if bR == 0 {
		goto b1
	}
	fi = m.G1
	fj = Fn8423(m, 0, fi+810352, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[161]))) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fk {
		dr = fj
		goto b2
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fl
	if fl != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
b3:
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[161])))
	dr = nk
b2:
	if dr != 0 {
		fm = dr
		goto X
	}
b1:
	nl = m.Env.PyErr_Occurred(m)
	a = m.M
	if nl == 0 {
		goto b4
	}
	b = 1
	c = fh
	goto a
bX:
	e3 = cO + 4
	if e3 != 0 {
		dn = dn + eZ
		cO = e3
		goto bW
	}
	goto bY
d:
	mB = 1
	b = mB
	c = mB
	goto a
q:
	if a0 == 0 {
		b = L
		c = aZ
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mz {
		b = L
		c = aZ
		goto a
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mA
	if mA != 0 {
		b = L
		c = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	b = L
	c = aZ
	goto a
r:
	mx = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < mx {
		aZ = bM
		a0 = bN
		goto q
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = my
	if my != 0 {
		aZ = bM
		a0 = bN
		goto q
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	aZ = bM
	a0 = bN
	goto q
s:
	if aY == 0 {
		goto w
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mv {
		goto w
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mw
	if mw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	if cF == 0 {
		aZ = cD
		a0 = cE
		goto q
	}
	bM = cD
	bN = cE
	bO = cF
	goto r
t:
	mt = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < mt {
		cD = bH
		cE = bI
		aY = bJ
		cF = bK
		goto s
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mu
	if mu != 0 {
		cD = bH
		cE = bI
		aY = bJ
		cF = bK
		goto s
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	cD = bH
	cE = bI
	aY = bJ
	cF = bK
	goto s
u:
	if cC == 0 {
		cD = cy
		cE = cz
		aY = cA
		cF = cB
		goto s
	}
	bH = cy
	bI = cz
	bJ = cA
	bK = cB
	bL = cC
	goto t
x:
	mr = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < mr {
		cy = cs
		cz = ct
		cA = cu
		cB = cw
		cC = cx
		goto u
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ms
	if ms != 0 {
		cy = cs
		cz = ct
		cA = cu
		cB = cw
		cC = cx
		goto u
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	cy = cs
	cz = ct
	cA = cu
	cB = cw
	cC = cx
	goto u
y:
	mp = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mp {
		goto Y
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mq
	if mq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
Y:
	if c5 == 0 {
		cy = c2
		cz = c3
		cA = c4
		cB = c6
		cC = c7
		goto u
	}
	cs = c2
	ct = c3
	cu = c4
	cv = c5
	cw = c6
	cx = c7
	goto x
o:
	c2 = bB
	cr = bC
	c3 = bD
	c4 = bE
	c5 = 0
	c6 = bF
	c7 = bG
	goto y
Z:
	mo = 0
	bB = mk
	bC = ml
	bD = mm
	bE = mo
	bF = mn
	bG = mo
	goto o
c:
	mk = l
	ml = n
	mm = o
	mn = 0
	goto Z
aa:
	mj = 0
	c2 = me
	cr = mf
	c3 = mg
	c4 = mj
	c5 = mh
	c6 = mi
	c7 = mj
	goto y
i:
	me = ax
	mf = ay
	mg = 0
	mh = az
	mi = aA
	goto aa
l:
	me = aU
	mf = aV
	mg = aW
	mh = aX
	mi = 0
	goto aa
j:
	l = av
	n = aw
	o = 0
	goto c
b:
	md = 0
	cs = h
	ct = md
	cu = i
	cv = j
	cw = md
	cx = k
	goto x
ab:
	h = ma
	i = mb
	j = mc
	k = 0
	goto b
ac:
	aU = 21
	aV = l8
	aW = l9
	aX = N
	goto l
ad:
	aU = 23
	aV = l6
	aW = l7
	aX = O
	goto l
ae:
	l5 = 0
	c2 = l1
	cr = l2
	c3 = l3
	c4 = l5
	c5 = g
	c6 = l4
	c7 = l5
	goto y
af:
	l1 = lX
	l2 = lY
	l3 = lZ
	l4 = 0
	goto ae
m:
	l1 = aR
	l2 = aS
	l3 = 0
	l4 = aT
	goto ae
z:
	lW = 0
	h = en
	i = lW
	j = g
	k = lW
	goto b
A:
	h = ek
	i = el
	j = g
	k = em
	goto b
e:
	lV = 0
	bH = B
	bI = C
	bJ = lV
	bK = lV
	bL = D
	goto t
g:
	lU = 0
	bH = F
	bI = H
	bJ = lU
	bK = lU
	bL = G
	goto t
ag:
	F = 100
	G = f
	H = lT
	goto g
f:
	h = x
	i = z
	j = A
	k = y
	goto b
ah:
	bB = lO
	bC = lP
	bD = lR
	bE = 0
	bF = lS
	bG = lQ
	goto o
v:
	lO = cY
	lP = cZ
	lQ = c0
	lR = c1
	lS = 0
	goto ah
k:
	lO = ar
	lP = as
	lQ = at
	lR = 0
	lS = au
	goto ah
ai:
	b = 1
	c = 163
	goto a
aj:
	lN = 0
	bB = d7
	bC = ao
	bD = lM
	bE = lN
	bF = lN
	bG = d6
	goto o
B:
	lL = 0
	bB = eg
	bC = eh
	bD = lL
	bE = ei
	bF = lL
	bG = ej
	goto o
ak:
	b = 1
	c = 164
	goto a
C:
	lK = 0
	bH = 167
	bI = lK
	bJ = lK
	bK = ef
	bL = ah
	goto t
D:
	mk = ec
	ml = ed
	mm = 0
	mn = ee
	goto Z
E:
	lJ = 0
	bB = cn
	bC = w
	bD = lJ
	bE = lJ
	bF = eb
	bG = q
	goto o
b0:
	b = 0
	c = e6
	goto a
X:
	fn = m.G1
	fo = 0
	fp = Fn8423(m, fm, fn+810440, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[162]))) = fp
	if fp == fo {
		goto b5
	}
	fq = m.G1
	fr = 0
	fs = Fn8423(m, fr, fq+810460, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[163]))) = fs
	if fs != 0 {
		goto b6
	}
b5:
	no = m.Env.PyErr_Occurred(m)
	a = m.M
	if no != 0 {
		goto d
	}
b6:
	np = m.Env.PyErr_Occurred(m)
	a = m.M
	if np != 0 {
		goto d
	}
	nq = m.Env.PyErr_Occurred(m)
	a = m.M
	if nq != 0 {
		goto d
	}
	nr = m.Env.PyErr_Occurred(m)
	a = m.M
	if nr != 0 {
		goto d
	}
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[164])))
	if nt == 0 {
		goto b7
	}
	ds = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[145])))
	nv = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[165])))
	nw = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[166])))
	nx = m.Env.PyObject_SetAttr(m, nu, nv, nw)
	a = m.M
	if nx < 0 {
		goto d
	}
b7:
	dt = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dt == 0 {
		goto d
	}
	ny = m.G1
	nz = m.Env.PyDict_GetItemString(m, dt, ny+38021)
	a = m.M
	if nz != 0 {
		goto b8
	}
	ft = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[145])))
	nB = m.Env.PyDict_SetItemString(m, dt, ft+38021, nA)
	a = m.M
	if nB < 0 {
		goto d
	}
b8:
	nC = Fn8424(m)
	a = m.M
	if nC < 0 {
		goto d
	}
	nD = Fn8425(m)
	a = m.M
	if nD < 0 {
		goto d
	}
	nE = Fn8426(m)
	a = m.M
	if nE < 0 {
		goto d
	}
	nF = Fn8427(m)
	a = m.M
	if nF < 0 {
		goto d
	}
	L = 1
	nG = Fn8428(m)
	a = m.M
	if 0 <= nG {
		goto b9
	}
	b = L
	c = 1
	goto a
b4:
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[161])))
	fm = nn
	goto X
b9:
	du = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[146])))
	nI = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[167])))
	nJ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[168])))
	nK = m.Env.PyDict_SetItem(m, nH, nI, nJ)
	a = m.M
	if !(0 <= nK) {
		b = L
		c = 3
		goto a
	}
	bS = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[169])))
	a2 = Fn8429(m, nM, bS, bS, bS, bS)
	a = m.M
	if a2 == 0 {
		b = L
		c = 8
		goto a
	}
	fu = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[146])))
	nO = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[169])))
	nP = m.Env.PyDict_SetItem(m, nN, nO, a2)
	a = m.M
	if !(0 <= nP) {
		l = 8
		n = a2
		o = bS
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fv {
		goto al
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fw
	if fw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
al:
	bT = 0
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[170])))
	a3 = Fn8429(m, nR, bT, bT, bT, bT)
	a = m.M
	if a3 == 0 {
		b = L
		c = 9
		goto a
	}
	fx = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[146])))
	nT = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[170])))
	nU = m.Env.PyDict_SetItem(m, nS, nT, a3)
	a = m.M
	if !(0 <= nU) {
		l = 9
		n = a3
		o = bT
		goto c
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fy {
		goto am
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fz
	if fz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
am:
	bU = 0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[171])))
	a4 = Fn8429(m, nW, bU, bU, bU, bU)
	a = m.M
	if a4 == 0 {
		b = L
		c = 10
		goto a
	}
	fA = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[146])))
	nY = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[171])))
	nZ = m.Env.PyDict_SetItem(m, nX, nY, a4)
	a = m.M
	if !(0 <= nZ) {
		l = 10
		n = a4
		o = bU
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fB {
		goto an
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fC
	if fC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
an:
	fD = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n0
	dv = 0
	n1 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[173])))
	aC = Fn8429(m, n1, d+48, 1, dv, dv)
	a = m.M
	if aC == 0 {
		b = 1
		c = 11
		goto a
	}
	fE = 11
	n2 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[172])))
	a5 = Fn8430(m, aC, fF)
	a = m.M
	if a5 == 0 {
		l = fE
		n = aC
		o = dv
		goto c
	}
	fG = 0
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[146])))
	n5 = m.Env.PyDict_SetItem(m, n4, fF, a5)
	a = m.M
	if n5 < fG {
		ax = fE
		ay = aC
		az = a5
		aA = fG
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fH {
		goto ao
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fI
	if fI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ao:
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fJ {
		goto ap
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fK
	if fK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ap:
	fL = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n6
	dw = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[175])))
	aD = Fn8429(m, n7, d+48, 1, dw, dw)
	a = m.M
	if aD == 0 {
		b = 1
		c = 12
		goto a
	}
	fM = 12
	n8 = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[174])))
	a6 = Fn8430(m, aD, fN)
	a = m.M
	if a6 == 0 {
		l = fM
		n = aD
		o = dw
		goto c
	}
	fO = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[146])))
	ob = m.Env.PyDict_SetItem(m, oa, fN, a6)
	a = m.M
	if ob < fO {
		ax = fM
		ay = aD
		az = a6
		aA = fO
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fP {
		goto aq
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fQ
	if fQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aq:
	fR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fR {
		goto ar
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fS
	if fS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ar:
	cP = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = oe
	dx = 0
	of = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[179])))
	r = Fn8429(m, of, d+48, 3, dx, dx)
	a = m.M
	if r == 0 {
		b = 1
		c = 13
		goto a
	}
	dy = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[178])))
	fU = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[177])))
	a7 = 13
	fV = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[176])))
	a8 = Fn8430(m, r, fV)
	a = m.M
	if a8 == 0 {
		l = a7
		n = r
		o = dx
		goto c
	}
	fW = 0
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[146])))
	oi = m.Env.PyDict_SetItem(m, oh, fV, a8)
	a = m.M
	if oi < fW {
		aU = a7
		aV = r
		aW = fW
		aX = a8
		goto l
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fX {
		goto as
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fY
	if fY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
as:
	a9 = Fn8430(m, r, fU)
	a = m.M
	if a9 == 0 {
		av = a7
		aw = r
		goto j
	}
	fZ = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[146])))
	ol = m.Env.PyDict_SetItem(m, ok, fU, a9)
	a = m.M
	if ol < fZ {
		aU = a7
		aV = r
		aW = fZ
		aX = a9
		goto l
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f0 {
		goto at
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f1
	if f1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
at:
	ba = Fn8430(m, r, fT)
	a = m.M
	if ba == 0 {
		av = a7
		aw = r
		goto j
	}
	f2 = 0
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[146])))
	oo = m.Env.PyDict_SetItem(m, on, fT, ba)
	a = m.M
	if oo < f2 {
		ax = a7
		ay = r
		az = ba
		aA = f2
		goto i
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f3 {
		goto au
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f4
	if f4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
au:
	f5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f5 {
		goto av
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f6
	if f6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	cQ = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[182])))
	os = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[183])))
	I = Fn8429(m, or, d+48, 2, os, 1)
	a = m.M
	if I == 0 {
		b = 1
		c = 15
		goto a
	}
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[181])))
	cR = 15
	f9 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[180])))
	bb = Fn8430(m, I, f9)
	a = m.M
	if bb == 0 {
		av = cR
		aw = I
		goto j
	}
	ga = 0
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[146])))
	ov = m.Env.PyDict_SetItem(m, ou, f9, bb)
	a = m.M
	if ov < ga {
		aU = cR
		aV = I
		aW = ga
		aX = bb
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gb {
		goto aw
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gc
	if gc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aw:
	bc = Fn8430(m, I, f8)
	a = m.M
	if bc == 0 {
		av = cR
		aw = I
		goto j
	}
	gd = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[146])))
	oy = m.Env.PyDict_SetItem(m, ox, f8, bc)
	a = m.M
	if oy < gd {
		ax = cR
		ay = I
		az = bc
		aA = gd
		goto i
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ge {
		goto ax
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gf
	if gf != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ax:
	gg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gg {
		goto ay
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gh
	if gh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	dz = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[185])))
	gi = 1
	oB = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[186])))
	aE = Fn8429(m, oA, d+48, gi, oB, gi)
	a = m.M
	if aE == 0 {
		b = 1
		c = 16
		goto a
	}
	gj = 16
	oC = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[184])))
	bd = Fn8430(m, aE, gk)
	a = m.M
	if bd == 0 {
		av = gj
		aw = aE
		goto j
	}
	gl = 0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[146])))
	oF = m.Env.PyDict_SetItem(m, oE, gk, bd)
	a = m.M
	if oF < gl {
		ax = gj
		ay = aE
		az = bd
		aA = gl
		goto i
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gm {
		goto az
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gn
	if gn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
az:
	gp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gp {
		goto aA
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gq
	if gq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aA:
	dA = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[188])))
	gr = 1
	oI = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[189])))
	aF = Fn8429(m, oH, d+48, gr, oI, gr)
	a = m.M
	if aF == 0 {
		b = 1
		c = 17
		goto a
	}
	gs = 17
	oJ = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[187])))
	be = Fn8430(m, aF, gt)
	a = m.M
	if be == 0 {
		av = gs
		aw = aF
		goto j
	}
	gu = 0
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[146])))
	oM = m.Env.PyDict_SetItem(m, oL, gt, be)
	a = m.M
	if oM < gu {
		ax = gs
		ay = aF
		az = be
		aA = gu
		goto i
	}
	gv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gv {
		goto aB
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gw
	if gw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aB:
	gx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gx {
		goto aC
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gy
	if gy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aC:
	dB = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[191])))
	gz = 1
	oP = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[192])))
	aG = Fn8429(m, oO, d+48, gz, oP, gz)
	a = m.M
	if aG == 0 {
		b = 1
		c = 18
		goto a
	}
	gA = 18
	oQ = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[190])))
	bf = Fn8430(m, aG, gB)
	a = m.M
	if bf == 0 {
		av = gA
		aw = aG
		goto j
	}
	gC = 0
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[146])))
	oT = m.Env.PyDict_SetItem(m, oS, gB, bf)
	a = m.M
	if oT < gC {
		ax = gA
		ay = aG
		az = bf
		aA = gC
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gD {
		goto aD
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gE
	if gE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aD:
	gF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gF {
		goto aE
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gG
	if gG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aE:
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[171])))
	ak = Fn8431(m, oV)
	a = m.M
	if ak == 0 {
		b = 1
		c = 20
		goto a
	}
	oW = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[193])))
	oX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if gI == 0 {
		goto ca
	}
	oY = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, ak, gH)
	a = m.M
	aH = oY
cb:
	if aH != 0 {
		goto cc
	}
	l = 20
	n = ak
	o = 0
	goto c
ca:
	oZ = m.Env.PyObject_GetAttr(m, ak, gH)
	a = m.M
	aH = oZ
	goto cb
cc:
	gJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gJ {
		goto aF
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gK
	if gK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aF:
	dC = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[194])))
	o2 = m.Env.PyObject_RichCompare(m, aH, o1, int32(5))
	a = m.M
	gL = Fn8432(m, o2)
	a = m.M
	if !(dC <= gL) {
		h = 20
		i = 0
		j = aH
		k = dC
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gM {
		goto aG
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gN
	if gN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aG:
	if gL == 0 {
		goto cd
	}
	dD = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = o4
	dE = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[179])))
	N = Fn8429(m, o5, d+48, 2, dE, dE)
	a = m.M
	if N != 0 {
		goto ce
	}
	b = 1
	c = 21
	goto a
p:
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[171])))
	al = Fn8431(m, pm)
	a = m.M
	if al != 0 {
		goto cf
	}
	b = 1
	c = 25
	goto a
aH:
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
	goto p
cd:
	dF = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = pd
	dG = 0
	pe = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[197])))
	O = Fn8429(m, pe, d+48, 2, dG, dG)
	a = m.M
	if O != 0 {
		goto cg
	}
	b = 1
	c = 23
	goto a
ce:
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[196])))
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[195])))
	bg = Fn8430(m, N, gQ)
	a = m.M
	if bg == 0 {
		ma = 21
		mb = dE
		mc = N
		goto ab
	}
	gR = 0
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[146])))
	o8 = m.Env.PyDict_SetItem(m, o7, gQ, bg)
	a = m.M
	if o8 < gR {
		l8 = bg
		l9 = gR
		goto ac
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gS {
		goto aI
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gT
	if gT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aI:
	bh = Fn8430(m, N, gP)
	a = m.M
	if bh == 0 {
		gU = 0
		h = 21
		i = gU
		j = N
		k = gU
		goto b
	}
	gV = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[146])))
	pb = m.Env.PyDict_SetItem(m, pa, gP, bh)
	a = m.M
	if pb < gV {
		l8 = bh
		l9 = gV
		goto ac
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gW {
		goto aJ
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gX
	if gX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aJ:
	gY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gY {
		goto p
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gZ
	if gZ == 0 {
		hc = N
		goto aH
	}
	goto p
cg:
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[196])))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[195])))
	bi = Fn8430(m, O, g2)
	a = m.M
	if bi == 0 {
		ma = 23
		mb = dG
		mc = O
		goto ab
	}
	g3 = 0
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[146])))
	ph = m.Env.PyDict_SetItem(m, pg, g2, bi)
	a = m.M
	if ph < g3 {
		l6 = bi
		l7 = g3
		goto ad
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < g4 {
		goto aK
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = g5
	if g5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aK:
	bj = Fn8430(m, O, g1)
	a = m.M
	if bj == 0 {
		g6 = 0
		h = 23
		i = g6
		j = O
		k = g6
		goto b
	}
	g7 = 0
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[146])))
	pk = m.Env.PyDict_SetItem(m, pj, g1, bj)
	a = m.M
	if pk < g7 {
		l6 = bj
		l7 = g7
		goto ad
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g8 {
		goto aL
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g9
	if g9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aL:
	ha = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ha {
		goto p
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hb
	if hb != 0 {
		goto p
	}
	hc = O
	goto aH
cf:
	pn = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[193])))
	po = *(*int32)(unsafe.Add(a, uint32(al)+4))
	he = *(*int32)(unsafe.Add(a, uint32(po)+72))
	if he == 0 {
		goto ch
	}
	pp = m.T0[he].(func(*base.Module, int32, int32) int32)(m, al, hd)
	a = m.M
	aI = pp
ci:
	if aI != 0 {
		goto cj
	}
	h = 25
	i = 0
	j = al
	k = dC
	goto b
ch:
	pq = m.Env.PyObject_GetAttr(m, al, hd)
	a = m.M
	aI = pq
	goto ci
cj:
	hf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hf {
		goto aM
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hg
	if hg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aM:
	hh = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[198])))
	pt = m.Env.PyObject_RichCompare(m, aI, ps, int32(5))
	a = m.M
	hi = Fn8432(m, pt)
	a = m.M
	if !(hh <= hi) {
		l = 25
		n = aI
		o = hh
		goto c
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hj {
		goto aN
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hk
	if hk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aN:
	if hi == 0 {
		goto ck
	}
	dH = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = pv
	dI = 0
	pw = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[201])))
	J = Fn8429(m, pw, d+48, 2, dI, dI)
	a = m.M
	if J != 0 {
		goto cl
	}
	b = 1
	c = 26
	goto a
n:
	d4 = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[146])))
	tS = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[202])))
	tT = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[156])))
	tU = m.Env.PyDict_SetItem(m, tR, tS, tT)
	a = m.M
	if 0 <= tU {
		goto cm
	}
	b = 1
	c = 155
	goto a
F:
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	goto n
ck:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[171])))
	an = Fn8431(m, qY)
	a = m.M
	if an != 0 {
		goto cn
	}
	b = 1
	c = 61
	goto a
cl:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[200])))
	cS = 26
	hn = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[199])))
	bk = Fn8430(m, J, hn)
	a = m.M
	if bk == 0 {
		l = cS
		n = J
		o = dI
		goto c
	}
	ho = 0
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[146])))
	pz = m.Env.PyDict_SetItem(m, py, hn, bk)
	a = m.M
	if pz < ho {
		aU = cS
		aV = J
		aW = ho
		aX = bk
		goto l
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hp {
		goto aO
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hq
	if hq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aO:
	bl = Fn8430(m, J, hm)
	a = m.M
	if bl == 0 {
		av = cS
		aw = J
		goto j
	}
	hr = 0
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[146])))
	pC = m.Env.PyDict_SetItem(m, pB, hm, bl)
	a = m.M
	if pC < hr {
		ax = cS
		ay = J
		az = bl
		aA = hr
		goto i
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hs {
		goto aP
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ht
	if ht != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aP:
	hu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hu {
		goto aQ
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hv
	if hv != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		b = 1
		c = 28
		goto a
	}
	hw = 0
	cT = 28
	hx = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[203])))
	pE = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[204])))
	pF = m.Env.PyDict_SetItem(m, s, pD, pE)
	a = m.M
	if pF < hw {
		l = cT
		n = s
		o = hw
		goto c
	}
	hy = 0
	hz = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[205])))
	pH = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[206])))
	pI = m.Env.PyDict_SetItem(m, s, pG, pH)
	a = m.M
	if pI < hy {
		l = cT
		n = s
		o = hy
		goto c
	}
	hA = 0
	hB = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[207])))
	pK = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[208])))
	pL = m.Env.PyDict_SetItem(m, s, pJ, pK)
	a = m.M
	if pL < hA {
		l = cT
		n = s
		o = hA
		goto c
	}
	dJ = 0
	bV = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[209])))
	pN = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[210])))
	pO = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[146])))
	pP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[211])))
	am = Fn8433(m, bV+810144, dJ, pM, pN, pO, pP)
	a = m.M
	if am == dJ {
		ec = cT
		ed = s
		ee = dJ
		goto D
	}
	pQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = s
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bW + 1
	if bW == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	dK = 0
	hC = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[146])))
	pS = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[209])))
	pT = m.Env.PyDict_SetItem(m, pR, pS, am)
	a = m.M
	if !(dK <= pT) {
		h = 28
		i = 0
		j = am
		k = dK
		goto b
	}
	hD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hD {
		goto aR
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hE
	if hE != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aR:
	hF = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[212])))
	pV = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[210])))
	g = Fn8434(m, pU, pV)
	a = m.M
	if g == 0 {
		b = 1
		c = 38
		goto a
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		h = 38
		i = 0
		j = g
		k = dK
		goto b
	}
	hG = 0
	hH = 38
	hI = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[213])))
	pX = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[214])))
	pY = m.Env.PyDict_SetItem(m, P, pW, pX)
	a = m.M
	if pY < hG {
		lX = hH
		lY = P
		lZ = hG
		goto af
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p0 = m.G9
	p1 = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[215])))
	if pZ != p0 {
		goto co
	}
	p2 = m.Env.PyDict_SetItem(m, g, hJ, P)
	a = m.M
	hK = p2
cp:
	hL = 0
	if hK < hL {
		aR = hH
		aS = P
		aT = hL
		goto m
	}
	hM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hM {
		goto aS
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hN
	if hN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aS:
	p4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p5 = m.G9
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[152])))
	hQ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[213])))
	if p4 != p5 {
		goto cq
	}
	p6 = m.Env.PyDict_SetItem(m, g, hQ, hP)
	a = m.M
	hR = p6
cr:
	dL = 0
	if dL <= hR {
		goto cs
	}
	h = 39
	i = 0
	j = g
	k = dL
	goto b
co:
	p3 = m.Env.PyObject_SetItem(m, g, hJ, P)
	a = m.M
	hK = p3
	goto cp
cq:
	p7 = m.Env.PyObject_SetItem(m, g, hQ, hP)
	a = m.M
	hR = p7
	goto cr
cs:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		h = 41
		i = 0
		j = g
		k = dL
		goto b
	}
	hS = 0
	hT = 41
	hU = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[207])))
	p9 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[216])))
	qa = m.Env.PyDict_SetItem(m, Q, p8, p9)
	a = m.M
	if qa < hS {
		aR = hT
		aS = Q
		aT = hS
		goto m
	}
	dM = 0
	bX = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[217])))
	qc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[210])))
	qd = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[146])))
	qe = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[218])))
	R = Fn8433(m, bX+810160, dM, qb, qc, qd, qe)
	a = m.M
	if R == dM {
		aR = hT
		aS = Q
		aT = dM
		goto m
	}
	qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = Q
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	if bY == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	qg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qh = m.G9
	qi = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[219])))
	if qg != qh {
		goto ct
	}
	qj = m.Env.PyDict_SetItem(m, g, hV, R)
	a = m.M
	hW = qj
cu:
	hX = 0
	if hX <= hW {
		goto cv
	}
	h = 41
	i = hX
	j = g
	k = R
	goto b
ct:
	qk = m.Env.PyObject_SetItem(m, g, hV, R)
	a = m.M
	hW = qk
	goto cu
cv:
	hY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hY {
		goto aT
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hZ
	if hZ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	dN = 44
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		en = dN
		goto z
	}
	h0 = 0
	h1 = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[207])))
	qm = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[216])))
	qn = m.Env.PyDict_SetItem(m, S, ql, qm)
	a = m.M
	if qn < h0 {
		ek = dN
		el = h0
		em = S
		goto A
	}
	dO = 0
	bZ = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[220])))
	qp = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[210])))
	qq = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[146])))
	qr = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[221])))
	T = Fn8433(m, bZ+810176, dO, qo, qp, qq, qr)
	a = m.M
	if T == dO {
		ek = dN
		el = dO
		em = S
		goto A
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = S
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b0 + 1
	if b0 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	qt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qu = m.G9
	qv = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[222])))
	if qt != qu {
		goto cw
	}
	qw = m.Env.PyDict_SetItem(m, g, h2, T)
	a = m.M
	h3 = qw
cx:
	h4 = 0
	if h4 <= h3 {
		goto cy
	}
	lX = 44
	lY = T
	lZ = h4
	goto af
cw:
	qx = m.Env.PyObject_SetItem(m, g, h2, T)
	a = m.M
	h3 = qx
	goto cx
cy:
	h5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h5 {
		goto aU
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h6
	if h6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aU:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		en = 47
		goto z
	}
	h7 = 0
	cU = 47
	h8 = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[203])))
	qz = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[223])))
	qA = m.Env.PyDict_SetItem(m, t, qy, qz)
	a = m.M
	if qA < h7 {
		aR = cU
		aS = t
		aT = h7
		goto m
	}
	h9 = 0
	ia = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[205])))
	qC = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[206])))
	qD = m.Env.PyDict_SetItem(m, t, qB, qC)
	a = m.M
	if qD < h9 {
		aR = cU
		aS = t
		aT = h9
		goto m
	}
	ib = 0
	ic = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[207])))
	qF = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[224])))
	qG = m.Env.PyDict_SetItem(m, t, qE, qF)
	a = m.M
	if qG < ib {
		aR = cU
		aS = t
		aT = ib
		goto m
	}
	dP = 0
	b1 = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[225])))
	qI = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[210])))
	qJ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[146])))
	qK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[226])))
	U = Fn8433(m, b1+810192, dP, qH, qI, qJ, qK)
	a = m.M
	if U == dP {
		aR = cU
		aS = t
		aT = dP
		goto m
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = t
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b2 + 1
	if b2 == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	qM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qN = m.G9
	qO = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[227])))
	if qM != qN {
		goto cz
	}
	qP = m.Env.PyDict_SetItem(m, g, id, U)
	a = m.M
	ie = qP
cA:
	ig = 0
	if ig <= ie {
		goto cB
	}
	h = 47
	i = ig
	j = g
	k = U
	goto b
cz:
	qQ = m.Env.PyObject_SetItem(m, g, id, U)
	a = m.M
	ie = qQ
	goto cA
cB:
	ih = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ih {
		goto aV
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ii
	if ii != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aV:
	ij = 38
	ik = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[212])))
	qS = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[149])))
	aJ = Fn8435(m, qR, qS, g)
	a = m.M
	if aJ == 0 {
		en = ij
		goto z
	}
	qT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	il = 0
	im = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[146])))
	qV = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[212])))
	qW = m.Env.PyDict_SetItem(m, qU, qV, aJ)
	a = m.M
	if qW < il {
		ek = ij
		el = il
		em = aJ
		goto A
	}
	in = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < in {
		goto aW
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = io
	if io != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aW:
	ip = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ip {
		goto n
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iq
	if iq == 0 {
		d3 = g
		goto F
	}
	goto n
cn:
	qZ = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[193])))
	q0 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	is = *(*int32)(unsafe.Add(a, uint32(q0)+72))
	if is == 0 {
		goto cC
	}
	q1 = m.T0[is].(func(*base.Module, int32, int32) int32)(m, an, ir)
	a = m.M
	aK = q1
cD:
	if aK != 0 {
		goto cE
	}
	it = 0
	h = 61
	i = it
	j = an
	k = it
	goto b
cC:
	q2 = m.Env.PyObject_GetAttr(m, an, ir)
	a = m.M
	aK = q2
	goto cD
cE:
	iu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iu {
		goto aX
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iv
	if iv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aX:
	dQ = 0
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[228])))
	q5 = m.Env.PyObject_RichCompare(m, aK, q4, int32(5))
	a = m.M
	iw = Fn8432(m, q5)
	a = m.M
	if !(dQ <= iw) {
		B = 61
		C = dQ
		D = aK
		goto e
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ix {
		goto aY
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iy
	if iy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aY:
	if iw == 0 {
		goto cF
	}
	b3 = 0
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[229])))
	bm = Fn8429(m, q7, b3, b3, b3, b3)
	a = m.M
	if bm != 0 {
		goto cG
	}
	b = 1
	c = 62
	goto a
cF:
	jK = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[212])))
	sP = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[210])))
	e = Fn8434(m, sO, sP)
	a = m.M
	if e != 0 {
		goto cH
	}
	b = 1
	c = 138
	goto a
cG:
	iz = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[146])))
	q9 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[229])))
	ra = m.Env.PyDict_SetItem(m, q8, q9, bm)
	a = m.M
	if !(0 <= ra) {
		B = 62
		C = b3
		D = bm
		goto e
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iA {
		goto aZ
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iB
	if iB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aZ:
	b4 = 0
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[230])))
	bn = Fn8429(m, rc, b4, b4, b4, b4)
	a = m.M
	if bn == 0 {
		b = 1
		c = 63
		goto a
	}
	iC = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[146])))
	re = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[230])))
	rf = m.Env.PyDict_SetItem(m, rd, re, bn)
	a = m.M
	if !(0 <= rf) {
		B = 63
		C = b4
		D = bn
		goto e
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iD {
		goto a0
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iE
	if iE != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a0:
	dR = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[146])))
	rh = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[231])))
	ri = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[154])))
	rj = m.Env.PyDict_SetItem(m, rg, rh, ri)
	a = m.M
	if !(0 <= rj) {
		b = 1
		c = 65
		goto a
	}
	dS = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[146])))
	rl = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[232])))
	rm = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[152])))
	rn = m.Env.PyDict_SetItem(m, rk, rl, rm)
	a = m.M
	if !(0 <= rn) {
		b = 1
		c = 66
		goto a
	}
	dT = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[146])))
	rp = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[233])))
	rq = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[153])))
	rr = m.Env.PyDict_SetItem(m, ro, rp, rq)
	a = m.M
	if !(0 <= rr) {
		b = 1
		c = 67
		goto a
	}
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[233])))
	aL = Fn8431(m, rt)
	a = m.M
	if aL == 0 {
		b = 1
		c = 68
		goto a
	}
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[231])))
	bo = Fn8431(m, rv)
	a = m.M
	if bo == 0 {
		B = 68
		C = 0
		D = aL
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aL
	bp = m.Env.PyTuple_FromArray(m, d+48, int32(2))
	a = m.M
	if bp == 0 {
		h = 68
		i = 0
		j = bo
		k = aL
		goto b
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iF {
		goto a1
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iG
	if iG != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a1:
	iH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iH {
		goto a2
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iI
	if iI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
a2:
	cV = 0
	iJ = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[146])))
	rx = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[234])))
	ry = m.Env.PyDict_SetItem(m, rw, rx, bp)
	a = m.M
	if !(cV <= ry) {
		l = 68
		n = bp
		o = cV
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iK {
		goto a3
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iL
	if iL != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a3:
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[232])))
	aM = Fn8431(m, rA)
	a = m.M
	if aM == 0 {
		b = 1
		c = 69
		goto a
	}
	iM = 69
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[231])))
	bq = Fn8431(m, rC)
	a = m.M
	if bq == 0 {
		l = iM
		n = aM
		o = cV
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aM
	br = m.Env.PyTuple_FromArray(m, d+48, int32(2))
	a = m.M
	if br == 0 {
		aU = iM
		aV = aM
		aW = cV
		aX = bq
		goto l
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iN {
		goto a4
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iO
	if iO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a4:
	iP = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iP {
		goto a5
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iQ
	if iQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a5:
	iR = 0
	iS = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[146])))
	rE = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[235])))
	rF = m.Env.PyDict_SetItem(m, rD, rE, br)
	a = m.M
	if !(iR <= rF) {
		B = 69
		C = iR
		D = br
		goto e
	}
	iT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iT {
		goto a6
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = iU
	if iU != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a6:
	iV = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[236])))
	rH = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[237])))
	bs = Fn8436(m, rG, rH)
	a = m.M
	if bs == 0 {
		b = 1
		c = 71
		goto a
	}
	dU = 0
	iW = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[146])))
	rJ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[238])))
	rK = m.Env.PyDict_SetItem(m, rI, rJ, bs)
	a = m.M
	if !(dU <= rK) {
		B = 71
		C = dU
		D = bs
		goto e
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iX {
		goto a7
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iY
	if iY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a7:
	iZ = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[212])))
	rM = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[210])))
	f = Fn8434(m, rL, rM)
	a = m.M
	if f == 0 {
		b = 1
		c = 100
		goto a
	}
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		lT = dU
		goto ag
	}
	i0 = 0
	i1 = 100
	i2 = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[213])))
	rO = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[214])))
	rP = m.Env.PyDict_SetItem(m, V, rN, rO)
	a = m.M
	if rP < i0 {
		x = i1
		y = f
		z = i0
		A = V
		goto f
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rR = m.G9
	rS = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[215])))
	if rQ != rR {
		goto cI
	}
	rT = m.Env.PyDict_SetItem(m, f, i3, V)
	a = m.M
	i4 = rT
cJ:
	i5 = 0
	if i4 < i5 {
		x = i1
		y = f
		z = i5
		A = V
		goto f
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i6 {
		goto a8
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = i7
	if i7 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a8:
	rV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rW = m.G9
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[152])))
	ja = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[213])))
	if rV != rW {
		goto cK
	}
	rX = m.Env.PyDict_SetItem(m, f, ja, i9)
	a = m.M
	jb = rX
cL:
	dV = 0
	if dV <= jb {
		goto cM
	}
	F = 101
	G = f
	H = dV
	goto g
cI:
	rU = m.Env.PyObject_SetItem(m, f, i3, V)
	a = m.M
	i4 = rU
	goto cJ
cK:
	rY = m.Env.PyObject_SetItem(m, f, ja, i9)
	a = m.M
	jb = rY
	goto cL
cM:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		F = 103
		G = f
		H = dV
		goto g
	}
	jc = 0
	jd = 103
	je = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[207])))
	r0 = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[216])))
	r1 = m.Env.PyDict_SetItem(m, W, rZ, r0)
	a = m.M
	if r1 < jc {
		x = jd
		y = f
		z = jc
		A = W
		goto f
	}
	dW = 0
	b5 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[217])))
	r3 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[210])))
	r4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[146])))
	r5 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[239])))
	X = Fn8433(m, b5+810208, dW, r2, r3, r4, r5)
	a = m.M
	if X == dW {
		x = jd
		y = f
		z = dW
		A = W
		goto f
	}
	r6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
	if b6 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	r7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r8 = m.G9
	r9 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[219])))
	if r7 != r8 {
		goto cN
	}
	sa = m.Env.PyDict_SetItem(m, f, jf, X)
	a = m.M
	jg = sa
cO:
	jh = 0
	if jh <= jg {
		goto cP
	}
	cY = 103
	cZ = X
	c0 = f
	c1 = jh
	goto v
cN:
	sb = m.Env.PyObject_SetItem(m, f, jf, X)
	a = m.M
	jg = sb
	goto cO
cP:
	ji = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ji {
		goto a9
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jj
	if jj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a9:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		F = 110
		G = f
		H = 0
		goto g
	}
	jk = 0
	jl = 110
	jm = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[207])))
	sd = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[216])))
	se = m.Env.PyDict_SetItem(m, Y, sc, sd)
	a = m.M
	if se < jk {
		ar = jl
		as = Y
		at = f
		au = jk
		goto k
	}
	dX = 0
	b7 = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[220])))
	sg = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[210])))
	sh = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[146])))
	si = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[240])))
	Z = Fn8433(m, b7+810224, dX, sf, sg, sh, si)
	a = m.M
	if Z == dX {
		ar = jl
		as = Y
		at = f
		au = dX
		goto k
	}
	sj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = Y
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b8 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8 + 1
	if b8 == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
L:
	sk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sl = m.G9
	sm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[222])))
	if sk != sl {
		goto cQ
	}
	sn = m.Env.PyDict_SetItem(m, f, jn, Z)
	a = m.M
	jo = sn
cR:
	jp = 0
	if jp <= jo {
		goto cS
	}
	h = 110
	i = jp
	j = Z
	k = f
	goto b
cQ:
	so = m.Env.PyObject_SetItem(m, f, jn, Z)
	a = m.M
	jo = so
	goto cR
cS:
	jq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jq {
		goto ba
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jr
	if jr != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ba:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		F = 114
		G = f
		H = 0
		goto g
	}
	js = 0
	cW = 114
	jt = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[203])))
	sq = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[223])))
	sr = m.Env.PyDict_SetItem(m, u, sp, sq)
	a = m.M
	if sr < js {
		x = cW
		y = f
		z = js
		A = u
		goto f
	}
	ju = 0
	jv = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[205])))
	st = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[206])))
	su = m.Env.PyDict_SetItem(m, u, ss, st)
	a = m.M
	if su < ju {
		x = cW
		y = f
		z = ju
		A = u
		goto f
	}
	jw = 0
	jx = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[207])))
	sw = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[224])))
	sx = m.Env.PyDict_SetItem(m, u, sv, sw)
	a = m.M
	if sx < jw {
		x = cW
		y = f
		z = jw
		A = u
		goto f
	}
	dY = 0
	b9 = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[225])))
	sz = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[210])))
	sA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[146])))
	sB = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[241])))
	aa = Fn8433(m, b9+810240, dY, sy, sz, sA, sB)
	a = m.M
	if aa == dY {
		x = cW
		y = f
		z = dY
		A = u
		goto f
	}
	sC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = u
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ca + 1
	if ca == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	sD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sE = m.G9
	sF = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[227])))
	if sD != sE {
		goto cT
	}
	sG = m.Env.PyDict_SetItem(m, f, jy, aa)
	a = m.M
	jz = sG
cU:
	jA = 0
	if jA <= jz {
		goto cV
	}
	cY = 114
	cZ = aa
	c0 = f
	c1 = jA
	goto v
cT:
	sH = m.Env.PyObject_SetItem(m, f, jy, aa)
	a = m.M
	jz = sH
	goto cU
cV:
	jB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jB {
		goto bb
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jC
	if jC != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bb:
	jD = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[212])))
	sJ = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[149])))
	aN = Fn8435(m, sI, sJ, f)
	a = m.M
	if aN == 0 {
		lT = 0
		goto ag
	}
	sK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	jE = 0
	jF = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[146])))
	sM = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[212])))
	sN = m.Env.PyDict_SetItem(m, sL, sM, aN)
	a = m.M
	if !(jE <= sN) {
		cY = 100
		cZ = aN
		c0 = f
		c1 = jE
		goto v
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jG {
		goto bc
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jH
	if jH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bc:
	jI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jI {
		goto n
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jJ
	if jJ == 0 {
		d3 = f
		goto F
	}
	goto n
cH:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		F = 138
		G = e
		H = dQ
		goto g
	}
	jL = 0
	jM = 138
	jN = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[213])))
	sR = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[214])))
	sS = m.Env.PyDict_SetItem(m, ab, sQ, sR)
	a = m.M
	if sS < jL {
		ar = jM
		as = ab
		at = e
		au = jL
		goto k
	}
	sT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sU = m.G9
	sV = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[215])))
	if sT != sU {
		goto cW
	}
	sW = m.Env.PyDict_SetItem(m, e, jO, ab)
	a = m.M
	jP = sW
cX:
	jQ = 0
	if jP < jQ {
		ar = jM
		as = ab
		at = e
		au = jQ
		goto k
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jR {
		goto bd
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jS
	if jS != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bd:
	sY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sZ = m.G9
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[152])))
	jV = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[213])))
	if sY != sZ {
		goto cY
	}
	s0 = m.Env.PyDict_SetItem(m, e, jV, jU)
	a = m.M
	jW = s0
cZ:
	dZ = 0
	if dZ <= jW {
		goto c0
	}
	F = 139
	G = e
	H = dZ
	goto g
cW:
	sX = m.Env.PyObject_SetItem(m, e, jO, ab)
	a = m.M
	jP = sX
	goto cX
cY:
	s1 = m.Env.PyObject_SetItem(m, e, jV, jU)
	a = m.M
	jW = s1
	goto cZ
c0:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		F = 141
		G = e
		H = dZ
		goto g
	}
	jX = 0
	jY = 141
	jZ = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[207])))
	s3 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[216])))
	s4 = m.Env.PyDict_SetItem(m, ac, s2, s3)
	a = m.M
	if s4 < jX {
		ar = jY
		as = ac
		at = e
		au = jX
		goto k
	}
	d0 = 0
	cb = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[217])))
	s6 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[210])))
	s7 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[146])))
	s8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[242])))
	ad = Fn8433(m, cb+810256, d0, s5, s6, s7, s8)
	a = m.M
	if ad == d0 {
		ar = jY
		as = ac
		at = e
		au = d0
		goto k
	}
	s9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = ac
	cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cc {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cc + 1
	if cc == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cc
	if cc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	ta = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tb = m.G9
	tc = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[219])))
	if ta != tb {
		goto c1
	}
	td = m.Env.PyDict_SetItem(m, e, j0, ad)
	a = m.M
	j1 = td
c2:
	j2 = 0
	if j2 <= j1 {
		goto c3
	}
	h = 141
	i = j2
	j = ad
	k = e
	goto b
c1:
	te = m.Env.PyObject_SetItem(m, e, j0, ad)
	a = m.M
	j1 = te
	goto c2
c3:
	j3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < j3 {
		goto be
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = j4
	if j4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
be:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		F = 144
		G = e
		H = 0
		goto g
	}
	j5 = 0
	cX = 144
	j6 = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[203])))
	tg = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[223])))
	th = m.Env.PyDict_SetItem(m, v, tf, tg)
	a = m.M
	if th < j5 {
		x = cX
		y = e
		z = j5
		A = v
		goto f
	}
	j7 = 0
	j8 = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[205])))
	tj = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[206])))
	tk = m.Env.PyDict_SetItem(m, v, ti, tj)
	a = m.M
	if tk < j7 {
		x = cX
		y = e
		z = j7
		A = v
		goto f
	}
	j9 = 0
	ka = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[207])))
	tm = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[224])))
	tn = m.Env.PyDict_SetItem(m, v, tl, tm)
	a = m.M
	if tn < j9 {
		x = cX
		y = e
		z = j9
		A = v
		goto f
	}
	d1 = 0
	cd = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[225])))
	tp = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[210])))
	tq = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[146])))
	tr = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[243])))
	ae = Fn8433(m, cd+810272, d1, to, tp, tq, tr)
	a = m.M
	if ae == d1 {
		x = cX
		y = e
		z = d1
		A = v
		goto f
	}
	ts = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = v
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ce + 1
	if ce == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ce
	if ce != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	tt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tu = m.G9
	tv = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[227])))
	if tt != tu {
		goto c4
	}
	tw = m.Env.PyDict_SetItem(m, e, kb, ae)
	a = m.M
	kc = tw
c5:
	kd = 0
	if kd <= kc {
		goto c6
	}
	cY = 144
	cZ = ae
	c0 = e
	c1 = kd
	goto v
c4:
	tx = m.Env.PyObject_SetItem(m, e, kb, ae)
	a = m.M
	kc = tx
	goto c5
c6:
	ke = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ke {
		goto bf
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kf
	if kf != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bf:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		F = 151
		G = e
		H = 0
		goto g
	}
	kg = 0
	kh = 151
	ki = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[207])))
	tz = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[216])))
	tA = m.Env.PyDict_SetItem(m, af, ty, tz)
	a = m.M
	if tA < kg {
		ar = kh
		as = af
		at = e
		au = kg
		goto k
	}
	d2 = 0
	cf = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[220])))
	tC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[210])))
	tD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[146])))
	tE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[244])))
	ag = Fn8433(m, cf+810288, d2, tB, tC, tD, tE)
	a = m.M
	if ag == d2 {
		ar = kh
		as = af
		at = e
		au = d2
		goto k
	}
	tF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = af
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cg + 1
	if cg == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cg
	if cg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
P:
	tG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tH = m.G9
	tI = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[222])))
	if tG != tH {
		goto c7
	}
	tJ = m.Env.PyDict_SetItem(m, e, kj, ag)
	a = m.M
	kk = tJ
c8:
	kl = 0
	if kl <= kk {
		goto c9
	}
	h = 151
	i = kl
	j = ag
	k = e
	goto b
c7:
	tK = m.Env.PyObject_SetItem(m, e, kj, ag)
	a = m.M
	kk = tK
	goto c8
c9:
	km = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < km {
		goto bg
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kn
	if kn != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bg:
	ko = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[212])))
	tM = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[149])))
	aO = Fn8435(m, tL, tM, e)
	a = m.M
	if aO == 0 {
		F = 138
		G = e
		H = 0
		goto g
	}
	tN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	kp = 0
	kq = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[146])))
	tP = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[212])))
	tQ = m.Env.PyDict_SetItem(m, tO, tP, aO)
	a = m.M
	if !(kp <= tQ) {
		h = 138
		i = kp
		j = aO
		k = e
		goto b
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kr {
		goto bh
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ks
	if ks != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bh:
	kt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kt {
		goto n
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ku
	if ku != 0 {
		goto n
	}
	d3 = e
	goto F
cm:
	d5 = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[146])))
	tW = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[245])))
	tX = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[160])))
	tY = m.Env.PyDict_SetItem(m, tV, tW, tX)
	a = m.M
	if !(0 <= tY) {
		b = 1
		c = 156
		goto a
	}
	kv = 160
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[178])))
	ch = Fn8431(m, t0)
	a = m.M
	if ch == 0 {
		b = 1
		c = kv
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = t2
	bt = Fn8437(m, ch, d+52, -2147483647)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kw {
		goto bi
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kx
	if kx != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bi:
	if bt == 0 {
		b = 1
		c = kv
		goto a
	}
	ky = 0
	kz = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[146])))
	t4 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[224])))
	t5 = m.Env.PyDict_SetItem(m, t3, t4, bt)
	a = m.M
	if !(ky <= t5) {
		B = 160
		C = ky
		D = bt
		goto e
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kA {
		goto bj
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = kB
	if kB != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bj:
	kC = 161
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[195])))
	ci = Fn8431(m, t7)
	a = m.M
	if ci == 0 {
		b = 1
		c = kC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = t9
	bu = Fn8437(m, ci, d+52, -2147483647)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kD {
		goto bk
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kE
	if kE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bk:
	if bu == 0 {
		b = 1
		c = kC
		goto a
	}
	kF = 0
	kG = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[146])))
	ub = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[246])))
	uc = m.Env.PyDict_SetItem(m, ua, ub, bu)
	a = m.M
	if !(kF <= uc) {
		B = 161
		C = kF
		D = bu
		goto e
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kH {
		goto bl
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = kI
	if kI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bl:
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[190])))
	ao = Fn8431(m, ue)
	a = m.M
	if ao == 0 {
		goto ai
	}
	d6 = 0
	d7 = 163
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[172])))
	aP = Fn8431(m, ug)
	a = m.M
	if aP == 0 {
		lM = 0
		goto aj
	}
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[212])))
	bv = Fn8431(m, ui)
	a = m.M
	if bv == 0 {
		eg = d7
		eh = ao
		ei = aP
		ej = d6
		goto B
	}
	bw = Fn8438(m, aP, bv)
	a = m.M
	if bw == 0 {
		bB = d7
		bC = ao
		bD = 0
		bE = aP
		bF = bv
		bG = d6
		goto o
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kJ {
		goto bm
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kK
	if kK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bm:
	kL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kL {
		goto bn
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kM
	if kM != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bn:
	cj = Fn8438(m, ao, bw)
	a = m.M
	if cj == 0 {
		lM = bw
		goto aj
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kN {
		goto bo
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kO
	if kO != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bo:
	kP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kP {
		goto bp
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kQ
	if kQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = uk
	bx = Fn8437(m, cj, d+52, -2147483647)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kR {
		goto bq
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kS
	if kS != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bq:
	if bx == 0 {
		goto ai
	}
	kT = 0
	kU = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[146])))
	um = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[248])))
	un = m.Env.PyDict_SetItem(m, ul, um, bx)
	a = m.M
	if !(kT <= un) {
		B = 163
		C = kT
		D = bx
		goto e
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kV {
		goto br
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kW
	if kW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
br:
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[190])))
	aQ = Fn8431(m, up)
	a = m.M
	if aQ == 0 {
		goto ak
	}
	kX = 164
	kY = 0
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[187])))
	by = Fn8431(m, ur)
	a = m.M
	if by == 0 {
		h = kX
		i = 0
		j = aQ
		k = kY
		goto b
	}
	ck = Fn8438(m, aQ, by)
	a = m.M
	if ck == 0 {
		kZ = 0
		cs = kX
		ct = by
		cu = kZ
		cv = aQ
		cw = kZ
		cx = kY
		goto x
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < k0 {
		goto bs
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = k1
	if k1 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bs:
	k2 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < k2 {
		goto bt
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = k3
	if k3 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ut
	bz = Fn8437(m, ck, d+52, -2147483647)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < k4 {
		goto bu
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = k5
	if k5 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bu:
	if bz == 0 {
		goto ak
	}
	k6 = 0
	k7 = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[146])))
	uv = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[249])))
	uw = m.Env.PyDict_SetItem(m, uu, uv, bz)
	a = m.M
	if !(k6 <= uw) {
		B = 164
		C = k6
		D = bz
		goto e
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < k8 {
		goto bv
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = k9
	if k9 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bv:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		b = 1
		c = 167
		goto a
	}
	la = 0
	lb = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[250])))
	uy = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[251])))
	uz = m.Env.PyDict_SetItem(m, ah, ux, uy)
	a = m.M
	if uz < la {
		ef = la
		goto C
	}
	lc = 0
	ld = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[207])))
	uB = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[216])))
	uC = m.Env.PyDict_SetItem(m, ah, uA, uB)
	a = m.M
	if uC < lc {
		ef = lc
		goto C
	}
	d8 = 0
	cl = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[252])))
	uE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[210])))
	uF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[146])))
	uG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[253])))
	ap = Fn8433(m, cl+810304, d8, uD, uE, uF, uG)
	a = m.M
	if ap == d8 {
		ef = d8
		goto C
	}
	uH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = ah
	cm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cm {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm + 1
	if cm == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm
	if cm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	le = 0
	lf = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[146])))
	uJ = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[252])))
	uK = m.Env.PyDict_SetItem(m, uI, uJ, ap)
	a = m.M
	if !(le <= uK) {
		l = 167
		n = ap
		o = le
		goto c
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lg {
		goto bw
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lh
	if lh != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bw:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = 1
		c = 174
		goto a
	}
	d9 = 0
	cn = 174
	uL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[254])))
	uN = m.G5
	uO = m.Env.PyDict_SetItem(m, w, uM, uN)
	a = m.M
	if uO < d9 {
		ec = cn
		ed = w
		ee = d9
		goto D
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		ec = cn
		ed = w
		ee = d9
		goto D
	}
	li = 0
	lj = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[203])))
	uQ = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[255])))
	uR = m.Env.PyDict_SetItem(m, q, uP, uQ)
	a = m.M
	if uR < li {
		eb = li
		goto E
	}
	lk = 0
	ll = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[254])))
	uT = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[256])))
	uU = m.Env.PyDict_SetItem(m, q, uS, uT)
	a = m.M
	if uU < lk {
		eb = lk
		goto E
	}
	lm = 0
	ln = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[205])))
	uW = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[257])))
	uX = m.Env.PyDict_SetItem(m, q, uV, uW)
	a = m.M
	if uX < lm {
		eb = lm
		goto E
	}
	ea = 0
	lo = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[207])))
	uZ = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[224])))
	u0 = m.Env.PyDict_SetItem(m, q, uY, uZ)
	a = m.M
	if u0 < ea {
		eg = cn
		eh = w
		ei = ea
		ej = q
		goto B
	}
	co = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[258])))
	u2 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[210])))
	u3 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[146])))
	u4 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[259])))
	ai = Fn8433(m, co+810320, 8, u1, u2, u3, u4)
	a = m.M
	if ai == 0 {
		eg = cn
		eh = w
		ei = ea
		ej = q
		goto B
	}
	u5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+68)) = w
	lp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lp {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = lp + 1
da:
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = q
	lq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lq {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = lq + 1
db:
	lr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lr {
		goto bx
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ls
	if ls != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bx:
	lt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lt {
		goto by
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lu
	if lu != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
by:
	lv = 0
	lw = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[146])))
	u7 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[258])))
	u8 = m.Env.PyDict_SetItem(m, u6, u7, ai)
	a = m.M
	if !(lv <= u8) {
		bM = 174
		bN = lv
		bO = ai
		goto r
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lx {
		goto bz
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ly
	if ly != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bz:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		b = 1
		c = 231
		goto a
	}
	lz = 231
	lA = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[207])))
	va = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[187])))
	vb = m.Env.PyDict_SetItem(m, aj, u9, va)
	a = m.M
	if !(0 <= vb) {
		bM = lz
		bN = 0
		bO = aj
		goto r
	}
	cp = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[260])))
	vd = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[210])))
	ve = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[146])))
	vf = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[261])))
	aq = Fn8433(m, cp+810336, 0, vc, vd, ve, vf)
	a = m.M
	if aq == 0 {
		bM = lz
		bN = 0
		bO = aj
		goto r
	}
	vg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = aj
	cq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq + 1
	if cq == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
R:
	lB = 0
	lC = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[146])))
	vi = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[260])))
	vj = m.Env.PyDict_SetItem(m, vh, vi, aq)
	a = m.M
	if !(lB <= vj) {
		B = 231
		C = lB
		D = aq
		goto e
	}
	lD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lD {
		goto bA
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lE
	if lE != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bA:
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		goto d
	}
	lF = 0
	lG = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[146])))
	vl = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[262])))
	vm = m.Env.PyDict_SetItem(m, vk, vl, bA)
	a = m.M
	if !(lF <= vm) {
		B = 1
		C = lF
		D = bA
		goto e
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lH {
		goto h
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = lI
	if lI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto h
bF:
	vu = m.Env.PyErr_Occurred(m)
	a = m.M
	if vu != 0 {
		goto h
	}
	vv = m.G1
	vw = m.G3
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	m.Env.PyErr_SetString(m, vx, vv+38016)
	a = m.M
	goto h
bH:
	mI = 0
	goto bI
}
func Fn12955(m *base.Module, l0 int32) int32 {
	a := m.M
	var iI, d, iJ, c4, iK, iL, iM, c5, c6, bM, b3, c7, c8, c9, da, db int32
	var dc, b4, iN, iO, iP, iQ, b5, dd, b6, de, iR, df, b7, iS, dg, iT int32
	var dh, di, dj, dk, dl, dm, dn, b8, s, a0, do, dp, b9, iU, iV, aL int32
	var bN, an, iW, iX, dq, dr, iY, ds, dt, ca, a1, iZ, i0, cb, bO, cc int32
	var cd, bP, bQ, ce, cf, bR, cg, i1, i2, du, dv, bS, i3, bT, dw, dx int32
	var i4, dy, dz, ch, bU, dA, i5, dB, dC, ci, cj, dD, dE, dF, dG, dH int32
	var ck, dI, i6, i7, i8, dJ, A, i9, dK, ao, ja, dL, jb, dM, jc, dN int32
	var jd, dO, je, dP, jf, dQ, jg, jh, dR, a2, dS, dT, dU, dV, ji, jj int32
	var dW, jk, jl, jm, jn, cl, jo, jp, jq, jr, cm, js, jt, dX, ju, jv int32
	var jw, jx, jy, jz, jA, jB, jC, aM, dY, dZ, jD, jE, jF, d0, d1, o int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, aN, d2, d3, jQ, jR, jS int32
	var d4, d5, jT, jU, i, aO, d6, d7, jV, jW, jX, d8, d9, jY, aP, ea int32
	var eb, jZ, j0, j1, ec, ed, a3, j2, j3, j4, j5, ap, j6, ee, ef, j7 int32
	var j8, j9, eg, eh, v, ei, cn, ka, kb, kc, kd, co, ej, ke, kf, kg int32
	var a4, kh, ki, kj, kk, B, kl, km, cp, ek, a5, el, em, kn, ko, kp int32
	var en, eo, a6, kq, kr, ks, kt, r, ku, bV, kv, kw, ep, cq, kx, ky int32
	var eq, kz, kA, kB, er, kC, kD, es, et, kE, kF, kG, eu, ev, a7, kH int32
	var kI, kJ, kK, aq, kL, ew, ex, kM, kN, kO, ey, ez, a8, kP, kQ, kR int32
	var kS, ar, kT, cr, eA, kU, kV, kW, eB, eC, kX, eD, kY, kZ, eE, k0 int32
	var k1, k2, k3, as, k4, k5, aQ, eF, eG, eH, eI, k6, k7, k8, eJ, eK int32
	var C, cs, eL, k9, la, lb, lc, a9, ld, le, lf, lg, R, lh, ba, eM int32
	var eN, li, lj, lk, eO, eP, D, ct, eQ, ll, lm, ln, lo, bb, lp, lq int32
	var lr, ls, S, lt, bc, eR, eS, lu, lv, lw, eT, eU, cu, lx, ly, lz int32
	var lA, cv, lB, lC, lD, lE, cw, lF, lG, lH, lI, w, eV, cx, lJ, lK int32
	var lL, lM, cy, eW, lN, lO, lP, bd, lQ, lR, lS, lT, T, lU, be, eX int32
	var eY, lV, lW, lX, eZ, e0, lY, lZ, U, l1, e1, l2, e2, l3, l4, at int32
	var e3, e4, e5, e6, l5, au, e7, V, e8, e9, fa, fb, fc, fd, l6, l7 int32
	var W, l8, fe, l9, ff, ma, mb, fg, fh, fi, fj, fk, fl, t, bW, mc int32
	var md, me, mf, fm, mg, mh, mi, mj, mk, ml, mm, bf, mn, mo, mp, mq int32
	var E, mr, ms, cz, fn, bg, fo, fp, mt, mu, mv, fq, fr, mw, mx, X int32
	var my, fs, mz, ft, mA, mB, Y, fu, fv, mC, mD, aR, fw, fx, fy, mE int32
	var av, fz, Z, fA, fB, fC, fD, fE, fF, fG, fH, fI, mF, mG, aa, mH int32
	var fJ, mI, fK, mJ, mK, fL, fM, fN, fO, fP, fQ, x, fR, cA, mL, mM int32
	var mN, mO, cB, fS, mP, mQ, mR, bh, mS, mT, mU, mV, ab, mW, bi, fT int32
	var fU, mX, mY, mZ, fV, fW, m0, m1, ac, m2, fX, m3, fY, m4, m5, aw int32
	var fZ, f0, cC, f1, m6, ax, f2, ad, f3, f4, f5, f6, f7, f8, m7, m8 int32
	var ae, m9, f9, na, ga, nb, nc, gb, gc, gd, ge, gf, gg, u, gh, bX int32
	var nd, ne, nf, ng, gi, gj, nh, ni, nj, cD, nk, nl, nm, nn, bj, no int32
	var np, nq, nr, F, ns, nt, cE, gk, bk, gl, gm, nu, nv, nw, gn, gp int32
	var nx, ny, af, nz, gq, nA, gr, nB, nC, ay, gs, gt, cF, cG, nD, nE int32
	var az, gu, ag, gv, gw, gx, gy, gz, cH, cI, cJ, cK, nF, nG, ah, nH int32
	var gA, nI, gB, nJ, nK, gC, gD, gE, gF, gG, gH, G, cL, gI, gJ, nL int32
	var nM, nN, bl, nO, nP, nQ, nR, ai, nS, bm, gK, gL, nT, nU, nV, gM int32
	var gN, H, cM, gO, gP, nW, nX, nY, bn, nZ, n0, n1, n2, I, n3, n4 int32
	var cN, gQ, bo, gR, gS, n5, n6, n7, gT, gU, p, gV, bp, n8, n9, oa int32
	var ob, gW, gX, oc, od, oe, gY, of, og, oh, oi, cO, oj, ok, ol, om int32
	var bq, on, oo, op, oq, aj, or, br, gZ, g0, os, ot, ou, g1, g2, q int32
	var g3, bs, ov, ow, ox, oy, g4, oz, oA, oB, oC, g5, g6, oD, oE, oF int32
	var cP, oG, oH, oI, oJ, bt, oK, oL, oM, oN, ak, oO, bu, g7, g8, oP int32
	var oQ, oR, g9, ha, J, cQ, hb, hc, oS, oT, oU, bv, oV, oW, oX, oY int32
	var K, oZ, o0, cR, hd, bw, he, hf, o1, o2, o3, hg, hh, y, hi, cS int32
	var hj, o4, o5, o6, cT, o7, o8, o9, pa, bx, pb, pc, pd, pe, al, pf int32
	var by, hk, hl, pg, ph, pi, hm, hn, L, cU, ho, hp, pj, pk, pl, bz int32
	var pm, pn, po, pp, N, pq, pr, cV, hq, bA, hr, hs, ps, pt, pu, ht int32
	var hu, z, hv, cW, hw, pv, pw, px, cX, py, pz, pA, pB, bB, pC, pD int32
	var pE, pF, am, pG, bC, hx, hy, pH, pI, pJ, hz, hA, cY, pK, pL, pM int32
	var pN, pO, pP, aS, pQ, pR, aT, hB, hC, pS, pT, aU, hD, hE, hF, hG int32
	var pU, pV, pW, hH, hI, hJ, hK, bD, pX, pY, pZ, p0, aA, p1, hL, hM int32
	var p2, p3, p4, hN, hO, bE, p5, p6, p7, p8, aB, p9, hP, hQ, qa, qb int32
	var qc, hR, hS, bF, qd, qe, qf, qg, aC, qh, hT, hU, qi, qj, qk, hV int32
	var hW, bG, ql, qm, qn, qo, aD, qp, hX, hY, qq, qr, qs, hZ, h0, bH int32
	var qt, qu, qv, qw, aE, qx, h1, h2, qy, qz, qA, h3, h4, bI, qB, qC int32
	var qD, qE, aF, qF, h5, h6, qG, qH, qI, h7, h8, qJ, qK, aV, h9, qL int32
	var qM, ia, ib, ic, id, qN, qO, bJ, bY, ie, ig, ih, ii, aW, ij, ik int32
	var qP, qQ, qR, il, im, f, e, g, h, in, io, cZ, bZ, b0, ip, iq int32
	var bK, bL, ir, j, k, l, n, is, it, aG, aH, aI, O, P, Q, iu int32
	var iv, aX, aY, aJ, aK, iw, ix, b1, iy, qS, qT, qU, c0, c1, iz, iA int32
	var iB, iC, b, c, qV, iD, qW, qX, c2, iE, b2, qY, iF, iG, qZ, q0 int32
	var q1, q2, q3, q4, iH, c3 int32
	var q5, aZ, q6, q7, q8, q9, ra, rb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iR, j6, kl, ku, kL, kT, lh, lt, lU, mr, mW, ns, nS, n3, or, oO
	_, _, _, _, _, _, _, _, _, _ = oZ, pf, pq, pG, p1, p9, qh, qp, qx, qF
	iI = m.G0
	d = iI - 256
	m.G0 = d
	iJ = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[263])))
	if c4 == 0 {
		goto aP
	}
	if c4 != l0 {
		goto aQ
	}
	c3 = 0
B:
	m.G0 = d + 256
	return c3
aP:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c5 + 1
aR:
	c6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[263]))) = l0
	bM = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[264]))) = bM
	b3 = 0
	if bM != 0 {
		goto aS
	}
	b = b3
	c = 1
a:
	qV = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[263])))
	if iD == 0 {
		goto aT
	}
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[264])))
	if b^1|base.B2i32(qX == 0) != 0 {
		b2 = iD
		goto aU
	}
	c2 = m.G1
	Fn12972(m, c2+115974, c, c2+3058)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[263])))
	if iE == 0 {
		goto e
	}
	b2 = iE
aU:
	qY = m.G1
	*(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[263]))) = 0
	iF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iF {
		goto e
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iG
	if iG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
e:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[263])))
	if q4 != 0 {
		goto aV
	}
	iH = -1
aW:
	c3 = iH
	goto B
aQ:
	iK = m.G1
	iL = m.G6
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	m.Env.PyErr_SetString(m, iM, iK+124699)
	a = m.M
	c3 = -1
	goto B
aS:
	c7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = c7 + 1
aX:
	c8 = m.G1
	c9 = m.Env.PyImport_AddModuleRef(m, c8+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[265]))) = c9
	if c9 == 0 {
		b = b3
		c = 1
		goto a
	}
	da = m.G1
	db = m.Env.PyImport_AddModuleRef(m, da+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[266]))) = db
	if db == 0 {
		b = b3
		c = 1
		goto a
	}
	dc = 0
	b4 = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[263])))
	iO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[265])))
	iP = m.Env.PyObject_SetAttrString(m, iN, b4+106005, iO)
	a = m.M
	if !(dc <= iP) {
		b = dc
		c = 1
		goto a
	}
	iQ = m.G7
	b5 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if b5&-65536 == 51314688 {
		goto aY
	}
	dd = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(b5) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(b5)>>(uint(dd)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	b6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b6 + 115979
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b6 + 61814
	de = d + 48
	iR = m.Env.PyOS_snprintf(m, de, int32(200), b6+92658, d+dd)
	a = m.M
	df = 1
	b7 = 0
	iS = m.Env.PyErr_WarnEx(m, b7, de, df)
	a = m.M
	if iS < b7 {
		b = b7
		c = df
		goto a
	}
aY:
	dg = 0
	iT = m.G1
	dh = m.Env.PyTuple_New(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[267]))) = dh
	if dh == 0 {
		b = dg
		c = 1
		goto a
	}
	di = 0
	dj = m.G1
	dk = m.Env.PyBytes_FromStringAndSize(m, dj+125401, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[268]))) = dk
	if dk == 0 {
		b = di
		c = 1
		goto a
	}
	dl = 0
	dm = m.G1
	dn = m.Env.PyUnicode_FromStringAndSize(m, dm+125401, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[269]))) = dn
	if dn == 0 {
		b = dl
		c = 1
		goto a
	}
	b8 = 0
	s = m.Env.PyBytes_FromStringAndSize(m, b8, int32(5058))
	a = m.M
	if s == b8 {
		b = b8
		c = 1
		goto a
	}
	a0 = s + 16
	do = 0
	dp = do
	b9 = do
aZ:
	iU = m.G1
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(iU+590448+b9))))
	aL = dp
	bN = iV | 65280
	an = b9 + 1
a0:
	if bN&1 == 0 {
		goto a1
	}
	iW = m.G1
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW+590448+an))))
	*(*uint8)(unsafe.Add(a, uint32(a0+aL))) = uint8(iX)
	dq = 1
	bP = aL + dq
	bQ = an + dq
a2:
	if 5058 <= uint32(bP) {
		goto a3
	}
	if bN&512 == 0 {
		dp = bP
		b9 = bQ
		goto aZ
	}
	aL = bP
	bN = int32(uint32(bN) >> 1)
	an = bQ
	goto a0
a3:
	if bQ != 3535 {
		goto a4
	}
	ce = 0
	cf = ce
	bR = ce
	cg = ce
a5:
	i1 = m.G1
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(i1+589600+bR))))
	du = i2 & 1023
	dv = 0
	bS = m.Env.PyUnicode_DecodeUTF8(m, a0+cf, du, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bS
	if bS == dv {
		bT = bS
		goto C
	}
	if uint32(cg) < 33 {
		bT = bS
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bT = i3
C:
	if bT != 0 {
		goto a6
	}
	dw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dw {
		goto D
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dx
	if dx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	b = 0
	c = 1
	goto a
a1:
	dr = an + 2
	iY = m.G1
	ds = iY + 590448 + an
	dt = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	ca = dt & 255
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ds+1))))
	if dt <= -1 {
		goto a7
	}
	cb = dr
	bO = a1
	cc = ca
E:
	cd = bO + 3
	if cd == 0 {
		goto a8
	}
	base.MemoryCopy(m, a0+aL, a0+(aL-(cc+bO))+-3, cd)
a8:
	bP = cd + aL
	bQ = cb
	goto a2
a7:
	if !(base.I32_extend8_s(a1) < 0) {
		cb = dr
		bO = a1 & 31
		cc = a1<<2&384 + ca
		goto E
	}
	iZ = m.G1
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ+590448+an+2))))
	cb = an + 3
	bO = i0
	cc = a1<<7&16256 + ca
	goto E
F:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = iB
	c = iC
	goto a
a4:
	qS = m.G1
	qT = m.G6
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	m.Env.PyErr_SetString(m, qU, qS+90949)
	a = m.M
	c0 = 1
	c1 = 0
	iz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iz {
		b = c1
		c = c0
		goto a
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iA
	if iA != 0 {
		b = c1
		c = c0
		goto a
	}
	iB = c1
	iC = c0
	goto F
a9:
	ch = dy
	bU = -132
ba:
	dA = m.G1
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(dA+590304+bU+132))))
	dB = i5 & 511
	dC = m.Env.PyBytes_FromStringAndSize(m, a0+ch, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA+1011732+bU+1144))) = dC
	if dC != 0 {
		goto bb
	}
	ci = 1
	cj = 0
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		b = cj
		c = ci
		goto a
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dE
	if dE == 0 {
		iB = cj
		iC = ci
		goto F
	}
	b = cj
	c = ci
	goto a
a6:
	i4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i4+1011732+bR+312))) = bT
	dy = cf + du
	dz = cg + 1
	if dz != 175 {
		cf = dy
		bR = bR + 4
		cg = dz
		goto a5
	}
	goto a9
bc:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto G
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	ck = 312
bd:
	dI = 1
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+1011732+ck)))
	i8 = m.Env.PyObject_Hash(m, i7)
	a = m.M
	if i8 == -1 {
		goto be
	}
	dJ = ck + 4
	if dJ != 1144 {
		ck = dJ
		goto bd
	}
	A = 0
	i9 = m.G1
	dK = m.Env.PyLong_FromLong(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[270]))) = dK
	if dK == A {
		b = A
		c = dI
		goto a
	}
	ao = 1
	ja = m.G1
	dL = m.Env.PyLong_FromLong(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[271]))) = dL
	if dL == 0 {
		b = A
		c = ao
		goto a
	}
	jb = m.G1
	dM = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[272]))) = dM
	if dM == 0 {
		b = A
		c = ao
		goto a
	}
	jc = m.G1
	dN = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[273]))) = dN
	if dN == 0 {
		b = A
		c = ao
		goto a
	}
	jd = m.G1
	dO = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[274]))) = dO
	if dO == 0 {
		b = A
		c = ao
		goto a
	}
	je = m.G1
	dP = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[275]))) = dP
	if dP == 0 {
		b = A
		c = ao
		goto a
	}
	jf = m.G1
	dQ = m.Env.PyLong_FromLong(m, int32(76))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[276]))) = dQ
	if dQ == 0 {
		b = A
		c = ao
		goto a
	}
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg != 0 {
		goto d
	}
	jh = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = jh
	dR = 1
	a2 = m.Env.PyTuple_Pack(m, dR, d)
	a = m.M
	if a2 == 0 {
		goto bf
	}
	dS = m.G1
	dT = Fn12956(m, 0, dS+886120, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[277]))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dU {
		dW = dT
		goto bg
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dV
	if dV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bh:
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[277])))
	dW = jj
bg:
	if dW != 0 {
		goto H
	}
bf:
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk == 0 {
		goto H
	}
	b = dR
	c = 1
	goto a
bb:
	dF = bU + 4
	if dF != 0 {
		ch = ch + dB
		bU = dF
		goto ba
	}
	goto bc
d:
	iy = 1
	b = iy
	c = iy
	goto a
k:
	b = 1
	c = b1
	goto a
h:
	iw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iw {
		b1 = aJ
		goto k
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ix
	if ix != 0 {
		b1 = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	b1 = aJ
	goto k
i:
	if aY == 0 {
		b1 = aX
		goto k
	}
	aJ = aX
	aK = aY
	goto h
f:
	iu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iu {
		aX = O
		aY = Q
		goto i
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iv
	if iv != 0 {
		aX = O
		aY = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aX = O
	aY = Q
	goto i
g:
	if aH == 0 {
		aX = aG
		aY = aI
		goto i
	}
	O = aG
	P = aH
	Q = aI
	goto f
c:
	is = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < is {
		aG = j
		aH = k
		aI = n
		goto g
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = it
	if it != 0 {
		aG = j
		aH = k
		aI = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aG = j
	aH = k
	aI = n
	goto g
j:
	ir = 0
	j = bK
	k = ir
	l = bL
	n = ir
	goto c
I:
	ip = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ip {
		b = i
		c = bZ
		goto a
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iq
	if iq != 0 {
		b = i
		c = bZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	b = i
	c = bZ
	goto a
b:
	in = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < in {
		goto J
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = io
	if io != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	cZ = 0
	if h == cZ {
		aG = f
		aH = g
		aI = cZ
		goto g
	}
	j = f
	k = g
	l = h
	n = cZ
	goto c
be:
	b = 0
	c = dI
	goto a
H:
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl != 0 {
		goto d
	}
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[278])))
	if jn == 0 {
		goto bi
	}
	cl = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[263])))
	jp = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[279])))
	jq = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[280])))
	jr = m.Env.PyObject_SetAttr(m, jo, jp, jq)
	a = m.M
	if jr < 0 {
		goto d
	}
bi:
	cm = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cm == 0 {
		goto d
	}
	js = m.G1
	jt = m.Env.PyDict_GetItemString(m, cm, js+115979)
	a = m.M
	if jt != 0 {
		goto bj
	}
	dX = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[263])))
	jv = m.Env.PyDict_SetItemString(m, cm, dX+115979, ju)
	a = m.M
	if jv < 0 {
		goto d
	}
bj:
	jw = Fn12957(m)
	a = m.M
	if jw < 0 {
		goto d
	}
	jx = Fn12958(m)
	a = m.M
	if jx < 0 {
		goto d
	}
	jy = Fn12959(m)
	a = m.M
	if jy < 0 {
		goto d
	}
	jz = Fn12960(m)
	a = m.M
	if jz < 0 {
		goto d
	}
	jA = Fn12961(m)
	a = m.M
	if jA < 0 {
		goto d
	}
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[281])))
	aM = Fn12962(m, jC)
	a = m.M
	if aM == 0 {
		b = 1
		c = 7
		goto a
	}
	dY = 0
	dZ = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[264])))
	jE = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[281])))
	jF = m.Env.PyDict_SetItem(m, jD, jE, aM)
	a = m.M
	if !(dY <= jF) {
		f = 7
		e = aM
		g = dY
		h = 0
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d0 {
		goto K
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d1
	if d1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	o = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = jP
	q5 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[292])))
	aZ = 32
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = base.I64_rotl(q5, aZ)
	q6 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = base.I64_rotl(q6, aZ)
	q7 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = base.I64_rotl(q7, aZ)
	q8 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = base.I64_rotl(q8, aZ)
	q9 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = base.I64_rotl(q9, aZ)
	ra = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = base.I64_rotl(ra, aZ)
	aN = Fn12963(m, d+48, 22)
	a = m.M
	if aN == 0 {
		b = 1
		c = 10
		goto a
	}
	d2 = 0
	d3 = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[264])))
	jR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[298])))
	jS = m.Env.PyDict_SetItem(m, jQ, jR, aN)
	a = m.M
	if !(d2 <= jS) {
		f = 10
		e = aN
		g = d2
		h = 0
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d4 {
		goto L
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d5
	if d5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
L:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jU
	i = 1
	aO = Fn12963(m, d+48, i)
	a = m.M
	if aO == 0 {
		b = i
		c = 28
		goto a
	}
	d6 = 0
	d7 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[264])))
	jW = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[300])))
	jX = m.Env.PyDict_SetItem(m, jV, jW, aO)
	a = m.M
	if !(d6 <= jX) {
		f = 28
		e = aO
		g = d6
		h = 0
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d8 {
		goto M
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d9
	if d9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
M:
	jY = m.G1
	rb = *(*int64)(unsafe.Add(a, uint32(jY)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = rb
	aP = m.Env.PyTuple_FromArray(m, d+48, int32(2))
	a = m.M
	if aP == 0 {
		b = i
		c = 30
		goto a
	}
	ea = 0
	eb = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[264])))
	j0 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[302])))
	j1 = m.Env.PyDict_SetItem(m, jZ, j0, aP)
	a = m.M
	if !(ea <= j1) {
		f = 30
		e = aP
		g = ea
		h = 0
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		goto N
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ed
	if ed != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
N:
	a3 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[303])))
	j3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[304])))
	j4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[264])))
	j5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[305])))
	ap = Fn12964(m, a3+885720, j2, j3, j4, j5)
	a = m.M
	if ap == 0 {
		b = i
		c = 32
		goto a
	}
	j6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	ee = 0
	ef = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[264])))
	j8 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[303])))
	j9 = m.Env.PyDict_SetItem(m, j7, j8, ap)
	a = m.M
	if !(ee <= j9) {
		f = 32
		e = ap
		g = ee
		h = 0
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eg {
		goto O
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eh
	if eh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		b = i
		c = 49
		goto a
	}
	ei = 0
	cn = 49
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[306])))
	kc = m.G31
	kd = m.Env.PyDict_SetItem(m, v, kb, kc)
	a = m.M
	if !(ei <= kd) {
		f = cn
		e = v
		g = ei
		h = 0
		goto b
	}
	co = 0
	ej = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[307])))
	kf = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[270])))
	kg = m.Env.PyDict_SetItem(m, v, ke, kf)
	a = m.M
	if !(co <= kg) {
		f = cn
		e = v
		g = co
		h = 0
		goto b
	}
	a4 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[286])))
	ki = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[304])))
	kj = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[264])))
	kk = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[308])))
	B = Fn12964(m, a4+885736, kh, ki, kj, kk)
	a = m.M
	if B == 0 {
		f = cn
		e = v
		g = co
		h = 0
		goto b
	}
	kl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	km = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = cp
	ek = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ek {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ek + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = v
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a5 + 1
	if a5 == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	el = 0
	em = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[264])))
	ko = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[286])))
	kp = m.Env.PyDict_SetItem(m, kn, ko, B)
	a = m.M
	if !(el <= kp) {
		j = 49
		k = el
		l = B
		n = 0
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < en {
		goto P
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eo
	if eo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	a6 = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[287])))
	kr = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[304])))
	ks = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[264])))
	kt = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[310])))
	r = Fn12964(m, a6+885752, kq, kr, ks, kt)
	a = m.M
	if r == 0 {
		b = i
		c = 70
		goto a
	}
	ku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	bV = 0
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[311])))
	ep = m.Env.PyObject_CallObject(m, kw, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = ep
	cq = 70
	if ep == 0 {
		j = cq
		k = bV
		l = r
		n = 0
		goto c
	}
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[300])))
	eq = Fn12965(m, ky)
	a = m.M
	if eq == 0 {
		j = cq
		k = bV
		l = r
		n = 0
		goto c
	}
	kz = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(kz)+8)) = eq
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[300])))
	er = Fn12965(m, kB)
	a = m.M
	if er == 0 {
		j = 71
		k = bV
		l = r
		n = 0
		goto c
	}
	kC = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(kC)+12)) = er
	kD = m.G2
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = kD + 8004
	es = 0
	et = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[264])))
	kF = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[287])))
	kG = m.Env.PyDict_SetItem(m, kE, kF, r)
	a = m.M
	if !(es <= kG) {
		j = cq
		k = es
		l = r
		n = 0
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eu {
		goto Q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ev
	if ev != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	a7 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[312])))
	kI = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[304])))
	kJ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[264])))
	kK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[313])))
	aq = Fn12964(m, a7+885768, kH, kI, kJ, kK)
	a = m.M
	if aq == 0 {
		b = i
		c = 135
		goto a
	}
	kL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	ew = 0
	ex = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[264])))
	kN = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[312])))
	kO = m.Env.PyDict_SetItem(m, kM, kN, aq)
	a = m.M
	if !(ew <= kO) {
		j = 135
		k = ew
		l = aq
		n = 0
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ey {
		goto R
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ez
	if ez != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	a8 = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[296])))
	kQ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[304])))
	kR = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[264])))
	kS = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[314])))
	ar = Fn12964(m, a8+885784, kP, kQ, kR, kS)
	a = m.M
	if ar == 0 {
		b = i
		c = 142
		goto a
	}
	kT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	cr = 0
	eA = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[264])))
	kV = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[296])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, ar)
	a = m.M
	if !(cr <= kW) {
		j = 142
		k = cr
		l = ar
		n = 0
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	kX = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[315])))
	kY = m.G37
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if eE == 0 {
		goto bl
	}
	k0 = m.G37
	k1 = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, k0, eD)
	a = m.M
	as = k1
bm:
	if as != 0 {
		goto bn
	}
	b = i
	c = 153
	goto a
bl:
	k2 = m.G37
	k3 = m.Env.PyObject_GetAttr(m, k2, eD)
	a = m.M
	as = k3
	goto bm
bn:
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[316])))
	aQ = Fn12967(m, as, k5)
	a = m.M
	if aQ == 0 {
		j = 153
		k = cr
		l = as
		n = 0
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eF {
		goto T
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eG
	if eG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
T:
	eH = 0
	eI = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[264])))
	k7 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[317])))
	k8 = m.Env.PyDict_SetItem(m, k6, k7, aQ)
	a = m.M
	if !(eH <= k8) {
		f = 153
		e = aQ
		g = eH
		h = 0
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		goto U
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
U:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		b = i
		c = 155
		goto a
	}
	cs = 0
	eL = 155
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[306])))
	lb = m.G31
	lc = m.Env.PyDict_SetItem(m, C, la, lb)
	a = m.M
	if !(cs <= lc) {
		f = eL
		e = C
		g = cs
		h = 0
		goto b
	}
	a9 = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[318])))
	le = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[304])))
	lf = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[264])))
	lg = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[319])))
	R = Fn12964(m, a9+885800, ld, le, lf, lg)
	a = m.M
	if R == 0 {
		f = eL
		e = C
		g = cs
		h = 0
		goto b
	}
	lh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = C
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ba + 1
	if ba == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	eM = 0
	eN = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[264])))
	lj = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[318])))
	lk = m.Env.PyDict_SetItem(m, li, lj, R)
	a = m.M
	if !(eM <= lk) {
		j = 155
		k = eM
		l = R
		n = 0
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eO {
		goto V
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eP
	if eP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
V:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		b = i
		c = 167
		goto a
	}
	ct = 0
	eQ = 167
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[306])))
	ln = m.G30
	lo = m.Env.PyDict_SetItem(m, D, lm, ln)
	a = m.M
	if !(ct <= lo) {
		j = eQ
		k = ct
		l = D
		n = 0
		goto c
	}
	bb = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[297])))
	lq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[304])))
	lr = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[264])))
	ls = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[320])))
	S = Fn12964(m, bb+885816, lp, lq, lr, ls)
	a = m.M
	if S == 0 {
		j = eQ
		k = ct
		l = D
		n = 0
		goto c
	}
	lt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = D
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bc + 1
	if bc == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	eR = 0
	eS = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[264])))
	lv = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[297])))
	lw = m.Env.PyDict_SetItem(m, lu, lv, S)
	a = m.M
	if !(eR <= lw) {
		f = 167
		e = S
		g = eR
		h = 0
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eT {
		goto W
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eU
	if eU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	cu = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[264])))
	ly = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[321])))
	lz = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[322])))
	lA = m.Env.PyDict_SetItem(m, lx, ly, lz)
	a = m.M
	if !(0 <= lA) {
		b = i
		c = 198
		goto a
	}
	cv = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[264])))
	lC = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[323])))
	lD = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[324])))
	lE = m.Env.PyDict_SetItem(m, lB, lC, lD)
	a = m.M
	if !(0 <= lE) {
		b = i
		c = 206
		goto a
	}
	cw = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[264])))
	lG = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[325])))
	lH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[326])))
	lI = m.Env.PyDict_SetItem(m, lF, lG, lH)
	a = m.M
	if !(0 <= lI) {
		b = i
		c = 221
		goto a
	}
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = i
		c = 231
		goto a
	}
	eV = 0
	cx = 231
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[306])))
	lL = m.G31
	lM = m.Env.PyDict_SetItem(m, w, lK, lL)
	a = m.M
	if !(eV <= lM) {
		f = cx
		e = w
		g = eV
		h = 0
		goto b
	}
	cy = 0
	eW = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[307])))
	lO = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[270])))
	lP = m.Env.PyDict_SetItem(m, w, lN, lO)
	a = m.M
	if !(cy <= lP) {
		f = cx
		e = w
		g = cy
		h = 0
		goto b
	}
	bd = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[288])))
	lR = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[304])))
	lS = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[264])))
	lT = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[327])))
	T = Fn12964(m, bd+885832, lQ, lR, lS, lT)
	a = m.M
	if T == 0 {
		f = cx
		e = w
		g = cy
		h = 0
		goto b
	}
	lU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = w
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = be + 1
	if be == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	eX = 0
	eY = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[264])))
	lW = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[288])))
	lX = m.Env.PyDict_SetItem(m, lV, lW, T)
	a = m.M
	if !(eX <= lX) {
		j = 231
		k = eX
		l = T
		n = 0
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eZ {
		goto X
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e0
	if e0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[321])))
	U = Fn12965(m, lZ)
	a = m.M
	if U == 0 {
		b = i
		c = 233
		goto a
	}
	l1 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[328])))
	l2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if e2 == 0 {
		goto bo
	}
	l3 = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, U, e1)
	a = m.M
	at = l3
bp:
	if at != 0 {
		goto bq
	}
	O = 233
	P = U
	Q = 0
	goto f
bo:
	l4 = m.Env.PyObject_GetAttr(m, U, e1)
	a = m.M
	at = l4
	goto bp
bq:
	e3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e3 {
		goto Y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e4
	if e4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Y:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e5
	e6 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l5
	au = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[330])))
	if au == e5 {
		fc = at
		goto br
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e7 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = e7 + 1
bs:
	V = m.Env.PyObject_Vectorcall(m, at, d+52, int32(-2147483648), au)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e8 {
		goto Z
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e9
	if e9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Z:
	fa = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fa {
		goto aa
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fb
	if fb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aa:
	if V != 0 {
		goto bt
	}
	fc = 0
br:
	aX = 233
	aY = fc
	goto i
bt:
	fd = 233
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[288])))
	W = Fn12965(m, l7)
	a = m.M
	if W == 0 {
		bK = fd
		bL = V
		goto j
	}
	l8 = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[331])))
	l9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(l9)+76))
	if ff == 0 {
		goto bu
	}
	ma = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, W, fe, V)
	a = m.M
	fg = ma
bv:
	fh = 0
	if fg < fh {
		j = fd
		k = fh
		l = V
		n = W
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fi {
		goto ab
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fj
	if fj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	fk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fk {
		goto ac
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fl
	if fl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto bw
	}
	b = i
	c = 235
	goto a
bu:
	mb = m.Env.PyObject_SetAttr(m, W, fe, V)
	a = m.M
	fg = mb
	goto bv
bw:
	bW = 235
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[306])))
	me = m.G31
	mf = m.Env.PyDict_SetItem(m, t, md, me)
	a = m.M
	if mf < 0 {
		aJ = bW
		aK = t
		goto h
	}
	fm = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[332])))
	mh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[333])))
	mi = m.Env.PyDict_SetItem(m, t, mg, mh)
	a = m.M
	if mi < 0 {
		aJ = bW
		aK = t
		goto h
	}
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[334])))
	ml = m.G30
	mm = m.Env.PyDict_SetItem(m, t, mk, ml)
	a = m.M
	if mm < 0 {
		aJ = bW
		aK = t
		goto h
	}
	bf = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[289])))
	mo = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[304])))
	mp = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[264])))
	mq = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[335])))
	E = Fn12964(m, bf+885848, mn, mo, mp, mq)
	a = m.M
	if E == 0 {
		aJ = bW
		aK = t
		goto h
	}
	mr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	ms = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = cz
	fn = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fn {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fn + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(E)+68)) = t
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bg + 1
	if bg == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	fo = 0
	fp = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[264])))
	mu = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[289])))
	mv = m.Env.PyDict_SetItem(m, mt, mu, E)
	a = m.M
	if !(fo <= mv) {
		j = 235
		k = fo
		l = E
		n = 0
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fq {
		goto ad
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fr
	if fr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ad:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[323])))
	X = Fn12965(m, mx)
	a = m.M
	if X == 0 {
		b = i
		c = 248
		goto a
	}
	my = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[328])))
	mz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if ft == 0 {
		goto by
	}
	mA = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, X, fs)
	a = m.M
	Y = mA
bz:
	if Y != 0 {
		goto bA
	}
	O = 248
	P = X
	Q = 0
	goto f
by:
	mB = m.Env.PyObject_GetAttr(m, X, fs)
	a = m.M
	Y = mB
	goto bz
bA:
	fu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fu {
		goto ae
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fv
	if fv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[325])))
	aR = Fn12965(m, mD)
	a = m.M
	if aR == 0 {
		fw = 0
		f = 249
		e = Y
		g = fw
		h = fw
		goto b
	}
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fx
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aR
	fy = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = mE
	av = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[337])))
	if av == fx {
		fH = Y
		fI = aR
		goto bB
	}
	fz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fz {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fz + 1
bC:
	Z = m.Env.PyObject_Vectorcall(m, Y, d+52, int32(-2147483648), av)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fA {
		goto af
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fB
	if fB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
af:
	fC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fC {
		goto ag
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fD
	if fD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ag:
	fE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fE {
		goto ah
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fF
	if fF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ah:
	if Z != 0 {
		goto bD
	}
	fG = 0
	fH = fG
	fI = fG
bB:
	cH = 248
	cI = fH
	cJ = fI
bE:
	cK = 0
	if cI == cK {
		aG = cH
		aH = cJ
		aI = cK
		goto g
	}
	f = cH
	e = cI
	g = cJ
	h = cK
	goto b
bF:
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[291])))
	ah = Fn12965(m, nG)
	a = m.M
	if ah != 0 {
		goto bG
	}
	bK = 265
	bL = ag
	goto j
bD:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[289])))
	aa = Fn12965(m, mG)
	a = m.M
	if aa == 0 {
		bK = 248
		bL = Z
		goto j
	}
	mH = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[331])))
	mI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(mI)+76))
	if fK == 0 {
		goto bH
	}
	mJ = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, aa, fJ, Z)
	a = m.M
	fL = mJ
bI:
	fM = 0
	if fM <= fL {
		goto bJ
	}
	f = 248
	e = aa
	g = fM
	h = Z
	goto b
bH:
	mK = m.Env.PyObject_SetAttr(m, aa, fJ, Z)
	a = m.M
	fL = mK
	goto bI
bJ:
	fN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fN {
		goto ai
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fO
	if fO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		goto aj
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		b = i
		c = 251
		goto a
	}
	fR = 0
	cA = 251
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[306])))
	mN = m.G31
	mO = m.Env.PyDict_SetItem(m, x, mM, mN)
	a = m.M
	if !(fR <= mO) {
		f = cA
		e = x
		g = fR
		h = 0
		goto b
	}
	cB = 0
	fS = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[307])))
	mQ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[270])))
	mR = m.Env.PyDict_SetItem(m, x, mP, mQ)
	a = m.M
	if !(cB <= mR) {
		f = cA
		e = x
		g = cB
		h = 0
		goto b
	}
	bh = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[290])))
	mT = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[304])))
	mU = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[264])))
	mV = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[338])))
	ab = Fn12964(m, bh+885864, mS, mT, mU, mV)
	a = m.M
	if ab == 0 {
		f = cA
		e = x
		g = cB
		h = 0
		goto b
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = x
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bi + 1
	if bi == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	fT = 0
	fU = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[264])))
	mY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[290])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, ab)
	a = m.M
	if !(fT <= mZ) {
		j = 251
		k = fT
		l = ab
		n = 0
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fV {
		goto ak
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[321])))
	ac = Fn12965(m, m1)
	a = m.M
	if ac == 0 {
		b = i
		c = 254
		goto a
	}
	m2 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[328])))
	m3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if fY == 0 {
		goto bK
	}
	m4 = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, ac, fX)
	a = m.M
	aw = m4
bL:
	if aw != 0 {
		goto bM
	}
	bZ = 254
	b0 = ac
	goto I
bK:
	m5 = m.Env.PyObject_GetAttr(m, ac, fX)
	a = m.M
	aw = m5
	goto bL
bM:
	fZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fZ {
		goto al
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f0
	if f0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cC
	f1 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = m6
	ax = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[330])))
	if ax == cC {
		f7 = aw
		goto bN
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f2 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = f2 + 1
bO:
	ad = m.Env.PyObject_Vectorcall(m, aw, d+52, int32(-2147483648), ax)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f3 {
		goto am
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = f4
	if f4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	f5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f5 {
		goto an
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f6
	if f6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
an:
	if ad != 0 {
		goto bP
	}
	f7 = 0
bN:
	aG = 254
	aH = f7
	aI = cC
	goto g
bP:
	f8 = 254
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[290])))
	ae = Fn12965(m, m8)
	a = m.M
	if ae == 0 {
		bK = f8
		bL = ad
		goto j
	}
	m9 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[331])))
	na = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(na)+76))
	if ga == 0 {
		goto bQ
	}
	nb = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, ae, f9, ad)
	a = m.M
	gb = nb
bR:
	gc = 0
	if gb < gc {
		j = f8
		k = ae
		l = ad
		n = gc
		goto c
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gd {
		goto ao
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ge
	if ge != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ao:
	gf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gf {
		goto ap
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gg
	if gg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ap:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto bS
	}
	b = i
	c = 256
	goto a
bQ:
	nc = m.Env.PyObject_SetAttr(m, ae, f9, ad)
	a = m.M
	gb = nc
	goto bR
bS:
	gh = 0
	bX = 256
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[306])))
	nf = m.G31
	ng = m.Env.PyDict_SetItem(m, u, ne, nf)
	a = m.M
	if ng < gh {
		O = bX
		P = u
		Q = gh
		goto f
	}
	gi = 0
	gj = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[332])))
	ni = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[333])))
	nj = m.Env.PyDict_SetItem(m, u, nh, ni)
	a = m.M
	if nj < gi {
		O = bX
		P = u
		Q = gi
		goto f
	}
	cD = 0
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[334])))
	nm = m.G30
	nn = m.Env.PyDict_SetItem(m, u, nl, nm)
	a = m.M
	if nn < cD {
		O = bX
		P = u
		Q = cD
		goto f
	}
	bj = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[291])))
	np = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[304])))
	nq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[264])))
	nr = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[340])))
	F = Fn12964(m, bj+885880, no, np, nq, nr)
	a = m.M
	if F == 0 {
		O = bX
		P = u
		Q = cD
		goto f
	}
	ns = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	nt = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = cE
	gk = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gk {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gk + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = u
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bk + 1
	if bk == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	gl = 0
	gm = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[264])))
	nv = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[291])))
	nw = m.Env.PyDict_SetItem(m, nu, nv, F)
	a = m.M
	if !(gl <= nw) {
		j = 256
		k = gl
		l = F
		n = 0
		goto c
	}
	gn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gn {
		goto aq
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gp
	if gp != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[323])))
	af = Fn12965(m, ny)
	a = m.M
	if af == 0 {
		b = i
		c = 265
		goto a
	}
	nz = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[328])))
	nA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if gr == 0 {
		goto bU
	}
	nB = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, af, gq)
	a = m.M
	ay = nB
bV:
	if ay != 0 {
		goto bW
	}
	bZ = 265
	b0 = af
	goto I
bU:
	nC = m.Env.PyObject_GetAttr(m, af, gq)
	a = m.M
	ay = nC
	goto bV
bW:
	gs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gs {
		goto ar
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gt
	if gt != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ar:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cF
	cG = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = nE
	az = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[337])))
	if az == cF {
		gz = ay
		goto bX
	}
	gu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gu {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gu + 1
bY:
	ag = m.Env.PyObject_Vectorcall(m, ay, d+52, int32(-2147483648), az)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gv {
		goto as
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gw
	if gw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
as:
	gx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gx {
		goto at
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gy
	if gy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	if ag != 0 {
		goto bF
	}
	gz = 0
bX:
	cH = 265
	cI = gz
	cJ = cF
	goto bE
bG:
	nH = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[331])))
	nI = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(nI)+76))
	if gB == 0 {
		goto bZ
	}
	nJ = m.T0[gB].(func(*base.Module, int32, int32, int32) int32)(m, ah, gA, ag)
	a = m.M
	gC = nJ
b0:
	gD = 0
	if gD <= gC {
		goto b1
	}
	f = 265
	e = ah
	g = gD
	h = ag
	goto b
bZ:
	nK = m.Env.PyObject_SetAttr(m, ah, gA, ag)
	a = m.M
	gC = nK
	goto b0
b1:
	gE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gE {
		goto au
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gF
	if gF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
au:
	gG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gG {
		goto av
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gH
	if gH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
av:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		b = i
		c = 272
		goto a
	}
	cL = 0
	gI = 272
	gJ = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[307])))
	nM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[270])))
	nN = m.Env.PyDict_SetItem(m, G, nL, nM)
	a = m.M
	if !(cL <= nN) {
		f = gI
		e = G
		g = cL
		h = 0
		goto b
	}
	bl = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[343])))
	nP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[304])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[264])))
	nR = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[344])))
	ai = Fn12964(m, bl+885896, nO, nP, nQ, nR)
	a = m.M
	if ai == 0 {
		f = gI
		e = G
		g = cL
		h = 0
		goto b
	}
	nS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+68)) = G
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bm + 1
	if bm == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	gK = 0
	gL = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[264])))
	nU = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[343])))
	nV = m.Env.PyDict_SetItem(m, nT, nU, ai)
	a = m.M
	if !(gK <= nV) {
		j = 272
		k = gK
		l = ai
		n = 0
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gM {
		goto aw
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gN
	if gN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		b = i
		c = 287
		goto a
	}
	cM = 0
	gO = 287
	gP = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[332])))
	nX = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[333])))
	nY = m.Env.PyDict_SetItem(m, H, nW, nX)
	a = m.M
	if !(cM <= nY) {
		j = gO
		k = cM
		l = H
		n = 0
		goto c
	}
	bn = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[292])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[304])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[264])))
	n2 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[345])))
	I = Fn12964(m, bn+885912, nZ, n0, n1, n2)
	a = m.M
	if I == 0 {
		j = gO
		k = cM
		l = H
		n = 0
		goto c
	}
	n3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	n4 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = cN
	gQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gQ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gQ + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = H
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bo + 1
	if bo == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	gR = 0
	gS = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[264])))
	n6 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[292])))
	n7 = m.Env.PyDict_SetItem(m, n5, n6, I)
	a = m.M
	if !(gR <= n7) {
		f = 287
		e = I
		g = gR
		h = 0
		goto b
	}
	gT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gT {
		goto ax
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gU
	if gU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = i
		c = 313
		goto a
	}
	gV = 0
	bp = 313
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[346])))
	oa = m.G30
	ob = m.Env.PyDict_SetItem(m, p, n9, oa)
	a = m.M
	if !(gV <= ob) {
		f = bp
		e = p
		g = gV
		h = 0
		goto b
	}
	gW = 0
	gX = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[307])))
	od = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[270])))
	oe = m.Env.PyDict_SetItem(m, p, oc, od)
	a = m.M
	if !(gW <= oe) {
		f = bp
		e = p
		g = gW
		h = 0
		goto b
	}
	gY = 0
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[347])))
	oh = m.G30
	oi = m.Env.PyDict_SetItem(m, p, og, oh)
	a = m.M
	if !(gY <= oi) {
		f = bp
		e = p
		g = gY
		h = 0
		goto b
	}
	cO = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[348])))
	ol = m.G30
	om = m.Env.PyDict_SetItem(m, p, ok, ol)
	a = m.M
	if !(cO <= om) {
		f = bp
		e = p
		g = cO
		h = 0
		goto b
	}
	bq = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[349])))
	oo = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[304])))
	op = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[264])))
	oq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[350])))
	aj = Fn12964(m, bq+885928, on, oo, op, oq)
	a = m.M
	if aj == 0 {
		f = bp
		e = p
		g = cO
		h = 0
		goto b
	}
	or = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+68)) = p
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = br + 1
	if br == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	gZ = 0
	g0 = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[264])))
	ot = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[349])))
	ou = m.Env.PyDict_SetItem(m, os, ot, aj)
	a = m.M
	if !(gZ <= ou) {
		j = 313
		k = gZ
		l = aj
		n = 0
		goto c
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g1 {
		goto ay
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g2
	if g2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ay:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		b = i
		c = 336
		goto a
	}
	g3 = 0
	bs = 336
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[346])))
	ox = m.G30
	oy = m.Env.PyDict_SetItem(m, q, ow, ox)
	a = m.M
	if !(g3 <= oy) {
		j = bs
		k = g3
		l = q
		n = 0
		goto c
	}
	g4 = 0
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[348])))
	oB = m.G30
	oC = m.Env.PyDict_SetItem(m, q, oA, oB)
	a = m.M
	if !(g4 <= oC) {
		j = bs
		k = g4
		l = q
		n = 0
		goto c
	}
	g5 = 0
	g6 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[332])))
	oE = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[351])))
	oF = m.Env.PyDict_SetItem(m, q, oD, oE)
	a = m.M
	if !(g5 <= oF) {
		j = bs
		k = g5
		l = q
		n = 0
		goto c
	}
	cP = 0
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[334])))
	oI = m.G30
	oJ = m.Env.PyDict_SetItem(m, q, oH, oI)
	a = m.M
	if !(cP <= oJ) {
		j = bs
		k = cP
		l = q
		n = 0
		goto c
	}
	bt = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[294])))
	oL = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[304])))
	oM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[264])))
	oN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[352])))
	ak = Fn12964(m, bt+885944, oK, oL, oM, oN)
	a = m.M
	if ak == 0 {
		j = bs
		k = cP
		l = q
		n = 0
		goto c
	}
	oO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = q
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bu + 1
	if bu == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	g7 = 0
	g8 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[264])))
	oQ = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[294])))
	oR = m.Env.PyDict_SetItem(m, oP, oQ, ak)
	a = m.M
	if !(g7 <= oR) {
		f = 336
		e = ak
		g = g7
		h = 0
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < g9 {
		goto az
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ha
	if ha != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		b = i
		c = 361
		goto a
	}
	cQ = 0
	hb = 361
	hc = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[307])))
	oT = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[270])))
	oU = m.Env.PyDict_SetItem(m, J, oS, oT)
	a = m.M
	if !(cQ <= oU) {
		f = hb
		e = J
		g = cQ
		h = 0
		goto b
	}
	bv = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[353])))
	oW = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[304])))
	oX = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[264])))
	oY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[354])))
	K = Fn12964(m, bv+885960, oV, oW, oX, oY)
	a = m.M
	if K == 0 {
		f = hb
		e = J
		g = cQ
		h = 0
		goto b
	}
	oZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	o0 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = cR
	hd = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hd {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hd + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(K)+68)) = J
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bw + 1
	if bw == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	he = 0
	hf = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[264])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[353])))
	o3 = m.Env.PyDict_SetItem(m, o1, o2, K)
	a = m.M
	if !(he <= o3) {
		j = 361
		k = he
		l = K
		n = 0
		goto c
	}
	hg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hg {
		goto aA
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hh
	if hh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aA:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		b = i
		c = 374
		goto a
	}
	hi = 0
	cS = 374
	hj = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[332])))
	o5 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[333])))
	o6 = m.Env.PyDict_SetItem(m, y, o4, o5)
	a = m.M
	if !(hi <= o6) {
		j = cS
		k = hi
		l = y
		n = 0
		goto c
	}
	cT = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[334])))
	o9 = m.G30
	pa = m.Env.PyDict_SetItem(m, y, o8, o9)
	a = m.M
	if !(cT <= pa) {
		j = cS
		k = cT
		l = y
		n = 0
		goto c
	}
	bx = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[293])))
	pc = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[304])))
	pd = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[264])))
	pe = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[355])))
	al = Fn12964(m, bx+885976, pb, pc, pd, pe)
	a = m.M
	if al == 0 {
		j = cS
		k = cT
		l = y
		n = 0
		goto c
	}
	pf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = y
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = by + 1
	if by == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	hk = 0
	hl = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[264])))
	ph = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[293])))
	pi = m.Env.PyDict_SetItem(m, pg, ph, al)
	a = m.M
	if !(hk <= pi) {
		f = 374
		e = al
		g = hk
		h = 0
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hm {
		goto aB
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hn
	if hn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aB:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		b = i
		c = 384
		goto a
	}
	cU = 0
	ho = 384
	hp = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[307])))
	pk = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[270])))
	pl = m.Env.PyDict_SetItem(m, L, pj, pk)
	a = m.M
	if !(cU <= pl) {
		f = ho
		e = L
		g = cU
		h = 0
		goto b
	}
	bz = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[356])))
	pn = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[304])))
	po = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[264])))
	pp = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[357])))
	N = Fn12964(m, bz+885992, pm, pn, po, pp)
	a = m.M
	if N == 0 {
		f = ho
		e = L
		g = cU
		h = 0
		goto b
	}
	pq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	pr = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = cV
	hq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hq {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = hq + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(N)+68)) = L
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bA + 1
	if bA == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	hr = 0
	hs = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[264])))
	pt = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[356])))
	pu = m.Env.PyDict_SetItem(m, ps, pt, N)
	a = m.M
	if !(hr <= pu) {
		j = 384
		k = hr
		l = N
		n = 0
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ht {
		goto aC
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hu
	if hu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aC:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		b = i
		c = 398
		goto a
	}
	hv = 0
	cW = 398
	hw = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[332])))
	pw = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[333])))
	px = m.Env.PyDict_SetItem(m, z, pv, pw)
	a = m.M
	if !(hv <= px) {
		j = cW
		k = hv
		l = z
		n = 0
		goto c
	}
	cX = 0
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[334])))
	pA = m.G30
	pB = m.Env.PyDict_SetItem(m, z, pz, pA)
	a = m.M
	if !(cX <= pB) {
		j = cW
		k = cX
		l = z
		n = 0
		goto c
	}
	bB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[295])))
	pD = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[304])))
	pE = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[264])))
	pF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[358])))
	am = Fn12964(m, bB+886008, pC, pD, pE, pF)
	a = m.M
	if am == 0 {
		j = cW
		k = cX
		l = z
		n = 0
		goto c
	}
	pG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = z
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bC + 1
	if bC == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	hx = 0
	hy = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[264])))
	pI = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[295])))
	pJ = m.Env.PyDict_SetItem(m, pH, pI, am)
	a = m.M
	if !(hx <= pJ) {
		f = 398
		e = am
		g = hx
		h = 0
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hz {
		goto aD
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hA
	if hA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	cY = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[264])))
	pL = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[359])))
	pM = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[276])))
	pN = m.Env.PyDict_SetItem(m, pK, pL, pM)
	a = m.M
	if !(0 <= pN) {
		b = i
		c = 412
		goto a
	}
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[359])))
	aS = Fn12965(m, pP)
	a = m.M
	if aS == 0 {
		b = i
		c = 413
		goto a
	}
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[275])))
	aT = Fn12968(m, aS, pR, 4)
	a = m.M
	if aT != 0 {
		goto b5
	}
	hH = aS
	hI = 0
b6:
	f = 413
	e = hH
	g = hI
	h = 0
	goto b
b7:
	hJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hJ {
		goto aE
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hK
	if hK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aE:
	bD = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[282])))
	pY = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[304])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[264])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[360])))
	aA = Fn12964(m, bD+886024, pX, pY, pZ, p0)
	a = m.M
	if aA != 0 {
		goto b8
	}
	b = i
	c = 415
	goto a
b5:
	hB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hB {
		goto aF
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hC
	if hC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aF:
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[274])))
	aU = Fn12969(m, aT, pT)
	a = m.M
	if aU == 0 {
		bK = 413
		bL = aT
		goto j
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hD {
		goto aG
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hE
	if hE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aG:
	hF = 0
	hG = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[264])))
	pV = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[361])))
	pW = m.Env.PyDict_SetItem(m, pU, pV, aU)
	a = m.M
	if hF <= pW {
		goto b7
	}
	hH = aU
	hI = hF
	goto b6
b8:
	p1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	hL = 0
	hM = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[264])))
	p3 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[282])))
	p4 = m.Env.PyDict_SetItem(m, p2, p3, aA)
	a = m.M
	if !(hL <= p4) {
		f = 415
		e = aA
		g = hL
		h = 0
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hN {
		goto aH
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hO
	if hO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aH:
	bE = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[283])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[304])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[264])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[362])))
	aB = Fn12964(m, bE+886040, p5, p6, p7, p8)
	a = m.M
	if aB == 0 {
		b = i
		c = 424
		goto a
	}
	p9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	hP = 0
	hQ = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[264])))
	qb = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[283])))
	qc = m.Env.PyDict_SetItem(m, qa, qb, aB)
	a = m.M
	if !(hP <= qc) {
		f = 424
		e = aB
		g = hP
		h = 0
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hR {
		goto aI
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hS
	if hS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aI:
	bF = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[363])))
	qe = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[304])))
	qf = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[264])))
	qg = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[364])))
	aC = Fn12964(m, bF+886056, qd, qe, qf, qg)
	a = m.M
	if aC == 0 {
		b = i
		c = 430
		goto a
	}
	qh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	hT = 0
	hU = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[264])))
	qj = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[363])))
	qk = m.Env.PyDict_SetItem(m, qi, qj, aC)
	a = m.M
	if !(hT <= qk) {
		f = 430
		e = aC
		g = hT
		h = 0
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hV {
		goto aJ
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hW
	if hW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aJ:
	bG = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[284])))
	qm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[304])))
	qn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[264])))
	qo = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[365])))
	aD = Fn12964(m, bG+886072, ql, qm, qn, qo)
	a = m.M
	if aD == 0 {
		b = i
		c = 446
		goto a
	}
	qp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	hX = 0
	hY = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[264])))
	qr = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[284])))
	qs = m.Env.PyDict_SetItem(m, qq, qr, aD)
	a = m.M
	if !(hX <= qs) {
		f = 446
		e = aD
		g = hX
		h = 0
		goto b
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hZ {
		goto aK
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = h0
	if h0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aK:
	bH = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[285])))
	qu = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[304])))
	qv = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[264])))
	qw = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[366])))
	aE = Fn12964(m, bH+886088, qt, qu, qv, qw)
	a = m.M
	if aE == 0 {
		b = i
		c = 456
		goto a
	}
	qx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	h1 = 0
	h2 = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[264])))
	qz = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[285])))
	qA = m.Env.PyDict_SetItem(m, qy, qz, aE)
	a = m.M
	if !(h1 <= qA) {
		f = 456
		e = aE
		g = h1
		h = 0
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h3 {
		goto aL
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h4
	if h4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aL:
	bI = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[367])))
	qC = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[304])))
	qD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[264])))
	qE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[368])))
	aF = Fn12964(m, bI+886104, qB, qC, qD, qE)
	a = m.M
	if aF == 0 {
		b = i
		c = 463
		goto a
	}
	qF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	h5 = 0
	h6 = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[264])))
	qH = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[367])))
	qI = m.Env.PyDict_SetItem(m, qG, qH, aF)
	a = m.M
	if !(h5 <= qI) {
		f = 463
		e = aF
		g = h5
		h = 0
		goto b
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h7 {
		goto aM
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h8
	if h8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aM:
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[279])))
	aV = Fn12965(m, qK)
	a = m.M
	if aV == 0 {
		b = i
		c = 497
		goto a
	}
	h9 = 0
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[280])))
	ia = Fn12970(m, aV, qM)
	a = m.M
	if !(h9 <= ia) {
		f = 497
		e = aV
		g = h9
		h = 0
		goto b
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ib {
		goto aN
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ic
	if ic != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aN:
	if ia == 0 {
		goto A
	}
	id = 498
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[367])))
	bJ = Fn12965(m, qO)
	a = m.M
	if bJ == 0 {
		b = i
		c = id
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	bY = Fn12971(m, bJ, d+52, -2147483648)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ie {
		goto aO
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ig
	if ig != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aO:
	if bY == 0 {
		b = i
		c = id
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ih {
		goto A
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ii
	if ii != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
A:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		goto d
	}
	ij = 0
	ik = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[264])))
	qQ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[369])))
	qR = m.Env.PyDict_SetItem(m, qP, qQ, aW)
	a = m.M
	if !(ij <= qR) {
		f = 1
		e = aW
		g = ij
		h = 0
		goto b
	}
	il = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < il {
		goto e
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = im
	if im != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto e
aT:
	qZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qZ != 0 {
		goto e
	}
	q0 = m.G1
	q1 = m.G3
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	m.Env.PyErr_SetString(m, q2, q0+115974)
	a = m.M
	goto e
aV:
	iH = 0
	goto aW
}
