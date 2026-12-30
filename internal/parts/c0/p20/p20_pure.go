//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p19"
	"unsafe"
)

func Fn638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn399(m, bX, fU, fV)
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
	Fn388(m, os+113215, r, os+2351)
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
	fP = Fn410(m, d2)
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
	gf = Fn399(m, bZ, gd, gc)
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
	f7 = Fn410(m, d6)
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
	g5 = Fn630(m, an, a7)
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
	ap = Fn382(m, p2)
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
	b2 = Fn382(m, pY)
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
	Fn368(m, c)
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
	Fn368(m, c)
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
	ao = Fn382(m, pU)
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
	ef = Fn399(m, b0, hn, ho)
	a = m.M
	Fn368(m, ee)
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
	Fn368(m, e)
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
	ek = Fn399(m, b3, hG, hH)
	a = m.M
	Fn368(m, ej)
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
	h4 = Fn392(m, aq, bb)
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
	hP = Fn573(m, P, G)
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
	h2 = Fn410(m, em)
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
	en = Fn630(m, ar, bc)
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
	iz = Fn573(m, H, I)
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
	at = Fn382(m, qQ)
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
	Z = Fn399(m, b7, iN, iO)
	a = m.M
	Fn368(m, es)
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
	Fn368(m, f)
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
	Fn368(m, Z)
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
	bH = Fn394(m, au, bd, i5)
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
	aa = Fn393(m, bH, q7, 1, ja)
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
	jg = Fn559(m, aa, d)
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
	Fn368(m, c)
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
	Fn368(m, f)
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
	Fn368(m, ab)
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
	aw = Fn382(m, rF)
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
	bJ = Fn394(m, av, be, jJ)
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
	ac = Fn393(m, bJ, ru, 1, ez)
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
	jT = Fn559(m, ac, d)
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
	Fn368(m, l0)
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
	Fn368(m, f)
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
	Fn368(m, ad)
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
	z = Fn399(m, ce, kj, kk)
	a = m.M
	Fn368(m, eG)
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
	ax = Fn382(m, rJ)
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
	C = Fn399(m, cf, kr, ks)
	a = m.M
	Fn368(m, eK)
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
	ae = Fn382(m, rN)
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
	x = Fn399(m, cg, kB, kC)
	a = m.M
	Fn368(m, eO)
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
	az = Fn382(m, r8)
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
	g = Fn399(m, cl, le, lf)
	a = m.M
	Fn368(m, eX)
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
	ue = Fn553(m)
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
	nO = 30144
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nN + nO
	uf = m.G25
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	uh = m.Env.PyErr_Format(m, ug, nN+59132, b+32)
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
	r0 = m.Env.PyErr_Format(m, rZ, rX+122481, b)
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
	kQ = 30144
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kP + kQ
	r1 = m.G25
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	r3 = m.Env.PyErr_Format(m, r2, kP+59132, b+16)
	a = m.M
	dG = eR
	dH = kO
	dI = C
	dJ = z
	dK = x
	goto s
eP:
	kQ = 122975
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
	r6 = Fn556(m, r5)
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
	ln = Fn630(m, aA, bf)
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
	lx = Fn392(m, aB, bg)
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
	af = Fn382(m, ss)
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
	ag = Fn399(m, cn, lG, lH)
	a = m.M
	Fn368(m, e0)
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
	Fn368(m, f)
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
	Fn368(m, ag)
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
	e1 = Fn573(m, aC, bh)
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
	l6 = Fn546(m, bi, sM, 1)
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
	mu = Fn546(m, bj, tf, 1)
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
	mT = Fn546(m, bk, tD, mS)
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
	bm = Fn590(m, aE, bl, 0)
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
	bp = Fn394(m, bn, bo, 0)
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
	aG = Fn382(m, t9)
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
	ak = Fn399(m, co, nw, nx)
	a = m.M
	Fn368(m, e4)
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
	Fn368(m, f)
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
	Fn368(m, ak)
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
	nO = 122975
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
func Fn1895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[27])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G25
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 61410
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn1910(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G29
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn1899(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[27])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11817
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 61438
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G29
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G22
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G14
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G14
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G14
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11849
	goto t
}
func Fn1910(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[28])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn1895(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn1895(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[29])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn1877(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn6560(m *base.Module, l0 int32) int32 {
	a := m.M
	var qK, b, qL, fK, qM, qN, qO, fL, fM, dZ, eA, fN, fO, fP, fQ, fR int32
	var fS, eB, qP, qQ, qR, qS, eC, fT, eD, fU, qT, fV, eE, qU, fW, qV int32
	var fX, fY, fZ, f0, f1, f2, f3, eF, ad, cD, f4, f5, eG, qW, qX, b0 int32
	var d0, bx, qY, qZ, f6, f7, q0, f8, f9, eH, cE, q1, q2, eI, d1, eJ int32
	var eK, d2, d3, eL, eM, d4, eN, q3, q4, ga, gb, d5, q5, d6, gc, gd int32
	var q6, ge, gf, eO, d7, gg, q7, gh, gi, eP, eQ, gj, gk, gl, gm, gn int32
	var eR, gp, q8, q9, ra, gq, cF, rb, gr, eS, rc, gs, rd, gt, re, gu int32
	var cG, gv, gw, gx, gy, rf, rg, eT, rh, ri, rj, gz, gA, gB, gC, gD int32
	var gE, gF, rk, rl, rm, rn, eU, ro, gG, rp, rq, rr, eV, rs, rt, ru int32
	var rv, eW, rw, rx, gH, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI int32
	var rJ, rK, n, rL, eX, rM, rN, rO, rP, rQ, rR, d8, b1, gI, gJ, rS int32
	var rT, rU, gK, gL, gM, rV, eY, rW, by, gN, rX, gO, b2, gP, rY, rZ int32
	var r0, gQ, gR, gS, gT, cH, r1, r2, r3, gU, b3, d9, r4, r5, eZ, gV int32
	var b4, r6, r7, r8, gW, gX, gY, gZ, g0, g1, r9, e0, sa, bz, g2, sb int32
	var g3, b5, g4, sc, sd, se, g5, g6, g7, g8, g9, sf, e1, sg, bA, ha int32
	var sh, hb, b6, hc, si, sj, sk, hd, he, hf, hg, aK, sl, sm, sn, so int32
	var sp, sq, sr, ss, st, su, hh, b7, aS, sv, sw, sx, sy, sz, sA, sB int32
	var sC, sD, e2, hi, b8, sE, sF, sG, hj, hk, hl, hm, hn, ho, sH, e3 int32
	var sI, bB, hp, sJ, hq, b9, hr, sK, sL, sM, hs, ht, hu, hv, e4, sN int32
	var sO, hw, sP, bC, hx, sQ, hy, ca, hz, sR, sS, sT, hA, hB, hC, hD int32
	var e5, sU, sV, hE, sW, bD, hF, sX, hG, cb, hH, sY, sZ, s0, hI, hJ int32
	var hK, hL, ea, s1, s2, s3, s4, aL, hM, hN, eb, hO, cc, hP, s5, s6 int32
	var s7, hQ, hR, cd, hS, s8, s9, ta, hT, hU, hV, hW, hX, tb, tc, cI int32
	var td, te, ce, hY, hZ, h0, h1, tf, tg, th, h2, h3, h4, ti, tj, cJ int32
	var tk, tl, cf, h5, h6, h7, h8, tm, tn, to, h9, ia, ib, tp, tq, cK int32
	var tr, ts, cg, ic, id, ie, ig, tt, tu, tv, ih, ii, ij, tw, tx, cL int32
	var ty, tz, ch, ik, il, im, in, tA, tB, tC, io, ip, iq, e6, tD, ir int32
	var tE, bE, is, tF, tG, it, tH, bF, tI, iu, iv, tJ, tK, tL, iw, ix int32
	var iy, iz, iA, tM, tN, cM, ci, iB, iC, ec, iD, tO, tP, tQ, iE, iF int32
	var tR, tS, cj, iG, Q, iH, iI, iJ, I, e7, iK, iL, Y, aM, iM, iN int32
	var tT, J, e8, iO, tU, tV, iP, iQ, R, iR, iS, tW, tX, tY, iT, iU int32
	var tZ, t0, t1, iV, iW, t2, t3, t4, iX, iY, t5, t6, t7, iZ, i0, t8 int32
	var t9, ua, ub, uc, ud, i1, ue, uf, i2, i3, i4, i5, ug, uh, bG, ui int32
	var i6, i7, uj, uk, ul, i8, i9, ja, jb, jc, jd, je, jf, um, un, ck int32
	var S, jg, jh, ji, jj, ed, K, ee, jk, jl, jm, Z, jn, jo, uo, T int32
	var jp, up, uq, jq, jr, aa, js, cN, jt, ur, us, ut, ju, jv, uu, uv int32
	var uw, jw, jx, ux, uy, uz, jy, jz, uA, uB, uC, uD, uE, uF, jA, uG int32
	var uH, jB, jC, jD, jE, uI, uJ, bH, uK, jF, jG, uL, uM, uN, jH, jI int32
	var jJ, jK, jL, jM, jN, jO, uO, uP, bI, uQ, uR, cl, cm, jP, jQ, jR int32
	var jS, U, jT, jU, jV, e9, s, jW, jX, jY, u, jZ, j0, j1, uS, q int32
	var j2, uT, uU, j3, j4, cO, ax, j5, j6, uV, uW, uX, j7, j8, uY, uZ int32
	var u0, j9, cP, u1, u2, u3, u4, aT, u5, cQ, u6, u7, u8, ka, u9, va int32
	var kb, kc, kd, ke, ef, aU, kf, kg, vb, vc, vd, kh, cR, ve, vf, vg int32
	var vh, aV, vi, cS, vj, vk, vl, ki, vm, vn, kj, kk, kl, km, eg, aW int32
	var kn, ko, vo, vp, vq, kp, cT, vr, vs, vt, vu, aX, vv, cU, vw, vx int32
	var vy, kq, vz, vA, kr, ks, kt, ku, eh, aY, kv, kw, vB, vC, vD, kx int32
	var cV, vE, vF, vG, vH, aZ, vI, cW, vJ, vK, vL, ky, vM, vN, kz, kA int32
	var kB, kC, cn, ai, kD, kE, vO, vP, vQ, kF, kG, vR, vS, vT, fa, kH int32
	var vU, vV, vW, cX, vX, vY, vZ, v0, a0, v1, cY, v2, v3, v4, kI, v5 int32
	var v6, kJ, kK, kL, kM, kN, v7, v8, bJ, v9, kO, kP, wa, wb, wc, kQ int32
	var kR, kS, kT, kU, kV, kW, kX, wd, we, a1, wf, wg, bK, wh, wi, co int32
	var kY, cp, kZ, k0, k1, k2, cq, k3, k4, k5, k6, k7, k8, V, ei, k9 int32
	var la, lb, r, fb, lc, ld, t, ej, le, lf, wj, o, lg, wk, wl, lh int32
	var li, ao, lj, lk, wm, wn, wo, ll, lm, wp, wq, wr, ln, lo, ws, wt int32
	var wu, lp, lq, wv, ww, wx, lr, ls, wy, wz, wA, fc, cZ, wB, wC, wD int32
	var wE, a2, wF, c0, wG, wH, wI, lt, wJ, wK, lu, lv, lw, lx, bg, ly int32
	var lz, wL, wM, wN, fd, c1, wO, wP, wQ, wR, a3, wS, c2, wT, wU, wV int32
	var lA, wW, wX, lB, lC, lD, lE, bh, lF, lG, wY, wZ, w0, fe, c3, w1 int32
	var w2, w3, w4, a4, w5, c4, w6, w7, w8, lH, w9, xa, lI, lJ, lK, lL int32
	var bi, lM, lN, xb, xc, xd, ff, c5, xe, xf, xg, xh, a5, xi, c6, xj int32
	var xk, xl, lO, xm, xn, lP, lQ, lR, lS, aN, lT, lU, xo, xp, xq, lV int32
	var lW, xr, xs, xt, fg, lX, xu, xv, xw, c7, xx, xy, xz, xA, a6, xB int32
	var c8, xC, xD, xE, lY, xF, xG, lZ, l1, l2, l3, aO, l4, l5, xH, xI int32
	var xJ, l6, l7, xK, xL, xM, l8, l9, xN, xO, xP, fh, c9, xQ, xR, xS int32
	var xT, aP, xU, xV, fi, ma, da, xW, xX, xY, mb, xZ, x0, mc, md, me int32
	var mf, mg, x1, x2, bj, mh, x3, x4, x5, db, mi, cr, mj, mk, ml, x6 int32
	var x7, x8, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, fj, x9, mx int32
	var ya, p, ab, my, dc, mz, yb, yc, yd, mA, mB, ye, yf, yg, mC, mD int32
	var yh, yi, yj, mE, mF, yk, yl, ym, fk, dd, yn, yo, yp, yq, a7, yr int32
	var de, ys, yt, yu, mG, yv, yw, mH, mI, mJ, mK, mL, yx, yy, a8, ay int32
	var mM, fl, mN, yz, yA, yB, mO, mP, yC, yD, yE, mQ, df, yF, yG, yH int32
	var yI, bL, yJ, dg, bM, mR, mS, mT, mU, yK, yL, yM, mV, yN, yO, mW int32
	var mX, mY, mZ, m0, m1, yP, yQ, bN, a9, m2, m3, yR, yS, yT, m4, m5 int32
	var yU, yV, yW, fm, dh, yX, yY, yZ, y0, bO, y1, di, bP, m6, m7, m8 int32
	var m9, y2, y3, y4, na, y5, y6, nb, nc, nd, ne, az, nf, fn, ng, y7 int32
	var y8, y9, nh, ni, za, zb, zc, nj, dj, zd, ze, zf, zg, ba, zh, dk int32
	var zi, zj, zk, nk, zl, zm, nl, nm, nn, no, np, zn, zo, nq, zp, bQ int32
	var zq, nr, ns, zr, zs, zt, nt, nu, nv, nw, zu, zv, bb, aA, nx, fo int32
	var ny, zw, zx, zy, nz, nA, zz, zA, zB, fp, dl, zC, zD, zE, zF, bR int32
	var zG, dm, cs, nB, nC, nD, nE, nF, nG, zH, zI, zJ, nH, nI, zK, zL int32
	var bc, ek, aB, nJ, zM, zN, zO, nK, zP, zQ, zR, dn, zS, zT, zU, zV int32
	var bS, zW, do, ct, nL, nM, nN, nO, nP, nQ, zX, zY, zZ, nR, nS, aC int32
	var nT, fq, nU, z0, z1, z2, nV, nW, z3, z4, z5, dp, nX, z6, z7, z8 int32
	var z9, bk, Aa, dq, nY, nZ, Ab, Ac, Ad, n0, n1, Ae, Af, ap, bT, W int32
	var n2, Ag, Ah, Ai, Aj, n3, Ak, Al, Am, An, n4, Ao, Ap, Aq, Ar, fr int32
	var As, At, Au, Av, aj, n5, n6, Aw, Ax, Ay, n7, n8, Az, AA, AB, n9 int32
	var oa, AC, AD, AE, ob, oc, AF, AG, AH, od, oe, AI, AJ, AK, fs, dr int32
	var AL, AM, AN, AO, bl, AP, of, og, oh, oi, oj, ok, cu, ol, om, on int32
	var oo, op, oq, AQ, AR, AS, or, os, AT, AU, bd, el, aD, ot, ou, AV int32
	var AW, AX, ov, ow, AY, AZ, A0, ft, ds, A1, A2, A3, A4, bU, A5, dt int32
	var cv, ox, oy, oz, oA, oB, oC, A6, A7, A8, oD, oE, A9, Ba, bV, be int32
	var oF, oG, Bb, Bc, Bd, oH, oI, Be, Bf, Bg, fu, du, Bh, Bi, Bj, Bk int32
	var bW, Bl, dv, cw, oJ, oK, oL, oM, oN, oO, Bm, Bn, Bo, oP, oQ, A int32
	var aq, oR, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA, BB, BC int32
	var BD, H, oS, BE, BF, BG, oT, BH, BI, BJ, oU, BK, BL, BM, oV, BN int32
	var BO, BP, oW, BQ, BR, BS, oX, BT, BU, BV, dw, BW, BX, BY, BZ, aQ int32
	var B0, B1, fv, oY, oZ, o0, o1, o2, o3, o4, o5, o6, B2, B3, B4, o7 int32
	var o8, B5, B6, aE, ac, o9, dx, pa, B7, B8, B9, pb, pc, Ca, Cb, Cc int32
	var pd, pe, Cd, Ce, Cf, fw, pf, Cg, Ch, Ci, dy, Cj, Ck, Cl, Cm, bX int32
	var Cn, dz, cx, pg, ph, pi, pj, pk, pl, Co, Cp, Cq, pm, pn, Cr, Cs int32
	var bY, po, aR, pp, pq, Ct, Cu, Cv, pr, ps, Cw, Cx, Cy, fx, pt, Cz int32
	var CA, CB, dA, CC, CD, CE, CF, bZ, CG, dB, cy, pu, pv, pw, px, py int32
	var pz, CH, CI, CJ, pA, pB, X, pC, dC, pD, CK, CL, CM, pE, pF, CN int32
	var CO, CP, pG, pH, CQ, CR, CS, fy, pI, CT, CU, CV, dD, CW, CX, CY int32
	var CZ, ak, C0, em, C1, C2, pJ, pK, C3, C4, pL, C5, C6, dE, pM, pN int32
	var C7, C8, C9, pO, pP, cz, pQ, pR, Da, Db, Dc, pS, pT, en, pU, fz int32
	var pV, cA, pW, pX, pY, bm, bn, pZ, fA, p0, eo, ep, p1, p2, p3, cB int32
	var ae, af, ag, ah, p4, p5, cC, bo, bp, bq, br, bs, p6, p7, p8, p9 int32
	var qa, L, N, O, P, qb, qc, qd, qe, qf, qg, qh, fB, fC, fD, fE int32
	var dF, dG, bt, bu, bv, bw, qi, qj, qk, ql, qm, qn, al, am, an, qo int32
	var eq, er, es, et, eu, qp, g, h, f, i, j, k, l, qq, qr, ar int32
	var as, at, au, av, aw, qs, qt, dH, dI, dJ, dK, dL, aF, aG, aH, aI int32
	var aJ, qu, qv, dM, dN, dO, dP, B, C, D, E, F, G, qw, qx, dQ int32
	var dR, dS, dT, dU, v, w, x, y, z, qy, qz, dV, dW, dX, dY, ev int32
	var ew, ex, ey, qA, qB, qC, Dd, De, Df, fF, fG, qD, qE, d, c, e int32
	var Dg, qF, Dh, Di, fH, qG, ez, Dj, qH, qI, Dk, Dl, Dm, Dn, bf, Do int32
	var Dp, qJ, fI, fJ int32
	var Dq, Dr, Ds, Dt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qT, tI, ui, uK, u5, vi, vv, vI, v1, v9, wF, wS, w5, xi, xB, xU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x3, yr, yJ, y1, zh, zq, zG, zW, Aa, AP, A5, Bl, B0, Cn, CG, C0
	qK = m.G0
	b = qK - 256
	m.G0 = b
	qL = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[30])))
	if fK == 0 {
		goto cw
	}
	if fK != l0 {
		goto cx
	}
	fI = 0
	fJ = b
aa:
	m.G0 = fJ + 256
	return fI
cw:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fL {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fL + 1
cy:
	fM = m.G1
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[30]))) = l0
	dZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[31]))) = dZ
	eA = 0
	if dZ != 0 {
		goto cz
	}
	d = eA
	c = b
	e = 1
a:
	Dg = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[30])))
	if qF == 0 {
		goto cA
	}
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[31])))
	if d^1|base.B2i32(Di == 0) != 0 {
		ez = qF
		goto cB
	}
	fH = m.G1
	Fn6585(m, fH+25351, e, fH+1461)
	a = m.M
	qG = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[30])))
	if qG == 0 {
		bf = c
		goto j
	}
	ez = qG
cB:
	Dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[30]))) = 0
	qH = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < qH {
		bf = c
		goto j
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = qI
	if qI != 0 {
		bf = c
		goto j
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
	bf = c
j:
	Do = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[30])))
	if Dp != 0 {
		goto cC
	}
	qJ = -1
cD:
	fI = qJ
	fJ = bf
	goto aa
cx:
	qM = m.G1
	qN = m.G6
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	m.Env.PyErr_SetString(m, qO, qM+118649)
	a = m.M
	fI = -1
	fJ = b
	goto aa
cz:
	fN = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fN {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fN + 1
cE:
	fO = m.G1
	fP = m.Env.PyImport_AddModuleRef(m, fO+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[32]))) = fP
	if fP == 0 {
		d = eA
		c = b
		e = 1
		goto a
	}
	fQ = m.G1
	fR = m.Env.PyImport_AddModuleRef(m, fQ+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[33]))) = fR
	if fR == 0 {
		d = eA
		c = b
		e = 1
		goto a
	}
	fS = 0
	eB = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[30])))
	qQ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[32])))
	qR = m.Env.PyObject_SetAttrString(m, qP, eB+104043, qQ)
	a = m.M
	if !(fS <= qR) {
		d = fS
		c = b
		e = 1
		goto a
	}
	qS = m.G7
	eC = *(*int32)(unsafe.Add(a, uint32(qS)))
	if eC&-65536 == 51314688 {
		goto cF
	}
	fT = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eC) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eC)>>(uint(fT)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	eD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eD + 25356
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eD + 60639
	fU = b + 48
	qT = m.Env.PyOS_snprintf(m, fU, int32(200), eD+90976, b+fT)
	a = m.M
	fV = 1
	eE = 0
	qU = m.Env.PyErr_WarnEx(m, eE, fU, fV)
	a = m.M
	if qU < eE {
		d = eE
		c = b
		e = fV
		goto a
	}
cF:
	fW = 0
	qV = m.G1
	fX = m.Env.PyTuple_New(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[34]))) = fX
	if fX == 0 {
		d = fW
		c = b
		e = 1
		goto a
	}
	fY = 0
	fZ = m.G1
	f0 = m.Env.PyBytes_FromStringAndSize(m, fZ+122975, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[35]))) = f0
	if f0 == 0 {
		d = fY
		c = b
		e = 1
		goto a
	}
	f1 = 0
	f2 = m.G1
	f3 = m.Env.PyUnicode_FromStringAndSize(m, f2+122975, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[36]))) = f3
	if f3 == 0 {
		d = f1
		c = b
		e = 1
		goto a
	}
	eF = 0
	ad = m.Env.PyBytes_FromStringAndSize(m, eF, int32(3320))
	a = m.M
	if ad == eF {
		d = eF
		c = b
		e = 1
		goto a
	}
	cD = ad + 16
	f4 = 0
	f5 = f4
	eG = f4
cG:
	qW = m.G1
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(qW+389744+eG))))
	b0 = f5
	d0 = qX | 65280
	bx = eG + 1
cH:
	if d0&1 == 0 {
		goto cI
	}
	qY = m.G1
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(qY+389744+bx))))
	*(*uint8)(unsafe.Add(a, uint32(cD+b0))) = uint8(qZ)
	f6 = 1
	d2 = b0 + f6
	d3 = bx + f6
cJ:
	if 3320 <= uint32(d2) {
		goto cK
	}
	if d0&512 == 0 {
		f5 = d2
		eG = d3
		goto cG
	}
	b0 = d2
	d0 = int32(uint32(d0) >> 1)
	bx = d3
	goto cH
cK:
	if d3 != 1972 {
		goto cL
	}
	eL = 0
	eM = eL
	d4 = eL
	eN = eL
cM:
	q3 = m.G1
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(q3+388880+d4))))
	ga = q4 & 127
	gb = 0
	d5 = m.Env.PyUnicode_DecodeUTF8(m, cD+eM, ga, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d5
	if d5 == gb {
		d6 = d5
		goto ab
	}
	if uint32(eN) < 35 {
		d6 = d5
		goto ab
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d6 = q5
ab:
	if d6 != 0 {
		goto cN
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gc {
		goto ac
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gd
	if gd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ac:
	d = 0
	c = b
	e = 1
	goto a
cI:
	f7 = bx + 2
	q0 = m.G1
	f8 = q0 + 389744 + bx
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(f8))))
	eH = f9 & 255
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(f8+1))))
	if f9 <= -1 {
		goto cO
	}
	eI = f7
	d1 = cE
	eJ = eH
