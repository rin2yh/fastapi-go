//go:build !arm64 && !amd64

package p23

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p22"
	"unsafe"
)

func Fn643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn404(m, bX, fU, fV)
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
	Fn393(m, os+90682, r, os+1936)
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
	fP = Fn415(m, d2)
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
	gf = Fn404(m, bZ, gd, gc)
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
	f7 = Fn415(m, d6)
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
	g5 = Fn635(m, an, a7)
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
	ap = Fn387(m, p2)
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
	b2 = Fn387(m, pY)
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
	Fn373(m, c)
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
	Fn373(m, c)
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
	ao = Fn387(m, pU)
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
	ef = Fn404(m, b0, hn, ho)
	a = m.M
	Fn373(m, ee)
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
	Fn373(m, e)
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
	ek = Fn404(m, b3, hG, hH)
	a = m.M
	Fn373(m, ej)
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
	h4 = Fn397(m, aq, bb)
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
	hP = Fn578(m, P, G)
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
	h2 = Fn415(m, em)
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
	en = Fn635(m, ar, bc)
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
	iz = Fn578(m, H, I)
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
	at = Fn387(m, qQ)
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
	Z = Fn404(m, b7, iN, iO)
	a = m.M
	Fn373(m, es)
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
	Fn373(m, f)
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
	Fn373(m, Z)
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
	bH = Fn399(m, au, bd, i5)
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
	aa = Fn398(m, bH, q7, 1, ja)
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
	jg = Fn564(m, aa, d)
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
	Fn373(m, c)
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
	Fn373(m, f)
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
	Fn373(m, ab)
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
	aw = Fn387(m, rF)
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
	bJ = Fn399(m, av, be, jJ)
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
	ac = Fn398(m, bJ, ru, 1, ez)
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
	jT = Fn564(m, ac, d)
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
	Fn373(m, l0)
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
	Fn373(m, f)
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
	Fn373(m, ad)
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
	z = Fn404(m, ce, kj, kk)
	a = m.M
	Fn373(m, eG)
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
	ax = Fn387(m, rJ)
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
	C = Fn404(m, cf, kr, ks)
	a = m.M
	Fn373(m, eK)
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
	ae = Fn387(m, rN)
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
	x = Fn404(m, cg, kB, kC)
	a = m.M
	Fn373(m, eO)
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
	az = Fn387(m, r8)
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
	g = Fn404(m, cl, le, lf)
	a = m.M
	Fn373(m, eX)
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
	ue = Fn558(m)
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
	nO = 24710
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nN + nO
	uf = m.G25
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	uh = m.Env.PyErr_Format(m, ug, nN+49421, b+32)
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
	r0 = m.Env.PyErr_Format(m, rZ, rX+98363, b)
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
	kQ = 24710
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kP + kQ
	r1 = m.G25
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	r3 = m.Env.PyErr_Format(m, r2, kP+49421, b+16)
	a = m.M
	dG = eR
	dH = kO
	dI = C
	dJ = z
	dK = x
	goto s
eP:
	kQ = 98896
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
	r6 = Fn561(m, r5)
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
	ln = Fn635(m, aA, bf)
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
	lx = Fn397(m, aB, bg)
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
	af = Fn387(m, ss)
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
	ag = Fn404(m, cn, lG, lH)
	a = m.M
	Fn373(m, e0)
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
	Fn373(m, f)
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
	Fn373(m, ag)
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
	e1 = Fn578(m, aC, bh)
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
	l6 = Fn551(m, bi, sM, 1)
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
	mu = Fn551(m, bj, tf, 1)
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
	mT = Fn551(m, bk, tD, mS)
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
	bm = Fn595(m, aE, bl, 0)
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
	bp = Fn399(m, bn, bo, 0)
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
	aG = Fn387(m, t9)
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
	ak = Fn404(m, co, nw, nx)
	a = m.M
	Fn373(m, e4)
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
	Fn373(m, f)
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
	Fn373(m, ak)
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
	nO = 98896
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
func Fn2026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn1991(m, b, l1, l2)
	a = m.M
	return c
}
func Fn8271(m *base.Module, l0 int32) int32 {
	a := m.M
	var c2, n2, b, eS, n3, n4, n5, n6, eT, eU, eV, b5, l, eW, eX, n7 int32
	var eY, n8, n9, oa, ob, bd, c3, eZ, e0, oc, e1, od, oe, of, og, oh int32
	var e2, oi, e3, oj, be, e4, ok, e5, bf, e6, e7, e8, e9, ol, c4, om int32
	var bg, fa, fb, on, oo, op, fc, c5, fd, oq, c6, or, bh, fe, ff, os int32
	var ot, ou, fg, c7, an, ov, ow, b6, c8, fh, fi, fj, fk, fl, aQ, fm int32
	var fn, fo, d, fp, fq, c9, fr, fs, da, ft, fu, fv, ox, oy, oz, oA int32
	var oB, fw, oC, oD, v, fx, b7, fy, fz, oE, oF, oG, oH, fA, fB, fC int32
	var b8, n, fD, oI, fE, db, oJ, oK, oL, oM, bi, dc, fF, fG, oN, fH int32
	var oO, oP, oQ, oR, oS, fI, oT, fJ, oU, bj, fK, oV, fL, aR, fM, fN int32
	var fO, fP, fQ, fR, oW, oX, oY, oZ, o0, fS, o1, o2, dd, de, fT, bk int32
	var fU, fV, aS, aT, b9, aE, c, g, o3, o4, o5, fW, o6, fX, fY, fZ int32
	var ca, o, f0, f1, o7, f2, o8, o9, pa, pb, bl, df, f3, f4, pc, f5 int32
	var pd, pe, pf, pg, ph, f6, pi, f7, pj, bm, f8, pk, f9, bn, ga, gb int32
	var gc, bo, aU, cb, gd, pl, dg, pm, bp, ge, gf, pn, po, pp, dh, bq int32
	var aV, gg, gh, gi, gj, gk, gl, gm, pq, di, pr, br, gn, gp, ps, pt int32
	var pu, gq, V, pv, pw, cc, dj, gr, gs, gt, gu, gv, gw, gx, bs, px int32
	var cd, gy, gz, gA, gB, ce, aF, r, gC, py, pz, gD, gE, dk, gF, pA int32
	var gG, dl, gH, gI, bt, pB, pC, pD, pE, dm, gJ, gK, pF, pG, pH, cf int32
	var gL, dn, gM, do, gN, gO, D, gP, gQ, dp, pI, dq, aG, gR, gS, gT int32
	var gU, gV, pJ, gW, pK, pL, gX, gY, cg, gZ, g0, pM, g1, g2, g3, g4 int32
	var g5, pN, pO, pP, pQ, pR, g6, pS, pT, J, dr, pU, bu, pV, pW, ds int32
	var pX, pY, pZ, W, p0, p1, p2, p3, p4, dt, g7, g8, g9, p5, bv, ha int32
	var hb, hc, ao, p6, du, aH, p7, hd, dv, he, dw, hf, p8, aI, w, x int32
	var hg, hh, p9, dx, qa, bw, hi, hj, qb, qc, qd, hk, X, qe, qf, ch int32
	var dy, hl, hm, hn, ho, hp, bx, hq, hr, qg, ci, hs, ht, hu, hv, s int32
	var hw, qh, qi, hx, hy, dz, hz, qj, hA, dA, hB, hC, by, qk, ql, qm int32
	var qn, hD, hE, hF, qo, qp, qq, cj, hG, dB, hH, dC, hI, hJ, hK, E int32
	var hL, hM, hN, dD, qr, dE, aW, hO, hP, hQ, hR, dF, qs, qt, qu, hS int32
	var hT, h, hU, hV, i, hW, hX, hY, qv, hZ, qw, h0, qx, qy, y, h1 int32
	var qz, dG, qA, bz, h2, h3, qB, qC, qD, h4, Y, qE, h5, qF, h6, qG int32
	var qH, R, h7, h8, h9, qI, qJ, ck, dH, ia, ib, ic, id, ie, bA, aX int32
	var ig, qK, qL, S, ih, ii, ij, ik, dI, qM, qN, il, cl, im, qO, in int32
	var qP, qQ, qR, dJ, cm, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, Z, iB, ap, cn, qS, iC, qT, iD, qU, qV, F, iE, iF, qW int32
	var bB, qX, qY, dK, qZ, q0, q1, aa, q2, q3, q4, q5, q6, dL, iG, iH int32
	var iI, q7, bC, iJ, iK, iL, aq, co, q8, iM, q9, iN, ra, rb, G, iO int32
	var iP, rc, bD, rd, re, dM, rf, rg, rh, ab, ri, rj, rk, rl, rm, dN int32
	var iQ, iR, iS, rn, bE, iT, iU, iV, iW, iX, ro, dO, rp, bF, iY, iZ int32
	var rq, rr, rs, i0, dP, i1, i2, rt, dQ, ru, bG, i3, i4, rv, rw, rx int32
	var i5, ac, ry, rz, cp, dR, i6, i7, i8, i9, ja, jb, jc, bH, rA, cq int32
	var jd, je, jf, jg, cr, aY, t, jh, rB, rC, ji, jj, dS, jk, rD, jl int32
	var dT, jm, jn, bI, rE, rF, rG, rH, dU, jo, jp, rI, rJ, rK, cs, jq int32
	var dV, jr, bJ, js, H, jt, ju, dW, rL, dX, aZ, jv, jw, jx, jy, ct int32
	var rM, jz, rN, rO, jA, jB, jC, jD, jE, rP, rQ, rR, jF, jG, jH, jI int32
	var jJ, bK, bL, jK, jL, jM, rS, jN, jO, rT, jP, jQ, jR, jS, rU, rV int32
	var rW, jT, jU, rX, rY, rZ, jV, r0, jW, r1, jX, r2, r3, dY, cu, aJ int32
	var jY, r4, dZ, r5, bM, jZ, j0, r6, r7, r8, d0, aK, r9, j1, sa, j2 int32
	var sb, sc, ad, j3, j4, j5, sd, se, bN, bO, j6, j7, d1, d2, j8, j9 int32
	var ar, aL, cv, cw, sf, sg, sh, ka, kb, kc, kd, ae, T, si, sj, ke int32
	var cx, kf, sk, kg, sl, sm, sn, d3, cy, kh, ki, kj, kk, kl, km, kn int32
	var cz, ko, kp, so, d4, kq, kr, ks, sp, sq, sr, ss, st, kt, su, sv int32
	var d5, d6, ku, bP, kv, d7, kw, as, bQ, sw, sx, cA, cB, kx, ky, kz int32
	var kA, a0, bR, kB, kC, sy, sz, a1, kD, kE, kF, kG, kH, kI, d8, kJ int32
	var kK, sA, kL, kM, kN, kO, d9, kP, ea, eb, ec, ed, kQ, kR, kS, kT int32
	var kU, at, au, av, aw, ax, cC, kV, kW, kX, kY, kZ, af, a2, ag, ay int32
	var cD, k0, k1, k2, k3, k4, cE, k5, k6, az, ee, k7, a3, k8, a4, k9 int32
	var ah, k, la, sB, ef, sC, bS, lb, lc, sD, sE, sF, ld, ai, sG, le int32
	var sH, lf, sI, sJ, p, lg, lh, li, sK, sL, sM, sN, lj, sO, lk, eg int32
	var ll, eh, ei, lm, ln, ej, lo, sP, bT, lp, ek, el, lq, sQ, lr, em int32
	var a5, sR, sS, sT, cF, en, ls, eo, lt, sU, lu, ep, lv, sV, lw, bU int32
	var eq, sW, cG, lx, ly, sX, sY, cH, lz, lA, lB, lC, lD, lE, a6, cI int32
	var sZ, er, s0, bV, lF, lG, s1, s2, s3, lH, aj, s4, s5, es, et, lI int32
	var lJ, lK, lL, bW, a7, lM, lN, q, lO, lP, lQ, lR, cJ, bX, lS, s6 int32
	var s7, lT, lU, cK, lV, s8, lW, eu, lX, lY, bY, s9, ta, tb, tc, ev int32
	var lZ, l1, td, te, tf, cL, l2, ew, l3, ex, l4, l5, bZ, b0, l6, l7 int32
	var I, cM, l8, l9, ma, tg, ey, aA, b1, mb, th, ti, mc, md, me, mf int32
	var mg, aB, aC, mh, mi, mj, mk, cN, ml, mm, mn, cO, mo, mp, mq, cP int32
	var mr, ms, mt, cQ, mu, mv, mw, mx, my, mz, mA, u, j, tj, tk, mB int32
	var cR, mC, tl, mD, tm, tn, to, ez, cS, mE, mF, mG, eA, eB, eC, eD int32
	var z, A, B, C, mH, mI, mJ, mK, mL, mM, mN, mO, mP, eE, tp, mQ int32
	var mR, tq, tr, ts, mS, mT, mU, mV, eF, a8, a9, ba, bb, eG, eH, eI int32
	var eJ, eK, mW, cT, mX, mY, mZ, m0, m1, m2, m3, m4, e, f, m5, m6 int32
	var m7, m8, m9, na, nb, aM, tt, nc, tu, nd, tv, tw, U, eL, ne, nf int32
	var tx, aN, ng, ty, tz, nh, b2, ni, nj, nk, nl, tA, tB, nm, tC, tD int32
	var tE, tF, tG, tH, eM, eN, nn, no, np, nq, bc, nr, ns, b3, tI, nt int32
	var nu, eO, nv, nw, nx, ny, nz, b4, eP, nA, nB, K, L, nC, nD, nE int32
	var nF, nG, eQ, ak, N, aD, al, am, O, P, Q, cU, nH, nI, nJ, nK int32
	var cV, nL, nM, nN, nO, cW, nP, nQ, nR, nS, nT, nU, nV, eR, cX, cY int32
	var cZ, c0, nW, nX, aO, c1, aP, nY, nZ, n0, n1 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oB, o0, pE, pH, pR, qn, qq, rH, rK, rR, rW, rZ, st, sY, tc, tf
	_, _ = ts, tF
	c2 = 0
	n2 = m.G0
	b = n2 - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c2
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eS {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eS + 1
cs:
	n3 = m.G31
	if l0 == n3 {
		goto aG
	}
	n4 = m.G30
	if l0 == n4 {
		goto aG
	}
	n5 = m.G5
	if l0 != n5 {
		goto ct
	}
aG:
	n6 = m.G31
	eV = base.B2i32(l0 == n6)
cu:
	if eV == 0 {
		goto cv
	}
	b5 = 0
	l = Fn8133(m, l0, b5, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l
	eW = 1251
	if l == b5 {
		K = b5
		L = eW
		goto c
	}
	eX = 0
	n7 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[27])))
	if l == eY {
		bf = eX
		goto n
	}
	n8 = m.G5
	if l != n8 {
		goto cw
	}
	bf = 1
n:
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e6 {
		goto aH
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e7
	if e7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e8
	if bf == e8 {
		goto cx
	}
cv:
	e9 = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[28])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[29])))
	om = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, ol, c4, om)
	a = m.M
	if bg == 0 {
		goto cy
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fa {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fa + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bg
	aM = bg
cA:
	tt = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[30])))
	tu = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if nd == 0 {
		goto cB
	}
	tv = m.T0[nd].(func(*base.Module, int32, int32) int32)(m, aM, nc)
	a = m.M
	U = tv
cC:
	eL = 1252
	if U != 0 {
		goto cD
	}
	K = 0
	L = eL
c:
	nC = 0
	nD = K
	nE = L
	nF = nC
	nG = nC
cE:
	eQ = 0
	ak = l0
	N = nD
	aD = nE
	al = eQ
	am = eQ
	O = nF
	P = nG
	Q = eQ
e:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cU == 0 {
		goto E
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < nH {
		goto E
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = nI
	if nI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
E:
	if Q == 0 {
		goto F
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < nJ {
		goto F
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = nK
	if nK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
F:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cV == 0 {
		goto G
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < nL {
		goto G
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = nM
	if nM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
G:
	if P == 0 {
		goto H
	}
	nN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < nN {
		goto H
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = nO
	if nO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cW == 0 {
		goto I
	}
	nP = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < nP {
		goto I
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = nQ
	if nQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
I:
	if O == 0 {
		goto J
	}
	nR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < nR {
		goto J
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = nS
	if nS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	if N == 0 {
		goto K
	}
	nT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < nT {
		goto K
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = nU
	if nU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	nV = m.G1
	Fn7966(m, nV+52917, aD, nV+1698)
	a = m.M
	eR = 0
	if al == eR {
		aO = ak
		c1 = eR
		aP = am
		goto L
	}
	cX = ak
	cY = eR
	cZ = al
	c0 = am
cF:
	nW = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nW {
		aO = cX
		c1 = cY
		aP = c0
		goto L
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nX
	if nX != 0 {
		aO = cX
		c1 = cY
		aP = c0
		goto L
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	aO = cX
	c1 = cY
	aP = c0
L:
	if aP == 0 {
		goto M
	}
	nY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nY {
		goto M
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nZ
	if nZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
M:
	if aO == 0 {
		goto N
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < n0 {
		goto N
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = n1
	if n1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	m.G0 = b + 288
	return c1
ct:
	eT = 0
	eU = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if eT <= eU {
		eV = eU
		goto cu
	}
	K = eT
	L = 1251
	goto c
cx:
	fd = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[28])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[31])))
	or = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, oq, c6, or)
	a = m.M
	if bh == 0 {
		goto cG
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fe {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fe + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bh
	an = bh
cI:
	ov = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ow = m.G43
	if ov == ow {
		goto cJ
	}
	fl = an
	aQ = 0
	fm = b + 268
	fn = -2147483648
cK:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aQ
	d = Fn7958(m, fl, fm, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d
	if aQ == fo {
		goto O
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fp {
		goto O
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fq
	if fq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
O:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	fr = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fr {
		goto aI
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = fs
	if fs != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aI:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = da
	if d != 0 {
		goto cL
	}
	K = da
	L = 1254
	goto c
cw:
	n9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oa = m.G17
	if n9 != oa {
		goto cM
	}
	ob = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ob != 1 {
		goto cN
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c3 = bd & 32
	eZ = int32(uint32(bd)>>2) & 7
	if eZ == 1 {
		goto cO
	}
	if eZ != 2 {
		goto cP
	}
	if c3 == 0 {
		goto cQ
	}
	if bd&64 != 0 {
		goto cR
	}
	e0 = 28
cS:
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(l+e0))))
	be = oc
o:
	if be == 34 {
		bf = eX
		goto n
	}
cN:
	bf = 1
	goto n
cM:
	e4 = 0
	ok = m.Env.PyObject_RichCompare(m, l, eY, int32(3))
	a = m.M
	e5 = Fn8148(m, ok)
	a = m.M
	if e5 < e4 {
		K = e4
		L = eW
		goto c
	}
	bf = e5
	goto n
cP:
	if c3 == 0 {
		goto cT
	}
	if bd&64 != 0 {
		goto cU
	}
	e2 = 28
cV:
	e3 = l + e2
cW:
	oj = *(*int32)(unsafe.Add(a, uint32(e3)))
	be = oj
	goto o
cQ:
	og = *(*int32)(unsafe.Add(a, uint32(l)+28))
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(og))))
	be = oh
	goto o
cO:
	if c3 == 0 {
		goto cX
	}
	if bd&64 != 0 {
		goto cY
	}
	e1 = 28
cZ:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(l+e1))))
	be = od
	goto o
cR:
	e0 = 20
	goto cS
cX:
	oe = *(*int32)(unsafe.Add(a, uint32(l)+28))
	of = int32(*(*uint8)(unsafe.Add(a, uint32(oe))))
	be = of
	goto o
cY:
	e1 = 20
	goto cZ
cT:
	oi = *(*int32)(unsafe.Add(a, uint32(l)+28))
	e3 = oi
	goto cW
cU:
	e2 = 20
	goto cV
cy:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto aJ
	}
	on = m.G11
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_GivenExceptionMatches(m, fb, oo)
	a = m.M
	if op != 0 {
		goto c0
	}
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fc
	K = fc
	L = 1252
	goto c
aJ:
	c5 = Fn7969(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c5
	if c5 != 0 {
		aM = c5
		goto cA
	}
	K = 0
	L = 1252
	goto c
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
cG:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto aK
	}
	os = m.G11
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_GivenExceptionMatches(m, ff, ot)
	a = m.M
	if ou != 0 {
		goto c1
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fg
	K = fg
	L = 1254
	goto c
aK:
	c7 = Fn7969(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c7
	if c7 != 0 {
		an = c7
		goto cI
	}
	K = 0
	L = 1254
	goto c
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cJ:
	b6 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fh {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fh + 1
c2:
	fi = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fi {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fi + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b6
	fj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fj {
		goto aL
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fk
	if fk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aL:
	fl = b6
	aQ = c8
	fm = b + 264
	fn = 1
	goto cK
cL:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+56))
	if fu == 0 {
		goto c4
	}
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if fv != 0 {
		goto c5
	}
c4:
	ox = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ox
	oy = m.G1
	oz = m.G10
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_Format(m, oA, oy+67404, b+16)
	a = m.M
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fw
	fx = fw
c6:
	b7 = 0
	ak = l0
	N = fx
	aD = 1255
	al = d
	am = b7
	O = b7
	P = b7
	Q = b7
	goto e
c7:
	fy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fy {
		goto aM
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fz
	if fz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	oE = m.G31
	if v == oE {
		goto aN
	}
	oF = m.G30
	if v == oF {
		goto aN
	}
	oG = m.G5
	if v != oG {
		goto c8
	}
aN:
	oH = m.G31
	fC = base.B2i32(v == oH)
c9:
	if fC == 0 {
		goto aO
	}
	b8 = 0
	n = Fn8133(m, v, b8, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	fD = 1256
	if n == b8 {
		aS = b8
		aT = fD
		goto g
	}
	oI = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[27])))
	if n != fE {
		goto da
	}
	aR = 1
h:
	fM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fM {
		goto aP
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fN
	if fN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aP:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fO
	if aR == fO {
		goto aO
	}
	fP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+56))
	if fQ == 0 {
		goto db
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	if fR != 0 {
		goto dc
	}
db:
	oW = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = oW
	oX = m.G1
	oY = m.G10
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = m.Env.PyErr_Format(m, oZ, oX+67404, b+256)
	a = m.M
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fS
	aS = fS
	aT = 1257
g:
	b9 = 0
	ak = v
	N = aS
	aD = aT
	al = d
	am = b9
	O = b9
	P = b9
	Q = b9
	goto e
c5:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[32])))
	v = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, l0, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = v
	if v != 0 {
		goto c7
	}
	fx = da
	goto c6
aQ:
	ak = c
	N = m8
	aD = m9
	al = d
	am = g
	O = na
	P = nb
	Q = 0
	goto e
aR:
	m8 = m5
	m9 = m6
	na = m7
	nb = 0
	goto aQ
a:
	m5 = e
	m6 = f
	m7 = 0
	goto aR
aS:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = m4
	e = m4
	f = m3
	goto a
aT:
	e = aV
	f = 1260
	goto a
aU:
	m8 = gV
	m9 = aF
	na = 0
	nb = aG
	goto aQ
P:
	mW = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	cT = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = aI
	if cT == 0 {
		goto Q
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mX {
		goto Q
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mY
	if mY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
Q:
	if w == 0 {
		goto R
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mZ {
		goto R
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = m0
	if m0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	if x == 0 {
		goto S
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < m1 {
		goto S
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = m2
	if m2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	ak = af
	N = eG
	aD = eH
	al = d
	am = ag
	O = eK
	P = eI
	Q = eJ
	goto e
f:
	eG = a8
	eH = a9
	eI = ba
	eJ = 0
	eK = bb
	goto P
aV:
	eF = 0
	a8 = eF
	a9 = 1268
	ba = eF
	bb = eF
	goto f
aW:
	mV = 0
	a8 = mT
	a9 = mU
	ba = mV
	bb = mV
	goto f
aX:
	mS = 0
	a8 = a6
	a9 = 1269
	ba = mS
	bb = mS
	goto f
aY:
	mO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mO {
		goto aZ
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mP
	if mP != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aZ:
	eE = 0
	tp = Fn8220(m)
	a = m.M
	if tp == eE {
		goto dd
	}
	a8 = eE
	a9 = bX
	ba = 0
	bb = aA
	goto f
a0:
	mM = 0
	ak = mH
	N = mI
	aD = mJ
	al = d
	am = mL
	O = mK
	P = mM
	Q = mM
	goto e
b:
	mH = z
	mI = A
	mJ = B
	mK = 0
	mL = C
	goto a0
T:
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	cX = eB
	cY = eC
	cZ = d
	c0 = eD
	goto cF
aO:
	aE = b + 268
	c = v
	g = 0
p:
	o3 = m.G5
	o4 = m.G30
	o5 = m.G31
	fW = base.B2i32(c == o5) | (base.B2i32(c == o4) | base.B2i32(c == o3))
	if fW != 1 {
		goto de
	}
	o6 = m.G31
	fZ = base.B2i32(c == o6)
df:
	if fZ == 0 {
		goto a1
	}
	ca = 0
	o = Fn8133(m, c, ca, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = o
	f0 = 1258
	if o == ca {
		e = ca
		f = f0
		goto a
	}
	f1 = 0
	o7 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[27])))
	if o == f2 {
		bn = f1
		goto q
	}
	o8 = m.G5
	if o != o8 {
		goto dg
	}
	bn = 1
q:
	ga = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ga {
		goto a2
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gb
	if gb != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a2:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gc
	if bn == gc {
		goto a1
	}
	bo = 0
	aU = Fn8133(m, c, bo, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aU
	cb = 1259
	if aU == bo {
		e = bo
		f = cb
		goto a
	}
	gd = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[28])))
	dg = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[33])))
	pm = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, pl, dg, pm)
	a = m.M
	if bp == 0 {
		goto dh
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ge {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ge + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bp
	bq = bp
dj:
	aV = 0
	gg = m.Env.PySequence_Contains(m, bq, aU)
	a = m.M
	if gg < aV {
		e = aV
		f = cb
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gh {
		goto a3
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gi
	if gi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gj {
		goto a4
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gk
	if gk != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if gg != 1 {
		goto dk
	}
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gl
	gm = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[28])))
	di = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[34])))
	pr = *(*int32)(unsafe.Add(a, uint32(di)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, pq, di, pr)
	a = m.M
	if br == gl {
		goto dl
	}
	gn = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gn {
		V = br
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = gn + 1
	V = br
a5:
	pv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pw = m.G43
	if pv == pw {
		goto dm
	}
	gv = -2147483647
	gw = 0
	gx = aE
	bs = V
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gw
	px = Fn7958(m, bs, gx, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = px
	cd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cd == 0 {
		goto U
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gy {
		goto U
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gz
	if gz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gA {
		goto a6
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gB
	if gB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a6:
	ce = 0
	aF = 1260
	r = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if r == ce {
		e = ce
		f = aF
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	py = m.G21
	if gC == py {
		goto do
	}
	pz = m.G20
	if gC != pz {
		goto dp
	}
	gD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gD != 2 {
		bt = gD
		goto a7
	}
	gE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gF {
		gG = gE
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = gF + 1
	pA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gG = pA
dq:
	dl = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gH {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gH + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dl
	do = dk
a8:
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gN {
		goto a9
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gO
	if gO != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	cg = do
V:
	if g == 0 {
		goto W
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gZ {
		goto W
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g0
	if g0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	pM = *(*int32)(unsafe.Add(a, uint32(b)+280))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g1 {
		goto ba
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g2
	if g2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	u = pM
	j = cg
d:
	tj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tk = m.G20
	if tj != tk {
		goto ds
	}
	mB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mB <= cR {
		goto bb
	}
	if cR <= mB>>1 {
		goto bb
	}
	mC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mC {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = mC + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cR + 1
	tl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(tl+cR<<2))) = j
du:
	c = u
	g = j
	goto p
c8:
	fA = 0
	fB = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if fA <= fB {
		fC = fB
		goto c9
	}
	aS = fA
	aT = 1256
	goto g
da:
	db = 0
	oJ = m.G5
	if n == oJ {
		aR = db
		goto h
	}
	oK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oL = m.G17
	if oK != oL {
		goto dv
	}
	oM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if oM != 1 {
		aR = db
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dc = bi & 32
	fF = int32(uint32(bi)>>2) & 7
	if fF == 1 {
		goto dw
	}
	if fF != 2 {
		goto dx
	}
	if dc == 0 {
		goto dy
	}
	if bi&64 != 0 {
		goto dz
	}
	fG = 28
dA:
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(n+fG))))
	bj = oN
r:
	if bj != 34 {
		aR = db
		goto h
	}
	aR = 1
	goto h
dv:
	fK = 0
	oV = m.Env.PyObject_RichCompare(m, n, fE, int32(2))
	a = m.M
	fL = Fn8148(m, oV)
	a = m.M
	if fL < fK {
		aS = fK
		aT = fD
		goto g
	}
	aR = fL
	goto h
dx:
	if dc == 0 {
		goto dB
	}
	if bi&64 != 0 {
		goto dC
	}
	fI = 28
dD:
	fJ = n + fI
dE:
	oU = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bj = oU
	goto r
dy:
	oR = *(*int32)(unsafe.Add(a, uint32(n)+28))
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(oR))))
	bj = oS
	goto r
dw:
	if dc == 0 {
		goto dF
	}
	if bi&64 != 0 {
		goto dG
	}
	fH = 28
dH:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(n+fH))))
	bj = oO
	goto r
dz:
	fG = 20
	goto dA
dF:
	oP = *(*int32)(unsafe.Add(a, uint32(n)+28))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(oP))))
	bj = oQ
	goto r
dG:
	fH = 20
	goto dH
dB:
	oT = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fJ = oT
	goto dE
dC:
	fI = 20
	goto dD
dc:
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[32])))
	dd = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, v, o2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dd
	de = 0
	fT = 1257
	if dd == de {
		aS = de
		aT = fT
		goto g
	}
	bk = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bk
	if bk == 0 {
		aS = de
		aT = fT
		goto g
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fU {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fU + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = dd
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = d
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fV
	eA = b + 280
	eB = v
	eC = bk
	eD = fV
	goto T
de:
	fX = 0
	fY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fX <= fY {
		fZ = fY
		goto df
	}
	e = fX
	f = 1258
	goto a
i:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cD == 0 {
		goto X
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < k0 {
		goto X
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = k1
	if k1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
X:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = k2
	if ay == k2 {
		goto Y
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < k3 {
		goto Y
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = k4
	if k4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Y:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cE == 0 {
		goto Z
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < k5 {
		goto Z
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = k6
	if k6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
Z:
	az = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = az
	if az != 0 {
		goto dJ
	}
	k7 = 0
	ah = k7
	k = k7
aa:
	la = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[28])))
	ef = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[29])))
	sC = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, sB, ef, sC)
	a = m.M
	if bS == 0 {
		goto dK
	}
	lb = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < lb {
		ai = bS
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = lb + 1
	ai = bS
bc:
	sG = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[30])))
	sH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(sH)+72))
	if lf == 0 {
		goto dL
	}
	sI = m.T0[lf].(func(*base.Module, int32, int32) int32)(m, ai, le)
	a = m.M
	p = sI
dM:
	if p != 0 {
		goto dN
	}
	lg = 0
	a8 = lg
	a9 = 1268
	ba = ai
	bb = lg
	goto f
j:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cC == 0 {
		goto ab
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kV {
		goto ab
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kW
	if kW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
ab:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = kX
	if at == kX {
		af = au
		a2 = av
		ag = aw
		ay = ax
		goto i
	}
	kY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kY {
		af = au
		a2 = av
		ag = aw
		ay = ax
		goto i
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kZ
	if kZ != 0 {
		af = au
		a2 = av
		ag = aw
		ay = ax
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	af = au
	a2 = av
	ag = aw
	ay = ax
	goto i
ac:
	kU = 0
	at = kU
	au = c
	av = 1264
	aw = g
	ax = kU
	goto j
bd:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = kT
	af = kQ
	a2 = kR
	ag = kS
	ay = kT
	goto i
ad:
	at = ed
	au = c
	av = hK
	aw = g
	ax = aW
	goto j
ae:
	at = ea
	au = i
	av = eb
	aw = h
	ax = ec
	goto j
be:
	kP = 0
	ea = kP
	eb = 1265
	ec = kP
	goto ae
af:
	ea = 0
	eb = h7
	ec = d9
	goto ae
bf:
	mH = i
	mI = 0
	mJ = kN
	mK = kO
	mL = h
	goto a0
bg:
	bQ = Fn8133(m, d, -1, 1)
	a = m.M
	if bQ != 0 {
		goto dO
	}
	z = i
	A = Z
	B = 1276
	C = h
	goto b
bh:
	e = aV
	f = 1278
	goto a
ag:
	kw = 0
	ak = c
	N = d7
	aD = aY
	al = d
	am = g
	O = kw
	P = kw
	Q = aZ
	goto e
bi:
	if jV != 0 {
		goto dP
	}
	r0 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[35])))
	r1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if jX == 0 {
		goto dQ
	}
	r2 = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, d, jW)
	a = m.M
	dY = r2
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dY
	cu = 0
	aJ = 1281
	if dY == cu {
		e = cu
		f = aJ
		goto a
	}
	jY = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[28])))
	dZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[29])))
	r5 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, r4, dZ, r5)
	a = m.M
	if bM == 0 {
		goto dS
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jZ {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = jZ + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bM
	aK = bM
dU:
	r9 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[36])))
	sa = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(sa)+72))
	if j2 == 0 {
		goto dV
	}
	sb = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, aK, j1)
	a = m.M
	ad = sb
dW:
	if ad == 0 {
		e = cu
		f = aJ
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j3 {
		goto bj
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = j4
	if j4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bj:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j5
	sd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	se = m.G43
	if sd == se {
		goto dX
	}
	ar = j5
	aL = ad
	cv = aE
	cw = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ar
	sf = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = sg
	sh = Fn7958(m, aL, cv, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = sh
	if ar == 0 {
		goto ai
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ka {
		goto ai
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kb
	if kb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	kc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kc {
		goto bk
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kd
	if kd != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bk:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ae != 0 {
		goto dY
	}
	e = 0
	f = aJ
	goto a
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hP
	jT = m.G1
	if aW != 0 {
		goto d0
	}
	jU = 24710
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jT + jU
	rX = m.G25
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_Format(m, rY, jT+49421, b+240)
	a = m.M
	ed = dF
	goto ad
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gS
	jR = m.G1
	if aG != 0 {
		goto d3
	}
	jS = 24710
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jR + jS
	rU = m.G25
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_Format(m, rV, jR+49421, b+80)
	a = m.M
	goto aU
a1:
	if fW == 0 {
		goto d5
	}
	rT = m.G31
	jV = base.B2i32(c == rT)
	goto bi
dg:
	o9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pa = m.G17
	if o9 != pa {
		goto d6
	}
	pb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if pb != 1 {
		goto d7
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	df = bl & 32
	f3 = int32(uint32(bl)>>2) & 7
	if f3 == 1 {
		goto d8
	}
	if f3 != 2 {
		goto d9
	}
	if df == 0 {
		goto ea
	}
	if bl&64 != 0 {
		goto eb
	}
	f4 = 28
ec:
	pc = int32(*(*uint16)(unsafe.Add(a, uint32(o+f4))))
	bm = pc
s:
	if bm == 34 {
		bn = f1
		goto q
	}
d7:
	bn = 1
	goto q
d6:
	f8 = 0
	pk = m.Env.PyObject_RichCompare(m, o, f2, int32(3))
	a = m.M
	f9 = Fn8148(m, pk)
	a = m.M
	if f9 < f8 {
		e = f8
		f = f0
		goto a
	}
	bn = f9
	goto q
d9:
	if df == 0 {
		goto ed
	}
	if bl&64 != 0 {
		goto ee
	}
	f6 = 28
ef:
	f7 = o + f6
eg:
	pj = *(*int32)(unsafe.Add(a, uint32(f7)))
	bm = pj
	goto s
ea:
	pg = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(pg))))
	bm = ph
	goto s
d8:
	if df == 0 {
		goto eh
	}
	if bl&64 != 0 {
		goto ei
	}
	f5 = 28
ej:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(o+f5))))
	bm = pd
	goto s
eb:
	f4 = 20
	goto ec
eh:
	pe = *(*int32)(unsafe.Add(a, uint32(o)+28))
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(pe))))
	bm = pf
	goto s
ei:
	f5 = 20
	goto ej
ed:
	pi = *(*int32)(unsafe.Add(a, uint32(o)+28))
	f7 = pi
	goto eg
ee:
	f6 = 20
	goto ef