ad:
	eK = d1 + 3
	if eK == 0 {
		goto cP
	}
	base.MemoryCopy(m, cD+b0, cD+(b0-(eJ+d1))+-3, eK)
cP:
	d2 = eK + b0
	d3 = eI
	goto cJ
cO:
	if !(base.I32_extend8_s(cE) < 0) {
		eI = f7
		d1 = cE & 31
		eJ = cE<<2&384 + eH
		goto ad
	}
	q1 = m.G1
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(q1+389744+bx+2))))
	eI = bx + 3
	d1 = q2
	eJ = cE<<7&16256 + eH
	goto ad
cL:
	Dd = m.G1
	De = m.G6
	Df = *(*int32)(unsafe.Add(a, uint32(De)))
	m.Env.PyErr_SetString(m, Df, Dd+89267)
	a = m.M
	fF = 0
	fG = 1
	qD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qD {
		d = fF
		c = b
		e = fG
		goto a
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qE
	if qE != 0 {
		d = fF
		c = b
		e = fG
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	d = fF
	c = b
	e = fG
	goto a
cQ:
	eO = ge
	d7 = -100
cR:
	gg = m.G1
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(gg+389632+d7+100))))
	gh = q7 & 127
	gi = m.Env.PyBytes_FromStringAndSize(m, cD+eO, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gg+935620+d7+1128))) = gi
	if gi != 0 {
		goto cS
	}
	eP = 0
	eQ = 1
	gj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gj {
		d = eP
		c = b
		e = eQ
		goto a
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gk
	if gk != 0 {
		d = eP
		c = b
		e = eQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	d = eP
	c = b
	e = eQ
	goto a
cN:
	q6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(q6+935620+d4+284))) = d6
	ge = eM + ga
	gf = eN + 1
	if gf != 186 {
		eM = ge
		d4 = d4 + 4
		eN = gf
		goto cM
	}
	goto cQ
cT:
	gm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gm {
		goto ae
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gn
	if gn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	eR = 284
cU:
	gp = 1
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8+935620+eR)))
	ra = m.Env.PyObject_Hash(m, q9)
	a = m.M
	if ra == -1 {
		goto cV
	}
	gq = eR + 4
	if gq == 1128 {
		goto cW
	}
	eR = gq
	goto cU
cS:
	gl = d7 + 4
	if gl != 0 {
		eO = eO + gh
		d7 = gl
		goto cR
	}
	goto cT
cW:
	cF = 0
	rb = m.G1
	gr = m.Env.PyLong_FromLong(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[37]))) = gr
	if gr == cF {
		d = cF
		c = b
		e = gp
		goto a
	}
	eS = 1
	rc = m.G1
	gs = m.Env.PyLong_FromLong(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[38]))) = gs
	if gs == 0 {
		d = cF
		c = b
		e = eS
		goto a
	}
	rd = m.G1
	gt = m.Env.PyLong_FromLong(m, int32(128))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[39]))) = gt
	if gt == 0 {
		d = cF
		c = b
		e = eS
		goto a
	}
	re = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = re
	gu = 1
	cG = m.Env.PyTuple_Pack(m, gu, b)
	a = m.M
	if cG == 0 {
		goto cX
	}
	gv = m.G1
	gw = Fn6561(m, 0, gv+755440, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[40]))) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gx {
		eT = gw
		goto cY
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gy
	if gy != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cZ:
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[40])))
	eT = rg
cY:
	if eT != 0 {
		gz = eT
		goto af
	}
cX:
	rh = m.Env.PyErr_Occurred(m)
	a = m.M
	if rh == 0 {
		goto c0
	}
	d = 1
	c = b
	e = gu
	goto a
cV:
	d = 0
	c = b
	e = gp
	goto a
af:
	gA = m.G1
	gB = 0
	gC = Fn6561(m, gz, gA+755528, gB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[41]))) = gC
	if gC == gB {
		goto c1
	}
	gD = m.G1
	gE = 0
	gF = Fn6561(m, gE, gD+755548, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[42]))) = gF
	if gF != 0 {
		goto c2
	}
c1:
	rk = m.Env.PyErr_Occurred(m)
	a = m.M
	if rk != 0 {
		goto d
	}
c2:
	rl = m.Env.PyErr_Occurred(m)
	a = m.M
	if rl != 0 {
		goto d
	}
	rm = m.Env.PyErr_Occurred(m)
	a = m.M
	if rm != 0 {
		goto d
	}
	rn = m.Env.PyErr_Occurred(m)
	a = m.M
	if rn != 0 {
		goto d
	}
	eU = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[40])))
	gG = Fn6561(m, ro, eU+756112, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[43]))) = gG
	if gG != 0 {
		goto c3
	}
	rp = m.Env.PyErr_Occurred(m)
	a = m.M
	if rp != 0 {
		goto d
	}
c3:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[44])))
	if rr == 0 {
		goto c4
	}
	eV = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[30])))
	rt = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[45])))
	ru = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[46])))
	rv = m.Env.PyObject_SetAttr(m, rs, rt, ru)
	a = m.M
	if rv < 0 {
		goto d
	}
c4:
	eW = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eW == 0 {
		goto d
	}
	rw = m.G1
	rx = m.Env.PyDict_GetItemString(m, eW, rw+25356)
	a = m.M
	if rx != 0 {
		goto c5
	}
	gH = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[30])))
	rz = m.Env.PyDict_SetItemString(m, eW, gH+25356, ry)
	a = m.M
	if rz < 0 {
		goto d
	}
c5:
	rA = Fn6562(m)
	a = m.M
	if rA < 0 {
		goto d
	}
	rB = Fn6563(m)
	a = m.M
	if rB < 0 {
		goto d
	}
	rC = Fn6564(m)
	a = m.M
	if rC < 0 {
		goto d
	}
	rD = Fn6565(m)
	a = m.M
	if rD < 0 {
		goto d
	}
	rE = Fn6566(m)
	a = m.M
	if rE < 0 {
		goto d
	}
	rF = Fn6567(m)
	a = m.M
	if rF < 0 {
		goto d
	}
	rG = Fn6568(m)
	a = m.M
	if rG < 0 {
		goto d
	}
	rH = Fn6569(m)
	a = m.M
	if rH < 0 {
		goto d
	}
	rI = Fn6570(m)
	a = m.M
	if rI < 0 {
		goto d
	}
	rJ = Fn6571(m)
	a = m.M
	if rJ < 0 {
		goto d
	}
	rK = Fn6572(m)
	a = m.M
	if rK < 0 {
		goto d
	}
	n = 1
	rL = Fn6573(m)
	a = m.M
	if 0 <= rL {
		goto c6
	}
	d = n
	c = b
	e = 1
	goto a
c0:
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[40])))
	gz = rj
	goto af
d:
	qC = 1
	d = qC
	c = b
	e = qC
	goto a
c6:
	eX = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[31])))
	rN = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[47])))
	rO = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[48])))
	rP = m.Env.PyDict_SetItem(m, rM, rN, rO)
	a = m.M
	if !(0 <= rP) {
		d = n
		c = b
		e = 3
		goto a
	}
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[49])))
	d8 = 0
	b1 = Fn6574(m, rR, d8, d8, d8, d8)
	a = m.M
	if b1 == 0 {
		d = n
		c = b
		e = 12
		goto a
	}
	gI = 0
	gJ = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[31])))
	rT = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[49])))
	rU = m.Env.PyDict_SetItem(m, rS, rT, b1)
	a = m.M
	if gI <= rU {
		goto c7
	}
	al = 12
	am = b1
	an = gI
h:
	qo = 0
	eq = al
	er = am
	es = qo
	et = an
	eu = qo
v:
	qp = 0
	g = eq
	h = qp
	f = er
	i = es
	j = et
	k = eu
	l = qp
b:
	qq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qq {
		goto ag
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = qr
	if qr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	if h == 0 {
		dH = g
		dI = i
		dJ = j
		dK = k
		dL = l
		goto w
	}
	ar = g
	as = h
	at = i
	au = j
	av = k
	aw = l
i:
	qs = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < qs {
		dH = ar
		dI = at
		dJ = au
		dK = av
		dL = aw
		goto w
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = qt
	if qt != 0 {
		dH = ar
		dI = at
		dJ = au
		dK = av
		dL = aw
		goto w
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	dH = ar
	dI = at
	dJ = au
	dK = av
	dL = aw
w:
	if dL == 0 {
		dM = dH
		dN = dI
		dO = dJ
		dP = dK
		goto x
	}
	aF = dH
	aG = dI
	aH = dJ
	aI = dK
	aJ = dL
k:
	qu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qu {
		dM = aF
		dN = aG
		dO = aH
		dP = aI
		goto x
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qv
	if qv != 0 {
		dM = aF
		dN = aG
		dO = aH
		dP = aI
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	dM = aF
	dN = aG
	dO = aH
	dP = aI
x:
	if dN == 0 {
		dQ = n
		dR = b
		dS = dM
		dT = dO
		dU = dP
		goto y
	}
	B = n
	C = b
	D = dM
	E = dN
	F = dO
	G = dP
e:
	qw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qw {
		dQ = B
		dR = C
		dS = D
		dT = F
		dU = G
		goto y
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = qx
	if qx != 0 {
		dQ = B
		dR = C
		dS = D
		dT = F
		dU = G
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	dQ = B
	dR = C
	dS = D
	dT = F
	dU = G
y:
	if dU == 0 {
		dV = dQ
		dW = dR
		dX = dS
		dY = dT
		goto z
	}
	v = dQ
	w = dR
	x = dS
	y = dT
	z = dU
c:
	qy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qy {
		dV = v
		dW = w
		dX = x
		dY = y
		goto z
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qz
	if qz != 0 {
		dV = v
		dW = w
		dX = x
		dY = y
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	dV = v
	dW = w
	dX = x
	dY = y
z:
	if dY == 0 {
		d = dV
		c = dW
		e = dX
		goto a
	}
	ev = dV
	ew = dW
	ex = dX
	ey = dY
c8:
	qA = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < qA {
		d = ev
		c = ew
		e = ex
		goto a
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = qB
	if qB != 0 {
		d = ev
		c = ew
		e = ex
		goto a
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	d = ev
	c = ew
	e = ex
	goto a
c7:
	gK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gK {
		goto ah
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gL
	if gL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ah:
	gM = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rV
	eY = 0
	rW = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[51])))
	by = Fn6574(m, rW, b+48, 1, eY, eY)
	a = m.M
	if by == 0 {
		d = 1
		c = b
		e = 13
		goto a
	}
	gN = 13
	rX = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[50])))
	b2 = Fn6575(m, by, gO)
	a = m.M
	if b2 == 0 {
		al = gN
		am = by
		an = eY
		goto h
	}
	gP = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[31])))
	r0 = m.Env.PyDict_SetItem(m, rZ, gO, b2)
	a = m.M
	if r0 < gP {
		bt = gN
		bu = b2
		bv = by
		bw = gP
		goto l
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gQ {
		goto ai
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gR
	if gR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ai:
	gS = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gS {
		goto aj
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gT
	if gT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aj:
	cH = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r2
	Dq = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Dq
	Dr = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Dr
	r3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[56])))
	gU = 0
	b3 = Fn6574(m, r3, b+48, 6, gU, gU)
	a = m.M
	if b3 != 0 {
		goto c9
	}
	d = 1
	c = b
	e = 14
	goto a
ak:
	qn = 0
	g = qi
	h = qj
	f = qk
	i = qn
	j = ql
	k = qm
	l = qn
	goto b
l:
	qi = bt
	qj = bu
	qk = bv
	ql = 0
	qm = bw
	goto ak
c9:
	d9 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r4
	r5 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r5
	Ds = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Ds
	Dt = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Dt
	eZ = 0
da:
	gV = *(*int32)(unsafe.Add(a, uint32(b+48+eZ)))
	b4 = Fn6575(m, b3, gV)
	a = m.M
	if b4 == 0 {
		goto al
	}
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[31])))
	r8 = m.Env.PyDict_SetItem(m, r7, gV, b4)
	a = m.M
	if r8 < 0 {
		goto al
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gW {
		goto am
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gX
	if gX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
am:
	gY = eZ + 4
	if gY != 24 {
		eZ = gY
		goto da
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gZ {
		goto an
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = g0
	if g0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
an:
	g1 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r9
	e0 = 0
	sa = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[49])))
	bz = Fn6574(m, sa, b+48, 1, e0, e0)
	a = m.M
	if bz != 0 {
		goto db
	}
	d = 1
	c = b
	e = 22
	goto a
r:
	al = dF
	am = dG
	an = 0
	goto h
A:
	qi = fB
	qj = fC
	qk = fD
	ql = fE
	qm = 0
	goto ak
ao:
	qh = 0
	g = qc
	h = qd
	f = qe
	i = qf
	j = qg
	k = qh
	l = qh
	goto b
ap:
	qc = aM
	qd = I
	qe = Y
	qf = J
	qg = 0
	goto ao
f:
	qb = 0
	ar = L
	as = N
	at = O
	au = qb
	av = qb
	aw = P
	goto i
aq:
	L = 71
	N = Z
	O = K
	P = T
	goto f
ar:
	qa = 0
	aF = p7
	aG = qa
	aH = p8
	aI = qa
	aJ = p9
	goto k
m:
	p6 = 0
	g = bo
	h = p6
	f = bp
	i = bq
	j = br
	k = p6
	l = bs
	goto b
o:
	bo = cC
	bp = q
	bq = s
	br = 0
	bs = u
	goto m
as:
	B = n
	C = b
	D = 100
	E = p4
	F = 0
	G = p5
	goto e
g:
	eq = ae
	er = af
	es = ag
	et = 0
	eu = ah
	goto v
p:
	g = 101
	h = cB
	f = t
	i = r
	j = 0
	k = ao
	l = o
	goto b
at:
	g = 119
	h = bg
	f = t
	i = r
	j = 0
	k = p3
	l = o
	goto b
au:
	g = 124
	h = p2
	f = t
	i = r
	j = 0
	k = bh
	l = o
	goto b
av:
	g = 132
	h = bi
	f = t
	i = r
	j = 0
	k = p1
	l = o
	goto b
s:
	g = 137
	h = ep
	f = t
	i = r
	j = 0
	k = aN
	l = o
	goto b
t:
	g = 218
	h = aO
	f = t
	i = r
	j = 0
	k = eo
	l = o
	goto b
aw:
	g = 99
	h = p0
	f = t
	i = r
	j = 0
	k = bj
	l = o
	goto b
B:
	eq = 240
	er = a9
	es = p
	et = bN
	eu = fA
	goto v
n:
	pZ = 0
	B = n
	C = b
	D = bm
	E = bn
	F = pZ
	G = pZ
	goto e
ax:
	d = 1
	c = b
	e = 256
	goto a
ay:
	d = 1
	c = b
	e = 262
	goto a
az:
	d = 1
	c = b
	e = 276
	goto a
aA:
	pY = 0
	L = pW
	N = pX
	O = pY
	P = pY
	goto f
q:
	ar = bT
	as = ap
	at = cA
	au = aj
	av = 0
	aw = W
	goto i
aB:
	d = 1
	c = b
	e = 286
	goto a
aC:
	d = 1
	c = b
	e = 292
	goto a
C:
	pV = 0
	ar = 292
	as = be
	at = pV
	au = bV
	av = pV
	aw = fz
	goto i
aD:
	d = 1
	c = b
	e = 327
	goto a
aE:
	d = 1
	c = b
	e = 336
	goto a
u:
	pU = 0
	ar = po
	as = bY
	at = pU
	au = aR
	av = pU
	aw = en
	goto i
aF:
	fB = 24
	fC = b8
	fD = b7
	fE = 0
	goto A
al:
	fB = 14
	fC = b4
	fD = b3
	fE = 0
	goto A
db:
	g2 = 22
	sb = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[57])))
	b5 = Fn6575(m, bz, g3)
	a = m.M
	if b5 == 0 {
		al = g2
		am = bz
		an = e0
		goto h
	}
	g4 = 0
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[31])))
	se = m.Env.PyDict_SetItem(m, sd, g3, b5)
	a = m.M
	if se < g4 {
		bt = g2
		bu = b5
		bv = bz
		bw = g4
		goto l
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < g5 {
		goto aG
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = g6
	if g6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aG:
	g7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g7 {
		goto aH
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = g8
	if g8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aH:
	g9 = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sf
	e1 = 0
	sg = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[59])))
	bA = Fn6574(m, sg, b+48, 1, e1, e1)
	a = m.M
	if bA == 0 {
		d = 1
		c = b
		e = 23
		goto a
	}
	ha = 23
	sh = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[58])))
	b6 = Fn6575(m, bA, hb)
	a = m.M
	if b6 == 0 {
		al = ha
		am = bA
		an = e1
		goto h
	}
	hc = 0
	si = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[31])))
	sk = m.Env.PyDict_SetItem(m, sj, hb, b6)
	a = m.M
	if sk < hc {
		bt = ha
		bu = b6
		bv = bA
		bw = hc
		goto l
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hd {
		goto aI
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = he
	if he != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aI:
	hf = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hf {
		goto aJ
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hg
	if hg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aJ:
	aK = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sl
	sm = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sn
	so = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = so
	sp = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = st
	su = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[69])))
	hh = 0
	b7 = Fn6574(m, su, b+48, 9, hh, hh)
	a = m.M
	if b7 == 0 {
		d = 1
		c = b
		e = 24
		goto a
	}
	aS = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sv
	sw = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sx
	sy = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sz
	sA = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sA
	sB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sB
	sC = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sC
	sD = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = sD
	e2 = 0
dc:
	hi = *(*int32)(unsafe.Add(a, uint32(b+48+e2)))
	b8 = Fn6575(m, b7, hi)
	a = m.M
	if b8 == 0 {
		goto aF
	}
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[31])))
	sG = m.Env.PyDict_SetItem(m, sF, hi, b8)
	a = m.M
	if sG < 0 {
		goto aF
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hj {
		goto aK
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hk
	if hk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aK:
	hl = e2 + 4
	if hl != 36 {
		e2 = hl
		goto dc
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hm {
		goto aL
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hn
	if hn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aL:
	ho = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sH
	e3 = 0
	sI = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[71])))
	bB = Fn6574(m, sI, b+48, 1, e3, e3)
	a = m.M
	if bB == 0 {
		d = 1
		c = b
		e = 35
		goto a
	}
	hp = 35
	sJ = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[70])))
	b9 = Fn6575(m, bB, hq)
	a = m.M
	if b9 == 0 {
		al = hp
		am = bB
		an = e3
		goto h
	}
	hr = 0
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[31])))
	sM = m.Env.PyDict_SetItem(m, sL, hq, b9)
	a = m.M
	if sM < hr {
		bt = hp
		bu = b9
		bv = bB
		bw = hr
		goto l
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hs {
		goto aM
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ht
	if ht != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aM:
	hu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hu {
		goto aN
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hv
	if hv != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aN:
	e4 = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sN
	sO = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[73])))
	hw = 1
	sP = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[74])))
	bC = Fn6574(m, sO, b+48, hw, sP, hw)
	a = m.M
	if bC == 0 {
		d = 1
		c = b
		e = 37
		goto a
	}
	hx = 37
	sQ = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[72])))
	ca = Fn6575(m, bC, hy)
	a = m.M
	if ca == 0 {
		dF = hx
		dG = bC
		goto r
	}
	hz = 0
	sR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[31])))
	sT = m.Env.PyDict_SetItem(m, sS, hy, ca)
	a = m.M
	if sT < hz {
		bt = hx
		bu = ca
		bv = bC
		bw = hz
		goto l
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hA {
		goto aO
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hB
	if hB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aO:
	hC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hC {
		goto aP
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hD
	if hD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aP:
	e5 = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sU
	sV = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[76])))
	hE = 1
	sW = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[77])))
	bD = Fn6574(m, sV, b+48, hE, sW, hE)
	a = m.M
	if bD == 0 {
		d = 1
		c = b
		e = 38
		goto a
	}
	hF = 38
	sX = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[75])))
	cb = Fn6575(m, bD, hG)
	a = m.M
	if cb == 0 {
		dF = hF
		dG = bD
		goto r
	}
	hH = 0
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[31])))
	s0 = m.Env.PyDict_SetItem(m, sZ, hG, cb)
	a = m.M
	if s0 < hH {
		bt = hF
		bu = cb
		bv = bD
		bw = hH
		goto l
	}
	hI = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hI {
		goto aQ
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hJ
	if hJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aQ:
	hK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hK {
		goto aR
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hL
	if hL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aR:
	ea = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[80])))
	s4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[81])))
	aL = Fn6574(m, s3, b+48, 2, s4, 1)
	a = m.M
	if aL == 0 {
		d = 1
		c = b
		e = 39
		goto a
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[79])))
	eb = 39
	hO = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[78])))
	cc = Fn6575(m, aL, hO)
	a = m.M
	if cc == 0 {
		dF = eb
		dG = aL
		goto r
	}
	hP = 0
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[31])))
	s7 = m.Env.PyDict_SetItem(m, s6, hO, cc)
	a = m.M
	if s7 < hP {
		fB = eb
		fC = cc
		fD = aL
		fE = hP
		goto A
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hQ {
		goto aS
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hR
	if hR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aS:
	cd = Fn6575(m, aL, hN)
	a = m.M
	if cd == 0 {
		dF = eb
		dG = aL
		goto r
	}
	hS = 0
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[31])))
	ta = m.Env.PyDict_SetItem(m, s9, hN, cd)
	a = m.M
	if ta < hS {
		bt = eb
		bu = cd
		bv = aL
		bw = hS
		goto l
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hT {
		goto aT
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hU
	if hU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aT:
	hV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hV {
		goto aU
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hW
	if hW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aU:
	hX = 41
	tb = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[65])))
	cI = Fn6576(m, tc)
	a = m.M
	if cI == 0 {
		d = 1
		c = b
		e = hX
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = te
	ce = Fn6577(m, cI, b+52, -2147483647)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hY {
		goto aV
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = hZ
	if hZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aV:
	if ce == 0 {
		d = 1
		c = b
		e = hX
		goto a
	}
	h0 = 0
	h1 = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[31])))
	tg = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[82])))
	th = m.Env.PyDict_SetItem(m, tf, tg, ce)
	a = m.M
	if !(h0 <= th) {
		al = 41
		am = ce
		an = h0
		goto h
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h2 {
		goto aW
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h3
	if h3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aW:
	h4 = 42
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[65])))
	cJ = Fn6576(m, tj)
	a = m.M
	if cJ == 0 {
		d = 1
		c = b
		e = h4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tl
	cf = Fn6577(m, cJ, b+52, -2147483647)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < h5 {
		goto aX
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = h6
	if h6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aX:
	if cf == 0 {
		d = 1
		c = b
		e = h4
		goto a
	}
	h7 = 0
	h8 = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[31])))
	tn = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[83])))
	to = m.Env.PyDict_SetItem(m, tm, tn, cf)
	a = m.M
	if !(h7 <= to) {
		al = 42
		am = cf
		an = h7
		goto h
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h9 {
		goto aY
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ia
	if ia != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aY:
	ib = 43
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[63])))
	cK = Fn6576(m, tq)
	a = m.M
	if cK == 0 {
		d = 1
		c = b
		e = ib
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ts
	cg = Fn6577(m, cK, b+52, -2147483647)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ic {
		goto aZ
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = id
	if id != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aZ:
	if cg == 0 {
		d = 1
		c = b
		e = ib
		goto a
	}
	ie = 0
	ig = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[31])))
	tu = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[84])))
	tv = m.Env.PyDict_SetItem(m, tt, tu, cg)
	a = m.M
	if !(ie <= tv) {
		al = 43
		am = cg
		an = ie
		goto h
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ih {
		goto a0
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ii
	if ii != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
a0:
	ij = 53
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[78])))
	cL = Fn6576(m, tx)
	a = m.M
	if cL == 0 {
		d = 1
		c = b
		e = ij
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tz
	ch = Fn6577(m, cL, b+52, -2147483647)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ik {
		goto a1
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = il
	if il != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
a1:
	if ch == 0 {
		d = 1
		c = b
		e = ij
		goto a
	}
	im = 0
	in = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[31])))
	tB = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[85])))
	tC = m.Env.PyDict_SetItem(m, tA, tB, ch)
	a = m.M
	if !(im <= tC) {
		al = 44
		am = ch
		an = im
		goto h
	}
	io = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < io {
		goto a2
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ip
	if ip != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
a2:
	iq = 0
	e6 = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[34])))
	ir = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[86])))
	tE = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[87])))
	bE = Fn6578(m, iq, tD, ir, ir, tE)
	a = m.M
	if bE == 0 {
		d = 1
		c = b
		e = 56
		goto a
	}
	is = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[34])))
	tG = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[86])))
	it = 56
	tH = m.G8
	bF = Fn6579(m, tH, tG, tF, bE)
	a = m.M
	if bF == 0 {
		al = it
		am = bE
		an = iq
		goto h
	}
	tI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	iu = 0
	iv = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[31])))
	tK = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[86])))
	tL = m.Env.PyDict_SetItem(m, tJ, tK, bF)
	a = m.M
	if tL < iu {
		bt = it
		bu = bF
		bv = bE
		bw = iu
		goto l
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iw {
		goto a3
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ix
	if ix != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
a3:
	iy = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iy {
		goto a4
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iz
	if iz != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a4:
	iA = 60
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[86])))
	cM = Fn6576(m, tN)
	a = m.M
	if cM == 0 {
		d = 1
		c = b
		e = iA
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ci = Fn6577(m, cM, b+52, -2147483648)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < iB {
		goto a5
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = iC
	if iC != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
a5:
	if ci == 0 {
		d = 1
		c = b
		e = iA
		goto a
	}
	ec = 0
	iD = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[31])))
	tP = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[88])))
	tQ = m.Env.PyDict_SetItem(m, tO, tP, ci)
	a = m.M
	if !(ec <= tQ) {
		al = 60
		am = ci
		an = ec
		goto h
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iE {
		goto a6
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iF
	if iF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a6:
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[62])))
	cj = Fn6576(m, tS)
	a = m.M
	if cj == 0 {
		d = 1
		c = b
		e = 63
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	iG = 63
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Q == 0 {
		al = iG
		am = cj
		an = ec
		goto h
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iH {
		goto a7
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iI
	if iI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a7:
	iJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iJ {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = iJ + 1
dd:
	I = Fn6580(m, Q)
	a = m.M
	if I == 0 {
		e7 = 0
		g = iG
		h = e7
		f = Q
		i = e7
		j = ec
		k = e7
		l = Q
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iK {
		goto a8
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iL
	if iL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a8:
	Y = Fn6581(m, I)
	a = m.M
	if Y == 0 {
		L = 63
		N = I
		O = 0
		P = Q
		goto f
	}
	aM = 63
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[89])))
	tT = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[87])))
	J = Fn6578(m, Y, I, iN, iN, tT)
	a = m.M
	if J == 0 {
		e8 = 0
		g = aM
		h = I
		f = Y
		i = e8
		j = e8
		k = e8
		l = Q
		goto b
	}
	if I == Q {
		goto de
	}
	iO = 0
	tU = m.G1
	tV = m.Env.PyDict_SetItemString(m, J, tU+104136, Q)
	a = m.M
	if !(iO <= tV) {
		g = aM
		h = I
		f = Y
		i = J
		j = iO
		k = 0
		l = Q
		goto b
	}