dh:
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf == 0 {
		goto ek
	}
	pn = m.G11
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = m.Env.PyErr_GivenExceptionMatches(m, gf, po)
	a = m.M
	if pp == 0 {
		m3 = cb
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	dh = Fn7969(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dh
	if dh == 0 {
		e = bo
		f = cb
		goto a
	}
	bq = dh
	goto dj
dk:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+56))
	if g4 == 0 {
		goto el
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	if g5 != 0 {
		goto em
	}
el:
	pN = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pN
	pO = m.G1
	pP = m.G10
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.Env.PyErr_Format(m, pQ, pO+67404, b+96)
	a = m.M
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g6
	e = g6
	f = 1261
	goto a
dl:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp == 0 {
		goto en
	}
	ps = m.G11
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = m.Env.PyErr_GivenExceptionMatches(m, gp, pt)
	a = m.M
	if pu == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	gq = Fn7969(m, di)
	a = m.M
	if gq == 0 {
		goto aT
	}
	V = gq
	goto a5
dm:
	cc = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cc
	dj = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gr {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gr + 1
eo:
	gs = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gs {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gs + 1
ep:
	gt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gt {
		goto bl
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gu
	if gu != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bl:
	gv = 2
	gw = cc
	gx = b + 264
	bs = dj
	goto dn
dp:
	D = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if D == 0 {
		e = ce
		f = aF
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gP {
		goto bm
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gQ
	if gQ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dp
	pI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(pI)+112))
	aG = m.T0[dq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if aG == dp {
		gS = dp
		goto eq
	}
	gR = m.T0[dq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gR
	if gR != 0 {
		goto er
	}
	gS = 1
eq:
	gT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gT {
		goto bn
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gU
	if gU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bn:
	gV = 0
	pJ = Fn8220(m)
	a = m.M
	if pJ == gV {
		goto d2
	}
	goto aU
es:
	cf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gL {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gL + 1
et:
	dn = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dn
	gM = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < gM {
		do = cf
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = gM + 1
	do = cf
	goto a8
a7:
	if bt < 3 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	pB = m.G1
	pC = m.G25
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	pE = m.Env.PyErr_Format(m, pD, pB+98363, b+48)
	a = m.M
	e = ce
	f = aF
	goto a
do:
	gI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gI == 2 {
		goto es
	}
	bt = gI
	goto a7
eu:
	dm = 0
	if bt < dm {
		e = dm
		f = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	gJ = m.G1
	if bt == 1 {
		goto ev
	}
	gK = 24710
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gJ + gK
	pF = m.G25
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = m.Env.PyErr_Format(m, pG, gJ+49421, b+64)
	a = m.M
	e = dm
	f = aF
	goto a
ev:
	gK = 98896
	goto ew
er:
	gW = 0
	pK = m.T0[dq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	pL = Fn8223(m, pK, 2)
	a = m.M
	if !(gW <= pL) {
		ak = c
		N = gW
		aD = aF
		al = d
		am = g
		O = 0
		P = aG
		Q = D
		goto e
	}
	gX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gX {
		cg = aG
		goto V
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gY
	if gY != 0 {
		cg = aG
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cg = aG
	goto V
em:
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[38])))
	J = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, c, pT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = J
	dr = 1261
	if J == 0 {
		e = aV
		f = dr
		goto a
	}
	pU = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[39])))
	pV = m.G5
	if bu != pV {
		goto ex
	}
	pW = m.G5
	if J != pW {
		goto t
	}
	bv = 1
u:
	ha = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ha {
		goto bo
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hb
	if hb != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bo:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hc
	if bv == hc {
		goto ey
	}
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	p6 = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	du = p6
ez:
	aH = *(*int32)(unsafe.Add(a, uint32(du)))
	if aH == 0 {
		goto eA
	}
	p7 = m.G5
	if aH != p7 {
		goto eB
	}
eA:
	hd = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if hd != 0 {
		du = hd
		goto ez
	}
	dv = 0
	aI = dv
	w = dv
	x = dv
eC:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hg
	hh = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[28])))
	dx = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[40])))
	qa = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, p9, dx, qa)
	a = m.M
	if bw == hg {
		goto eD
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hi {
		X = bw
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hi + 1
	X = bw
bp:
	qe = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qf = m.G43
	if qe == qf {
		goto eE
	}
	hp = 0
	bx = X
	hq = -2147483647
	hr = aE
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hp
	qg = Fn7958(m, bx, hr, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = qg
	ci = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ci == 0 {
		goto aj
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hs {
		goto aj
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ht
	if ht != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hu {
		goto bq
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hv
	if hv != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bq:
	s = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if s != 0 {
		goto eG
	}
	kQ = c
	kR = 1264
	kS = g
	goto bd
eH:
	p5 = m.Env.PyUnicode_Equal(m, J, bu)
	a = m.M
	bv = base.B2i32(p5 != 0)
	goto u
t:
	W = m.Env.PyObject_RichCompare(m, J, bu, int32(2))
	a = m.M
	if W == 0 {
		e = aV
		f = dr
		goto a
	}
	p0 = m.G31
	if W == p0 {
		goto br
	}
	p1 = m.G30
	if W == p1 {
		goto br
	}
	p2 = m.G5
	if W != p2 {
		goto eI
	}
br:
	p3 = m.G31
	dt = base.B2i32(W == p3)
eJ:
	g7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g7 {
		goto bs
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g8
	if g8 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bs:
	g9 = 0
	if g9 <= dt {
		bv = dt
		goto u
	}
	m5 = 0
	m6 = dr
	m7 = g9
	goto aR
ex:
	ds = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pX = m.G35
	if ds == pX {
		goto t
	}
	pY = m.G36
	if ds != pY {
		goto eK
	}
	if J != bu {
		goto t
	}
	bv = 1
	goto u
eK:
	pZ = m.G17
	if ds != pZ {
		goto t
	}
	if J != bu {
		goto eH
	}
	bv = 1
	goto u
eI:
	p4 = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	dt = p4
	goto eJ
ey:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = i1
	i2 = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[28])))
	dQ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[41])))
	ru = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, rt, dQ, ru)
	a = m.M
	if bG == i1 {
		goto eL
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < i3 {
		ac = bG
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = i3 + 1
	ac = bG
bt:
	ry = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	rz = m.G43
	if ry == rz {
		goto eM
	}
	ja = -2147483647
	jb = 0
	jc = aE
	bH = ac
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jb
	rA = Fn7958(m, bH, jc, ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = rA
	cq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cq == 0 {
		goto ak
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jd {
		goto ak
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = je
	if je != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	jf = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jf {
		goto bu
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jg
	if jg != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bu:
	cr = 0
	aY = 1278
	t = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if t == cr {
		e = cr
		f = aY
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	rB = m.G21
	if jh == rB {
		goto eO
	}
	rC = m.G20
	if jh != rC {
		goto eP
	}
	ji = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ji != 2 {
		bI = ji
		goto bv
	}
	jj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < jk {
		jl = jj
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = jk + 1
	rD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	jl = rD
eQ:
	dT = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jm {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = jm + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dT
	bJ = dS
bw:
	js = *(*int32)(unsafe.Add(a, uint32(t)))
	if js <= 1073741823 {
		goto eS
	}
	bK = b + 280
	bL = bJ
v:
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = jK
	if g == jK {
		goto al
	}
	jL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jL {
		goto al
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jM
	if jM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	rS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	jN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jN {
		goto bx
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jO
	if jO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	u = rS
	j = bL
	goto d
eB:
	he = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < he {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = he + 1
eT:
	dw = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hf {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hf + 1
eU:
	p8 = m.Env.PyException_GetTraceback(m, aH)
	a = m.M
	aI = aH
	w = dw
	x = p8
	goto eC
eD:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto eV
	}
	qb = m.G11
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = m.Env.PyErr_GivenExceptionMatches(m, hj, qc)
	a = m.M
	if qd == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eV:
	hk = Fn7969(m, dx)
	a = m.M
	if hk == 0 {
		goto ac
	}
	X = hk
	goto bp
eE:
	ch = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ch
	dy = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hl {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hl + 1
eW:
	hm = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hm {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = hm + 1
eX:
	hn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hn {
		goto by
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ho
	if ho != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
by:
	hp = ch
	bx = dy
	hq = 2
	hr = b + 264
	goto eF
eG:
	hw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	qh = m.G21
	if hw == qh {
		goto eY
	}
	qi = m.G20
	if hw != qi {
		goto eZ
	}
	hx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if hx != 2 {
		by = hx
		goto bz
	}
	hy = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hz {
		hA = hy
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hz + 1
	qj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hA = qj
e0:
	dA = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hB {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = hB + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dA
	dC = dz
bA:
	hI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hI {
		goto bB
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hJ
	if hJ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	h = dC
am:
	if g == 0 {
		goto an
	}
	hU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hU {
		goto an
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hV
	if hV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	i = *(*int32)(unsafe.Add(a, uint32(b)+280))
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hW {
		goto bC
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hX
	if hX != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bC:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hY
	qv = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[35])))
	qw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(qw)+72))
	if h0 == hY {
		goto e2
	}
	qx = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, d, hZ)
	a = m.M
	y = qx
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = y
	if y != 0 {
		goto e4
	}
	kQ = i
	kR = 1265
	kS = h
	goto bd
eZ:
	hK = 1264
	E = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if E != 0 {
		goto e5
	}
	hL = 0
	at = hL
	au = c
	av = hK
	aw = g
	ax = hL
	goto j
e6:
	cj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hG {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hG + 1
e7:
	dB = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dB
	hH = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < hH {
		dC = cj
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = hH + 1
	dC = cj
	goto bA
bz:
	if by < 3 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	qk = m.G1
	ql = m.G25
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = m.Env.PyErr_Format(m, qm, qk+98363, b+208)
	a = m.M
	goto ac
eY:
	hC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if hC == 2 {
		goto e6
	}
	by = hC
	goto bz
e8:
	hD = 0
	if by < hD {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = by
	hE = m.G1
	if by == 1 {
		goto fa
	}
	hF = 24710
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hE + hF
	qo = m.G25
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.Env.PyErr_Format(m, qp, hE+49421, b+224)
	a = m.M
e9:
	at = 0
	au = c
	av = 1264
	aw = g
	ax = hD
	goto j
fa:
	hF = 98896
	goto fb
e5:
	hM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hM {
		goto bD
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hN
	if hN != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bD:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dD
	qr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(qr)+112))
	aW = m.T0[dE].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if aW == dD {
		hP = dD
		goto fc
	}
	hO = m.T0[dE].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hO
	if hO != 0 {
		goto fd
	}
	hP = 1
fc:
	hQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hQ {
		goto bE
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hR
	if hR != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bE:
	dF = 0
	qs = Fn8220(m)
	a = m.M
	if qs == dF {
		goto dZ
	}
	ed = dF
	goto ad
fd:
	qt = m.T0[dE].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	qu = Fn8223(m, qt, 2)
	a = m.M
	if qu < 0 {
		ed = E
		goto ad
	}
	hS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hS {
		h = aW
		goto am
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hT
	if hT != 0 {
		h = aW
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	h = aW
	goto am
e2:
	qy = m.Env.PyObject_GetAttr(m, d, hZ)
	a = m.M
	y = qy
	goto e3
e4:
	h1 = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[28])))
	dG = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[29])))
	qA = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, qz, dG, qA)
	a = m.M
	if bz == 0 {
		goto fe
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h2 {
		Y = bz
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = h2 + 1
	Y = bz
bF:
	qE = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[36])))
	qF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(qF)+72))
	if h6 == 0 {
		goto ff
	}
	qG = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, Y, h5)
	a = m.M
	R = qG
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = R
	h7 = 1265
	if R != 0 {
		goto fh
	}
	ea = Y
	eb = h7
	ec = 0
	goto ae
fe:
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 == 0 {
		goto fi
	}
	qB = m.G11
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = m.Env.PyErr_GivenExceptionMatches(m, h3, qC)
	a = m.M
	if qD == 0 {
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fi:
	h4 = Fn7969(m, dG)
	a = m.M
	if h4 == 0 {
		goto be
	}
	Y = h4
	goto bF
ff:
	qH = m.Env.PyObject_GetAttr(m, Y, h5)
	a = m.M
	R = qH
	goto fg
fh:
	h8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h8 {
		goto bG
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h9
	if h9 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bG:
	qI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	qJ = m.G43
	if qI == qJ {
		goto fj
	}
	ie = -2147483647
	bA = R
	aX = 0
	ig = aE
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aX
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = qL
	S = Fn7958(m, bA, ig, ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = S
	if aX == 0 {
		goto ao
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ih {
		goto ao
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ii
	if ii != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ao:
	ij = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ij {
		goto bH
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ik
	if ik != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bH:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dI
	if S == dI {
		d9 = dI
		goto af
	}
	qM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	qN = m.G20
	if qM != qN {
		goto fl
	}
	il = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if il <= cl {
		goto bI
	}
	if cl <= il>>1 {
		goto bI
	}
	im = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < im {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = im + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cl + 1
	qO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(qO+cl<<2))) = S
w:
	iq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iq {
		goto bJ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ir
	if ir != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < is {
		goto bK
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = it
	if it != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bK:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = iu
	if w == iu {
		goto ap
	}
	iv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iv {
		goto ap
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iw
	if iw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	if aI == 0 {
		goto aq
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ix {
		goto aq
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iy
	if iy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	if x == 0 {
		goto ar
	}
	iz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iz {
		goto ar
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iA
	if iA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	Z = 0
	iB = m.Env.PyObject_Size(m, d)
	a = m.M
	if iB != -1 {
		goto fn
	}
	z = i
	A = Z
	B = 1272
	C = h
	goto b
fj:
	ck = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ia {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = ia + 1
fo:
	ib = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ib {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ib + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ck
	ic = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ic {
		goto bL
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = id
	if id != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bL:
	ie = 2
	bA = ck
	aX = dH
	ig = b + 264
	goto fk
fl:
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = y
	dJ = 0
	cm = m.Env.PyObject_VectorcallMethod(m, qR, b+264, int32(-2147483646), dJ)
	a = m.M
	if cm == dJ {
		d9 = dJ
		goto af
	}
	io = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < io {
		goto w
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ip
	if ip != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto w
bI:
	in = 0
	qP = m.Env.PyList_Append(m, y, S)
	a = m.M
	if qP < in {
		d9 = in
		goto af
	}
	goto w
fn:
	if iB < 2 {
		u = i
		j = h
		goto d
	}
	ap = Fn8133(m, d, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ap
	cn = 1273
	if ap == 0 {
		z = i
		A = Z
		B = cn
		C = h
		goto b
	}
	qS = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[44])))
	qT = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(qT)+72))
	if iD == 0 {
		goto fq
	}
	qU = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, ap, iC)
	a = m.M
	F = qU
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = F
	if F == 0 {
		z = i
		A = Z
		B = cn
		C = h
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iE {
		goto bM
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iF
	if iF != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	qW = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[45])))
	qX = m.G5
	if bB != qX {
		goto fs
	}
	qY = m.G5
	if F != qY {
		goto x
	}
	bC = 1
y:
	iJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iJ {
		goto bN
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iK
	if iK != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bN:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = iL
	if bC == iL {
		u = i
		j = h
		goto d
	}
	aq = Fn8133(m, d, -2, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aq
	co = 1274
	if aq == 0 {
		z = i
		A = Z
		B = co
		C = h
		goto b
	}
	q8 = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[44])))
	q9 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(q9)+72))
	if iN == 0 {
		goto ft
	}
	ra = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, aq, iM)
	a = m.M
	G = ra
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = G
	if G == 0 {
		z = i
		A = Z
		B = co
		C = h
		goto b
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iO {
		goto bO
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iP
	if iP != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	rc = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[46])))
	rd = m.G5
	if bD != rd {
		goto fv
	}
	re = m.G5
	if G != re {
		goto z
	}
	bE = 1
A:
	iT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iT {
		goto bP
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iU
	if iU != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bP:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = iV
	if bE == iV {
		u = i
		j = h
		goto d
	}
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = iW
	iX = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[28])))
	dO = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[47])))
	rp = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, ro, dO, rp)
	a = m.M
	if bF == iW {
		goto fw
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iY {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iY + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bF
	as = bF
	goto bg
fq:
	qV = m.Env.PyObject_GetAttr(m, ap, iC)
	a = m.M
	F = qV
	goto fr
fy:
	q7 = m.Env.PyUnicode_Equal(m, F, bB)
	a = m.M
	bC = base.B2i32(q7 != 0)
	goto y
x:
	aa = m.Env.PyObject_RichCompare(m, F, bB, int32(2))
	a = m.M
	if aa == 0 {
		z = i
		A = Z
		B = cn
		C = h
		goto b
	}
	q2 = m.G31
	if aa == q2 {
		goto bQ
	}
	q3 = m.G30
	if aa == q3 {
		goto bQ
	}
	q4 = m.G5
	if aa != q4 {
		goto fz
	}
bQ:
	q5 = m.G31
	dL = base.B2i32(aa == q5)
fA:
	iG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iG {
		goto bR
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iH
	if iH != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bR:
	iI = 0
	if iI <= dL {
		bC = dL
		goto y
	}
	kN = cn
	kO = iI
	goto bf
fs:
	dK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	qZ = m.G35
	if dK == qZ {
		goto x
	}
	q0 = m.G36
	if dK != q0 {
		goto fB
	}
	if F != bB {
		goto x
	}
	bC = 1
	goto y
fB:
	q1 = m.G17
	if dK != q1 {
		goto x
	}
	if F != bB {
		goto fy
	}
	bC = 1
	goto y
fz:
	q6 = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	dL = q6
	goto fA
ft:
	rb = m.Env.PyObject_GetAttr(m, aq, iM)
	a = m.M
	G = rb
	goto fu
fC:
	rn = m.Env.PyUnicode_Equal(m, G, bD)
	a = m.M
	bE = base.B2i32(rn != 0)
	goto A
z:
	ab = m.Env.PyObject_RichCompare(m, G, bD, int32(2))
	a = m.M
	if ab == 0 {
		z = i
		A = Z
		B = co
		C = h
		goto b
	}
	ri = m.G31
	if ab == ri {
		goto bS
	}
	rj = m.G30
	if ab == rj {
		goto bS
	}
	rk = m.G5
	if ab != rk {
		goto fD
	}
bS:
	rl = m.G31
	dN = base.B2i32(ab == rl)
fE:
	iQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iQ {
		goto bT
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iR
	if iR != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bT:
	iS = 0
	if dN < iS {
		kN = co
		kO = iS
		goto bf
	}
	bE = dN
	goto A
fv:
	dM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	rf = m.G35
	if dM == rf {
		goto z
	}
	rg = m.G36
	if dM != rg {
		goto fF
	}
	if G != bD {
		goto z
	}
	bE = 1
	goto A
fF:
	rh = m.G17
	if dM != rh {
		goto z
	}
	if G != bD {
		goto fC
	}
	bE = 1
	goto A
fD:
	rm = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	dN = rm
	goto fE
fw:
	iZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iZ == 0 {
		goto bU
	}
	rq = m.G11
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = m.Env.PyErr_GivenExceptionMatches(m, iZ, rr)
	a = m.M
	if rs != 0 {
		goto fG
	}
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = i0
	z = i
	A = i0
	B = 1275
	C = h
	goto b
bU:
	dP = Fn7969(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dP
	if dP != 0 {
		as = dP
		goto bg
	}
	z = i
	A = Z
	B = 1275
	C = h
	goto b
fG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bU
eL:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto fH
	}
	rv = m.G11
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_GivenExceptionMatches(m, i4, rw)
	a = m.M
	if rx == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fH:
	i5 = Fn7969(m, dQ)
	a = m.M
	if i5 == 0 {
		goto bh
	}
	ac = i5
	goto bt
eM:
	cp = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cp
	dR = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < i6 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = i6 + 1
fI:
	i7 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < i7 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = i7 + 1
fJ:
	i8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i8 {
		goto bV
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = i9
	if i9 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bV:
	ja = 2
	jb = cp
	jc = b + 264
	bH = dR
	goto eN
bW:
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
	bK = jH
	bL = jJ
	goto v
eS:
	jF = js + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jF
	jG = b + 280
	if jF != 0 {
		bK = jG
		bL = bJ
		goto v
	}
	jH = jG
	jI = t
	jJ = bJ
	goto bW
eP:
	H = m.Env.PyObject_GetIter(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = H
	if H == 0 {
		e = cr
		f = aY
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jt {
		goto bX
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ju
	if ju != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bX:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dW
	rL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(rL)+112))
	aZ = m.T0[dX].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if aZ == dW {
		jw = dW
		goto fK
	}
	jv = m.T0[dX].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = jv
	if jv != 0 {
		goto fL
	}
	jw = 1
fK:
	jx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jx {
		goto bY
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jy
	if jy != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bY:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ct
	rM = Fn8220(m)
	a = m.M
	if rM == ct {
		goto fM
	}
	d7 = ct
	goto ag
fN:
	cs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jq {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = jq + 1
fO:
	dV = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dV
	jr = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < jr {
		bJ = cs
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = jr + 1
	bJ = cs
	goto bw
bv:
	if bI < 3 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	rE = m.G1
	rF = m.G25
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = m.Env.PyErr_Format(m, rG, rE+98363, b+112)
	a = m.M
	e = cr
	f = aY
	goto a
eO:
	jn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if jn == 2 {
		goto fN
	}
	bI = jn
	goto bv
fP:
	dU = 0
	if bI < dU {
		e = dU
		f = aY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	jo = m.G1
	if bI == 1 {
		goto fQ
	}
	jp = 24710
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jo + jp
	rI = m.G25
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.Env.PyErr_Format(m, rJ, jo+49421, b+128)
	a = m.M
	e = dU
	f = aY
	goto a
fQ:
	jp = 98896
	goto fR
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jw
	jD = m.G1
	if aZ != 0 {
		goto fS
	}
	jE = 24710
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jD + jE
	rP = m.G25
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = m.Env.PyErr_Format(m, rQ, jD+49421, b+144)
	a = m.M
	d7 = ct
	goto ag
fL:
	jz = 0
	rN = m.T0[dX].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	rO = Fn8223(m, rN, 2)
	a = m.M
	if rO < jz {
		d7 = jz
		goto ag
	}
	jA = *(*int32)(unsafe.Add(a, uint32(H)))
	if !(jA <= 1073741823) {
		bK = b + 284
		bL = aZ
		goto v
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jB
	jC = b + 284
	if jB == 0 {
		jH = jC
		jI = H
		jJ = aZ
		goto bW
	}
	bK = jC
	bL = aZ
	goto v
fS:
	jE = 98896
	goto fT
d5:
	jP = 0
	jQ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if jP <= jQ {
		jV = jQ
		goto bi
	}
	e = jP
	f = 1280
	goto a
d3:
	jS = 98896
	goto d4
d0:
	jU = 98896
	goto d1
dP:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+56))
	if kr == 0 {
		goto fU
	}
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+4))
	if ks != 0 {
		goto fV
	}
fU:
	sp = *(*int32)(unsafe.Add(a, uint32(kq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = sp
	sq = m.G1
	sr = m.G10
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = m.Env.PyErr_Format(m, ss, sq+67404, b+32)
	a = m.M
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = kt
	e = kt
	f = 1284
	goto a
dQ:
	r3 = m.Env.PyObject_GetAttr(m, d, jW)
	a = m.M
	dY = r3
	goto dR
dS:
	j0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j0 == 0 {
		goto fW
	}
	r6 = m.G11
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	r8 = m.Env.PyErr_GivenExceptionMatches(m, j0, r7)
	a = m.M
	if r8 == 0 {
		m3 = aJ
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fW:
	d0 = Fn7969(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d0
	if d0 == 0 {
		e = cu
		f = aJ
		goto a
	}
	aK = d0
	goto dU
dV:
	sc = m.Env.PyObject_GetAttr(m, aK, j1)
	a = m.M
	ad = sc
	goto dW
dX:
	bN = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < j6 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = j6 + 1
fX:
	j7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < j7 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = j7 + 1
fY:
	d1 = 2
	d2 = b + 264
	j8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < j8 {
		ar = bO
		aL = bN
		cv = d2
		cw = d1
		goto ah
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = j9
	if j9 != 0 {
		ar = bO
		aL = bN
		cv = d2
		cw = d1
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ar = bO
	aL = bN
	cv = d2
	cw = d1
	goto ah
dY:
	T = *(*int32)(unsafe.Add(a, uint32(b)+280))
	si = *(*int32)(unsafe.Add(a, uint32(T)+4))
	sj = m.G20
	if si != sj {
		goto fZ
	}
	ke = *(*int32)(unsafe.Add(a, uint32(T)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if ke <= cx {
		goto bZ
	}
	if cx <= ke>>1 {
		goto bZ
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kf {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = kf + 1
f0:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cx + 1
	sk = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(sk+cx<<2))) = ae
B:
	kj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kj {
		goto b0
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kk
	if kk != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b0:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < km {
		goto b1
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kn
	if kn != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
b1:
	cz = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cz
	if cz != 0 {
		goto f1
	}
	e = kl
	f = 1283
	goto a
fZ:
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = T
	d3 = 0
	cy = m.Env.PyObject_VectorcallMethod(m, sn, b+264, int32(-2147483646), d3)
	a = m.M
	if cy == d3 {
		e = d3
		f = aJ
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kh {
		goto B
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ki
	if ki != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	goto B
bZ:
	kg = 0
	sl = m.Env.PyList_Append(m, T, ae)
	a = m.M
	if sl < kg {
		e = kg
		f = aJ
		goto a
	}
	goto B
f1:
	ko = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ko {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ko + 1
f2:
	*(*int32)(unsafe.Add(a, uint32(cz)+16)) = d
	kp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kp {
		d4 = cz
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kp + 1
	so = *(*int32)(unsafe.Add(a, uint32(b)+276))
	d4 = so
f3:
	*(*int32)(unsafe.Add(a, uint32(d4)+20)) = c
	eA = b + 276
	eB = c
	eC = d4
	eD = g
	goto T
fV:
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[32])))
	d5 = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, c, sv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d5
	d6 = 0
	ku = 1284
	if d5 == d6 {
		e = d6
		f = ku
		goto a
	}
	bP = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bP
	if bP == 0 {
		e = d6
		f = ku
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kv {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kv + 1
f4:
	*(*int32)(unsafe.Add(a, uint32(bP)+20)) = d5
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	eA = b + 280
	eB = c
	eC = bP
	eD = g
	goto T
dO:
	sw = *(*int32)(unsafe.Add(a, uint32(as)+4))
	sx = m.G43
	if sw == sx {
		goto f5
	}
	a0 = 0
	bR = as
	kB = -2147483646
	kC = aE
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = a0
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sz
	a1 = Fn7958(m, bR, kC, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a1
	if a0 == 0 {
		goto as
	}
	kD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kD {
		goto as
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kE
	if kE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kF {
		goto b2
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kG
	if kG != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
b2:
	kH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kH {
		goto b3
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kI
	if kI != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
b3:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d8
	kJ = 1275
	if a1 == d8 {
		z = i
		A = d8
		B = kJ
		C = h
		goto b
	}
	kK = 0
	sA = Fn8201(m, d, -1, a1, 1)
	a = m.M
	if sA < kK {
		z = i
		A = kK
		B = kJ
		C = h
		goto b
	}
	kL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kL {
		goto b4
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kM
	if kM != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	u = i
	j = h
	goto d
f5:
	cA = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(as)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kx {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = kx + 1
f7:
	ky = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ky {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = ky + 1
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cB
	kz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kz {
		goto b5
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kA
	if kA != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b5:
	a0 = cA
	bR = cB
	kB = 3
	kC = b + 264
	goto f6
dJ:
	a3 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a3
	k8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < k8 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = k8 + 1
f9:
	a4 = *(*int32)(unsafe.Add(a, uint32(az)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a4
	if a4 == 0 {
		ah = 0
		k = a3
		goto aa
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < k9 {
		ah = a4
		k = a3
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = k9 + 1
	ah = a4
	k = a3
	goto aa
dK:
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto ga
	}
	sD = m.G11
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_GivenExceptionMatches(m, lc, sE)
	a = m.M
	if sF == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ga:
	ld = Fn7969(m, ef)
	a = m.M
	if ld == 0 {
		goto aV
	}
	ai = ld
	goto bc
dL:
	sJ = m.Env.PyObject_GetAttr(m, ai, le)
	a = m.M
	p = sJ
	goto dM
dN:
	lh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lh {
		goto b6
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = li
	if li != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
b6:
	if k == p {
		cG = 1
		goto at
	}
	sK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+84))
	if -1 < sL {
		goto au
	}
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if sM&64 == 0 {
		goto au
	}
	sN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(sN)+84))
	if -1 < lj {
		goto b7
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if sO&64 == 0 {
		goto b7
	}
	lk = 1
	if k == p {
		bT = lk
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if eg == 0 {
		goto gb
	}
	ll = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	if 1 <= ll {
		goto gc
	}
	lp = 0
gd:
	cG = lp
at:
	lx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lx {
		goto b8
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ly
	if ly != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b8:
	if az == 0 {
		goto b9
	}
	sX = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if sX == ah {
		goto b9
	}
	sY = m.Env.PyException_SetTraceback(m, az, ah)
	a = m.M
b9:
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = az
	if cH == 0 {
		goto av
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < lz {
		goto av
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = lA
	if lA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
av:
	if k == 0 {
		goto aw
	}
	lB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lB {
		goto aw
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lC
	if lC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	if ah == 0 {
		goto ax
	}
	lD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < lD {
		goto ax
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = lE
	if lE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a6
	if cG == a6 {
		mT = a6
		mU = a2
		goto aW
	}
	cI = m.G1
	Fn7966(m, cI+52917, a2, cI+1698)
	a = m.M
	Fn8126(m, ao, b+276, b+284, b+280)
	a = m.M
	sZ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[28])))
	er = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[41])))
	s0 = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, sZ, er, s0)
	a = m.M
	if bV == 0 {
		goto ge
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lF {
		aj = bV
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = lF + 1
	aj = bV
ca:
	s4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	s5 = m.G43
	if s4 == s5 {
		goto gf
	}
	bW = aj
	a7 = 0
	lM = -2147483647
	lN = aE
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = a7
	q = Fn7958(m, bW, lN, lM)
	a = m.M
	if a7 == 0 {
		goto ay
	}
	lO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lO {
		goto ay
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lP
	if lP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ay:
	lQ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < lQ {
		goto cb
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lR
	if lR != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cb:
	cJ = 0
	bX = 1269
	if q == cJ {
		mT = cJ
		mU = bX
		goto aW
	}
	lS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s6 = m.G21
	if lS == s6 {
		goto gh
	}
	s7 = m.G20
	if lS != s7 {
		goto gi
	}
	lT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lT != 2 {
		bY = lT
		goto cc
	}
	lU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lV {
		lW = lU
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = lV + 1
	s8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	lW = s8
gj:
	eu = *(*int32)(unsafe.Add(a, uint32(lW)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(eu)))
	if lX <= 1073741823 {
		ex = eu
		l4 = lX
		l5 = cK
		goto cd
	}
	bZ = eu
	b0 = cK
ce:
	l6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < l6 {
		aB = bZ
		aC = b0
		goto C
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = l7
	if l7 == 0 {
		me = bZ
		mf = q
		mg = b0
		goto cf
	}
	aB = bZ
	aC = b0
C:
	if ag == 0 {
		goto az
	}
	mh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mh {
		goto az
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mi
	if mi != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	mj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mj {
		goto cg
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mk
	if mk != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cg:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cN == 0 {
		goto aA
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ml {
		goto aA
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = mm
	if mm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aA:
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mn
	cO = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cO == mn {
		goto aB
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mo {
		goto aB
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = mp
	if mp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aB:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = mq
	cP = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cP == mq {
		goto aC
	}
	mr = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mr {
		goto aC
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ms
	if ms != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aC:
	mt = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	cQ = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = aI
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = mu
	if cQ == mu {
		goto aD
	}
	mv = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < mv {
		goto aD
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = mw
	if mw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aD:
	if w == 0 {
		goto aE
	}
	mx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mx {
		goto aE
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = my
	if my != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aE:
	if x == 0 {
		u = aB
		j = aC
		goto d
	}
	mz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mz {
		u = aB
		j = aC
		goto d
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mA
	if mA != 0 {
		u = aB
		j = aC
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	u = aB
	j = aC
	goto d
au:
	sW = m.Env.PyErr_GivenExceptionMatches(m, k, p)
	a = m.M
	cG = sW
	goto at
b7:
	if lj&67108864 == 0 {
		goto au
	}
	ek = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= ek {
		goto gk
	}
	eq = 0
ch:
	cG = eq
	goto at
k:
	lp = bT
	goto gd
gb:
	ej = k
gl:
	if ej == 0 {
		goto gm
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ej)+128))
	if lo != p {
		ej = lo
		goto gl
	}
	bT = lk
	goto k
gc:
	eh = eg + 16
	ei = ll + -1
gn:
	lm = *(*int32)(unsafe.Add(a, uint32(eh)))
	ln = base.B2i32(lm == p)
	if lm == p {
		bT = ln
		goto k
	}
	if ei != 0 {
		eh = eh + 4
		ei = ei + -1
		goto gn
	}
	bT = ln
	goto k
gm:
	sP = m.G14
	bT = base.B2i32(p == sP)
	goto k
gk:
	el = p + 16
	lq = ek
gp:
	sQ = *(*int32)(unsafe.Add(a, uint32(el)))
	if k == sQ {
		goto gq
	}
	lr = lq + -1
	if lr != 0 {
		el = el + 4
		lq = lr
		goto gp
	}
	em = 0
gr:
	a5 = *(*int32)(unsafe.Add(a, uint32(p+16+em<<2)))
	sR = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+84))
	if -1 < sS {
		goto l
	}
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+87)))
	if sT&64 == 0 {
		goto l
	}
	cF = 1
	if k == a5 {
		bU = cF
		goto m
	}
	en = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if en == 0 {
		goto gs
	}
	ls = *(*int32)(unsafe.Add(a, uint32(en)+8))
	if ls < 1 {
		goto l
	}
	eo = en + 16
	lt = ls
gt:
	sU = *(*int32)(unsafe.Add(a, uint32(eo)))
	if sU == a5 {
		bU = cF
		goto m
	}
	lu = lt + -1
	if lu == 0 {
		goto l
	}
	eo = eo + 4
	lt = lu
	goto gt
gq:
	eq = 1
	goto ch
m:
	eq = bU
	goto ch
gu:
	bU = 0
	goto m
l:
	lw = em + 1
	if lw != ek {
		em = lw
		goto gr
	}
	goto gu
gs:
	ep = k
gv:
	if ep == 0 {
		goto gw
	}
	lv = *(*int32)(unsafe.Add(a, uint32(ep)+128))
	if lv != a5 {
		ep = lv
		goto gv
	}
	bU = cF
	goto m
gw:
	sV = m.G14
	if a5 == sV {
		bU = cF
		goto m
	}
	goto l
ge:
	lG = m.Env.PyErr_Occurred(m)
	a = m.M
	if lG == 0 {
		goto gx
	}
	s1 = m.G11
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = m.Env.PyErr_GivenExceptionMatches(m, lG, s2)
	a = m.M
	if s3 == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gx:
	lH = Fn7969(m, er)
	a = m.M
	if lH == 0 {
		goto aX
	}
	aj = lH
	goto ca
gf:
	es = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	et = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	lI = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < lI {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = lI + 1
gy:
	lJ = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < lJ {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = lJ + 1
gz:
	lK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lK {
		goto ci
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lL
	if lL != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ci:
	bW = es
	a7 = et
	lM = 2
	lN = b + 264
	goto gg
cf:
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
	aB = me
	aC = mg
	goto C
gA:
	l9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < l9 {
		goto cj
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ma
	if ma != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cj:
	tg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(tg)+112))
	aA = m.T0[ey].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if aA != 0 {
		goto gB
	}
	mN = 0
	goto aY
D:
	l8 = 0
	eG = cM
	eH = bX
	eI = l8
	eJ = q
	eK = l8
	goto P
gi:
	I = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if I != 0 {
		goto gA
	}
	cM = cJ
	goto D
cd:
	*(*int32)(unsafe.Add(a, uint32(ex))) = l4 + 1
	bZ = ex
	b0 = l5
	goto ce
gC:
	cL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	l2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < l2 {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = l2 + 1
gD:
	ew = *(*int32)(unsafe.Add(a, uint32(q)+20))
	l3 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741824 <= l3 {
		bZ = ew
		b0 = cL
		goto ce
	}
	ex = ew
	l4 = l3
	l5 = cL
	goto cd
cc:
	if bY < 3 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	s9 = m.G1
	ta = m.G25
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_Format(m, tb, s9+98363, b+160)
	a = m.M
	cM = cJ
	goto D
gh:
	lY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lY == 2 {
		goto gC
	}
	bY = lY
	goto cc
gE:
	ev = 0
	if bY < ev {
		cM = ev
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bY
	lZ = m.G1
	if bY == 1 {
		goto gF
	}
	l1 = 24710
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lZ + l1
	td = m.G25
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	tf = m.Env.PyErr_Format(m, te, lZ+49421, b+176)
	a = m.M
	cM = ev
	goto D
gF:
	l1 = 98896
	goto gG
gB:
	b1 = m.T0[ey].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if b1 == 0 {
		mN = 1
		goto aY
	}
	mb = 0
	th = m.T0[ey].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	ti = Fn8223(m, th, 2)
	a = m.M
	if !(mb <= ti) {
		eG = I
		eH = bX
		eI = b1
		eJ = mb
		eK = aA
		goto P
	}
	mc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mc {
		aB = b1
		aC = aA
		goto C
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = md
	if md != 0 {
		aB = b1
		aC = aA
		goto C
	}
	me = b1
	mf = I
	mg = aA
	goto cf
ck:
	z = u
	A = mG
	B = 1279
	C = j
	goto b
ds:
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	ez = 0
	cS = m.Env.PyObject_VectorcallMethod(m, to, b+264, int32(-2147483646), ez)
	a = m.M
	if cS == ez {
		mG = ez
		goto ck
	}
	mE = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < mE {
		c = u
		g = j
		goto p
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = mF
	if mF != 0 {
		c = u
		g = j
		goto p
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	goto du
bb:
	mD = 0
	tm = m.Env.PyList_Append(m, d, j)
	a = m.M
	if mD <= tm {
		c = u
		g = j
		goto p
	}
	mG = mD
	goto ck
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mN
	mQ = m.G1
	if aA != 0 {
		goto gH
	}
	mR = 24710
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mQ + mR
	tq = m.G25
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = m.Env.PyErr_Format(m, tr, mQ+49421, b+192)
	a = m.M
	a8 = eE
	a9 = bX
	ba = 0
	bb = aA
	goto f
gH:
	mR = 98896
	goto gI
cB:
	tw = m.Env.PyObject_GetAttr(m, aM, nc)
	a = m.M
	U = tw
	goto cC
cD:
	ne = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ne {
		goto cl
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nf
	if nf != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cl:
	tx = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aN
	ng = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ng {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ng + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l0
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aN
	nh = 0
	b2 = m.Env.PyObject_VectorcallMethod(m, tz, b+264, int32(-2147483646), nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b2
	ni = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ni {
		goto cm
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nj
	if nj != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cm:
	nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = nk
	if b2 == nk {
		goto gK
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	tA = m.G17
	if nl == tA {
		goto cn
	}
	tB = m.G5
	if b2 == tB {
		goto cn
	}
	nm = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(nl)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nm + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tC
	tD = m.G10
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = m.Env.PyErr_Format(m, tE, nm+24481, b)
	a = m.M
gK:
	nD = nh
	nE = 1253
	nF = 0
	nG = U
	goto cE
cn:
	tG = *(*int32)(unsafe.Add(a, uint32(U)+4))
	tH = m.G43
	if tG == tH {
		goto gL
	}
	bc = 0
	nr = b + 268
	ns = -2147483647
	b3 = U
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bc
	tI = Fn7958(m, b3, nr, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = tI
	if bc == 0 {
		goto aF
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nt {
		goto aF
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nu
	if nu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aF:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+280))
	nv = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < nv {
		goto co
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = nw
	if nw != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
co:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ny {
		goto cp
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = nz
	if nz != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cp:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if b4 == 0 {
		K = nx
		L = eL
		goto c
	}
	eP = 0
	Fn8001(m, b4, eP, eP)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < nA {
		goto cq
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = nB
	if nB != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	K = eP
	L = eL
	goto c
gL:
	eM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	nn = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < nn {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = nn + 1
gN:
	no = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < no {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = no + 1
gO:
	np = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < np {
		goto cr
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = nq
	if nq != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cr:
	bc = eN
	nr = b + 264
	ns = 2
	b3 = eM
	goto gM
}
func Fn8291(m *base.Module, l0 int32) int32 {
	a := m.M
	var fU, oS, b, fV, fW, fX, oT, dG, oU, a4, fY, fZ, oV, oW, oX, f0 int32
	var dH, f1, f2, f3, am, oY, oZ, aA, dI, f4, f5, dJ, dK, f6, f7, cc int32
	var cd, W, f8, o0, c, f9, ga, ce, dL, gb, gc, gd, o1, ge, o2, o3 int32
	var o4, o5, o6, gf, gg, o7, gh, o8, cf, o9, X, gi, pa, dM, pb, a5 int32
	var gj, gk, gl, gm, pc, pd, pe, pf, dN, pg, gn, gp, gq, ph, gr, gs int32
	var dO, gt, gu, pi, gv, pj, dP, pk, a6, gw, gx, pl, pm, pn, gy, po int32
	var dQ, pp, Y, pq, pr, cg, dR, gz, gA, gB, gC, gD, aB, a7, gE, ps int32
	var gF, gG, gH, gI, a8, L, an, pt, gJ, pu, pv, gK, gL, a9, gM, pw int32
	var gN, dS, gO, gP, ba, px, py, pz, pA, pB, dT, pC, gQ, gR, pD, pE int32
	var pF, pG, bb, gS, dU, gT, gU, gV, dV, bc, bd, dW, gW, C, pH, dX int32
	var gX, gY, dY, pI, dZ, aC, be, gZ, g0, g1, ch, pJ, pK, g2, pL, pM int32
	var pN, g3, g4, g5, g6, g7, pO, pP, pQ, pR, g8, g9, ha, hb, hc, hd int32
	var bf, bg, bh, pS, he, pT, hf, pU, hg, hh, d, e, pV, pW, pX, pY int32
	var hi, hj, hk, pZ, p0, Z, ci, p1, hl, p2, hm, p3, p4, I, hn, ho int32
	var p5, cj, hp, d0, p6, p7, aa, hq, p8, p9, hr, qa, qb, qc, qd, qe int32
	var qf, ck, d1, hs, ht, hu, hv, d2, bi, hw, hx, qg, hy, hz, hA, hB int32
	var hC, hD, hE, d3, d4, hF, hG, cl, t, hH, qh, hI, hJ, qi, qj, d5 int32
	var qk, bj, d6, hK, hL, ql, hM, qm, qn, qo, qp, qq, hN, qr, hO, qs int32
	var bk, hP, qt, hQ, qu, aD, ab, hR, hS, hT, hU, qv, d7, qw, bl, hV int32
	var hW, qx, qy, qz, hX, d8, bm, ac, qA, d9, ao, qB, hY, ea, hZ, eb int32
	var h0, qC, ap, J, K, h1, h2, qD, ec, qE, bn, h3, h4, qF, qG, qH int32
	var ed, ad, qI, qJ, cm, cn, h5, h6, h7, h8, bo, h9, aE, ia, qK, ib int32
	var ic, id, ie, N, ig, qL, qM, ih, ii, co, ij, qN, ik, cp, il, im int32
	var bp, qO, qP, qQ, qR, in, io, qS, qT, qU, bq, ip, br, iq, ee, ef int32
	var eg, ir, is, A, eh, it, iu, ei, qV, ej, O, bs, iv, iw, ix, qW int32
	var iy, iz, qX, qY, qZ, q0, q1, cq, iA, aq, ar, iB, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, cr, iN, iO, cs, ct, iP, iQ, ae, cu int32
	var ek, iR, bt, iS, af, iT, q2, el, q3, bu, iU, iV, q4, q5, q6, iW int32
	var P, q7, iX, q8, iY, q9, ra, v, em, iZ, i0, G, rb, rc, rd, re int32
	var i1, rf, i2, en, i3, eo, ep, i4, i5, eq, i6, rg, bv, i7, er, es int32
	var i8, rh, i9, et, aF, ri, rj, rk, cv, eu, ja, ev, jb, rl, jc, ew int32
	var jd, rm, je, bw, ex, rn, cw, jf, jg, cx, ro, rp, cy, jh, ji, jj int32
	var jk, jl, jm, bx, cz, rq, ey, rr, by, jn, jo, rs, rt, ru, jp, Q int32
	var rv, rw, ez, eA, jq, jr, js, jt, bz, aG, ju, jv, w, jw, jx, jy int32
	var jz, eB, bA, jA, rx, ry, jB, jC, cA, jD, rz, jE, eC, jF, jG, bB int32
	var rA, rB, rC, rD, eD, jH, jI, rE, rF, rG, cB, jJ, eE, jK, jL, eF int32
	var jM, bC, bD, jN, jO, D, cC, jP, jQ, jR, rH, eG, ag, bE, jS, rI int32
	var rJ, jT, jU, jV, jW, jX, bF, bG, jY, jZ, rK, eH, rL, rM, j0, j1 int32
	var j2, j3, rN, j4, j5, rO, rP, rQ, j6, aH, aI, aJ, j7, cD, cE, cF int32
	var cG, cH, j8, cI, j9, ka, kb, kc, kd, ke, k, f, rR, rS, rT, kf int32
	var rU, kg, kh, ki, cJ, x, kj, rV, kk, kl, rW, rX, rY, bH, eI, km int32
	var kn, rZ, ko, r0, r1, r2, r3, r4, kp, r5, kq, r6, bI, kr, ks, r7 int32
	var kt, r8, aK, cK, ku, kv, cL, kw, r9, sa, ah, cM, sb, kx, sc, ky int32
	var sd, se, R, kz, kA, sf, sg, aL, bJ, kB, kC, eJ, eK, kD, kE, as int32
	var cN, cO, cP, sh, si, sj, sk, kF, kG, kH, eL, eM, kI, kJ, sl, eN int32
	var eO, eP, kK, sm, kL, sn, kM, kN, kO, kP, so, sp, sq, sr, kQ, ss int32
	var kR, st, su, sv, eQ, kS, kT, sw, sx, kU, cQ, kV, sy, kW, sz, sA int32
	var sB, eR, cR, kX, kY, sC, kZ, k0, k1, cS, y, k2, sD, k3, k4, sE int32
	var sF, sG, bK, eS, k5, k6, sH, k7, sI, sJ, sK, sL, sM, k8, sN, k9 int32
	var sO, bL, la, lb, sP, lc, sQ, aM, cT, ld, le, lf, sR, lg, sS, lh int32
	var sT, sU, eT, bM, cU, sV, sW, ai, sX, li, sY, lj, sZ, s0, S, lk int32
	var ll, s1, s2, aN, bN, lm, ln, eU, eV, lo, lp, at, cV, cW, cX, s3 int32
	var s4, aO, s5, lq, lr, eW, s6, s7, eX, ls, lt, eY, lu, lv, eZ, e0 int32
	var aj, s8, lw, s9, lx, ta, tb, e1, ly, lz, tc, lA, td, te, lB, e2 int32
	var lC, lD, cY, e3, e4, e5, lE, lF, lG, tf, tg, th, ti, tj, lH, tk int32
	var tl, tm, e6, lI, lJ, n, l, tn, to, tp, tq, lK, lL, lM, cZ, u int32
	var lN, tr, lO, e7, lP, ts, tt, tu, bO, e8, lQ, lR, tv, lS, tw, tx int32
	var ty, tz, tA, lT, tB, lU, tC, bP, lV, tD, lW, tE, ak, aP, lX, lY int32
	var lZ, tF, e9, tG, bQ, l1, l2, tH, tI, tJ, l3, fa, aQ, tK, tL, l4 int32
	var c0, l5, tM, l6, tN, tO, tP, fb, c1, l7, l8, fc, l9, ma, mb, mc int32
	var tQ, fd, tR, bR, md, me, tS, tT, tU, mf, H, mg, mh, mi, tV, tW int32
	var tX, tY, tZ, t0, t1, fe, t2, t3, ff, fg, mj, mk, ml, mm, aR, mn int32
	var bS, mo, t4, mp, mq, fh, mr, ms, mt, mu, bT, c2, T, mv, t5, t6 int32
	var mw, mx, fi, my, t7, mz, fj, mA, mB, bU, t8, t9, ua, ub, fk, mC int32
	var mD, uc, ud, ue, c3, mE, fl, mF, fm, fn, mG, mH, E, fo, mI, mJ int32
	var fp, uf, fq, au, mK, mL, mM, mN, mO, ug, mP, uh, ui, mQ, mR, B int32
	var mS, mT, bV, mU, mV, uj, uk, mW, c4, mX, ul, mY, um, un, uo, mZ int32
	var c5, m0, m1, m2, m3, up, uq, ur, m4, m5, aS, av, fr, m6, us, fs int32
	var m7, m8, ft, fu, fv, fw, fx, fy, fz, m9, na, nb, nc, nd, ne, nf int32
	var ng, nh, ni, nj, nk, nl, nm, nn, al, ut, uu, c6, c7, no, np, nq int32
	var nr, aT, ns, bW, nt, uv, nu, nv, c8, nw, nx, ny, aw, U, nz, uw int32
	var ux, nA, nB, c9, nC, uy, nD, da, nE, nF, bX, uz, uA, uB, uC, fA int32
	var nG, nH, uD, uE, uF, bY, nI, bZ, nJ, fB, fC, fD, nK, nL, F, fE int32
	var nM, nN, fF, uG, fG, db, fH, nO, nP, nQ, nR, uH, nS, nT, uI, uJ int32
	var uK, nU, uL, uM, nV, nW, nX, nY, nZ, n0, n1, z, V, n2, n3, uN int32
	var fI, fJ, fK, n4, uO, n5, uP, n6, n7, n8, n9, uQ, uR, uS, uT, oa int32
	var uU, ob, uV, uW, uX, fL, oc, od, uY, uZ, oe, dc, of, u0, og, u1 int32
	var u2, u3, fM, dd, oh, oi, fN, oj, u4, fO, ok, ol, om, fP, u5, fQ int32
	var de, df, on, g, h, i, j, fR, o, p, q, r, s, oo, b0, b1 int32
	var b2, b3, op, aU, aV, aW, aX, aY, aZ, a0, oq, or, os, ot, dg, dh int32
	var di, dj, dk, dl, ou, b4, b5, b6, b7, b8, b9, ca, cb, ov, ow, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, fS, dw, a1, a2, a3, dx, ox int32
	var oy, dy, oz, oA, dz, oB, oC, oD, oE, oF, oG, oH, oI, oJ, fT, dA int32
	var dB, dC, dD, dE, oK, oL, ax, ay, az, dF, oM, oN, oO, oP, oQ, oR int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pA, pF, pQ, qd, qR, qU, qZ, rp, rD, rG, rQ, ss, tj, tZ, ub, ue
	_, _, _, _, _ = ur, uC, uF, uK, uU
	fU = 0
	oS = m.G0
	b = oS - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fV {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fV + 1
ck:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fW
	fX = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[28])))
	dG = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[50])))
	oU = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, oT, dG, oU)
	a = m.M
	if a4 == fW {
		goto cl
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fY {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fY + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a4
	am = a4
cn:
	oY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	oZ = m.G43
	if oY == oZ {
		goto co
	}
	cc = b + 332
	cd = -2147483648
	W = 0
C:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = W
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	c = Fn7958(m, o0, cc, cd)
	a = m.M
	if W == f8 {
		goto D
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f9 {
		goto D
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ga
	if ga != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ce
	dL = *(*int32)(unsafe.Add(a, uint32(b)+320))
	gb = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < gb {
		goto ao
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = gc
	if gc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	if c != 0 {
		goto cp
	}
	gd = 0
	o = l0
	p = ce
	q = gd
	r = 1653
	s = gd
b:
	oo = 0
	aU = o
	aV = p
	aW = q
	aX = r
	aY = s
	aZ = oo
	a0 = oo
e:
	dt = aU
	du = aV
	dv = aW
	fS = aX
	dw = aY
	a1 = aZ
	a2 = 0
	a3 = a0
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dx == 0 {
		goto E
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ox {
		goto E
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = oy
	if oy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
E:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dy == 0 {
		goto F
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < oz {
		goto F
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = oA
	if oA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
F:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dz == 0 {
		goto G
	}
	oB = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < oB {
		goto G
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = oC
	if oC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
G:
	if a1 == 0 {
		goto H
	}
	oD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oD {
		goto H
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = oE
	if oE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
H:
	if a3 == 0 {
		goto I
	}
	oF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < oF {
		goto I
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oG
	if oG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
I:
	if a2 == 0 {
		goto J
	}
	oH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oH {
		goto J
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oI
	if oI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
J:
	oJ = m.G1
	Fn7966(m, oJ+42805, fS, oJ+1698)
	a = m.M
	fT = 0
	if dv == fT {
		ax = dt
		ay = du
		az = dw
		dF = fT
		goto K
	}
	dA = dt
	dB = du
	dC = dv
	dD = dw
	dE = fT
cq:
	oK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < oK {
		ax = dA
		ay = dB
		az = dD
		dF = dE
		goto K
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = oL
	if oL != 0 {
		ax = dA
		ay = dB
		az = dD
		dF = dE
		goto K
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	ax = dA
	ay = dB
	az = dD
	dF = dE
K:
	if az == 0 {
		goto L
	}
	oM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oM {
		goto L
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = oN
	if oN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
L:
	if ay == 0 {
		goto M
	}
	oO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < oO {
		goto M
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = oP
	if oP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
M:
	if ax == 0 {
		goto N
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < oQ {
		goto N
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = oR
	if oR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	m.G0 = b + 336
	return dF
m:
	dt = dp
	du = dm
	dv = c
	fS = dn
	dw = do
	a1 = dq
	a2 = dr
	a3 = ds
	goto ap
O:
	ov = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ov {
		dm = b4
		dn = b5
		do = b6
		dp = b7
		dq = b9
		dr = ca
		ds = cb
		goto m
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ow
	if ow != 0 {
		dm = b4
		dn = b5
		do = b6
		dp = b7
		dq = b9
		dr = ca
		ds = cb
		goto m
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	dm = b4
	dn = b5
	do = b6
	dp = b7
	dq = b9
	dr = ca
	ds = cb
	goto m
n:
	ou = 0
	b4 = dg
	b5 = dh
	b6 = di
	b7 = dj
	b8 = dk
	b9 = dl
	ca = ou
	cb = ou
	goto O
aq:
	dg = 0
	dh = oq
	di = or
	dj = l0
	dk = os
	dl = ot
	goto n
f:
	op = 0
	aU = b0
	aV = op
	aW = c
	aX = b1
	aY = b2
	aZ = b3
	a0 = op
	goto e
cl:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto ar
	}
	oV = m.G11
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = m.Env.PyErr_GivenExceptionMatches(m, fZ, oW)
	a = m.M
	if oX != 0 {
		goto cr
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = f0
	f1 = f0
	f2 = 1653
cs:
	f3 = 0
	o = l0
	p = f3
	q = f1
	r = f2
	s = f3
	goto b
ar:
	dH = Fn7969(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dH
	if dH != 0 {
		am = dH
		goto cn
	}
	f1 = 0
	f2 = 1653
	goto cs
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
co:
	aA = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aA
	dI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < f4 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = f4 + 1
ct:
	f5 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < f5 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = f5 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dI
	dJ = 1
	dK = b + 328
	f6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f6 {
		cc = dK
		cd = dJ
		W = aA
		goto C
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f7
	if f7 != 0 {
		cc = dK
		cd = dJ
		W = aA
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	cc = dK
	cd = dJ
	W = aA
	goto C
cp:
	o1 = m.G5
	ge = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < ge {
		goto cv
	}
	o2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o2))) = ge + 1
cv:
	o3 = m.G31
	if l0 == o3 {
		goto as
	}
	o4 = m.G30
	if l0 == o4 {
		goto as
	}
	o5 = m.G5
	if l0 != o5 {
		goto cw
	}
as:
	o6 = m.G31
	gh = base.B2i32(l0 == o6)
cx:
	o8 = m.G5
	if gh == 0 {
		d = l0
		e = o8
		goto P
	}
	cf = 0
	o9 = m.G5
	X = Fn8133(m, l0, cf, cf)
	a = m.M
	if X == cf {
		gk = o9
		gl = cf
		goto at
	}
	gi = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[28])))
	dM = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[51])))
	pb = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, pa, dM, pb)
	a = m.M
	if a5 == 0 {
		goto cy
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gj {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a5
	gn = a5
cA:
	gp = 0
	gq = m.Env.PySequence_Contains(m, gn, X)
	a = m.M
	ph = m.G5
	if gp <= gq {
		goto cB
	}
	oq = 1655
	or = ph
	os = X
	ot = gp
	goto aq
au:
	fR = 0
	dt = d
	du = d0
	dv = c
	fS = 1659
	dw = e
	a1 = fR
	a2 = fR
	a3 = fR
	goto ap
a:
	aU = i
	aV = g
	aW = c
	aX = h
	aY = e
	aZ = j
	a0 = 0
	goto e
av:
	g = z
	h = 1664
	i = V
	j = on
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(df)+20)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	dA = de
	dB = fQ
	dC = c
	dD = e
	dE = df
	goto cq
aw:
	*(*int32)(unsafe.Add(a, uint32(fP))) = ol + 1
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fQ = om
	de = fP
	df = u5
	goto Q
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	n2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n2 {
		goto ay
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n3
	if n3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	uN = m.G5
	if e == uN {
		goto az
	}
	fI = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fI
	fJ = 1663
	fK = 0
	if fI == fK {
		g = z
		h = fJ
		i = V
		j = fK
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n4 {
		n5 = fI
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n4 + 1
	uO = *(*int32)(unsafe.Add(a, uint32(b)+320))
	n5 = uO
cC:
	uP = *(*int32)(unsafe.Add(a, uint32(n5)+12))
	*(*int32)(unsafe.Add(a, uint32(uP))) = e
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	n7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+56))
	if n8 == 0 {
		goto cD
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+8))
	if n9 != 0 {
		goto cE
	}
cD:
	uQ = *(*int32)(unsafe.Add(a, uint32(n7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = uQ
	uR = m.G1
	uS = m.G10
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	if n6 != 0 {
		goto cF
	}
	oa = 41347
cG:
	uU = m.Env.PyErr_Format(m, uT, uR+oa, b+208)
	a = m.M
	g = z
	h = fJ
	i = V
	j = fK
	goto a
cH:
	n0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < n0 {
		goto aA
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = n1
	if n1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aA:
	z = db
	V = fH
	goto ax
aB:
	dg = nW
	dh = nX
	di = nY
	dj = nV
	dk = nZ
	dl = 0
	goto n
aC:
	ut = *(*int32)(unsafe.Add(a, uint32(al)+4))
	uu = m.G43
	if ut == uu {
		goto cI
	}
	aT = 0
	ns = b + 332
	bW = al
	nt = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aT
	uv = Fn7958(m, bW, ns, nt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = uv
	if aT == 0 {
		goto R
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nu {
		goto R
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nv
	if nv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
R:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c8
	nw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < nw {
		goto aD
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = nx
	if nx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aD:
	ny = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ny
	aw = 1661
	U = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if U == ny {
		o = d
		p = c8
		q = c
		r = aw
		s = e
		goto b
	}
	nz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	uw = m.G21
	if nz == uw {
		goto cK
	}
	ux = m.G20
	if nz != ux {
		goto cL
	}
	nA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if nA != 2 {
		bX = nA
		goto aE
	}
	nB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < nC {
		nD = nB
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = nC + 1
	uy = *(*int32)(unsafe.Add(a, uint32(U)+12))
	nD = uy
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(nD)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nE {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = nE + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = da
	fB = c9
	fC = da
aF:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+320))
	nK = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < nK {
		goto aG
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = nL
	if nL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	z = fB
	V = fC
	goto ax
aH:
	g = k
	h = nn
	i = f
	j = 0
	goto a
aI:
	g = k
	h = 1674
	i = f
	j = nm
	goto a
aJ:
	aU = f
	aV = k
	aW = c
	aX = nk
	aY = e
	aZ = 0
	a0 = nl
	goto e
aK:
	aU = f
	aV = k
	aW = c
	aX = nh
	aY = e
	aZ = ni
	a0 = nj
	goto e
aL:
	g = n
	h = 1681
	i = l
	j = ng
	goto a
aM:
	g = n
	h = 1682
	i = l
	j = 0
	goto a
aN:
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf
	dg = m9
	dh = na
	di = nb
	dj = nc
	dk = ne
	dl = nf
	goto n
P:
	pV = m.G31
	if d == pV {
		goto aO
	}
	pW = m.G30
	if d == pW {
		goto aO
	}
	pX = m.G5
	if d != pX {
		goto cO
	}
aO:
	pY = m.G31
	hk = base.B2i32(d == pY)
cP:
	if hk != 0 {
		goto cQ
	}
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[29])))
	Z = Fn7955(m, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Z
	ci = 1658
	if Z == 0 {
		o = d
		p = ce
		q = c
		r = ci
		s = e
		goto b
	}
	p1 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[30])))
	p2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if hm == 0 {
		goto cR
	}
	p3 = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, Z, hl)
	a = m.M
	I = p3
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = I
	if I == 0 {
		o = d
		p = ce
		q = c
		r = ci
		s = e
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hn {
		goto aP
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ho
	if ho != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	p5 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[52])))
	hp = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hp {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hp + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cj
	d0 = 0
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[49])))
	aa = m.Env.PyObject_VectorcallMethod(m, p7, b+328, int32(-2147483646), d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aa
	Fn7932(m, cj)
	a = m.M
	if aa == d0 {
		goto au
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	p8 = m.G17
	if hq == p8 {
		goto aQ
	}
	p9 = m.G5
	if aa == p9 {
		goto aQ
	}
	hr = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hr + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qa
	qb = m.G10
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = m.Env.PyErr_Format(m, qc, hr+24481, b)
	a = m.M
	goto au
cy:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto aR
	}
	pc = m.G11
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = m.G5
	pf = m.Env.PyErr_GivenExceptionMatches(m, gm, pd)
	a = m.M
	if pf != 0 {
		goto cU
	}
	m9 = 0
	na = 1655
	nb = pe
	nc = l0
	nd = b + 320
	ne = X
	goto aN
at:
	b0 = l0
	b1 = 1655
	b2 = gk
	b3 = gl
	goto f
cw:
	gf = 0
	gg = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	o7 = m.G5
	if gg < gf {
		gk = o7
		gl = gf
		goto at
	}
	gh = gg
	goto cx
aR:
	dN = Fn7969(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dN
	pg = m.G5
	if dN != 0 {
		gn = dN
		goto cA
	}
	nV = l0
	nW = 0
	nX = 1655
	nY = pg
	nZ = X
	goto aB
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cB:
	gr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gr {
		goto aS
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gs
	if gs != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+320))
	gt = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < gt {
		goto aT
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = gu
	if gu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	pi = m.G5
	if gq != 1 {
		d = l0
		e = pi
		goto P
	}
	gv = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[28])))
	dP = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[53])))
	pk = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, pj, dP, pk)
	a = m.M
	if a6 == 0 {
		goto cV
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gw {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gw + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = a6
	Y = a6
cX:
	pq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	pr = m.G43
	if pq == pr {
		goto cY
	}
	gD = b + 332
	aB = 0
	a7 = Y
	gE = -2147483647
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aB
	ps = Fn7958(m, a7, gD, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ps
	if aB == 0 {
		goto S
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gF {
		goto S
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gG
	if gG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
S:
	gH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gH {
		goto aU
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gI
	if gI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aU:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = a8
	L = *(*int32)(unsafe.Add(a, uint32(b)+320))
	an = 1656
	pt = m.G5
	if L == a8 {
		b0 = l0
		b1 = an
		b2 = pt
		b3 = a8
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	pu = m.G21
	if gJ == pu {
		goto c0
	}
	pv = m.G20
	if gJ != pv {
		goto c1
	}
	gK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if gK != 2 {
		ba = gK
		goto aV
	}
	gL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gM {
		gN = gL
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gM + 1
	pw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gN = pw
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = a9
	dS = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(dS)))
	if gO <= 1073741823 {
		gU = gO
		gV = a9
		dV = dS
		goto aW
	}
	bc = a9
	bd = dS
aX:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+320))
	gW = *(*int32)(unsafe.Add(a, uint32(dW)))
	if gW <= 1073741823 {
		goto c3
	}
	bf = b + 320
	bg = bc
	bh = bd
o:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	pS = m.G5
	he = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < he {
		goto aY
	}
	pT = m.G5
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = hf
	if hf != 0 {
		goto aY
	}
	pU = m.G5
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hg {
		goto aZ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hh
	if hh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aZ:
	d = bh
	e = bg
	goto P
cV:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto a0
	}
	pl = m.G11
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	pn = m.Env.PyErr_GivenExceptionMatches(m, gx, pm)
	a = m.M
	if pn != 0 {
		goto c4
	}
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gy
	po = m.G5
	o = l0
	p = gy
	q = c
	r = 1656
	s = po
	goto b
a0:
	dQ = Fn7969(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dQ
	pp = m.G5
	if dQ != 0 {
		Y = dQ
		goto cX
	}
	o = l0
	p = 0
	q = c
	r = 1656
	s = pp
	goto b
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cY:
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < gz {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = gz + 1
c5:
	gA = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gA {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gA + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cg
	gB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gB {
		goto a1
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gC
	if gC != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a1:
	gD = b + 328
	aB = dR
	a7 = cg
	gE = 2
	goto cZ
a2:
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	bf = ha
	bg = hb
	bh = hc
	goto o
c3:
	g8 = gW + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = g8
	g9 = b + 320
	if g8 != 0 {
		bf = g9
		bg = bc
		bh = bd
		goto o
	}
	ha = g9
	hb = bc
	hc = bd
	hd = dW
	goto a2
c1:
	C = m.Env.PyObject_GetIter(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = C
	pH = m.G5
	if C == 0 {
		b0 = l0
		b1 = an
		b2 = pH
		b3 = a8
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	gX = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gX {
		goto a3
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = gY
	if gY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
a3:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dY
	pI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(pI)+112))
	aC = m.T0[dZ].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aC
	if aC == dY {
		gZ = dY
		goto c7
	}
	be = m.T0[dZ].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if be != 0 {
		goto c8
	}
	gZ = 1
c7:
	g0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g0 {
		goto a4
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g1
	if g1 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a4:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ch
	pJ = m.G5
	pK = Fn8220(m)
	a = m.M
	if pK == ch {
		goto c9
	}
	o = l0
	p = ch
	q = c
	r = an
	s = pJ
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(dV))) = gU + 1
	bc = gV
	bd = dV
	goto aX
da:
	bb = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bb
	gS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gS {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gS + 1
db:
	dU = *(*int32)(unsafe.Add(a, uint32(L)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741824 <= gT {
		bc = bb
		bd = dU
		goto aX
	}
	gU = gT
	gV = bb
	dV = dU
	goto aW
aV:
	if ba < 3 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 2
	px = m.G1
	py = m.G25
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_Format(m, pz, px+98363, b+272)
	a = m.M
	pB = m.G5
	b0 = l0
	b1 = an
	b2 = pB
	b3 = a8
	goto f
c0:
	gP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if gP == 2 {
		goto da
	}
	ba = gP
	goto aV
dc:
	dT = 0
	pC = m.G5
	if ba < dT {
		o = l0
		p = dT
		q = c
		r = an
		s = pC
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ba
	gQ = m.G1
	if ba == 1 {
		goto dd
	}
	gR = 24710
de:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gQ + gR
	pD = m.G25
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, gQ+49421, b+288)
	a = m.M
	pG = m.G5
	o = l0
	p = dT
	q = c
	r = an
	s = pG
	goto b
dd:
	gR = 98896
	goto de
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gZ
	g6 = m.G1
	if aC != 0 {
		goto df
	}
	g7 = 24710
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g6 + g7
	pO = m.G25
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = m.Env.PyErr_Format(m, pP, g6+49421, b+304)
	a = m.M
	pR = m.G5
	o = l0
	p = ch
	q = c
	r = an
	s = pR
	goto b
c8:
	g2 = 0
	pL = m.T0[dZ].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	pM = Fn8223(m, pL, 2)
	a = m.M
	pN = m.G5
	if !(g2 <= pM) {
		oq = 1656
		or = pN
		os = be
		ot = g2
		goto aq
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(g3 <= 1073741823) {
		bf = b + 316
		bg = aC
		bh = be
		goto o
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g4
	g5 = b + 316
	if g4 == 0 {
		ha = g5
		hb = aC
		hc = be
		hd = C
		goto a2
	}
	bf = g5
	bg = aC
	bh = be
	goto o
df:
	g7 = 98896
	goto dg
cO:
	hi = 0
	hj = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if hi <= hj {
		hk = hj
		goto cP
	}
	b0 = d
	b1 = 1657
	b2 = e
	b3 = hi
	goto f
cQ:
	cl = 0
	t = Fn8133(m, d, cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = t
	hH = 1660
	if t == cl {
		o = d
		p = cl
		q = c
		r = hH
		s = e
		goto b
	}
	qh = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[54])))
	if t != hI {
		goto dh
	}
	aD = 0
	ab = t
g:
	hR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hR {
		goto a5
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hS
	if hS != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	if aD != 0 {
		goto di
	}
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hT
	hU = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[28])))
	d7 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[55])))
	qw = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, qv, d7, qw)
	a = m.M
	if bl == hT {
		goto dj
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hV {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = hV + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bl
	al = bl
	goto aC
cR:
	p4 = m.Env.PyObject_GetAttr(m, Z, hl)
	a = m.M
	I = p4
	goto cS
aQ:
	qe = *(*int32)(unsafe.Add(a, uint32(I)+4))
	qf = m.G43
	if qe == qf {
		goto dl
	}
	d2 = 0
	bi = I
	hw = b + 332
	hx = -2147483647
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aa
	qg = Fn7958(m, bi, hw, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = qg
	Fn7932(m, d2)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hy {
		goto a6
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hz
	if hz != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hB {
		goto a7
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hC
	if hC != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a7:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if hE == hD {
		o = d
		p = hA
		q = c
		r = ci
		s = e
		goto b
	}
	d3 = 0
	Fn8001(m, hE, d3, d3)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	hF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hF {
		goto a8
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = hG
	if hG != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	o = d
	p = d3
	q = c
	r = ci
	s = e
	goto b
dl:
	ck = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hs {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hs + 1
dn:
	ht = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ht {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ht + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ck
	hu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hu {
		goto a9
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hv
	if hv != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	d2 = d1
	bi = ck
	hw = b + 328
	hx = 2
	goto dm
dh:
	hJ = m.G5
	if t == hJ {
		aD = 1
		ab = hJ
		goto g
	}
	qi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	qj = m.G17
	if qi != qj {
		goto dp
	}
	d5 = 1
	qk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if qk != d5 {
		aD = d5
		ab = t
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)+16))
	d6 = bj & 32
	hK = int32(uint32(bj)>>2) & 7
	if hK == 1 {
		goto dq
	}
	if hK != 2 {
		goto dr
	}
	if d6 == 0 {
		goto ds
	}
	if bj&64 != 0 {
		goto dt
	}
	hL = 28
du:
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(t+hL))))
	bk = ql
p:
	if bk != 91 {
		aD = d5
		ab = t
		goto g
	}
	aD = 0
	ab = t
	goto g
dp:
	hP = 0
	qt = m.Env.PyObject_RichCompare(m, t, hI, int32(2))
	a = m.M
	hQ = Fn8148(m, qt)
	a = m.M
	if hQ < hP {
		o = d
		p = hP
		q = c
		r = hH
		s = e
		goto b
	}
	qu = *(*int32)(unsafe.Add(a, uint32(b)+320))
	aD = base.B2i32(hQ == 0)
	ab = qu
	goto g
dr:
	if d6 == 0 {
		goto dv
	}
	if bj&64 != 0 {
		goto dw
	}
	hN = 28
dx:
	hO = t + hN
dy:
	qs = *(*int32)(unsafe.Add(a, uint32(hO)))
	bk = qs
	goto p
ds:
	qp = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qq = int32(*(*uint16)(unsafe.Add(a, uint32(qp))))
	bk = qq
	goto p
dq:
	if d6 == 0 {
		goto dz
	}
	if bj&64 != 0 {
		goto dA
	}
	hM = 28
dB:
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(t+hM))))
	bk = qm
	goto p
dt:
	hL = 20
	goto du
dz:
	qn = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(qn))))
	bk = qo
	goto p
dA:
	hM = 20
	goto dB
dv:
	qr = *(*int32)(unsafe.Add(a, uint32(t)+28))
	hO = qr
	goto dy
dw:
	hN = 20
	goto dx
di:
	bm = b + 332
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qA = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	d9 = qA
dC:
	ao = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ao == 0 {
		goto dD
	}
	qB = m.G5
	if ao != qB {
		goto dE
	}
dD:
	hY = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if hY != 0 {
		d9 = hY
		goto dC
	}
	ea = 0
	ap = ea
	J = ea
	K = ea
dF:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h1
	h2 = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[28])))
	ec = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[56])))
	qE = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, qD, ec, qE)
	a = m.M
	if bn == h1 {
		goto dG
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h3 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = h3 + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bn
	ad = bn
dI:
	qI = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	qJ = m.G43
	if qI == qJ {
		goto dJ
	}
	bo = ad
	h9 = -2147483647
	aE = 0
	ia = bm
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aE
	qK = Fn7958(m, bo, ia, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = qK
	if aE == 0 {
		goto T
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ib {
		goto T
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ic
	if ic != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < id {
		goto ba
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ie
	if ie != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ba:
	N = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if N == 0 {
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(N)+4))
	qL = m.G21
	if ig == qL {
		goto dL
	}
	qM = m.G20
	if ig != qM {
		goto dM
	}
	ih = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if ih != 2 {
		bp = ih
		goto bb
	}
	ii = *(*int32)(unsafe.Add(a, uint32(N)+12))
	co = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ij {
		ik = ii
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ij + 1
	qN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ik = qN
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	il = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < il {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = il + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cp
	ee = co
	ef = cp
bc:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ir = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ir {
		goto bd
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = is
	if is != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	aq = ee
	ar = ef
U:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iB {
		goto be
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iC
	if iC != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
be:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = iD
	if J == iD {
		goto V
	}
	iE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iE {
		goto V
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iF
	if iF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	if ap == 0 {
		goto W
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iG {
		goto W
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iH
	if iH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
W:
	if K == 0 {
		k = aq
		f = ar
		goto q
	}
	iI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iI {
		k = aq
		f = ar
		goto q
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iJ
	if iJ != 0 {
		k = aq
		f = ar
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = aq
	f = ar
q:
	rR = m.G5
	rS = m.G30
	rT = m.G31
	kf = base.B2i32(f == rT) | (base.B2i32(f == rS) | base.B2i32(f == rR))
	if kf != 1 {
		goto dP
	}
	rU = m.G31
	ki = base.B2i32(f == rU)
dQ:
	if ki == 0 {
		goto bf
	}
	cJ = 0
	x = Fn8133(m, f, cJ, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = x
	kj = 1670
	if x == cJ {
		g = k
		h = kj
		i = f
		j = cJ
		goto a
	}
	rV = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[57])))
	if x != kk {
		goto dR
	}
	aK = x
	cK = 1
X:
	ku = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ku {
		goto bg
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kv
	if kv != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bg:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cL
	if cK == cL {
		goto bf
	}
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = kw
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[29])))
	ah = Fn7955(m, sa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ah
	cM = 1671
	if ah == kw {
		g = k
		h = cM
		i = f
		j = cL
		goto a
	}
	sb = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[30])))
	sc = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(sc)+72))
	if ky == 0 {
		goto dS
	}
	sd = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, ah, kx)
	a = m.M
	R = sd
dT:
	if R == 0 {
		g = k
		h = cM
		i = f
		j = cL
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kz {
		goto bh
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kA
	if kA != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	sf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	sg = m.G43
	if sf == sg {
		goto dU
	}
	as = R
	cN = 0
	cO = -2147483647
	cP = bm
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cN
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = si
	sj = Fn7958(m, as, cP, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn7932(m, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kF {
		goto bi
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kG
	if kG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bi:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if kH == 0 {
		nn = cM
		goto aH
	}
	eL = 0
	Fn8001(m, kH, eL, eL)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(b)+320))
	kI = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kI {
		goto bj
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = kJ
	if kJ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	g = k
	h = cM
	i = f
	j = eL
	goto a
dj:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW == 0 {
		goto bk
	}
	qx = m.G11
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_GivenExceptionMatches(m, hW, qy)
	a = m.M
	if qz != 0 {
		goto dV
	}
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hX
	o = d
	p = hX
	q = c
	r = 1661
	s = e
	goto b
bk:
	d8 = Fn7969(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d8
	if d8 != 0 {
		al = d8
		goto aC
	}
	o = d
	p = 0
	q = c
	r = 1661
	s = e
	goto b
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
dE:
	hZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hZ {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = hZ + 1
dW:
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < h0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = h0 + 1
dX:
	qC = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	ap = ao
	J = eb
	K = qC
	goto dF
bl:
	if fw == 0 {
		dm = ft
		dn = fu
		do = e
		dp = fv
		dq = fx
		dr = fy
		ds = fz
		goto m
	}
	b4 = ft
	b5 = fu
	b6 = e
	b7 = fv
	b8 = fw
	b9 = fx
	ca = fy
	cb = fz
	goto O
h:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ct == cs {
		goto Z
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iP {
		goto Z
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iQ
	if iQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ae
	if ae == cu {
		af = cs
		goto bm
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ek
	iR = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < iR {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = iR + 1
dY:
	bt = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bt
	if bt == 0 {
		af = cs
		goto bm
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iS {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = iS + 1
dZ:
	af = bt
bm:
	iT = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[28])))
	el = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[29])))
	q3 = *(*int32)(unsafe.Add(a, uint32(el)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, q2, el, q3)
	a = m.M
	if bu == 0 {
		goto d0
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iU {
		P = bu
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = iU + 1
	P = bu
bn:
	q7 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[30])))
	q8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(q8)+72))
	if iY == 0 {
		goto d1
	}
	q9 = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, P, iX)
	a = m.M
	v = q9
d2:
	if v != 0 {
		goto d3
	}
	em = 0
	cD = em
	cE = 1668
	cF = P
	cG = em
	cH = em
aa:
	j8 = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cI = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ap
	if cI == 0 {
		goto ab
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < j9 {
		goto ab
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ka
	if ka != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ab:
	if J == 0 {
		goto ac
	}
	kb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kb {
		goto ac
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kc
	if kc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	if K == 0 {
		goto ad
	}
	kd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kd {
		goto ad
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ke
	if ke != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	ft = 0
	fu = cE
	fv = d
	fw = cF
	fx = cG
	fy = cH
	fz = cD
	goto bl
c:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cr == 0 {
		goto h
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iN {
		goto h
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iO
	if iO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto h
dG:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto bo
	}
	qF = m.G11
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = m.Env.PyErr_GivenExceptionMatches(m, h4, qG)
	a = m.M
	if qH != 0 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	goto c
bo:
	ed = Fn7969(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ed
	if ed == 0 {
		goto c
	}
	ad = ed
	goto dI
d4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dJ:
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h5 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = h5 + 1
d5:
	h6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h6 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = h6 + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cn
	h7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < h7 {
		goto bp
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h8
	if h8 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bp:
	bo = cn
	h9 = 2
	aE = cm
	ia = b + 328
	goto dK
r:
	iL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iL {
		goto c
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iM
	if iM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
d7:
	if 1073741823 < cq {
		goto r
	}
	iK = cq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iK
	if iK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto r
dM:
	A = m.Env.PyObject_GetIter(m, N)
	a = m.M
	if A == 0 {
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+320))
	it = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < it {
		goto bq
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = iu
	if iu != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bq:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ei
	qV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(qV)+112))
	O = m.T0[ej].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if O == ei {
		iv = ei
		goto d8
	}
	bs = m.T0[ej].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bs
	if bs != 0 {
		goto d9
	}
	iv = 1
d8:
	iw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iw {
		goto br
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ix
	if ix != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
br:
	qW = Fn8220(m)
	a = m.M
	if qW != 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iv
	iy = m.G1
	if O != 0 {
		goto eb
	}
	iz = 24710
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iy + iz
	qX = m.G25
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, iy+49421, b+192)
	a = m.M
ea:
	if O != 0 {
		goto r
	}
	goto c
ed:
	bq = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bq
	ip = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ip {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ip + 1
ee:
	br = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = br
	iq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iq {
		ee = bq
		ef = br
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = iq + 1
	ee = bq
	ef = br
	goto bc
bb:
	if bp < 3 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	qO = m.G1
	qP = m.G25
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = m.Env.PyErr_Format(m, qQ, qO+98363, b+160)
	a = m.M
	goto c
dL:
	im = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if im == 2 {
		goto ed
	}
	bp = im
	goto bb
ef:
	if bp < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bp
	in = m.G1
	if bp == 1 {
		goto eg
	}
	io = 24710
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = in + io
	qS = m.G25
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, in+49421, b+176)
	a = m.M
	goto c
eg:
	io = 98896
	goto eh
d9:
	q0 = m.T0[ej].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	q1 = Fn8223(m, q0, 2)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(A)))
	if q1 < 0 {
		goto d7
	}
	if 1073741823 < cq {
		aq = O
		ar = bs
		goto U
	}
	iA = cq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iA
	if iA != 0 {
		aq = O
		ar = bs
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aq = O
	ar = bs
	goto U
eb:
	iz = 98896
	goto ec
d:
	j7 = 0
	cD = aH
	cE = aI
	cF = j7
	cG = j7
	cH = aJ
	goto aa
bs:
	j6 = 0
	aH = j6
	aI = 1668
	aJ = j6
	goto d
d0:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto ei
	}
	q4 = m.G11
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_GivenExceptionMatches(m, iV, q5)
	a = m.M
	if q6 == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	iW = Fn7969(m, el)
	a = m.M
	if iW == 0 {
		goto bs
	}
	P = iW
	goto bn
d1:
	ra = m.Env.PyObject_GetAttr(m, P, iX)
	a = m.M
	v = ra
	goto d2
d3:
	iZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iZ {
		goto bt
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i0
	if i0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bt:
	G = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if G == v {
		cw = 1
		goto ae
	}
	rb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+84))
	if -1 < rc {
		goto af
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if rd&64 == 0 {
		goto af
	}
	re = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(re)+84))
	if -1 < i1 {
		goto bu
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if rf&64 == 0 {
		goto bu
	}
	i2 = 1
	if G == v {
		bv = i2
		goto i
	}
	en = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if en == 0 {
		goto ej
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(en)+8))
	if 1 <= i3 {
		goto ek
	}
	i7 = 0
el:
	cw = i7
ae:
	jf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jf {
		goto bv
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jg
	if jg != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bv:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ae == 0 {
		goto bw
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if ro == af {
		goto bw
	}
	rp = m.Env.PyException_SetTraceback(m, ae, af)
	a = m.M
bw:
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = ae
	if cy == 0 {
		goto ag
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jh {
		goto ag
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ji
	if ji != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ag:
	if cx == 0 {
		goto ah
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jj {
		goto ah
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jk
	if jk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ah:
	if af == 0 {
		goto ai
	}
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jl {
		goto ai
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jm
	if jm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bx
	if cw != 0 {
		goto em
	}
	aH = 0
	aI = 1667
	aJ = bx
	goto d
af:
	rn = m.Env.PyErr_GivenExceptionMatches(m, G, v)
	a = m.M
	cw = rn
	goto ae
bu:
	if i1&67108864 == 0 {
		goto af
	}
	er = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= er {
		goto en
	}
	ex = 0
bx:
	cw = ex
	goto ae
i:
	i7 = bv
	goto el
ej:
	eq = G
eo:
	if eq == 0 {
		goto ep
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(eq)+128))
	if i6 != v {
		eq = i6
		goto eo
	}
	bv = i2
	goto i
ek:
	eo = en + 16
	ep = i3 + -1
eq:
	i4 = *(*int32)(unsafe.Add(a, uint32(eo)))
	i5 = base.B2i32(i4 == v)
	if i4 == v {
		bv = i5
		goto i
	}
	if ep != 0 {
		eo = eo + 4
		ep = ep + -1
		goto eq
	}
	bv = i5
	goto i
ep:
	rg = m.G14
	bv = base.B2i32(v == rg)
	goto i
en:
	es = v + 16
	i8 = er
er:
	rh = *(*int32)(unsafe.Add(a, uint32(es)))
	if G == rh {
		goto es
	}
	i9 = i8 + -1
	if i9 != 0 {
		es = es + 4
		i8 = i9
		goto er
	}
	et = 0
et:
	aF = *(*int32)(unsafe.Add(a, uint32(v+16+et<<2)))
	ri = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+84))
	if -1 < rj {
		goto j
	}
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if rk&64 == 0 {
		goto j
	}
	cv = 1
	if G == aF {
		bw = cv
		goto k
	}
	eu = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if eu == 0 {
		goto eu
	}
	ja = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	if ja < 1 {
		goto j
	}
	ev = eu + 16
	jb = ja
ev:
	rl = *(*int32)(unsafe.Add(a, uint32(ev)))
	if rl == aF {
		bw = cv
		goto k
	}
	jc = jb + -1
	if jc == 0 {
		goto j
	}
	ev = ev + 4
	jb = jc
	goto ev
es:
	ex = 1
	goto bx
k:
	ex = bw
	goto bx
ew:
	bw = 0
	goto k
j:
	je = et + 1
	if je != er {
		et = je
		goto et
	}
	goto ew
eu:
	ew = G
ex:
	if ew == 0 {
		goto ey
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ew)+128))
	if jd != aF {
		ew = jd
		goto ex
	}
	bw = cv
	goto k
ey:
	rm = m.G14
	if aF == rm {
		bw = cv
		goto k
	}
	goto j
em:
	cz = m.G1
	Fn7966(m, cz+42805, 1667, cz+1698)
	a = m.M
	Fn8126(m, ac, b+324, b+316, b+320)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[28])))
	ey = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[59])))
	rr = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, rq, ey, rr)
	a = m.M
	if by == 0 {
		goto ez
	}
	jn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jn {
		Q = by
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = jn + 1
	Q = by
by:
	rv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	rw = m.G43
	if rv == rw {
		goto eA
	}
	bz = Q
	aG = 0
	ju = -2147483647
	jv = bm
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aG
	w = Fn7958(m, bz, jv, ju)
	a = m.M
	if aG == 0 {
		goto aj
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jw {
		goto aj
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jx
	if jx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aj:
	jy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jy {
		goto bz
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jz
	if jz != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bz:
	eB = 0
	bA = 1669
	if w != 0 {
		goto eC
	}
	aH = 0
	aI = bA
	aJ = eB
	goto d
bA:
	aH = 0
	aI = 1669
	aJ = bx
	goto d
ez:
	jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if jo == 0 {
		goto eD
	}
	rs = m.G11
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_GivenExceptionMatches(m, jo, rt)
	a = m.M
	if ru == 0 {
		goto bA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	jp = Fn7969(m, ey)
	a = m.M
	if jp == 0 {
		goto bA
	}
	Q = jp
	goto by
eA:
	ez = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jq {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = jq + 1
eE:
	jr = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < jr {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = jr + 1
eF:
	js = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < js {
		goto bB
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jt
	if jt != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bB:
	bz = ez
	aG = eA
	ju = 2
	jv = b + 328
	goto eB
eC:
	jA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	rx = m.G21
	if jA == rx {
		goto eG
	}
	ry = m.G20
	if jA != ry {
		goto eH
	}
	jB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jB != 2 {
		bB = jB
		goto bC
	}
	jC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jD {
		jE = jC
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jD + 1
	rz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	jE = rz
eI:
	eC = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(eC)))
	if jF <= 1073741823 {
		jL = cA
		eF = eC
		jM = jF
		goto bD
	}
	bC = cA
	bD = eC
bE:
	jN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jN {
		bF = bC
		bG = bD
		goto s
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jO
	if jO == 0 {
		jV = bC
		jW = bD
		jX = w
		goto bF
	}
	bF = bC
	bG = bD
s:
	jY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jY {
		goto bG
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jZ
	if jZ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bG:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn7932(m, rK)
	a = m.M
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eH
	rL = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn7932(m, rL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eH
	rM = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn7932(m, rM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eH
	Fn8225(m, ac, J, ap, K)
	a = m.M
	k = bF
	f = bG
	goto q
bH:
	j1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < j1 {
		goto bI
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = j2
	if j2 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bI:
	j3 = 0
	rN = Fn8220(m)
	a = m.M
	if rN != 0 {
		aH = ag
		aI = bA
		aJ = j3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j0
	j4 = m.G1
	if ag != 0 {
		goto eJ
	}
	j5 = 24710
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j4 + j5
	rO = m.G25
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_Format(m, rP, j4+49421, b+144)
	a = m.M
	aH = ag
	aI = bA
	aJ = j3
	goto d
bF:
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
	bF = jV
	bG = jW
	goto s
eL:
	jQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jQ {
		goto bJ
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jR
	if jR != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bJ:
	rH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(rH)+112))
	ag = m.T0[eG].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ag != 0 {
		goto eM
	}
	j0 = 0
	goto bH
t:
	jP = 0
	cD = jP
	cE = bA
	cF = jP
	cG = w
	cH = cC
	goto aa
eH:
	D = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if D != 0 {
		goto eL
	}
	cC = eB
	goto t
bD:
	*(*int32)(unsafe.Add(a, uint32(eF))) = jM + 1
	bC = jL
	bD = eF
	goto bE
eN:
	cB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	jJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jJ {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = jJ + 1
eO:
	eE = *(*int32)(unsafe.Add(a, uint32(w)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741824 <= jK {
		bC = cB
		bD = eE
		goto bE
	}
	jL = cB
	eF = eE
	jM = jK
	goto bD
bC:
	if bB < 3 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	rA = m.G1
	rB = m.G25
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_Format(m, rC, rA+98363, b+112)
	a = m.M
	cC = eB
	goto t
eG:
	jG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jG == 2 {
		goto eN
	}
	bB = jG
	goto bC
eP:
	eD = 0
	if bB < eD {
		cC = eD
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bB
	jH = m.G1
	if bB == 1 {
		goto eQ
	}
	jI = 24710
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jH + jI
	rE = m.G25
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = m.Env.PyErr_Format(m, rF, jH+49421, b+128)
	a = m.M
	cC = eD
	goto t
eQ:
	jI = 98896
	goto eR
eM:
	bE = m.T0[eG].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if bE == 0 {
		j0 = 1
		goto bH
	}
	jS = 0
	rI = m.T0[eG].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	rJ = Fn8223(m, rI, 2)
	a = m.M
	if !(jS <= rJ) {
		cD = ag
		cE = bA
		cF = bE
		cG = jS
		cH = D
		goto aa
	}
	jT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jT {
		bF = ag
		bG = bE
		goto s
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jU
	if jU != 0 {
		bF = ag
		bG = bE
		goto s
	}
	jV = ag
	jW = bE
	jX = D
	goto bF
eJ:
	j5 = 98896
	goto eK
dP:
	kg = 0
	kh = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if kg <= kh {
		ki = kh
		goto dQ
	}
	g = k
	h = 1670
	i = f
	j = kg
	goto a
bf:
	sl = m.G5
	if e == sl {
		goto bK
	}
	eN = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eN
	eO = 1673
	eP = 0
	if eN == eP {
		g = k
		h = eO
		i = f
		j = eP
		goto a
	}
	kK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kK {
		kL = eN
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kK + 1
	sm = *(*int32)(unsafe.Add(a, uint32(b)+320))
	kL = sm
eS:
	sn = *(*int32)(unsafe.Add(a, uint32(kL)+12))
	*(*int32)(unsafe.Add(a, uint32(sn))) = e
	kM = *(*int32)(unsafe.Add(a, uint32(b)+320))
	kN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+56))
	if kO == 0 {
		goto eT
	}
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+8))
	if kP != 0 {
		goto eU
	}
eT:
	so = *(*int32)(unsafe.Add(a, uint32(kN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = so
	sp = m.G1
	sq = m.G10
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	if kM != 0 {
		goto eV
	}
	kQ = 41347
eW:
	ss = m.Env.PyErr_Format(m, sr, sp+kQ, b+96)
	a = m.M
	g = k
	h = eO
	i = f
	j = eP
	goto a
dR:
	kl = m.G5
	if x == kl {
		aK = kl
		cK = 0
		goto X
	}
	rW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	rX = m.G17
	if rW != rX {
		goto eX
	}
	rY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if rY != 1 {
		goto eY
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eI = bH & 32
	km = int32(uint32(bH)>>2) & 7
	if km == 1 {
		goto eZ
	}
	if km != 2 {
		goto e0
	}
	if eI == 0 {
		goto e1
	}
	if bH&64 != 0 {
		goto e2
	}
	kn = 28
e3:
	rZ = int32(*(*uint16)(unsafe.Add(a, uint32(x+kn))))
	bI = rZ
u:
	if bI == 64 {
		kr = 2
		goto e4
	}
eY:
	kr = 3
e4:
	aK = x
	cK = base.B2i32(2 == kr)
	goto X
eX:
	ks = 0
	r7 = m.Env.PyObject_RichCompare(m, x, kk, int32(2))
	a = m.M
	kt = Fn8148(m, r7)
	a = m.M
	if kt < ks {
		g = k
		h = kj
		i = f
		j = ks
		goto a
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	aK = r8
	cK = kt
	goto X
e0:
	if eI == 0 {
		goto e5
	}
	if bH&64 != 0 {
		goto e6
	}
	kp = 28
e7:
	kq = x + kp
e8:
	r6 = *(*int32)(unsafe.Add(a, uint32(kq)))
	bI = r6
	goto u
e1:
	r3 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(r3))))
	bI = r4
	goto u
eZ:
	if eI == 0 {
		goto e9
	}
	if bH&64 != 0 {
		goto fa
	}
	ko = 28
fb:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(x+ko))))
	bI = r0
	goto u
e2:
	kn = 20
	goto e3
e9:
	r1 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(r1))))
	bI = r2
	goto u
fa:
	ko = 20
	goto fb
e5:
	r5 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	kq = r5
	goto e8
e6:
	kp = 20
	goto e7
dS:
	se = m.Env.PyObject_GetAttr(m, ah, kx)
	a = m.M
	R = se
	goto dT
dU:
	aL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aL
	bJ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	kB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kB {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = kB + 1
fc:
	kC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kC {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kC + 1
fd:
	eJ = 2
	eK = b + 328
	kD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kD {
		as = bJ
		cN = aL
		cO = eJ
		cP = eK
		goto Y
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kE
	if kE != 0 {
		as = bJ
		cN = aL
		cO = eJ
		cP = eK
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	as = bJ
	cN = aL
	cO = eJ
	cP = eK
	goto Y
bK:
	sw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sx = m.G20
	if sw != sx {
		goto fe
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kU <= cQ {
		goto bL
	}
	if cQ <= kU>>1 {
		goto bL
	}
	kV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kV {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kV + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cQ + 1
	sy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sy+cQ<<2))) = k
v:
	if kf == 0 {
		goto fg
	}
	sC = m.G31
	k1 = base.B2i32(f == sC)
fh:
	if k1 == 0 {
		aS = k
		av = f
		goto w
	}
	cS = 0
	y = Fn8133(m, f, cS, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = y
	k2 = 1675
	if y == cS {
		g = k
		h = k2
		i = f
		j = cS
		goto a
	}
	sD = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[60])))
	if y != k3 {
		goto fi
	}
	aM = y
	cT = 1
ak:
	ld = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ld {
		goto bM
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = le
	if le != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bM:
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = lf
	if cT == lf {
		aS = k
		av = f
		goto w
	}
	sR = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[35])))
	sS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(sS)+72))
	if lh == 0 {
		goto fj
	}
	sT = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, c, lg)
	a = m.M
	eT = sT
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eT
	bM = 1676
	if eT == 0 {
		nn = bM
		goto aH
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cU
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[29])))
	ai = Fn7955(m, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ai
	if ai == cU {
		g = k
		h = bM
		i = f
		j = cU
		goto a
	}
	sX = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[61])))
	sY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(sY)+72))
	if lj == 0 {
		goto fl
	}
	sZ = m.T0[lj].(func(*base.Module, int32, int32) int32)(m, ai, li)
	a = m.M
	S = sZ
fm:
	if S == 0 {
		g = k
		h = bM
		i = f
		j = cU
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lk {
		goto bN
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ll
	if ll != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	s1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	s2 = m.G43
	if s1 == s2 {
		goto fn
	}
	at = S
	cV = 0
	cW = -2147483647
	cX = bm
al:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cV
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = s4
	aO = Fn7958(m, at, cX, cW)
	a = m.M
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn7932(m, s5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	lq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lq {
		goto bO
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lr
	if lr != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bO:
	eW = 0
	if aO == eW {
		nk = bM
		nl = eW
		goto aJ
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	s7 = Fn8211(m, s6, aO)
	a = m.M
	if s7 == -1 {
		nh = bM
		ni = aO
		nj = eW
		goto aK
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ls = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ls {
		goto bP
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = lt
	if lt != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bP:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eY
	lu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lu {
		goto bQ
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lv
	if lv != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bQ:
	eZ = 1678
	e0 = 0
	aj = Fn8133(m, c, e0, e0)
	a = m.M
	if aj == e0 {
		nk = eZ
		nl = eY
		goto aJ
	}
	s8 = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[44])))
	s9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if lx == 0 {
		goto fo
	}
	ta = m.T0[lx].(func(*base.Module, int32, int32) int32)(m, aj, lw)
	a = m.M
	e1 = ta
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e1
	if e1 == 0 {
		nh = eZ
		ni = aj
		nj = eY
		goto aK
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ly {
		goto bR
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lz
	if lz != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bR:
	tc = m.G1
	lA = 0
	td = *(*int32)(unsafe.Add(a, uint32(b)+320))
	te = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[63])))
	lB = Fn8147(m, td, te)
	a = m.M
	if lB < lA {
		g = k
		h = eZ
		i = f
		j = lA
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	lC = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lC {
		goto bS
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = lD
	if lD != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
bS:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cY
	if lB == cY {
		goto bT
	}
	e3 = 0
	e4 = Fn8133(m, c, e3, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e4
	e5 = 1679
	if e4 == e3 {
		g = k
		h = e5
		i = f
		j = cY
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+56))
	if lF == 0 {
		goto fq
	}
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+8))
	if lG != 0 {
		goto fr
	}
fq:
	tf = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tf
	tg = m.G1
	th = m.G10
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = m.Env.PyErr_Format(m, ti, tg+11081, b+80)
	a = m.M
	g = k
	h = e5
	i = f
	j = cY
	goto a
eU:
	kR = 0
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[64])))
	sv = m.T0[kP].(func(*base.Module, int32, int32, int32) int32)(m, k, su, kM)
	a = m.M
	if sv < kR {
		g = k
		h = eO
		i = f
		j = kR
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	kS = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < kS {
		goto bU
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kT
	if kT != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	goto bK
eV:
	kQ = 11081
	goto eW
fe:
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	eR = 0
	cR = m.Env.PyObject_VectorcallMethod(m, sB, b+328, int32(-2147483646), eR)
	a = m.M
	if cR == eR {
		nm = eR
		goto aI
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kX {
		goto v
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = kY
	if kY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto v
bL:
	kW = 0
	sz = m.Env.PyList_Append(m, c, k)
	a = m.M
	if kW <= sz {
		goto v
	}
	nm = kW
	goto aI
fg:
	kZ = 0
	k0 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if kZ <= k0 {
		k1 = k0
		goto fh
	}
	g = k
	h = 1675
	i = f
	j = kZ
	goto a
bV:
	m8 = 0
	ft = n
	fu = 1682
	fv = l
	fw = au
	fx = m8
	fy = mO
	fz = m8
	goto bl
w:
	fr = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fr
	if fr != 0 {
		goto fs
	}
	g = aS
	h = 1684
	i = av
	j = 0
	goto a
fi:
	k4 = m.G5
	if y == k4 {
		aM = k4
		cT = 0
		goto ak
	}
	sE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	sF = m.G17
	if sE != sF {
		goto ft
	}
	sG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if sG != 1 {
		goto fu
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eS = bK & 32
	k5 = int32(uint32(bK)>>2) & 7
	if k5 == 1 {
		goto fv
	}
	if k5 != 2 {
		goto fw
	}
	if eS == 0 {
		goto fx
	}
	if bK&64 != 0 {
		goto fy
	}
	k6 = 28
fz:
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(y+k6))))
	bL = sH
x:
	if bL == 46 {
		la = 2
		goto fA
	}
fu:
	la = 3
fA:
	aM = y
	cT = base.B2i32(2 == la)
	goto ak
ft:
	lb = 0
	sP = m.Env.PyObject_RichCompare(m, y, k3, int32(2))
	a = m.M
	lc = Fn8148(m, sP)
	a = m.M
	if lc < lb {
		g = k
		h = k2
		i = f
		j = lb
		goto a
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	aM = sQ
	cT = lc
	goto ak
fw:
	if eS == 0 {
		goto fB
	}
	if bK&64 != 0 {
		goto fC
	}
	k8 = 28
fD:
	k9 = y + k8
fE:
	sO = *(*int32)(unsafe.Add(a, uint32(k9)))
	bL = sO
	goto x
fx:
	sL = *(*int32)(unsafe.Add(a, uint32(y)+28))
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(sL))))
	bL = sM
	goto x
fv:
	if eS == 0 {
		goto fF
	}
	if bK&64 != 0 {
		goto fG
	}
	k7 = 28
fH:
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(y+k7))))
	bL = sI
	goto x
fy:
	k6 = 20
	goto fz
fF:
	sJ = *(*int32)(unsafe.Add(a, uint32(y)+28))
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(sJ))))
	bL = sK
	goto x
fG:
	k7 = 20
	goto fH
fB:
	sN = *(*int32)(unsafe.Add(a, uint32(y)+28))
	k9 = sN
	goto fE
fC:
	k8 = 20
	goto fD
fj:
	sU = m.Env.PyObject_GetAttr(m, c, lg)
	a = m.M
	eT = sU
	goto fk
fl:
	s0 = m.Env.PyObject_GetAttr(m, ai, li)
	a = m.M
	S = s0
	goto fm
fn:
	aN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aN
	bN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lm {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = lm + 1
fI:
	ln = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ln {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = ln + 1
fJ:
	eU = 2
	eV = b + 328
	lo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lo {
		at = bN
		cV = aN
		cW = eU
		cX = eV
		goto al
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = lp
	if lp != 0 {
		at = bN
		cV = aN
		cW = eU
		cX = eV
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	at = bN
	cV = aN
	cW = eU
	cX = eV
	goto al
fo:
	tb = m.Env.PyObject_GetAttr(m, aj, lw)
	a = m.M
	e1 = tb
	goto fp
bT:
	n = k
	l = f
y:
	tn = m.G31
	if l == tn {
		goto bW
	}
	to = m.G30
	if l == to {
		goto bW
	}
	tp = m.G5
	if l != tp {
		goto fK
	}
bW:
	tq = m.G31
	lM = base.B2i32(l == tq)
fL:
	if lM == 0 {
		aS = n
		av = l
		goto w
	}
	cZ = 0
	u = Fn8133(m, l, cZ, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = u
	lN = 1680
	if u == cZ {
		g = n
		h = lN
		i = l
		j = cZ
		goto a
	}
	tr = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[60])))
	if u != lO {
		goto fM
	}
	ak = u
	aP = 0
l:
	lX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lX {
		goto bX
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lY
	if lY != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	if aP != 0 {
		aS = n
		av = l
		goto w
	}
	lZ = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[28])))
	e9 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[65])))
	tG = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, tF, e9, tG)
	a = m.M
	if bQ == 0 {
		goto fN
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < l1 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = l1 + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bQ
	aQ = bQ
fP:
	tK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tL = m.G20
	if tK != tL {
		goto fQ
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l4 <= c0 {
		goto bY
	}
	if c0 <= l4>>1 {
		goto bY
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < l5 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l5 + 1
fR:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c0 + 1
	tM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tM+c0<<2))) = aQ
z:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+320))
	l9 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < l9 {
		goto bZ
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = ma
	if ma != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bZ:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = mb
	mc = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[28])))
	fd = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[59])))
	tR = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, tQ, fd, tR)
	a = m.M
	if bR == mb {
		goto fS
	}
	md = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < md {
		H = bR
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = md + 1
	H = bR
b0:
	mg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+56))
	if mh == 0 {
		goto fT
	}
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	if mi != 0 {
		goto fU
	}
fT:
	tV = *(*int32)(unsafe.Add(a, uint32(mg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tV
	tW = m.G1
	tX = m.G10
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = m.Env.PyErr_Format(m, tY, tW+67404, b+16)
	a = m.M
	m9 = n
	na = 1682
	nb = e
	nc = l
	nd = b + 316
	ne = H
	goto aN
fr:
	lH = 0
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[66])))
	tm = m.T0[lG].(func(*base.Module, int32, int32, int32) int32)(m, c, tl, e4)
	a = m.M
	if tm < lH {
		g = k
		h = e5
		i = f
		j = lH
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	lI = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lI {
		goto b1
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lJ
	if lJ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	goto bT
fK:
	lK = 0
	lL = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if lK <= lL {
		lM = lL
		goto fL
	}
	g = n
	h = 1680
	i = l
	j = lK
	goto a
fM:
	e7 = 1
	lP = m.G5
	if u == lP {
		ak = lP
		aP = e7
		goto l
	}
	ts = *(*int32)(unsafe.Add(a, uint32(u)+4))
	tt = m.G17
	if ts != tt {
		goto fV
	}
	tu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if tu != 1 {
		ak = u
		aP = e7
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	e8 = bO & 32
	lQ = int32(uint32(bO)>>2) & 7
	if lQ == 1 {
		goto fW
	}
	if lQ != 2 {
		goto fX
	}
	if e8 == 0 {
		goto fY
	}
	if bO&64 != 0 {
		goto fZ
	}
	lR = 28
f0:
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(u+lR))))
	bP = tv
A:
	if bP != 46 {
		ak = u
		aP = e7
		goto l
	}
	ak = u
	aP = 0
	goto l
fV:
	lV = 0
	tD = m.Env.PyObject_RichCompare(m, u, lO, int32(2))
	a = m.M
	lW = Fn8148(m, tD)
	a = m.M
	if lW < lV {
		g = n
		h = lN
		i = l
		j = lV
		goto a
	}
	tE = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ak = tE
	aP = base.B2i32(lW == 0)
	goto l
fX:
	if e8 == 0 {
		goto f1
	}
	if bO&64 != 0 {
		goto f2
	}
	lT = 28
f3:
	lU = u + lT
f4:
	tC = *(*int32)(unsafe.Add(a, uint32(lU)))
	bP = tC
	goto A
fY:
	tz = *(*int32)(unsafe.Add(a, uint32(u)+28))
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(tz))))
	bP = tA
	goto A
fW:
	if e8 == 0 {
		goto f5
	}
	if bO&64 != 0 {
		goto f6
	}
	lS = 28
f7:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(u+lS))))
	bP = tw
	goto A
fZ:
	lR = 20
	goto f0
f5:
	tx = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(tx))))
	bP = ty
	goto A
f6:
	lS = 20
	goto f7
f1:
	tB = *(*int32)(unsafe.Add(a, uint32(u)+28))
	lU = tB
	goto f4
f2:
	lT = 20
	goto f3
fN:
	l2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l2 == 0 {
		goto b2
	}
	tH = m.G11
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = m.Env.PyErr_GivenExceptionMatches(m, l2, tI)
	a = m.M
	if tJ != 0 {
		goto f8
	}
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = l3
	g = n
	h = 1681
	i = l
	j = l3
	goto a
b2:
	fa = Fn7969(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fa
	if fa != 0 {
		aQ = fa
		goto fP
	}
	g = n
	h = 1681
	i = l
	j = 0
	goto a
f8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b2
fQ:
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	fb = 0
	c1 = m.Env.PyObject_VectorcallMethod(m, tP, b+328, int32(-2147483646), fb)
	a = m.M
	if c1 == fb {
		ng = fb
		goto aL
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < l7 {
		goto z
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = l8
	if l8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	goto z
bY:
	l6 = 0
	tN = m.Env.PyList_Append(m, c, aQ)
	a = m.M
	if l6 <= tN {
		goto z
	}
	ng = l6
	goto aL
fS:
	me = m.Env.PyErr_Occurred(m)
	a = m.M
	if me == 0 {
		goto f9
	}
	tS = m.G11
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = m.Env.PyErr_GivenExceptionMatches(m, me, tT)
	a = m.M
	if tU == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f9:
	mf = Fn7969(m, fd)
	a = m.M
	if mf == 0 {
		goto aM
	}
	H = mf
	goto b0
fU:
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[32])))
	fe = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, l, t1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fe
	if fe == 0 {
		dg = n
		dh = 1682
		di = e
		dj = l
		dk = H
		dl = 0
		goto n
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	t3 = m.G43
	if t2 == t3 {
		goto ga
	}
	aR = 0
	mn = -2147483647
	bS = H
	mo = bm
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aR
	t4 = Fn7958(m, bS, mo, mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = t4
	if aR == 0 {
		goto am
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mp {
		goto am
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mq
	if mq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
am:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+316))
	mr = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < mr {
		goto b3
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = ms
	if ms != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	mt = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mt {
		goto b4
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = mu
	if mu != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
b4:
	bT = 1682
	c2 = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if T == c2 {
		g = n
		h = bT
		i = l
		j = c2
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	t5 = m.G21
	if mv == t5 {
		goto gc
	}
	t6 = m.G20
	if mv != t6 {
		goto gd
	}
	mw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if mw != 2 {
		bU = mw
		goto b5
	}
	mx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(mx)))
	my = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < my {
		mz = mx
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = my + 1
	t7 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	mz = t7
ge:
	fj = *(*int32)(unsafe.Add(a, uint32(mz)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < mA {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = mA + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fj
	fm = fi
b6:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	mG = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mG {
		goto b7
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = mH
	if mH != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	B = fm
an:
	mS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mS {
		goto b8
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mT
	if mT != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b8:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+316))
	mU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mU {
		goto b9
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mV
	if mV != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	uj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uk = m.G20
	if uj != uk {
		goto gg
	}
	mW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mW <= c4 {
		goto ca
	}
	if c4 <= mW>>1 {
		goto ca
	}
	mX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mX {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = mX + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c4 + 1
	ul = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ul+c4<<2))) = B
gi:
	n = B
	l = bV
	goto y
ga:
	ff = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(H)+12))
	mj = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < mj {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = mj + 1
gj:
	mk = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < mk {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = mk + 1
gk:
	ml = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ml {
		goto cb
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mm
	if mm != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cb:
	aR = fg
	mn = 2
	bS = ff
	mo = b + 328
	goto gb
cc:
	aU = bV
	aV = B
	aW = c
	aX = m4
	aY = e
	aZ = m5
	a0 = 0
	goto e
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mL
	m2 = m.G1
	if au != 0 {
		goto gm
	}
	m3 = 24710
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m2 + m3
	up = m.G25
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	ur = m.Env.PyErr_Format(m, uq, m2+49421, b+64)
	a = m.M
	goto bV
gd:
	E = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if E == 0 {
		g = n
		h = bT
		i = l
		j = c2
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+320))
	mI = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mI {
		goto cd
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mJ
	if mJ != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
cd:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fp
	uf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(uf)+112))
	au = m.T0[fq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if au == fp {
		mL = fp
		goto gp
	}
	mK = m.T0[fq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = mK
	if mK != 0 {
		goto gq
	}
	mL = 1
gp:
	mM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mM {
		goto ce
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mN
	if mN != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ce:
	mO = 0
	ug = Fn8220(m)
	a = m.M
	if ug == mO {
		goto gl
	}
	goto bV
gr:
	c3 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mE {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = mE + 1
gs:
	fl = *(*int32)(unsafe.Add(a, uint32(T)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fl
	mF = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mF {
		fm = c3
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = mF + 1
	fm = c3
	goto b6
b5:
	if bU < 3 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	t8 = m.G1
	t9 = m.G25
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_Format(m, ua, t8+98363, b+32)
	a = m.M
	g = n
	h = bT
	i = l
	j = c2
	goto a
gc:
	mB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if mB == 2 {
		goto gr
	}
	bU = mB
	goto b5
gt:
	fk = 0
	if bU < fk {
		g = n
		h = bT
		i = l
		j = fk
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU
	mC = m.G1
	if bU == 1 {
		goto gu
	}
	mD = 24710
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mC + mD
	uc = m.G25
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.Env.PyErr_Format(m, ud, mC+49421, b+48)
	a = m.M
	g = n
	h = bT
	i = l
	j = fk
	goto a
gu:
	mD = 98896
	goto gv
gq:
	mP = 0
	uh = m.T0[fq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	ui = Fn8223(m, uh, 2)
	a = m.M
	if !(mP <= ui) {
		b4 = n
		b5 = 1682
		b6 = e
		b7 = l
		b8 = au
		b9 = E
		ca = 0
		cb = mP
		goto O
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mQ {
		B = au
		goto an
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mR
	if mR != 0 {
		B = au
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	B = au
	goto an
gg:
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	mZ = 0
	c5 = m.Env.PyObject_VectorcallMethod(m, uo, b+328, int32(-2147483646), mZ)
	a = m.M
	if c5 != 0 {
		goto gw
	}
	m4 = 1683
	m5 = mZ
	goto cc
ca:
	mY = 0
	um = m.Env.PyList_Append(m, c, B)
	a = m.M
	if mY <= um {
		n = B
		l = bV
		goto y
	}
	m4 = 1683
	m5 = mY
	goto cc
gw:
	m0 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < m0 {
		n = B
		l = bV
		goto y
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = m1
	if m1 != 0 {
		n = B
		l = bV
		goto y
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	goto gi
gm:
	m3 = 98896
	goto gn
fs:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m6 {
		fs = fr
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = m6 + 1
	us = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fs = us
gx:
	*(*int32)(unsafe.Add(a, uint32(fs)+16)) = c
	m7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= m7 {
		fQ = aS
		de = av
		df = fs
		goto Q
	}
	ol = m7
	om = aS
	fP = av
	goto aw
cI:
	c6 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	no = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < no {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = no + 1
gy:
	np = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < np {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = np + 1
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c7
	nq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nq {
		goto cf
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nr
	if nr != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cf:
	aT = c6
	ns = b + 328
	bW = c7
	nt = 2
	goto cJ
cL:
	F = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if F == 0 {
		o = d
		p = c8
		q = c
		r = aw
		s = e
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+320))
	nM = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < nM {
		goto cg
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = nN
	if nN != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
cg:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fF
	uG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(uG)+112))
	db = m.T0[fG].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = db
	if db == fF {
		nO = fF
		goto gA
	}
	fH = m.T0[fG].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fH
	if fH != 0 {
		goto gB
	}
	nO = 1
gA:
	nP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nP {
		goto ch
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = nQ
	if nQ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ch:
	nR = 0
	uH = Fn8220(m)
	a = m.M
	if uH != 0 {
		o = d
		p = nR
		q = c
		r = aw
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = nO
	nS = m.G1
	if db != 0 {
		goto gC
	}
	nT = 24710
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = nS + nT
	uI = m.G25
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	uK = m.Env.PyErr_Format(m, uJ, nS+49421, b+256)
	a = m.M
	o = d
	p = nR
	q = c
	r = aw
	s = e
	goto b
gE:
	bY = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bY
	nI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nI {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = nI + 1
gF:
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bZ
	nJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < nJ {
		fB = bY
		fC = bZ
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nJ + 1
	fB = bY
	fC = bZ
	goto aF
aE:
	if bX < 3 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	uz = m.G1
	uA = m.G25
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_Format(m, uB, uz+98363, b+224)
	a = m.M
	o = d
	p = c8
	q = c
	r = aw
	s = e
	goto b
cK:
	nF = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if nF == 2 {
		goto gE
	}
	bX = nF
	goto aE
gG:
	fA = 0
	if bX < fA {
		o = d
		p = fA
		q = c
		r = aw
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bX
	nG = m.G1
	if bX == 1 {
		goto gH
	}
	nH = 24710
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nG + nH
	uD = m.G25
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = m.Env.PyErr_Format(m, uE, nG+49421, b+240)
	a = m.M
	o = d
	p = fA
	q = c
	r = aw
	s = e
	goto b
gH:
	nH = 98896
	goto gI
gB:
	nU = 0
	uL = m.T0[fG].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	uM = Fn8223(m, uL, 2)
	a = m.M
	if nU <= uM {
		goto cH
	}
	nV = d
	nW = nU
	nX = 1661
	nY = e
	nZ = F
	goto aB
gC:
	nT = 98896
	goto gD
az:
	uY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uZ = m.G20
	if uY != uZ {
		goto gJ
	}
	oe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oe <= dc {
		goto ci
	}
	if dc <= oe>>1 {
		goto ci
	}
	of = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < of {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = of + 1
gK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc + 1
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(u0+dc<<2))) = z
B:
	fN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fN
	if fN != 0 {
		goto gL
	}
	g = z
	h = 1665
	i = V
	j = 0
	goto a
cE:
	ob = 0
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[64])))
	uX = m.T0[n9].(func(*base.Module, int32, int32, int32) int32)(m, z, uW, n6)
	a = m.M
	if uX < ob {
		g = z
		h = fJ
		i = V
		j = ob
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+320))
	oc = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < oc {
		goto cj
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = od
	if od != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	goto az
cF:
	oa = 11081
	goto cG
gJ:
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = c
	fM = 0
	dd = m.Env.PyObject_VectorcallMethod(m, u3, b+328, int32(-2147483646), fM)
	a = m.M
	if dd == fM {
		on = fM
		goto av
	}
	oh = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < oh {
		goto B
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = oi
	if oi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	goto B
ci:
	og = 0
	u1 = m.Env.PyList_Append(m, c, z)
	a = m.M
	if og <= u1 {
		goto B
	}
	on = og
	goto av
gL:
	oj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oj {
		fO = fN
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = oj + 1
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fO = u4
gM:
	*(*int32)(unsafe.Add(a, uint32(fO)+16)) = c
	ok = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= ok {
		fQ = z
		de = V
		df = fO
		goto Q
	}
	ol = ok
	om = z
	fP = V
	goto aw
}
func Fn9233(m *base.Module, l0 int32) int32 {
	a := m.M
	var jn, g, jo, cO, jp, jq, jr, cP, cQ, bN, bY, cR, cS, cT, cU, cV int32
	var cW, bZ, js, jt, ju, jv, b0, cX, b1, cY, jw, cZ, b2, jx, c0, jy int32
	var c1, c2, c3, c4, c5, c6, c7, b3, E, a8, c8, c9, b4, jz, jA, aN int32
	var bO, aw, jB, jC, da, db, jD, dc, dd, b5, a9, jE, jF, b6, bP, b7 int32
	var b8, bQ, bR, b9, ca, bS, cb, jG, jH, de, df, bT, jI, bU, dg, dh int32
	var jJ, di, dj, cc, bV, dk, jK, dl, dm, cd, ce, dn, do, dp, dq, dr int32
	var cf, cg, jL, jM, jN, ds, L, jO, dt, jP, du, aO, jQ, dv, jR, dw int32
	var jS, dx, jT, dy, jU, dz, jV, jW, dA, ba, dB, dC, dD, dE, jX, jY int32
	var dF, jZ, j0, ch, j1, dG, j2, j3, j4, ci, j5, j6, j7, j8, cj, j9 int32
	var ka, dH, kb, kc, kd, ke, kf, kg, kh, ki, J, kj, ck, kk, kl, km int32
	var aP, dI, dJ, kn, ko, kp, dK, dL, dM, cl, kq, kr, aQ, dN, ks, kt int32
	var ku, dO, dP, dQ, cm, kv, kw, aR, dR, kx, ky, kz, dS, dT, dU, cn int32
	var kA, kB, aS, dV, kC, kD, kE, dW, dX, dY, bW, kF, kG, aT, dZ, kH int32
	var kI, kJ, d0, d1, d2, d3, kK, kL, ax, d4, kM, d5, aU, d6, d7, kN int32
	var kO, kP, d8, d9, ea, eb, ec, kQ, kR, ay, ed, kS, kT, aV, ee, ef int32
	var kU, kV, kW, eg, eh, ei, ej, kX, kY, W, kZ, ek, k0, el, k1, k2 int32
	var az, em, en, eo, ep, k3, k4, k5, eq, er, co, k6, k7, k8, k9, cp int32
	var la, lb, lc, ld, cq, le, lf, lg, lh, cr, li, lj, lk, ll, cs, lm int32
	var ln, lo, lp, ct, lq, lr, ls, lt, cu, lu, lv, lw, lx, es, ly, lz int32
	var bb, lA, lB, aW, et, eu, ev, ew, lC, lD, lE, ex, ey, ez, lF, lG int32
	var bc, lH, lI, aX, eA, eB, eC, eD, lJ, lK, lL, eE, eF, lM, lN, X int32
	var lO, eG, lP, eH, lQ, lR, I, eI, eJ, lS, lT, Y, lU, eK, lV, eL int32
	var lW, lX, N, eM, eN, eO, lY, lZ, Z, l1, eP, l2, eQ, l3, l4, aA int32
	var eR, eS, bd, eT, eU, eV, eW, l5, l6, aY, eX, eY, eZ, e0, e1, e2 int32
	var l7, l8, l9, e3, e4, ma, mb, aa, mc, e5, md, e6, me, mf, aZ, e7 int32
	var e8, mg, mh, a0, e9, fa, fb, fc, mi, mj, mk, fd, fe, ml, mm, ab int32
	var mn, ff, mo, fg, mp, mq, a1, fh, fi, mr, ms, a2, fj, fk, cv, fl int32
	var mt, mu, mv, fm, fn, mw, mx, ac, my, fo, mz, fp, mA, mB, O, fq int32
	var fr, mC, fs, mD, ft, mE, mF, aB, cw, fu, fv, fw, fx, mG, mH, mI int32
	var fy, fz, be, mJ, mK, mL, mM, aC, mN, fA, fB, mO, mP, mQ, fC, fD int32
	var bf, mR, mS, mT, mU, ad, mV, mW, cx, fE, fF, fG, mX, mY, mZ, fH int32
	var fI, fJ, cy, m0, fK, m1, f, fL, bg, m2, m3, m4, m5, P, m6, m7 int32
	var cz, fM, m8, m9, na, fN, nb, nc, fO, fP, fQ, fR, fS, bh, nd, ne int32
	var nf, ng, ae, nh, ni, nj, nk, fT, nl, nm, fU, fV, fW, fX, fY, bi int32
	var nn, no, np, nq, af, nr, ns, nt, nu, fZ, nv, nw, f0, f1, f2, f3 int32
	var f4, bj, nx, ny, nz, nA, Q, nB, nC, cA, f5, nD, nE, nF, f6, nG int32
	var nH, f7, f8, f9, ga, gb, bk, nI, nJ, nK, nL, ag, nM, nN, nO, nP int32
	var gc, nQ, nR, gd, ge, gf, gg, gh, bl, nS, nT, nU, nV, R, nW, nX int32
	var cB, gi, nY, nZ, n0, gj, n1, n2, gk, gl, gm, gn, gp, bm, n3, n4 int32
	var n5, n6, ah, n7, n8, n9, oa, gq, ob, oc, gr, gs, gt, gu, gv, od int32
	var oe, gw, of, aD, og, gx, gy, oh, oi, oj, gz, gA, gB, gC, gD, cC int32
	var ok, gE, ol, e, gF, bn, om, on, oo, op, ai, oq, or, os, ot, gG int32
	var ou, ov, gH, gI, gJ, gK, gL, bo, ow, ox, oy, oz, aj, oA, oB, oC int32
	var oD, gM, oE, oF, gN, gO, gP, gQ, gR, bp, oG, oH, oI, oJ, ak, oK int32
	var oL, oM, oN, gS, oO, oP, gT, gU, gV, gW, gX, bq, oQ, oR, oS, oT int32
	var al, oU, oV, oW, oX, gY, oY, oZ, gZ, g0, g1, g2, g3, br, o0, o1 int32
	var o2, o3, am, o4, o5, o6, o7, g4, o8, o9, g5, g6, g7, g8, g9, bs int32
	var pa, pb, pc, pd, an, pe, pf, pg, ph, ha, pi, pj, hb, hc, hd, he int32
	var hf, bt, pk, pl, pm, pn, ao, po, pp, pq, pr, hg, ps, pt, hh, hi int32
	var hj, hk, hl, bu, pu, pv, pw, px, ap, py, pz, pA, pB, hm, pC, pD int32
	var hn, ho, hp, hq, hr, bv, pE, pF, pG, pH, aq, pI, pJ, pK, pL, hs int32
	var pM, pN, ht, hu, hv, hw, hx, pO, pP, hy, pQ, aE, pR, cD, hz, pS int32
	var pT, pU, hA, hB, hC, hD, pV, B, hE, h, hF, hG, i, hH, hI, pW int32
	var d, hJ, hK, pX, pY, hL, hM, cE, j, hN, bw, pZ, p0, p1, p2, K int32
	var p3, p4, p5, cF, hO, p6, p7, p8, hP, p9, qa, hQ, hR, hS, hT, bx int32
	var qb, qc, qd, qe, ar, qf, qg, qh, qi, hU, qj, qk, hV, hW, hX, hY int32
	var by, ql, qm, qn, qo, S, qp, qq, cG, hZ, qr, qs, qt, h0, qu, qv int32
	var h1, h2, h3, h4, bz, qw, qx, qy, qz, T, qA, qB, qC, qD, qE, h5 int32
	var qF, qG, h6, h7, h8, h9, bA, qH, qI, qJ, qK, as, qL, qM, qN, qO int32
	var ia, qP, qQ, ib, ic, id, ie, bB, qR, qS, qT, qU, at, qV, qW, qX int32
	var qY, ig, qZ, q0, ih, ii, ij, ik, bC, q1, q2, q3, q4, U, q5, q6 int32
	var cH, il, q7, q8, q9, im, ra, rb, in, io, ip, iq, bD, rc, rd, re int32
	var rf, au, rg, rh, ri, rj, ir, rk, rl, is, it, iu, iv, bE, rm, rn int32
	var ro, rp, V, rq, rr, rs, rt, ru, iw, rv, rw, ix, iy, iz, rx, ry int32
	var av, rz, iA, iB, iC, iD, rA, rB, rC, iE, iF, iG, iH, iI, iJ, iK int32
	var iL, a3, iM, iN, rD, rE, rF, iO, iP, iQ, C, D, iR, iS, F, G int32
	var H, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, cI, q, r, s, t int32
	var u, w, v, x, y, z, A, i3, i4, k, l, n, o, p, i5, i6 int32
	var bF, bG, bH, bI, cJ, aF, aG, aH, aI, aJ, i7, i8, bJ, bK, bL, bM int32
	var a4, a5, a6, a7, i9, ja, aK, aL, aM, jb, jc, jd, je, jf, rG, rH int32
	var rI, cK, cL, jg, jh, b, c, rJ, ji, rK, rL, cM, jj, bX, rM, jk int32
	var jl, rN, rO, rP, rQ, rR, rS, jm, cN int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jw, mN, mV, m6, nh, nr, nB, nM, nW, n7, og, oq, oA, oK, oU, o4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pe, po, py, pI, pR, p3, p4, qf, qp, qA, qB, qL, qV, q5, rg, rq
	_, _ = rr, rz
	jn = m.G0
	g = jn - 256
	m.G0 = g
	jo = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[67])))
	if cO == 0 {
		goto aV
	}
	if cO != l0 {
		goto aW
	}
	cN = 0
o:
	m.G0 = g + 256
	return cN
aV:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cP {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cP + 1
aX:
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[67]))) = l0
	bN = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[68]))) = bN
	bY = 0
	if bN != 0 {
		goto aY
	}
	b = bY
	c = 1
a:
	rJ = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[67])))
	if ji == 0 {
		goto aZ
	}
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[68])))
	if b^1|base.B2i32(rL == 0) != 0 {
		bX = ji
		goto a0
	}
	cM = m.G1
	Fn9254(m, cM+35931, c, cM+1766)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[67])))
	if jj == 0 {
		goto h
	}
	bX = jj
a0:
	rM = m.G1
	*(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[67]))) = 0
	jk = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jk {
		goto h
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jl
	if jl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
h:
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[67])))
	if rS != 0 {
		goto a1
	}
	jm = -1
a2:
	cN = jm
	goto o
aW:
	jp = m.G1
	jq = m.G6
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	m.Env.PyErr_SetString(m, jr, jp+96275)
	a = m.M
	cN = -1
	goto o
aY:
	cR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cR {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cR + 1
a3:
	cS = m.G1
	cT = m.Env.PyImport_AddModuleRef(m, cS+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[69]))) = cT
	if cT == 0 {
		b = bY
		c = 1
		goto a
	}
	cU = m.G1
	cV = m.Env.PyImport_AddModuleRef(m, cU+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[70]))) = cV
	if cV == 0 {
		b = bY
		c = 1
		goto a
	}
	cW = 0
	bZ = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[67])))
	jt = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[69])))
	ju = m.Env.PyObject_SetAttrString(m, js, bZ+83040, jt)
	a = m.M
	if !(cW <= ju) {
		b = cW
		c = 1
		goto a
	}
	jv = m.G7
	b0 = *(*int32)(unsafe.Add(a, uint32(jv)))
	if b0&-65536 == 51314688 {
		goto a4
	}
	cX = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(b0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(b0)>>(uint(cX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b1 + 35936
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b1 + 50801
	cY = g + 48
	jw = m.Env.PyOS_snprintf(m, cY, int32(200), b1+74492, g+cX)
	a = m.M
	cZ = 1
	b2 = 0
	jx = m.Env.PyErr_WarnEx(m, b2, cY, cZ)
	a = m.M
	if jx < b2 {
		b = b2
		c = cZ
		goto a
	}
a4:
	c0 = 0
	jy = m.G1
	c1 = m.Env.PyTuple_New(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[71]))) = c1
	if c1 == 0 {
		b = c0
		c = 1
		goto a
	}
	c2 = 0
	c3 = m.G1
	c4 = m.Env.PyBytes_FromStringAndSize(m, c3+98896, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[72]))) = c4
	if c4 == 0 {
		b = c2
		c = 1
		goto a
	}
	c5 = 0
	c6 = m.G1
	c7 = m.Env.PyUnicode_FromStringAndSize(m, c6+98896, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[73]))) = c7
	if c7 == 0 {
		b = c5
		c = 1
		goto a
	}
	b3 = 0
	E = m.Env.PyBytes_FromStringAndSize(m, b3, int32(5425))
	a = m.M
	if E == b3 {
		b = b3
		c = 1
		goto a
	}
	a8 = E + 16
	c8 = 0
	c9 = c8
	b4 = c8
a5:
	jz = m.G1
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz+566400+b4))))
	aN = c9
	bO = jA | 65280
	aw = b4 + 1
a6:
	if bO&1 == 0 {
		goto a7
	}
	jB = m.G1
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB+566400+aw))))
	*(*uint8)(unsafe.Add(a, uint32(a8+aN))) = uint8(jC)
	da = 1
	bQ = aN + da
	bR = aw + da
a8:
	if 5425 <= uint32(bQ) {
		goto a9
	}
	if bO&512 == 0 {
		c9 = bQ
		b4 = bR
		goto a5
	}
	aN = bQ
	bO = int32(uint32(bO) >> 1)
	aw = bR
	goto a6
a9:
	if bR != 3897 {
		goto ba
	}
	b9 = 0
	ca = b9
	bS = b9
	cb = b9
bb:
	jG = m.G1
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(jG+565328+bS))))
	de = jH & 511
	df = 0
	bT = m.Env.PyUnicode_DecodeUTF8(m, a8+ca, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bT
	if bT == df {
		bU = bT
		goto p
	}
	if uint32(cb) < 28 {
		bU = bT
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bU = jI
p:
	if bU != 0 {
		goto bc
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dg {
		goto q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	b = 0
	c = 1
	goto a
a7:
	db = aw + 2
	jD = m.G1
	dc = jD + 566400 + aw
	dd = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	b5 = dd & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(dc+1))))
	if dd <= -1 {
		goto bd
	}
	b6 = db
	bP = a9
	b7 = b5
r:
	b8 = bP + 3
	if b8 == 0 {
		goto be
	}
	base.MemoryCopy(m, a8+aN, a8+(aN-(b7+bP))+-3, b8)
be:
	bQ = b8 + aN
	bR = b6
	goto a8
bd:
	if !(base.I32_extend8_s(a9) < 0) {
		b6 = db
		bP = a9 & 31
		b7 = a9<<2&384 + b5
		goto r
	}
	jE = m.G1
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(jE+566400+aw+2))))
	b6 = aw + 3
	bP = jF
	b7 = a9<<7&16256 + b5
	goto r
ba:
	rG = m.G1
	rH = m.G6
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	m.Env.PyErr_SetString(m, rI, rG+73750)
	a = m.M
	cK = 0
	cL = 1
	jg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jg {
		b = cK
		c = cL
		goto a
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jh
	if jh != 0 {
		b = cK
		c = cL
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	b = cK
	c = cL
	goto a
bf:
	cc = di
	bV = -120
bg:
	dk = m.G1
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(dk+566272+bV+120))))
	dl = jK & 1023
	dm = m.Env.PyBytes_FromStringAndSize(m, a8+cc, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk+848532+bV+1356))) = dm
	if dm != 0 {
		goto bh
	}
	cd = 0
	ce = 1
	dn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dn {
		b = cd
		c = ce
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = do
	if do != 0 {
		b = cd
		c = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	b = cd
	c = ce
	goto a
bc:
	jJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jJ+848532+bS+304))) = bU
	di = ca + de
	dj = cb + 1
	if dj != 233 {
		ca = di
		bS = bS + 4
		cb = dj
		goto bb
	}
	goto bf
bi:
	dq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	cf = 304
bj:
	cg = 1
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL+848532+cf)))
	jN = m.Env.PyObject_Hash(m, jM)
	a = m.M
	if jN == -1 {
		goto bk
	}
	ds = cf + 4
	if ds == 1356 {
		goto bl
	}
	cf = ds
	goto bj
bh:
	dp = bV + 4
	if dp != 0 {
		cc = cc + dl
		bV = dp
		goto bg
	}
	goto bi
bl:
	L = 0
	jO = m.G1
	dt = m.Env.PyLong_FromLong(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[74]))) = dt
	if dt == L {
		b = L
		c = cg
		goto a
	}
	jP = m.G1
	du = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[75]))) = du
	if du == 0 {
		b = L
		c = cg
		goto a
	}
	aO = 1
	jQ = m.G1
	dv = m.Env.PyLong_FromLong(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[76]))) = dv
	if dv == 0 {
		b = L
		c = aO
		goto a
	}
	jR = m.G1
	dw = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[77]))) = dw
	if dw == 0 {
		b = L
		c = aO
		goto a
	}
	jS = m.G1
	dx = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[78]))) = dx
	if dx == 0 {
		b = L
		c = aO
		goto a
	}
	jT = m.G1
	dy = m.Env.PyLong_FromLong(m, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[79]))) = dy
	if dy == 0 {
		b = L
		c = aO
		goto a
	}
	jU = m.G1
	dz = m.Env.PyLong_FromLong(m, int32(1000000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[80]))) = dz
	if dz == 0 {
		b = L
		c = aO
		goto a
	}
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV != 0 {
		goto f
	}
	jW = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = jW
	dA = 1
	ba = m.Env.PyTuple_Pack(m, dA, g)
	a = m.M
	if ba == 0 {
		goto bm
	}
	dB = m.G1
	dC = Fn9234(m, 0, dB+756912, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[81]))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dD {
		dF = dC
		goto bn
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dE
	if dE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bo:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[81])))
	dF = jY
bn:
	if dF != 0 {
		goto t
	}
bm:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto t
	}
	b = 1
	c = dA
	goto a
bk:
	b = 0
	c = cg
	goto a
f:
	jf = 1
	b = jf
	c = jf
	goto a
t:
	j0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j0 != 0 {
		goto f
	}
	ch = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[81])))
	dG = Fn9234(m, j1, ch+757000, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[82]))) = dG
	if dG != 0 {
		goto bp
	}
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 != 0 {
		goto f
	}
bp:
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[83])))
	if j4 == 0 {
		goto bq
	}
	ci = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[67])))
	j6 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[84])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[85])))
	j8 = m.Env.PyObject_SetAttr(m, j5, j6, j7)
	a = m.M
	if j8 < 0 {
		goto f
	}
bq:
	cj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cj == 0 {
		goto f
	}
	j9 = m.G1
	ka = m.Env.PyDict_GetItemString(m, cj, j9+35936)
	a = m.M
	if ka != 0 {
		goto br
	}
	dH = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[67])))
	kc = m.Env.PyDict_SetItemString(m, cj, dH+35936, kb)
	a = m.M
	if kc < 0 {
		goto f
	}
br:
	kd = Fn9235(m)
	a = m.M
	if kd < 0 {
		goto f
	}
	ke = Fn9236(m)
	a = m.M
	if ke < 0 {
		goto f
	}
	kf = Fn9237(m)
	a = m.M
	if kf < 0 {
		goto f
	}
	kg = Fn9238(m)
	a = m.M
	if kg < 0 {
		goto f
	}
	kh = Fn9239(m)
	a = m.M
	if kh < 0 {
		goto f
	}
	ki = Fn9240(m)
	a = m.M
	if ki < 0 {
		goto f
	}
	J = 1
	kj = Fn9241(m)
	a = m.M
	if !(0 <= kj) {
		b = J
		c = 1
		goto a
	}
	ck = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = km
	aP = Fn9242(m, g+48, 3)
	a = m.M
	if aP == 0 {
		b = J
		c = 7
		goto a
	}
	dI = 0
	dJ = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[68])))
	ko = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[89])))
	kp = m.Env.PyDict_SetItem(m, kn, ko, aP)
	a = m.M
	if dI <= kp {
		goto bs
	}
	dK = 0
	q = 7
	r = aP
	s = dI
	t = dK
	u = dK