de:
	iP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iP {
		goto a9
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iQ
	if iQ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a9:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		goto ap
	}
	iR = 0
	iS = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[90])))
	tX = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[91])))
	tY = m.Env.PyDict_SetItem(m, R, tW, tX)
	a = m.M
	if !(iR <= tY) {
		g = aM
		h = I
		f = Y
		i = J
		j = iR
		k = 0
		l = R
		goto b
	}
	iT = 0
	iU = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[92])))
	t0 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[91])))
	t1 = m.Env.PyDict_SetItem(m, R, tZ, t0)
	a = m.M
	if !(iT <= t1) {
		g = aM
		h = I
		f = Y
		i = J
		j = iT
		k = 0
		l = R
		goto b
	}
	iV = 0
	iW = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[93])))
	t3 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[94])))
	t4 = m.Env.PyDict_SetItem(m, R, t2, t3)
	a = m.M
	if !(iV <= t4) {
		g = aM
		h = I
		f = Y
		i = J
		j = iV
		k = 0
		l = R
		goto b
	}
	iX = 0
	iY = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[95])))
	t6 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[91])))
	t7 = m.Env.PyDict_SetItem(m, R, t5, t6)
	a = m.M
	if !(iX <= t7) {
		g = aM
		h = I
		f = Y
		i = J
		j = iX
		k = 0
		l = R
		goto b
	}
	iZ = 0
	i0 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[96])))
	t9 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[94])))
	ua = m.Env.PyDict_SetItem(m, R, t8, t9)
	a = m.M
	if !(iZ <= ua) {
		g = aM
		h = I
		f = Y
		i = J
		j = iZ
		k = 0
		l = R
		goto b
	}
	ub = *(*int32)(unsafe.Add(a, uint32(J)+4))
	uc = m.G9
	ud = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[97])))
	if ub != uc {
		goto df
	}
	ue = m.Env.PyDict_SetItem(m, J, i1, R)
	a = m.M
	i2 = ue
dg:
	i3 = 0
	if i3 <= i2 {
		goto dh
	}
	g = aM
	h = I
	f = Y
	i = J
	j = i3
	k = 0
	l = R
	goto b
df:
	uf = m.Env.PyObject_SetItem(m, J, i1, R)
	a = m.M
	i2 = uf
	goto dg
dh:
	i4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i4 {
		goto ba
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i5
	if i5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ba:
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[89])))
	bG = Fn6579(m, Y, uh, I, J)
	a = m.M
	if bG == 0 {
		goto ap
	}
	ui = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	i6 = 0
	i7 = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[31])))
	uk = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[89])))
	ul = m.Env.PyDict_SetItem(m, uj, uk, bG)
	a = m.M
	if !(i6 <= ul) {
		g = aM
		h = I
		f = Y
		i = J
		j = 0
		k = i6
		l = bG
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < i8 {
		goto bb
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = i9
	if i9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bb:
	ja = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ja {
		goto bc
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jb
	if jb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bc:
	jc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jc {
		goto bd
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jd
	if jd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bd:
	je = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < je {
		goto be
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jf
	if jf != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[64])))
	ck = Fn6576(m, un)
	a = m.M
	if ck == 0 {
		d = 1
		c = b
		e = 71
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ck
	S = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if S == 0 {
		jg = 0
		L = 71
		N = ck
		O = jg
		P = jg
		goto f
	}
	jh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jh {
		goto bf
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ji
	if ji != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bf:
	jj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jj {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = jj + 1
di:
	ed = 71
	K = Fn6580(m, S)
	a = m.M
	if K == 0 {
		ee = 0
		g = ed
		h = S
		f = S
		i = ee
		j = ee
		k = ee
		l = ee
		goto b
	}
	jk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jk {
		goto bg
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jl
	if jl != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bg:
	jm = 0
	Z = Fn6581(m, K)
	a = m.M
	if Z == 0 {
		eq = ed
		er = S
		es = K
		et = jm
		eu = 0
		goto v
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[98])))
	uo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[87])))
	T = Fn6578(m, Z, K, jo, jo, uo)
	a = m.M
	if T == 0 {
		qc = ed
		qd = Z
		qe = S
		qf = K
		qg = jm
		goto ao
	}
	if K == S {
		goto dj
	}
	jp = 0
	up = m.G1
	uq = m.Env.PyDict_SetItemString(m, T, up+104136, S)
	a = m.M
	if !(jp <= uq) {
		g = ed
		h = Z
		f = S
		i = K
		j = 0
		k = jp
		l = T
		goto b
	}
dj:
	jq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jq {
		goto bh
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jr
	if jr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bh:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		goto aq
	}
	js = 0
	cN = 71
	jt = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[93])))
	us = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[94])))
	ut = m.Env.PyDict_SetItem(m, aa, ur, us)
	a = m.M
	if !(js <= ut) {
		g = cN
		h = Z
		f = aa
		i = K
		j = js
		k = 0
		l = T
		goto b
	}
	ju = 0
	jv = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[99])))
	uv = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[100])))
	uw = m.Env.PyDict_SetItem(m, aa, uu, uv)
	a = m.M
	if !(ju <= uw) {
		g = cN
		h = Z
		f = aa
		i = K
		j = ju
		k = 0
		l = T
		goto b
	}
	jw = 0
	jx = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[101])))
	uy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[100])))
	uz = m.Env.PyDict_SetItem(m, aa, ux, uy)
	a = m.M
	if !(jw <= uz) {
		g = cN
		h = Z
		f = aa
		i = K
		j = jw
		k = 0
		l = T
		goto b
	}
	jy = 0
	jz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[96])))
	uB = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[94])))
	uC = m.Env.PyDict_SetItem(m, aa, uA, uB)
	a = m.M
	if !(jy <= uC) {
		g = cN
		h = Z
		f = aa
		i = K
		j = jy
		k = 0
		l = T
		goto b
	}
	uD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	uE = m.G9
	uF = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[97])))
	if uD != uE {
		goto dk
	}
	uG = m.Env.PyDict_SetItem(m, T, jA, aa)
	a = m.M
	jB = uG
dl:
	jC = 0
	if jC <= jB {
		goto dm
	}
	g = cN
	h = Z
	f = aa
	i = K
	j = 0
	k = jC
	l = T
	goto b
dk:
	uH = m.Env.PyObject_SetItem(m, T, jA, aa)
	a = m.M
	jB = uH
	goto dl
dm:
	jD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jD {
		goto bi
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jE
	if jE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bi:
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[98])))
	bH = Fn6579(m, Z, uJ, K, T)
	a = m.M
	if bH == 0 {
		goto aq
	}
	uK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	jF = 0
	jG = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[31])))
	uM = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[98])))
	uN = m.Env.PyDict_SetItem(m, uL, uM, bH)
	a = m.M
	if !(jF <= uN) {
		g = 71
		h = Z
		f = bH
		i = K
		j = jF
		k = 0
		l = T
		goto b
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jH {
		goto bj
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jI
	if jI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bj:
	jJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jJ {
		goto bk
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jK
	if jK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bk:
	jL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jL {
		goto bl
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jM
	if jM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bl:
	jN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jN {
		goto bm
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jO
	if jO != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bm:
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[61])))
	bI = Fn6576(m, uP)
	a = m.M
	if bI == 0 {
		d = 1
		c = b
		e = 78
		goto a
	}
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[82])))
	cl = Fn6576(m, uR)
	a = m.M
	if cl == 0 {
		bm = 78
		bn = bI
		goto n
	}
	cm = Fn6582(m, bI, cl)
	a = m.M
	if cm == 0 {
		L = 78
		N = cl
		O = bI
		P = 0
		goto f
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jP {
		goto bn
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jQ
	if jQ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bn:
	jR = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jR {
		goto bo
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jS
	if jS != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	U = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if U == 0 {
		p7 = 78
		p8 = 0
		p9 = cm
		goto ar
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jT {
		goto bp
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jU
	if jU != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bp:
	jV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jV {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = jV + 1
dn:
	e9 = 78
	s = Fn6580(m, U)
	a = m.M
	if s == 0 {
		L = e9
		N = U
		O = 0
		P = U
		goto f
	}
	jW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jW {
		goto bq
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jX
	if jX != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bq:
	jY = 0
	u = Fn6581(m, s)
	a = m.M
	if u == 0 {
		jZ = 0
		ar = e9
		as = U
		at = s
		au = jZ
		av = jY
		aw = jZ
		goto i
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[102])))
	uS = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[87])))
	q = Fn6578(m, u, s, j1, j1, uS)
	a = m.M
	if q == 0 {
		ar = e9
		as = U
		at = s
		au = 0
		av = jY
		aw = u
		goto i
	}
	if s == U {
		goto do
	}
	j2 = 0
	uT = m.G1
	uU = m.Env.PyDict_SetItemString(m, q, uT+104136, U)
	a = m.M
	if !(j2 <= uU) {
		g = 78
		h = U
		f = q
		i = s
		j = j2
		k = 0
		l = u
		goto b
	}
do:
	j3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j3 {
		goto br
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = j4
	if j4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
br:
	cO = 79
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		cC = cO
		goto o
	}
	j5 = 0
	j6 = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[103])))
	uW = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[104])))
	uX = m.Env.PyDict_SetItem(m, ax, uV, uW)
	a = m.M
	if !(j5 <= uX) {
		g = cO
		h = ax
		f = q
		i = s
		j = j5
		k = 0
		l = u
		goto b
	}
	j7 = 0
	j8 = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[105])))
	uZ = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[106])))
	u0 = m.Env.PyDict_SetItem(m, ax, uY, uZ)
	a = m.M
	if !(j7 <= u0) {
		g = cO
		h = ax
		f = q
		i = s
		j = j7
		k = 0
		l = u
		goto b
	}
	j9 = 0
	cP = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[107])))
	u2 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[87])))
	u3 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[31])))
	u4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[108])))
	aT = Fn6583(m, cP+755040, j9, u1, u2, u3, u4)
	a = m.M
	if aT == 0 {
		g = cO
		h = ax
		f = q
		i = s
		j = j9
		k = 0
		l = u
		goto b
	}
	u5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = ax
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cQ {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cQ + 1
	if cQ == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cQ
	if cQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	u6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	u7 = m.G9
	u8 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[109])))
	if u6 != u7 {
		goto dp
	}
	u9 = m.Env.PyDict_SetItem(m, q, ka, aT)
	a = m.M
	kb = u9
dq:
	kc = 0
	if kc <= kb {
		goto dr
	}
	g = cO
	h = kc
	f = q
	i = s
	j = 0
	k = aT
	l = u
	goto b
dp:
	va = m.Env.PyObject_SetItem(m, q, ka, aT)
	a = m.M
	kb = va
	goto dq
dr:
	kd = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kd {
		goto bs
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ke
	if ke != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bs:
	ef = 83
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		cC = ef
		goto o
	}
	kf = 0
	kg = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[110])))
	vc = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[89])))
	vd = m.Env.PyDict_SetItem(m, aU, vb, vc)
	a = m.M
	if !(kf <= vd) {
		g = ef
		h = 0
		f = q
		i = s
		j = kf
		k = aU
		l = u
		goto b
	}
	kh = 0
	cR = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[111])))
	vf = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[87])))
	vg = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[31])))
	vh = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[112])))
	aV = Fn6583(m, cR+755056, kh, ve, vf, vg, vh)
	a = m.M
	if aV == 0 {
		g = ef
		h = 0
		f = q
		i = s
		j = kh
		k = aU
		l = u
		goto b
	}
	vi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = aU
	cS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cS {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cS + 1
	if cS == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	vj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	vk = m.G9
	vl = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[113])))
	if vj != vk {
		goto ds
	}
	vm = m.Env.PyDict_SetItem(m, q, ki, aV)
	a = m.M
	kj = vm
dt:
	kk = 0
	if kk <= kj {
		goto du
	}
	g = ef
	h = aV
	f = q
	i = s
	j = 0
	k = kk
	l = u
	goto b
ds:
	vn = m.Env.PyObject_SetItem(m, q, ki, aV)
	a = m.M
	kj = vn
	goto dt
du:
	kl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kl {
		goto bt
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = km
	if km != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bt:
	eg = 86
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		cC = eg
		goto o
	}
	kn = 0
	ko = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[110])))
	vp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[98])))
	vq = m.Env.PyDict_SetItem(m, aW, vo, vp)
	a = m.M
	if !(kn <= vq) {
		g = eg
		h = aW
		f = q
		i = s
		j = kn
		k = 0
		l = u
		goto b
	}
	kp = 0
	cT = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[114])))
	vs = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[87])))
	vt = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[31])))
	vu = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[115])))
	aX = Fn6583(m, cT+755072, kp, vr, vs, vt, vu)
	a = m.M
	if aX == 0 {
		g = eg
		h = aW
		f = q
		i = s
		j = kp
		k = 0
		l = u
		goto b
	}
	vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = aW
	cU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cU {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cU + 1
	if cU == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cU
	if cU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
F:
	vw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	vx = m.G9
	vy = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[116])))
	if vw != vx {
		goto dv
	}
	vz = m.Env.PyDict_SetItem(m, q, kq, aX)
	a = m.M
	kr = vz
dw:
	ks = 0
	if ks <= kr {
		goto dx
	}
	g = eg
	h = ks
	f = q
	i = s
	j = 0
	k = aX
	l = u
	goto b
dv:
	vA = m.Env.PyObject_SetItem(m, q, kq, aX)
	a = m.M
	kr = vA
	goto dw
dx:
	kt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kt {
		goto bu
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ku
	if ku != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bu:
	eh = 89
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		cC = eh
		goto o
	}
	kv = 0
	kw = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[110])))
	vC = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[117])))
	vD = m.Env.PyDict_SetItem(m, aY, vB, vC)
	a = m.M
	if !(kv <= vD) {
		g = eh
		h = 0
		f = q
		i = s
		j = kv
		k = aY
		l = u
		goto b
	}
	kx = 0
	cV = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[118])))
	vF = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[87])))
	vG = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[31])))
	vH = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[119])))
	aZ = Fn6583(m, cV+755088, kx, vE, vF, vG, vH)
	a = m.M
	if aZ == 0 {
		g = eh
		h = 0
		f = q
		i = s
		j = kx
		k = aY
		l = u
		goto b
	}
	vI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = aY
	cW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cW {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cW + 1
	if cW == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cW
	if cW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
G:
	vJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	vK = m.G9
	vL = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[120])))
	if vJ != vK {
		goto dy
	}
	vM = m.Env.PyDict_SetItem(m, q, ky, aZ)
	a = m.M
	kz = vM
dz:
	kA = 0
	if kA <= kz {
		goto dA
	}
	g = eh
	h = aZ
	f = q
	i = s
	j = 0
	k = kA
	l = u
	goto b
dy:
	vN = m.Env.PyObject_SetItem(m, q, ky, aZ)
	a = m.M
	kz = vN
	goto dz
dA:
	kB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kB {
		goto bv
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kC
	if kC != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bv:
	cn = 92
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		cC = cn
		goto o
	}
	kD = 0
	kE = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[121])))
	vP = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[60])))
	vQ = m.Env.PyDict_SetItem(m, ai, vO, vP)
	a = m.M
	if !(kD <= vQ) {
		g = cn
		h = ai
		f = q
		i = s
		j = kD
		k = 0
		l = u
		goto b
	}
	kF = 0
	kG = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[122])))
	vS = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[60])))
	vT = m.Env.PyDict_SetItem(m, ai, vR, vS)
	a = m.M
	if !(kF <= vT) {
		g = cn
		h = ai
		f = q
		i = s
		j = kF
		k = 0
		l = u
		goto b
	}
	fa = 0
	kH = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[110])))
	vV = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[82])))
	vW = m.Env.PyDict_SetItem(m, ai, vU, vV)
	a = m.M
	if !(fa <= vW) {
		g = cn
		h = ai
		f = q
		i = s
		j = fa
		k = 0
		l = u
		goto b
	}
	cX = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[123])))
	vY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[87])))
	vZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[31])))
	v0 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[124])))
	a0 = Fn6583(m, cX+755104, 8, vX, vY, vZ, v0)
	a = m.M
	if a0 == 0 {
		g = cn
		h = ai
		f = q
		i = s
		j = fa
		k = 0
		l = u
		goto b
	}
	v1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+76)) = ai
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY + 1
	if cY == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	v2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	v3 = m.G9
	v4 = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[125])))
	if v2 != v3 {
		goto dB
	}
	v5 = m.Env.PyDict_SetItem(m, q, kI, a0)
	a = m.M
	kJ = v5
dC:
	kK = 0
	if kK <= kJ {
		goto dD
	}
	g = cn
	h = kK
	f = q
	i = s
	j = 0
	k = a0
	l = u
	goto b
dB:
	v6 = m.Env.PyObject_SetItem(m, q, kI, a0)
	a = m.M
	kJ = v6
	goto dC
dD:
	kL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kL {
		goto bw
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kM
	if kM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bw:
	kN = 78
	v7 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[102])))
	bJ = Fn6579(m, u, v8, s, q)
	a = m.M
	if bJ == 0 {
		cC = kN
		goto o
	}
	v9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	kO = 0
	kP = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[31])))
	wb = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[102])))
	wc = m.Env.PyDict_SetItem(m, wa, wb, bJ)
	a = m.M
	if !(kO <= wc) {
		g = kN
		h = kO
		f = q
		i = s
		j = 0
		k = bJ
		l = u
		goto b
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kQ {
		goto bx
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kR
	if kR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bx:
	kS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kS {
		goto by
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kT
	if kT != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
by:
	kU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kU {
		goto bz
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kV
	if kV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bz:
	kW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kW {
		goto bA
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kX
	if kX != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bA:
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[61])))
	a1 = Fn6576(m, we)
	a = m.M
	if a1 == 0 {
		d = 1
		c = b
		e = 100
		goto a
	}
	wf = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[84])))
	bK = Fn6576(m, wg)
	a = m.M
	if bK == 0 {
		bm = 100
		bn = a1
		goto n
	}
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[82])))
	co = Fn6576(m, wi)
	a = m.M
	if co == 0 {
		kY = 0
		aF = 100
		aG = a1
		aH = kY
		aI = kY
		aJ = bK
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK
	cp = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cp == 0 {
		bo = 100
		bp = co
		bq = a1
		br = 0
		bs = bK
		goto m
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kZ {
		goto bB
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = k0
	if k0 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bB:
	k1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < k1 {
		goto bC
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = k2
	if k2 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bC:
	cq = Fn6582(m, a1, cp)
	a = m.M
	if cq == 0 {
		p4 = a1
		p5 = cp
		goto as
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < k3 {
		goto bD
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = k4
	if k4 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bD:
	k5 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < k5 {
		goto bE
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = k6
	if k6 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cq
	k7 = 0
	k8 = 100
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		ei = 0
		g = k8
		h = ei
		f = cq
		i = ei
		j = ei
		k = ei
		l = k7
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k9 {
		goto bF
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = la
	if la != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bF:
	lb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lb {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = lb + 1
dE:
	r = Fn6580(m, V)
	a = m.M
	if r == 0 {
		fb = 0
		g = k8
		h = fb
		f = V
		i = fb
		j = fb
		k = V
		l = k7
		goto b
	}
	lc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lc {
		goto bG
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ld
	if ld != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bG:
	t = Fn6581(m, r)
	a = m.M
	if t == 0 {
		p4 = r
		p5 = V
		goto as
	}
	ej = 100
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[126])))
	wj = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[87])))
	o = Fn6578(m, t, r, lf, lf, wj)
	a = m.M
	if o == 0 {
		ae = ej
		af = t
		ag = r
		ah = V
		goto g
	}
	if r == V {
		goto dF
	}
	lg = 0
	wk = m.G1
	wl = m.Env.PyDict_SetItemString(m, o, wk+104136, V)
	a = m.M
	if !(lg <= wl) {
		g = ej
		h = lg
		f = t
		i = r
		j = 0
		k = V
		l = o
		goto b
	}
dF:
	lh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lh {
		goto bH
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = li
	if li != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bH:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		bo = 101
		bp = t
		bq = r
		br = 0
		bs = o
		goto m
	}
	lj = 0
	lk = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[127])))
	wn = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[128])))
	wo = m.Env.PyDict_SetItem(m, ao, wm, wn)
	a = m.M
	if wo < lj {
		cB = lj
		goto p
	}
	ll = 0
	lm = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[93])))
	wq = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[94])))
	wr = m.Env.PyDict_SetItem(m, ao, wp, wq)
	a = m.M
	if wr < ll {
		cB = ll
		goto p
	}
	ln = 0
	lo = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[99])))
	wt = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[100])))
	wu = m.Env.PyDict_SetItem(m, ao, ws, wt)
	a = m.M
	if wu < ln {
		cB = ln
		goto p
	}
	lp = 0
	lq = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[101])))
	ww = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[100])))
	wx = m.Env.PyDict_SetItem(m, ao, wv, ww)
	a = m.M
	if wx < lp {
		cB = lp
		goto p
	}
	lr = 0
	ls = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[96])))
	wz = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[94])))
	wA = m.Env.PyDict_SetItem(m, ao, wy, wz)
	a = m.M
	if wA < lr {
		cB = lr
		goto p
	}
	fc = 0
	cZ = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[129])))
	wC = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[87])))
	wD = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[31])))
	wE = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[130])))
	a2 = Fn6583(m, cZ+755120, fc, wB, wC, wD, wE)
	a = m.M
	if a2 == fc {
		cB = fc
		goto p
	}
	wF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+76)) = ao
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c0 + 1
	if c0 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c0
	if c0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	wG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	wH = m.G9
	wI = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[109])))
	if wG != wH {
		goto dG
	}
	wJ = m.Env.PyDict_SetItem(m, o, lt, a2)
	a = m.M
	lu = wJ