c:
	w = q
	v = r
	x = s
	y = t
	z = u
	A = 0
e:
	i3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i3 {
		goto u
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i4
	if i4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if x == 0 {
		bF = w
		bG = y
		bH = z
		bI = A
		goto j
	}
	k = w
	l = x
	n = y
	o = z
	p = A
b:
	i5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i5 {
		bF = k
		bG = n
		bH = o
		bI = p
		goto j
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i6
	if i6 != 0 {
		bF = k
		bG = n
		bH = o
		bI = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bF = k
	bG = n
	bH = o
	bI = p
j:
	cJ = 0
	if bG == cJ {
		bJ = bF
		bK = cJ
		bL = bH
		bM = bI
		goto k
	}
	aF = bF
	aG = cJ
	aH = bG
	aI = bH
	aJ = bI
i:
	i7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i7 {
		bJ = aF
		bK = aG
		bL = aI
		bM = aJ
		goto k
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i8
	if i8 != 0 {
		bJ = aF
		bK = aG
		bL = aI
		bM = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	bJ = aF
	bK = aG
	bL = aI
	bM = aJ
k:
	if bL == 0 {
		aK = bJ
		aL = bK
		aM = bM
		goto l
	}
	a4 = bJ
	a5 = bK
	a6 = bL
	a7 = bM
m:
	i9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i9 {
		aK = a4
		aL = a5
		aM = a7
		goto l
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ja
	if ja != 0 {
		aK = a4
		aL = a5
		aM = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aK = a4
	aL = a5
	aM = a7
l:
	if aL == 0 {
		goto n
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jb {
		goto n
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jc
	if jc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n:
	if aM == 0 {
		b = J
		c = aK
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jd {
		b = J
		c = aK
		goto a
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = je
	if je != 0 {
		b = J
		c = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	b = J
	c = aK
	goto a
bs:
	dL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
v:
	cl = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[90])))
	aQ = Fn9243(m, kr, cl, cl)
	a = m.M
	if aQ == 0 {
		b = J
		c = 13
		goto a
	}
	dN = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[68])))
	kt = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[90])))
	ku = m.Env.PyDict_SetItem(m, ks, kt, aQ)
	a = m.M
	if !(0 <= ku) {
		dO = 0
		q = 13
		r = aQ
		s = cl
		t = dO
		u = dO
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dP {
		goto w
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dQ
	if dQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
w:
	cm = 0
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[91])))
	aR = Fn9243(m, kw, cm, cm)
	a = m.M
	if aR == 0 {
		b = J
		c = 14
		goto a
	}
	dR = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[68])))
	ky = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[91])))
	kz = m.Env.PyDict_SetItem(m, kx, ky, aR)
	a = m.M
	if !(0 <= kz) {
		dS = 0
		q = 14
		r = aR
		s = cm
		t = dS
		u = dS
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dT {
		goto x
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dU
	if dU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
x:
	cn = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[92])))
	aS = Fn9243(m, kB, cn, cn)
	a = m.M
	if aS == 0 {
		b = J
		c = 16
		goto a
	}
	dV = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[68])))
	kD = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[93])))
	kE = m.Env.PyDict_SetItem(m, kC, kD, aS)
	a = m.M
	if !(0 <= kE) {
		dW = 0
		q = 16
		r = aS
		s = cn
		t = dW
		u = dW
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dX {
		goto y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dY
	if dY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
y:
	bW = 0
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[94])))
	aT = Fn9243(m, kG, bW, bW)
	a = m.M
	if aT == 0 {
		b = J
		c = 17
		goto a
	}
	dZ = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[68])))
	kI = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[93])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, aT)
	a = m.M
	if !(0 <= kJ) {
		d0 = 0
		q = 17
		r = aT
		s = bW
		t = d0
		u = d0
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d1 {
		goto z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d2
	if d2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
z:
	d3 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[96])))
	ax = Fn9243(m, kL, g+48, 1)
	a = m.M
	if ax == 0 {
		b = 1
		c = 19
		goto a
	}
	d4 = 19
	kM = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[95])))
	aU = Fn9244(m, ax, d5)
	a = m.M
	if aU == 0 {
		d6 = 0
		q = d4
		r = ax
		s = bW
		t = d6
		u = d6
		goto c
	}
	d7 = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[68])))
	kP = m.Env.PyDict_SetItem(m, kO, d5, aU)
	a = m.M
	if !(d7 <= kP) {
		q = d4
		r = ax
		s = aU
		t = d7
		u = 0
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d8 {
		goto A
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d9
	if d9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
A:
	ea = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	ec = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[93])))
	ay = Fn9243(m, kR, g+48, 1)
	a = m.M
	if ay == 0 {
		b = 1
		c = 20
		goto a
	}
	ed = 20
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[97])))
	aV = Fn9244(m, ay, kT)
	a = m.M
	if aV == 0 {
		i1 = ed
		i2 = ay
		goto C
	}
	ee = 0
	ef = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[68])))
	kV = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[98])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, aV)
	a = m.M
	if ee <= kW {
		goto bt
	}
	q = ed
	r = ay
	s = aV
	t = ee
	u = 0
	goto c