dH:
	lv = 0
	if lv <= lu {
		goto dI
	}
	g = 101
	h = a2
	f = t
	i = r
	j = 0
	k = lv
	l = o
	goto b
dG:
	wK = m.Env.PyObject_SetItem(m, o, lt, a2)
	a = m.M
	lu = wK
	goto dH
dI:
	lw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lw {
		goto bI
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lx
	if lx != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bI:
	bg = m.Env.PyDict_New(m)
	a = m.M
	if bg == 0 {
		bo = 119
		bp = t
		bq = r
		br = 0
		bs = o
		goto m
	}
	ly = 0
	lz = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[110])))
	wM = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[89])))
	wN = m.Env.PyDict_SetItem(m, bg, wL, wM)
	a = m.M
	if wN < ly {
		p3 = ly
		goto at
	}
	fd = 0
	c1 = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[131])))
	wP = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[87])))
	wQ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[31])))
	wR = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[132])))
	a3 = Fn6583(m, c1+755136, fd, wO, wP, wQ, wR)
	a = m.M
	if a3 == fd {
		p3 = fd
		goto at
	}
	wS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+76)) = bg
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2 + 1
	if c2 == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2
	if c2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	wT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	wU = m.G9
	wV = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[113])))
	if wT != wU {
		goto dJ
	}
	wW = m.Env.PyDict_SetItem(m, o, lA, a3)
	a = m.M
	lB = wW
dK:
	lC = 0
	if lC <= lB {
		goto dL
	}
	g = 119
	h = lC
	f = t
	i = r
	j = 0
	k = a3
	l = o
	goto b
dJ:
	wX = m.Env.PyObject_SetItem(m, o, lA, a3)
	a = m.M
	lB = wX
	goto dK
dL:
	lD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lD {
		goto bJ
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lE
	if lE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bJ:
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		bo = 124
		bp = t
		bq = r
		br = 0
		bs = o
		goto m
	}
	lF = 0
	lG = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[110])))
	wZ = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[98])))
	w0 = m.Env.PyDict_SetItem(m, bh, wY, wZ)
	a = m.M
	if w0 < lF {
		p2 = lF
		goto au
	}
	fe = 0
	c3 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[133])))
	w2 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[87])))
	w3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[31])))
	w4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[134])))
	a4 = Fn6583(m, c3+755152, fe, w1, w2, w3, w4)
	a = m.M
	if a4 == fe {
		p2 = fe
		goto au
	}
	w5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = bh
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c4 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c4 + 1
	if c4 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c4
	if c4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
K:
	w6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	w7 = m.G9
	w8 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[116])))
	if w6 != w7 {
		goto dM
	}
	w9 = m.Env.PyDict_SetItem(m, o, lH, a4)
	a = m.M
	lI = w9
dN:
	lJ = 0
	if lJ <= lI {
		goto dO
	}
	g = 124
	h = a4
	f = t
	i = r
	j = 0
	k = lJ
	l = o
	goto b
dM:
	xa = m.Env.PyObject_SetItem(m, o, lH, a4)
	a = m.M
	lI = xa
	goto dN
dO:
	lK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lK {
		goto bK
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lL
	if lL != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bK:
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		bo = 132
		bp = t
		bq = r
		br = 0
		bs = o
		goto m
	}
	lM = 0
	lN = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[110])))
	xc = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[117])))
	xd = m.Env.PyDict_SetItem(m, bi, xb, xc)
	a = m.M
	if xd < lM {
		p1 = lM
		goto av
	}
	ff = 0
	c5 = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[135])))
	xf = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[87])))
	xg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[31])))
	xh = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[136])))
	a5 = Fn6583(m, c5+755168, ff, xe, xf, xg, xh)
	a = m.M
	if a5 == ff {
		p1 = ff
		goto av
	}
	xi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+76)) = bi
	c6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c6 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c6 + 1
	if c6 == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c6
	if c6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
L:
	xj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	xk = m.G9
	xl = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[120])))
	if xj != xk {
		goto dP
	}
	xm = m.Env.PyDict_SetItem(m, o, lO, a5)
	a = m.M
	lP = xm
dQ:
	lQ = 0
	if lQ <= lP {
		goto dR
	}
	g = 132
	h = lQ
	f = t
	i = r
	j = 0
	k = a5
	l = o
	goto b
dP:
	xn = m.Env.PyObject_SetItem(m, o, lO, a5)
	a = m.M
	lP = xn
	goto dQ
dR:
	lR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lR {
		goto bL
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lS
	if lS != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bL:
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		bo = 137
		bp = t
		bq = r
		br = 0
		bs = o
		goto m
	}
	lT = 0
	lU = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[121])))
	xp = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[137])))
	xq = m.Env.PyDict_SetItem(m, aN, xo, xp)
	a = m.M
	if xq < lT {
		ep = lT
		goto s
	}
	lV = 0
	lW = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[122])))
	xs = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[138])))
	xt = m.Env.PyDict_SetItem(m, aN, xr, xs)
	a = m.M
	if xt < lV {
		ep = lV
		goto s
	}
	fg = 0
	lX = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[110])))
	xv = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[82])))
	xw = m.Env.PyDict_SetItem(m, aN, xu, xv)
	a = m.M
	if xw < fg {
		ep = fg
		goto s
	}
	c7 = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[139])))
	xy = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[87])))
	xz = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[31])))
	xA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[140])))
	a6 = Fn6583(m, c7+755184, 8, xx, xy, xz, xA)
	a = m.M
	if a6 == 0 {
		ep = fg
		goto s
	}
	xB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = aN
	c8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c8 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c8 + 1
	if c8 == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c8
	if c8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	xC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	xD = m.G9
	xE = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[125])))
	if xC != xD {
		goto dS
	}
	xF = m.Env.PyDict_SetItem(m, o, lY, a6)
	a = m.M
	lZ = xF
dT:
	l1 = 0
	if l1 <= lZ {
		goto dU
	}
	g = 137
	h = a6
	f = t
	i = r
	j = 0
	k = l1
	l = o
	goto b
dS:
	xG = m.Env.PyObject_SetItem(m, o, lY, a6)
	a = m.M
	lZ = xG
	goto dT
dU:
	l2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < l2 {
		goto bM
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = l3
	if l3 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bM:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		bo = 218
		bp = t
		bq = r
		br = 0
		bs = o
		goto m
	}
	l4 = 0
	l5 = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[105])))
	xI = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[106])))
	xJ = m.Env.PyDict_SetItem(m, aO, xH, xI)
	a = m.M
	if xJ < l4 {
		eo = l4
		goto t
	}
	l6 = 0
	l7 = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[141])))
	xL = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[142])))
	xM = m.Env.PyDict_SetItem(m, aO, xK, xL)
	a = m.M
	if xM < l6 {
		eo = l6
		goto t
	}
	l8 = 0
	l9 = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[110])))
	xO = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[143])))
	xP = m.Env.PyDict_SetItem(m, aO, xN, xO)
	a = m.M
	if xP < l8 {
		eo = l8
		goto t
	}
	fh = 0
	c9 = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[144])))
	xR = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[87])))
	xS = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[31])))
	xT = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[145])))
	aP = Fn6583(m, c9+755200, fh, xQ, xR, xS, xT)
	a = m.M
	if aP == fh {
		eo = fh
		goto t
	}
	xU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	xV = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(aP)+64)) = fi
	ma = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < ma {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = ma + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = aO
	da = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < da {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = da + 1
	if da == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = da
	if da != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	xW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	xX = m.G9
	xY = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[147])))
	if xW != xX {
		goto dW
	}
	xZ = m.Env.PyDict_SetItem(m, o, mb, aP)
	a = m.M
	mc = xZ
dX:
	md = 0
	if md <= mc {
		goto dY
	}
	g = 218
	h = md
	f = t
	i = r
	j = 0
	k = aP
	l = o
	goto b
dW:
	x0 = m.Env.PyObject_SetItem(m, o, mb, aP)
	a = m.M
	mc = x0
	goto dX
dY:
	me = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < me {
		goto bN
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mf
	if mf != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bN:
	mg = 0
	x1 = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[126])))
	bj = Fn6579(m, t, x2, r, o)
	a = m.M
	if bj == 0 {
		mh = 0
		g = ej
		h = mg
		f = t
		i = r
		j = mh
		k = mh
		l = o
		goto b
	}
	x3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	x4 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[67])))
	db = Fn6576(m, x5)
	a = m.M
	if db == 0 {
		p0 = mg
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mi
	cr = Fn6577(m, db, b+52, -2147483647)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mj {
		goto bO
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mk
	if mk != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bO:
	if cr == 0 {
		p0 = mi
		goto aw
	}
	ml = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[31])))
	x7 = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[126])))
	x8 = m.Env.PyDict_SetItem(m, x6, x7, cr)
	a = m.M
	if !(0 <= x8) {
		g = ej
		h = cr
		f = t
		i = r
		j = 0
		k = bj
		l = o
		goto b
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mm {
		goto bP
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mn
	if mn != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bP:
	mo = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mo {
		goto bQ
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mp
	if mp != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bQ:
	mq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mq {
		goto bR
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mr
	if mr != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bR:
	ms = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ms {
		goto bS
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = mt
	if mt != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bS:
	mu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < mu {
		goto bT
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = mv
	if mv != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bT:
	mw = 0
	fj = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[34])))
	mx = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[148])))
	ya = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[87])))
	p = Fn6578(m, mw, x9, mx, mx, ya)
	a = m.M
	if p == 0 {
		d = 1
		c = b
		e = 226
		goto a
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		B = n
		C = b
		D = 227
		E = p
		F = 0
		G = mw
		goto e
	}
	my = 0
	dc = 227
	mz = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[93])))
	yc = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[94])))
	yd = m.Env.PyDict_SetItem(m, ab, yb, yc)
	a = m.M
	if yd < my {
		ae = dc
		af = ab
		ag = p
		ah = my
		goto g
	}
	mA = 0
	mB = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[99])))
	yf = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[100])))
	yg = m.Env.PyDict_SetItem(m, ab, ye, yf)
	a = m.M
	if yg < mA {
		ae = dc
		af = ab
		ag = p
		ah = mA
		goto g
	}
	mC = 0
	mD = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[101])))
	yi = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[100])))
	yj = m.Env.PyDict_SetItem(m, ab, yh, yi)
	a = m.M
	if yj < mC {
		ae = dc
		af = ab
		ag = p
		ah = mC
		goto g
	}
	mE = 0
	mF = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[96])))
	yl = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[94])))
	ym = m.Env.PyDict_SetItem(m, ab, yk, yl)
	a = m.M
	if ym < mE {
		ae = dc
		af = ab
		ag = p
		ah = mE
		goto g
	}
	fk = 0
	dd = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[149])))
	yo = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[87])))
	yp = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[31])))
	yq = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[150])))
	a7 = Fn6583(m, dd+755216, fk, yn, yo, yp, yq)
	a = m.M
	if a7 == fk {
		ae = dc
		af = ab
		ag = p
		ah = fk
		goto g
	}
	yr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = ab
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < de {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = de + 1
	if de == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = de
	if de != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
O:
	ys = *(*int32)(unsafe.Add(a, uint32(p)+4))
	yt = m.G9
	yu = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[109])))
	if ys != yt {
		goto dZ
	}
	yv = m.Env.PyDict_SetItem(m, p, mG, a7)
	a = m.M
	mH = yv
d0:
	mI = 0
	if mI <= mH {
		goto d1
	}
	aF = 227
	aG = p
	aH = mI
	aI = 0
	aJ = a7
	goto k
dZ:
	yw = m.Env.PyObject_SetItem(m, p, mG, a7)
	a = m.M
	mH = yw
	goto d0
d1:
	mJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < mJ {
		goto bU
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = mK
	if mK != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bU:
	mL = 235
	yx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[68])))
	a8 = Fn6576(m, yy)
	a = m.M
	if a8 == 0 {
		bm = mL
		bn = p
		goto n
	}
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		B = n
		C = b
		D = mL
		E = p
		F = 0
		G = a8
		goto e
	}
	mM = 0
	fl = 235
	mN = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[127])))
	yA = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[151])))
	yB = m.Env.PyDict_SetItem(m, ay, yz, yA)
	a = m.M
	if !(mM <= yB) {
		ar = fl
		as = ay
		at = p
		au = 0
		av = a8
		aw = mM
		goto i
	}
	mO = 0
	mP = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[110])))
	yD = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[152])))
	yE = m.Env.PyDict_SetItem(m, ay, yC, yD)
	a = m.M
	if !(mO <= yE) {
		ar = fl
		as = ay
		at = p
		au = 0
		av = a8
		aw = mO
		goto i
	}
	mQ = 0
	df = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[153])))
	yG = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[87])))
	yH = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[31])))
	yI = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[154])))
	bL = Fn6583(m, df+755232, mQ, yF, yG, yH, yI)
	a = m.M
	if bL == 0 {
		ar = fl
		as = ay
		at = p
		au = 0
		av = a8
		aw = mQ
		goto i
	}
	yJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = ay
	dg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dg {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dg + 1
	if dg == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	bM = Fn6577(m, a8, b+52, -2147483647)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < mR {
		goto bV
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mS
	if mS != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bV:
	mT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < mT {
		goto bW
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = mU
	if mU != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bW:
	if bM == 0 {
		bm = 235
		bn = p
		goto n
	}
	yK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	yL = m.G9
	yM = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[125])))
	if yK != yL {
		goto d2
	}
	yN = m.Env.PyDict_SetItem(m, p, mV, bM)
	a = m.M
	mW = yN
d3:
	mX = 0
	if mX <= mW {
		goto d4
	}
	aF = 235
	aG = p
	aH = mX
	aI = 0
	aJ = bM
	goto k
d2:
	yO = m.Env.PyObject_SetItem(m, p, mV, bM)
	a = m.M
	mW = yO
	goto d3
d4:
	mY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < mY {
		goto bX
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = mZ
	if mZ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bX:
	m0 = 240
	m1 = 0
	yP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[68])))
	bN = Fn6576(m, yQ)
	a = m.M
	if bN == 0 {
		B = n
		C = b
		D = m0
		E = p
		F = 0
		G = m1
		goto e
	}
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		B = n
		C = b
		D = m0
		E = p
		F = bN
		G = m1
		goto e
	}
	m2 = 0
	m3 = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[127])))
	yS = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[155])))
	yT = m.Env.PyDict_SetItem(m, a9, yR, yS)
	a = m.M
	if yT < m2 {
		fA = m2
		goto B
	}
	m4 = 0
	m5 = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[110])))
	yV = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[156])))
	yW = m.Env.PyDict_SetItem(m, a9, yU, yV)
	a = m.M
	if yW < m4 {
		fA = m4
		goto B
	}
	fm = 0
	dh = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[153])))
	yY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[87])))
	yZ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[31])))
	y0 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[157])))
	bO = Fn6583(m, dh+755248, fm, yX, yY, yZ, y0)
	a = m.M
	if bO == fm {
		fA = fm
		goto B
	}
	y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = a9
	di = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < di {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = di + 1
	if di == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = di
	if di != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	bP = Fn6577(m, bN, b+52, -2147483647)
	a = m.M
	m6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < m6 {
		goto bY
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = m7
	if m7 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bY:
	m8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < m8 {
		goto bZ
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = m9
	if m9 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bZ:
	if bP == 0 {
		bm = 240
		bn = p
		goto n
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	y3 = m.G9
	y4 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[125])))
	if y2 != y3 {
		goto d5
	}
	y5 = m.Env.PyDict_SetItem(m, p, na, bP)
	a = m.M
	nb = y5
d6:
	nc = 0
	if nc <= nb {
		goto d7
	}
	aF = 240
	aG = p
	aH = nc
	aI = 0
	aJ = bP
	goto k
d5:
	y6 = m.Env.PyObject_SetItem(m, p, na, bP)
	a = m.M
	nb = y6
	goto d6
d7:
	nd = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < nd {
		goto b0
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ne
	if ne != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
b0:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		bm = 245
		bn = p
		goto n
	}
	nf = 0
	fn = 245
	ng = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[158])))
	y8 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[159])))
	y9 = m.Env.PyDict_SetItem(m, az, y7, y8)
	a = m.M
	if !(nf <= y9) {
		aF = fn
		aG = p
		aH = 0
		aI = nf
		aJ = az
		goto k
	}
	nh = 0
	ni = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[110])))
	zb = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[160])))
	zc = m.Env.PyDict_SetItem(m, az, za, zb)
	a = m.M
	if !(nh <= zc) {
		aF = fn
		aG = p
		aH = 0
		aI = nh
		aJ = az
		goto k
	}
	nj = 0
	dj = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[153])))
	ze = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[87])))
	zf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[31])))
	zg = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[161])))
	ba = Fn6583(m, dj+755264, nj, zd, ze, zf, zg)
	a = m.M
	if ba == 0 {
		aF = fn
		aG = p
		aH = 0
		aI = nj
		aJ = az
		goto k
	}
	zh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+76)) = az
	dk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dk {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dk + 1
	if dk == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dk
	if dk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
R:
	zi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	zj = m.G9
	zk = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[125])))
	if zi != zj {
		goto d8
	}
	zl = m.Env.PyDict_SetItem(m, p, nk, ba)
	a = m.M
	nl = zl
d9:
	nm = 0
	if nm <= nl {
		goto ea
	}
	B = n
	C = b
	D = 245
	E = p
	F = ba
	G = nm
	goto e
d8:
	zm = m.Env.PyObject_SetItem(m, p, nk, ba)
	a = m.M
	nl = zm
	goto d9
ea:
	nn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nn {
		goto b1
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = no
	if no != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
b1:
	np = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[34])))
	zo = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[148])))
	nq = 226
	zp = m.G8
	bQ = Fn6579(m, zp, zo, zn, p)
	a = m.M
	if bQ == 0 {
		bm = nq
		bn = p
		goto n
	}
	zq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	nr = 0
	ns = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[31])))
	zs = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[148])))
	zt = m.Env.PyDict_SetItem(m, zr, zs, bQ)
	a = m.M
	if !(nr <= zt) {
		B = n
		C = b
		D = nq
		E = p
		F = bQ
		G = nr
		goto e
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < nt {
		goto b2
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = nu
	if nu != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
b2:
	nv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nv {
		goto b3
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nw
	if nw != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b3:
	zu = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[68])))
	bb = Fn6576(m, zv)
	a = m.M
	if bb == 0 {
		goto ax
	}
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		p7 = 256
		p8 = 0
		p9 = bb
		goto ar
	}
	nx = 0
	fo = 256
	ny = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[127])))
	zx = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[151])))
	zy = m.Env.PyDict_SetItem(m, aA, zw, zx)
	a = m.M
	if zy < nx {
		L = fo
		N = aA
		O = nx
		P = bb
		goto f
	}
	nz = 0
	nA = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[110])))
	zA = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[152])))
	zB = m.Env.PyDict_SetItem(m, aA, zz, zA)
	a = m.M
	if zB < nz {
		L = fo
		N = aA
		O = nz
		P = bb
		goto f
	}
	fp = 0
	dl = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[162])))
	zD = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[87])))
	zE = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[31])))
	zF = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[163])))
	bR = Fn6583(m, dl+755280, fp, zC, zD, zE, zF)
	a = m.M
	if bR == fp {
		L = fo
		N = aA
		O = fp
		P = bb
		goto f
	}
	zG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = aA
	dm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dm {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dm + 1
	if dm == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dm
	if dm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	cs = Fn6577(m, bb, b+52, -2147483647)
	a = m.M
	nB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nB {
		goto b4
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = nC
	if nC != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
b4:
	nD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nD {
		goto b5
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nE
	if nE != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
b5:
	if cs == 0 {
		goto ax
	}
	nF = 0
	nG = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[31])))
	zI = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[162])))
	zJ = m.Env.PyDict_SetItem(m, zH, zI, cs)
	a = m.M
	if !(nF <= zJ) {
		B = n
		C = b
		D = 256
		E = cs
		F = 0
		G = nF
		goto e
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nH {
		goto b6
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nI
	if nI != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
b6:
	zK = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[68])))
	bc = Fn6576(m, zL)
	a = m.M
	if bc == 0 {
		goto ay
	}
	ek = 262
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		v = n
		w = b
		x = ek
		y = 0
		z = bc
		goto c
	}
	nJ = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[127])))
	zN = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[155])))
	zO = m.Env.PyDict_SetItem(m, aB, zM, zN)
	a = m.M
	if !(0 <= zO) {
		v = n
		w = b
		x = ek
		y = aB
		z = bc
		goto c
	}
	nK = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[110])))
	zQ = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[156])))
	zR = m.Env.PyDict_SetItem(m, aB, zP, zQ)
	a = m.M
	if !(0 <= zR) {
		v = n
		w = b
		x = ek
		y = aB
		z = bc
		goto c
	}
	dn = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[162])))
	zT = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[87])))
	zU = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[31])))
	zV = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[164])))
	bS = Fn6583(m, dn+755296, 0, zS, zT, zU, zV)
	a = m.M
	if bS == 0 {
		v = n
		w = b
		x = ek
		y = aB
		z = bc
		goto c
	}
	zW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+76)) = aB
	do = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < do {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = do + 1
	if do == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = do
	if do != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS
	ct = Fn6577(m, bc, b+52, -2147483647)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nL {
		goto b7
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nM
	if nM != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
b7:
	nN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nN {
		goto b8
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nO
	if nO != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b8:
	if ct == 0 {
		goto ay
	}
	nP = 0
	nQ = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[31])))
	zY = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[162])))
	zZ = m.Env.PyDict_SetItem(m, zX, zY, ct)
	a = m.M
	if !(nP <= zZ) {
		B = n
		C = b
		D = 262
		E = ct
		F = 0
		G = nP
		goto e
	}
	nR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nR {
		goto b9
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nS
	if nS != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
b9:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		d = 1
		c = b
		e = 266
		goto a
	}
	nT = 0
	fq = 266
	nU = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[127])))
	z1 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[165])))
	z2 = m.Env.PyDict_SetItem(m, aC, z0, z1)
	a = m.M
	if !(nT <= z2) {
		B = n
		C = b
		D = fq
		E = aC
		F = 0
		G = nT
		goto e
	}
	nV = 0
	nW = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[110])))
	z4 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[60])))
	z5 = m.Env.PyDict_SetItem(m, aC, z3, z4)
	a = m.M
	if !(nV <= z5) {
		B = n
		C = b
		D = fq
		E = aC
		F = 0
		G = nV
		goto e
	}
	dp = m.G1
	nX = 0
	z6 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[162])))
	z7 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[87])))
	z8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[31])))
	z9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[166])))
	bk = Fn6583(m, dp+755312, nX, z6, z7, z8, z9)
	a = m.M
	if bk == nX {
		bm = fq
		bn = aC
		goto n
	}
	Aa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+76)) = aC
	dq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dq + 1
	if dq == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dq
	if dq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