C:
	cI = 0
	q = i1
	r = i2
	s = cI
	t = cI
	u = cI
	goto c
bt:
	eg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eg {
		goto D
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eh
	if eh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
D:
	ei = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ei {
		goto E
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ej
	if ej != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[98])))
	W = Fn9245(m, kY)
	a = m.M
	if W == 0 {
		b = 1
		c = 21
		goto a
	}
	kZ = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[99])))
	k0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	el = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if el == 0 {
		goto bu
	}
	k1 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, W, ek)
	a = m.M
	az = k1
bv:
	if az != 0 {
		goto bw
	}
	i1 = 21
	i2 = W
	goto C
bu:
	k2 = m.Env.PyObject_GetAttr(m, W, ek)
	a = m.M
	az = k2
	goto bv
bw:
	em = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < em {
		goto F
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = en
	if en != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	eo = 0
	ep = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[68])))
	k4 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[99])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, az)
	a = m.M
	if eo <= k5 {
		goto bx
	}
	F = 21
	G = az
	H = eo
g:
	iT = 0
	k = F
	l = G
	n = H
	o = iT
	p = iT
	goto b
G:
	b = 1
	c = 35
	goto a
H:
	i0 = 0
	aF = iX
	aG = i0
	aH = iY
	aI = i0
	aJ = iZ
	goto i
I:
	iW = 0
	a4 = iU
	a5 = iW
	a6 = iV
	a7 = iW
	goto m
J:
	b = 1
	c = 48
	goto a
K:
	b = 1
	c = 52
	goto a
bx:
	eq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eq {
		goto L
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = er
	if er != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
L:
	co = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[68])))
	k7 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[100])))
	k8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[101])))
	k9 = m.Env.PyDict_SetItem(m, k6, k7, k8)
	a = m.M
	if !(0 <= k9) {
		b = 1
		c = 23
		goto a
	}
	cp = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[68])))
	lb = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[102])))
	lc = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[103])))
	ld = m.Env.PyDict_SetItem(m, la, lb, lc)
	a = m.M
	if !(0 <= ld) {
		b = 1
		c = 24
		goto a
	}
	cq = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[68])))
	lf = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[104])))
	lg = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[105])))
	lh = m.Env.PyDict_SetItem(m, le, lf, lg)
	a = m.M
	if !(0 <= lh) {
		b = 1
		c = 25
		goto a
	}
	cr = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[68])))
	lj = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[106])))
	lk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[107])))
	ll = m.Env.PyDict_SetItem(m, li, lj, lk)
	a = m.M
	if !(0 <= ll) {
		b = 1
		c = 26
		goto a
	}
	cs = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[68])))
	ln = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[108])))
	lo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[109])))
	lp = m.Env.PyDict_SetItem(m, lm, ln, lo)
	a = m.M
	if !(0 <= lp) {
		b = 1
		c = 27
		goto a
	}
	ct = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[68])))
	lr = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[110])))
	ls = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[79])))
	lt = m.Env.PyDict_SetItem(m, lq, lr, ls)
	a = m.M
	if !(0 <= lt) {
		b = 1
		c = 28
		goto a
	}
	cu = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[68])))
	lv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[111])))
	lw = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[112])))
	lx = m.Env.PyDict_SetItem(m, lu, lv, lw)
	a = m.M
	if !(0 <= lx) {
		b = 1
		c = 29
		goto a
	}
	es = 31
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[99])))
	bb = Fn9245(m, lz)
	a = m.M
	if bb == 0 {
		b = 1
		c = es
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = lB
	aW = Fn9246(m, bb, g+52, -2147483647)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < et {
		goto M
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eu
	if eu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
M:
	if aW == 0 {
		b = 1
		c = es
		goto a
	}
	ev = 0
	ew = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[68])))
	lD = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[114])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aW)
	a = m.M
	if !(ev <= lE) {
		F = 31
		G = aW
		H = ev
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ex {
		goto N
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ey
	if ey != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
N:
	ez = 32
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[99])))
	bc = Fn9245(m, lG)
	a = m.M
	if bc == 0 {
		b = 1
		c = ez
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = lI
	aX = Fn9246(m, bc, g+52, -2147483647)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eA {
		goto O
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eB
	if eB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
O:
	if aX == 0 {
		b = 1
		c = ez
		goto a
	}
	eC = 0
	eD = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[68])))
	lK = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[116])))
	lL = m.Env.PyDict_SetItem(m, lJ, lK, aX)
	a = m.M
	if !(eC <= lL) {
		F = 32
		G = aX
		H = eC
		goto g
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
P:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[90])))
	X = Fn9245(m, lN)
	a = m.M
	if X == 0 {
		goto G
	}
	lO = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[117])))
	lP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if eH == 0 {
		goto by
	}
	lQ = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, X, eG)
	a = m.M
	I = lQ
bz:
	if I != 0 {
		goto bA
	}
	iX = 35
	iY = X
	iZ = 0
	goto H
by:
	lR = m.Env.PyObject_GetAttr(m, X, eG)
	a = m.M
	I = lR
	goto bz
bA:
	eI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eI {
		goto Q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eJ
	if eJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[90])))
	Y = Fn9245(m, lT)
	a = m.M
	if Y == 0 {
		iU = 43
		iV = I
		goto I
	}
	lU = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[118])))
	lV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if eL == 0 {
		goto bB
	}
	lW = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, Y, eK)
	a = m.M
	N = lW
bC:
	if N != 0 {
		goto bD
	}
	eM = 0
	aF = 43
	aG = eM
	aH = Y
	aI = I
	aJ = eM
	goto i
bB:
	lX = m.Env.PyObject_GetAttr(m, Y, eK)
	a = m.M
	N = lX
	goto bC
bD:
	eN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eN {
		goto R
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eO
	if eO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
R:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[90])))
	Z = Fn9245(m, lZ)
	a = m.M
	if Z == 0 {
		a4 = 43
		a5 = N
		a6 = I
		a7 = 0
		goto m
	}
	l1 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[119])))
	l2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if eQ == 0 {
		goto bE
	}
	l3 = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, Z, eP)
	a = m.M
	aA = l3
bF:
	if aA != 0 {
		goto bG
	}
	aF = 43
	aG = N
	aH = Z
	aI = I
	aJ = 0
	goto i
bE:
	l4 = m.Env.PyObject_GetAttr(m, Z, eP)
	a = m.M
	aA = l4
	goto bF
bG:
	eR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eR {
		goto S
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eS
	if eS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	bd = Fn9247(m, N, aA)
	a = m.M
	if bd == 0 {
		a4 = 43
		a5 = N
		a6 = I
		a7 = aA
		goto m
	}
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		goto T
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	eV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eV {
		goto U
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eW
	if eW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = l6
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bd
	aY = Fn9246(m, I, g+52, -2147483646)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eX {
		goto V
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eY
	if eY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
V:
	eZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eZ {
		goto W
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e0
	if e0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	if aY == 0 {
		goto G
	}
	e1 = 0
	e2 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[68])))
	l8 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[121])))
	l9 = m.Env.PyDict_SetItem(m, l7, l8, aY)
	a = m.M
	if !(e1 <= l9) {
		F = 35
		G = aY
		H = e1
		goto g
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
X:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[90])))
	aa = Fn9245(m, mb)
	a = m.M
	if aa == 0 {
		goto J
	}
	mc = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[117])))
	md = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if e6 == 0 {
		goto bH
	}
	me = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, aa, e5)
	a = m.M
	aZ = me
bI:
	if aZ != 0 {
		goto bJ
	}
	iX = 48
	iY = aa
	iZ = 0
	goto H
bH:
	mf = m.Env.PyObject_GetAttr(m, aa, e5)
	a = m.M
	aZ = mf
	goto bI
bJ:
	e7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e7 {
		goto Y
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e8
	if e8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = mh
	a0 = Fn9246(m, aZ, g+52, -2147483647)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e9 {
		goto Z
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fa
	if fa != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
Z:
	if a0 == 0 {
		goto J
	}
	fb = 0
	fc = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[68])))
	mj = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[123])))
	mk = m.Env.PyDict_SetItem(m, mi, mj, a0)
	a = m.M
	if !(fb <= mk) {
		F = 48
		G = a0
		H = fb
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto aa
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aa:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[90])))
	ab = Fn9245(m, mm)
	a = m.M
	if ab == 0 {
		goto K
	}
	mn = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[117])))
	mo = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(mo)+72))
	if fg == 0 {
		goto bK
	}
	mp = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, ab, ff)
	a = m.M
	a1 = mp
bL:
	if a1 != 0 {
		goto bM
	}
	iU = 52
	iV = ab
	goto I
bK:
	mq = m.Env.PyObject_GetAttr(m, ab, ff)
	a = m.M
	a1 = mq
	goto bL
bM:
	fh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fh {
		goto ab
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fi
	if fi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ms
	a2 = Fn9246(m, a1, g+52, -2147483647)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fj {
		goto ac
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fk
	if fk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ac:
	if a2 == 0 {
		goto K
	}
	cv = 0
	fl = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[68])))
	mu = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[125])))
	mv = m.Env.PyDict_SetItem(m, mt, mu, a2)
	a = m.M
	if !(cv <= mv) {
		F = 52
		G = a2
		H = cv
		goto g
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fm {
		goto ad
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fn
	if fn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ad:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[93])))
	ac = Fn9245(m, mx)
	a = m.M
	if ac == 0 {
		b = 1
		c = 56
		goto a
	}
	my = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[126])))
	mz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if fp == 0 {
		goto bN
	}
	mA = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, ac, fo)
	a = m.M
	O = mA
bO:
	if O == 0 {
		iR = ac
		iS = cv
		goto ae
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	mC = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[127])))
	mD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mD)+72))
	if ft == 0 {
		goto bP
	}
	mE = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, O, fs)
	a = m.M
	aB = mE
bQ:
	if aB != 0 {
		goto bR
	}
	cw = 0
	aF = 56
	aG = cw
	aH = O
	aI = cw
	aJ = cw
	goto i