U:
	nY = 0
	nZ = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[31])))
	Ac = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[162])))
	Ad = m.Env.PyDict_SetItem(m, Ab, Ac, bk)
	a = m.M
	if !(nY <= Ad) {
		v = n
		w = b
		x = 266
		y = nY
		z = bk
		goto c
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < n0 {
		goto ca
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = n1
	if n1 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ca:
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[68])))
	ap = Fn6576(m, Af)
	a = m.M
	if ap == 0 {
		goto az
	}
	bT = 276
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		pW = bT
		pX = ap
		goto aA
	}
	n2 = 0
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[93])))
	Ai = m.G61
	Aj = m.Env.PyDict_SetItem(m, W, Ah, Ai)
	a = m.M
	if Aj < n2 {
		L = bT
		N = ap
		O = n2
		P = W
		goto f
	}
	n3 = 0
	Ak = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[99])))
	Am = m.G61
	An = m.Env.PyDict_SetItem(m, W, Al, Am)
	a = m.M
	if An < n3 {
		L = bT
		N = ap
		O = n3
		P = W
		goto f
	}
	n4 = 0
	Ao = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[101])))
	Aq = m.G61
	Ar = m.Env.PyDict_SetItem(m, W, Ap, Aq)
	a = m.M
	if Ar < n4 {
		L = bT
		N = ap
		O = n4
		P = W
		goto f
	}
	fr = 0
	As = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[96])))
	Au = m.G61
	Av = m.Env.PyDict_SetItem(m, W, At, Au)
	a = m.M
	if Av < fr {
		L = bT
		N = ap
		O = fr
		P = W
		goto f
	}
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		L = bT
		N = ap
		O = fr
		P = W
		goto f
	}
	n5 = 0
	n6 = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[93])))
	Ax = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[94])))
	Ay = m.Env.PyDict_SetItem(m, aj, Aw, Ax)
	a = m.M
	if Ay < n5 {
		cA = n5
		goto q
	}
	n7 = 0
	n8 = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[99])))
	AA = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[100])))
	AB = m.Env.PyDict_SetItem(m, aj, Az, AA)
	a = m.M
	if AB < n7 {
		cA = n7
		goto q
	}
	n9 = 0
	oa = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[101])))
	AD = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[100])))
	AE = m.Env.PyDict_SetItem(m, aj, AC, AD)
	a = m.M
	if AE < n9 {
		cA = n9
		goto q
	}
	ob = 0
	oc = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[96])))
	AG = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[94])))
	AH = m.Env.PyDict_SetItem(m, aj, AF, AG)
	a = m.M
	if AH < ob {
		cA = ob
		goto q
	}
	od = 0
	oe = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[110])))
	AJ = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[148])))
	AK = m.Env.PyDict_SetItem(m, aj, AI, AJ)
	a = m.M
	if AK < od {
		cA = od
		goto q
	}
	fs = 0
	dr = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[167])))
	AM = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[87])))
	AN = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[31])))
	AO = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[168])))
	bl = Fn6583(m, dr+755328, fs, AL, AM, AN, AO)
	a = m.M
	if bl == fs {
		cA = fs
		goto q
	}
	AP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+68)) = W
	of = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < of {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = of + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(bl)+76)) = aj
	og = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < og {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = og + 1
ec:
	oh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < oh {
		goto cb
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = oi
	if oi != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cb:
	oj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < oj {
		goto cc
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ok
	if ok != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	cu = Fn6577(m, ap, b+52, -2147483647)
	a = m.M
	ol = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ol {
		goto cd
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = om
	if om != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cd:
	on = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < on {
		goto ce
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = oo
	if oo != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ce:
	if cu == 0 {
		goto az
	}
	op = 0
	oq = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[31])))
	AR = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[167])))
	AS = m.Env.PyDict_SetItem(m, AQ, AR, cu)
	a = m.M
	if !(op <= AS) {
		v = n
		w = b
		x = 276
		y = op
		z = cu
		goto c
	}
	or = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < or {
		goto cf
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = os
	if os != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cf:
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[68])))
	bd = Fn6576(m, AU)
	a = m.M
	if bd == 0 {
		goto aB
	}
	el = 286
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		dF = el
		dG = bd
		goto r
	}
	ot = 0
	ou = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[127])))
	AW = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[151])))
	AX = m.Env.PyDict_SetItem(m, aD, AV, AW)
	a = m.M
	if AX < ot {
		ae = el
		af = bd
		ag = aD
		ah = ot
		goto g
	}
	ov = 0
	ow = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[110])))
	AZ = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[152])))
	A0 = m.Env.PyDict_SetItem(m, aD, AY, AZ)
	a = m.M
	if A0 < ov {
		ae = el
		af = bd
		ag = aD
		ah = ov
		goto g
	}
	ft = 0
	ds = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[167])))
	A2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[87])))
	A3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[31])))
	A4 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[169])))
	bU = Fn6583(m, ds+755344, ft, A1, A2, A3, A4)
	a = m.M
	if bU == ft {
		ae = el
		af = bd
		ag = aD
		ah = ft
		goto g
	}
	A5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+76)) = aD
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dt {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dt + 1
	if dt == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dt
	if dt != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	cv = Fn6577(m, bd, b+52, -2147483647)
	a = m.M
	ox = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ox {
		goto cg
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = oy
	if oy != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cg:
	oz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < oz {
		goto ch
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = oA
	if oA != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ch:
	if cv == 0 {
		goto aB
	}
	oB = 0
	oC = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[31])))
	A7 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[167])))
	A8 = m.Env.PyDict_SetItem(m, A6, A7, cv)
	a = m.M
	if !(oB <= A8) {
		v = n
		w = b
		x = 286
		y = oB
		z = cv
		goto c
	}
	oD = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < oD {
		goto ci
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = oE
	if oE != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ci:
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[68])))
	bV = Fn6576(m, Ba)
	a = m.M
	if bV == 0 {
		goto aC
	}
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		ev = n
		ew = b
		ex = 292
		ey = bV
		goto c8
	}
	oF = 0
	oG = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[127])))
	Bc = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[155])))
	Bd = m.Env.PyDict_SetItem(m, be, Bb, Bc)
	a = m.M
	if Bd < oF {
		fz = oF
		goto C
	}
	oH = 0
	oI = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[110])))
	Bf = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[156])))
	Bg = m.Env.PyDict_SetItem(m, be, Be, Bf)
	a = m.M
	if Bg < oH {
		fz = oH
		goto C
	}
	fu = 0
	du = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[167])))
	Bi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[87])))
	Bj = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[31])))
	Bk = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[170])))
	bW = Fn6583(m, du+755360, fu, Bh, Bi, Bj, Bk)
	a = m.M
	if bW == fu {
		fz = fu
		goto C
	}
	Bl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+76)) = be
	dv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dv {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dv + 1
	if dv == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dv
	if dv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	cw = Fn6577(m, bV, b+52, -2147483647)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oJ {
		goto cj
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = oK
	if oK != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cj:
	oL = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < oL {
		goto ck
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = oM
	if oM != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ck:
	if cw == 0 {
		goto aC
	}
	oN = 0
	oO = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[31])))
	Bn = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[167])))
	Bo = m.Env.PyDict_SetItem(m, Bm, Bn, cw)
	a = m.M
	if !(oN <= Bo) {
		v = n
		w = b
		x = 292
		y = oN
		z = cw
		goto c
	}
	oP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < oP {
		goto cl
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = oQ
	if oQ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cl:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		d = 1
		c = b
		e = 296
		goto a
	}
	aq = 296
	oR = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[93])))
	Bq = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[39])))
	Br = m.Env.PyDict_SetItem(m, A, Bp, Bq)
	a = m.M
	if !(0 <= Br) {
		v = n
		w = b
		x = aq
		y = 0
		z = A
		goto c
	}
	Bs = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[99])))
	Bu = m.G30
	Bv = m.Env.PyDict_SetItem(m, A, Bt, Bu)
	a = m.M
	if !(0 <= Bv) {
		v = n
		w = b
		x = aq
		y = 0
		z = A
		goto c
	}
	Bw = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[101])))
	By = m.G30
	Bz = m.Env.PyDict_SetItem(m, A, Bx, By)
	a = m.M
	if !(0 <= Bz) {
		v = n
		w = b
		x = aq
		y = 0
		z = A
		goto c
	}
	BA = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[96])))
	BC = m.G5
	BD = m.Env.PyDict_SetItem(m, A, BB, BC)
	a = m.M
	if !(0 <= BD) {
		v = n
		w = b
		x = aq
		y = 0
		z = A
		goto c
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		v = n
		w = b
		x = aq
		y = 0
		z = A
		goto c
	}
	oS = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[127])))
	BF = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[171])))
	BG = m.Env.PyDict_SetItem(m, H, BE, BF)
	a = m.M
	if !(0 <= BG) {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	oT = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[93])))
	BI = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[94])))
	BJ = m.Env.PyDict_SetItem(m, H, BH, BI)
	a = m.M
	if !(0 <= BJ) {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	oU = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[99])))
	BL = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[100])))
	BM = m.Env.PyDict_SetItem(m, H, BK, BL)
	a = m.M
	if !(0 <= BM) {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	oV = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[101])))
	BO = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[100])))
	BP = m.Env.PyDict_SetItem(m, H, BN, BO)
	a = m.M
	if !(0 <= BP) {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	oW = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[96])))
	BR = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[94])))
	BS = m.Env.PyDict_SetItem(m, H, BQ, BR)
	a = m.M
	if !(0 <= BS) {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	oX = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[110])))
	BU = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[60])))
	BV = m.Env.PyDict_SetItem(m, H, BT, BU)
	a = m.M
	if !(0 <= BV) {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	dw = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[167])))
	BX = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[87])))
	BY = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[31])))
	BZ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[172])))
	aQ = Fn6583(m, dw+755376, 0, BW, BX, BY, BZ)
	a = m.M
	if aQ == 0 {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	B0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	B1 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+64)) = fv
	oY = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < oY {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = oY + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(aQ)+68)) = A
	oZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oZ {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = oZ + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = H
	o0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < o0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = o0 + 1
ef:
	o1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < o1 {
		goto cm
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = o2
	if o2 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cm:
	o3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < o3 {
		goto cn
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = o4
	if o4 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cn:
	o5 = 0
	o6 = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[31])))
	B3 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[167])))
	B4 = m.Env.PyDict_SetItem(m, B2, B3, aQ)
	a = m.M
	if !(o5 <= B4) {
		B = n
		C = b
		D = 296
		E = aQ
		F = 0
		G = o5
		goto e
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < o7 {
		goto co
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = o8
	if o8 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
co:
	B5 = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[68])))
	aE = Fn6576(m, B6)
	a = m.M
	if aE == 0 {
		goto aD
	}
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		v = n
		w = b
		x = 327
		y = 0
		z = aE
		goto c
	}
	o9 = 0
	dx = 327
	pa = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[173])))
	B8 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[174])))
	B9 = m.Env.PyDict_SetItem(m, ac, B7, B8)
	a = m.M
	if B9 < o9 {
		ae = dx
		af = ac
		ag = o9
		ah = aE
		goto g
	}
	pb = 0
	pc = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[175])))
	Cb = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[176])))
	Cc = m.Env.PyDict_SetItem(m, ac, Ca, Cb)
	a = m.M
	if Cc < pb {
		ae = dx
		af = ac
		ag = pb
		ah = aE
		goto g
	}
	pd = 0
	pe = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[177])))
	Ce = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[82])))
	Cf = m.Env.PyDict_SetItem(m, ac, Cd, Ce)
	a = m.M
	if Cf < pd {
		ae = dx
		af = ac
		ag = pd
		ah = aE
		goto g
	}
	fw = 0
	pf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[110])))
	Ch = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[82])))
	Ci = m.Env.PyDict_SetItem(m, ac, Cg, Ch)
	a = m.M
	if Ci < fw {
		ae = dx
		af = ac
		ag = fw
		ah = aE
		goto g
	}
	dy = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[178])))
	Ck = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[87])))
	Cl = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[31])))
	Cm = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[179])))
	bX = Fn6583(m, dy+755392, 8, Cj, Ck, Cl, Cm)
	a = m.M
	if bX == 0 {
		ae = dx
		af = ac
		ag = fw
		ah = aE
		goto g
	}
	Cn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+76)) = ac
	dz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dz {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dz + 1
	if dz == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dz
	if dz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	cx = Fn6577(m, aE, b+52, -2147483647)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pg {
		goto cp
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ph
	if ph != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cp:
	pi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pi {
		goto cq
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pj
	if pj != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cq:
	if cx == 0 {
		goto aD
	}
	pk = 0
	pl = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[31])))
	Cp = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[178])))
	Cq = m.Env.PyDict_SetItem(m, Co, Cp, cx)
	a = m.M
	if !(pk <= Cq) {
		B = n
		C = b
		D = 327
		E = cx
		F = 0
		G = pk
		goto e
	}
	pm = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < pm {
		goto cr
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = pn
	if pn != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cr:
	Cr = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[68])))
	bY = Fn6576(m, Cs)
	a = m.M
	if bY == 0 {
		goto aE
	}
	po = 336
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		pW = po
		pX = bY
		goto aA
	}
	pp = 0
	pq = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[173])))
	Cu = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[180])))
	Cv = m.Env.PyDict_SetItem(m, aR, Ct, Cu)
	a = m.M
	if Cv < pp {
		en = pp
		goto u
	}
	pr = 0
	ps = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[175])))
	Cx = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[181])))
	Cy = m.Env.PyDict_SetItem(m, aR, Cw, Cx)
	a = m.M
	if Cy < pr {
		en = pr
		goto u
	}
	fx = 0
	pt = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[110])))
	CA = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[82])))
	CB = m.Env.PyDict_SetItem(m, aR, Cz, CA)
	a = m.M
	if CB < fx {
		en = fx
		goto u
	}
	dA = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[178])))
	CD = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[87])))
	CE = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[31])))
	CF = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[182])))
	bZ = Fn6583(m, dA+755408, 8, CC, CD, CE, CF)
	a = m.M
	if bZ == 0 {
		en = fx
		goto u
	}
	CG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aR
	dB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dB + 1
	if dB == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dB
	if dB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	cy = Fn6577(m, bY, b+52, -2147483647)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pu {
		goto cs
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pv
	if pv != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cs:
	pw = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pw {
		goto ct
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = px
	if px != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ct:
	if cy == 0 {
		goto aE
	}
	py = 0
	pz = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[31])))
	CI = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[178])))
	CJ = m.Env.PyDict_SetItem(m, CH, CI, cy)
	a = m.M
	if !(py <= CJ) {
		B = n
		C = b
		D = 336
		E = cy
		F = 0
		G = py
		goto e
	}
	pA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < pA {
		goto cu
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = pB
	if pB != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cu:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		d = 1
		c = b
		e = 344
		goto a
	}
	pC = 0
	dC = 344
	pD = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[173])))
	CL = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[183])))
	CM = m.Env.PyDict_SetItem(m, X, CK, CL)
	a = m.M
	if !(pC <= CM) {
		B = n
		C = b
		D = dC
		E = X
		F = 0
		G = pC
		goto e
	}
	pE = 0
	pF = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[175])))
	CO = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[184])))
	CP = m.Env.PyDict_SetItem(m, X, CN, CO)
	a = m.M
	if !(pE <= CP) {
		B = n
		C = b
		D = dC
		E = X
		F = 0
		G = pE
		goto e
	}
	pG = 0
	pH = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[177])))
	CR = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[185])))
	CS = m.Env.PyDict_SetItem(m, X, CQ, CR)
	a = m.M
	if !(pG <= CS) {
		B = n
		C = b
		D = dC
		E = X
		F = 0
		G = pG
		goto e
	}
	fy = 0
	pI = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[110])))
	CU = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[82])))
	CV = m.Env.PyDict_SetItem(m, X, CT, CU)
	a = m.M
	if !(fy <= CV) {
		B = n
		C = b
		D = dC
		E = X
		F = 0
		G = fy
		goto e
	}
	dD = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[178])))
	CX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[87])))
	CY = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[31])))
	CZ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[186])))
	ak = Fn6583(m, dD+755424, 8, CW, CX, CY, CZ)
	a = m.M
	if ak == 0 {
		B = n
		C = b
		D = dC
		E = X
		F = 0
		G = fy
		goto e
	}
	C0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	em = 0
	C1 = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[187])))
	pJ = m.Env.PyObject_CallObject(m, C2, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = pJ
	pK = 344
	if pJ == em {
		L = pK
		N = ak
		O = X
		P = em
		goto f
	}
	C3 = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[88])))
	pL = Fn6576(m, C4)
	a = m.M
	if pL == 0 {
		L = 348
		N = ak
		O = X
		P = em
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = X
	C5 = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, uint32(C5)+8)) = pL
	C6 = m.G2
	*(*int32)(unsafe.Add(a, uint32(ak)+72)) = C6 + 4133
	dE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dE + 1
	if dE == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dE
	if dE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	pM = 0
	pN = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[31])))
	C8 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[178])))
	C9 = m.Env.PyDict_SetItem(m, C7, C8, ak)
	a = m.M
	if !(pM <= C9) {
		L = pK
		N = ak
		O = 0
		P = pM
		goto f
	}
	pO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < pO {
		goto cv
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = pP
	if pP != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cv:
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		goto d
	}
	pQ = 0
	pR = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[31])))
	Db = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[188])))
	Dc = m.Env.PyDict_SetItem(m, Da, Db, cz)
	a = m.M
	if !(pQ <= Dc) {
		L = 1
		N = cz
		O = 0
		P = pQ
		goto f
	}
	pS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < pS {
		bf = b
		goto j
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = pT
	if pT != 0 {
		bf = b
		goto j
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	bf = b
	goto j
cA:
	Dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dk != 0 {
		bf = c
		goto j
	}
	Dl = m.G1
	Dm = m.G3
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	m.Env.PyErr_SetString(m, Dn, Dl+25351)
	a = m.M
	bf = c
	goto j
cC:
	qJ = 0
	goto cD
}
func Fn13376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, rn, b, c, de, ro, rp, fW, rq, rr, rs, rt, ru, fX, fY, rv int32
	var df, rw, aN, fZ, f0, rx, ry, rz, dg, U, rA, f1, rB, f2, rC, rD int32
	var dh, f3, f4, di, rE, rF, dj, dk, f5, f6, dl, dm, dn, f7, f8, ba int32
	var bb, f9, rG, rH, rI, bc, ga, gb, do, gc, gd, ge, rJ, gf, dp, gg int32
	var gh, rK, gi, rL, dq, dr, gj, gk, rM, gl, gm, gn, rN, ds, rO, aO int32
	var gp, gq, rP, rQ, rR, dt, bd, rS, rT, du, dv, gr, gs, dw, dx, dy int32
	var gt, gu, be, bf, rU, rV, rW, rX, bg, gv, gw, dz, gx, gy, gz, J int32
	var dA, rY, gA, gB, V, rZ, gC, gD, dB, bh, gE, r0, gF, gG, gH, W int32
	var gI, gJ, gK, bi, r1, X, gL, r2, dC, bj, gM, gN, gO, gP, aP, gQ int32
	var gR, gS, r3, r4, bk, gT, gU, gV, gW, gX, bl, gY, gZ, dD, g0, g1 int32
	var r5, dE, Y, r6, g2, dF, g3, dG, g4, r7, g5, Z, g6, bm, dH, g7 int32
	var r8, g8, g9, aQ, r9, sa, ha, hb, hc, hd, sb, sc, he, hf, sd, se int32
	var aa, hg, sf, aR, sg, sh, si, sj, sk, ar, hh, hi, sl, sm, hj, sn int32
	var so, sp, aS, bn, hk, dI, hl, hm, sq, sr, ss, hn, dJ, ho, hp, hq int32
	var hr, st, dK, dL, hs, su, dM, sv, aT, ht, hu, sw, sx, sy, dN, K int32
	var hv, sz, dO, sA, bo, hw, hx, sB, sC, sD, hy, sE, sF, dP, as, hz int32
	var hA, dQ, dR, hB, hC, ab, bp, bq, sG, sH, sI, sJ, br, hD, hE, dS int32
	var hF, hG, hH, hI, hJ, hK, hL, hM, bs, hN, hO, hP, bt, hQ, hR, hS int32
	var ac, sK, hT, sL, hU, sM, sN, sO, hV, sP, sQ, sR, sS, at, hW, hX int32
	var hY, hZ, h0, aU, aV, L, bu, h1, h2, au, h3, bv, h4, h5, h6, bw int32
	var h7, h8, bx, h9, ia, ib, ic, sT, dT, sU, dU, by, E, id, ie, dV int32
	var ig, ih, ii, sV, sW, sX, sY, sZ, dW, ij, ik, s0, s1, s2, dX, s3 int32
	var s4, s5, dY, s6, s7, s8, il, im, s9, ta, tb, dZ, bz, in, io, d0 int32
	var ip, tc, d1, td, bA, iq, ir, te, tf, tg, is, it, th, iu, ti, tj int32
	var tk, d2, d3, iv, tl, tm, iw, ix, d4, tn, to, av, d5, iy, iz, d6 int32
	var d7, d8, iA, iB, N, bB, bC, tp, tq, tr, ts, ad, iC, tt, tu, iD int32
	var iE, d9, iF, iG, iH, iI, ea, iJ, iK, iL, iM, iN, eb, iO, iP, iQ int32
	var bD, iR, iS, bE, iT, iU, ec, ed, bF, bG, aw, iV, tv, tw, tx, ty int32
	var tz, tA, tB, iW, iX, iY, tC, tD, tE, iZ, tF, bH, tG, i0, i1, tH int32
	var i2, tI, tJ, tK, i3, i4, tL, ee, tM, aW, i5, i6, tN, tO, tP, i7 int32
	var F, tQ, i8, tR, i9, tS, tT, ef, eg, ja, jb, eh, tU, tV, ei, ej int32
	var jc, jd, ek, el, em, je, jf, bI, bJ, jg, tW, tX, tY, bK, jh, ji int32
	var en, jj, jk, bL, jl, tZ, jm, eo, jn, jo, bM, t0, ep, jp, jq, jr int32
	var t1, t2, t3, js, bN, jt, t4, t5, t6, ax, t7, t8, ju, eq, jv, jw int32
	var t9, ua, ub, jx, O, uc, ae, jy, ud, ue, uf, ug, ay, jz, jA, jB int32
	var jC, er, uh, ui, es, et, jD, jE, eu, ev, ew, jF, jG, bO, bP, uj int32
	var uk, ul, um, jH, jI, jJ, ex, jK, jL, jM, jN, ey, ez, jO, jP, un int32
	var jQ, uo, jR, up, uq, v, jS, jT, ur, jU, us, ut, uu, jV, uv, bQ int32
	var jW, jX, jY, jZ, eA, bR, j0, j1, j2, bS, j3, uw, ux, uy, uz, j4 int32
	var uA, j5, uB, uC, aX, eB, aY, uD, j6, j7, af, uE, j8, j9, eC, i int32
	var ka, uF, kb, kc, kd, ag, ke, kf, kg, bT, uG, eD, kh, uH, eE, eF int32
	var ki, kj, eG, eH, eI, kk, kl, bU, bV, km, uI, uJ, aZ, bW, kn, ko int32
	var eJ, kp, kq, kr, ks, kt, eK, ku, kv, uK, eL, P, uL, kw, a0, kx int32
	var bX, ky, uM, ah, w, x, bY, uN, kz, uO, kA, uP, uQ, bZ, eM, kB int32
	var kC, eN, b0, b1, uR, kD, uS, kE, uT, uU, kF, eO, kG, kH, kI, b2 int32
	var uV, kJ, uW, kK, uX, uY, y, kL, kM, uZ, u0, u1, kN, kO, eP, kP int32
	var kQ, kR, b3, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, u2, k3 int32
	var u3, k4, u4, eQ, k5, u5, u6, u7, ai, k6, b4, k7, k8, a1, k9, b5 int32
	var la, lb, lc, b6, ld, le, lf, b7, lg, lh, li, lj, u8, u9, az, b8 int32
	var va, lk, vb, vc, vd, ll, ve, vf, vg, vh, o, lm, ln, eR, lo, lp int32
	var lq, vi, vj, vk, vl, vm, eS, lr, ls, vn, vo, vp, eT, b9, lt, lu int32
	var lv, ca, lw, lx, ly, lz, lA, lB, cb, lC, lD, lE, lF, lG, lH, lI int32
	var vq, vr, lJ, vs, vt, vu, vv, aj, lK, lL, eU, lM, lN, lO, cc, lP int32
	var vw, lQ, cd, vx, vy, a2, ce, lR, lS, vz, vA, lT, lU, lV, lW, eV int32
	var lX, vB, eW, vC, cf, lY, lZ, vD, vE, vF, l3, l4, vG, l5, vH, vI int32
	var vJ, vK, l6, vL, vM, vN, eX, l7, eY, l8, vO, vP, eZ, l9, e0, ma int32
	var vQ, vR, mb, mc, e1, vS, vT, e2, e3, md, me, e4, e5, e6, mf, mg int32
	var cg, ch, vU, vV, vW, vX, vY, Q, mh, vZ, aA, ci, mi, mj, e7, mk int32
	var ml, mm, mn, e8, mo, mp, mq, mr, ms, mt, cj, mu, mv, a3, mw, mx int32
	var e9, aB, my, v0, v1, mz, mA, ck, mB, v2, mC, fa, mD, z, r, v3 int32
	var v4, v5, v6, fb, mE, v7, fc, mF, mG, fd, cl, fe, mH, v8, v9, wa int32
	var mI, mJ, mK, mL, wb, mM, aC, cm, mN, mO, mP, wc, mQ, ff, wd, mR int32
	var we, wf, a4, R, wg, mS, mT, ak, wh, mU, mV, fg, A, mW, wi, mX int32
	var mY, mZ, al, m0, m1, m2, cn, wj, m3, fh, wk, fi, fj, m4, m5, fk int32
	var fl, fm, m6, m7, co, cp, m8, wl, wm, a5, cq, m9, na, fn, nb, nc int32
	var nd, ne, nf, fo, ng, nh, wn, fp, S, wo, ni, cr, nj, fq, nk, wp int32
	var a6, aD, B, wq, nl, fr, wr, nm, ws, wt, C, nn, no, wu, wv, ww int32
	var np, nq, fs, nr, ns, nt, cs, nu, nv, nw, nx, ny, nz, nA, nB, nC int32
	var nD, wx, nE, wy, nF, wz, nG, wA, wB, wC, ct, nH, nI, nJ, cu, nK int32
	var nL, nM, cv, nN, nO, cw, nP, nQ, nR, nS, wD, wE, aE, cx, aF, wF int32
	var nT, wG, wH, wI, nU, wJ, wK, wL, wM, s, nV, nW, ft, nX, nY, nZ int32
	var wN, wO, wP, wQ, wR, fu, n0, n1, wS, wT, wU, fv, wV, wW, cy, n2 int32
	var n3, n4, cz, n5, n6, n7, n8, n9, oa, cA, wX, ob, cB, oc, od, oe int32
	var of, og, oh, wY, wZ, oi, w0, w1, w2, w3, aG, oj, ok, ol, om, on int32
	var w4, w5, oo, op, w6, w7, w8, w9, oq, cC, f, g, j, cD, or, os int32
	var cE, ot, ou, ov, cF, ow, ox, oy, cG, oz, oA, oB, cH, oC, oD, oE int32
	var cI, oF, oG, cJ, oH, G, xa, oI, oJ, fw, oK, a7, oL, fx, oM, H int32
	var I, fy, a8, oN, xb, xc, oO, oP, oQ, fz, oR, xd, oS, fA, cK, p int32
	var T, xe, xf, oT, xg, fB, oU, fC, oV, fD, oW, fE, fF, oX, xh, xi int32
	var xj, oY, oZ, o0, cL, o1, o2, o3, o4, o5, o6, o7, aH, cM, cN, xk int32
	var xl, cO, o8, o9, pa, pb, pc, pd, pe, am, cP, pf, pg, xm, ph, fG int32
	var xn, pi, xo, xp, D, t, xq, pj, pk, an, xr, pl, pm, pn, h, po int32
	var xs, pp, pq, ao, pr, ps, pt, cQ, xt, fH, pu, xu, fI, fJ, pv, pw int32
	var fK, fL, fM, px, py, cR, cS, pz, xv, xw, xx, cT, pA, pB, fN, pC int32
	var pD, pE, cU, pF, pG, pH, pI, xy, fO, ap, xz, pJ, fP, pK, fQ, pL int32
	var xA, aq, l, n, xB, pM, fR, xC, pN, xD, xE, aI, pO, pP, pQ, xF int32
	var xG, xH, xI, xJ, xK, pR, a9, cV, pS, pT, fS, pU, pV, pW, pX, pY int32
	var pZ, p0, p1, p2, p3, p4, p5, xL, p6, xM, p7, xN, xO, xP, p8, xQ int32
	var xR, xS, xT, aJ, p9, qa, qb, qc, xU, xV, qd, qe, xW, xX, cW, qf int32
	var qg, qh, cX, qi, qj, qk, cY, ql, qm, qn, qo, aK, xY, xZ, cZ, x0 int32
	var qp, x1, x2, x3, qq, x4, x5, x6, x7, u, qr, qs, fT, qt, qu, qv int32
	var x8, x9, ya, yb, yc, fU, qw, qx, yd, ye, yf, fV, qy, qz, qA, c0 int32
	var qB, qC, qD, c1, qE, qF, qG, qH, c2, qI, qJ, qK, qL, qM, qN, qO int32
	var qP, c3, qQ, qR, qS, qT, qU, qV, k, qW, c4, qX, qY, qZ, q0, q1 int32
	var q2, c5, q3, q4, c6, q5, q6, c7, q7, q8, d, e, c8, q9, ra, aL int32
	var aM, c9, rb, rc, da, rd, re, db, rf, rg, dc, rh, ri, yg, rj, dd int32
	var yh, rk, rl int32
	var rm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r9, sr, tb, tk, tx, tK, t6, ub, uy, u7, vJ, vN, wC, xl, xH
	q = 0
	rn = m.G0
	b = rn - 256
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	de = b + 212
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ro {
	case 0:
		goto dc
	case 1:
		goto dd
	case 2:
		goto de
	default:
		rk = b
		rl = q
	}
df:
	m.G0 = rk + 256
	return rl
u:
	yh = *(*int32)(unsafe.Add(a, uint32(dd)+252))
	rk = dd
	rl = yh
	goto df
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13214(m, l0)
	a = m.M
	dd = b
	goto u
d:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c9 == 0 {
		goto v
	}
	rb = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < rb {
		goto v
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = rc
	if rc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
v:
	da = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if da == 0 {
		goto w
	}
	rd = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < rd {
		goto w
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = re
	if re != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
w:
	db = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if db == 0 {
		goto x
	}
	rf = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < rf {
		goto x
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = rg
	if rg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
x:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dc == 0 {
		goto y
	}
	rh = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < rh {
		goto y
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ri
	if ri != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
y:
	yg = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	if yg == 0 {
		goto k
	}
	rj = m.G1
	Fn13359(m)
	a = m.M
	Fn13203(m, rj+87677, aM, rj+2479)
	a = m.M
	goto k
a:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c8 == 0 {
		aL = d
		aM = e
		goto d
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < q9 {
		aL = d
		aM = e
		goto d
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ra
	if ra != 0 {
		aL = d
		aM = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	aL = d
	aM = e
	goto d
b:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cD
	if f == cD {
		goto z
	}
	or = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < or {
		goto z
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = os
	if os != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cE == 0 {
		goto A
	}
	ot = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ot {
		goto A
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ou
	if ou != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
A:
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ov
	cF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cF == ov {
		goto B
	}
	ow = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ow {
		goto B
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ox
	if ox != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
B:
	oy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = oy
	cG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cG == oy {
		goto C
	}
	oz = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < oz {
		goto C
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = oA
	if oA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
C:
	oB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = oB
	cH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cH == oB {
		goto D
	}
	oC = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < oC {
		goto D
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = oD
	if oD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
D:
	oE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oE
	cI = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cI == oE {
		goto E
	}
	oF = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oF {
		goto E
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = oG
	if oG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
E:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cJ
	oH = *(*int32)(unsafe.Add(a, uint32(j)+92))
	G = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = cJ
	if G == cJ {
		goto dg
	}
	xa = m.G5
	if G != xa {
		goto dh
	}
dg:
	if G == 0 {
		goto F
	}
	oI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oI {
		goto F
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oJ
	if oJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	oM = 0
	H = oM
	I = oM
	fy = cJ
di:
	Fn13334(m, j, b+232, b+224, b+228)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oN = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	xb = m.G20
	if oN == xb {
		goto dj
	}
	xc = m.G21
	if oN != xc {
		goto dk
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a8
	oO = 0
	oP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < oP {
		fA = oO
		cK = oO
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = oP + 1
	oQ = 0
	fA = oQ
	cK = oQ
br:
	p = fA
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cK != 0 {
		goto dl
	}
	xe = *(*int32)(unsafe.Add(a, uint32(T)+4))
	xf = m.G20
	oT = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if xe != xf {
		goto dm
	}
	if oT <= p {
		goto l
	}
	xg = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(xg+p<<2)))
	oU = *(*int32)(unsafe.Add(a, uint32(fB)))
	if oU < 1073741824 {
		fD = fB
		oW = oU
		goto bs
	}
	fE = fB
bt:
	pe = fE
	am = p + 1
dn:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = pe
	if cP == 0 {
		goto G
	}
	pf = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pf {
		goto G
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = pg
	if pg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
G:
	xm = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[189])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xn = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(xn)+72))
	if pi == 0 {
		goto do
	}
	xo = m.T0[pi].(func(*base.Module, int32, int32) int32)(m, fG, ph)
	a = m.M
	D = xo
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = D
	t = 252
	if D == 0 {
		k = t
		goto c
	}
	xq = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[190])))
	an = m.Env.X_PyType_Lookup(m, pj, pk)
	a = m.M
	if an == 0 {
		goto dq
	}
	xr = *(*int32)(unsafe.Add(a, uint32(an)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(xr)+136))
	if pl != 0 {
		goto dr
	}
	pm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pm {
		h = an
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = pm + 1
	h = an
bu:
	po = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = po
	xs = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[191])))
	ao = m.Env.X_PyType_Lookup(m, pp, pq)
	a = m.M
	if ao == po {
		goto ds
	}
	pr = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+136))
	if ps != 0 {
		goto dt
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pt {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = pt + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ao
	fH = ao
	pu = pr
dv:
	xu = m.G43
	if pu == xu {
		goto dw
	}
	cR = -2147483648
	cS = b + 196
H:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pz
	xv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = xv
	xw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	xx = Fn13193(m, xw, cS, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = xx
	cT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cT == pz {
		goto I
	}
	pA = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pA {
		goto I
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = pB
	if pB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(b)+244))
	pC = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < pC {
		goto bv
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = pD
	if pD != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bv:
	pE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pE
	cU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cU == pE {
		goto J
	}
	pF = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < pF {
		goto bw
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = pG
	if pG != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	pH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pH {
		goto bx
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pI
	if pI != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	xy = *(*int32)(unsafe.Add(a, uint32(j)+92))
	fO = xy
dx:
	ap = *(*int32)(unsafe.Add(a, uint32(fO)))
	if ap == 0 {
		goto dy
	}
	xz = m.G5
	if ap != xz {
		goto dz
	}
dy:
	pJ = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	if pJ != 0 {
		fO = pJ
		goto dx
	}
	fP = 0
	aq = fP
	l = fP
	n = fP
dA:
	xB = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[192])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xC = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(xC)+72))
	if pN == 0 {
		goto dB
	}
	xD = m.T0[pN].(func(*base.Module, int32, int32) int32)(m, fR, pM)
	a = m.M
	aI = xD
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aI
	if aI == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aI
	pO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pO {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = pO + 1
dD:
	pP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if pP != 0 {
		goto dE
	}
	pQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pQ + 37200
	xF = m.G27
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = m.Env.PyErr_Format(m, xG, pQ+10998, b+16)
	a = m.M
by:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cW == 0 {
		goto K
	}
	qf = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < qf {
		goto K
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = qg
	if qg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
K:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = qh
	cX = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cX == qh {
		goto L
	}
	qi = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < qi {
		goto L
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = qj
	if qj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
L:
	qk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = qk
	cY = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cY == qk {
		goto M
	}
	ql = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ql {
		goto M
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = qm
	if qm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
M:
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = qn
	qo = m.G1
	Fn13203(m, qo+87652, 253, qo+2479)
	a = m.M
	Fn13334(m, j, b+240, b+244, b+248)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aK
	xY = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = xY
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = xZ
	cZ = m.Env.PyTuple_FromArray(m, b+192, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cZ
	if cZ == qn {
		goto N
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(x0)+64))
	if qp != 0 {
		goto dF
	}
	x1 = m.Env.PyObject_Call(m, h, cZ, int32(0))
	a = m.M
	u = x1
bz:
	qr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qr {
		goto bA
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qs
	if qs != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bA:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	qt = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < qt {
		goto bB
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = qu
	if qu != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
bB:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = qv
	if u == qv {
		goto N
	}
	x8 = m.G31
	if u == x8 {
		goto bC
	}
	x9 = m.G30
	if u == x9 {
		goto bC
	}
	ya = m.G5
	if u != ya {
		goto dG
	}
bC:
	yb = m.G31
	fU = base.B2i32(u == yb)
dH:
	qw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < qw {
		goto bD
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = qx
	if qx != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bD:
	if fU < 0 {
		goto N
	}
	if fU != 0 {
		goto dI
	}
	yd = m.Env.PyThreadState_Get(m)
	a = m.M
	ye = *(*int32)(unsafe.Add(a, uint32(b)+244))
	yf = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn13227(m, yd, aK, ye, yf)
	a = m.M
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fV
N:
	qP = *(*int32)(unsafe.Add(a, uint32(j)+92))
	c3 = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = aq
	if c3 == 0 {
		goto O
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < qQ {
		goto O
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = qR
	if qR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	qS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qS {
		goto P
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qT
	if qT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if l == 0 {
		k = t
		goto c
	}
	qU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < qU {
		k = t
		goto c
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = qV
	if qV != 0 {
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	k = t
c:
	qW = *(*int32)(unsafe.Add(a, uint32(j)+92))
	c4 = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = fy
	if c4 == 0 {
		goto Q
	}
	qX = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < qX {
		goto Q
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = qY
	if qY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
Q:
	if I == 0 {
		goto R
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qZ {
		goto R
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = q0
	if q0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if H == 0 {
		goto S
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < q1 {
		goto S
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = q2
	if q2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c5 == 0 {
		goto T
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < q3 {
		goto T
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = q4
	if q4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
T:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c6 == 0 {
		goto U
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < q5 {
		goto U
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = q6
	if q6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
U:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c7 == 0 {
		goto V
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < q7 {
		goto V
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = q8
	if q8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
V:
	d = j
	e = k
	goto a
m:
	f = cC
	g = 224
	goto b
n:
	cC = 0
	goto m
W:
	f = 0
	g = 231
	goto b
o:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = oq
	f = oq
	g = aY
	goto b
X:
	f = 0
	g = 246
	goto b
Y:
	bF = ec
	bG = ed
Z:
	switch bF {
	case 0:
		goto dJ
	case 1:
		goto dK
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aw != 0 {
		goto dL
	}
	iV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iV + 63457
	tv = m.G27
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = m.Env.PyErr_Format(m, tw, iV+10998, b+48)
	a = m.M
	f = 0
	g = 227
	goto b
bE:
	rL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dq = m.Env.PySet_New(m, rL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dq
	if dq != 0 {
		goto dM
	}
	d = l1
	e = 214
	goto a
bF:
	rA = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[193])))
	rB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(rB)+72))
	if f2 == 0 {
		goto dN
	}
	rC = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, U, f1)
	a = m.M
	dh = rC
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dh
	if dh != 0 {
		goto dP
	}
	d = l1
	e = 212
	goto a
bG:
	ec = 2
	ed = q
	goto Y
de:
	if l2 == 0 {
		goto X
	}
	goto bG
dd:
	if l2 == 0 {
		goto n
	}
	goto bG
dc:
	rp = m.G5
	if l2 == rp {
		goto dQ
	}
	fW = 193
	if l2 == 0 {
		d = l1
		e = fW
		goto a
	}
	rq = m.G1
	rr = m.G10
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	m.Env.PyErr_SetString(m, rs, rq+34003)
	a = m.M
	d = l1
	e = fW
	goto a
dQ:
	rt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ru = m.G5
	if rt == ru {
		goto bE
	}
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fX
	fY = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[194])))
	df = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[195])))
	rw = *(*int32)(unsafe.Add(a, uint32(df)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, rv, df, rw)
	a = m.M
	if aN == fX {
		goto dR
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fZ {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fZ + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aN
	U = aN
	goto bF
dR:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto bH
	}
	rx = m.G11
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.Env.PyErr_GivenExceptionMatches(m, f0, ry)
	a = m.M
	if rz != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	d = l1
	e = 212
	goto a
bH:
	dg = Fn13206(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dg
	if dg != 0 {
		U = dg
		goto bF
	}
	d = l1
	e = 212
	goto a
dT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bH
dN:
	rD = m.Env.PyObject_GetAttr(m, U, f1)
	a = m.M
	dh = rD
	goto dO
dP:
	f3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f3 {
		goto bI
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f4
	if f4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(b)+236))
	rE = *(*int32)(unsafe.Add(a, uint32(di)+4))
	rF = m.G43
	if rE == rF {
		goto dU
	}
	ba = -2147483648
	bb = b + 212
aa:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f9
	rG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = rG
	rH = *(*int32)(unsafe.Add(a, uint32(b)+236))
	rI = Fn13193(m, rH, bb, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = rI
	bc = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bc == f9 {
		goto ab
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ga {
		goto ab
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gb
	if gb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gc = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < gc {
		goto bJ
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = gd
	if gd != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	ge = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ge != 0 {
		goto dV
	}
	aL = l1
	aM = 212
	goto d
dU:
	dj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(di)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < f5 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = f5 + 1
dW:
	f6 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < f6 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = f6 + 1
dX:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dk
	dm = 1
	dn = b + 208
	f7 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < f7 {
		ba = dm
		bb = dn
		goto aa
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = f8
	if f8 != 0 {
		ba = dm
		bb = dn
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	ba = dm
	bb = dn
	goto aa
dV:
	rJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gf = Fn13377(m, rJ, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gf
	if gf == 0 {
		d = l1
		e = 212
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	gg = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < gg {
		goto bK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = gh
	if gh != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bK:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = rK
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gi
	goto bE
dM:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dq
	gj = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gj {
		goto bL
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = gk
	if gk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	rM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gl = m.Env.PyObject_Size(m, rM)
	a = m.M
	if gl == -1 {
		d = l1
		e = 215
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gl
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gm
	gn = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[194])))
	ds = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[196])))
	rO = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, rN, ds, rO)
	a = m.M
	if aO == gm {
		goto dY
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gp {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gp + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aO
	bd = aO
d0:
	rS = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	rT = m.G43
	if rS == rT {
		goto d1
	}
	be = -2147483647
	bf = b + 212
ac:
	rU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = rU
	rV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rX = Fn13193(m, rW, bf, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = rX
	bg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bg == 0 {
		goto ad
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gv {
		goto ad
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gw
	if gw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(b)+244))
	gx = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < gx {
		goto bM
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = gy
	if gy != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bM:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gz
	J = 216
	dA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dA == gz {
		d = l1
		e = J
		goto a
	}
	rY = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[190])))
	V = m.Env.X_PyType_Lookup(m, gA, gB)
	a = m.M
	if V == 0 {
		goto d2
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(rZ)+136))
	if gC != 0 {
		goto d3
	}
	gD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gD {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gD + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = V
	bh = V
d5:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gE
	r0 = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[191])))
	W = m.Env.X_PyType_Lookup(m, gG, gH)
	a = m.M
	if W == gE {
		goto d6
	}
	gI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+136))
	if gJ != 0 {
		goto d7
	}
	gK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gK {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gK + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = W
	X = W
	gL = gI
d9:
	r2 = m.G43
	if gL == r2 {
		goto ea
	}
	aP = X
	gQ = b + 212
	gR = -2147483648
eb:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gS
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r3
	r4 = Fn13193(m, aP, gQ, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = r4
	bk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bk == gS {
		goto ae
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gT {
		goto ae
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gU
	if gU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gV {
		goto bN
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gW
	if gW != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bN:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gX
	bl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bl == gX {
		goto af
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gY {
		goto bO
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gZ
	if gZ != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(b)+236))
	g0 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < g0 {
		goto bP
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = g1
	if g1 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	r5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dE = r5
ec:
	Y = *(*int32)(unsafe.Add(a, uint32(dE)))
	if Y == 0 {
		goto ed
	}
	r6 = m.G5
	if Y != r6 {
		goto ee
	}
ed:
	g2 = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if g2 != 0 {
		dE = g2
		goto ec
	}
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dF
	g5 = dF
	Z = dF
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g5
	g6 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[197])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[198])))
	if g7 < 1 {
		goto bQ
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if r8 != 16 {
		goto bQ
	}
	g8 = m.G1
	g9 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[198]))) = g9
	aQ = *(*int32)(unsafe.Add(a, uint32(g8+985620+g9<<2)+1732))
	rm = 0
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = rm
	*(*int64)(unsafe.Add(a, uint32(aQ))) = rm
	r9 = m.Env.PyObject_Init(m, aQ, bm)
	a = m.M
	m.Env.PyObject_GC_Track(m, aQ)
	a = m.M
	aa = aQ
eg:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dH
	hg = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hg {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = hg + 1
eh:
	sf = m.G2
	aR = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[199])))
	sh = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[200])))
	si = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[201])))
	sj = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[202])))
	sk = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[203])))
	ar = Fn13352(m, sg, sf+8088, sh, aa, si, sj, sk)
	a = m.M
	if ar == 0 {
		aS = aa
		goto ag
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hh {
		goto bR
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hi
	if hi != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ar
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+60)))
	sm = 1
	*(*uint8)(unsafe.Add(a, uint32(ar)+60)) = uint8(sm)
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hj
	if sl == hj {
		goto ei
	}
	sn = m.G1
	so = m.G25
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	m.Env.PyErr_SetString(m, sp, sn+61410)
	a = m.M
	aU = 217
	aV = b + 244
p:
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	L = aU
q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bu == 0 {
		au = L
		goto g
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h1 {
		au = L
		goto g
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h2
	if h2 != 0 {
		au = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	au = L
g:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = h3
	bv = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bv == h3 {
		goto ah
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h4 {
		goto ah
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = h5
	if h5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ah:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = h6
	bw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bw == h6 {
		goto ai
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < h7 {
		goto ai
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = h8
	if h8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bx == 0 {
		goto aj
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < h9 {
		goto aj
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ia
	if ia != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aj:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ib
	ic = m.G1
	Fn13203(m, ic+87652, au, ic+2479)
	a = m.M
	Fn13334(m, l1, b+244, b+240, b+248)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = sT
	dT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dT
	sU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = sU
	dU = m.Env.PyTuple_FromArray(m, b+208, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dU
	if dU == ib {
		goto ak
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+232))
	E = Fn13200(m, by, dU)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < id {
		goto bS
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ie
	if ie != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ig = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ig {
		goto bT
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = ih
	if ih != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bT:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ii
	if E == ii {
		goto ak
	}
	sV = m.G31
	if E == sV {
		goto bU
	}
	sW = m.G30
	if E == sW {
		goto bU
	}
	sX = m.G5
	if E != sX {
		goto ej
	}
bU:
	sY = m.G31
	dW = base.B2i32(E == sY)
ek:
	ij = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ij {
		goto bV
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ik
	if ik != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bV:
	if dW < 0 {
		goto ak
	}
	if dW != 0 {
		goto el
	}
	s0 = m.Env.PyThreadState_Get(m)
	a = m.M
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn13227(m, s0, s1, dT, s2)
	a = m.M
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dX
ak:
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn13335(m, l1, Z, s3, s4)
	a = m.M
	d = l1
	e = J
	goto a
dY:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto bW
	}
	rP = m.G11
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = m.Env.PyErr_GivenExceptionMatches(m, gq, rQ)
	a = m.M
	if rR != 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	d = l1
	e = 216
	goto a
bW:
	dt = Fn13206(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dt
	if dt != 0 {
		bd = dt
		goto d0
	}
	d = l1
	e = 216
	goto a
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bW
d1:
	du = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < gr {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = gr + 1
en:
	gs = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < gs {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = gs + 1
eo:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dv
	dx = 2
	dy = b + 208
	gt = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gt {
		be = dx
		bf = dy
		goto ac
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = gu
	if gu != 0 {
		be = dx
		bf = dy
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	be = dx
	bf = dy
	goto ac
al:
	il = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if il != 0 {
		goto ep
	}
	im = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = im + 89775
	s9 = m.G27
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.Env.PyErr_Format(m, ta, im+10998, b)
	a = m.M
	d = l1
	e = 222
	goto a
ei:
	sq = m.G5
	sr = Fn13219(m, ar, sq, b+208)
	a = m.M
	ss = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+60)) = uint8(ss)
	hn = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hn
	if hn != 0 {
		goto eq
	}
	L = 217
	goto q
ag:
	bn = 218
	hk = m.G1
	Fn13203(m, hk+32952, bn, hk+2479)
	a = m.M
	dI = b + 236
	hl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hl {
		aU = bn
		aV = dI
		goto p
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hm
	if hm != 0 {
		aU = bn
		aV = dI
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aU = bn
	aV = dI
	goto p
d2:
	sd = m.G4
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	m.Env.PyErr_SetObject(m, se, gB)
	a = m.M
	d = l1
	e = J
	goto a
d3:
	dB = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, V, dA, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dB
	if dB == 0 {
		d = l1
		e = J
		goto a
	}
	bh = dB
	goto d5
af:
	he = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < he {
		d = l1
		e = J
		goto a
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hf
	if hf != 0 {
		d = l1
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	d = l1
	e = J
	goto a
d6:
	sb = m.G4
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	m.Env.PyErr_SetObject(m, sc, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	goto af
d7:
	bi = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, W, gF, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bi
	if bi == 0 {
		goto af
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	X = bi
	gL = r1
	goto d9
ea:
	dC = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dC
	bj = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < gM {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = gM + 1
er:
	gN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gN {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gN + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bj
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gO {
		goto bX
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	if gP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bX:
	aP = bj
	gQ = b + 208
	gR = 1
	goto eb
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Y
	g3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g3 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = g3 + 1
et:
	dG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < g4 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = g4 + 1
eu:
	r7 = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	g5 = r7
	Z = dG
	goto ef
bQ:
	sa = *(*int32)(unsafe.Add(a, uint32(bm)+152))
	ha = m.T0[sa].(func(*base.Module, int32, int32) int32)(m, bm, 0)
	a = m.M
	if ha != 0 {
		aa = ha
		goto eg
	}
	hb = m.G5
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < hc {
		aS = hb
		goto ag
	}
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(hd))) = hc + 1
	aS = hd
	goto ag
eq:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ho = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ho {
		goto bY
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = hp
	if hp != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bY:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hq
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hr
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hr
	st = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dK = m.Env.PyNumber_Subtract(m, st, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dK
	if dK == 0 {
		L = 220
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dK
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dL
	hs = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[194])))
	dM = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[204])))
	sv = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, su, dM, sv)
	a = m.M
	if aT == dL {
		goto ev
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ht {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ht + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aT
	K = aT
ex:
	hv = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[194])))
	dO = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[205])))
	sA = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, sz, dO, sA)
	a = m.M
	if bo == 0 {
		goto ey
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hw {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = hw + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bo
eA:
	sE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	sF = m.G43
	if sE == sF {
		goto eB
	}
	ab = K
	bp = -2147483646
	bq = b + 212
am:
	sG = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = sG
	sH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = sI
	sJ = Fn13193(m, ab, bq, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = sJ
	br = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if br == 0 {
		goto an
	}
	hD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hD {
		goto an
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hE
	if hE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	hF = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hF {
		goto bZ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = hG
	if hG != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hH {
		goto b0
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hI
	if hI != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if hJ != 0 {
		goto eC
	}
	L = 221
	goto q
ev:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto b1
	}
	sw = m.G11
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.Env.PyErr_GivenExceptionMatches(m, hu, sx)
	a = m.M
	if sy != 0 {
		goto eD
	}
	aU = 221
	aV = b + 240
	goto p
b1:
	dN = Fn13206(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dN
	if dN != 0 {
		K = dN
		goto ex
	}
	L = 221
	goto q
eD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b1
ey:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx == 0 {
		goto b2
	}
	sB = m.G11
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = m.Env.PyErr_GivenExceptionMatches(m, hx, sC)
	a = m.M
	if sD != 0 {
		goto eE
	}
	au = 221
	goto g
b2:
	hy = Fn13206(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hy
	if hy != 0 {
		goto eA
	}
	au = 221
	goto g
eE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b2
eB:
	dP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dP
	as = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hz {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = hz + 1
eF:
	hA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hA {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hA + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = as
	dQ = 3
	dR = b + 208
	hB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hB {
		ab = as
		bp = dQ
		bq = dR
		goto am
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hC
	if hC != 0 {
		ab = as
		bp = dQ
		bq = dR
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ab = as
	bp = dQ
	bq = dR
	goto am
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hJ
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hK
	if Z == hK {
		goto ao
	}
	hL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hL {
		goto ao
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hM
	if hM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bs == 0 {
		goto ap
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hN {
		goto ap
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hO
	if hO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ap:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hP
	bt = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bt == hP {
		goto aq
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hQ {
		goto aq
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hR
	if hR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aq:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hS
	ac = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ac == hS {
		goto al
	}
	sK = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[206])))
	sL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(sL)+64))
	if hU != 0 {
		goto eH
	}
	sM = m.Env.PyObject_Call(m, ac, hT, int32(0))
	a = m.M
	at = sM
b3:
	hW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hW {
		goto b4
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hX
	if hX != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b4:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hY
	if at == hY {
		d = l1
		e = J
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hZ {
		goto b5
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h0
	if h0 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	goto al
eH:
	sN = m.G1
	sO = m.Env.Py_EnterRecursiveCall(m, sN+19140)
	a = m.M
	if sO != 0 {
		goto b6
	}
	hV = m.T0[hU].(func(*base.Module, int32, int32, int32) int32)(m, ac, hT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hV != 0 {
		at = hV
		goto b3
	}
	sP = m.Env.PyErr_Occurred(m)
	a = m.M
	if sP != 0 {
		goto b6
	}
	sQ = m.G1
	sR = m.G12
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	m.Env.PyErr_SetString(m, sS, sQ+55227)
	a = m.M
b6:
	at = 0
	goto b3
el:
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn13174(m, s5)
	a = m.M
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dY
	Fn13174(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dY
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn13174(m, s6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dY
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn13335(m, l1, Z, s7, s8)
	a = m.M
	goto al
ej:
	sZ = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	dW = sZ
	goto ek
ep:
	dZ = m.Env.PySequence_List(m, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dZ
	if dZ == 0 {
		aL = l1
		aM = 222
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dZ
	if bz == 0 {
		goto ar
	}
	in = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < in {
		goto ar
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = io
	if io != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ar:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d0
	ip = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[194])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[207])))
	td = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, tc, d1, td)
	a = m.M
	if bA == d0 {
		goto eI
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iq {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iq + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bA
eK:
	th = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if th != 0 {
		goto eL
	}
	iu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iu + 37200
	ti = m.G27
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = m.Env.PyErr_Format(m, tj, iu+10998, b+32)
	a = m.M
	cC = 0
	goto m
eI:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto b7
	}
	te = m.G11
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = m.Env.PyErr_GivenExceptionMatches(m, ir, tf)
	a = m.M
	if tg != 0 {
		goto eM
	}
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = is
	cC = is
	goto m
b7:
	it = Fn13206(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = it
	if it == 0 {
		goto n
	}
	goto eK
eM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b7
eL:
	d2 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d2
	if d2 == 0 {
		f = 0
		g = 225
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iv = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < iv {
		iw = d3
		ix = d2
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = iv + 1
	tl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	tm = *(*int32)(unsafe.Add(a, uint32(b)+236))
	iw = tl
	ix = tm
eN:
	*(*int32)(unsafe.Add(a, uint32(ix)+16)) = iw
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	tn = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	to = m.G43
	if tn == to {
		goto eO
	}
	N = 0
	bB = -2147483646
	bC = b + 208 | 4
as:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = N
	tp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = tp
	tq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = tq
	tr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = tr
	ts = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[208])))
	if ad == 0 {
		goto n
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iC {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = iC + 1
eP:
	tt = *(*int32)(unsafe.Add(a, uint32(b)+244))
	tu = m.Env.PyObject_Vectorcall(m, tt, bC, bB, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = tu
	if N == 0 {
		goto at
	}
	iD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iD {
		goto at
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iE
	if iE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	iF = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iF {
		goto b8
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = iG
	if iG != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iH {
		goto b9
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iI
	if iI != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b9:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+244))
	iJ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < iJ {
		goto ca
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = iK
	if iK != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ca:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if iM == iL {
		goto n
	}
	iN = Fn13379(m, l0, iM, b+252)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+248))
	iO = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < iO {
		goto cb
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = iP
	if iP != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cb:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iQ
	if iN == 1 {
		goto eQ
	}
	if iN != 0 {
		cC = iQ
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	iR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iR {
		goto cc
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iS
	if iS != 0 {
		goto cc
	}
	ec = 0
	ed = bD
	goto Y
eO:
	av = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = av
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iy {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = iy + 1
eR:
	iz = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iz {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = iz + 1
eS:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d5
	d7 = 3
	d8 = b + 208
	iA = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < iA {
		N = av
		bB = d7
		bC = d8
		goto as
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = iB
	if iB != 0 {
		N = av
		bB = d7
		bC = d8
		goto as
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	N = av
	bB = d7
	bC = d8
	goto as
cc:
	ec = 1
	ed = bD
	goto Y
eQ:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bE == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iT {
		goto au
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iU
	if iU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	dd = b
	goto u
eT:
	w8 = m.G4
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	m.Env.PyErr_SetObject(m, w9, j7)
	a = m.M
	goto o
eU:
	bF = 0
	bG = a3
	goto Z
eV:
	bF = 2
	goto Z
eW:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	my = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	v0 = m.G20
	if my == v0 {
		goto eX
	}
	v1 = m.G21
	if my != v1 {
		goto eY
	}
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aB
	mz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mz {
		mA = 0
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = mz + 1
	mA = 0
eZ:
	fa = mA
	mD = 0
	z = aB
e0:
	r = mD
h:
	if fa != 0 {
		goto e1
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v4 = m.G20
	if v3 != v4 {
		goto e2
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if v5 <= r {
		goto r
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(v6+r<<2)))
	mE = *(*int32)(unsafe.Add(a, uint32(fb)))
	if mE < 1073741824 {
		mG = mE
		fd = fb
		goto cd
	}
	cl = fb
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cl
	mM = cl
	aC = r + 1
e3:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mM
	if cm == 0 {
		goto av
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mN {
		goto av
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mO
	if mO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
av:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mP
	wc = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[189])))
	ff = *(*int32)(unsafe.Add(a, uint32(c)+12))
	wd = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(wd)+72))
	if mR == mP {
		goto e4
	}
	we = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, ff, mQ)
	a = m.M
	a4 = we
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a4
	R = 252
	if a4 == 0 {
		d = l1
		e = R
		goto a
	}
	wg = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[190])))
	ak = m.Env.X_PyType_Lookup(m, mS, mT)
	a = m.M
	if ak == 0 {
		goto e6
	}
	wh = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(wh)+136))
	if mU != 0 {
		goto e7
	}
	mV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mV {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = mV + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ak
	A = ak
e9:
	mW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mW
	wi = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[191])))
	al = m.Env.X_PyType_Lookup(m, mY, mZ)
	a = m.M
	if al == mW {
		goto fa
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+136))
	if m1 != 0 {
		goto fb
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < m2 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = m2 + 1
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = al
	m3 = m0
	fh = al
fd:
	wk = m.G43
	if m3 == wk {
		goto fe
	}
	co = -2147483648
	cp = de
aw:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = m8
	wl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = wl
	wm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	a5 = Fn13193(m, wm, cp, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a5
	cq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cq == m8 {
		goto ax
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < m9 {
		goto ax
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = na
	if na != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	fn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	nb = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < nb {
		goto cf
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = nc
	if nc != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
cf:
	nd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = nd
	if a5 == nd {
		goto ay
	}
	ne = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ne {
		goto cg
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = nf
	if nf != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ng = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ng {
		goto ch
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = nh
	if nh != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	wn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fp = wn
ff:
	S = *(*int32)(unsafe.Add(a, uint32(fp)))
	if S == 0 {
		goto fg
	}
	wo = m.G5
	if S != wo {
		goto fh
	}
fg:
	ni = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	if ni != 0 {
		fp = ni
		goto ff
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cr
	a6 = cr
	aD = cr
	B = cr
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aD
	wq = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[192])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	wr = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(wr)+72))
	if nm == 0 {
		goto fj
	}
	ws = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, fr, nl)
	a = m.M
	C = ws
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = C
	if C == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = C
	nn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nn {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = nn + 1
fl:
	no = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if no == 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = no
	wu = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = C
	ww = m.Env.PyObject_VectorcallMethod(m, wv, b+208, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ww
	np = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < np {
		goto ci
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nq
	if nq != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	nr = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < nr {
		goto cj
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = ns
	if ns != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
cj:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = nt
	cs = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cs == nt {
		goto f
	}
	nu = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nu {
		goto ck
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nv
	if nv != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ck:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nw
	if B == nw {
		goto az
	}
	nx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < nx {
		goto az
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ny
	if ny != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	if a6 == 0 {
		goto aA
	}
	nz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < nz {
		goto aA
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = nA
	if nA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aA:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nB
	if aD == nB {
		goto aB
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nC {
		goto aB
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nD
	if nD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	wx = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[206])))
	wy = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(wy)+64))
	if nF != 0 {
		goto fn
	}
	wz = m.Env.PyObject_Call(m, A, nE, int32(0))
	a = m.M
	aG = wz
cl:
	oj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oj {
		goto cm
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ok
	if ok != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cm:
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ol
	if aG == ol {
		d = l1
		e = R
		goto a
	}
	om = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < om {
		goto cn
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = on
	if on != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	r = aC
	goto h
aC:
	bF = 1
	bG = e9
	goto Z
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto eV
dJ:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	e9 = bG
	goto aC
dL:
	ty = m.G31
	if aw == ty {
		goto co
	}
	tz = m.G30
	if aw == tz {
		goto co
	}
	tA = m.G5
	if aw != tA {
		goto fo
	}
co:
	tB = m.G31
	iY = base.B2i32(aw == tB)
fp:
	if iY == 0 {
		goto eW
	}
	tC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	tD = m.G5
	if tC != tD {
		goto fq
	}
	tE = m.G5
	iZ = *(*int32)(unsafe.Add(a, uint32(tE)))
	if 1073741823 < iZ {
		goto fr
	}
	tF = m.G5
	*(*int32)(unsafe.Add(a, uint32(tF))) = iZ + 1
fr:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	tG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = tG
	if bH == 0 {
		goto s
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < i0 {
		goto s
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = i1
	if i1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
s:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bN == 0 {
		jt = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = jt + 37200
		t4 = m.G27
		t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
		t6 = m.Env.PyErr_Format(m, t5, jt+10998, b+80)
		a = m.M
		f = 0
		g = 237
		goto b
	}
	un = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[210])))
	uo = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if jR == 0 {
		goto fs
	}
	up = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, bN, jQ)
	a = m.M
	v = up
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v
	jS = 237
	if v != 0 {
		goto fu
	}
	f = 0
	g = jS
	goto b
fv:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ax
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[211])))
	ju = Fn13192(m, t8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ju
	eq = 233
	if ju == ax {
		f = ax
		g = eq
		goto b
	}
	jv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if jv != 0 {
		goto fw
	}
	jw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jw + 63457
	t9 = m.G27
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_Format(m, ua, jw+10998, b+176)
	a = m.M
	f = ax
	g = 235
	goto b
fq:
	tH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if tH != 0 {
		goto fx
	}
	i2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i2 + 78457
	tI = m.G27
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_Format(m, tJ, i2+10998, b+160)
	a = m.M
	goto W
fy:
	f = iW
	g = 227
	goto b
fo:
	iW = 0
	iX = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	if iX < iW {
		goto fy
	}
	iY = iX
	goto fp
fx:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i3
	i4 = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[194])))
	ee = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[195])))
	tM = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, tL, ee, tM)
	a = m.M
	if aW == i3 {
		goto fz
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i5 {
		F = aW
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = i5 + 1
	F = aW
cp:
	tQ = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[193])))
	tR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(tR)+72))
	if i9 == 0 {
		goto fA
	}
	tS = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, F, i8)
	a = m.M
	ef = tS
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ef
	eg = 231
	if ef == 0 {
		f = F
		g = eg
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ja {
		goto cq
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jb
	if jb != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cq:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	tU = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	tV = m.G43
	if tU != tV {
		bI = de
		bJ = -2147483648
		goto aD
	}
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < jc {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = jc + 1
fC:
	jd = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < jd {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = jd + 1
fD:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ej
	el = 1
	em = b + 208
	je = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < je {
		bI = em
		bJ = el
		goto aD
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jf
	if jf != 0 {
		bI = em
		bJ = el
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	bI = em
	bJ = el
aD:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jg
	tW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = tW
	tX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	tY = Fn13193(m, tX, bI, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = tY
	bK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bK == jg {
		goto aE
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jh {
		goto aE
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ji
	if ji != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(b)+236))
	jj = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jj {
		goto cr
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = jk
	if jk != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cr:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bL
	jl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jl == bL {
		f = bL
		g = eg
		goto b
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jm = Fn13380(m, tZ, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jm
	if jm == 0 {
		f = bL
		g = eg
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+248))
	jn = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jn {
		goto cs
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = jo
	if jo != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cs:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t0
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ep
	if bM == ep {
		goto aF
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jp {
		goto aF
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jq
	if jq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aF:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jr
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	t3 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[212])))
	js = Fn13381(m, t2, t3)
	a = m.M
	if jr <= js {
		goto fE
	}
	f = ep
	g = 232
	goto b
fz:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto fF
	}
	tN = m.G11
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = m.Env.PyErr_GivenExceptionMatches(m, i6, tO)
	a = m.M
	if tP == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fF:
	i7 = Fn13206(m, ee)
	a = m.M
	if i7 == 0 {
		goto W
	}
	F = i7
	goto cp
fA:
	tT = m.Env.PyObject_GetAttr(m, F, i8)
	a = m.M
	ef = tT
	goto fB
fE:
	if js != 0 {
		goto fv
	}
	goto s
fw:
	jx = m.Env.PyObject_Size(m, jv)
	a = m.M
	if jx == -1 {
		f = ax
		g = 235
		goto b
	}
	O = Fn13382(m, jx)
	a = m.M
	if O == 0 {
		f = ax
		g = 235
		goto b
	}
	uc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = Fn13382(m, uc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ae
	if ae == 0 {
		f = O
		g = 235
		goto b
	}
	jy = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ud
	ue = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ue
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ae
	uf = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = O
	ug = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ay = Fn13383(m, b+208, uf+ug+25)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ay
	if ay == 0 {
		f = O
		g = 234
		goto b
	}
	jz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jz {
		goto ct
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jA
	if jA != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ct:
	jB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jB {
		goto cu
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jC
	if jC != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+244))
	uh = *(*int32)(unsafe.Add(a, uint32(er)+4))
	ui = m.G43
	if uh != ui {
		bO = -2147483647
		bP = b + 196
		goto aG
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = es
	et = *(*int32)(unsafe.Add(a, uint32(er)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < jD {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = jD + 1
fG:
	jE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < jE {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = jE + 1
fH:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = et
	ev = 2
	ew = b + 192
	jF = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < jF {
		bO = ev
		bP = ew
		goto aG
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = jG
	if jG != 0 {
		bO = ev
		bP = ew
		goto aG
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	bO = ev
	bP = ew
aG:
	uj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = uj
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ay
	uk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ul = Fn13193(m, uk, bP, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ul
	um = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn13174(m, um)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	jH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jH {
		goto cv
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jI
	if jI != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cv:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jJ
	ex = *(*int32)(unsafe.Add(a, uint32(b)+244))
	jK = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < jK {
		goto cw
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = jL
	if jL != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
cw:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if jN == jM {
		f = jJ
		g = eq
		goto b
	}
	ey = 0
	Fn13237(m, jN, ey, ey)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(b)+236))
	jO = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < jO {
		goto cx
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = jP
	if jP != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	f = ey
	g = eq
	goto b
fs:
	uq = m.Env.PyObject_GetAttr(m, bN, jQ)
	a = m.M
	v = uq
	goto ft
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = v
	jT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jT {
		jU = v
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = jT + 1
	ur = *(*int32)(unsafe.Add(a, uint32(b)+244))
	jU = ur
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jU
	us = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = us
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[215])))
	jV = 0
	uv = m.Env.PyObject_VectorcallMethod(m, uu, b+208, int32(-2147483646), jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = uv
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bQ == jV {
		goto aH
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jW {
		goto aH
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jX
	if jX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jY {
		goto cy
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jZ
	if jZ != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cy:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eA
	bR = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bR == eA {
		f = eA
		g = jS
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < j0 {
		goto cz
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = j1
	if j1 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cz:
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = j2
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bS == 0 {
		j3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = j3 + 37200
		uw = m.G27
		ux = *(*int32)(unsafe.Add(a, uint32(uw)))
		uy = m.Env.PyErr_Format(m, ux, j3+10998, b+96)
		a = m.M
		f = j2
		g = 239
		goto b
	}
	uz = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[216])))
	uA = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(uA)+72))
	if j5 == 0 {
		goto fJ
	}
	uB = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, bS, j4)
	a = m.M
	aX = uB
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aX
	eB = 0
	aY = 239
	if aX == eB {
		f = eB
		g = aY
		goto b
	}
	uD = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[190])))
	af = m.Env.X_PyType_Lookup(m, j6, j7)
	a = m.M
	if af == 0 {
		goto eT
	}
	uE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(uE)+136))
	if j8 != 0 {
		goto fL
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < j9 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = j9 + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = af
	i = af
fN:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ka
	uF = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(b)+236))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[191])))
	ag = m.Env.X_PyType_Lookup(m, kc, kd)
	a = m.M
	if ag == ka {
		goto fO
	}
	ke = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+136))
	if kf != 0 {
		goto fP
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kg {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = kg + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ag
	eD = ag
	kh = ke
fR:
	uH = m.G43
	if kh != uH {
		bU = -2147483648
		bV = de
		goto aI
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ki {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = ki + 1
fS:
	kj = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kj {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = kj + 1
fT:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eF
	eH = 1
	eI = b + 208
	kk = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kk {
		bU = eH
		bV = eI
		goto aI
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kl
	if kl != 0 {
		bU = eH
		bV = eI
		goto aI
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	bU = eH
	bV = eI
aI:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = km
	uI = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = uI
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aZ = Fn13193(m, uJ, bV, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aZ
	bW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bW == km {
		goto aJ
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kn {
		goto aJ
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ko
	if ko != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	kp = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kp {
		goto cA
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kq
	if kq != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cA:
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kr
	if aZ == kr {
		goto aK
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ks {
		goto cB
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kt
	if kt != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ku = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < ku {
		goto cC
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kv
	if kv != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	uK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eL = uK
fU:
	P = *(*int32)(unsafe.Add(a, uint32(eL)))
	if P == 0 {
		goto fV
	}
	uL = m.G5
	if P != uL {
		goto fW
	}
fV:
	kw = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	if kw != 0 {
		eL = kw
		goto fU
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a0
	ah = a0
	w = a0
	x = a0
fX:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bY == 0 {
		eQ = 240
		goto aL
	}
	uN = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[217])))
	uO = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if kA == 0 {
		goto fY
	}
	uP = m.T0[kA].(func(*base.Module, int32, int32) int32)(m, bY, kz)
	a = m.M
	bZ = uP
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bZ
	if bZ == 0 {
		ai = 240
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bZ
	kB = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kB {
		goto cD
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = kC
	if kC != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cD:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eN
	b0 = m.Env.PyList_New(m, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b0
	if b0 == eN {
		ai = 241
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b1 == 0 {
		eQ = 241
		goto aL
	}
	uR = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[217])))
	uS = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(uS)+76))
	if kE == 0 {
		goto f0
	}
	uT = m.T0[kE].(func(*base.Module, int32, int32, int32) int32)(m, b1, kD, b0)
	a = m.M
	kF = uT
f1:
	if kF < 0 {
		ai = 241
		goto t
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+236))
	kG = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < kG {
		goto cE
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = kH
	if kH != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
cE:
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kI
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b2 == kI {
		eQ = 242
		goto aL
	}
	uV = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[210])))
	uW = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(uW)+72))
	if kK == 0 {
		goto f2
	}
	uX = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, b2, kJ)
	a = m.M
	y = uX
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = y
	if y == 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = y
	kL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kL {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kL + 1
f4:
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kM
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = y
	u1 = m.Env.PyObject_VectorcallMethod(m, u0, b+208, int32(-2147483647), kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u1
	kN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kN {
		goto cG
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kO
	if kO != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	kP = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < kP {
		goto cH
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = kQ
	if kQ != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
cH:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kR
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b3 == kR {
		goto cF
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kS {
		goto cI
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kT
	if kT != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cI:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kU
	if x == kU {
		goto aM
	}
	kV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kV {
		goto aM
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kW
	if kW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aM:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kX
	if ah == kX {
		goto aN
	}
	kY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kY {
		goto aN
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kZ
	if kZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = k0
	if w == k0 {
		goto aO
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < k1 {
		goto aO
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = k2
	if k2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	u2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[206])))
	u3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(u3)+64))
	if k4 != 0 {
		goto f5
	}
	u4 = m.Env.PyObject_Call(m, i, k3, int32(0))
	a = m.M
	aj = u4
aP:
	lK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lK {
		goto cJ
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lL
	if lL != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cJ:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eU
	if aj == eU {
		f = eU
		g = aY
		goto b
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lM {
		goto i
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lN
	if lN != 0 {
		goto i
	}
	lO = aj
f6:
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
i:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cc
	lP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < lP {
		lQ = cc
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = lP + 1
	vw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	lQ = vw
f7:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = lQ
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[219])))
	a2 = m.Env.PyObject_VectorcallMethod(m, vy, b+208, int32(-2147483647), cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a2
	ce = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ce == cd {
		goto aQ
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < lR {
		goto aQ
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = lS
	if lS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	if a2 != 0 {
		goto f8
	}
	f = cd
	g = 245
	goto b
fJ:
	uC = m.Env.PyObject_GetAttr(m, bS, j4)
	a = m.M
	aX = uC
	goto fK
fL:
	eC = m.T0[j8].(func(*base.Module, int32, int32, int32) int32)(m, af, aX, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eC
	if eC == 0 {
		f = eB
		g = aY
		goto b
	}
	i = eC
	goto fN
f8:
	lV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lV {
		goto cK
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lW
	if lW != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cK:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eV
	lX = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[194])))
	eW = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[207])))
	vC = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, vB, eW, vC)
	a = m.M
	if cf == eV {
		goto f9
	}
	lY = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lY {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = lY + 1
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cf
gb:
	vG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if vG != 0 {
		goto gc
	}
	l5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l5 + 37200
	vH = m.G27
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_Format(m, vI, l5+10998, b+112)
	a = m.M
	goto X
aK:
	lT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lT {
		goto o
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lU
	if lU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto o
fO:
	vz = m.G4
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	m.Env.PyErr_SetObject(m, vA, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto aK
fP:
	bT = m.T0[kf].(func(*base.Module, int32, int32, int32) int32)(m, ag, kb, kc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bT
	if bT == 0 {
		goto aK
	}
	uG = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	eD = bT
	kh = uG
	goto fR
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = P
	kx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kx {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = kx + 1
gd:
	bX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bX
	ky = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ky {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ky + 1
ge:
	uM = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	ah = P
	w = uM
	x = bX
	goto fX
f5:
	vq = m.G1
	vr = m.Env.Py_EnterRecursiveCall(m, vq+19140)
	a = m.M
	if vr != 0 {
		aj = 0
		goto aP
	}
	lJ = m.T0[k4].(func(*base.Module, int32, int32, int32) int32)(m, i, k3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if lJ != 0 {
		aj = lJ
		goto aP
	}
	vs = m.Env.PyErr_Occurred(m)
	a = m.M
	if vs != 0 {
		goto gf
	}
	vt = m.G1
	vu = m.G12
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	m.Env.PyErr_SetString(m, vv, vt+55227)
	a = m.M
gf:
	aj = 0
	goto aP
j:
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k9
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if b5 == k9 {
		goto aR
	}
	la = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < la {
		goto aR
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = lb
	if lb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aR:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lc
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if b6 == lc {
		goto aS
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ld {
		goto aS
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = le
	if le != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aS:
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lf
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b7 == lf {
		goto aT
	}
	lg = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lg {
		goto aT
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lh
	if lh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aT:
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = li
	lj = m.G1
	Fn13203(m, lj+87652, a1, lj+2479)
	a = m.M
	Fn13334(m, l1, b+236, b+248, b+204)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u8
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = u9
	az = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = az
	b8 = m.Env.PyTuple_FromArray(m, b+208, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b8
	if b8 == li {
		goto aU
	}
	va = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(va)+64))
	if lk != 0 {
		goto gg
	}
	vb = m.Env.PyObject_Call(m, i, b8, int32(0))
	a = m.M
	o = vb
aV:
	lm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lm {
		goto cL
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ln
	if ln != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	lo = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < lo {
		goto cM
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = lp
	if lp != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
cM:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lq
	if o == lq {
		goto aU
	}
	vi = m.G31
	if o == vi {
		goto cN
	}
	vj = m.G30
	if o == vj {
		goto cN
	}
	vk = m.G5
	if o != vk {
		goto gh
	}
cN:
	vl = m.G31
	eS = base.B2i32(o == vl)
gi:
	lr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lr {
		goto cO
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ls
	if ls != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
cO:
	if eS < 0 {
		goto aU
	}
	if eS != 0 {
		goto gj
	}
	vn = m.Env.PyThreadState_Get(m)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, uint32(b)+236))
	vp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn13227(m, vn, vo, vp, az)
	a = m.M
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eT
aU:
	Fn13335(m, l1, x, ah, w)
	a = m.M
	f = 0
	g = aY
	goto b
t:
	k6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k6
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if b4 == k6 {
		a1 = ai
		goto j
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < k7 {
		a1 = ai
		goto j
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = k8
	if k8 != 0 {
		a1 = ai
		goto j
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	a1 = ai
	goto j
aL:
	k5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k5 + 37200
	u5 = m.G27
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = m.Env.PyErr_Format(m, u6, k5+10998, b+144)
	a = m.M
	ai = eQ
	goto t
fY:
	uQ = m.Env.PyObject_GetAttr(m, bY, kz)
	a = m.M
	bZ = uQ
	goto fZ
f0:
	uU = m.Env.PyObject_SetAttr(m, b1, kD, b0)
	a = m.M
	kF = uU
	goto f1
f2:
	uY = m.Env.PyObject_GetAttr(m, b2, kJ)
	a = m.M
	y = uY
	goto f3
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	a1 = 242
	goto j
gj:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b9 == 0 {
		goto aW
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lt {
		goto aW
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lu
	if lu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aW:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = lv
	ca = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ca == lv {
		goto aX
	}
	lw = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lw {
		goto aX
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = lx
	if lx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aX:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ly
	if az == ly {
		goto aY
	}
	lz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lz {
		goto aY
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lA
	if lA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aY:
	lB = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cb = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = ah
	lC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lC
	if cb == lC {
		goto aZ
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < lD {
		goto aZ
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = lE
	if lE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aZ:
	if x == 0 {
		goto a0
	}
	lF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lF {
		goto a0
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lG
	if lG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a0:
	if w == 0 {
		goto i
	}
	lH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lH {
		goto i
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = lI
	if lI == 0 {
		lO = w
		goto f6
	}
	goto i
gg:
	vc = m.G1
	vd = m.Env.Py_EnterRecursiveCall(m, vc+19140)
	a = m.M
	if vd != 0 {
		o = 0
		goto aV
	}
	ll = m.T0[lk].(func(*base.Module, int32, int32, int32) int32)(m, i, b8, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ll != 0 {
		o = ll
		goto aV
	}
	ve = m.Env.PyErr_Occurred(m)
	a = m.M
	if ve != 0 {
		goto gk
	}
	vf = m.G1
	vg = m.G12
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	m.Env.PyErr_SetString(m, vh, vf+55227)
	a = m.M
gk:
	o = 0
	goto aV
gh:
	vm = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	eS = vm
	goto gi
f9:
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ == 0 {
		goto cP
	}
	vD = m.G11
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	vF = m.Env.PyErr_GivenExceptionMatches(m, lZ, vE)
	a = m.M
	if vF != 0 {
		goto gl
	}
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l3
	f = l3
	g = 246
	goto b
cP:
	l4 = Fn13206(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l4
	if l4 == 0 {
		goto X
	}
	goto gb
gl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cP
gc:
	vK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if vK == 0 {
		l6 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = l6 + 63457
		vL = m.G27
		vM = *(*int32)(unsafe.Add(a, uint32(vL)))
		vN = m.Env.PyErr_Format(m, vM, l6+10998, b+128)
		a = m.M
		f = 0
		g = 247
		goto b
	}
	eX = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eX
	l7 = 0
	if eX == 0 {
		f = l7
		g = 247
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l8 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < l8 {
		eZ = eX
		l9 = eY
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = l8 + 1
	vO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vP = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eZ = vP
	l9 = vO
gm:
	*(*int32)(unsafe.Add(a, uint32(eZ)+16)) = l9
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ma = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ma {
		mb = eZ
		mc = e0
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = ma + 1
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	vR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	mb = vR
	mc = vQ
gn:
	*(*int32)(unsafe.Add(a, uint32(mb)+20)) = mc
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	vS = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	vT = m.G43
	if vS != vT {
		cg = -2147483646
		ch = b + 208 | 4
		goto a1
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	md = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < md {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = md + 1
gp:
	me = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < me {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = me + 1
gq:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e3
	e5 = 3
	e6 = b + 208
	mf = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mf {
		cg = e5
		ch = e6
		goto a1
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = mg
	if mg != 0 {
		cg = e5
		ch = e6
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
	cg = e5
	ch = e6
a1:
	vU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = vU
	vV = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = vV
	vW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = vW
	vX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = vX
	vY = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Q
	if Q == 0 {
		goto gr
	}
	mh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mh {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = mh + 1
gs:
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	aA = m.Env.PyObject_Vectorcall(m, vZ, ch, cg, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aA
	ci = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ci == 0 {
		goto a2
	}
	mi = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mi {
		goto a2
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = mj
	if mj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	mk = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < mk {
		goto cQ
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = ml
	if ml != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mm {
		goto cR
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mn
	if mn != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	mo = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < mo {
		goto cS
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = mp
	if mp != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	if aA != 0 {
		goto gt
	}
gr:
	f = l7
	g = 246
	goto b
gt:
	mq = Fn13379(m, l0, aA, b+252)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mr {
		goto cT
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ms
	if ms != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cT:
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mt
	if mq == 1 {
		goto gu
	}
	if mq != 0 {
		f = mt
		g = 246
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	mw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mw {
		e9 = a3
		goto aC
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mx
	if mx == 0 {
		goto eU
	}
	e9 = a3
	goto aC
gu:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cj == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	mu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mu {
		goto a3
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mv
	if mv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	dd = b
	goto u
eY:
	ck = m.Env.PyObject_GetIter(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ck
	mB = 251
	if ck == 0 {
		d = l1
		e = mB
		goto a
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(v2)+112))
	if mC == 0 {
		d = l1
		e = mB
		goto a
	}
	fa = mC
	mD = -1
	z = ck
	goto e0
e6:
	w6 = m.G4
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	m.Env.PyErr_SetObject(m, w7, mT)
	a = m.M
	d = l1
	e = R
	goto a
ay:
	oo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oo {
		d = l1
		e = R
		goto a
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = op
	if op != 0 {
		d = l1
		e = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d = l1
	e = R
	goto a
fa:
	w4 = m.G4
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	m.Env.PyErr_SetObject(m, w5, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto ay
r:
	mI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mI {
		goto cU
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mJ
	if mJ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cU:
	mK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < mL {
		goto k
	}
	wb = m.G5
	*(*int32)(unsafe.Add(a, uint32(wb))) = mL + 1
	goto k
e1:
	fe = m.T0[fa].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fe
	if fe != 0 {
		mM = fe
		aC = r
		goto e3
	}
	mH = m.Env.PyErr_Occurred(m)
	a = m.M
	if mH == 0 {
		goto r
	}
	v8 = m.G22
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = Fn13226(m, mH, v9)
	a = m.M
	if wa != 0 {
		goto gv
	}
	d = l1
	e = 251
	goto a
cd:
	*(*int32)(unsafe.Add(a, uint32(fd))) = mG + 1
	cl = fd
	goto ce
e2:
	v7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if v7 <= r {
		goto r
	}
	fc = *(*int32)(unsafe.Add(a, uint32(z+16+r<<2)))
	mF = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < mF {
		cl = fc
		goto ce
	}
	mG = mF
	fd = fc
	goto cd
gv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
e4:
	wf = m.Env.PyObject_GetAttr(m, ff, mQ)
	a = m.M
	a4 = wf
	goto e5
e7:
	fg = m.T0[mU].(func(*base.Module, int32, int32, int32) int32)(m, ak, a4, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fg
	if fg == 0 {
		d = l1
		e = R
		goto a
	}
	A = fg
	goto e9
fb:
	cn = m.T0[m1].(func(*base.Module, int32, int32, int32) int32)(m, al, mX, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cn
	if cn == 0 {
		goto ay
	}
	wj = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	m3 = wj
	fh = cn
	goto fd
fe:
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < m4 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = m4 + 1
gw:
	m5 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < m5 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = m5 + 1
gx:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fj
	fl = 1
	fm = b + 208
	m6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < m6 {
		co = fl
		cp = fm
		goto aw
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = m7
	if m7 != 0 {
		co = fl
		cp = fm
		goto aw
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
	co = fl
	cp = fm
	goto aw
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = S
	nj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nj {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = nj + 1
gy:
	fq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < nk {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = nk + 1
gz:
	wp = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	a6 = S
	aD = wp
	B = fq
	goto fi
fj:
	wt = m.Env.PyObject_GetAttr(m, fr, nl)
	a = m.M
	C = wt
	goto fk
fn:
	wY = m.G1
	wZ = m.Env.Py_EnterRecursiveCall(m, wY+19140)
	a = m.M
	if wZ != 0 {
		goto cV
	}
	oi = m.T0[nF].(func(*base.Module, int32, int32, int32) int32)(m, A, nE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if oi != 0 {
		aG = oi
		goto cl
	}
	w0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if w0 != 0 {
		goto cV
	}
	w1 = m.G1
	w2 = m.G12
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	m.Env.PyErr_SetString(m, w3, w1+55227)
	a = m.M
cV:
	aG = 0
	goto cl
f:
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = nJ
	cu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cu == nJ {
		goto a4
	}
	nK = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nK {
		goto a4
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nL
	if nL != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
a4:
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nM
	cv = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cv == nM {
		goto a5
	}
	nN = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nN {
		goto a5
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nO
	if nO != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
a5:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cw == 0 {
		goto a6
	}
	nP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nP {
		goto a6
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nQ
	if nQ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
a6:
	nR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nR
	nS = m.G1
	Fn13203(m, nS+87652, 253, nS+2479)
	a = m.M
	Fn13334(m, l1, b+236, b+248, b+240)
	a = m.M
	wD = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = wD
	wE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = wE
	aE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aE
	cx = m.Env.PyTuple_FromArray(m, b+208, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cx
	if cx == nR {
		goto a7
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	wF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(wF)+64))
	if nT != 0 {
		goto gA
	}
	wG = m.Env.PyObject_Call(m, aF, cx, int32(0))
	a = m.M
	s = wG
cW:
	nV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < nV {
		goto cX
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = nW
	if nW != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(b)+244))
	nX = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < nX {
		goto cY
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = nY
	if nY != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
cY:
	nZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nZ
	if s == nZ {
		goto a7
	}
	wN = m.G31
	if s == wN {
		goto cZ
	}
	wO = m.G30
	if s == wO {
		goto cZ
	}
	wP = m.G5
	if s != wP {
		goto gB
	}
cZ:
	wQ = m.G31
	fu = base.B2i32(s == wQ)
gC:
	n0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < n0 {
		goto c0
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = n1
	if n1 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
c0:
	if fu < 0 {
		goto a7
	}
	if fu != 0 {
		goto gD
	}
	wS = m.Env.PyThreadState_Get(m)
	a = m.M
	wT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	wU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn13227(m, wS, wT, wU, aE)
	a = m.M
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fv
a7:
	wV = *(*int32)(unsafe.Add(a, uint32(b)+228))
	wW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn13335(m, l1, B, wV, wW)
	a = m.M
	d = l1
	e = R
	goto a
fm:
	nG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nG + 37200
	wA = m.G27
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = m.Env.PyErr_Format(m, wB, nG+10998, b+64)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ct == 0 {
		goto f
	}
	nH = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nH {
		goto f
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nI
	if nI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	goto f
gD:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cy == 0 {
		goto a8
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < n2 {
		goto a8
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = n3
	if n3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
a8:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = n4
	cz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cz == n4 {
		goto a9
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < n5 {
		goto a9
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = n6
	if n6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
a9:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = n7
	if aE == n7 {
		goto ba
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < n8 {
		goto ba
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = n9
	if n9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ba:
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cA = *(*int32)(unsafe.Add(a, uint32(oa)))
	wX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(oa))) = wX
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ob
	cB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cA == ob {
		goto bb
	}
	oc = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < oc {
		goto bb
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = od
	if od != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bb:
	if B == 0 {
		goto bc
	}
	oe = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oe {
		goto bc
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = of
	if of != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bc:
	if cB == 0 {
		r = aC
		goto h
	}
	og = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < og {
		r = aC
		goto h
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = oh
	if oh != 0 {
		r = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	r = aC
	goto h
gA:
	wH = m.G1
	wI = m.Env.Py_EnterRecursiveCall(m, wH+19140)
	a = m.M
	if wI != 0 {
		goto c1
	}
	nU = m.T0[nT].(func(*base.Module, int32, int32, int32) int32)(m, aF, cx, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if nU != 0 {
		s = nU
		goto cW
	}
	wJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if wJ != 0 {
		goto c1
	}
	wK = m.G1
	wL = m.G12
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	m.Env.PyErr_SetString(m, wM, wK+55227)
	a = m.M
c1:
	s = 0
	goto cW
gB:
	wR = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	fu = wR
	goto gC
dh:
	fw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < oK {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = oK + 1
gE:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if a7 != 0 {
		goto gF
	}
	fx = 0
c2:
	H = fx
	I = fw
	fy = G
	goto di
gF:
	oL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < oL {
		fx = a7
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = oL + 1
	fx = a7
	goto c2
dk:
	fz = m.Env.PyObject_GetIter(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fz
	oR = 251
	if fz == 0 {
		k = oR
		goto c
	}
	xd = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(xd)+112))
	if oS == 0 {
		k = oR
		goto c
	}
	fA = -1
	cK = oS
	goto br
l:
	oY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < oY {
		goto c3
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = oZ
	if oZ != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
c3:
	o0 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	cL = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = fy
	o1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o1
	if cL == o1 {
		goto bd
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < o2 {
		goto bd
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = o3
	if o3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bd:
	if I == 0 {
		goto be
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < o4 {
		goto be
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = o5
	if o5 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	if H == 0 {
		goto bf
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < o6 {
		goto bf
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = o7
	if o7 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bf:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cN == 0 {
		goto c4
	}
	xk = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	if xk == aH {
		goto c4
	}
	xl = m.Env.PyException_SetTraceback(m, cN, aH)
	a = m.M
c4:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = cN
	if cO == 0 {
		goto bg
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < o8 {
		goto bg
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = o9
	if o9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bg:
	if cM == 0 {
		goto bh
	}
	pa = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < pa {
		goto bh
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = pb
	if pb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bh:
	if aH == 0 {
		d = j
		e = g
		goto a
	}
	pc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pc {
		d = j
		e = g
		goto a
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pd
	if pd != 0 {
		d = j
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	d = j
	e = g
	goto a
dl:
	fF = m.T0[cK].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fF
	if fF != 0 {
		pe = fF
		am = p
		goto dn
	}
	oX = m.Env.PyErr_Occurred(m)
	a = m.M
	if oX == 0 {
		goto l
	}
	xh = m.G22
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	xj = Fn13226(m, oX, xi)
	a = m.M
	if xj != 0 {
		goto gG
	}
	k = 251
	goto c
bs:
	*(*int32)(unsafe.Add(a, uint32(fD))) = oW + 1
	fE = fD
	goto bt
dm:
	if oT <= p {
		goto l
	}
	fC = *(*int32)(unsafe.Add(a, uint32(T+p<<2+16)))
	oV = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < oV {
		fE = fC
		goto bt
	}
	fD = fC
	oW = oV
	goto bs
gG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
do:
	xp = m.Env.PyObject_GetAttr(m, fG, ph)
	a = m.M
	D = xp
	goto dp
c5:
	m.Env.X_Py_Dealloc(m, qO)
	a = m.M
	p = am
	goto e
dq:
	xW = m.G4
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	m.Env.PyErr_SetObject(m, xX, pk)
	a = m.M
	k = t
	goto c
dr:
	pn = m.T0[pl].(func(*base.Module, int32, int32, int32) int32)(m, an, D, pj)
	a = m.M
	if pn == 0 {
		k = t
		goto c
	}
	h = pn
	goto bu
J:
	qd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qd {
		k = t
		goto c
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qe
	if qe != 0 {
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = t
	goto c
ds:
	xU = m.G4
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	m.Env.PyErr_SetObject(m, xV, pq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	goto J
dt:
	cQ = m.T0[ps].(func(*base.Module, int32, int32, int32) int32)(m, ao, D, pp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cQ
	if cQ == 0 {
		goto J
	}
	xt = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	fH = cQ
	pu = xt
	goto dv
dw:
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	pv = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < pv {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = pv + 1
gH:
	pw = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < pw {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = pw + 1
gI:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fJ
	fL = 1
	fM = b + 192
	px = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < px {
		cR = fL
		cS = fM
		goto H
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = py
	if py != 0 {
		cR = fL
		cS = fM
		goto H
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
	cR = fL
	cS = fM
	goto H
dz:
	pK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < pK {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = pK + 1
gJ:
	fQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	pL = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < pL {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = pL + 1
gK:
	xA = m.Env.PyException_GetTraceback(m, ap)
	a = m.M
	aq = ap
	l = xA
	n = fQ
	goto dA
dB:
	xE = m.Env.PyObject_GetAttr(m, fR, pM)
	a = m.M
	aI = xE
	goto dC
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pP
	xI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = xI
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[209])))
	pR = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, xK, b+192, int32(-2147483646), pR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a9
	cV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cV == pR {
		goto bi
	}
	pS = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < pS {
		goto bi
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = pT
	if pT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(b)+244))
	pU = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < pU {
		goto c6
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = pV
	if pV != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
c6:
	pW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pW
	if a9 == pW {
		goto by
	}
	pX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pX {
		goto c7
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pY
	if pY != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
c7:
	pZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = pZ
	if n == pZ {
		goto bj
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p0 {
		goto bj
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = p1
	if p1 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bj:
	if aq == 0 {
		goto bk
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < p2 {
		goto bk
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = p3
	if p3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bk:
	if l == 0 {
		goto bl
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p4 {
		goto bl
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = p5
	if p5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bl:
	xL = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[206])))
	xM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(xM)+64))
	if p7 != 0 {
		goto gL
	}
	xN = m.Env.PyObject_Call(m, h, p6, int32(0))
	a = m.M
	aJ = xN
c8:
	p9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p9 {
		goto c9
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qa
	if qa != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c9:
	if aJ == 0 {
		k = t
		goto c
	}
	qb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qb {
		p = am
		goto e
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qc
	if qc != 0 {
		p = am
		goto e
	}
	qO = aJ
	goto c5
gL:
	xO = m.G1
	xP = m.Env.Py_EnterRecursiveCall(m, xO+19140)
	a = m.M
	if xP != 0 {
		goto da
	}
	p8 = m.T0[p7].(func(*base.Module, int32, int32, int32) int32)(m, h, p6, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if p8 != 0 {
		aJ = p8
		goto c8
	}
	xQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if xQ != 0 {
		goto da
	}
	xR = m.G1
	xS = m.G12
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	m.Env.PyErr_SetString(m, xT, xR+55227)
	a = m.M
da:
	aJ = 0
	goto c8
dF:
	x2 = m.G1
	x3 = m.Env.Py_EnterRecursiveCall(m, x2+19140)
	a = m.M
	if x3 != 0 {
		goto db
	}
	qq = m.T0[qp].(func(*base.Module, int32, int32, int32) int32)(m, h, cZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if qq != 0 {
		u = qq
		goto bz
	}
	x4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if x4 != 0 {
		goto db
	}
	x5 = m.G1
	x6 = m.G12
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	m.Env.PyErr_SetString(m, x7, x5+55227)
	a = m.M
db:
	u = 0
	goto bz
dG:
	yc = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	fU = yc
	goto dH
dI:
	if aK == 0 {
		goto bm
	}
	qy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < qy {
		goto bm
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qz
	if qz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bm:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = qA
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c0 == qA {
		goto bn
	}
	qB = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < qB {
		goto bn
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = qC
	if qC != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bn:
	qD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = qD
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c1 == qD {
		goto bo
	}
	qE = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qE {
		goto bo
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qF
	if qF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bo:
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(j)+92))
	c2 = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = aq
	if c2 == qG {
		goto bp
	}
	qI = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < qI {
		goto bp
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = qJ
	if qJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bp:
	if n == 0 {
		goto bq
	}
	qK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qK {
		goto bq
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qL
	if qL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bq:
	if l == 0 {
		p = am
		goto e
	}
	qM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < qM {
		p = am
		goto e
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = qN
	if qN != 0 {
		p = am
		goto e
	}
	qO = l
	goto c5
}