bN:
	mB = m.Env.PyObject_GetAttr(m, ac, fo)
	a = m.M
	O = mB
	goto bO
ae:
	F = 56
	G = iR
	H = iS
	goto g
bP:
	mF = m.Env.PyObject_GetAttr(m, O, fs)
	a = m.M
	aB = mF
	goto bQ
bR:
	fu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fu {
		goto ag
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fv
	if fv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ag:
	fw = 0
	fx = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[68])))
	mH = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[127])))
	mI = m.Env.PyDict_SetItem(m, mG, mH, aB)
	a = m.M
	if mI < fw {
		iR = aB
		iS = fw
		goto ae
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fy {
		goto ah
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fz
	if fz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ah:
	be = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[87])))
	mK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[128])))
	mL = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[68])))
	mM = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[129])))
	aC = Fn9248(m, be+756480, mJ, mK, mL, mM)
	a = m.M
	if aC == 0 {
		b = 1
		c = 59
		goto a
	}
	mN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	fA = 0
	fB = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[68])))
	mP = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[87])))
	mQ = m.Env.PyDict_SetItem(m, mO, mP, aC)
	a = m.M
	if !(fA <= mQ) {
		F = 59
		G = aC
		H = fA
		goto g
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fC {
		goto ai
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fD
	if fD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ai:
	bf = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[88])))
	mS = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[128])))
	mT = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[68])))
	mU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[130])))
	ad = Fn9248(m, bf+756496, mR, mS, mT, mU)
	a = m.M
	if ad == 0 {
		b = 1
		c = 159
		goto a
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	mW = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = cx
	fE = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fE {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fE + 1
bS:
	fF = 0
	fG = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[68])))
	mY = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[88])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, ad)
	a = m.M
	if !(fF <= mZ) {
		F = 159
		G = ad
		H = fF
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fH {
		goto aj
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fI
	if fI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	fJ = 0
	cy = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[71])))
	fK = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[86])))
	m1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[128])))
	f = Fn9249(m, fJ, m0, fK, fK, m1)
	a = m.M
	if f == 0 {
		b = 1
		c = 184
		goto a
	}
	fL = 185
	bg = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[132])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[128])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[68])))
	m5 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[133])))
	P = Fn9248(m, bg+756512, m2, m3, m4, m5)
	a = m.M
	if P == 0 {
		F = fL
		G = f
		H = fJ
		goto g
	}
	m6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	m7 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = cz
	fM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fM {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fM + 1
bT:
	m8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m9 = m.G9
	na = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[135])))
	if m8 != m9 {
		goto bU
	}
	nb = m.Env.PyDict_SetItem(m, f, fN, P)
	a = m.M
	fO = nb
bV:
	fP = 0
	if fP <= fO {
		goto bW
	}
	k = fL
	l = f
	n = P
	o = fP
	p = 0
	goto b
bU:
	nc = m.Env.PyObject_SetItem(m, f, fN, P)
	a = m.M
	fO = nc
	goto bV
bW:
	fQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fQ {
		goto ak
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fR
	if fR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	fS = 232
	bh = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[136])))
	ne = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[128])))
	nf = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[68])))
	ng = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[137])))
	ae = Fn9248(m, bh+756528, nd, ne, nf, ng)
	a = m.M
	if ae == 0 {
		C = fS
		D = f
		goto d
	}
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nj = m.G9
	nk = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[138])))
	if ni != nj {
		goto bX
	}
	nl = m.Env.PyDict_SetItem(m, f, fT, ae)
	a = m.M
	fU = nl
bY:
	fV = 0
	if fV <= fU {
		goto bZ
	}
	k = fS
	l = f
	n = ae
	o = fV
	p = 0
	goto b
d:
	F = C
	G = D
	H = 0
	goto g
bX:
	nm = m.Env.PyObject_SetItem(m, f, fT, ae)
	a = m.M
	fU = nm
	goto bY
bZ:
	fW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fW {
		goto al
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fX
	if fX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	fY = 264
	bi = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[139])))
	no = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[128])))
	np = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[68])))
	nq = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[140])))
	af = Fn9248(m, bi+756544, nn, no, np, nq)
	a = m.M
	if af == 0 {
		C = fY
		D = f
		goto d
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	ns = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nt = m.G9
	nu = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[141])))
	if ns != nt {
		goto b0
	}
	nv = m.Env.PyDict_SetItem(m, f, fZ, af)
	a = m.M
	f0 = nv
b1:
	f1 = 0
	if f1 <= f0 {
		goto b2
	}
	k = fY
	l = f
	n = af
	o = f1
	p = 0
	goto b
b0:
	nw = m.Env.PyObject_SetItem(m, f, fZ, af)
	a = m.M
	f0 = nw
	goto b1
b2:
	f2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f2 {
		goto am
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f3
	if f3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	f4 = 270
	bj = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[142])))
	ny = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[128])))
	nz = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[68])))
	nA = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[143])))
	Q = Fn9248(m, bj+756560, nx, ny, nz, nA)
	a = m.M
	if Q == 0 {
		C = f4
		D = f
		goto d
	}
	nB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	nC = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = cA
	f5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < f5 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = f5 + 1
b3:
	nD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nE = m.G9
	nF = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[145])))
	if nD != nE {
		goto b4
	}
	nG = m.Env.PyDict_SetItem(m, f, f6, Q)
	a = m.M
	f7 = nG
b5:
	f8 = 0
	if f8 <= f7 {
		goto b6
	}
	k = f4
	l = f
	n = Q
	o = f8
	p = 0
	goto b
b4:
	nH = m.Env.PyObject_SetItem(m, f, f6, Q)
	a = m.M
	f7 = nH
	goto b5
b6:
	f9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f9 {
		goto an
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ga
	if ga != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	gb = 313
	bk = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[146])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[128])))
	nK = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[68])))
	nL = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[147])))
	ag = Fn9248(m, bk+756576, nI, nJ, nK, nL)
	a = m.M
	if ag == 0 {
		C = gb
		D = f
		goto d
	}
	nM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nO = m.G9
	nP = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[148])))
	if nN != nO {
		goto b7
	}
	nQ = m.Env.PyDict_SetItem(m, f, gc, ag)
	a = m.M
	gd = nQ
b8:
	ge = 0
	if ge <= gd {
		goto b9
	}
	k = gb
	l = f
	n = ag
	o = ge
	p = 0
	goto b
b7:
	nR = m.Env.PyObject_SetItem(m, f, gc, ag)
	a = m.M
	gd = nR
	goto b8
b9:
	gf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gf {
		goto ao
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gg
	if gg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ao:
	gh = 318
	bl = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[149])))
	nT = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[128])))
	nU = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[68])))
	nV = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[150])))
	R = Fn9248(m, bl+756592, nS, nT, nU, nV)
	a = m.M
	if R == 0 {
		C = gh
		D = f
		goto d
	}
	nW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nX = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cB
	gi = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gi {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gi + 1
ca:
	nY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nZ = m.G9
	n0 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[152])))
	if nY != nZ {
		goto cb
	}
	n1 = m.Env.PyDict_SetItem(m, f, gj, R)
	a = m.M
	gk = n1
cc:
	gl = 0
	if gl <= gk {
		goto cd
	}
	k = gh
	l = f
	n = R
	o = gl
	p = 0
	goto b
cb:
	n2 = m.Env.PyObject_SetItem(m, f, gj, R)
	a = m.M
	gk = n2
	goto cc
cd:
	gm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gm {
		goto ap
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gn
	if gn != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	gp = 398
	bm = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[153])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[128])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[68])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[154])))
	ah = Fn9248(m, bm+756608, n3, n4, n5, n6)
	a = m.M
	if ah == 0 {
		C = gp
		D = f
		goto d
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n9 = m.G9
	oa = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[155])))
	if n8 != n9 {
		goto ce
	}
	ob = m.Env.PyDict_SetItem(m, f, gq, ah)
	a = m.M
	gr = ob
cf:
	gs = 0
	if gs <= gr {
		goto cg
	}
	k = gp
	l = f
	n = ah
	o = gs
	p = 0
	goto b
ce:
	oc = m.Env.PyObject_SetItem(m, f, gq, ah)
	a = m.M
	gr = oc
	goto cf
cg:
	gt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gt {
		goto aq
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gu
	if gu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	gv = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[71])))
	oe = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[86])))
	gw = 184
	of = m.G8
	aD = Fn9250(m, of, oe, od, f)
	a = m.M
	if aD == 0 {
		C = gw
		D = f
		goto d
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	gx = 0
	gy = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[68])))
	oi = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[86])))
	oj = m.Env.PyDict_SetItem(m, oh, oi, aD)
	a = m.M
	if !(gx <= oj) {
		k = gw
		l = f
		n = aD
		o = gx
		p = 0
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gz {
		goto ar
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gA
	if gA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ar:
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gB {
		goto as
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gC
	if gC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	gD = 0
	cC = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[71])))
	gE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[156])))
	ol = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[128])))
	e = Fn9249(m, gD, ok, gE, gE, ol)
	a = m.M
	if e == 0 {
		b = 1
		c = 417
		goto a
	}
	gF = 418
	bn = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[157])))
	on = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[128])))
	oo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[68])))
	op = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[158])))
	ai = Fn9248(m, bn+756624, om, on, oo, op)
	a = m.M
	if ai == 0 {
		F = gF
		G = e
		H = gD
		goto g
	}
	oq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	or = *(*int32)(unsafe.Add(a, uint32(e)+4))
	os = m.G9
	ot = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[135])))
	if or != os {
		goto ch
	}
	ou = m.Env.PyDict_SetItem(m, e, gG, ai)
	a = m.M
	gH = ou
ci:
	gI = 0
	if gI <= gH {
		goto cj
	}
	k = gF
	l = e
	n = ai
	o = gI
	p = 0
	goto b
ch:
	ov = m.Env.PyObject_SetItem(m, e, gG, ai)
	a = m.M
	gH = ov
	goto ci
cj:
	gJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gJ {
		goto at
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gK
	if gK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	gL = 426
	bo = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[159])))
	ox = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[128])))
	oy = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[68])))
	oz = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[160])))
	aj = Fn9248(m, bo+756640, ow, ox, oy, oz)
	a = m.M
	if aj == 0 {
		C = gL
		D = e
		goto d
	}
	oA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	oB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oC = m.G9
	oD = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[161])))
	if oB != oC {
		goto ck
	}
	oE = m.Env.PyDict_SetItem(m, e, gM, aj)
	a = m.M
	gN = oE
cl:
	gO = 0
	if gO <= gN {
		goto cm
	}
	k = gL
	l = e
	n = aj
	o = gO
	p = 0
	goto b
ck:
	oF = m.Env.PyObject_SetItem(m, e, gM, aj)
	a = m.M
	gN = oF
	goto cl
cm:
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto au
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
au:
	gR = 430
	bp = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[162])))
	oH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[128])))
	oI = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[68])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[163])))
	ak = Fn9248(m, bp+756656, oG, oH, oI, oJ)
	a = m.M
	if ak == 0 {
		C = gR
		D = e
		goto d
	}
	oK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oM = m.G9
	oN = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[138])))
	if oL != oM {
		goto cn
	}
	oO = m.Env.PyDict_SetItem(m, e, gS, ak)
	a = m.M
	gT = oO
co:
	gU = 0
	if gU <= gT {
		goto cp
	}
	k = gR
	l = e
	n = ak
	o = gU
	p = 0
	goto b
cn:
	oP = m.Env.PyObject_SetItem(m, e, gS, ak)
	a = m.M
	gT = oP
	goto co
cp:
	gV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gV {
		goto av
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gW
	if gW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	gX = 433
	bq = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[164])))
	oR = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[128])))
	oS = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[68])))
	oT = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[165])))
	al = Fn9248(m, bq+756672, oQ, oR, oS, oT)
	a = m.M
	if al == 0 {
		C = gX
		D = e
		goto d
	}
	oU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oW = m.G9
	oX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[166])))
	if oV != oW {
		goto cq
	}
	oY = m.Env.PyDict_SetItem(m, e, gY, al)
	a = m.M
	gZ = oY
cr:
	g0 = 0
	if g0 <= gZ {
		goto cs
	}
	k = gX
	l = e
	n = al
	o = g0
	p = 0
	goto b
cq:
	oZ = m.Env.PyObject_SetItem(m, e, gY, al)
	a = m.M
	gZ = oZ
	goto cr
cs:
	g1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g1 {
		goto aw
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g2
	if g2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aw:
	g3 = 444
	br = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[167])))
	o1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[128])))
	o2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[68])))
	o3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[168])))
	am = Fn9248(m, br+756688, o0, o1, o2, o3)
	a = m.M
	if am == 0 {
		C = g3
		D = e
		goto d
	}
	o4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	o5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o6 = m.G9
	o7 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[169])))
	if o5 != o6 {
		goto ct
	}
	o8 = m.Env.PyDict_SetItem(m, e, g4, am)
	a = m.M
	g5 = o8
cu:
	g6 = 0
	if g6 <= g5 {
		goto cv
	}
	k = g3
	l = e
	n = am
	o = g6
	p = 0
	goto b
ct:
	o9 = m.Env.PyObject_SetItem(m, e, g4, am)
	a = m.M
	g5 = o9
	goto cu
cv:
	g7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g7 {
		goto ax
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g8
	if g8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	g9 = 447
	bs = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[170])))
	pb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[128])))
	pc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[68])))
	pd = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[171])))
	an = Fn9248(m, bs+756704, pa, pb, pc, pd)
	a = m.M
	if an == 0 {
		C = g9
		D = e
		goto d
	}
	pe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pg = m.G9
	ph = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[172])))
	if pf != pg {
		goto cw
	}
	pi = m.Env.PyDict_SetItem(m, e, ha, an)
	a = m.M
	hb = pi
cx:
	hc = 0
	if hc <= hb {
		goto cy
	}
	k = g9
	l = e
	n = an
	o = hc
	p = 0
	goto b
cw:
	pj = m.Env.PyObject_SetItem(m, e, ha, an)
	a = m.M
	hb = pj
	goto cx
cy:
	hd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hd {
		goto ay
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = he
	if he != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	hf = 484
	bt = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[173])))
	pl = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[128])))
	pm = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[68])))
	pn = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[174])))
	ao = Fn9248(m, bt+756720, pk, pl, pm, pn)
	a = m.M
	if ao == 0 {
		C = hf
		D = e
		goto d
	}
	po = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pq = m.G9
	pr = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[175])))
	if pp != pq {
		goto cz
	}
	ps = m.Env.PyDict_SetItem(m, e, hg, ao)
	a = m.M
	hh = ps
cA:
	hi = 0
	if hi <= hh {
		goto cB
	}
	k = hf
	l = e
	n = ao
	o = hi
	p = 0
	goto b
cz:
	pt = m.Env.PyObject_SetItem(m, e, hg, ao)
	a = m.M
	hh = pt
	goto cA
cB:
	hj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hj {
		goto az
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hk
	if hk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
az:
	hl = 490
	bu = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[176])))
	pv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[128])))
	pw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[68])))
	px = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[177])))
	ap = Fn9248(m, bu+756736, pu, pv, pw, px)
	a = m.M
	if ap == 0 {
		C = hl
		D = e
		goto d
	}
	py = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pA = m.G9
	pB = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[178])))
	if pz != pA {
		goto cC
	}
	pC = m.Env.PyDict_SetItem(m, e, hm, ap)
	a = m.M
	hn = pC
cD:
	ho = 0
	if ho <= hn {
		goto cE
	}
	k = hl
	l = e
	n = ap
	o = ho
	p = 0
	goto b
cC:
	pD = m.Env.PyObject_SetItem(m, e, hm, ap)
	a = m.M
	hn = pD
	goto cD
cE:
	hp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hp {
		goto aA
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hq
	if hq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aA:
	hr = 512
	bv = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[179])))
	pF = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[128])))
	pG = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[68])))
	pH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[180])))
	aq = Fn9248(m, bv+756752, pE, pF, pG, pH)
	a = m.M
	if aq == 0 {
		C = hr
		D = e
		goto d
	}
	pI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pK = m.G9
	pL = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[181])))
	if pJ != pK {
		goto cF
	}
	pM = m.Env.PyDict_SetItem(m, e, hs, aq)
	a = m.M
	ht = pM
cG:
	hu = 0
	if hu <= ht {
		goto cH
	}
	k = hr
	l = e
	n = aq
	o = hu
	p = 0
	goto b
cF:
	pN = m.Env.PyObject_SetItem(m, e, hs, aq)
	a = m.M
	ht = pN
	goto cG
cH:
	hv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hv {
		goto aB
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hw
	if hw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aB:
	hx = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[71])))
	pP = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[156])))
	hy = 417
	pQ = m.G8
	aE = Fn9250(m, pQ, pP, pO, e)
	a = m.M
	if aE == 0 {
		C = hy
		D = e
		goto d
	}
	pR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	cD = 0
	hz = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[68])))
	pT = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[156])))
	pU = m.Env.PyDict_SetItem(m, pS, pT, aE)
	a = m.M
	if !(cD <= pU) {
		k = hy
		l = e
		n = aE
		o = cD
		p = 0
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hA {
		goto aC
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hB
	if hB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aC:
	hC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hC {
		goto aD
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hD
	if hD != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	pV = m.G20
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = pV
	B = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if B == 0 {
		b = 1
		c = 545
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hE {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = hE + 1
cI:
	h = Fn9251(m, B)
	a = m.M
	if h == 0 {
		k = 545
		l = B
		n = B
		o = cD
		p = 0
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hF {
		goto aE
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hG
	if hG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	i = Fn9252(m, h)
	a = m.M
	if i != 0 {
		goto cJ
	}
	hJ = 0
cK:
	w = 545
	v = h
	x = B
	y = hJ
	z = 0
	A = 0
	goto e
cL:
	if h == B {
		goto aF
	}
	hK = 0
	pX = m.G1
	pY = m.Env.PyDict_SetItemString(m, d, pX+83216, B)
	a = m.M
	if hK <= pY {
		goto aF
	}
	w = 545
	v = h
	x = B
	y = i
	z = d
	A = hK
	goto e
cJ:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[182])))
	pW = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[128])))
	d = Fn9249(m, i, h, hI, hI, pW)
	a = m.M
	if d != 0 {
		goto cL
	}
	hJ = i
	goto cK
aF:
	hL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hL {
		goto aG
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hM
	if hM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	cE = 0
	j = m.Env.PyList_New(m, cE)
	a = m.M
	if j == 0 {
		w = 545
		v = h
		x = 0
		y = i
		z = d
		A = cE
		goto e
	}
	hN = 547
	bw = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[183])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[128])))
	p1 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[68])))
	p2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[184])))
	K = Fn9248(m, bw+756768, pZ, p0, p1, p2)
	a = m.M
	if K == 0 {
		w = hN
		v = h
		x = j
		y = i
		z = d
		A = cE
		goto e
	}
	p3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	p4 = m.Env.PyList_Append(m, j, K)
	a = m.M
	p5 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = cF
	hO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hO {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hO + 1
cM:
	p6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p7 = m.G9
	p8 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[135])))
	if p6 != p7 {
		goto cN
	}
	p9 = m.Env.PyDict_SetItem(m, d, hP, K)
	a = m.M
	hQ = p9
cO:
	if 0 <= hQ {
		goto cP
	}
	w = hN
	v = h
	x = j
	y = i
	z = d
	A = K
	goto e
cN:
	qa = m.Env.PyObject_SetItem(m, d, hP, K)
	a = m.M
	hQ = qa
	goto cO
cP:
	hR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hR {
		goto aH
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hS
	if hS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aH:
	hT = 551
	bx = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[186])))
	qc = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[128])))
	qd = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[68])))
	qe = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[187])))
	ar = Fn9248(m, bx+756784, qb, qc, qd, qe)
	a = m.M
	if ar == 0 {
		q = hT
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	qg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qh = m.G9
	qi = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[188])))
	if qg != qh {
		goto cQ
	}
	qj = m.Env.PyDict_SetItem(m, d, hU, ar)
	a = m.M
	hV = qj
cR:
	if hV < 0 {
		w = hT
		v = h
		x = j
		y = i
		z = d
		A = ar
		goto e
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hW {
		goto aI
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hX
	if hX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aI:
	hY = 554
	by = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[189])))
	qm = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[128])))
	qn = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[68])))
	qo = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[190])))
	S = Fn9248(m, by+756800, ql, qm, qn, qo)
	a = m.M
	if S == 0 {
		q = hY
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	qq = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cG
	hZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hZ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = hZ + 1
cS:
	qr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qs = m.G9
	qt = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[191])))
	if qr != qs {
		goto cT
	}
	qu = m.Env.PyDict_SetItem(m, d, h0, S)
	a = m.M
	h1 = qu
cU:
	if h1 < 0 {
		w = hY
		v = h
		x = j
		y = i
		z = d
		A = S
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h2 {
		goto aJ
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h3
	if h3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aJ:
	h4 = 559
	bz = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[192])))
	qx = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[128])))
	qy = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[68])))
	qz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[193])))
	T = Fn9248(m, bz+756816, qw, qx, qy, qz)
	a = m.M
	if T == 0 {
		q = h4
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	qB = m.Env.PyList_Append(m, j, T)
	a = m.M
	qC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qD = m.G9
	qE = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[194])))
	if qC != qD {
		goto cV
	}
	qF = m.Env.PyDict_SetItem(m, d, h5, T)
	a = m.M
	h6 = qF
cW:
	if h6 < 0 {
		w = h4
		v = h
		x = j
		y = i
		z = d
		A = T
		goto e
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h7 {
		goto aK
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h8
	if h8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	h9 = 564
	bA = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[195])))
	qI = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[128])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[68])))
	qK = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[196])))
	as = Fn9248(m, bA+756832, qH, qI, qJ, qK)
	a = m.M
	if as == 0 {
		q = h9
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G9
	qO = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[197])))
	if qM != qN {
		goto cX
	}
	qP = m.Env.PyDict_SetItem(m, d, ia, as)
	a = m.M
	ib = qP
cY:
	if ib < 0 {
		w = h9
		v = h
		x = j
		y = i
		z = d
		A = as
		goto e
	}
	ic = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ic {
		goto aL
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = id
	if id != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	ie = 568
	bB = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[198])))
	qS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[128])))
	qT = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[68])))
	qU = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[199])))
	at = Fn9248(m, bB+756848, qR, qS, qT, qU)
	a = m.M
	if at == 0 {
		q = ie
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qX = m.G9
	qY = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[138])))
	if qW != qX {
		goto cZ
	}
	qZ = m.Env.PyDict_SetItem(m, d, ig, at)
	a = m.M
	ih = qZ
c0:
	if ih < 0 {
		w = ie
		v = h
		x = j
		y = i
		z = d
		A = at
		goto e
	}
	ii = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ii {
		goto aM
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ij
	if ij != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aM:
	ik = 572
	bC = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[200])))
	q2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[128])))
	q3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[68])))
	q4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[201])))
	U = Fn9248(m, bC+756864, q1, q2, q3, q4)
	a = m.M
	if U == 0 {
		q = ik
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	q5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	q6 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = cH
	il = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < il {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = il + 1
c1:
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q8 = m.G9
	q9 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[203])))
	if q7 != q8 {
		goto c2
	}
	ra = m.Env.PyDict_SetItem(m, d, im, U)
	a = m.M
	in = ra
c3:
	if in < 0 {
		w = ik
		v = h
		x = j
		y = i
		z = d
		A = U
		goto e
	}
	io = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < io {
		goto aN
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ip
	if ip != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aN:
	iq = 578
	bD = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[204])))
	rd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[128])))
	re = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[68])))
	rf = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[205])))
	au = Fn9248(m, bD+756880, rc, rd, re, rf)
	a = m.M
	if au == 0 {
		q = iq
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ri = m.G9
	rj = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[206])))
	if rh != ri {
		goto c4
	}
	rk = m.Env.PyDict_SetItem(m, d, ir, au)
	a = m.M
	is = rk
c5:
	if is < 0 {
		w = iq
		v = h
		x = j
		y = i
		z = d
		A = au
		goto e
	}
	it = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < it {
		goto aO
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iu
	if iu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aO:
	iv = 581
	bE = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[207])))
	rn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[128])))
	ro = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[68])))
	rp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[208])))
	V = Fn9248(m, bE+756896, rm, rn, ro, rp)
	a = m.M
	if V == 0 {
		q = iv
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	rr = m.Env.PyList_Append(m, j, V)
	a = m.M
	rs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rt = m.G9
	ru = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[209])))
	if rs != rt {
		goto c6
	}
	rv = m.Env.PyDict_SetItem(m, d, iw, V)
	a = m.M
	ix = rv
c7:
	if ix < 0 {
		w = iv
		v = h
		x = j
		y = i
		z = d
		A = V
		goto e
	}
	iy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iy {
		goto aP
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iz
	if iz != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[182])))
	av = Fn9250(m, i, ry, h, d)
	a = m.M
	if av != 0 {
		goto c8
	}
	w = 545
	v = h
	x = j
	y = i
	z = d
	A = 0
	goto e
cQ:
	qk = m.Env.PyObject_SetItem(m, d, hU, ar)
	a = m.M
	hV = qk
	goto cR
cT:
	qv = m.Env.PyObject_SetItem(m, d, h0, S)
	a = m.M
	h1 = qv
	goto cU
cV:
	qG = m.Env.PyObject_SetItem(m, d, h5, T)
	a = m.M
	h6 = qG
	goto cW
cX:
	qQ = m.Env.PyObject_SetItem(m, d, ia, as)
	a = m.M
	ib = qQ
	goto cY
cZ:
	q0 = m.Env.PyObject_SetItem(m, d, ig, at)
	a = m.M
	ih = q0
	goto c0
c2:
	rb = m.Env.PyObject_SetItem(m, d, im, U)
	a = m.M
	in = rb
	goto c3
c4:
	rl = m.Env.PyObject_SetItem(m, d, ir, au)
	a = m.M
	is = rl
	goto c5
c6:
	rw = m.Env.PyObject_SetItem(m, d, iw, V)
	a = m.M
	ix = rw
	goto c7
c8:
	rz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	Fn9253(m, j, av)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iA {
		goto aQ
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iB
	if iB != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	iC = 0
	iD = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[68])))
	rB = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[182])))
	rC = m.Env.PyDict_SetItem(m, rA, rB, av)
	a = m.M
	if !(iC <= rC) {
		w = 545
		v = h
		x = iC
		y = i
		z = d
		A = av
		goto e
	}
	iE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iE {
		goto aR
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iF
	if iF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aR:
	iG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iG {
		goto aS
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iH
	if iH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	iI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iI {
		goto aT
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iJ
	if iJ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	iK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iK {
		goto aU
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iL
	if iL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aU:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		goto f
	}
	iM = 0
	iN = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[68])))
	rE = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[210])))
	rF = m.Env.PyDict_SetItem(m, rD, rE, a3)
	a = m.M
	if !(iM <= rF) {
		iO = 0
		q = 1
		r = a3
		s = iM
		t = iO
		u = iO
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iP {
		goto h
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iQ
	if iQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto h
aZ:
	rN = m.Env.PyErr_Occurred(m)
	a = m.M
	if rN != 0 {
		goto h
	}
	rO = m.G1
	rP = m.G3
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	m.Env.PyErr_SetString(m, rQ, rO+35931)
	a = m.M
	goto h
a1:
	jm = 0
	goto a2
}
