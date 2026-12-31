//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p33"
	"unsafe"
)

func Fn292(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+98537)
	return b
}
func Fn1145(m *base.Module, l0 int32) int32 {
	a := m.M
	var oD, b, fu, fv, fw, oE, dD, oF, bw, fx, fy, oG, oH, oI, fz, dE int32
	var aw, oJ, oK, cB, cC, fA, fB, fC, fD, bx, bg, fE, fF, fG, c, fH int32
	var fI, fJ, fK, fL, dF, ax, aS, cD, f, r, y, z, oL, oM, oN, oO int32
	var fM, fN, cE, fO, ah, oP, dG, aT, oQ, fP, dH, fQ, dI, fR, oR, ay int32
	var n, s, fS, fT, oS, dJ, oT, by, fU, fV, oU, oV, oW, fW, dK, fX int32
	var fY, az, oX, oY, cF, cG, fZ, f0, f1, f2, bz, bh, f3, f4, t, f5 int32
	var f6, f7, f8, bA, cH, f9, oZ, o0, ga, gb, cI, gc, o1, gd, dL, ge int32
	var gf, bB, o2, o3, o4, o5, dM, gg, gh, o6, o7, o8, bC, gi, dN, gj int32
	var dO, gk, gl, D, gm, gn, dP, o9, dQ, bi, gp, gq, gr, gs, gt, pa int32
	var gu, gv, pb, pc, pd, pe, pf, gw, gx, A, gy, gz, bD, gA, gB, pg int32
	var ph, gC, cJ, gD, pi, gE, pj, pk, pl, dR, cK, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, bE, B, U, aA, u, cL, gO, gP, cM, gQ, gR, cN int32
	var gS, gT, gU, gV, aB, dS, gW, bj, gX, bk, gY, ai, j, gZ, pm, dT int32
	var pn, bF, g0, g1, po, pp, pq, g2, aj, pr, g3, ps, g4, pt, pu, o int32
	var g5, g6, pv, pw, px, py, g7, pz, g8, dU, g9, dV, dW, ha, hb, dX int32
	var hc, pA, bG, hd, dY, dZ, he, pB, hf, d0, bl, pC, pD, pE, cO, d1 int32
	var hg, d2, hh, pF, hi, d3, hj, pG, hk, bH, d4, pH, cP, hl, hm, pI int32
	var pJ, cQ, hn, ho, hp, hq, hr, hs, bI, ht, pK, hu, pL, hv, hw, pM int32
	var bJ, d5, aU, hx, pN, d6, pO, bK, hy, hz, pP, pQ, pR, pS, pT, hA int32
	var aV, hB, hC, pU, hD, hE, hF, hG, hH, pV, hI, pW, d7, pX, bL, hJ int32
	var hK, pY, pZ, p0, p1, p2, hL, ak, p3, p4, d8, d9, hM, hN, hO, hP int32
	var hQ, bm, bM, hR, h, hS, hT, hU, hV, p5, cR, aC, hW, p6, p7, hX int32
	var hY, cS, hZ, p8, h0, ea, h1, h2, bN, p9, qa, qb, qc, qd, eb, qe int32
	var h3, h4, qf, qg, qh, qi, cT, h5, ec, h6, h7, ed, h8, bO, bP, h9 int32
	var ia, qj, E, bQ, bR, bS, bT, ee, ib, ic, qk, ef, aD, bU, id, ql int32
	var qm, qn, ie, ig, ih, ii, ij, aW, aX, qo, ik, qp, il, qq, im, in int32
	var k, d, qr, qs, qt, qu, io, ip, iq, qv, qw, ir, cU, is, qx, it int32
	var qy, qz, qA, eg, cV, iu, iv, iw, eh, ix, iy, ei, iz, iA, ej, iB int32
	var iC, iD, cW, iE, iF, iG, iH, iI, iJ, iK, bn, iL, p, iM, qB, iN int32
	var qC, qD, qE, qF, bV, ek, iO, iP, qG, iQ, qH, qI, qJ, qK, qL, iR int32
	var qM, iS, qN, bW, iT, qO, iU, cX, iV, iW, qP, qQ, qR, iX, cY, iY int32
	var qS, iZ, qT, qU, qV, el, cZ, i0, i1, qW, i2, qX, i3, qY, qZ, v int32
	var bX, i4, q0, em, q1, bY, i5, i6, q2, q3, q4, i7, al, q5, i8, q6 int32
	var i9, q7, q8, am, ja, jb, q9, ra, en, eo, jc, jd, je, jf, bZ, bo int32
	var jg, jh, rb, rc, V, ji, jj, jk, jl, rd, re, jm, c0, jn, rf, jo int32
	var rg, rh, ri, jp, c1, jq, jr, js, jt, ju, jv, jw, jx, jy, rj, ep int32
	var rk, b0, jz, jA, rl, rm, rn, jB, an, ro, rp, eq, er, jC, jD, jE int32
	var jF, bp, b1, jG, jH, w, jI, jJ, jK, jL, F, b2, jM, rq, rr, jN int32
	var jO, c2, jP, rs, jQ, es, jR, jS, b3, rt, ru, rv, rw, et, jT, jU int32
	var rx, ry, rz, c3, jV, eu, jW, ev, jX, jY, b4, b5, jZ, j0, G, c4 int32
	var ew, j1, j2, rA, ex, aE, b6, j3, rB, rC, j4, j5, j6, j7, j8, H int32
	var g, j9, ka, kb, kc, rD, rE, rF, rG, kd, ke, kf, ey, aF, kg, rH int32
	var kh, ki, kj, rI, rJ, rK, rL, rM, kk, rN, rO, rP, kl, km, rQ, rR int32
	var kn, c5, ko, rS, kp, rT, rU, rV, ez, c6, kq, kr, rW, ks, rX, kt int32
	var rY, rZ, L, ku, r0, eA, r1, b7, kv, kw, r2, r3, r4, kx, ao, r5 int32
	var ky, r6, kz, r7, r8, N, kA, kB, kC, r9, bq, kD, sa, sb, aG, kE int32
	var kF, kG, kH, sc, sd, kI, se, sf, sg, sh, si, sj, eB, eC, kJ, kK int32
	var kL, kM, br, kN, kO, b8, bs, kP, kQ, kR, kS, kT, kU, eD, sk, kV int32
	var kW, kX, kY, kZ, k0, k1, k2, aH, aI, c7, k3, k4, k5, c8, k6, k7 int32
	var k8, c9, k9, la, lb, da, lc, ld, le, lf, lg, lh, li, eE, db, dc int32
	var dd, de, lj, lk, ll, lm, eF, eG, eH, eI, ln, lo, lp, eJ, sl, lq int32
	var lr, sm, sn, so, ls, lt, lu, lv, lw, lx, eK, eL, eM, eN, eO, eP int32
	var ly, sp, lz, df, dg, eQ, eR, eS, lA, lB, lC, lD, lE, b9, ca, cb int32
	var cc, cd, ce, lF, lG, lH, sq, eT, sr, eU, lI, lJ, ss, st, su, eV int32
	var sv, lK, lL, eW, cf, cg, ch, dh, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, lM, di, lN, lO, lP, lQ, lR, lS int32
	var lT, lU, lV, l, C, I, sw, sx, sy, sz, lW, lX, lY, dj, q, lZ int32
	var l1, sA, l2, sB, sC, sD, sE, ci, eX, l3, l4, sF, l5, sG, sH, sI int32
	var sJ, sK, l6, sL, l7, sM, cj, l8, sN, l9, ck, ma, mb, mc, e, md int32
	var me, mf, mg, mh, mi, sO, mj, sP, sQ, mk, eY, ml, mm, sR, eZ, sS int32
	var cl, mn, mo, sT, sU, sV, mp, e0, aJ, sW, sX, dk, dl, mq, mr, ms int32
	var mt, mu, cm, bt, mv, x, mw, mx, my, mz, cn, aK, mA, sY, sZ, mB int32
	var mC, dm, mD, s0, mE, e1, mF, mG, co, s1, s2, s3, s4, e2, mH, mI int32
	var s5, s6, s7, cp, mJ, e3, mK, e4, mL, mM, J, mN, mO, e5, s8, e6 int32
	var bu, mP, mQ, mR, mS, mT, s9, mU, mV, ta, tb, tc, mW, td, te, e7 int32
	var mX, mY, K, mZ, m0, be, m1, m2, m3, tf, tg, cq, m4, m5, aL, m6 int32
	var m7, th, m8, ti, m9, tj, tk, e8, na, nb, tl, e9, tm, cr, nc, nd int32
	var tn, to, tp, ne, ap, tq, nf, tr, ng, ts, tt, O, fa, nh, ni, tu int32
	var bv, nj, tv, tw, aM, nk, nl, nm, fb, nn, tx, ty, no, tz, tA, tB int32
	var tC, np, tD, tE, dn, fc, nq, nr, ns, nt, nu, nv, cs, nw, tF, do int32
	var nx, ny, nz, nA, nB, nC, aq, W, tG, tH, nD, dp, nE, tI, nF, tJ int32
	var tK, tL, fd, dq, nG, nH, nI, nJ, nK, nL, ct, X, Y, dr, ds, dt int32
	var du, fe, ff, fg, fh, fi, fj, fk, i, Z, aa, tM, tN, tO, tP, nM int32
	var nN, nO, nP, tQ, fl, tR, cu, nQ, nR, tS, tT, tU, nS, fm, bf, tV int32
	var nT, tW, nU, tX, tY, nV, fn, tZ, t0, t1, t2, nW, fo, fp, ar, nX int32
	var nY, t3, t4, nZ, dv, n0, t5, n1, t6, t7, t8, fq, dw, n2, n3, n4 int32
	var n5, n6, n7, n8, n9, t9, ua, ub, uc, ud, oa, ue, uf, fr, ob, oc int32
	var fs, ab, ac, ad, ae, af, dx, as, P, at, Q, ag, R, aN, S, T int32
	var au, av, dy, od, oe, dz, of, og, dA, oh, oi, oj, ok, ol, om, on int32
	var oo, op, oq, or, os, ot, ft, ug, cv, cw, cx, dB, dC, cy, cz, ou int32
	var aO, cA, aP, aQ, aR, ov, ow, ox, oy, oz, oA, oB, oC int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o5, o8, pd, pJ, qc, qh, rw, rz, rM, sh, so, su, s4, s7, tc, tC
	_ = ud
	oD = m.G0
	b = oD - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fu {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fu + 1
cH:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fv
	fw = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[0])))
	dD = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[1])))
	oF = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, oE, dD, oF)
	a = m.M
	if bw == fv {
		goto cI
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fx {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fx + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bw
	aw = bw
cK:
	oJ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	oK = m.G32
	if oJ == oK {
		goto cL
	}
	bx = aw
	bg = 0
	fE = b + 268
	fF = -2147483648
cM:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bg
	c = Fn772(m, bx, fE, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	if bg == fG {
		goto I
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fH {
		goto I
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fI
	if fI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
I:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fK {
		goto aO
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fL
	if fL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	if c != 0 {
		goto cN
	}
	dF = fJ
aP:
	ax = 0
	as = l0
	P = ax
	at = ax
	Q = dF
	ag = ax
	R = ax
	aN = 2648
	S = ax
	T = ax
	au = ax
	av = ax
c:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dy == 0 {
		goto J
	}
	od = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < od {
		goto J
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = oe
	if oe != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
J:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dz == 0 {
		goto K
	}
	of = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < of {
		goto K
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = og
	if og != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
K:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dA == 0 {
		goto L
	}
	oh = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < oh {
		goto L
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = oi
	if oi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
L:
	if P == 0 {
		goto M
	}
	oj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < oj {
		goto M
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ok
	if ok != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	if R == 0 {
		goto N
	}
	ol = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ol {
		goto N
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = om
	if om != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	if T == 0 {
		goto O
	}
	on = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < on {
		goto O
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = oo
	if oo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	if S == 0 {
		goto P
	}
	op = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < op {
		goto P
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = oq
	if oq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if Q == 0 {
		goto Q
	}
	or = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < or {
		goto Q
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = os
	if os != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	ot = m.G1
	Fn780(m, ot+19315, aN, ot+2244)
	a = m.M
	ft = 0
	if ag == ft {
		aO = as
		cA = ft
		aP = at
		aQ = au
		aR = av
		goto r
	}
	ug = *(*int32)(unsafe.Add(a, uint32(ag)))
	cv = as
	cw = ft
	cx = at
	dB = ag
	dC = ug
	cy = au
	cz = av
aQ:
	if 1073741823 < dC {
		aO = cv
		cA = cw
		aP = cx
		aQ = cy
		aR = cz
		goto r
	}
	ou = dC + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ou
	if ou != 0 {
		aO = cv
		cA = cw
		aP = cx
		aQ = cy
		aR = cz
		goto r
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	aO = cv
	cA = cw
	aP = cx
	aQ = cy
	aR = cz
r:
	if aR == 0 {
		goto R
	}
	ov = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ov {
		goto R
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ow
	if ow != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
R:
	if aQ == 0 {
		goto S
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ox {
		goto S
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oy
	if oy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
S:
	if aP == 0 {
		goto T
	}
	oz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oz {
		goto T
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = oA
	if oA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
T:
	if aO == 0 {
		goto U
	}
	oB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < oB {
		goto U
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = oC
	if oC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	m.G0 = b + 272
	return cA
cN:
	aS = b + 268
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cD
	f = l0
	r = cD
	y = cD
	z = cD
aR:
	oL = m.G26
	if f == oL {
		goto aS
	}
	oM = m.G14
	if f == oM {
		goto aS
	}
	oN = m.G5
	if f != oN {
		goto cO
	}
aS:
	oO = m.G26
	fO = base.B2i32(f == oO)
cP:
	if fO == 0 {
		goto cQ
	}
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	dG = oP
cR:
	aT = *(*int32)(unsafe.Add(a, uint32(dG)))
	if aT == 0 {
		goto cS
	}
	oQ = m.G5
	if aT != oQ {
		goto cT
	}
cS:
	fP = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if fP != 0 {
		dG = fP
		goto cR
	}
	dH = 0
	ay = dH
	n = dH
	s = dH
cU:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fS
	fT = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[0])))
	dJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[2])))
	oT = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, oS, dJ, oT)
	a = m.M
	if by == fS {
		goto cV
	}
	fU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fU {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fU + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = by
	az = by
cX:
	oX = *(*int32)(unsafe.Add(a, uint32(az)+4))
	oY = m.G32
	if oX == oY {
		goto cY
	}
	bz = az
	bh = 0
	f3 = -2147483647
	f4 = aS
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bh
	t = Fn772(m, bz, f4, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = t
	if bh == 0 {
		goto V
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f5 {
		goto V
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f6
	if f6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f7 {
		goto aT
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f8
	if f8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aT:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bA
	cH = 2651
	if t == bA {
		bE = bA
		goto h
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	oZ = m.G13
	if f9 == oZ {
		goto c0
	}
	o0 = m.G11
	if f9 != o0 {
		goto c1
	}
	ga = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ga != 2 {
		bB = ga
		goto aU
	}
	gb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gc {
		gd = gb
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gc + 1
	o1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gd = o1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cI
	dL = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ge {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = ge + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dL
	dO = cI
aV:
	gk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gk {
		goto aW
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gl
	if gl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	A = dO
W:
	if y == 0 {
		goto X
	}
	gy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gy {
		goto X
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gz
	if gz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	gA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gA {
		goto aX
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gB
	if gB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	pg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ph = m.G11
	if pg != ph {
		goto c4
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gC <= cJ {
		goto aY
	}
	if cJ <= gC>>1 {
		goto aY
	}
	gD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gD {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gD + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cJ + 1
	pi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(pi+cJ<<2))) = A
s:
	if n == 0 {
		goto Y
	}
	gH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gH {
		goto Y
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gI
	if gI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if ay == 0 {
		goto Z
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gJ {
		goto Z
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gK
	if gK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Z:
	if s == 0 {
		l = bD
		C = r
		I = A
		goto e
	}
	gL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gL {
		l = bD
		C = r
		I = A
		goto e
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gM
	if gM != 0 {
		l = bD
		C = r
		I = A
		goto e
	}
	lT = bD
	lU = r
	lV = A
c6:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = lT
	C = lU
	I = lV
e:
	sw = m.G26
	if l == sw {
		goto aZ
	}
	sx = m.G14
	if l == sx {
		goto aZ
	}
	sy = m.G5
	if l != sy {
		goto c7
	}
aZ:
	sz = m.G26
	lY = base.B2i32(l == sz)
c8:
	if lY == 0 {
		goto a0
	}
	dj = 0
	q = Fn948(m, l, dj, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = q
	lZ = 2672
	if q == dj {
		ds = dj
		dt = lZ
		goto aa
	}
	l1 = 0
	sA = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[3])))
	if q == l2 {
		ck = l1
		goto t
	}
	sB = m.G5
	if q != sB {
		goto c9
	}
	ck = 1
t:
	ma = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ma {
		goto a1
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mb
	if mb != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a1:
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mc
	if ck == mc {
		goto a0
	}
	e = Fn948(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	if e != 0 {
		goto da
	}
	ds = 0
	dt = 2675
aa:
	du = 0
	fe = du
	ff = z
	fg = ds
	fh = du
	fi = dt
	fj = du
	fk = du
a2:
	as = l
	P = fe
	at = ff
	Q = fg
	ag = c
	R = fh
	aN = fi
	S = fj
	T = fk
	au = C
	av = I
	goto c
cI:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto a3
	}
	oG = m.G20
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = m.Env.PyErr_GivenExceptionMatches(m, fy, oH)
	a = m.M
	if oI != 0 {
		goto db
	}
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fz
	dF = fz
	goto aP
a3:
	dE = Fn783(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dE
	if dE != 0 {
		aw = dE
		goto cK
	}
	dF = 0
	goto aP
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cL:
	cB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fA {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fA + 1
dc:
	fB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fB {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fB + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cC
	fC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fC {
		goto a4
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fD
	if fD != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a4:
	bx = cC
	bg = cB
	fE = b + 264
	fF = 1
	goto cM
a:
	dx = 0
	as = ab
	P = dx
	at = ac
	Q = ad
	ag = c
	R = dx
	aN = ae
	S = dx
	T = dx
	au = C
	av = af
	goto c
de:
	ab = i
	ac = Z
	ad = fs
	ae = 2683
	af = aa
	goto a
cO:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fM <= fN {
		fO = fN
		goto cP
	}
	cE = 0
	as = f
	P = cE
	at = z
	Q = fM
	ag = c
	R = cE
	aN = 2649
	S = cE
	T = cE
	au = r
	av = y
	goto c
d:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cL == 0 {
		goto ab
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gO {
		goto ab
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gP
	if gP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ab:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cM == 0 {
		goto ac
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gQ {
		goto ac
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = gR
	if gR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ac:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cN == 0 {
		goto ad
	}
	gS = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gS {
		goto ad
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = gT
	if gT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ad:
	if U == 0 {
		goto ae
	}
	gU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gU {
		goto ae
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gV
	if gV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aB
	if aB != 0 {
		goto df
	}
	gW = 0
	ai = gW
	j = gW
af:
	gZ = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[0])))
	dT = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[4])))
	pn = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, pm, dT, pn)
	a = m.M
	if bF == 0 {
		goto dg
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g0 {
		aj = bF
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = g0 + 1
	aj = bF
a5:
	pr = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[5])))
	ps = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if g4 == 0 {
		goto dh
	}
	pt = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, aj, g3)
	a = m.M
	o = pt
di:
	if o != 0 {
		goto dj
	}
	bQ = aj
	bR = 0
	bS = 2653
	bT = r
u:
	ee = 0
	aY = bQ
	aZ = bR
	a0 = ee
	a1 = bS
	a2 = ee
	a3 = ee
	a4 = bT
f:
	a5 = B
	a6 = aY
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
	bb = a3
	bc = a4
	bd = u
g:
	lM = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	di = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = ay
	if di == 0 {
		goto ag
	}
	lN = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lN {
		goto ag
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lO
	if lO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ag:
	if n == 0 {
		goto ah
	}
	lP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lP {
		goto ah
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lQ
	if lQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	if s == 0 {
		goto ai
	}
	lR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lR {
		goto ai
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lS
	if lS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	as = a5
	P = a6
	at = z
	Q = a7
	ag = c
	R = a8
	aN = a9
	S = ba
	T = bb
	au = bc
	av = bd
	goto c
cQ:
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if fX <= 1073741823 {
		goto dk
	}
	aO = f
	cA = c
	aP = z
	aQ = r
	aR = y
	goto r
cT:
	fQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fQ {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fQ + 1
dl:
	dI = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < fR {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = fR + 1
dm:
	oR = m.Env.PyException_GetTraceback(m, aT)
	a = m.M
	ay = aT
	n = dI
	s = oR
	goto cU
cV:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto a6
	}
	oU = m.G20
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, fV, oV)
	a = m.M
	if oW != 0 {
		goto dn
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fW
	B = f
	U = fW
	aA = 2651
	u = y
	goto d
a6:
	dK = Fn783(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dK
	if dK != 0 {
		az = dK
		goto cX
	}
	B = f
	U = 0
	aA = 2651
	u = y
	goto d
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
dk:
	fY = fX + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fY
	cv = f
	cw = c
	cx = z
	dB = c
	dC = fY
	cy = r
	cz = y
	goto aQ
cY:
	cF = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fZ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fZ + 1
do:
	f0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < f0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = f0 + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cG
	f1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f1 {
		goto a7
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f2
	if f2 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a7:
	bz = cG
	bh = cF
	f3 = 2
	f4 = b + 264
	goto cZ
h:
	B = f
	U = bE
	aA = cH
	u = y
	goto d
c1:
	D = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if D == 0 {
		bE = bA
		goto h
	}
	gm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gm {
		goto a8
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gn
	if gn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a8:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dP
	o9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(o9)+112))
	bi = m.T0[dQ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bi
	if bi == dP {
		gq = dP
		goto dq
	}
	gp = m.T0[dQ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gp
	if gp != 0 {
		goto dr
	}
	gq = 1
dq:
	gr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gr {
		goto a9
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gs
	if gs != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a9:
	gt = 0
	pa = Fn1035(m)
	a = m.M
	if pa != 0 {
		bE = gt
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gq
	gu = m.G1
	if bi != 0 {
		goto ds
	}
	gv = 29282
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gu + gv
	pb = m.G34
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = m.Env.PyErr_Format(m, pc, gu+56102, b+240)
	a = m.M
	B = f
	U = gt
	aA = cH
	u = y
	goto d
du:
	bC = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bC
	gi = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gi {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gi + 1
dv:
	dN = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dN
	gj = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < gj {
		dO = bC
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = gj + 1
	dO = bC
	goto aV
aU:
	if bB < 3 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	o2 = m.G1
	o3 = m.G34
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = m.Env.PyErr_Format(m, o4, o2+107363, b+208)
	a = m.M
	B = f
	U = bA
	aA = cH
	u = y
	goto d
c0:
	gf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if gf == 2 {
		goto du
	}
	bB = gf
	goto aU
dw:
	dM = 0
	if bB < dM {
		bE = dM
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bB
	gg = m.G1
	if bB == 1 {
		goto dx
	}
	gh = 29282
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gg + gh
	o6 = m.G34
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = m.Env.PyErr_Format(m, o7, gg+56102, b+224)
	a = m.M
	bE = dM
	goto h
dx:
	gh = 107899
	goto dy
dr:
	pe = m.T0[dQ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	pf = Fn1038(m, pe, 2)
	a = m.M
	if 0 <= pf {
		goto dz
	}
	B = f
	U = D
	aA = cH
	u = y
	goto d
ds:
	gv = 107899
	goto dt
dz:
	gw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gw {
		A = bi
		goto W
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gx
	if gx != 0 {
		A = bi
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	A = bi
	goto W
ba:
	B = bD
	U = gN
	aA = 2652
	u = A
	goto d
c4:
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	dR = 0
	cK = m.Env.PyObject_VectorcallMethod(m, pl, b+264, int32(-2147483646), dR)
	a = m.M
	if cK == dR {
		gN = dR
		goto ba
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gF {
		goto s
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gG
	if gG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	goto s
aY:
	gE = 0
	pj = m.Env.PyList_Append(m, c, A)
	a = m.M
	if gE <= pj {
		goto s
	}
	gN = gE
	goto ba
df:
	bj = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bj
	gX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gX {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gX + 1
dA:
	bk = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bk
	if bk == 0 {
		ai = 0
		j = bj
		goto af
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gY {
		ai = bk
		j = bj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gY + 1
	ai = bk
	j = bj
	goto af
i:
	dh = 0
	aY = dh
	aZ = cf
	a0 = dh
	a1 = cg
	a2 = dh
	a3 = dh
	a4 = ch
	goto f
bb:
	cf = 0
	cg = 2653
	ch = r
	goto i
dg:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto dB
	}
	po = m.G20
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_GivenExceptionMatches(m, g1, pp)
	a = m.M
	if pq == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	g2 = Fn783(m, dT)
	a = m.M
	if g2 == 0 {
		goto bb
	}
	aj = g2
	goto a5
dh:
	pu = m.Env.PyObject_GetAttr(m, aj, g3)
	a = m.M
	o = pu
	goto di
bc:
	eW = 0
	aY = eW
	aZ = bJ
	a0 = aU
	a1 = d5
	a2 = eW
	a3 = eW
	a4 = lL
	goto f
bd:
	cf = 0
	cg = 2656
	ch = lK
	goto i
be:
	lG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lG {
		goto bf
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lH
	if lH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bf:
	sq = m.G5
	eT = 0
	sr = Fn1035(m)
	a = m.M
	if sr == eT {
		goto dC
	}
	eU = 0
	aY = eU
	aZ = eT
	a0 = eU
	a1 = aC
	a2 = eU
	a3 = aD
	a4 = sq
	goto f
v:
	qr = m.G26
	if k == qr {
		goto bg
	}
	qs = m.G14
	if k == qs {
		goto bg
	}
	qt = m.G5
	if k != qt {
		goto dD
	}
bg:
	qu = m.G26
	iq = base.B2i32(k == qu)
dE:
	if iq != 0 {
		goto dF
	}
	qv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qw = m.G11
	if qv != qw {
		goto dG
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ir <= cU {
		goto bh
	}
	if cU <= ir>>1 {
		goto bh
	}
	is = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < is {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = is + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cU + 1
	qx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qx+cU<<2))) = d
w:
	iw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iw {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iw + 1
dI:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ix = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ix {
		goto bi
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = iy
	if iy != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(b)+256))
	iz = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < iz {
		goto bj
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = iA
	if iA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(b)+252))
	iB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < iB {
		goto bk
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = iC
	if iC != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bk:
	iD = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	cW = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = ay
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = iE
	if cW == iE {
		goto aj
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < iF {
		goto aj
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = iG
	if iG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aj:
	if n == 0 {
		goto ak
	}
	iH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iH {
		goto ak
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iI
	if iI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	if s == 0 {
		goto al
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iJ {
		goto al
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iK
	if iK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	sp = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = k
	cw = c
	cx = z
	dB = c
	dC = sp
	cy = d
	cz = u
	goto aQ
j:
	qo = m.G5
	ik = *(*int32)(unsafe.Add(a, uint32(qo)))
	if 1073741823 < ik {
		goto bl
	}
	qp = m.G5
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(qp))) = il
	if il != 0 {
		goto bl
	}
	qq = m.G5
	m.Env.X_Py_Dealloc(m, qq)
	a = m.M
bl:
	im = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < im {
		k = aW
		d = aX
		goto v
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = in
	if in != 0 {
		k = aW
		d = aX
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = aW
	d = aX
	goto v
bm:
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
	aW = ii
	aX = ij
	goto j
dJ:
	ib = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ib {
		goto bn
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ic
	if ic != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bn:
	qk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(qk)+112))
	aD = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if aD != 0 {
		goto dK
	}
	lF = 0
	goto be
dj:
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g5 {
		goto bo
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g6
	if g6 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bo:
	if j == o {
		cP = 1
		goto am
	}
	pv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if -1 < pw {
		goto an
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if px&64 == 0 {
		goto an
	}
	py = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(py)+84))
	if -1 < g7 {
		goto bp
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if pz&64 == 0 {
		goto bp
	}
	g8 = 1
	if j == o {
		bG = g8
		goto k
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if dU == 0 {
		goto dL
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if 1 <= g9 {
		goto dM
	}
	hd = 0
dN:
	cP = hd
am:
	hl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hl {
		goto bq
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hm
	if hm != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bq:
	if aB == 0 {
		goto br
	}
	pI = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if pI == ai {
		goto br
	}
	pJ = m.Env.PyException_SetTraceback(m, aB, ai)
	a = m.M
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = aB
	if cQ == 0 {
		goto ao
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hn {
		goto ao
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ho
	if ho != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ao:
	if j == 0 {
		goto ap
	}
	hp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hp {
		goto ap
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hq
	if hq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	if ai == 0 {
		goto aq
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hr {
		goto aq
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hs
	if hs != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bI
	if cP == bI {
		cf = bI
		cg = aA
		ch = r
		goto i
	}
	ht = m.G1
	Fn780(m, ht+19315, aA, ht+2244)
	a = m.M
	Fn941(m, ah, b+256, b+252, b+260)
	a = m.M
	pK = m.G5
	hu = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < hu {
		goto dO
	}
	pL = m.G5
	*(*int32)(unsafe.Add(a, uint32(pL))) = hu + 1
dO:
	if r == 0 {
		goto ar
	}
	hv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hv {
		goto ar
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hw
	if hw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ar:
	pM = m.G5
	bJ = 0
	d5 = 2655
	aU = Fn948(m, B, bJ, bJ)
	a = m.M
	if aU == bJ {
		cf = bJ
		cg = d5
		ch = pM
		goto i
	}
	hx = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[0])))
	d6 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[7])))
	pO = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, pN, d6, pO)
	a = m.M
	if bK == 0 {
		goto dP
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hy {
		aV = bK
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = hy + 1
	aV = bK
bs:
	hB = 0
	hC = m.Env.PySequence_Contains(m, aV, aU)
	a = m.M
	pU = m.G5
	if hB <= hC {
		goto dQ
	}
	hD = 0
	aY = aV
	aZ = hB
	a0 = aU
	a1 = d5
	a2 = hD
	a3 = hD
	a4 = pU
	goto f
an:
	pH = m.Env.PyErr_GivenExceptionMatches(m, j, o)
	a = m.M
	cP = pH
	goto am
bp:
	if g7&67108864 == 0 {
		goto an
	}
	dY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= dY {
		goto dR
	}
	d4 = 0
bt:
	cP = d4
	goto am
k:
	hd = bG
	goto dN
dL:
	dX = j
dS:
	if dX == 0 {
		goto dT
	}
	hc = *(*int32)(unsafe.Add(a, uint32(dX)+128))
	if hc != o {
		dX = hc
		goto dS
	}
	bG = g8
	goto k
dM:
	dV = dU + 16
	dW = g9 + -1
dU:
	ha = *(*int32)(unsafe.Add(a, uint32(dV)))
	hb = base.B2i32(ha == o)
	if ha == o {
		bG = hb
		goto k
	}
	if dW != 0 {
		dV = dV + 4
		dW = dW + -1
		goto dU
	}
	bG = hb
	goto k
dT:
	pA = m.G23
	bG = base.B2i32(o == pA)
	goto k
dR:
	dZ = o + 16
	he = dY
dV:
	pB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if j == pB {
		goto dW
	}
	hf = he + -1
	if hf != 0 {
		dZ = dZ + 4
		he = hf
		goto dV
	}
	d0 = 0
dX:
	bl = *(*int32)(unsafe.Add(a, uint32(o+16+d0<<2)))
	pC = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+84))
	if -1 < pD {
		goto l
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if pE&64 == 0 {
		goto l
	}
	cO = 1
	if j == bl {
		bH = cO
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if d1 == 0 {
		goto dY
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if hg < 1 {
		goto l
	}
	d2 = d1 + 16
	hh = hg
dZ:
	pF = *(*int32)(unsafe.Add(a, uint32(d2)))
	if pF == bl {
		bH = cO
		goto m
	}
	hi = hh + -1
	if hi == 0 {
		goto l
	}
	d2 = d2 + 4
	hh = hi
	goto dZ
dW:
	d4 = 1
	goto bt
m:
	d4 = bH
	goto bt
d0:
	bH = 0
	goto m
l:
	hk = d0 + 1
	if hk != dY {
		d0 = hk
		goto dX
	}
	goto d0
dY:
	d3 = j
d1:
	if d3 == 0 {
		goto d2
	}
	hj = *(*int32)(unsafe.Add(a, uint32(d3)+128))
	if hj != bl {
		d3 = hj
		goto d1
	}
	bH = cO
	goto m
d2:
	pG = m.G23
	if bl == pG {
		bH = cO
		goto m
	}
	goto l
dP:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto d3
	}
	pP = m.G20
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.G5
	pS = m.Env.PyErr_GivenExceptionMatches(m, hz, pQ)
	a = m.M
	if pS == 0 {
		lL = pR
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	pT = m.G5
	hA = Fn783(m, d6)
	a = m.M
	if hA == 0 {
		lL = pT
		goto bc
	}
	aV = hA
	goto bs
dQ:
	hE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hE {
		goto bu
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hF
	if hF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bu:
	hG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hG {
		goto bv
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hH
	if hH != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bv:
	pV = m.G5
	if hC != 1 {
		k = B
		d = pV
		goto v
	}
	hI = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[0])))
	d7 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[8])))
	pX = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, pW, d7, pX)
	a = m.M
	if bL == 0 {
		goto d4
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hJ {
		ak = bL
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hJ + 1
	ak = bL
bw:
	p3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	p4 = m.G32
	if p3 == p4 {
		goto d5
	}
	hQ = -2147483647
	bm = 0
	bM = ak
	hR = aS
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bm
	h = Fn772(m, bM, hR, hQ)
	a = m.M
	if bm == 0 {
		goto as
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hS {
		goto as
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hT
	if hT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
as:
	hU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hU {
		goto bx
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hV
	if hV != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bx:
	p5 = m.G5
	cR = 0
	aC = 2656
	if h == cR {
		cf = cR
		cg = aC
		ch = p5
		goto i
	}
	hW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p6 = m.G13
	if hW == p6 {
		goto d7
	}
	p7 = m.G11
	if hW != p7 {
		goto d8
	}
	hX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hX != 2 {
		bN = hX
		goto by
	}
	hY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hZ {
		h0 = hY
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hZ + 1
	p8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	h0 = p8
d9:
	ea = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if h1 <= 1073741823 {
		h7 = h1
		ed = ea
		h8 = cS
		goto bz
	}
	bO = ea
	bP = cS
bA:
	h9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h9 {
		aW = bO
		aX = bP
		goto j
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ia
	if ia == 0 {
		ih = h
		ii = bO
		ij = bP
		goto bm
	}
	aW = bO
	aX = bP
	goto j
d4:
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto ea
	}
	pY = m.G20
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	p0 = m.G5
	p1 = m.Env.PyErr_GivenExceptionMatches(m, hK, pZ)
	a = m.M
	if p1 == 0 {
		lK = p0
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ea:
	p2 = m.G5
	hL = Fn783(m, d7)
	a = m.M
	if hL == 0 {
		lK = p2
		goto bd
	}
	ak = hL
	goto bw
d5:
	d8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hM {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hM + 1
eb:
	hN = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hN {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = hN + 1
ec:
	hO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hO {
		goto bB
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hP
	if hP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bB:
	hQ = 2
	bm = d9
	bM = d8
	hR = b + 264
	goto d6
d8:
	qj = m.G5
	E = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if E != 0 {
		goto dJ
	}
	bQ = h
	bR = cR
	bS = aC
	bT = qj
	goto u
bz:
	*(*int32)(unsafe.Add(a, uint32(ed))) = h7 + 1
	bO = ed
	bP = h8
	goto bA
ed:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < h5 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = h5 + 1
ee:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741824 <= h6 {
		bO = ec
		bP = cT
		goto bA
	}
	h7 = h6
	ed = ec
	h8 = cT
	goto bz
by:
	if bN < 3 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	p9 = m.G1
	qa = m.G34
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = m.Env.PyErr_Format(m, qb, p9+107363, b+160)
	a = m.M
	qd = m.G5
	bQ = h
	bR = cR
	bS = aC
	bT = qd
	goto u
d7:
	h2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h2 == 2 {
		goto ed
	}
	bN = h2
	goto by
ef:
	eb = 0
	qe = m.G5
	if bN < eb {
		bQ = h
		bR = eb
		bS = aC
		bT = qe
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bN
	h3 = m.G1
	if bN == 1 {
		goto eg
	}
	h4 = 29282
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h3 + h4
	qf = m.G34
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_Format(m, qg, h3+56102, b+176)
	a = m.M
	qi = m.G5
	bQ = h
	bR = eb
	bS = aC
	bT = qi
	goto u
eg:
	h4 = 107899
	goto eh
dK:
	bU = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if bU == 0 {
		lF = 1
		goto be
	}
	id = 0
	ql = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	qm = Fn1038(m, ql, 2)
	a = m.M
	qn = m.G5
	if !(id <= qm) {
		aY = 0
		aZ = id
		a0 = bU
		a1 = aC
		a2 = E
		a3 = aD
		a4 = qn
		goto f
	}
	ie = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ie {
		aW = bU
		aX = aD
		goto j
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ig
	if ig != 0 {
		aW = bU
		aX = aD
		goto j
	}
	ih = E
	ii = bU
	ij = aD
	goto bm
n:
	a5 = k
	a6 = b9
	a7 = ca
	a8 = cb
	a9 = cc
	ba = cd
	bb = ce
	bc = d
	bd = u
	goto g
bC:
	lE = 0
	b9 = lE
	ca = lA
	cb = lE
	cc = lB
	cd = lC
	ce = lD
	goto n
at:
	lA = eQ
	lB = eR
	lC = eS
	lD = 0
	goto bC
x:
	eQ = df
	eR = dg
	eS = 0
	goto at
dD:
	io = 0
	ip = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if io <= ip {
		iq = ip
		goto dE
	}
	df = io
	dg = 2657
	goto x
bD:
	df = lz
	dg = 2658
	goto x
dF:
	bn = 0
	iL = 2660
	p = Fn948(m, k, bn, bn)
	a = m.M
	if p == bn {
		eP = iL
		goto au
	}
	iM = 1
	qB = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[3])))
	if p == iN {
		cX = iM
		goto av
	}
	qC = m.G5
	if p == qC {
		goto bE
	}
	qD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qE = m.G33
	if qD != qE {
		goto ei
	}
	qF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if qF != 1 {
		goto bE
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ek = bV & 32
	iO = int32(uint32(bV)>>2) & 7
	if iO == 1 {
		goto ej
	}
	if iO != 2 {
		goto ek
	}
	if ek == 0 {
		goto el
	}
	if bV&64 != 0 {
		goto em
	}
	iP = 28
en:
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(p+iP))))
	bW = qG
y:
	if bW == 59 {
		cX = iM
		goto av
	}
bE:
	cX = 0
av:
	iV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iV {
		goto bF
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iW
	if iW != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bF:
	if cX == 0 {
		goto eo
	}
	qP = m.G5
	if d == qP {
		goto o
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qR = m.G11
	if qQ != qR {
		goto ep
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iX <= cY {
		goto bG
	}
	if cY <= iX>>1 {
		goto bG
	}
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iY {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iY + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cY + 1
	qS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qS+cY<<2))) = d
o:
	qW = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[9])))
	qX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if i3 == 0 {
		goto er
	}
	qY = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, c, i2)
	a = m.M
	v = qY
es:
	bX = 2663
	if v == 0 {
		eP = bX
		goto au
	}
	i4 = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[0])))
	em = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[4])))
	q1 = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, q0, em, q1)
	a = m.M
	if bY == 0 {
		goto et
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < i5 {
		al = bY
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = i5 + 1
	al = bY
bH:
	q5 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[10])))
	q6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(q6)+72))
	if i9 == 0 {
		goto eu
	}
	q7 = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, al, i8)
	a = m.M
	am = q7
ev:
	if am != 0 {
		goto ew
	}
	eK = v
	eL = 0
	eM = bX
	eN = al
	eO = bn
bI:
	b9 = eK
	ca = eL
	cb = 0
	cc = eM
	cd = eN
	ce = eO
	goto n
dG:
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	eg = 0
	cV = m.Env.PyObject_VectorcallMethod(m, qA, b+264, int32(-2147483646), eg)
	a = m.M
	if cV == eg {
		lz = eg
		goto bD
	}
	iu = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < iu {
		goto w
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = iv
	if iv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	goto w
bh:
	it = 0
	qy = m.Env.PyList_Append(m, c, d)
	a = m.M
	if it <= qy {
		goto w
	}
	lz = it
	goto bD
au:
	ly = 0
	lA = ly
	lB = eP
	lC = ly
	lD = bn
	goto bC
bJ:
	lx = 0
	eK = lu
	eL = lv
	eM = lw
	eN = lx
	eO = lx
	goto bI
ei:
	iT = 0
	qO = m.Env.PyObject_RichCompare(m, p, iN, int32(2))
	a = m.M
	iU = Fn963(m, qO)
	a = m.M
	if iU < iT {
		lu = p
		lv = iT
		lw = iL
		goto bJ
	}
	cX = iU
	goto av
ek:
	if ek == 0 {
		goto ex
	}
	if bV&64 != 0 {
		goto ey
	}
	iR = 28
ez:
	iS = p + iR
eA:
	qN = *(*int32)(unsafe.Add(a, uint32(iS)))
	bW = qN
	goto y
el:
	qK = *(*int32)(unsafe.Add(a, uint32(p)+28))
	qL = int32(*(*uint16)(unsafe.Add(a, uint32(qK))))
	bW = qL
	goto y
ej:
	if ek == 0 {
		goto eB
	}
	if bV&64 != 0 {
		goto eC
	}
	iQ = 28
eD:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(p+iQ))))
	bW = qH
	goto y
em:
	iP = 20
	goto en
eB:
	qI = *(*int32)(unsafe.Add(a, uint32(p)+28))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI))))
	bW = qJ
	goto y
eC:
	iQ = 20
	goto eD
ex:
	qM = *(*int32)(unsafe.Add(a, uint32(p)+28))
	iS = qM
	goto eA
ey:
	iR = 20
	goto ez
bK:
	df = lt
	dg = 2662
	goto x
bL:
	ls = 0
	eK = v
	eL = ls
	eM = bX
	eN = ls
	eO = bn
	goto bI
bM:
	eP = 2666
	goto au
bN:
	lo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lo {
		goto bO
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lp
	if lp != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bO:
	eJ = 0
	sl = Fn1035(m)
	a = m.M
	if sl == eJ {
		goto eE
	}
	eQ = aE
	eR = b2
	eS = eJ
	goto at
aw:
	eI = 0
	a5 = H
	a6 = eI
	a7 = eF
	a8 = eI
	a9 = eG
	ba = eH
	bb = eI
	bc = d
	bd = g
	goto g
bP:
	eF = 0
	eG = ll
	eH = lm
	goto aw
bQ:
	ll = 2669
	lm = lk
	goto bP
z:
	lj = 0
	a5 = H
	a6 = lj
	a7 = db
	a8 = dc
	a9 = dd
	ba = de
	bb = lj
	bc = d
	bd = g
	goto g
ax:
	db = eE
	dc = L
	dd = 2670
	de = 0
	goto z
p:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if c7 == 0 {
		goto ay
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < k3 {
		goto ay
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = k4
	if k4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ay:
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = k5
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if c8 == k5 {
		goto az
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < k6 {
		goto az
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = k7
	if k7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
az:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = k8
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if c9 == k8 {
		goto aA
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < k9 {
		goto aA
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = la
	if la != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aA:
	lb = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	da = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ay
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lc
	if da == lc {
		goto aB
	}
	ld = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ld {
		goto aB
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = le
	if le != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aB:
	if n == 0 {
		goto aC
	}
	lf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lf {
		goto aC
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lg
	if lg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aC:
	if s == 0 {
		l = aH
		C = d
		I = aI
		goto e
	}
	lh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lh {
		l = aH
		C = d
		I = aI
		goto e
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = li
	if li == 0 {
		lT = aH
		lU = d
		lV = aI
		goto c6
	}
	l = aH
	C = d
	I = aI
	goto e
bR:
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
	aH = k0
	aI = k1
	goto p
eo:
	jy = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[0])))
	ep = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[11])))
	rk = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, rj, ep, rk)
	a = m.M
	if b0 == 0 {
		goto eF
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jz {
		an = b0
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = jz + 1
	an = b0
bS:
	ro = *(*int32)(unsafe.Add(a, uint32(an)+4))
	rp = m.G32
	if ro == rp {
		goto eG
	}
	bp = 0
	b1 = an
	jG = -2147483647
	jH = aS
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bp
	w = Fn772(m, b1, jH, jG)
	a = m.M
	if bp == 0 {
		goto aD
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jI {
		goto aD
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jJ
	if jJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aD:
	jK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jK {
		goto bT
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jL
	if jL != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bT:
	F = 0
	b2 = 2666
	if w == F {
		df = F
		dg = b2
		goto x
	}
	jM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	rq = m.G13
	if jM == rq {
		goto eI
	}
	rr = m.G11
	if jM != rr {
		goto eJ
	}
	jN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jN != 2 {
		b3 = jN
		goto bU
	}
	jO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jP {
		jQ = jO
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = jP + 1
	rs = *(*int32)(unsafe.Add(a, uint32(w)+12))
	jQ = rs
eK:
	es = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(es)))
	if jR <= 1073741823 {
		ev = es
		jX = jR
		jY = c2
		goto bV
	}
	b4 = es
	b5 = c2
bW:
	jZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jZ {
		H = b4
		g = b5
		goto A
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j0
	if j0 == 0 {
		j6 = b4
		j7 = w
		j8 = b5
		goto bX
	}
	H = b4
	g = b5
A:
	if u == 0 {
		goto aE
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < j9 {
		goto aE
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ka
	if ka != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	kb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kb {
		goto bY
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kc
	if kc != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bY:
	rD = m.G26
	if d == rD {
		goto bZ
	}
	rE = m.G14
	if d == rE {
		goto bZ
	}
	rF = m.G5
	if d != rF {
		goto eL
	}
bZ:
	rG = m.G26
	kf = base.B2i32(d == rG)
eM:
	if kf == 0 {
		goto B
	}
	ey = 2668
	aF = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aF != 0 {
		goto eN
	}
	eF = F
	eG = ey
	eH = 0
	goto aw
ep:
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	el = 0
	cZ = m.Env.PyObject_VectorcallMethod(m, qV, b+264, int32(-2147483646), el)
	a = m.M
	if cZ == el {
		lt = el
		goto bK
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < i0 {
		goto o
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = i1
	if i1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	goto o
bG:
	iZ = 0
	qT = m.Env.PyList_Append(m, c, d)
	a = m.M
	if iZ <= qT {
		goto o
	}
	lt = iZ
	goto bK
er:
	qZ = m.Env.PyObject_GetAttr(m, c, i2)
	a = m.M
	v = qZ
	goto es
et:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto eO
	}
	q2 = m.G20
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_GivenExceptionMatches(m, i6, q3)
	a = m.M
	if q4 == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eO:
	i7 = Fn783(m, em)
	a = m.M
	if i7 == 0 {
		goto bL
	}
	al = i7
	goto bH
eu:
	q8 = m.Env.PyObject_GetAttr(m, al, i8)
	a = m.M
	am = q8
	goto ev
ew:
	ja = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ja {
		goto b0
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jb
	if jb != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b0:
	q9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ra = m.G32
	if q9 == ra {
		goto eP
	}
	bZ = am
	bo = 0
	jg = -2147483647
	jh = aS
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bo
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rc
	V = Fn772(m, bZ, jh, jg)
	a = m.M
	if bo == 0 {
		goto aF
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ji {
		goto aF
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jj
	if jj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aF:
	jk = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jk {
		goto b1
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jl
	if jl != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
b1:
	if V != 0 {
		goto eR
	}
	lu = v
	lv = 0
	lw = bX
	goto bJ
eP:
	en = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(am)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jc {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = jc + 1
eS:
	jd = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jd {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = jd + 1
eT:
	je = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < je {
		goto b2
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jf
	if jf != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
b2:
	bZ = en
	bo = eo
	jg = 2
	jh = b + 264
	goto eQ
eR:
	rd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	re = m.G11
	if rd != re {
		goto eU
	}
	jm = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if jm <= c0 {
		goto b3
	}
	if c0 <= jm>>1 {
		goto b3
	}
	jn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jn {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jn + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c0 + 1
	rf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(rf+c0<<2))) = V
C:
	ju = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ju {
		goto b4
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jv
	if jv != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
b4:
	jw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jw {
		aH = k
		aI = u
		goto p
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jx
	if jx == 0 {
		k0 = k
		k1 = u
		k2 = V
		goto bR
	}
	aH = k
	aI = u
	goto p
eW:
	js = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < js {
		goto C
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = jt
	if jt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	goto C
b5:
	jr = 0
	b9 = v
	ca = jq
	cb = V
	cc = bX
	cd = jr
	ce = jr
	goto n
eU:
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = v
	jp = 0
	c1 = m.Env.PyObject_VectorcallMethod(m, ri, b+264, int32(-2147483646), jp)
	a = m.M
	if c1 != 0 {
		goto eW
	}
	jq = jp
	goto b5
b3:
	jo = 0
	rg = m.Env.PyList_Append(m, v, V)
	a = m.M
	if rg < jo {
		jq = jo
		goto b5
	}
	goto C
eF:
	jA = m.Env.PyErr_Occurred(m)
	a = m.M
	if jA == 0 {
		goto eX
	}
	rl = m.G20
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = m.Env.PyErr_GivenExceptionMatches(m, jA, rm)
	a = m.M
	if rn == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eX:
	jB = Fn783(m, ep)
	a = m.M
	if jB == 0 {
		goto bM
	}
	an = jB
	goto bS
eG:
	eq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	er = *(*int32)(unsafe.Add(a, uint32(an)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jC {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = jC + 1
eY:
	jD = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jD {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jD + 1
eZ:
	jE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jE {
		goto b6
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jF
	if jF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b6:
	bp = er
	b1 = eq
	jG = 2
	jH = b + 264
	goto eH
bX:
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
	H = j6
	g = j8
	goto A
e0:
	j1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j1 {
		goto b7
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j2
	if j2 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
b7:
	rA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(rA)+112))
	aE = m.T0[ex].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if aE != 0 {
		goto e1
	}
	ln = 0
	goto bN
D:
	ew = 0
	b9 = ew
	ca = c4
	cb = w
	cc = b2
	cd = ew
	ce = ew
	goto n
eJ:
	G = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if G != 0 {
		goto e0
	}
	c4 = F
	goto D
bV:
	*(*int32)(unsafe.Add(a, uint32(ev))) = jX + 1
	b4 = ev
	b5 = jY
	goto bW
e2:
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	jV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jV {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = jV + 1
e3:
	eu = *(*int32)(unsafe.Add(a, uint32(w)+20))
	jW = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741824 <= jW {
		b4 = eu
		b5 = c3
		goto bW
	}
	ev = eu
	jX = jW
	jY = c3
	goto bV
bU:
	if b3 < 3 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	rt = m.G1
	ru = m.G34
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = m.Env.PyErr_Format(m, rv, rt+107363, b+112)
	a = m.M
	c4 = F
	goto D
eI:
	jS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jS == 2 {
		goto e2
	}
	b3 = jS
	goto bU
e4:
	et = 0
	if b3 < et {
		c4 = et
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b3
	jT = m.G1
	if b3 == 1 {
		goto e5
	}
	jU = 29282
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jT + jU
	rx = m.G34
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.Env.PyErr_Format(m, ry, jT+56102, b+128)
	a = m.M
	c4 = et
	goto D
e5:
	jU = 107899
	goto e6
e1:
	b6 = m.T0[ex].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if b6 == 0 {
		ln = 1
		goto bN
	}
	j3 = 0
	rB = m.T0[ex].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	rC = Fn1038(m, rB, 2)
	a = m.M
	if !(j3 <= rC) {
		b9 = b6
		ca = aE
		cb = 0
		cc = b2
		cd = j3
		ce = G
		goto n
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j4 {
		H = b6
		g = aE
		goto A
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j5
	if j5 != 0 {
		H = b6
		g = aE
		goto A
	}
	j6 = b6
	j7 = G
	j8 = aE
	goto bX
eL:
	kd = 0
	ke = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if kd <= ke {
		kf = ke
		goto eM
	}
	ll = 2667
	lm = kd
	goto bP
B:
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rR = m.G11
	if rQ != rR {
		goto e7
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kn <= c5 {
		goto b8
	}
	if c5 <= kn>>1 {
		goto b8
	}
	ko = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ko {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ko + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c5 + 1
	rS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(rS+c5<<2))) = g
E:
	rW = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[9])))
	rX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(rX)+72))
	if kt == 0 {
		goto e9
	}
	rY = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, c, ks)
	a = m.M
	L = rY
fa:
	if L != 0 {
		goto fb
	}
	eF = F
	eG = 2670
	eH = 0
	goto aw
eN:
	kg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kg {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kg + 1
fc:
	rH = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(rH))) = d
	kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+56))
	if ki == 0 {
		goto fd
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+8))
	if kj != 0 {
		goto fe
	}
fd:
	rI = *(*int32)(unsafe.Add(a, uint32(kh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rI
	rJ = m.G1
	rK = m.G16
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = m.Env.PyErr_Format(m, rL, rJ+10760, b+96)
	a = m.M
	db = F
	dc = aF
	dd = ey
	de = 0
	goto z
fe:
	kk = 0
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[13])))
	rP = m.T0[kj].(func(*base.Module, int32, int32, int32) int32)(m, g, rO, aF)
	a = m.M
	if !(kk <= rP) {
		db = 0
		dc = aF
		dd = ey
		de = kk
		goto z
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kl {
		goto B
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = km
	if km != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto B
e7:
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	ez = 0
	c6 = m.Env.PyObject_VectorcallMethod(m, rV, b+264, int32(-2147483646), ez)
	a = m.M
	if c6 == ez {
		lk = ez
		goto bQ
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kq {
		goto E
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kr
	if kr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	goto E
b8:
	kp = 0
	rT = m.Env.PyList_Append(m, c, g)
	a = m.M
	if kp <= rT {
		goto E
	}
	lk = kp
	goto bQ
e9:
	rZ = m.Env.PyObject_GetAttr(m, c, ks)
	a = m.M
	L = rZ
	goto fa
fb:
	ku = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[0])))
	eA = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[4])))
	r1 = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, r0, eA, r1)
	a = m.M
	if b7 == 0 {
		goto ff
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kv {
		ao = b7
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kv + 1
	ao = b7
b9:
	r5 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[10])))
	r6 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(r6)+72))
	if kz == 0 {
		goto fg
	}
	r7 = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, ao, ky)
	a = m.M
	N = r7
fh:
	if N != 0 {
		goto fi
	}
	kA = 0
	a5 = H
	a6 = kA
	a7 = F
	a8 = L
	a9 = 2670
	ba = kA
	bb = ao
	bc = d
	bd = g
	goto g
ff:
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw == 0 {
		goto fj
	}
	r2 = m.G20
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_GivenExceptionMatches(m, kw, r3)
	a = m.M
	if r4 == 0 {
		eE = F
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fj:
	kx = Fn783(m, eA)
	a = m.M
	if kx == 0 {
		eE = F
		goto ax
	}
	ao = kx
	goto b9
fg:
	r8 = m.Env.PyObject_GetAttr(m, ao, ky)
	a = m.M
	N = r8
	goto fh
fi:
	kB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kB {
		goto ca
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kC
	if kC != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ca:
	r9 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[14])))
	kD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kD {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = kD + 1
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bq
	aG = m.Env.PyObject_VectorcallMethod(m, sb, b+264, int32(-2147483646), int32(0))
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kE {
		goto cb
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kF
	if kF != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cb:
	kG = 2671
	if aG == 0 {
		db = F
		dc = L
		dd = kG
		de = N
		goto z
	}
	kH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	sc = m.G33
	if kH == sc {
		goto fl
	}
	sd = m.G5
	if aG != sd {
		kI = m.G1
		se = *(*int32)(unsafe.Add(a, uint32(kH)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = kI + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = se
		sf = m.G16
		sg = *(*int32)(unsafe.Add(a, uint32(sf)))
		sh = m.Env.PyErr_Format(m, sg, kI+29047, b+80)
		a = m.M
		a5 = H
		a6 = 0
		a7 = F
		a8 = L
		a9 = kG
		ba = N
		bb = aG
		bc = d
		bd = g
		goto g
	}
fl:
	si = *(*int32)(unsafe.Add(a, uint32(N)+4))
	sj = m.G32
	if si == sj {
		goto fm
	}
	br = 0
	kN = aS
	kO = -2147483647
	b8 = N
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = br
	bs = Fn772(m, b8, kN, kO)
	a = m.M
	if br == 0 {
		goto aG
	}
	kP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kP {
		goto aG
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kQ
	if kQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aG:
	kR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kR {
		goto cc
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kS
	if kS != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cc:
	kT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kT {
		goto cd
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kU
	if kU != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cd:
	eD = 0
	if bs == eD {
		eE = eD
		goto ax
	}
	sk = Fn1026(m, L, bs)
	a = m.M
	if sk != -1 {
		goto fo
	}
	kV = 0
	a5 = H
	a6 = bs
	a7 = eD
	a8 = L
	a9 = 2670
	ba = kV
	bb = kV
	bc = d
	bd = g
	goto g
fm:
	eB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	kJ = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kJ {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = kJ + 1
fp:
	kK = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < kK {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = kK + 1
fq:
	kL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kL {
		goto ce
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kM
	if kM != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ce:
	br = eC
	kN = b + 264
	kO = 2
	b8 = eB
	goto fn
fo:
	kW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kW {
		goto cf
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kX
	if kX != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cf:
	kY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if !(kY <= 1073741823) {
		aH = H
		aI = g
		goto p
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kZ
	if kZ != 0 {
		aH = H
		aI = g
		goto p
	}
	k0 = H
	k1 = g
	k2 = bs
	goto bR
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ln
	lq = m.G1
	if aE != 0 {
		goto fr
	}
	lr = 29282
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lq + lr
	sm = m.G34
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, lq+56102, b+144)
	a = m.M
	eQ = aE
	eR = b2
	eS = eJ
	goto at
fr:
	lr = 107899
	goto fs
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lF
	lI = m.G1
	if aD != 0 {
		goto ft
	}
	lJ = 29282
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lI + lJ
	ss = m.G34
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.Env.PyErr_Format(m, st, lI+56102, b+192)
	a = m.M
	eV = 0
	sv = m.G5
	aY = eV
	aZ = eT
	a0 = eV
	a1 = aC
	a2 = eV
	a3 = aD
	a4 = sv
	goto f
ft:
	lJ = 107899
	goto fu
cg:
	tM = m.G26
	if i == tM {
		goto ch
	}
	tN = m.G14
	if i == tN {
		goto ch
	}
	tO = m.G5
	if i != tO {
		goto fv
	}
ch:
	tP = m.G26
	nO = base.B2i32(i == tP)
fw:
	if nO == 0 {
		f = i
		r = C
		y = aa
		z = Z
		goto aR
	}
	nP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[0])))
	fl = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[16])))
	tR = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, tQ, fl, tR)
	a = m.M
	if cu == 0 {
		goto fx
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nQ {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = nQ + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cu
	bf = cu
fz:
	tV = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[17])))
	tW = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(tW)+64))
	if nU == 0 {
		goto fA
	}
	tX = m.G1
	tY = m.Env.Py_EnterRecursiveCall(m, tX+14230)
	a = m.M
	if tY != 0 {
		goto aH
	}
	nV = 0
	fn = m.T0[nU].(func(*base.Module, int32, int32, int32) int32)(m, bf, nT, nV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fn == nV {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fn
	ar = fn
fC:
	nX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < nX {
		goto ci
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = nY
	if nY != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	t3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t4 = m.G11
	if t3 != t4 {
		goto fD
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nZ <= dv {
		goto cj
	}
	if dv <= nZ>>1 {
		goto cj
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < n0 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = n0 + 1
fE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dv + 1
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(t5+dv<<2))) = ar
F:
	n4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < n4 {
		goto ck
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = n5
	if n5 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ck:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+56))
	if n8 == n6 {
		goto fF
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+4))
	if n9 != 0 {
		goto fG
	}
fF:
	t9 = *(*int32)(unsafe.Add(a, uint32(n7)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = t9
	ua = m.G1
	ub = m.G16
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	ud = m.Env.PyErr_Format(m, uc, ua+72199, b)
	a = m.M
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = oa
	ab = i
	ac = Z
	ad = oa
	ae = 2684
	af = aa
	goto a
a0:
	i = l
	Z = z
	aa = I
	goto cg
c7:
	lW = 0
	lX = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if lW <= lX {
		lY = lX
		goto c8
	}
	ds = lW
	dt = 2672
	goto aa
c9:
	sC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	sD = m.G33
	if sC != sD {
		goto fH
	}
	sE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if sE != 1 {
		goto fI
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eX = ci & 32
	l3 = int32(uint32(ci)>>2) & 7
	if l3 == 1 {
		goto fJ
	}
	if l3 != 2 {
		goto fK
	}
	if eX == 0 {
		goto fL
	}
	if ci&64 != 0 {
		goto fM
	}
	l4 = 28
fN:
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(q+l4))))
	cj = sF
G:
	if cj == 59 {
		ck = l1
		goto t
	}
fI:
	ck = 1
	goto t
fH:
	l8 = 0
	sN = m.Env.PyObject_RichCompare(m, q, l2, int32(3))
	a = m.M
	l9 = Fn963(m, sN)
	a = m.M
	if l9 < l8 {
		ds = l8
		dt = lZ
		goto aa
	}
	ck = l9
	goto t
fK:
	if eX == 0 {
		goto fO
	}
	if ci&64 != 0 {
		goto fP
	}
	l6 = 28
fQ:
	l7 = q + l6
fR:
	sM = *(*int32)(unsafe.Add(a, uint32(l7)))
	cj = sM
	goto G
fL:
	sJ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	sK = int32(*(*uint16)(unsafe.Add(a, uint32(sJ))))
	cj = sK
	goto G
fJ:
	if eX == 0 {
		goto fS
	}
	if ci&64 != 0 {
		goto fT
	}
	l5 = 28
fU:
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(q+l5))))
	cj = sG
	goto G
fM:
	l4 = 20
	goto fN
fS:
	sH = *(*int32)(unsafe.Add(a, uint32(q)+28))
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(sH))))
	cj = sI
	goto G
fT:
	l5 = 20
	goto fU
fO:
	sL = *(*int32)(unsafe.Add(a, uint32(q)+28))
	l7 = sL
	goto fR
fP:
	l6 = 20
	goto fQ
da:
	if z == 0 {
		goto aI
	}
	md = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < md {
		goto aI
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = me
	if me != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mf
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[18])))
	mi = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[19])))
	sO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(sO)+76))
	if mj == mf {
		goto fV
	}
	sP = m.T0[mj].(func(*base.Module, int32, int32, int32) int32)(m, e, mi, mh)
	a = m.M
	mk = sP
fW:
	eY = 0
	if eY <= mk {
		goto fX
	}
	X = eY
	Y = 2676
b:
	dr = 0
	fe = dr
	ff = e
	fg = X
	fh = dr
	fi = Y
	fj = dr
	fk = dr
	goto a2
fV:
	sQ = m.Env.PyObject_SetAttr(m, e, mi, mh)
	a = m.M
	mk = sQ
	goto fW
fX:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ml
	mm = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[0])))
	eZ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[11])))
	sS = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, sR, eZ, sS)
	a = m.M
	if cl == ml {
		goto fY
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mn {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = mn + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cl
	aJ = cl
f0:
	sW = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	sX = m.G32
	if sW == sX {
		goto f1
	}
	mu = -2147483647
	cm = aJ
	bt = 0
	mv = aS
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bt
	x = Fn772(m, cm, mv, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = x
	if bt == 0 {
		goto aJ
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mw {
		goto aJ
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mx
	if mx != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	my = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < my {
		goto cl
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mz
	if mz != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cl:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cn
	aK = 2677
	if x == cn {
		X = cn
		Y = aK
		goto b
	}
	mA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sY = m.G13
	if mA == sY {
		goto f3
	}
	sZ = m.G11
	if mA != sZ {
		goto f4
	}
	mB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if mB != 2 {
		co = mB
		goto cm
	}
	mC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < mD {
		mE = mC
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = mD + 1
	s0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	mE = s0
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dm
	e1 = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < mF {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = mF + 1
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e1
	e4 = dm
cn:
	mL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mL {
		goto co
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mM
	if mM != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	K = e4
aK:
	if I == 0 {
		goto aL
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mZ {
		goto aL
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = m0
	if m0 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)+252))
	m1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < m1 {
		goto cp
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = m2
	if m2 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	m3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < m3 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = m3 + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e
	cq = m.Env.PyObject_VectorcallMethod(m, tg, b+264, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cq
	m4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < m4 {
		goto cq
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = m5
	if m5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cq:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aL
	if cq != 0 {
		goto f8
	}
	ab = be
	ac = e
	ad = aL
	ae = 2678
	af = K
	goto a
fY:
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto cr
	}
	sT = m.G20
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = m.Env.PyErr_GivenExceptionMatches(m, mo, sU)
	a = m.M
	if sV != 0 {
		goto f9
	}
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = mp
	X = mp
	Y = 2677
	goto b
cr:
	e0 = Fn783(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e0
	if e0 != 0 {
		aJ = e0
		goto f0
	}
	X = eY
	Y = 2677
	goto b
f9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cr
f1:
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < mq {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = mq + 1
ga:
	mr = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < mr {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = mr + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dl
	ms = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ms {
		goto cs
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mt
	if mt != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cs:
	mu = 2
	cm = dl
	bt = dk
	mv = b + 264
	goto f2
f4:
	J = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if J == 0 {
		X = cn
		Y = aK
		goto b
	}
	mN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mN {
		goto ct
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mO
	if mO != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ct:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e5
	s8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(s8)+112))
	bu = m.T0[e6].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bu
	if bu == e5 {
		mQ = e5
		goto gc
	}
	mP = m.T0[e6].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = mP
	if mP != 0 {
		goto gd
	}
	mQ = 1
gc:
	mR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mR {
		goto cu
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mS
	if mS != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cu:
	mT = 0
	s9 = Fn1035(m)
	a = m.M
	if s9 != 0 {
		X = mT
		Y = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mQ
	mU = m.G1
	if bu != 0 {
		goto ge
	}
	mV = 29282
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mU + mV
	ta = m.G34
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_Format(m, tb, mU+56102, b+64)
	a = m.M
	X = mT
	Y = aK
	goto b
gg:
	cp = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cp
	mJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mJ {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = mJ + 1
gh:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e3
	mK = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mK {
		e4 = cp
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = mK + 1
	e4 = cp
	goto cn
cm:
	if co < 3 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	s1 = m.G1
	s2 = m.G34
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = m.Env.PyErr_Format(m, s3, s1+107363, b+32)
	a = m.M
	X = cn
	Y = aK
	goto b
f3:
	mG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if mG == 2 {
		goto gg
	}
	co = mG
	goto cm
gi:
	e2 = 0
	if co < e2 {
		X = e2
		Y = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	mH = m.G1
	if co == 1 {
		goto gj
	}
	mI = 29282
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mH + mI
	s5 = m.G34
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_Format(m, s6, mH+56102, b+48)
	a = m.M
	X = e2
	Y = aK
	goto b
gj:
	mI = 107899
	goto gk
gd:
	mW = 0
	td = m.T0[e6].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	te = Fn1038(m, td, 2)
	a = m.M
	if mW <= te {
		goto gl
	}
	e7 = 0
	fe = J
	ff = e
	fg = mW
	fh = e7
	fi = aK
	fj = e7
	fk = e7
	goto a2
ge:
	mV = 107899
	goto gf
gl:
	mX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mX {
		K = bu
		goto aK
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mY
	if mY != 0 {
		K = bu
		goto aK
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	K = bu
	goto aK
f8:
	m6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < m6 {
		goto cv
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = m7
	if m7 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cv:
	th = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[9])))
	ti = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if m9 == 0 {
		goto gm
	}
	tj = m.T0[m9].(func(*base.Module, int32, int32) int32)(m, c, m8)
	a = m.M
	e8 = tj
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e8
	if e8 == 0 {
		ct = aL
		goto q
	}
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = na
	nb = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[0])))
	e9 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[4])))
	tm = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, tl, e9, tm)
	a = m.M
	if cr == na {
		goto gp
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < nc {
		ap = cr
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = nc + 1
	ap = cr
cw:
	tq = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[10])))
	tr = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(tr)+72))
	if ng == 0 {
		goto gq
	}
	ts = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, ap, nf)
	a = m.M
	O = ts
gr:
	if O != 0 {
		goto gs
	}
	fa = 0
	as = be
	P = ap
	at = e
	Q = aL
	ag = c
	R = fa
	aN = 2679
	S = fa
	T = fa
	au = C
	av = K
	goto c
gm:
	tk = m.Env.PyObject_GetAttr(m, c, m8)
	a = m.M
	e8 = tk
	goto gn
q:
	ab = be
	ac = e
	ad = ct
	ae = 2679
	af = K
	goto a
gp:
	nd = m.Env.PyErr_Occurred(m)
	a = m.M
	if nd == 0 {
		goto gt
	}
	tn = m.G20
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_GivenExceptionMatches(m, nd, to)
	a = m.M
	if tp == 0 {
		ct = aL
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gt:
	ne = Fn783(m, e9)
	a = m.M
	if ne == 0 {
		ct = aL
		goto q
	}
	ap = ne
	goto cw
gq:
	tt = m.Env.PyObject_GetAttr(m, ap, nf)
	a = m.M
	O = tt
	goto gr
gs:
	nh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < nh {
		goto cx
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ni
	if ni != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cx:
	tu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[21])))
	nj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nj {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = nj + 1
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
	tv = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bv
	aM = m.Env.PyObject_VectorcallMethod(m, tw, b+264, int32(-2147483646), int32(0))
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nk {
		goto cy
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = nl
	if nl != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cy:
	nm = 2680
	if aM == 0 {
		fb = 0
		as = be
		P = fb
		at = e
		Q = aL
		ag = c
		R = O
		aN = nm
		S = fb
		T = fb
		au = C
		av = K
		goto c
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	tx = m.G33
	if nn == tx {
		goto gv
	}
	ty = m.G5
	if aM != ty {
		no = m.G1
		tz = *(*int32)(unsafe.Add(a, uint32(nn)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = no + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = tz
		tA = m.G16
		tB = *(*int32)(unsafe.Add(a, uint32(tA)))
		tC = m.Env.PyErr_Format(m, tB, no+29047, b+16)
		a = m.M
		np = 0
		as = be
		P = aM
		at = e
		Q = aL
		ag = c
		R = O
		aN = nm
		S = np
		T = np
		au = C
		av = K
		goto c
	}
gv:
	tD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	tE = m.G32
	if tD == tE {
		goto gw
	}
	nu = -2147483647
	nv = 0
	cs = O
	nw = aS
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nv
	tF = Fn772(m, cs, nw, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tF
	do = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if do == 0 {
		goto aM
	}
	nx = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nx {
		goto aM
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = ny
	if ny != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	nz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nz {
		goto cz
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nA
	if nA != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cz:
	nB = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nB {
		goto cA
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nC
	if nC != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cA:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if aq != 0 {
		goto gy
	}
	ab = be
	ac = e
	ad = 0
	ae = 2679
	af = K
	goto a
gw:
	dn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dn
	fc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nq {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = nq + 1
gz:
	nr = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < nr {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = nr + 1
gA:
	ns = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ns {
		goto cB
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = nt
	if nt != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cB:
	nu = 2
	nv = dn
	cs = fc
	nw = b + 264
	goto gx
gy:
	W = *(*int32)(unsafe.Add(a, uint32(b)+260))
	tG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	tH = m.G11
	if tG != tH {
		goto gB
	}
	nD = *(*int32)(unsafe.Add(a, uint32(W)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if nD <= dp {
		goto cC
	}
	if dp <= nD>>1 {
		goto cC
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nE {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = nE + 1
gC:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dp + 1
	tI = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(tI+dp<<2))) = aq
H:
	nI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < nI {
		goto cD
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = nJ
	if nJ != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	nK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nK {
		goto cE
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nL
	if nL != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	i = be
	Z = e
	aa = K
	goto cg
gB:
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = W
	fd = 0
	dq = m.Env.PyObject_VectorcallMethod(m, tL, b+264, int32(-2147483646), fd)
	a = m.M
	if dq == fd {
		ct = fd
		goto q
	}
	nG = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < nG {
		goto H
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = nH
	if nH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	goto H
cC:
	nF = 0
	tJ = m.Env.PyList_Append(m, W, aq)
	a = m.M
	if tJ < nF {
		ct = nF
		goto q
	}
	goto H
fv:
	nM = 0
	nN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if nM <= nN {
		nO = nN
		goto fw
	}
	ab = i
	ac = Z
	ad = nM
	ae = 2681
	af = aa
	goto a
fx:
	nR = m.Env.PyErr_Occurred(m)
	a = m.M
	if nR == 0 {
		goto cF
	}
	tS = m.G20
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = m.Env.PyErr_GivenExceptionMatches(m, nR, tT)
	a = m.M
	if tU != 0 {
		goto gD
	}
	nS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = nS
	ab = i
	ac = Z
	ad = nS
	ae = 2683
	af = aa
	goto a
cF:
	fm = Fn783(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fm
	if fm != 0 {
		bf = fm
		goto fz
	}
	ab = i
	ac = Z
	ad = 0
	ae = 2683
	af = aa
	goto a
gD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cF
aN:
	goto de
fA:
	fo = 0
	fp = m.Env.PyObject_Call(m, bf, nT, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fp
	if fp == fo {
		fs = fo
		goto aN
	}
	ar = fp
	goto fC
aH:
	nW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = nW
	ab = i
	ac = Z
	ad = nW
	ae = 2683
	af = aa
	goto a
fB:
	tZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if tZ != 0 {
		goto aH
	}
	t0 = m.G1
	t1 = m.G24
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	m.Env.PyErr_SetString(m, t2, t0+53532)
	a = m.M
	goto aH
fD:
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fq = 0
	dw = m.Env.PyObject_VectorcallMethod(m, t8, b+264, int32(-2147483646), fq)
	a = m.M
	if dw == fq {
		fs = fq
		goto aN
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < n2 {
		goto F
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = n3
	if n3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	goto F
cj:
	n1 = 0
	t6 = m.Env.PyList_Append(m, c, ar)
	a = m.M
	if t6 < n1 {
		fs = n1
		goto aN
	}
	goto F
fG:
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[22])))
	fr = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, i, uf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fr
	if fr == 0 {
		ab = i
		ac = Z
		ad = 0
		ae = 2684
		af = aa
		goto a
	}
	ob = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ob {
		goto cG
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = oc
	if oc != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	f = fr
	r = C
	y = aa
	z = Z
	goto aR
}
func Fn3379(m *base.Module, l0 int32) int32 {
	a := m.M
	var iD, b, iE, c3, iF, iG, iH, c4, c5, bG, bY, c6, c7, c8, c9, da int32
	var db, bZ, iI, iJ, iK, iL, b0, b1, dc, iM, dd, b2, iN, de, iO, df int32
	var dg, dh, di, dj, dk, dl, b3, p, a4, dm, dn, b4, iP, iQ, aI, bH int32
	var av, iR, iS, do, dp, iT, dq, dr, b5, a5, iU, iV, b6, bI, b7, b8 int32
	var bJ, bK, b9, ca, bL, cb, iW, iX, ds, dt, bM, iY, bN, du, dv, iZ int32
	var dw, dx, cc, bO, dy, dz, dA, cd, ce, dB, dC, dD, dE, dF, cf, dG int32
	var dH, i0, i1, i2, dI, i3, dJ, i4, i5, dK, a6, dL, dM, dN, dO, i6 int32
	var i7, dP, i8, i9, cg, ja, dQ, jb, jc, jd, ch, je, jf, jg, jh, ci int32
	var ji, jj, dR, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var cj, aJ, dS, dT, jx, jy, jz, dU, dV, dW, ck, jA, jB, aK, dX, jC int32
	var jD, jE, dY, dZ, bP, jF, jG, aL, d0, jH, jI, jJ, d1, d2, d3, jK int32
	var cl, jL, aw, d4, jM, d5, aM, d6, jN, jO, jP, d7, d8, d9, ea, cm int32
	var jQ, jR, jS, I, eb, ec, bQ, ed, aN, ee, jT, jU, jV, ef, eg, aO int32
	var eh, jW, jX, jY, ei, ej, ek, el, em, jZ, cn, j0, ax, en, j1, eo int32
	var aP, ep, j2, j3, j4, eq, er, es, et, a7, j5, eu, j6, aQ, bR, j7 int32
	var co, ev, aR, j8, j9, ka, ew, ex, ey, ez, eA, eB, kb, eC, kc, ay int32
	var eD, kd, eE, aS, eF, ke, kf, kg, eG, eH, eI, eJ, eK, kh, eL, ki int32
	var az, eM, kj, eN, aT, eO, kk, kl, km, eP, eQ, eR, eS, eT, kn, eU int32
	var ko, aA, eV, kp, kq, aU, eW, eX, kr, ks, kt, eY, eZ, e0, e1, e2 int32
	var ku, n, kv, aB, e3, kw, e4, aV, e5, kx, ky, kz, e6, e7, e8, e9 int32
	var fa, kA, kB, a8, kC, kD, aW, fb, fc, cp, fd, kE, kF, kG, fe, ff int32
	var kH, kI, U, kJ, fg, kK, fh, kL, kM, r, fi, fj, kN, kO, V, kP int32
	var fk, kQ, fl, kR, kS, N, fm, fn, fo, kT, kU, W, kV, fp, kW, fq int32
	var kX, kY, aC, fr, fs, aX, ft, fu, fv, fw, fx, fy, fz, fA, kZ, k0 int32
	var k1, fB, fC, k2, k3, X, k4, fD, k5, fE, k6, k7, aY, fF, fG, fH int32
	var k8, k9, Y, fI, fJ, fK, fL, fM, la, lb, lc, ld, le, lf, lg, aZ int32
	var fN, fO, fP, s, fQ, fR, lh, li, fS, fT, fU, lj, cq, bS, fV, Z int32
	var cr, fW, lk, ll, lm, fX, fY, o, ln, lo, a0, fZ, lp, lq, f0, f1 int32
	var f2, bT, f3, lr, f4, f5, ls, f6, f7, lt, cs, f8, lu, lv, lw, aD int32
	var lx, ly, a1, f9, ga, lz, gb, gc, gd, ge, gf, gg, lA, lB, lC, gh int32
	var gi, lD, lE, aa, lF, gj, lG, gk, lH, lI, a2, gl, gm, t, gn, gp int32
	var lJ, lK, gq, gr, gs, lL, ct, bU, gt, ab, gu, gv, lM, lN, lO, gw int32
	var gx, q, gy, bV, gz, lP, lQ, lR, gA, gB, lS, lT, lU, cu, gC, lV int32
	var lW, lX, a9, lY, lZ, l1, l2, ac, l3, ba, gD, gE, l4, l5, l6, gF int32
	var gG, u, gH, cv, gI, l7, l8, l9, cw, gJ, ma, mb, mc, bb, md, me int32
	var mf, mg, ad, mh, bc, gK, gL, mi, mj, mk, gM, gN, v, gO, cx, gP int32
	var ml, mm, mn, cy, gQ, mo, mp, mq, bd, mr, ms, mt, mu, ae, mv, be int32
	var gR, gS, mw, mx, my, gT, gU, w, gV, cz, gW, mz, mA, mB, cA, gX int32
	var mC, mD, mE, bf, mF, mG, mH, mI, af, mJ, bg, gY, gZ, mK, mL, mM int32
	var g0, g1, x, g2, cB, g3, mN, mO, mP, cC, g4, mQ, mR, mS, bh, mT int32
	var mU, mV, mW, ag, mX, bi, g5, g6, mY, mZ, m0, g7, g8, y, g9, cD int32
	var ha, m1, m2, m3, cE, hb, m4, m5, m6, bj, m7, m8, m9, na, ah, nb int32
	var bk, hc, hd, nc, nd, ne, he, hf, z, hg, cF, hh, nf, ng, nh, cG int32
	var hi, ni, nj, nk, bl, nl, nm, nn, no, ai, np, bm, hj, hk, nq, nr int32
	var ns, hl, hm, A, hn, cH, ho, nt, nu, nv, cI, hp, nw, nx, ny, bn int32
	var nz, nA, nB, nC, aj, nD, bo, hq, hr, nE, nF, nG, hs, ht, B, hu int32
	var cJ, hv, nH, nI, nJ, cK, hw, nK, nL, nM, bp, nN, nO, nP, nQ, ak int32
	var nR, bq, hx, hy, nS, nT, nU, hz, hA, C, hB, cL, hC, nV, nW, nX int32
	var cM, hD, nY, nZ, n0, br, n1, n2, n3, n4, al, n5, bs, hE, hF, n6 int32
	var n7, n8, hG, hH, D, hI, cN, hJ, n9, oa, ob, cO, hK, oc, od, oe int32
	var bt, of, og, oh, oi, am, oj, bu, hL, hM, ok, ol, om, hN, hO, E int32
	var hP, cP, hQ, on, oo, op, cQ, hR, oq, or, os, bv, ot, ou, ov, ow int32
	var an, ox, bw, hS, hT, oy, oz, oA, hU, hV, F, hW, cR, hX, oB, oC int32
	var oD, cS, hY, oE, oF, oG, bx, oH, oI, oJ, oK, ao, oL, by, hZ, h0 int32
	var oM, oN, oO, h1, h2, G, h3, cT, h4, oP, oQ, oR, cU, h5, oS, oT int32
	var oU, bz, oV, oW, oX, oY, ap, oZ, bA, h6, h7, o0, o1, o2, h8, h9 int32
	var H, ia, cV, ib, o3, o4, o5, cW, ic, o6, o7, o8, bB, o9, pa, pb int32
	var pc, aq, pd, bC, id, ie, pe, pf, pg, ig, ih, a3, ii, ij, ph, pi int32
	var pj, ik, il, O, P, Q, R, cX, aE, aF, J, K, L, im, S, ar int32
	var as, at, au, in, io, i, j, k, l, ip, iq, bD, bE, bF, f, g int32
	var h, ir, is, aG, aH, bW, it, iu, iv, pk, pl, pm, cY, cZ, iw, ix int32
	var c, d, e, pn, iy, po, pp, c0, iz, bX, pq, iA, iB, pr, ps, pt int32
	var pu, T, pv, pw, iC, c1, c2 int32
	var px, py, pz, pA, pB, pC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iM, le, l3, mh, mv, mJ, mX, nb, np, nD, nR, n5, oj, ox, oL, oZ
	_ = pd
	iD = m.G0
	b = iD - 272
	m.G0 = b
	iE = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[23])))
	if c3 == 0 {
		goto aR
	}
	if c3 != l0 {
		goto aS
	}
	c1 = 0
	c2 = b
D:
	m.G0 = c2 + 272
	return c1
aR:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c4 + 1
aT:
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[23]))) = l0
	bG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[24]))) = bG
	bY = 0
	if bG != 0 {
		goto aU
	}
	c = b
	d = bY
	e = 1
a:
	pn = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[23])))
	if iy == 0 {
		goto aV
	}
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[24])))
	if d^1|base.B2i32(pp == 0) != 0 {
		bX = iy
		goto aW
	}
	c0 = m.G1
	Fn3396(m, c0+78178, e, c0+2957)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[23])))
	if iz == 0 {
		T = c
		goto g
	}
	bX = iz
aW:
	pq = m.G1
	*(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[23]))) = 0
	iA = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iA {
		T = c
		goto g
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iB
	if iB != 0 {
		T = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	T = c
g:
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[23])))
	if pw != 0 {
		goto aX
	}
	iC = -1
aY:
	c1 = iC
	c2 = T
	goto D
aS:
	iF = m.G1
	iG = m.G6
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	m.Env.PyErr_SetString(m, iH, iF+106330)
	a = m.M
	c1 = -1
	c2 = b
	goto D
aU:
	c6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < c6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = c6 + 1
aZ:
	c7 = m.G1
	c8 = m.Env.PyImport_AddModuleRef(m, c7+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[25]))) = c8
	if c8 == 0 {
		c = b
		d = bY
		e = 1
		goto a
	}
	c9 = m.G1
	da = m.Env.PyImport_AddModuleRef(m, c9+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[26]))) = da
	if da == 0 {
		c = b
		d = bY
		e = 1
		goto a
	}
	db = 0
	bZ = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[23])))
	iJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[25])))
	iK = m.Env.PyObject_SetAttrString(m, iI, bZ+89047, iJ)
	a = m.M
	if !(db <= iK) {
		c = b
		d = db
		e = 1
		goto a
	}
	iL = m.G7
	b0 = *(*int32)(unsafe.Add(a, uint32(iL)))
	if b0&-65536 == 51314688 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(b0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(b0)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1 + 78183
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1 + 58501
	dc = b + 64
	iM = m.Env.PyOS_snprintf(m, dc, int32(200), b1+80033, b+32)
	a = m.M
	dd = 1
	b2 = 0
	iN = m.Env.PyErr_WarnEx(m, b2, dc, dd)
	a = m.M
	if iN < b2 {
		c = b
		d = b2
		e = dd
		goto a
	}
a0:
	de = 0
	iO = m.G1
	df = m.Env.PyTuple_New(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[27]))) = df
	if df == 0 {
		c = b
		d = de
		e = 1
		goto a
	}
	dg = 0
	dh = m.G1
	di = m.Env.PyBytes_FromStringAndSize(m, dh+107899, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[28]))) = di
	if di == 0 {
		c = b
		d = dg
		e = 1
		goto a
	}
	dj = 0
	dk = m.G1
	dl = m.Env.PyUnicode_FromStringAndSize(m, dk+107899, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[29]))) = dl
	if dl == 0 {
		c = b
		d = dj
		e = 1
		goto a
	}
	b3 = 0
	p = m.Env.PyBytes_FromStringAndSize(m, b3, int32(2658))
	a = m.M
	if p == b3 {
		c = b
		d = b3
		e = 1
		goto a
	}
	a4 = p + 16
	dm = 0
	dn = dm
	b4 = dm
a1:
	iP = m.G1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP+277056+b4))))
	aI = dn
	bH = iQ | 65280
	av = b4 + 1
a2:
	if bH&1 == 0 {
		goto a3
	}
	iR = m.G1
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR+277056+av))))
	*(*uint8)(unsafe.Add(a, uint32(a4+aI))) = uint8(iS)
	do = 1
	bJ = aI + do
	bK = av + do
a4:
	if 2658 <= uint32(bJ) {
		goto a5
	}
	if bH&512 == 0 {
		dn = bJ
		b4 = bK
		goto a1
	}
	aI = bJ
	bH = int32(uint32(bH) >> 1)
	av = bK
	goto a2
a5:
	if bK != 1527 {
		goto a6
	}
	b9 = 0
	ca = b9
	bL = b9
	cb = b9
a7:
	iW = m.G1
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW+276544+bL))))
	ds = iX & 63
	dt = 0
	bM = m.Env.PyUnicode_DecodeUTF8(m, a4+ca, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	if bM == dt {
		bN = bM
		goto E
	}
	if uint32(cb) < 9 {
		bN = bM
		goto E
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bN = iY
E:
	if bN != 0 {
		goto a8
	}
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < du {
		goto F
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dv
	if dv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	c = b
	d = 0
	e = 1
	goto a
a3:
	dp = av + 2
	iT = m.G1
	dq = iT + 277056 + av
	dr = int32(*(*int8)(unsafe.Add(a, uint32(dq))))
	b5 = dr & 255
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(dq+1))))
	if dr <= -1 {
		goto a9
	}
	b6 = dp
	bI = a5
	b7 = b5
G:
	b8 = bI + 3
	if b8 == 0 {
		goto ba
	}
	base.MemoryCopy(m, a4+aI, a4+(aI-(b7+bI))+-3, b8)
ba:
	bJ = b8 + aI
	bK = b6
	goto a4
a9:
	if !(base.I32_extend8_s(a5) < 0) {
		b6 = dp
		bI = a5 & 31
		b7 = a5<<2&384 + b5
		goto G
	}
	iU = m.G1
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(iU+277056+av+2))))
	b6 = av + 3
	bI = iV
	b7 = a5<<7&16256 + b5
	goto G
a6:
	pk = m.G1
	pl = m.G6
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	m.Env.PyErr_SetString(m, pm, pk+78537)
	a = m.M
	cY = 0
	cZ = 1
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iw {
		c = b
		d = cY
		e = cZ
		goto a
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ix
	if ix != 0 {
		c = b
		d = cY
		e = cZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = b
	d = cY
	e = cZ
	goto a
bb:
	cc = dw
	bO = -80
bc:
	dy = m.G1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+276976+bO+80))))
	dA = m.Env.PyBytes_FromStringAndSize(m, a4+cc, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy+940532+bO+720))) = dA
	if dA != 0 {
		goto bd
	}
	cd = 0
	ce = 1
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		c = b
		d = cd
		e = ce
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		c = b
		d = cd
		e = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = b
	d = cd
	e = ce
	goto a
a8:
	iZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(iZ+940532+bL+212))) = bN
	dw = ca + ds
	dx = cb + 1
	if dx != 107 {
		ca = dw
		bL = bL + 4
		cb = dx
		goto a7
	}
	goto bb
be:
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dE {
		goto H
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	cf = 212
bf:
	dG = 0
	dH = 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0+940532+cf)))
	i2 = m.Env.PyObject_Hash(m, i1)
	a = m.M
	if i2 == -1 {
		c = b
		d = dG
		e = dH
		goto a
	}
	dI = cf + 4
	if dI != 720 {
		cf = dI
		goto bf
	}
	i3 = m.G1
	dJ = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[30]))) = dJ
	if dJ == 0 {
		c = b
		d = dG
		e = dH
		goto a
	}
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 != 0 {
		goto d
	}
	i5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i5
	dK = 1
	a6 = m.Env.PyTuple_Pack(m, dK, b+16)
	a = m.M
	if a6 == 0 {
		goto bg
	}
	dL = m.G1
	dM = Fn3380(m, 0, dL+755792, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[31]))) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dN {
		dP = dM
		goto bh
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dO
	if dO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bi:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[31])))
	dP = i7
bh:
	if dP != 0 {
		goto I
	}
bg:
	i8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i8 == 0 {
		goto I
	}
	c = b
	d = 1
	e = dK
	goto a
bd:
	dD = bO + 4
	if dD != 0 {
		cc = cc + dz
		bO = dD
		goto bc
	}
	goto be
d:
	iv = 1
	c = b
	d = iv
	e = iv
	goto a
I:
	i9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i9 != 0 {
		goto d
	}
	cg = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[31])))
	dQ = Fn3380(m, ja, cg+755880, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[32]))) = dQ
	if dQ != 0 {
		goto bj
	}
	jb = m.Env.PyErr_Occurred(m)
	a = m.M
	if jb != 0 {
		goto d
	}
bj:
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[33])))
	if jd == 0 {
		goto bk
	}
	ch = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[23])))
	jf = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[34])))
	jg = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[35])))
	jh = m.Env.PyObject_SetAttr(m, je, jf, jg)
	a = m.M
	if jh < 0 {
		goto d
	}
bk:
	ci = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ci == 0 {
		goto d
	}
	ji = m.G1
	jj = m.Env.PyDict_GetItemString(m, ci, ji+78183)
	a = m.M
	if jj != 0 {
		goto bl
	}
	dR = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[23])))
	jl = m.Env.PyDict_SetItemString(m, ci, dR+78183, jk)
	a = m.M
	if jl < 0 {
		goto d
	}
bl:
	jm = Fn3381(m)
	a = m.M
	if jm < 0 {
		goto d
	}
	jn = Fn3382(m)
	a = m.M
	if jn < 0 {
		goto d
	}
	jo = Fn3383(m)
	a = m.M
	if jo < 0 {
		goto d
	}
	jp = Fn3384(m)
	a = m.M
	if jp < 0 {
		goto d
	}
	jq = Fn3385(m)
	a = m.M
	if jq < 0 {
		goto d
	}
	jr = Fn3386(m)
	a = m.M
	if jr < 0 {
		goto d
	}
	js = Fn3387(m)
	a = m.M
	if js < 0 {
		goto d
	}
	jt = Fn3388(m)
	a = m.M
	if jt < 0 {
		goto d
	}
	ju = Fn3389(m)
	a = m.M
	if ju < 0 {
		goto d
	}
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[36])))
	cj = 0
	aJ = Fn3390(m, jw, cj, cj)
	a = m.M
	if aJ == cj {
		goto d
	}
	dS = 0
	dT = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[24])))
	jy = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[36])))
	jz = m.Env.PyDict_SetItem(m, jx, jy, aJ)
	a = m.M
	if dS <= jz {
		goto bm
	}
	J = aJ
	K = 1
	L = dS
e:
	im = 0
	S = J
	ar = K
	as = L
	at = im
	au = im
i:
	in = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < in {
		goto J
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = io
	if io != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
J:
	if at == 0 {
		bD = ar
		bE = as
		bF = au
		goto j
	}
	i = ar
	j = as
	k = at
	l = au
c:
	ip = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ip {
		bD = i
		bE = j
		bF = l
		goto j
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iq
	if iq != 0 {
		bD = i
		bE = j
		bF = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bD = i
	bE = j
	bF = l
j:
	if bF == 0 {
		aG = bD
		aH = bE
		goto k
	}
	f = bD
	g = bE
	h = bF
b:
	ir = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ir {
		aG = f
		aH = g
		goto k
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = is
	if is != 0 {
		aG = f
		aH = g
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aG = f
	aH = g
k:
	bW = 1
	if aH == 0 {
		c = b
		d = bW
		e = aG
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < it {
		c = b
		d = bW
		e = aG
		goto a
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iu
	if iu != 0 {
		c = b
		d = bW
		e = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	c = b
	d = bW
	e = aG
	goto a
bm:
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		goto K
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	dW = 1
	ck = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[37])))
	aK = Fn3390(m, jB, ck, ck)
	a = m.M
	if aK == 0 {
		c = b
		d = dW
		e = 2
		goto a
	}
	dX = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[24])))
	jD = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[37])))
	jE = m.Env.PyDict_SetItem(m, jC, jD, aK)
	a = m.M
	if !(0 <= jE) {
		J = aK
		K = 2
		L = ck
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
L:
	bP = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[38])))
	aL = Fn3390(m, jG, bP, bP)
	a = m.M
	if aL == 0 {
		c = b
		d = dW
		e = 3
		goto a
	}
	d0 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[24])))
	jI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[38])))
	jJ = m.Env.PyDict_SetItem(m, jH, jI, aL)
	a = m.M
	if !(0 <= jJ) {
		J = aL
		K = 3
		L = bP
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d1 {
		goto M
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d2
	if d2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
M:
	d3 = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jK
	cl = 1
	jL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[40])))
	aw = Fn3390(m, jL, b+64, cl)
	a = m.M
	if aw == 0 {
		c = b
		d = cl
		e = 4
		goto a
	}
	d4 = 4
	jM = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[39])))
	aM = Fn3391(m, aw, d5)
	a = m.M
	if aM == 0 {
		J = aw
		K = d4
		L = bP
		goto e
	}
	d6 = 0
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[24])))
	jP = m.Env.PyDict_SetItem(m, jO, d5, aM)
	a = m.M
	if jP < d6 {
		O = aw
		P = d4
		Q = d6
		R = aM
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto N
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	d9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
O:
	cm = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[43])))
	I = Fn3390(m, jS, b+64, 2)
	a = m.M
	if I != 0 {
		goto bn
	}
	c = b
	d = cl
	e = 5
	goto a
h:
	J = aE
	K = aF
	L = 0
	goto e
l:
	J = cX
	K = 31
	L = 0
	goto e
f:
	S = O
	ar = P
	as = Q
	at = R
	au = 0
	goto i
bn:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[42])))
	bQ = 5
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[41])))
	aN = Fn3391(m, I, ed)
	a = m.M
	if aN == 0 {
		aE = I
		aF = bQ
		goto h
	}
	ee = 0
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[24])))
	jV = m.Env.PyDict_SetItem(m, jU, ed, aN)
	a = m.M
	if jV < ee {
		O = I
		P = bQ
		Q = ee
		R = aN
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ef {
		goto P
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eg
	if eg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
P:
	aO = Fn3391(m, I, ec)
	a = m.M
	if aO == 0 {
		aE = I
		aF = bQ
		goto h
	}
	eh = 0
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[24])))
	jY = m.Env.PyDict_SetItem(m, jX, ec, aO)
	a = m.M
	if jY < eh {
		O = I
		P = bQ
		Q = eh
		R = aO
		goto f
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ei {
		goto Q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ej
	if ej != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Q:
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ek {
		goto R
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = el
	if el != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	em = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jZ
	cn = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[45])))
	ax = Fn3390(m, j0, b+64, cn)
	a = m.M
	if ax == 0 {
		c = b
		d = cn
		e = 6
		goto a
	}
	en = 6
	j1 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[44])))
	aP = Fn3391(m, ax, eo)
	a = m.M
	if aP == 0 {
		aE = ax
		aF = en
		goto h
	}
	ep = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[24])))
	j4 = m.Env.PyDict_SetItem(m, j3, eo, aP)
	a = m.M
	if j4 < ep {
		O = ax
		P = en
		Q = ep
		R = aP
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eq {
		goto S
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = er
	if er != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	a7 = m.G1
	px = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = px
	j5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j5
	py = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = pz
	eu = 7
	j6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[37])))
	aQ = Fn3390(m, j6, b+64, eu)
	a = m.M
	if aQ == 0 {
		c = b
		d = cn
		e = eu
		goto a
	}
	bR = m.G1
	pA = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pA
	j7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j7
	pB = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = pC
	co = 0
bo:
	ev = *(*int32)(unsafe.Add(a, uint32(b+64+co)))
	aR = Fn3391(m, aQ, ev)
	a = m.M
	if aR == 0 {
		goto U
	}
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[24])))
	ka = m.Env.PyDict_SetItem(m, j9, ev, aR)
	a = m.M
	if ka < 0 {
		goto U
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ew {
		goto V
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ex
	if ex != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
V:
	ey = co + 4
	if ey != 28 {
		co = ey
		goto bo
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ez {
		goto W
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eA
	if eA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
W:
	eB = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kb
	eC = 1
	kc = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[51])))
	ay = Fn3390(m, kc, b+64, eC)
	a = m.M
	if ay != 0 {
		goto bp
	}
	c = b
	d = eC
	e = 17
	goto a
U:
	O = aQ
	P = 7
	Q = 0
	R = aR
	goto f
bp:
	eD = 17
	kd = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[50])))
	aS = Fn3391(m, ay, eE)
	a = m.M
	if aS == 0 {
		aE = ay
		aF = eD
		goto h
	}
	eF = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[24])))
	kg = m.Env.PyDict_SetItem(m, kf, eE, aS)
	a = m.M
	if kg < eF {
		O = ay
		P = eD
		Q = eF
		R = aS
		goto f
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eG {
		goto X
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eH
	if eH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
X:
	eI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Y:
	eK = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kh
	eL = 1
	ki = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[53])))
	az = Fn3390(m, ki, b+64, eL)
	a = m.M
	if az == 0 {
		c = b
		d = eL
		e = 18
		goto a
	}
	eM = 18
	kj = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[52])))
	aT = Fn3391(m, az, eN)
	a = m.M
	if aT == 0 {
		aE = az
		aF = eM
		goto h
	}
	eO = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[24])))
	km = m.Env.PyDict_SetItem(m, kl, eN, aT)
	a = m.M
	if km < eO {
		O = az
		P = eM
		Q = eO
		R = aT
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eP {
		goto Z
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eQ
	if eQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Z:
	eR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eR {
		goto aa
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eS
	if eS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aa:
	eT = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kn
	eU = 1
	ko = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[55])))
	aA = Fn3390(m, ko, b+64, eU)
	a = m.M
	if aA == 0 {
		c = b
		d = eU
		e = 19
		goto a
	}
	eV = 19
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[54])))
	aU = Fn3391(m, aA, kq)
	a = m.M
	if aU == 0 {
		aE = aA
		aF = eV
		goto h
	}
	eW = 0
	eX = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[24])))
	ks = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[56])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, aU)
	a = m.M
	if kt < eW {
		O = aA
		P = eV
		Q = eW
		R = aU
		goto f
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		goto ab
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ab:
	e0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e0 {
		goto ac
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e1
	if e1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ac:
	e2 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ku
	n = 1
	kv = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[58])))
	aB = Fn3390(m, kv, b+64, n)
	a = m.M
	if aB == 0 {
		c = b
		d = n
		e = 20
		goto a
	}
	e3 = 20
	kw = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[57])))
	aV = Fn3391(m, aB, e4)
	a = m.M
	if aV == 0 {
		aE = aB
		aF = e3
		goto h
	}
	e5 = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[24])))
	kz = m.Env.PyDict_SetItem(m, ky, e4, aV)
	a = m.M
	if kz < e5 {
		O = aB
		P = e3
		Q = e5
		R = aV
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e6 {
		goto ad
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e7
	if e7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ad:
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e8 {
		goto ae
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e9
	if e9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ae:
	fa = 22
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[48])))
	a8 = Fn3392(m, kB)
	a = m.M
	if a8 == 0 {
		c = b
		d = n
		e = fa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kD
	aW = Fn3393(m, a8, b+68, -2147483647)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fb {
		goto af
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fc
	if fc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
af:
	if aW == 0 {
		c = b
		d = n
		e = fa
		goto a
	}
	cp = 0
	fd = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[24])))
	kF = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[59])))
	kG = m.Env.PyDict_SetItem(m, kE, kF, aW)
	a = m.M
	if !(cp <= kG) {
		J = aW
		K = 22
		L = cp
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fe {
		goto ag
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ff
	if ff != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[37])))
	U = Fn3392(m, kI)
	a = m.M
	if U == 0 {
		c = b
		d = n
		e = 26
		goto a
	}
	kJ = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[60])))
	kK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if fh == 0 {
		goto bq
	}
	kL = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, U, fg)
	a = m.M
	r = kL
br:
	if r != 0 {
		goto bs
	}
	J = U
	K = 26
	L = cp
	goto e
bq:
	kM = m.Env.PyObject_GetAttr(m, U, fg)
	a = m.M
	r = kM
	goto br
bs:
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fi {
		goto ah
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fj
	if fj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[36])))
	V = Fn3392(m, kO)
	a = m.M
	if V == 0 {
		f = 27
		g = 0
		h = r
		goto b
	}
	kP = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[61])))
	kQ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if fl == 0 {
		goto bt
	}
	kR = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, V, fk)
	a = m.M
	N = kR
bu:
	if N != 0 {
		goto bv
	}
	fm = 0
	S = V
	ar = 27
	as = fm
	at = fm
	au = r
	goto i
bt:
	kS = m.Env.PyObject_GetAttr(m, V, fk)
	a = m.M
	N = kS
	goto bu
bv:
	fn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fn {
		goto ai
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fo
	if fo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[36])))
	W = Fn3392(m, kU)
	a = m.M
	if W == 0 {
		i = 28
		j = 0
		k = N
		l = r
		goto c
	}
	kV = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[50])))
	kW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if fq == 0 {
		goto bw
	}
	kX = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, W, fp)
	a = m.M
	aC = kX
bx:
	if aC != 0 {
		goto by
	}
	S = W
	ar = 28
	as = 0
	at = N
	au = r
	goto i
bw:
	kY = m.Env.PyObject_GetAttr(m, W, fp)
	a = m.M
	aC = kY
	goto bx
by:
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fr {
		goto aj
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fs
	if fs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aX = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aX == 0 {
		i = 26
		j = aC
		k = N
		l = r
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ft {
		goto ak
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fu
	if fu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	fv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fv {
		goto al
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fw
	if fw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	fx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fx {
		goto am
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fy
	if fy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
am:
	fz = 0
	fA = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[24])))
	k0 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[62])))
	k1 = m.Env.PyDict_SetItem(m, kZ, k0, aX)
	a = m.M
	if !(fz <= k1) {
		J = aX
		K = 25
		L = fz
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fB {
		goto an
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fC
	if fC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
an:
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[56])))
	X = Fn3392(m, k3)
	a = m.M
	if X == 0 {
		c = b
		d = n
		e = 31
		goto a
	}
	k4 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[63])))
	k5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(k5)+72))
	if fE == 0 {
		goto bz
	}
	k6 = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, X, fD)
	a = m.M
	aY = k6
bA:
	if aY != 0 {
		goto bB
	}
	fF = 0
	i = 31
	j = fF
	k = X
	l = fF
	goto c
bz:
	k7 = m.Env.PyObject_GetAttr(m, X, fD)
	a = m.M
	aY = k7
	goto bA
bB:
	fG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fG {
		goto ao
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fH
	if fH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k9
	Y = Fn3393(m, aY, b+68, -2147483647)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fI {
		goto ap
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fJ
	if fJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ap:
	if Y == 0 {
		c = b
		d = n
		e = 31
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+56))
	if fL == 0 {
		goto bC
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	if fM != 0 {
		goto bD
	}
bC:
	la = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = la
	lb = m.G1
	lc = m.G16
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, lb+72199, b)
	a = m.M
	cX = Y
	goto l
bD:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[65])))
	aZ = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, Y, lg)
	a = m.M
	if aZ == 0 {
		cX = Y
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fN {
		goto aq
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fO
	if fO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	fP = 31
	s = Fn3394(m, aZ)
	a = m.M
	if s == 0 {
		f = fP
		g = 0
		h = aZ
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto ar
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ar:
	lh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	li = m.G13
	if lh != li {
		goto bE
	}
	fS = *(*int32)(unsafe.Add(a, uint32(s)))
	if fS <= 1073741823 {
		goto bF
	}
	Z = s
m:
	cr = 0
	fW = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[24])))
	ll = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[66])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, Z)
	a = m.M
	if lm < cr {
		f = fP
		g = cr
		h = Z
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fX {
		goto as
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fY
	if fY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
as:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto bG
	}
	c = b
	d = n
	e = 35
	goto a
at:
	if 1073741823 < cq {
		Z = bS
		goto m
	}
	fV = cq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fV
	if fV != 0 {
		Z = bS
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Z = bS
	goto m
bE:
	fU = m.Env.PySequence_Tuple(m, s)
	a = m.M
	if fU == 0 {
		cX = s
		goto l
	}
	lj = *(*int32)(unsafe.Add(a, uint32(s)))
	cq = lj
	bS = fU
	goto at
bF:
	fT = fS + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fT
	cq = fT
	bS = s
	goto at
bG:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[42])))
	a0 = Fn3392(m, lo)
	a = m.M
	if a0 == 0 {
		f = 35
		g = cr
		h = o
		goto b
	}
	fZ = 0
	lp = m.G11
	lq = m.Env.PyDict_SetItem(m, o, a0, lp)
	a = m.M
	if !(fZ <= lq) {
		S = a0
		ar = 35
		as = fZ
		at = 0
		au = o
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f0 {
		goto au
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f1
	if f1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
au:
	f2 = 0
	bT = 35
	f3 = m.G11
	lr = m.Env.PyDict_SetItem(m, o, f3, f3)
	a = m.M
	if lr < f2 {
		f = bT
		g = f2
		h = o
		goto b
	}
	f4 = 0
	f5 = m.G13
	ls = m.Env.PyDict_SetItem(m, o, f5, f5)
	a = m.M
	if ls < f4 {
		f = bT
		g = f4
		h = o
		goto b
	}
	f6 = 0
	f7 = m.G44
	lt = m.Env.PyDict_SetItem(m, o, f7, f7)
	a = m.M
	if lt < f6 {
		f = bT
		g = f6
		h = o
		goto b
	}
	cs = 0
	f8 = m.G45
	lu = m.Env.PyDict_SetItem(m, o, f8, f8)
	a = m.M
	if lu < cs {
		f = bT
		g = cs
		h = o
		goto b
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[39])))
	aD = Fn3392(m, lw)
	a = m.M
	if aD == 0 {
		f = 40
		g = cs
		h = o
		goto b
	}
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[39])))
	a1 = Fn3392(m, ly)
	a = m.M
	if a1 == 0 {
		f9 = 0
		S = aD
		ar = 40
		as = f9
		at = f9
		au = o
		goto i
	}
	ga = 0
	lz = m.Env.PyDict_SetItem(m, o, aD, a1)
	a = m.M
	if !(ga <= lz) {
		S = aD
		ar = 35
		as = a1
		at = ga
		au = o
		goto i
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gb {
		goto av
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gc
	if gc != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	gd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gd {
		goto aw
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ge
	if ge != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aw:
	gf = 0
	gg = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[24])))
	lB = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[67])))
	lC = m.Env.PyDict_SetItem(m, lA, lB, o)
	a = m.M
	if !(gf <= lC) {
		f = 34
		g = gf
		h = o
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gh {
		goto ax
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gi
	if gi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[67])))
	aa = Fn3392(m, lE)
	a = m.M
	if aa == 0 {
		c = b
		d = n
		e = 43
		goto a
	}
	lF = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[68])))
	lG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if gk == 0 {
		goto bH
	}
	lH = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, aa, gj)
	a = m.M
	a2 = lH
bI:
	if a2 != 0 {
		goto bJ
	}
	J = aa
	K = 43
	L = 0
	goto e
bH:
	lI = m.Env.PyObject_GetAttr(m, aa, gj)
	a = m.M
	a2 = lI
	goto bI
bJ:
	gl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gl {
		goto ay
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gm
	if gm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	t = Fn3393(m, a2, b+68, -2147483648)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
az:
	if t == 0 {
		c = b
		d = n
		e = 43
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lK = m.G13
	if lJ != lK {
		goto bK
	}
	gq = *(*int32)(unsafe.Add(a, uint32(t)))
	if gq <= 1073741823 {
		goto bL
	}
	ab = t
n:
	gu = 0
	gv = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[24])))
	lN = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[69])))
	lO = m.Env.PyDict_SetItem(m, lM, lN, ab)
	a = m.M
	if gu <= lO {
		goto bM
	}
	i = 43
	j = 0
	k = ab
	l = gu
	goto c
aA:
	if 1073741823 < ct {
		ab = bU
		goto n
	}
	gt = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gt
	if gt != 0 {
		ab = bU
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ab = bU
	goto n
bK:
	gs = m.Env.PySequence_Tuple(m, t)
	a = m.M
	if gs != 0 {
		goto bN
	}
	f = 43
	g = 0
	h = t
	goto b
bL:
	gr = gq + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = gr
	ct = gr
	bU = t
	goto aA
bN:
	lL = *(*int32)(unsafe.Add(a, uint32(t)))
	ct = lL
	bU = gs
	goto aA
bM:
	gw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gw {
		goto aB
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gx
	if gx != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = b
		d = n
		e = 47
		goto a
	}
	gy = 0
	bV = 47
	gz = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[70])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[71])))
	lR = m.Env.PyDict_SetItem(m, q, lP, lQ)
	a = m.M
	if !(gy <= lR) {
		i = bV
		j = 0
		k = q
		l = gy
		goto c
	}
	gA = 0
	gB = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[72])))
	lT = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[73])))
	lU = m.Env.PyDict_SetItem(m, q, lS, lT)
	a = m.M
	if !(gA <= lU) {
		i = bV
		j = 0
		k = q
		l = gA
		goto c
	}
	cu = 0
	gC = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[74])))
	lW = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[75])))
	lX = m.Env.PyDict_SetItem(m, q, lV, lW)
	a = m.M
	if !(cu <= lX) {
		i = bV
		j = cu
		k = q
		l = 0
		goto c
	}
	a9 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[76])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[77])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[24])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[78])))
	ac = Fn3395(m, a9+755552, lY, lZ, l1, l2)
	a = m.M
	if ac == 0 {
		i = bV
		j = cu
		k = q
		l = 0
		goto c
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = q
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ba + 1
	if ba == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	gD = 0
	gE = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[24])))
	l5 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[76])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, ac)
	a = m.M
	if !(gD <= l6) {
		f = 47
		g = gD
		h = ac
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gF {
		goto aC
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gG
	if gG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		c = b
		d = n
		e = 58
		goto a
	}
	gH = 0
	cv = 58
	gI = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[79])))
	l8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[80])))
	l9 = m.Env.PyDict_SetItem(m, u, l7, l8)
	a = m.M
	if l9 < gH {
		f = cv
		g = gH
		h = u
		goto b
	}
	cw = 0
	gJ = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[74])))
	mb = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[81])))
	mc = m.Env.PyDict_SetItem(m, u, ma, mb)
	a = m.M
	if mc < cw {
		f = cv
		g = cw
		h = u
		goto b
	}
	bb = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[82])))
	me = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[77])))
	mf = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[24])))
	mg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[83])))
	ad = Fn3395(m, bb+755568, md, me, mf, mg)
	a = m.M
	if ad == 0 {
		f = cv
		g = cw
		h = u
		goto b
	}
	mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = u
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bc + 1
	if bc == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	gK = 0
	gL = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[24])))
	mj = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[82])))
	mk = m.Env.PyDict_SetItem(m, mi, mj, ad)
	a = m.M
	if !(gK <= mk) {
		i = 58
		j = 0
		k = ad
		l = gK
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gM {
		goto aD
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gN
	if gN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		c = b
		d = n
		e = 64
		goto a
	}
	gO = 0
	cx = 64
	gP = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[79])))
	mm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[80])))
	mn = m.Env.PyDict_SetItem(m, v, ml, mm)
	a = m.M
	if !(gO <= mn) {
		i = cx
		j = 0
		k = v
		l = gO
		goto c
	}
	cy = 0
	gQ = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[74])))
	mp = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[81])))
	mq = m.Env.PyDict_SetItem(m, v, mo, mp)
	a = m.M
	if !(cy <= mq) {
		i = cx
		j = cy
		k = v
		l = 0
		goto c
	}
	bd = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[84])))
	ms = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[77])))
	mt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[24])))
	mu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[85])))
	ae = Fn3395(m, bd+755584, mr, ms, mt, mu)
	a = m.M
	if ae == 0 {
		i = cx
		j = cy
		k = v
		l = 0
		goto c
	}
	mv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = v
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = be + 1
	if be == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	gR = 0
	gS = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[24])))
	mx = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[84])))
	my = m.Env.PyDict_SetItem(m, mw, mx, ae)
	a = m.M
	if !(gR <= my) {
		f = 64
		g = gR
		h = ae
		goto b
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gT {
		goto aE
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gU
	if gU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aE:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		c = b
		d = n
		e = 80
		goto a
	}
	gV = 0
	cz = 80
	gW = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[86])))
	mA = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[71])))
	mB = m.Env.PyDict_SetItem(m, w, mz, mA)
	a = m.M
	if mB < gV {
		f = cz
		g = gV
		h = w
		goto b
	}
	cA = 0
	gX = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[74])))
	mD = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[81])))
	mE = m.Env.PyDict_SetItem(m, w, mC, mD)
	a = m.M
	if mE < cA {
		f = cz
		g = cA
		h = w
		goto b
	}
	bf = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[87])))
	mG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[77])))
	mH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[24])))
	mI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[88])))
	af = Fn3395(m, bf+755600, mF, mG, mH, mI)
	a = m.M
	if af == 0 {
		f = cz
		g = cA
		h = w
		goto b
	}
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = w
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bg + 1
	if bg == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	gY = 0
	gZ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[24])))
	mL = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[87])))
	mM = m.Env.PyDict_SetItem(m, mK, mL, af)
	a = m.M
	if !(gY <= mM) {
		i = 80
		j = 0
		k = af
		l = gY
		goto c
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g0 {
		goto aF
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g1
	if g1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = b
		d = n
		e = 84
		goto a
	}
	g2 = 0
	cB = 84
	g3 = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[79])))
	mO = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[80])))
	mP = m.Env.PyDict_SetItem(m, x, mN, mO)
	a = m.M
	if !(g2 <= mP) {
		i = cB
		j = 0
		k = x
		l = g2
		goto c
	}
	cC = 0
	g4 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[74])))
	mR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[81])))
	mS = m.Env.PyDict_SetItem(m, x, mQ, mR)
	a = m.M
	if !(cC <= mS) {
		i = cB
		j = cC
		k = x
		l = 0
		goto c
	}
	bh = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[89])))
	mU = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[77])))
	mV = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[24])))
	mW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[90])))
	ag = Fn3395(m, bh+755616, mT, mU, mV, mW)
	a = m.M
	if ag == 0 {
		i = cB
		j = cC
		k = x
		l = 0
		goto c
	}
	mX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = x
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bi + 1
	if bi == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	g5 = 0
	g6 = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[24])))
	mZ = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[89])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, ag)
	a = m.M
	if !(g5 <= m0) {
		f = 84
		g = g5
		h = ag
		goto b
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g7 {
		goto aG
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g8
	if g8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aG:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = b
		d = n
		e = 92
		goto a
	}
	g9 = 0
	cD = 92
	ha = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[79])))
	m2 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[80])))
	m3 = m.Env.PyDict_SetItem(m, y, m1, m2)
	a = m.M
	if m3 < g9 {
		f = cD
		g = g9
		h = y
		goto b
	}
	cE = 0
	hb = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[74])))
	m5 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[81])))
	m6 = m.Env.PyDict_SetItem(m, y, m4, m5)
	a = m.M
	if m6 < cE {
		f = cD
		g = cE
		h = y
		goto b
	}
	bj = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[91])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[77])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[24])))
	na = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[92])))
	ah = Fn3395(m, bj+755632, m7, m8, m9, na)
	a = m.M
	if ah == 0 {
		f = cD
		g = cE
		h = y
		goto b
	}
	nb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = y
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bk + 1
	if bk == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	hc = 0
	hd = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[24])))
	nd = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[91])))
	ne = m.Env.PyDict_SetItem(m, nc, nd, ah)
	a = m.M
	if !(hc <= ne) {
		i = 92
		j = 0
		k = ah
		l = hc
		goto c
	}
	he = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < he {
		goto aH
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hf
	if hf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		c = b
		d = n
		e = 108
		goto a
	}
	hg = 0
	cF = 108
	hh = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[79])))
	ng = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[71])))
	nh = m.Env.PyDict_SetItem(m, z, nf, ng)
	a = m.M
	if !(hg <= nh) {
		i = cF
		j = 0
		k = z
		l = hg
		goto c
	}
	cG = 0
	hi = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[74])))
	nj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[81])))
	nk = m.Env.PyDict_SetItem(m, z, ni, nj)
	a = m.M
	if !(cG <= nk) {
		i = cF
		j = cG
		k = z
		l = 0
		goto c
	}
	bl = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[93])))
	nm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[77])))
	nn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[24])))
	no = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[94])))
	ai = Fn3395(m, bl+755648, nl, nm, nn, no)
	a = m.M
	if ai == 0 {
		i = cF
		j = cG
		k = z
		l = 0
		goto c
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = z
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm + 1
	if bm == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	hj = 0
	hk = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[24])))
	nr = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[93])))
	ns = m.Env.PyDict_SetItem(m, nq, nr, ai)
	a = m.M
	if !(hj <= ns) {
		f = 108
		g = hj
		h = ai
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hl {
		goto aI
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hm
	if hm != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c = b
		d = n
		e = 113
		goto a
	}
	hn = 0
	cH = 113
	ho = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[79])))
	nu = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[80])))
	nv = m.Env.PyDict_SetItem(m, A, nt, nu)
	a = m.M
	if nv < hn {
		f = cH
		g = hn
		h = A
		goto b
	}
	cI = 0
	hp = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[74])))
	nx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[81])))
	ny = m.Env.PyDict_SetItem(m, A, nw, nx)
	a = m.M
	if ny < cI {
		f = cH
		g = cI
		h = A
		goto b
	}
	bn = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[95])))
	nA = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[77])))
	nB = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[24])))
	nC = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[96])))
	aj = Fn3395(m, bn+755664, nz, nA, nB, nC)
	a = m.M
	if aj == 0 {
		f = cH
		g = cI
		h = A
		goto b
	}
	nD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = A
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	if bo == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	hq = 0
	hr = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[24])))
	nF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[95])))
	nG = m.Env.PyDict_SetItem(m, nE, nF, aj)
	a = m.M
	if !(hq <= nG) {
		i = 113
		j = 0
		k = aj
		l = hq
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hs {
		goto aJ
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ht
	if ht != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aJ:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		c = b
		d = n
		e = 134
		goto a
	}
	hu = 0
	cJ = 134
	hv = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[79])))
	nI = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[71])))
	nJ = m.Env.PyDict_SetItem(m, B, nH, nI)
	a = m.M
	if !(hu <= nJ) {
		i = cJ
		j = 0
		k = B
		l = hu
		goto c
	}
	cK = 0
	hw = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[74])))
	nL = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[81])))
	nM = m.Env.PyDict_SetItem(m, B, nK, nL)
	a = m.M
	if !(cK <= nM) {
		i = cJ
		j = cK
		k = B
		l = 0
		goto c
	}
	bp = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[97])))
	nO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[77])))
	nP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[24])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[98])))
	ak = Fn3395(m, bp+755680, nN, nO, nP, nQ)
	a = m.M
	if ak == 0 {
		i = cJ
		j = cK
		k = B
		l = 0
		goto c
	}
	nR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = B
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bq + 1
	if bq == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	hx = 0
	hy = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[24])))
	nT = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[97])))
	nU = m.Env.PyDict_SetItem(m, nS, nT, ak)
	a = m.M
	if !(hx <= nU) {
		f = 134
		g = hx
		h = ak
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hz {
		goto aK
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hA
	if hA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		c = b
		d = n
		e = 145
		goto a
	}
	hB = 0
	cL = 145
	hC = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[79])))
	nW = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[71])))
	nX = m.Env.PyDict_SetItem(m, C, nV, nW)
	a = m.M
	if nX < hB {
		f = cL
		g = hB
		h = C
		goto b
	}
	cM = 0
	hD = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[74])))
	nZ = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[81])))
	n0 = m.Env.PyDict_SetItem(m, C, nY, nZ)
	a = m.M
	if n0 < cM {
		f = cL
		g = cM
		h = C
		goto b
	}
	br = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[99])))
	n2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[77])))
	n3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[24])))
	n4 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[100])))
	al = Fn3395(m, br+755696, n1, n2, n3, n4)
	a = m.M
	if al == 0 {
		f = cL
		g = cM
		h = C
		goto b
	}
	n5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = C
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
	if bs == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	hE = 0
	hF = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[24])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[99])))
	n8 = m.Env.PyDict_SetItem(m, n6, n7, al)
	a = m.M
	if !(hE <= n8) {
		i = 145
		j = 0
		k = al
		l = hE
		goto c
	}
	hG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hG {
		goto aL
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hH
	if hH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aL:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		c = b
		d = n
		e = 156
		goto a
	}
	hI = 0
	cN = 156
	hJ = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[79])))
	oa = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[71])))
	ob = m.Env.PyDict_SetItem(m, D, n9, oa)
	a = m.M
	if !(hI <= ob) {
		i = cN
		j = 0
		k = D
		l = hI
		goto c
	}
	cO = 0
	hK = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[74])))
	od = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[81])))
	oe = m.Env.PyDict_SetItem(m, D, oc, od)
	a = m.M
	if !(cO <= oe) {
		i = cN
		j = cO
		k = D
		l = 0
		goto c
	}
	bt = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[101])))
	og = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[77])))
	oh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[24])))
	oi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[102])))
	am = Fn3395(m, bt+755712, of, og, oh, oi)
	a = m.M
	if am == 0 {
		i = cN
		j = cO
		k = D
		l = 0
		goto c
	}
	oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = D
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bu + 1
	if bu == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	hL = 0
	hM = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[24])))
	ol = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[101])))
	om = m.Env.PyDict_SetItem(m, ok, ol, am)
	a = m.M
	if !(hL <= om) {
		f = 156
		g = hL
		h = am
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hN {
		goto aM
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hO
	if hO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aM:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		c = b
		d = n
		e = 171
		goto a
	}
	hP = 0
	cP = 171
	hQ = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[79])))
	oo = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[71])))
	op = m.Env.PyDict_SetItem(m, E, on, oo)
	a = m.M
	if op < hP {
		f = cP
		g = hP
		h = E
		goto b
	}
	cQ = 0
	hR = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[74])))
	or = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[81])))
	os = m.Env.PyDict_SetItem(m, E, oq, or)
	a = m.M
	if os < cQ {
		f = cP
		g = cQ
		h = E
		goto b
	}
	bv = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[103])))
	ou = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[77])))
	ov = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[24])))
	ow = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[104])))
	an = Fn3395(m, bv+755728, ot, ou, ov, ow)
	a = m.M
	if an == 0 {
		f = cP
		g = cQ
		h = E
		goto b
	}
	ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = E
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bw + 1
	if bw == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	hS = 0
	hT = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[24])))
	oz = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[103])))
	oA = m.Env.PyDict_SetItem(m, oy, oz, an)
	a = m.M
	if !(hS <= oA) {
		i = 171
		j = 0
		k = an
		l = hS
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hU {
		goto aN
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hV
	if hV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aN:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		c = b
		d = n
		e = 186
		goto a
	}
	hW = 0
	cR = 186
	hX = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[105])))
	oC = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[71])))
	oD = m.Env.PyDict_SetItem(m, F, oB, oC)
	a = m.M
	if !(hW <= oD) {
		i = cR
		j = 0
		k = F
		l = hW
		goto c
	}
	cS = 0
	hY = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[74])))
	oF = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[81])))
	oG = m.Env.PyDict_SetItem(m, F, oE, oF)
	a = m.M
	if !(cS <= oG) {
		i = cR
		j = cS
		k = F
		l = 0
		goto c
	}
	bx = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[106])))
	oI = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[77])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[24])))
	oK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[107])))
	ao = Fn3395(m, bx+755744, oH, oI, oJ, oK)
	a = m.M
	if ao == 0 {
		i = cR
		j = cS
		k = F
		l = 0
		goto c
	}
	oL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = F
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by + 1
	if by == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	hZ = 0
	h0 = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[24])))
	oN = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[106])))
	oO = m.Env.PyDict_SetItem(m, oM, oN, ao)
	a = m.M
	if !(hZ <= oO) {
		f = 186
		g = hZ
		h = ao
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h1 {
		goto aO
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = h2
	if h2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aO:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		c = b
		d = n
		e = 198
		goto a
	}
	h3 = 0
	cT = 198
	h4 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[70])))
	oQ = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[71])))
	oR = m.Env.PyDict_SetItem(m, G, oP, oQ)
	a = m.M
	if oR < h3 {
		f = cT
		g = h3
		h = G
		goto b
	}
	cU = 0
	h5 = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[74])))
	oT = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[81])))
	oU = m.Env.PyDict_SetItem(m, G, oS, oT)
	a = m.M
	if oU < cU {
		f = cT
		g = cU
		h = G
		goto b
	}
	bz = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[108])))
	oW = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[77])))
	oX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[24])))
	oY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[109])))
	ap = Fn3395(m, bz+755760, oV, oW, oX, oY)
	a = m.M
	if ap == 0 {
		f = cT
		g = cU
		h = G
		goto b
	}
	oZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = G
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA + 1
	if bA == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	h6 = 0
	h7 = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[24])))
	o1 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[108])))
	o2 = m.Env.PyDict_SetItem(m, o0, o1, ap)
	a = m.M
	if !(h6 <= o2) {
		i = 198
		j = 0
		k = ap
		l = h6
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < h8 {
		goto aP
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = h9
	if h9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aP:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		c = b
		d = n
		e = 210
		goto a
	}
	ia = 0
	cV = 210
	ib = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[79])))
	o4 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[71])))
	o5 = m.Env.PyDict_SetItem(m, H, o3, o4)
	a = m.M
	if !(ia <= o5) {
		i = cV
		j = 0
		k = H
		l = ia
		goto c
	}
	cW = 0
	ic = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[74])))
	o7 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[81])))
	o8 = m.Env.PyDict_SetItem(m, H, o6, o7)
	a = m.M
	if !(cW <= o8) {
		i = cV
		j = cW
		k = H
		l = 0
		goto c
	}
	bB = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[110])))
	pa = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[77])))
	pb = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[24])))
	pc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[111])))
	aq = Fn3395(m, bB+755776, o9, pa, pb, pc)
	a = m.M
	if aq == 0 {
		i = cV
		j = cW
		k = H
		l = 0
		goto c
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = H
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
	if bC == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	id = 0
	ie = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[24])))
	pf = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[110])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, aq)
	a = m.M
	if !(id <= pg) {
		f = 210
		g = id
		h = aq
		goto b
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ig {
		goto aQ
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ih
	if ih != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aQ:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		goto d
	}
	ii = 0
	ij = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[24])))
	pi = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[112])))
	pj = m.Env.PyDict_SetItem(m, ph, pi, a3)
	a = m.M
	if !(ii <= pj) {
		f = 1
		g = ii
		h = a3
		goto b
	}
	ik = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ik {
		T = b
		goto g
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = il
	if il != 0 {
		T = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	T = b
	goto g
aV:
	pr = m.Env.PyErr_Occurred(m)
	a = m.M
	if pr != 0 {
		T = c
		goto g
	}
	ps = m.G1
	pt = m.G3
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	m.Env.PyErr_SetString(m, pu, ps+78178)
	a = m.M
	T = c
	goto g
aX:
	iC = 0
	goto aY
}
func Fn5838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iw, s2, b, e, ix, iy, s3, ga, s4, cI, iz, iA, s5, s6, s7, iB int32
	var aZ, s8, iC, s9, iD, ta, tb, cJ, ae, iE, iF, tc, iG, td, iH, te int32
	var tf, eT, cK, aw, ax, iI, tg, gb, th, cL, iJ, iK, ti, tj, tk, iL int32
	var a0, tl, iM, tm, iN, tn, to, cM, af, iO, iP, tp, iQ, tq, iR, tr int32
	var ts, eU, eV, aI, ay, iS, tt, gc, tu, cN, iT, iU, tv, tw, tx, iV int32
	var a1, ty, iW, tz, iX, tA, tB, cO, ab, iY, iZ, tC, i0, tD, i1, tE int32
	var tF, eW, gd, a2, ag, i2, tG, ge, tH, cP, i3, i4, tI, tJ, tK, i5 int32
	var a3, tL, i6, tM, i7, tN, tO, cQ, ah, i8, i9, tP, ja, tQ, jb, tR int32
	var tS, eX, jc, eY, eZ, e0, e1, e2, e3, e4, az, cR, aA, c, ai, e5 int32
	var gf, jd, je, tT, aF, cS, aB, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, aS, aT, gg, tU, x, jf, jg, tV, tW, jh, ji, e6, jj int32
	var tX, jk, gh, jl, jm, cT, tY, tZ, t0, t1, gi, jn, jo, jp, t2, t3 int32
	var t4, e7, jq, gj, jr, js, gk, jt, cU, cV, ju, jv, jw, aJ, jx, jy int32
	var t5, gl, b6, cW, jz, t6, t7, jA, jB, jC, jD, jE, g, d, jF, jG int32
	var jH, jI, jJ, t8, t9, jK, jL, jM, jN, jO, e8, ua, jP, gm, e9, h int32
	var jQ, jR, fa, fb, fc, aG, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var bn, bP, ub, uc, jS, ud, gn, jT, gp, jU, gq, jV, gr, jW, jX, ue int32
	var uf, ug, jY, jZ, uh, ui, f, cX, j0, j1, uj, j2, uk, j3, ul, um int32
	var bQ, gs, gt, un, uo, up, uq, j4, ur, us, j5, aU, j6, j7, ut, uu int32
	var uv, uw, j8, j9, ka, kb, kc, kd, ux, gu, uy, cY, ke, kf, uz, uA int32
	var uB, kg, bg, uC, uD, gv, gw, kh, ki, kj, kk, cZ, b7, kl, km, l int32
	var kn, ko, kp, kq, gx, kr, ks, uE, gy, kt, uF, ku, uG, kv, uH, uI int32
	var bh, kw, uJ, kx, uK, ky, uL, uM, b8, kz, kA, kB, kC, gz, kD, uN int32
	var kE, uO, kF, uP, uQ, aL, gA, kG, kH, uR, uS, aV, kI, gB, kJ, kK int32
	var kL, uT, uU, uV, uW, kM, kN, kO, kP, kQ, uX, uY, fd, kR, gC, fe int32
	var n, kS, kT, kU, uZ, gD, u0, c0, kV, kW, u1, u2, u3, kX, aW, b9 int32
	var gE, kY, u4, u5, u6, gF, gG, kZ, k0, k1, k2, ca, k3, c1, k4, aM int32
	var k5, k6, k7, k8, k9, la, c2, lb, u7, u8, lc, ld, le, ff, u9, lf int32
	var lg, lh, va, gH, fg, fh, fi, li, o, fj, c3, vb, vc, lj, bo, at int32
	var X, Y, v, t, r, q, aN, aX, vd, ve, lk, vf, gI, ll, gJ, lm int32
	var ln, gK, gL, lo, lp, vg, vh, vi, lq, lr, gM, p, ls, lt, vj, lu int32
	var vk, lv, vl, vm, j, lw, lx, ly, vn, gN, vo, c4, lz, lA, vp, vq int32
	var vr, lB, bi, vs, lC, vt, lD, vu, vv, k, gO, lE, lF, c5, vw, lG int32
	var vx, vy, vz, gP, vA, vB, lH, vC, vD, lI, vE, fk, gQ, lJ, lK, lL int32
	var lM, c6, vF, lN, gR, gS, gT, vG, vH, gU, lO, vI, gV, vJ, vK, lP int32
	var vL, vM, vN, vO, vP, vQ, vR, lQ, vS, vT, lR, vU, gW, vV, vW, vX int32
	var vY, vZ, v0, v1, gX, v2, v3, lS, v4, v5, v6, v7, v8, v9, lT, wa int32
	var fl, wb, lU, lV, wc, wd, we, wf, wg, wh, wi, fm, wj, lW, wk, wl int32
	var lX, wm, wn, wo, wp, wq, wr, ws, lY, gY, wt, wu, cb, lZ, i, l4 int32
	var l5, wv, ww, wx, wy, l6, l7, l8, bR, l9, wz, ma, wA, mb, wB, wC int32
	var bS, wD, wE, wF, wG, mc, wH, wI, md, me, mf, bp, mg, mh, wJ, wK int32
	var wL, mi, mj, bq, mk, ml, c7, gZ, u, mm, mn, mo, wM, g0, wN, c8 int32
	var mp, mq, wO, wP, wQ, mr, bj, wR, wS, g1, g2, ms, mt, mu, mv, cc int32
	var mw, bT, mx, wT, bU, my, cd, mz, mA, mB, mC, mD, mE, mF, mG, mH int32
	var g3, au, mI, mJ, mK, wU, wV, mL, mM, fn, mN, wW, mO, g4, mP, mQ int32
	var c9, wX, wY, wZ, w0, g5, mR, mS, mT, w1, w2, w3, fo, mU, g6, mV int32
	var mW, mX, g7, da, db, mY, mZ, g8, aK, m0, m1, w4, g9, bV, dc, m2 int32
	var w5, w6, m3, m4, m5, m6, m7, Z, aa, m8, m9, na, nb, nc, w7, ha int32
	var w8, dd, nd, ne, w9, xa, xb, nf, bk, xc, xd, hb, hc, ng, nh, ni int32
	var nj, ce, nk, bW, nl, xe, bX, nm, ac, nn, no, np, nq, nr, ns, nt int32
	var nu, nv, nw, nx, ny, de, s, hd, xf, xg, xh, xi, nz, xj, nA, xk int32
	var xl, bY, nB, xm, xn, xo, nC, nD, xp, nE, xq, nF, xr, xs, aO, he int32
	var nG, nH, xt, xu, ad, nI, hf, nJ, nK, nL, xv, xw, xx, xy, nM, nN int32
	var nO, bZ, nP, nQ, nR, nS, xz, xA, df, nT, aY, nU, xB, xC, xD, nV int32
	var nW, nX, xE, xF, xG, nY, nZ, xH, n0, xI, n1, xJ, xK, aP, n2, br int32
	var xL, xM, xN, xO, n3, n4, n5, n6, n7, n8, xP, n9, xQ, oa, xR, xS int32
	var b0, ob, oc, xT, xU, xV, od, oe, of, xW, xX, xY, xZ, og, x0, x1 int32
	var oh, aH, oi, oj, x2, x3, x4, x5, ok, x6, x7, ol, aQ, om, on, x8 int32
	var x9, ya, yb, oo, op, oq, yc, or, yd, hg, ye, dg, os, ot, yf, yg int32
	var yh, ou, bl, yi, yj, hh, hi, ov, ow, ox, oy, dh, cf, oz, oA, cg int32
	var oB, oC, oD, oE, oF, oG, yk, yl, ym, oH, oI, yn, hj, yo, di, oJ int32
	var oK, oL, yp, yq, yr, hk, ys, dj, hl, oM, oN, yt, hm, yu, dk, oO int32
	var oP, yv, yw, yx, oQ, bm, yy, yz, hn, ho, oR, oS, oT, oU, dl, ch int32
	var oV, oW, ci, oX, oY, oZ, o0, o1, o2, yA, yB, yC, o3, o4, o5, yD int32
	var yE, yF, yG, o6, yH, yI, o7, aR, o8, hp, yJ, yK, o9, pa, pb, dm int32
	var b1, pc, pd, pe, yL, yM, yN, yO, pf, fp, pg, yP, yQ, ph, aC, pi int32
	var pj, dn, hq, fq, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv int32
	var pw, px, py, pz, pA, pB, pC, pD, cj, ck, pE, pF, hr, hs, pG, pH int32
	var ht, hu, do, dp, dq, dr, ds, dt, pI, pJ, pK, yR, pL, pM, yS, yT int32
	var yU, pN, fr, fs, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, hK, hL, hM int32
	var pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, hN int32
	var hO, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, qy, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu int32
	var qz, qA, qB, qC, yV, qD, qE, yW, yX, yY, qF, qG, qH, qI, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, qJ, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, qK, qL, qM, qN, qO, iv int32
	var qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4 int32
	var q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk int32
	var rl, rm, rn, ro, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, rp, y, z, A, B int32
	var C, w, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, rq, rr, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, rs int32
	var rt, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, aD, aE, av, ru, rv, rw, rx, ry int32
	var rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO int32
	var rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, ex, r4, r5, fR, fS, b2, fT, b3, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, b4, b5, r6, r7 int32
	var r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn int32
	var so, sp, sq, sr, ss, st, su, sv, ey, ez, eA, f9, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, sw, sx, sy, sz, sA, sB int32
	var sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR int32
	var sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, eP, eQ int32
	var yZ, y0, eR, eS float64
	_, _, _, _, _, _ = t1, t4, w0, w3, yU, yY
	iw = 0
	s2 = m.G0
	b = s2 - 128
	m.G0 = b
	e = m.Env.PyList_New(m, iw)
	a = m.M
	if e != 0 {
		goto cs
	}
	ix = m.G1
	Fn5720(m, ix+19259, 168, ix+1906)
	a = m.M
	eP = b
	eQ = iw
m:
	m.G0 = eP + 128
	return eQ
cs:
	iy = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[113])))
	ga = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[114])))
	s4 = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, s3, ga, s4)
	a = m.M
	if cI == 0 {
		goto ct
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < iz {
		aZ = cI
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = iz + 1
	aZ = cI
ay:
	s8 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[115])))
	s9 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if iD == 0 {
		goto cu
	}
	ta = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, aZ, iC)
	a = m.M
	cJ = ta
cv:
	if cJ != 0 {
		goto cw
	}
	ae = 0
	hP = ae
	hQ = b
	hR = e
	hS = aZ
	hT = ae
	hU = 170
	hV = ae
	hW = ae
	hX = ae
	hY = ae
	hZ = ae
	h0 = ae
	h1 = ae
	h2 = ae
	h3 = ae
	h4 = ae
	h5 = ae
	h6 = ae
	h7 = ae
	h8 = ae
az:
	h9 = hP
	ia = hQ
	ib = hR
	ic = hS
	id = hT
	ie = hU
	ig = hV
	ih = hW
	ii = hX
	ij = hY
	ik = hZ
	il = h0
	im = h1
	in = h2
	io = h3
	ip = h4
	iq = h5
	ir = h6
	is = h7
	it = h8
	iu = 0
aA:
	qz = 0
	cl = h9
	cm = ia
	cn = qz
	co = ib
	cp = qz
	cq = ic
	cr = id
	cs = ie
	ct = ig
	cu = ih
	cv = ii
	cw = ij
	cx = ik
	cy = il
	cz = im
	cA = in
	cB = io
	cC = ip
	cD = iq
	cE = ir
	cF = is
	cG = it
	cH = iu
i:
	qJ = 0
	y = cl
	z = cm
	A = cn
	B = co
	C = cp
	w = cq
	D = cr
	E = cs
	F = ct
	G = cu
	H = cv
	I = cw
	J = cx
	K = cy
	L = cz
	N = cA
	O = cB
	P = cC
	Q = cD
	R = cE
	S = cF
	T = cG
	U = qJ
	V = qJ
	W = cH
c:
	rq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rq {
		goto aB
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rr
	if rr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	if D == 0 {
		dO = y
		dP = z
		dQ = A
		dR = B
		dS = C
		dT = E
		dU = F
		dV = G
		dW = H
		dX = I
		dY = J
		dZ = K
		d0 = L
		d1 = N
		d2 = O
		d3 = P
		d4 = Q
		d5 = R
		d6 = S
		d7 = T
		d8 = U
		d9 = V
		ea = W
		goto u
	}
	ft = y
	fu = z
	fv = A
	fw = B
	fx = C
	fy = D
	fz = E
	fA = F
	fB = G
	fC = H
	fD = I
	fE = J
	fF = K
	fG = L
	fH = N
	fI = O
	fJ = P
	fK = Q
	fL = R
	fM = S
	fN = T
	fO = U
	fP = V
	fQ = W
cx:
	rs = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < rs {
		dO = ft
		dP = fu
		dQ = fv
		dR = fw
		dS = fx
		dT = fz
		dU = fA
		dV = fB
		dW = fC
		dX = fD
		dY = fE
		dZ = fF
		d0 = fG
		d1 = fH
		d2 = fI
		d3 = fJ
		d4 = fK
		d5 = fL
		d6 = fM
		d7 = fN
		d8 = fO
		d9 = fP
		ea = fQ
		goto u
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = rt
	if rt != 0 {
		dO = ft
		dP = fu
		dQ = fv
		dR = fw
		dS = fx
		dT = fz
		dU = fA
		dV = fB
		dW = fC
		dX = fD
		dY = fE
		dZ = fF
		d0 = fG
		d1 = fH
		d2 = fI
		d3 = fJ
		d4 = fK
		d5 = fL
		d6 = fM
		d7 = fN
		d8 = fO
		d9 = fP
		ea = fQ
		goto u
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
	dO = ft
	dP = fu
	dQ = fv
	dR = fw
	dS = fx
	dT = fz
	dU = fA
	dV = fB
	dW = fC
	dX = fD
	dY = fE
	dZ = fF
	d0 = fG
	d1 = fH
	d2 = fI
	d3 = fJ
	d4 = fK
	d5 = fL
	d6 = fM
	d7 = fN
	d8 = fO
	d9 = fP
	ea = fQ
u:
	if ea == 0 {
		fR = dO
		fS = dP
		b2 = dQ
		fT = dR
		b3 = dS
		fU = dT
		fV = dU
		fW = dV
		fX = dW
		fY = dX
		fZ = dY
		f0 = dZ
		f1 = d0
		f2 = d1
		f3 = d2
		f4 = d3
		f5 = d4
		f6 = d5
		f7 = d6
		f8 = d7
		b4 = d8
		b5 = d9
		goto v
	}
	eb = dO
	ec = dP
	ed = dQ
	ee = dR
	ef = dS
	eg = dT
	eh = dU
	ei = dV
	ej = dW
	ek = dX
	el = dY
	em = dZ
	en = d0
	eo = d1
	ep = d2
	eq = d3
	er = d4
	es = d5
	et = d6
	eu = d7
	ev = d8
	ew = d9
	ex = ea
aC:
	r4 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < r4 {
		fR = eb
		fS = ec
		b2 = ed
		fT = ee
		b3 = ef
		fU = eg
		fV = eh
		fW = ei
		fX = ej
		fY = ek
		fZ = el
		f0 = em
		f1 = en
		f2 = eo
		f3 = ep
		f4 = eq
		f5 = er
		f6 = es
		f7 = et
		f8 = eu
		b4 = ev
		b5 = ew
		goto v
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = r5
	if r5 != 0 {
		fR = eb
		fS = ec
		b2 = ed
		fT = ee
		b3 = ef
		fU = eg
		fV = eh
		fW = ei
		fX = ej
		fY = ek
		fZ = el
		f0 = em
		f1 = en
		f2 = eo
		f3 = ep
		f4 = eq
		f5 = er
		f6 = es
		f7 = et
		f8 = eu
		b4 = ev
		b5 = ew
		goto v
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
	fR = eb
	fS = ec
	b2 = ed
	fT = ee
	b3 = ef
	fU = eg
	fV = eh
	fW = ei
	fX = ej
	fY = ek
	fZ = el
	f0 = em
	f1 = en
	f2 = eo
	f3 = ep
	f4 = eq
	f5 = er
	f6 = es
	f7 = et
	f8 = eu
	b4 = ev
	b5 = ew
v:
	if b2 == 0 {
		goto w
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < r6 {
		goto w
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = r7
	if r7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
w:
	if b3 == 0 {
		goto x
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < r8 {
		goto x
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = r9
	if r9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	if b5 == 0 {
		goto y
	}
	sa = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < sa {
		goto y
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = sb
	if sb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
y:
	if b4 == 0 {
		goto z
	}
	sc = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < sc {
		goto z
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = sd
	if sd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
z:
	se = m.G1
	Fn5720(m, se+19259, fU, se+1906)
	a = m.M
	sf = fR
	sg = fS
	sh = fT
	si = fV
	sj = fW
	sk = fX
	sl = fY
	sm = fZ
	sn = f0
	so = f1
	sp = f2
	sq = f3
	sr = f4
	ss = f5
	st = f6
	su = f7
	sv = f8
cy:
	ey = sf
	ez = sg
	eA = 0
	f9 = sh
	eB = si
	eC = sj
	eD = sk
	eE = sl
	eF = sm
	eG = sn
	eH = so
	eI = sp
	eJ = sq
	eK = sr
	eL = ss
	eM = st
	eN = su
	eO = sv
cz:
	sw = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < sw {
		goto aD
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = sx
	if sx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
aD:
	if eB == 0 {
		goto A
	}
	sy = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < sy {
		goto A
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = sz
	if sz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
A:
	if eC == 0 {
		goto B
	}
	sA = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < sA {
		goto B
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = sB
	if sB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
B:
	if eD == 0 {
		goto C
	}
	sC = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < sC {
		goto C
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = sD
	if sD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
C:
	if ey == 0 {
		goto D
	}
	sE = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < sE {
		goto D
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = sF
	if sF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
D:
	if eE == 0 {
		goto E
	}
	sG = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < sG {
		goto E
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = sH
	if sH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
E:
	if eF == 0 {
		goto F
	}
	sI = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < sI {
		goto F
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = sJ
	if sJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
F:
	if eG == 0 {
		goto G
	}
	sK = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < sK {
		goto G
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = sL
	if sL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
G:
	if eH == 0 {
		goto H
	}
	sM = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < sM {
		goto H
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = sN
	if sN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
H:
	if eI == 0 {
		goto I
	}
	sO = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < sO {
		goto I
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = sP
	if sP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
I:
	if eJ == 0 {
		goto J
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < sQ {
		goto J
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = sR
	if sR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
J:
	if eK == 0 {
		goto K
	}
	sS = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < sS {
		goto K
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = sT
	if sT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
K:
	if eL == 0 {
		goto L
	}
	sU = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < sU {
		goto L
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = sV
	if sV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
L:
	if eM == 0 {
		goto M
	}
	sW = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < sW {
		goto M
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = sX
	if sX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
M:
	if eN == 0 {
		goto N
	}
	sY = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < sY {
		goto N
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = sZ
	if sZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
N:
	if eO == 0 {
		eP = ez
		eQ = eA
		goto m
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < s0 {
		eP = ez
		eQ = eA
		goto m
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = s1
	if s1 != 0 {
		eP = ez
		eQ = eA
		goto m
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	eP = ez
	eQ = eA
	goto m
aE:
	r3 = 0
	eb = rL
	ec = b
	ed = rM
	ee = e
	ef = rN
	eg = rO
	eh = rP
	ei = rQ
	ej = rR
	ek = rS
	el = rT
	em = rU
	en = rV
	eo = rW
	ep = rX
	eq = rY
	er = rZ
	es = r0
	et = r1
	eu = r2
	ev = r3
	ew = r3
	ex = aw
	goto aC
aF:
	rL = ru
	rM = rv
	rN = 0
	rO = rw
	rP = rx
	rQ = ry
	rR = rz
	rS = rA
	rT = rB
	rU = rC
	rV = rD
	rW = rE
	rX = rF
	rY = rG
	rZ = rH
	r0 = rI
	r1 = rJ
	r2 = rK
	goto aE
aG:
	av = 0
	ru = av
	rv = av
	rw = 171
	rx = av
	ry = av
	rz = av
	rA = av
	rB = av
	rC = av
	rD = av
	rE = av
	rF = av
	rG = av
	rH = av
	rI = av
	rJ = av
	rK = av
	goto aF
aH:
	aE = 0
	ru = aE
	rv = aI
	rw = 172
	rx = aE
	ry = aE
	rz = aE
	rA = aE
	rB = aE
	rC = aE
	rD = aE
	rE = aE
	rF = aE
	rG = aE
	rH = aE
	rI = aE
	rJ = aE
	rK = aE
	goto aF
aI:
	aD = 0
	rL = aD
	rM = aI
	rN = a2
	rO = 173
	rP = aD
	rQ = aD
	rR = aD
	rS = aD
	rT = aD
	rU = aD
	rV = aD
	rW = aD
	rX = aD
	rY = aD
	rZ = aD
	r0 = aD
	r1 = aD
	r2 = aD
	goto aE
e:
	rp = 0
	y = bs
	z = bt
	A = bu
	B = bv
	C = rp
	w = bw
	D = bx
	E = by
	F = bz
	G = bA
	H = bB
	I = bC
	J = bD
	K = bE
	L = bF
	N = bG
	O = bH
	P = bI
	Q = bJ
	R = bK
	S = bL
	T = bM
	U = rp
	V = bN
	W = bO
	goto c
aJ:
	bs = q3
	bt = q4
	bu = 0
	bv = q5
	bw = q6
	bx = q7
	by = q8
	bz = q9
	bA = ra
	bB = rb
	bC = rc
	bD = rd
	bE = re
	bF = rf
	bG = rg
	bH = rh
	bI = ri
	bJ = rj
	bK = rk
	bL = rl
	bM = rm
	bN = rn
	bO = ro
	goto e
aK:
	q3 = qK
	q4 = qL
	q5 = qM
	q6 = iv
	q7 = qN
	q8 = qO
	q9 = iv
	ra = qP
	rb = qQ
	rc = q2
	rd = q1
	re = q0
	rf = qZ
	rg = qR
	rh = qS
	ri = qT
	rj = qU
	rk = qV
	rl = qW
	rm = qX
	rn = qY
	ro = 0
	goto aJ
j:
	qK = dv
	qL = du
	qM = dw
	qN = dx
	qO = dy
	iv = dz
	qP = dA
	qQ = dB
	qR = dC
	qS = dD
	qT = dE
	qU = dF
	qV = dG
	qW = dH
	qX = dI
	qY = dJ
	qZ = dK
	q0 = dL
	q1 = dM
	q2 = dN
	goto aK
aL:
	cl = a4
	cm = b
	cn = qG
	co = e
	cp = b6
	cq = c
	cr = qH
	cs = jw
	ct = c
	cu = aT
	cv = aS
	cw = bf
	cx = be
	cy = bd
	cz = bc
	cA = a5
	cB = a6
	cC = a7
	cD = a8
	cE = a9
	cF = ba
	cG = bb
	cH = qI
	goto i
aM:
	qB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qB {
		goto aN
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qC
	if qC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aN:
	yV = Fn5822(m)
	a = m.M
	if yV != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qA
	qD = m.G1
	if b6 != 0 {
		goto cB
	}
	qE = 29282
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qD + qE
	yW = m.G34
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	yY = m.Env.PyErr_Format(m, yX, qD+56102, b+80)
	a = m.M
cA:
	qF = 0
	qG = qF
	qH = 0
	qI = qF
	goto aL
aO:
	du = b
	dv = qk
	dw = e
	dx = ql
	dy = qm
	dz = c
	dA = d
	dB = g
	dC = qn
	dD = qo
	dE = qp
	dF = qq
	dG = qr
	dH = qs
	dI = qt
	dJ = qu
	dK = qv
	dL = qw
	dM = qx
	dN = qy
	goto j
aP:
	qK = f
	qL = b
	qM = e
	qN = gt
	qO = qj
	iv = c
	qP = d
	qQ = g
	qR = ak
	qS = al
	qT = am
	qU = an
	qV = ao
	qW = ap
	qX = aq
	qY = h
	qZ = ar
	q0 = as
	q1 = aj
	q2 = aG
	goto aK
aQ:
	qj = 179
	goto aP
aR:
	qi = 0
	bs = f
	bt = b
	bu = gx
	bv = e
	bw = c
	bx = qi
	by = qf
	bz = c
	bA = d
	bB = g
	bC = qg
	bD = qh
	bE = as
	bF = ar
	bG = ak
	bH = al
	bI = am
	bJ = an
	bK = ao
	bL = ap
	bM = aq
	bN = h
	bO = qi
	goto e
aS:
	qf = qd
	qg = qe
	qh = aj
	goto aR
O:
	qd = hO
	qe = l
	goto aS
aT:
	qf = 185
	qg = l
	qh = n
	goto aR
aU:
	hN = 0
	y = f
	z = b
	A = hN
	B = e
	C = hN
	w = c
	D = p3
	E = 185
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p4
	L = p5
	N = p6
	O = p7
	P = p8
	Q = p9
	R = qa
	S = qb
	T = qc
	U = c2
	V = h
	W = hN
	goto c
aV:
	p2 = 0
	y = f
	z = b
	A = p2
	B = e
	C = p2
	w = c
	D = o
	E = pY
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = pZ
	N = p0
	O = X
	P = Y
	Q = v
	R = t
	S = r
	T = q
	U = c2
	V = h
	W = p1
	goto c
P:
	pY = hK
	pZ = hL
	p0 = hM
	p1 = 0
	goto aV
aW:
	hK = 187
	hL = j
	hM = at
	goto P
aX:
	pX = 0
	y = f
	z = b
	A = pW
	B = e
	C = pX
	w = c
	D = o
	E = gO
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = at
	O = X
	P = Y
	Q = v
	R = t
	S = r
	T = q
	U = c2
	V = h
	W = pX
	goto c
aY:
	hK = 192
	hL = j
	hM = u
	goto P
aZ:
	y = f
	z = b
	A = pP
	B = e
	C = pQ
	w = c
	D = o
	E = pR
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = pS
	P = pT
	Q = pU
	R = t
	S = r
	T = q
	U = 0
	V = h
	W = pV
	goto c
Q:
	pO = 0
	y = f
	z = b
	A = pO
	B = e
	C = hv
	w = c
	D = hw
	E = hx
	F = c
	G = d
	H = g
	I = hy
	J = hz
	K = hA
	L = hB
	N = hC
	O = hD
	P = hE
	Q = hF
	R = hG
	S = hH
	T = hI
	U = pO
	V = h
	W = hJ
	goto c
n:
	bs = f
	bt = b
	bu = au
	bv = e
	bw = c
	bx = o
	by = fr
	bz = c
	bA = d
	bB = g
	bC = l
	bD = n
	bE = p
	bF = j
	bG = u
	bH = X
	bI = Y
	bJ = v
	bK = t
	bL = r
	bM = q
	bN = h
	bO = fs
	goto e
a0:
	pJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < pJ {
		goto a1
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = pK
	if pK != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a1:
	yR = Fn5822(m)
	a = m.M
	if yR != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pI
	pL = m.G1
	if bV != 0 {
		goto cE
	}
	pM = 29282
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pL + pM
	yS = m.G34
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	yU = m.Env.PyErr_Format(m, yT, pL+56102, b+32)
	a = m.M
cD:
	pN = 0
	y = f
	z = b
	A = pN
	B = e
	C = bV
	w = c
	D = o
	E = g8
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = X
	P = Y
	Q = v
	R = t
	S = r
	T = q
	U = pN
	V = h
	W = 0
	goto c
k:
	q3 = f
	q4 = b
	q5 = e
	q6 = c
	q7 = o
	q8 = do
	q9 = c
	ra = d
	rb = g
	rc = l
	rd = n
	re = p
	rf = j
	rg = u
	rh = Z
	ri = aa
	rj = dp
	rk = dq
	rl = dr
	rm = ds
	rn = h
	ro = dt
	goto aJ
a2:
	do = 195
	dp = v
	dq = t
	dr = r
	ds = q
	dt = 0
	goto k
R:
	bs = f
	bt = b
	bu = s
	bv = e
	bw = c
	bx = o
	by = ht
	bz = c
	bA = d
	bB = g
	bC = l
	bD = n
	bE = p
	bF = j
	bG = u
	bH = Z
	bI = aa
	bJ = ac
	bK = t
	bL = r
	bM = q
	bN = h
	bO = hu
	goto e
a3:
	y = f
	z = b
	A = s
	B = e
	C = pG
	w = c
	D = o
	E = 206
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = ac
	R = t
	S = r
	T = q
	U = 0
	V = h
	W = pH
	goto c
S:
	pG = 0
	pH = hs
	goto a3
T:
	do = hr
	dp = ac
	dq = s
	dr = r
	ds = q
	dt = br
	goto k
a4:
	hv = pE
	hw = o
	hx = pF
	hy = l
	hz = n
	hA = p
	hB = j
	hC = u
	hD = Z
	hE = aa
	hF = ac
	hG = s
	hH = aH
	hI = aQ
	hJ = 0
	goto Q
h:
	do = cj
	dp = ac
	dq = s
	dr = aH
	ds = aQ
	dt = ck
	goto k
a5:
	cj = 214
	ck = br
	goto h
a6:
	cj = pD
	ck = 0
	goto h
a7:
	pC = 0
	y = f
	z = b
	A = pB
	B = e
	C = pz
	w = c
	D = o
	E = pA
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = ac
	R = s
	S = aH
	T = aQ
	U = pC
	V = h
	W = pC
	goto c
a8:
	cj = 215
	ck = br
	goto h
a9:
	cj = 216
	ck = br
	goto h
ba:
	if 1073741823 < hq {
		goto bb
	}
	px = hq + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = px
	if px != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bb:
	py = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < py {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = py + 1
cG:
	ey = pj
	ez = pi
	eA = dn
	f9 = dn
	eB = fq
	eC = pw
	eD = pv
	eE = pu
	eF = pt
	eG = ps
	eH = pr
	eI = pk
	eJ = pl
	eK = pm
	eL = pn
	eM = po
	eN = pp
	eO = pq
	goto cz
bc:
	ph = m.G1
	Fn5720(m, ph+19259, 170, ph+1906)
	a = m.M
	aC = 0
	sf = aC
	sg = b
	sh = e
	si = aC
	sj = aC
	sk = aC
	sl = aC
	sm = aC
	sn = aC
	so = aC
	sp = aC
	sq = aC
	sr = aC
	ss = aC
	st = aC
	su = aC
	sv = aC
	goto cy
ct:
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA == 0 {
		goto cH
	}
	s5 = m.G20
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_GivenExceptionMatches(m, iA, s6)
	a = m.M
	if s7 == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	iB = Fn5723(m, ga)
	a = m.M
	if iB == 0 {
		goto bc
	}
	aZ = iB
	goto ay
cu:
	tb = m.Env.PyObject_GetAttr(m, aZ, iC)
	a = m.M
	cJ = tb
	goto cv
cw:
	iE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iE {
		goto bd
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iF
	if iF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bd:
	tc = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[116])))
	td = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(td)+72))
	if iH == 0 {
		goto cI
	}
	te = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, l0, iG)
	a = m.M
	eT = te
cJ:
	if eT != 0 {
		goto cK
	}
	cK = 0
	eY = cK
	eZ = cK
	e0 = cJ
	e1 = 170
	e2 = cK
	e3 = cK
	e4 = cK
U:
	az = 0
	ft = az
	fu = b
	fv = eY
	fw = e
	fx = eZ
	fy = e0
	fz = e1
	fA = az
	fB = az
	fC = az
	fD = az
	fE = az
	fF = az
	fG = az
	fH = az
	fI = az
	fJ = az
	fK = az
	fL = az
	fM = az
	fN = az
	fO = e2
	fP = e3
	fQ = e4
	goto cx
cI:
	tf = m.Env.PyObject_GetAttr(m, l0, iG)
	a = m.M
	eT = tf
	goto cJ
cL:
	cR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cR != 0 {
		goto cM
	}
	aA = 0
	cl = aA
	cm = b
	cn = aI
	co = e
	cp = a2
	cq = eX
	cr = cQ
	cs = 173
	ct = aA
	cu = aA
	cv = aA
	cw = aA
	cx = aA
	cy = aA
	cz = aA
	cA = aA
	cB = aA
	cC = aA
	cD = aA
	cE = aA
	cF = aA
	cG = aA
	cH = aw
	goto i
cK:
	aw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aw == 0 {
		ax = 0
		hP = ax
		hQ = b
		hR = e
		hS = eT
		hT = cJ
		hU = 170
		hV = ax
		hW = ax
		hX = ax
		hY = ax
		hZ = ax
		h0 = ax
		h1 = ax
		h2 = ax
		h3 = ax
		h4 = ax
		h5 = ax
		h6 = ax
		h7 = ax
		h8 = ax
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = eT
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = cJ
	iI = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[113])))
	gb = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[114])))
	th = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, tg, gb, th)
	a = m.M
	if cL == 0 {
		goto cN
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iJ {
		a0 = cL
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = iJ + 1
	a0 = cL
be:
	tl = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[117])))
	tm = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(tm)+72))
	if iN == 0 {
		goto cO
	}
	tn = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, a0, iM)
	a = m.M
	cM = tn
cP:
	if cM != 0 {
		goto cQ
	}
	af = 0
	h9 = af
	ia = b
	ib = e
	ic = a0
	id = af
	ie = 171
	ig = af
	ih = af
	ii = af
	ij = af
	ik = af
	il = af
	im = af
	in = af
	io = af
	ip = af
	iq = af
	ir = af
	is = af
	it = af
	iu = aw
	goto aA
cN:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto cR
	}
	ti = m.G20
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = m.Env.PyErr_GivenExceptionMatches(m, iK, tj)
	a = m.M
	if tk == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	iL = Fn5723(m, gb)
	a = m.M
	if iL == 0 {
		goto aG
	}
	a0 = iL
	goto be
cO:
	to = m.Env.PyObject_GetAttr(m, a0, iM)
	a = m.M
	cM = to
	goto cP
cQ:
	iO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iO {
		goto bf
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iP
	if iP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bf:
	tp = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[118])))
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(tq)+72))
	if iR == 0 {
		goto cS
	}
	tr = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, l0, iQ)
	a = m.M
	eU = tr
cT:
	if eU != 0 {
		goto cU
	}
	eV = 0
	eY = eV
	eZ = eV
	e0 = cM
	e1 = 171
	e2 = eV
	e3 = eV
	e4 = aw
	goto U
cS:
	ts = m.Env.PyObject_GetAttr(m, l0, iQ)
	a = m.M
	eU = ts
	goto cT
cU:
	aI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aI == 0 {
		ay = 0
		h9 = ay
		ia = b
		ib = e
		ic = eU
		id = cM
		ie = 171
		ig = ay
		ih = ay
		ii = ay
		ij = ay
		ik = ay
		il = ay
		im = ay
		in = ay
		io = ay
		ip = ay
		iq = ay
		ir = ay
		is = ay
		it = ay
		iu = aw
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = eU
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = cM
	iS = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[113])))
	gc = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[114])))
	tu = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, tt, gc, tu)
	a = m.M
	if cN == 0 {
		goto cV
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < iT {
		a1 = cN
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = iT + 1
	a1 = cN
bg:
	ty = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[119])))
	tz = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(tz)+72))
	if iX == 0 {
		goto cW
	}
	tA = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, a1, iW)
	a = m.M
	cO = tA
cX:
	if cO != 0 {
		goto cY
	}
	ab = 0
	cl = ab
	cm = b
	cn = aI
	co = e
	cp = ab
	cq = a1
	cr = ab
	cs = 172
	ct = ab
	cu = ab
	cv = ab
	cw = ab
	cx = ab
	cy = ab
	cz = ab
	cA = ab
	cB = ab
	cC = ab
	cD = ab
	cE = ab
	cF = ab
	cG = ab
	cH = aw
	goto i
cV:
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU == 0 {
		goto cZ
	}
	tv = m.G20
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = m.Env.PyErr_GivenExceptionMatches(m, iU, tw)
	a = m.M
	if tx == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	iV = Fn5723(m, gc)
	a = m.M
	if iV == 0 {
		goto aH
	}
	a1 = iV
	goto bg
cW:
	tB = m.Env.PyObject_GetAttr(m, a1, iW)
	a = m.M
	cO = tB
	goto cX
cY:
	iY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iY {
		goto bh
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iZ
	if iZ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bh:
	tC = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[120])))
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(tD)+72))
	if i1 == 0 {
		goto c0
	}
	tE = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, l0, i0)
	a = m.M
	eW = tE
c1:
	if eW != 0 {
		goto c2
	}
	gd = 0
	eY = aI
	eZ = gd
	e0 = cO
	e1 = 172
	e2 = gd
	e3 = gd
	e4 = aw
	goto U
c0:
	tF = m.Env.PyObject_GetAttr(m, l0, i0)
	a = m.M
	eW = tF
	goto c1
c2:
	a2 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a2 == 0 {
		ag = 0
		cl = ag
		cm = b
		cn = aI
		co = e
		cp = ag
		cq = eW
		cr = cO
		cs = 172
		ct = ag
		cu = ag
		cv = ag
		cw = ag
		cx = ag
		cy = ag
		cz = ag
		cA = ag
		cB = ag
		cC = ag
		cD = ag
		cE = ag
		cF = ag
		cG = ag
		cH = aw
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = eW
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = cO
	i2 = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[113])))
	ge = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[114])))
	tH = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	cP = m.Env.X_PyDict_GetItem_KnownHash(m, tG, ge, tH)
	a = m.M
	if cP == 0 {
		goto c3
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < i3 {
		a3 = cP
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = i3 + 1
	a3 = cP
bi:
	tL = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[121])))
	tM = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(tM)+72))
	if i7 == 0 {
		goto c4
	}
	tN = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, a3, i6)
	a = m.M
	cQ = tN
c5:
	if cQ != 0 {
		goto c6
	}
	ah = 0
	cl = ah
	cm = b
	cn = aI
	co = e
	cp = a2
	cq = a3
	cr = ah
	cs = 173
	ct = ah
	cu = ah
	cv = ah
	cw = ah
	cx = ah
	cy = ah
	cz = ah
	cA = ah
	cB = ah
	cC = ah
	cD = ah
	cE = ah
	cF = ah
	cG = ah
	cH = aw
	goto i
c3:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto c7
	}
	tI = m.G20
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_GivenExceptionMatches(m, i4, tJ)
	a = m.M
	if tK == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c7:
	i5 = Fn5723(m, ge)
	a = m.M
	if i5 == 0 {
		goto aI
	}
	a3 = i5
	goto bi
c4:
	tO = m.Env.PyObject_GetAttr(m, a3, i6)
	a = m.M
	cQ = tO
	goto c5
c6:
	i8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < i8 {
		goto bj
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = i9
	if i9 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bj:
	tP = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[122])))
	tQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(tQ)+72))
	if jb == 0 {
		goto c8
	}
	tR = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, l0, ja)
	a = m.M
	eX = tR
c9:
	if eX != 0 {
		goto cL
	}
	jc = 0
	eY = aI
	eZ = a2
	e0 = cQ
	e1 = 173
	e2 = jc
	e3 = jc
	e4 = aw
	goto U
c8:
	tS = m.Env.PyObject_GetAttr(m, l0, ja)
	a = m.M
	eX = tS
	goto c9
cM:
	*(*int32)(unsafe.Add(a, uint32(cR)+20)) = eX
	*(*int32)(unsafe.Add(a, uint32(cR)+16)) = cQ
	c = m.Env.PyList_New(m, int32(4))
	a = m.M
	if c == 0 {
		ai = 0
		eb = ai
		ec = b
		ed = aI
		ee = e
		ef = a2
		eg = 169
		eh = ai
		ei = ai
		ej = ai
		ek = ai
		el = ai
		em = ai
		en = ai
		eo = ai
		ep = ai
		eq = ai
		er = ai
		es = ai
		et = ai
		eu = ai
		ev = ai
		ew = cR
		ex = aw
		goto aC
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(e5))) = aw
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gf {
		je = gf
		goto da
	}
	jd = gf + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = jd
	je = jd
da:
	tT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(1 <= tT) {
		aF = 0
		pi = b
		pj = aF
		dn = e
		hq = je
		fq = c
		pk = aF
		pl = aF
		pm = aF
		pn = aF
		po = aF
		pp = aF
		pq = aF
		pr = aF
		ps = aF
		pt = aF
		pu = aF
		pv = aF
		pw = aF
		goto ba
	}
	cS = b + 100
	aB = 0
	a4 = aB
	a5 = aB
	a6 = aB
	a7 = aB
	a8 = aB
	a9 = aB
	ba = aB
	bb = aB
	bc = aB
	bd = aB
	be = aB
	bf = aB
	aS = aB
	aT = aB
	gg = aB
db:
	tU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(tU+gg<<2)))
	jf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jf {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jf + 1
dc:
	jg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tV = m.G13
	if jg == tV {
		goto dd
	}
	tW = m.G11
	if jg != tW {
		goto de
	}
	jh = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if jh != 2 {
		cT = jh
		goto bk
	}
	ji = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < jj {
		jk = ji
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = jj + 1
	tX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	jk = tX
df:
	gh = *(*int32)(unsafe.Add(a, uint32(jk)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(gh)))
	if jl <= 1073741823 {
		js = jl
		gk = gh
		jt = e6
		goto bl
	}
	cU = gh
	cV = e6
bm:
	ju = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ju {
		g = cU
		d = cV
		goto o
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jv
	if jv == 0 {
		jC = x
		jD = cU
		jE = cV
		goto bn
	}
	g = cU
	d = cV
o:
	if aT == 0 {
		goto V
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jF {
		goto V
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jG
	if jG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
V:
	if aS == 0 {
		goto W
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jH {
		goto W
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jI
	if jI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
W:
	jJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t8 = m.G11
	if jJ == t8 {
		goto dg
	}
	t9 = m.G13
	if jJ != t9 {
		goto dh
	}
dg:
	jK = 0
	jL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jL {
		gm = jK
		e9 = jK
		h = g
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jL + 1
	jM = 0
	gm = jM
	e9 = jM
	h = g
bo:
	jQ = gg + 1
	jR = 16
	fa = d + jR
	fb = a4
	fc = gm
	aG = bf
	aj = be
	ak = a5
	al = a6
	am = a7
	an = a8
	ao = a9
	ap = ba
	aq = bb
	ar = bc
	as = bd
X:
	bn = fb
	bP = fc
di:
	if e9 != 0 {
		goto dj
	}
	ub = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uc = m.G11
	jS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ub != uc {
		goto dk
	}
	if jS <= bP {
		goto p
	}
	ud = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(ud+bP<<2)))
	jT = *(*int32)(unsafe.Add(a, uint32(gn)))
	if jT < 1073741824 {
		gq = gn
		jV = jT
		goto bp
	}
	gr = gn
bq:
	f = gr
	cX = bP + 1
dl:
	if bn == 0 {
		goto Y
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < j0 {
		goto Y
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = j1
	if j1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
Y:
	uj = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[123])))
	uk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(uk)+72))
	if j3 == 0 {
		goto dm
	}
	ul = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, f, j2)
	a = m.M
	bQ = ul
dn:
	gs = 177
	gt = 0
	if bQ == gt {
		qj = gs
		goto aP
	}
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[124])))
	up = m.Env.PyObject_GetOptionalAttr(m, bQ, uo, b+96)
	a = m.M
	if up != 0 {
		goto do
	}
	uq = m.G26
	j4 = *(*int32)(unsafe.Add(a, uint32(uq)))
	if 1073741823 < j4 {
		goto dp
	}
	ur = m.G26
	*(*int32)(unsafe.Add(a, uint32(ur))) = j4 + 1
dp:
	us = m.G26
	aU = us
dq:
	j6 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < j6 {
		goto br
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = j7
	if j7 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
br:
	ut = m.G26
	if aU == ut {
		goto bs
	}
	uu = m.G14
	if aU == uu {
		goto bs
	}
	uv = m.G5
	if aU != uv {
		goto dr
	}
bs:
	uw = m.G26
	ka = base.B2i32(aU == uw)
ds:
	kb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kb {
		goto bt
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kc
	if kc != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bt:
	if ka == 0 {
		bn = f
		bP = cX
		goto di
	}
	kd = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[113])))
	gu = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[125])))
	uy = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, ux, gu, uy)
	a = m.M
	if cY == 0 {
		goto dt
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ke {
		bg = cY
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ke + 1
	bg = cY
bu:
	uC = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	uD = m.G32
	if uC == uD {
		goto du
	}
	cZ = bg
	b7 = 0
	kl = cS
	km = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	l = Fn5718(m, cZ, kl, km)
	a = m.M
	if b7 == 0 {
		goto Z
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kn {
		goto Z
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ko
	if ko != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
Z:
	kp = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kp {
		goto bv
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kq
	if kq != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bv:
	gx = 0
	if l != 0 {
		goto dw
	}
	qd = 179
	qe = aG
	goto aS
dx:
	cj = 219
	ck = br
	goto h
bn:
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
	g = jD
	d = jE
	goto o
de:
	jw = 175
	aJ = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if aJ != 0 {
		goto dy
	}
	du = b
	dv = a4
	dw = e
	dx = 0
	dy = jw
	dz = c
	dA = aT
	dB = aS
	dC = a5
	dD = a6
	dE = a7
	dF = a8
	dG = a9
	dH = ba
	dI = bb
	dJ = x
	dK = bc
	dL = bd
	dM = be
	dN = bf
	goto j
bl:
	*(*int32)(unsafe.Add(a, uint32(gk))) = js + 1
	cU = gk
	cV = jt
	goto bm
dz:
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < jq {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = jq + 1
dA:
	gj = *(*int32)(unsafe.Add(a, uint32(x)+20))
	jr = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741824 <= jr {
		cU = gj
		cV = e7
		goto bm
	}
	js = jr
	gk = gj
	jt = e7
	goto bl
bk:
	if cT < 3 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	tY = m.G1
	tZ = m.G34
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = m.Env.PyErr_Format(m, t0, tY+107363, b+48)
	a = m.M
	du = b
	dv = a4
	dw = e
	dx = 0
	dy = 175
	dz = c
	dA = aT
	dB = aS
	dC = a5
	dD = a6
	dE = a7
	dF = a8
	dG = a9
	dH = ba
	dI = bb
	dJ = x
	dK = bc
	dL = bd
	dM = be
	dN = bf
	goto j
dd:
	jm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if jm == 2 {
		goto dz
	}
	cT = jm
	goto bk
dB:
	gi = 0
	jn = 175
	if cT < gi {
		du = b
		dv = a4
		dw = e
		dx = gi
		dy = jn
		dz = c
		dA = aT
		dB = aS
		dC = a5
		dD = a6
		dE = a7
		dF = a8
		dG = a9
		dH = ba
		dI = bb
		dJ = x
		dK = bc
		dL = bd
		dM = be
		dN = bf
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cT
	jo = m.G1
	if cT == 1 {
		goto dC
	}
	jp = 29282
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jo + jp
	t2 = m.G34
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	t4 = m.Env.PyErr_Format(m, t3, jo+56102, b+64)
	a = m.M
	du = b
	dv = a4
	dw = e
	dx = gi
	dy = jn
	dz = c
	dA = aT
	dB = aS
	dC = a5
	dD = a6
	dE = a7
	dF = a8
	dG = a9
	dH = ba
	dI = bb
	dJ = x
	dK = bc
	dL = bd
	dM = be
	dN = bf
	goto j
dC:
	jp = 107899
	goto dD
dy:
	jx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jx {
		goto bw
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jy
	if jy != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bw:
	t5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(t5)+112))
	b6 = m.T0[gl].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	if b6 == 0 {
		qA = 0
		goto aM
	}
	cW = m.T0[gl].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	if cW == 0 {
		qA = 1
		goto aM
	}
	jz = 0
	t6 = m.T0[gl].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	t7 = Fn5819(m, t6, 2)
	a = m.M
	if !(jz <= t7) {
		qG = cW
		qH = jz
		qI = aJ
		goto aL
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jA {
		g = cW
		d = b6
		goto o
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jB
	if jB != 0 {
		g = cW
		d = b6
		goto o
	}
	jC = aJ
	jD = cW
	jE = b6
	goto bn
dh:
	jN = 176
	jO = 0
	e8 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if e8 == 0 {
		hP = a4
		hQ = b
		hR = e
		hS = c
		hT = jO
		hU = jN
		hV = c
		hW = d
		hX = g
		hY = bf
		hZ = be
		h0 = bd
		h1 = bc
		h2 = a5
		h3 = a6
		h4 = a7
		h5 = a8
		h6 = a9
		h7 = ba
		h8 = bb
		goto az
	}
	ua = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(ua)+112))
	if jP == 0 {
		qk = a4
		ql = jO
		qm = jN
		qn = a5
		qo = a6
		qp = a7
		qq = a8
		qr = a9
		qs = ba
		qt = bb
		qu = e8
		qv = bc
		qw = bd
		qx = be
		qy = bf
		goto aO
	}
	gm = -1
	e9 = jP
	h = e8
	goto bo
p:
	jY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jY {
		goto bx
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jZ
	if jZ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bx:
	uh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jQ < uh {
		a4 = bn
		a5 = ak
		a6 = al
		a7 = am
		a8 = an
		a9 = ao
		ba = ap
		bb = aq
		bc = ar
		bd = as
		be = aj
		bf = aG
		aS = g
		aT = d
		gg = jQ
		goto db
	}
	ui = *(*int32)(unsafe.Add(a, uint32(c)))
	pi = b
	pj = bn
	dn = e
	hq = ui
	fq = c
	pk = ak
	pl = al
	pm = am
	pn = an
	po = ao
	pp = ap
	pq = aq
	pr = ar
	ps = as
	pt = aj
	pu = aG
	pv = g
	pw = d
	goto ba
dj:
	jW = m.T0[e9].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if jW != 0 {
		f = jW
		cX = bP
		goto dl
	}
	jX = m.Env.PyErr_Occurred(m)
	a = m.M
	if jX == 0 {
		goto p
	}
	ue = m.G15
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	ug = Fn5742(m, jX, uf)
	a = m.M
	if ug != 0 {
		goto dE
	}
	qk = bn
	ql = 0
	qm = 176
	qn = ak
	qo = al
	qp = am
	qq = an
	qr = ao
	qs = ap
	qt = aq
	qu = h
	qv = ar
	qw = as
	qx = aj
	qy = aG
	goto aO
bp:
	*(*int32)(unsafe.Add(a, uint32(gq))) = jV + 1
	gr = gq
	goto bq
dk:
	if jS <= bP {
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(h+jR+bP<<2)))
	jU = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < jU {
		gr = gp
		goto bq
	}
	gq = gp
	jV = jU
	goto bp
dE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
dm:
	um = m.Env.PyObject_GetAttr(m, f, j2)
	a = m.M
	bQ = um
	goto dn
do:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j5 != 0 {
		aU = j5
		goto dq
	}
	bs = f
	bt = b
	bu = bQ
	bv = e
	bw = c
	bx = gt
	by = gs
	bz = c
	bA = d
	bB = g
	bC = aG
	bD = aj
	bE = as
	bF = ar
	bG = ak
	bH = al
	bI = am
	bJ = an
	bK = ao
	bL = ap
	bM = aq
	bN = h
	bO = 0
	goto e
dr:
	j8 = 0
	j9 = m.Env.PyObject_IsTrue(m, aU)
	a = m.M
	if j8 <= j9 {
		ka = j9
		goto ds
	}
	hv = aU
	hw = 0
	hx = gs
	hy = aG
	hz = aj
	hA = as
	hB = ar
	hC = ak
	hD = al
	hE = am
	hF = an
	hG = ao
	hH = ap
	hI = aq
	hJ = j8
	goto Q
dt:
	kf = m.Env.PyErr_Occurred(m)
	a = m.M
	if kf == 0 {
		goto dF
	}
	uz = m.G20
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	uB = m.Env.PyErr_GivenExceptionMatches(m, kf, uA)
	a = m.M
	if uB == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	kg = Fn5723(m, gu)
	a = m.M
	if kg == 0 {
		goto aQ
	}
	bg = kg
	goto bu
du:
	gv = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < kh {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = kh + 1
dG:
	ki = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ki {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = ki + 1
dH:
	kj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kj {
		goto by
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kk
	if kk != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
by:
	cZ = gv
	b7 = gw
	kl = b + 96
	km = 2
	goto dv
dw:
	if aG == 0 {
		goto aa
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kr {
		goto aa
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ks
	if ks != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aa:
	uE = m.G5
	if l != uE {
		goto dI
	}
	gy = m.G14
	kt = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741824 <= kt {
		n = gy
		goto ab
	}
	gC = kt
	fe = gy
bz:
	*(*int32)(unsafe.Add(a, uint32(fe))) = gC + 1
	n = fe
ab:
	if aj == 0 {
		goto ac
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kS {
		goto ac
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kT
	if kT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ac:
	kU = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[113])))
	gD = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[126])))
	u0 = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, uZ, gD, u0)
	a = m.M
	if c0 == 0 {
		goto dJ
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < kV {
		aW = c0
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = kV + 1
	aW = c0
bA:
	b9 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b9 != 0 {
		goto dK
	}
	gE = 0
	y = f
	z = b
	A = gx
	B = e
	C = gE
	w = c
	D = aW
	E = 185
	F = c
	G = d
	H = g
	I = l
	J = n
	K = as
	L = ar
	N = ak
	O = al
	P = am
	Q = an
	R = ao
	S = ap
	T = aq
	U = gE
	V = h
	W = gE
	goto c
dI:
	uF = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[123])))
	uG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(uG)+72))
	if kv == 0 {
		goto dL
	}
	uH = m.T0[kv].(func(*base.Module, int32, int32) int32)(m, f, ku)
	a = m.M
	bh = uH
dM:
	kw = 182
	if bh == 0 {
		hO = kw
		goto O
	}
	uJ = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[127])))
	uK = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(uK)+72))
	if ky == 0 {
		goto dN
	}
	uL = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, bh, kx)
	a = m.M
	b8 = uL
dO:
	if b8 != 0 {
		goto dP
	}
	bs = f
	bt = b
	bu = gx
	bv = e
	bw = c
	bx = 0
	by = kw
	bz = c
	bA = d
	bB = g
	bC = l
	bD = aj
	bE = as
	bF = ar
	bG = ak
	bH = al
	bI = am
	bJ = an
	bK = ao
	bL = ap
	bM = aq
	bN = h
	bO = bh
	goto e
dL:
	uI = m.Env.PyObject_GetAttr(m, f, ku)
	a = m.M
	bh = uI
	goto dM
dN:
	uM = m.Env.PyObject_GetAttr(m, bh, kx)
	a = m.M
	b8 = uM
	goto dO
dP:
	kz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kz {
		goto bB
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kA
	if kA != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bB:
	kB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kB {
		goto bC
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kC
	if kC != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bC:
	if b8 != l {
		goto dQ
	}
	gz = m.G14
	kD = *(*int32)(unsafe.Add(a, uint32(gz)))
	if kD < 1073741824 {
		gC = kD
		fe = gz
		goto bz
	}
	n = gz
	goto ab
dQ:
	uN = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[123])))
	uO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if kF == 0 {
		goto dR
	}
	uP = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, f, kE)
	a = m.M
	aL = uP
dS:
	gA = 183
	if aL == 0 {
		hO = gA
		goto O
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kG {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = kG + 1
dT:
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kH
	uR = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aV = m.Env.PyObject_VectorcallMethod(m, uS, b+96, int32(-2147483647), kH)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kI {
		goto ad
	}
	gB = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gB
	if gB != 0 {
		kK = gB
		goto dU
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kJ {
		goto ad
	}
	kK = kJ
dU:
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kL
	if kL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ad:
	if aV == 0 {
		hO = gA
		goto O
	}
	uT = m.G26
	if aV == uT {
		goto bD
	}
	uU = m.G14
	if aV == uU {
		goto bD
	}
	uV = m.G5
	if aV != uV {
		goto dV
	}
bD:
	uW = m.G26
	kO = base.B2i32(aV == uW)
dW:
	kP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kP {
		goto bE
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kQ
	if kQ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bE:
	uX = m.G26
	uY = m.G14
	if kO != 0 {
		goto dX
	}
	fd = uX
dY:
	kR = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < kR {
		n = fd
		goto ab
	}
	gC = kR
	fe = fd
	goto bz
dR:
	uQ = m.Env.PyObject_GetAttr(m, f, kE)
	a = m.M
	aL = uQ
	goto dS
dV:
	kM = 0
	kN = m.Env.PyObject_IsTrue(m, aV)
	a = m.M
	if kM <= kN {
		kO = kN
		goto dW
	}
	bs = f
	bt = b
	bu = aV
	bv = e
	bw = c
	bx = kM
	by = gA
	bz = c
	bA = d
	bB = g
	bC = l
	bD = aj
	bE = as
	bF = ar
	bG = ak
	bH = al
	bI = am
	bJ = an
	bK = ao
	bL = ap
	bM = aq
	bN = h
	bO = 0
	goto e
dX:
	fd = uY
	goto dY
dJ:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto dZ
	}
	u1 = m.G20
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = m.Env.PyErr_GivenExceptionMatches(m, kW, u2)
	a = m.M
	if u3 == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	kX = Fn5723(m, gD)
	a = m.M
	if kX == 0 {
		goto aT
	}
	aW = kX
	goto bA
dK:
	kY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kY {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = kY + 1
d0:
	u4 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	*(*int32)(unsafe.Add(a, uint32(u4))) = f
	u5 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	u6 = m.G32
	if u5 == u6 {
		goto d1
	}
	ca = 0
	k3 = -2147483647
	c1 = aW
	k4 = cS
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ca
	aM = Fn5718(m, c1, k4, k3)
	a = m.M
	if ca == 0 {
		goto ae
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < k5 {
		goto ae
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = k6
	if k6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ae:
	k7 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < k7 {
		goto bF
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = k8
	if k8 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bF:
	k9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < k9 {
		goto bG
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = la
	if la != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bG:
	c2 = 0
	if aM != 0 {
		goto d3
	}
	p3 = 0
	p4 = as
	p5 = ar
	p6 = ak
	p7 = al
	p8 = am
	p9 = an
	qa = ao
	qb = ap
	qc = aq
	goto aU
d1:
	gF = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < kZ {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = kZ + 1
d4:
	k0 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < k0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = k0 + 1
d5:
	k1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < k1 {
		goto bH
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = k2
	if k2 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bH:
	ca = gG
	k3 = 2
	c1 = gF
	k4 = b + 96
	goto d2
d3:
	lb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	u7 = m.G11
	if lb == u7 {
		goto d6
	}
	u8 = m.G13
	if lb != u8 {
		goto d7
	}
d6:
	lc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if lc <= 1073741823 {
		goto d8
	}
	o = aM
	fj = 0
	c3 = 0
af:
	vb = m.G14
	vc = m.G26
	lj = base.B2i32(n == vc)
	bo = fj
	at = ak
	X = al
	Y = am
	v = an
	t = ao
	r = ap
	q = aq
	aN = ar
	aX = as
bI:
	if c3 != 0 {
		goto d9
	}
	vd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ve = m.G11
	lk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if vd != ve {
		goto ea
	}
	if lk <= bo {
		goto q
	}
	vf = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(vf+bo<<2)))
	ll = *(*int32)(unsafe.Add(a, uint32(gI)))
	if ll < 1073741824 {
		ln = ll
		gK = gI
		goto bJ
	}
	gL = gI
bK:
	gM = bo + 1
	p = gL
eb:
	if aX == 0 {
		goto ag
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ls {
		goto ag
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lt
	if lt != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ag:
	vj = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[123])))
	vk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(vk)+72))
	if lv == 0 {
		goto ec
	}
	vl = m.T0[lv].(func(*base.Module, int32, int32) int32)(m, p, lu)
	a = m.M
	j = vl
ed:
	if j != 0 {
		goto ee
	}
	hK = 186
	hL = aN
	hM = at
	goto P
bL:
	if 1073741823 < gH {
		o = fg
		fj = fh
		c3 = fi
		goto af
	}
	li = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = li
	if li != 0 {
		o = fg
		fj = fh
		c3 = fi
		goto af
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	o = fg
	fj = fh
	c3 = fi
	goto af
d7:
	ff = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	if ff != 0 {
		goto ef
	}
	lg = 0
eg:
	lh = 0
	y = f
	z = b
	A = lh
	B = e
	C = aM
	w = c
	D = lg
	E = 185
	F = c
	G = d
	H = g
	I = l
	J = n
	K = as
	L = ar
	N = ak
	O = al
	P = am
	Q = an
	R = ao
	S = ap
	T = aq
	U = c2
	V = h
	W = lh
	goto c
d8:
	ld = lc + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ld
	le = 0
	gH = ld
	fg = aM
	fh = le
	fi = le
	goto bL
eh:
	va = *(*int32)(unsafe.Add(a, uint32(aM)))
	gH = va
	fg = ff
	fh = -1
	fi = lf
	goto bL
ef:
	u9 = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(u9)+112))
	if lf != 0 {
		goto eh
	}
	lg = ff
	goto eg
q:
	lq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lq {
		fb = f
		fc = cX
		aG = l
		aj = n
		ak = at
		al = X
		am = Y
		an = v
		ao = t
		ap = r
		aq = q
		ar = aN
		as = aX
		goto X
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lr
	if lr != 0 {
		fb = f
		fc = cX
		aG = l
		aj = n
		ak = at
		al = X
		am = Y
		an = v
		ao = t
		ap = r
		aq = q
		ar = aN
		as = aX
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	fb = f
	fc = cX
	aG = l
	aj = n
	ak = at
	al = X
	am = Y
	an = v
	ao = t
	ap = r
	aq = q
	ar = aN
	as = aX
	goto X
d9:
	lo = m.T0[c3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if lo != 0 {
		gM = bo
		p = lo
		goto eb
	}
	lp = m.Env.PyErr_Occurred(m)
	a = m.M
	if lp == 0 {
		goto q
	}
	vg = m.G15
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	vi = Fn5742(m, lp, vh)
	a = m.M
	if vi != 0 {
		goto ei
	}
	p3 = o
	p4 = aX
	p5 = aN
	p6 = at
	p7 = X
	p8 = Y
	p9 = v
	qa = t
	qb = r
	qc = q
	goto aU
bJ:
	*(*int32)(unsafe.Add(a, uint32(gK))) = ln + 1
	gL = gK
	goto bK
ea:
	if lk <= bo {
		goto q
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(o+16+bo<<2)))
	lm = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < lm {
		gL = gJ
		goto bK
	}
	ln = lm
	gK = gJ
	goto bJ
ei:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ec:
	vm = m.Env.PyObject_GetAttr(m, p, lu)
	a = m.M
	j = vm
	goto ed
ee:
	if aN == 0 {
		goto ah
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lw {
		goto ah
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lx
	if lx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ah:
	ly = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[113])))
	gN = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[114])))
	vo = *(*int32)(unsafe.Add(a, uint32(gN)+12))
	c4 = m.Env.X_PyDict_GetItem_KnownHash(m, vn, gN, vo)
	a = m.M
	if c4 == 0 {
		goto ej
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lz {
		bi = c4
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = lz + 1
	bi = c4
bM:
	vs = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[119])))
	vt = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(vt)+72))
	if lD == 0 {
		goto ek
	}
	vu = m.T0[lD].(func(*base.Module, int32, int32) int32)(m, bi, lC)
	a = m.M
	k = vu
el:
	gO = 187
	if k != 0 {
		goto em
	}
	pY = gO
	pZ = j
	p0 = at
	p1 = bi
	goto aV
ej:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto en
	}
	vp = m.G20
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	vr = m.Env.PyErr_GivenExceptionMatches(m, lA, vq)
	a = m.M
	if vr == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	lB = Fn5723(m, gN)
	a = m.M
	if lB == 0 {
		goto aW
	}
	bi = lB
	goto bM
ek:
	vv = m.Env.PyObject_GetAttr(m, bi, lC)
	a = m.M
	k = vv
	goto el
em:
	lE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lE {
		goto bN
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lF
	if lF != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bN:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vw = m.G25
	if c5 != vw {
		goto eo
	}
	lG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vx = m.G25
	if lG != vx {
		goto ep
	}
	yZ = *(*float64)(unsafe.Add(a, uint32(k)+8))
	y0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	vy = m.G26
	if base.F64_ne(y0, yZ) != 0 {
		goto a
	}
	i = vy
b:
	l4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < l4 {
		goto bO
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l5
	if l5 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bO:
	wv = m.G26
	if i == wv {
		goto bP
	}
	ww = m.G14
	if i == ww {
		goto bP
	}
	wx = m.G5
	if i != wx {
		goto eq
	}
bP:
	wy = m.G26
	l8 = base.B2i32(i == wy)
er:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if l8 == 0 {
		goto es
	}
	if 1073741823 < bR {
		goto bQ
	}
	l9 = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = l9
	if l9 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bQ:
	wz = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[123])))
	wA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(wA)+72))
	if mb == 0 {
		goto et
	}
	wB = m.T0[mb].(func(*base.Module, int32, int32) int32)(m, f, ma)
	a = m.M
	bS = wB
eu:
	if bS != 0 {
		goto ev
	}
	me = 0
ew:
	mf = 0
	y = f
	z = b
	A = mf
	B = e
	C = mf
	w = c
	D = o
	E = 190
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = at
	O = X
	P = Y
	Q = v
	R = t
	S = r
	T = q
	U = c2
	V = h
	W = me
	goto c
ai:
	lZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < lZ {
		i = cb
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = lZ + 1
	i = cb
	goto b
aj:
	wu = m.G14
	cb = wu
	goto ai
ak:
	wt = m.G26
	if gY == 0 {
		cb = wt
		goto ai
	}
	goto aj
d:
	lY = m.Env.PyObject_RichCompare(m, d, k, int32(2))
	a = m.M
	if lY != 0 {
		i = lY
		goto b
	}
	pW = k
	goto aX
ex:
	wr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ws = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gY = wr - ws
	goto ak
a:
	wq = m.G14
	i = wq
	goto b
eo:
	vC = m.G27
	if c5 != vC {
		goto ey
	}
	vD = m.G26
	if d == k {
		i = vD
		goto b
	}
	lI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vE = m.G27
	if lI != vE {
		goto ez
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fk != gQ {
		goto eA
	}
	c6 = int32(uint32(fk) >> 3)
eB:
	vF = m.G26
	if c6 == 0 {
		cb = vF
		goto ai
	}
	if c6 == 1 {
		goto ex
	}
	lN = c6 << 2
	gR = c6
	gS = d + 8 + lN
	gT = k + lN + 8
eC:
	vG = *(*int32)(unsafe.Add(a, uint32(gS)))
	vH = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = vG - vH
	if uint32(gR) < 2 {
		gY = gU
		goto ak
	}
	lO = -4
	if gU == 0 {
		gR = gR + -1
		gS = gS + lO
		gT = gT + lO
		goto eC
	}
	gY = gU
	goto ak
ep:
	vz = m.G27
	if lG != vz {
		goto d
	}
	eR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(gP) {
		goto eD
	}
	vA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	vB = m.G26
	if base.F64_ne(eR, base.F64_convert_i32_s(vA*(1-gP&3))) != 0 {
		goto a
	}
	i = vB
	goto b
eD:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(eR)<<1) {
		goto a
	}
	lH = gP & 3
	if base.F64_ge(eR, float64(0)) == 0 {
		goto eE
	}
	if 1 < uint32(lH) {
		goto a
	}
	if base.F64_lt(eR, float64(1.073741824e+09)) == 0 {
		goto d
	}
	goto a
eE:
	if lH == 0 {
		goto a
	}
	if base.F64_gt(eR, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto a
ey:
	vL = m.G33
	if c5 != vL {
		goto eF
	}
	vM = m.G26
	if d == k {
		i = vM
		goto b
	}
	vN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vO = m.G33
	if vN != vO {
		goto d
	}
	vP = m.G14
	vQ = m.G26
	vR = m.Env.PyUnicode_Equal(m, d, k)
	a = m.M
	if vR != 0 {
		goto eG
	}
	lQ = vP
eH:
	i = lQ
	goto b
ez:
	vI = m.G25
	if lI != vI {
		goto d
	}
	eS = *(*float64)(unsafe.Add(a, uint32(k)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(gV) {
		goto eI
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	vK = m.G26
	if base.F64_ne(eS, base.F64_convert_i32_s(vJ*(1-gV&3))) != 0 {
		goto a
	}
	i = vK
	goto b
eA:
	lJ = 3
	lK = fk & lJ
	if lK != gQ&lJ {
		goto aj
	}
	lL = 3
	lM = int32(uint32(fk) >> (uint(lL) % 32))
	if base.B2i32(lM-int32(uint32(gQ)>>(uint(lL)%32)) != 0)&base.B2i32(lK != 1) != 0 {
		goto aj
	}
	c6 = lM
	goto eB
eI:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(eS)<<1) {
		goto a
	}
	lP = gV & 3
	if base.F64_ge(eS, float64(0)) == 0 {
		goto eJ
	}
	if 1 < uint32(lP) {
		goto a
	}
	if base.F64_lt(eS, float64(1.073741824e+09)) != 0 {
		goto a
	}
	goto d
eJ:
	if lP == 0 {
		goto a
	}
	if base.F64_gt(eS, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto a
eF:
	vS = m.G42
	if c5 != vS {
		goto eK
	}
	vT = m.G26
	if d == k {
		i = vT
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vU = m.G42
	if lR != vU {
		goto eL
	}
	gW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gW != vV {
		goto a
	}
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if vW != vX {
		goto a
	}
	vY = m.G26
	if gW == 1 {
		i = vY
		goto b
	}
	vZ = m.G26
	v0 = m.Env.Memcmp(m, fa, k+16, gW)
	a = m.M
	if v0 != 0 {
		goto a
	}
	i = vZ
	goto b
eG:
	lQ = vQ
	goto eH
eK:
	v8 = m.G38
	if c5 != v8 {
		goto d
	}
	v9 = m.G26
	if d == k {
		i = v9
		goto b
	}
	lT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	wa = m.G38
	if lT != wa {
		goto eM
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	wb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fl != wb {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(k)+20))
	lV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	wc = m.G26
	if fl == 0 {
		i = wc
		goto b
	}
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(lV))))
	we = int32(*(*uint8)(unsafe.Add(a, uint32(lU))))
	if wd != we {
		goto a
	}
	wf = m.G26
	if fl == 1 {
		i = wf
		goto b
	}
	wg = m.G26
	wh = m.Env.Memcmp(m, lV, lU, fl)
	a = m.M
	if wh != 0 {
		goto a
	}
	i = wg
	goto b
eL:
	v1 = m.G38
	if lR != v1 {
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gX != v2 {
		goto a
	}
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	lS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(lS))))
	if v3 != v4 {
		goto a
	}
	v5 = m.G26
	if gX == 1 {
		i = v5
		goto b
	}
	v6 = m.G26
	v7 = m.Env.Memcmp(m, fa, lS, gX)
	a = m.M
	if v7 != 0 {
		goto a
	}
	i = v6
	goto b
eM:
	wi = m.G42
	if lT != wi {
		goto d
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	wj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fm != wj {
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	wk = m.G26
	if fm == 0 {
		i = wk
		goto b
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	lX = k + 16
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(lX))))
	if wl != wm {
		goto a
	}
	wn = m.G26
	if fm == 1 {
		i = wn
		goto b
	}
	wo = m.G26
	wp = m.Env.Memcmp(m, lW, lX, fm)
	a = m.M
	if wp == 0 {
		i = wo
		goto b
	}
	goto a
eq:
	l6 = 0
	l7 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if l6 <= l7 {
		l8 = l7
		goto er
	}
	bs = f
	bt = b
	bu = l6
	bv = e
	bw = c
	bx = o
	by = gO
	bz = c
	bA = d
	bB = g
	bC = l
	bD = n
	bE = p
	bF = j
	bG = at
	bH = X
	bI = Y
	bJ = v
	bK = t
	bL = r
	bM = q
	bN = h
	bO = i
	goto e
f:
	if at == 0 {
		goto al
	}
	mm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mm {
		goto al
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mn
	if mn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
al:
	mo = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[113])))
	g0 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[129])))
	wN = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	c8 = m.Env.X_PyDict_GetItem_KnownHash(m, wM, g0, wN)
	a = m.M
	if c8 == 0 {
		goto eN
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mp {
		bj = c8
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = mp + 1
	bj = c8
bR:
	wR = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	wS = m.G32
	if wR == wS {
		goto eO
	}
	cc = bj
	mw = -2147483647
	bT = 0
	mx = cS
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	wT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[130])))
	if bU == 0 {
		mG = cc
		mH = bT
		goto eQ
	}
	my = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < my {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = my + 1
eR:
	cd = m.Env.PyObject_Vectorcall(m, cc, mx, mw, bU)
	a = m.M
	if bT == 0 {
		goto am
	}
	mz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < mz {
		goto am
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = mA
	if mA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
am:
	mB = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < mB {
		goto bS
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = mC
	if mC != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bS:
	mD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < mD {
		goto bT
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = mE
	if mE != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bT:
	if cd != 0 {
		goto eS
	}
	mF = 0
	mG = mF
	mH = mF
eQ:
	pP = mG
	pQ = 0
	pR = 192
	pS = X
	pT = Y
	pU = v
	pV = mH
	goto aZ
bU:
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
	u = gZ
	goto f
bV:
	mg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mg {
		goto bW
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = mh
	if mh != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bW:
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[131])))
	wL = m.Env.PyObject_GetOptionalAttr(m, j, wK, b+96)
	a = m.M
	if wL != 0 {
		goto eT
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mi {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = mi + 1
eU:
	bq = bp
eV:
	mk = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mk {
		goto bX
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ml
	if ml != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bX:
	c7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c7 {
		u = bq
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c7 + 1
	if c7 == 1073741823 {
		u = bq
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c7
	if c7 != 0 {
		u = bq
		goto f
	}
	gZ = bq
	goto bU
ev:
	wD = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[131])))
	wF = m.Env.PyObject_GetOptionalAttr(m, bS, wE, b+96)
	a = m.M
	if wF != 0 {
		goto eW
	}
	wG = m.G26
	mc = *(*int32)(unsafe.Add(a, uint32(wG)))
	if 1073741823 < mc {
		goto eX
	}
	wH = m.G26
	*(*int32)(unsafe.Add(a, uint32(wH))) = mc + 1
eX:
	wI = m.G26
	bp = wI
	goto bV
es:
	if 1073741823 < bR {
		u = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bR + 1
	if bR == 1073741823 {
		u = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR == 0 {
		gZ = i
		goto bU
	}
	u = i
	goto f
et:
	wC = m.Env.PyObject_GetAttr(m, f, ma)
	a = m.M
	bS = wC
	goto eu
eW:
	md = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if md != 0 {
		bp = md
		goto bV
	}
	me = bS
	goto ew
eT:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if mj == 0 {
		pW = bp
		goto aX
	}
	bq = mj
	goto eV
eN:
	mq = m.Env.PyErr_Occurred(m)
	a = m.M
	if mq == 0 {
		goto eY
	}
	wO = m.G20
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	wQ = m.Env.PyErr_GivenExceptionMatches(m, mq, wP)
	a = m.M
	if wQ == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	mr = Fn5723(m, g0)
	a = m.M
	if mr == 0 {
		goto aY
	}
	bj = mr
	goto bR
eO:
	g1 = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ms = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < ms {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = ms + 1
eZ:
	mt = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < mt {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = mt + 1
e0:
	mu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mu {
		goto bY
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mv
	if mv != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bY:
	cc = g1
	mw = 2
	bT = g2
	mx = b + 96
	goto eP
eS:
	g3 = 0
	au = Fn5839(m, cd, g3, g3)
	a = m.M
	if au == 0 {
		hv = cd
		hw = o
		hx = 194
		hy = l
		hz = n
		hA = p
		hB = j
		hC = u
		hD = X
		hE = Y
		hF = v
		hG = t
		hH = r
		hI = q
		hJ = g3
		goto Q
	}
	mI = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mI {
		goto bZ
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = mJ
	if mJ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bZ:
	mK = *(*int32)(unsafe.Add(a, uint32(au)+4))
	wU = m.G13
	if mK == wU {
		goto e1
	}
	wV = m.G11
	if mK != wV {
		goto e2
	}
	mL = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if mL != 2 {
		c9 = mL
		goto b0
	}
	mM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mN {
		mO = mM
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = mN + 1
	wW = *(*int32)(unsafe.Add(a, uint32(au)+12))
	mO = wW
e3:
	g4 = *(*int32)(unsafe.Add(a, uint32(mO)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(g4)))
	if mP <= 1073741823 {
		mW = mP
		mX = fn
		g7 = g4
		goto b1
	}
	da = fn
	db = g4
b2:
	mY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mY {
		Z = da
		aa = db
		goto r
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mZ
	if mZ == 0 {
		m5 = au
		m6 = da
		m7 = db
		goto b3
	}
	Z = da
	aa = db
r:
	if X == 0 {
		goto an
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < m8 {
		goto an
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = m9
	if m9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	if Y == 0 {
		goto ao
	}
	na = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < na {
		goto ao
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nb
	if nb != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ao:
	nc = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[113])))
	ha = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[132])))
	w8 = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	dd = m.Env.X_PyDict_GetItem_KnownHash(m, w7, ha, w8)
	a = m.M
	if dd == 0 {
		goto e4
	}
	nd = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nd {
		bk = dd
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = nd + 1
	bk = dd
b4:
	xc = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	xd = m.G32
	if xc == xd {
		goto e5
	}
	ce = bk
	nk = -2147483648
	bW = 0
	nl = b + 96 | 4
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	xe = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[133])))
	if bX != 0 {
		goto e7
	}
	nu = ce
	nv = bW
e8:
	nw = 0
	y = f
	z = b
	A = nw
	B = e
	C = nu
	w = c
	D = o
	E = 195
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = v
	R = t
	S = r
	T = q
	U = nv
	V = h
	W = nw
	goto c
b3:
	m.Env.X_Py_Dealloc(m, m5)
	a = m.M
	Z = m6
	aa = m7
	goto r
e2:
	g8 = 192
	aK = m.Env.PyObject_GetIter(m, au)
	a = m.M
	if aK != 0 {
		goto e9
	}
	fr = g8
	fs = 0
	goto n
b1:
	*(*int32)(unsafe.Add(a, uint32(g7))) = mW + 1
	da = mX
	db = g7
	goto b2
fa:
	fo = *(*int32)(unsafe.Add(a, uint32(au)+16))
	mU = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mU {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = mU + 1
fb:
	g6 = *(*int32)(unsafe.Add(a, uint32(au)+20))
	mV = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741824 <= mV {
		da = fo
		db = g6
		goto b2
	}
	mW = mV
	mX = fo
	g7 = g6
	goto b1
b0:
	if c9 < 3 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	wX = m.G1
	wY = m.G34
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	w0 = m.Env.PyErr_Format(m, wZ, wX+107363, b)
	a = m.M
	fr = 192
	fs = 0
	goto n
e1:
	mQ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if mQ == 2 {
		goto fa
	}
	c9 = mQ
	goto b0
fc:
	g5 = 0
	mR = 192
	if c9 < g5 {
		fr = mR
		fs = g5
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c9
	mS = m.G1
	if c9 == 1 {
		goto fd
	}
	mT = 29282
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mS + mT
	w1 = m.G34
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	w3 = m.Env.PyErr_Format(m, w2, mS+56102, b+16)
	a = m.M
	fr = mR
	fs = g5
	goto n
fd:
	mT = 107899
	goto fe
e9:
	m0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < m0 {
		goto b5
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = m1
	if m1 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
b5:
	w4 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(w4)+112))
	bV = m.T0[g9].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	if bV == 0 {
		pI = 0
		goto a0
	}
	dc = m.T0[g9].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	if dc == 0 {
		pI = 1
		goto a0
	}
	m2 = 0
	w5 = m.T0[g9].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	w6 = Fn5819(m, w5, 2)
	a = m.M
	if !(m2 <= w6) {
		y = f
		z = b
		A = m2
		B = e
		C = bV
		w = c
		D = o
		E = g8
		F = c
		G = d
		H = g
		I = l
		J = n
		K = p
		L = j
		N = u
		O = X
		P = Y
		Q = v
		R = t
		S = r
		T = q
		U = dc
		V = h
		W = aK
		goto c
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < m3 {
		Z = bV
		aa = dc
		goto r
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = m4
	if m4 != 0 {
		Z = bV
		aa = dc
		goto r
	}
	m5 = aK
	m6 = bV
	m7 = dc
	goto b3
e4:
	ne = m.Env.PyErr_Occurred(m)
	a = m.M
	if ne == 0 {
		goto ff
	}
	w9 = m.G20
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_GivenExceptionMatches(m, ne, xa)
	a = m.M
	if xb == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ff:
	nf = Fn5723(m, ha)
	a = m.M
	if nf == 0 {
		goto a2
	}
	bk = nf
	goto b4
e5:
	hb = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ng = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < ng {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = ng + 1
fg:
	nh = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < nh {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = nh + 1
fh:
	ni = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ni {
		goto b6
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = nj
	if nj != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
b6:
	ce = hb
	nk = 1
	bW = hc
	nl = b + 96
	goto e6
fi:
	if v == 0 {
		goto ap
	}
	nx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nx {
		goto ap
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ny
	if ny != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	de = 204
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto fj
	}
	do = de
	dp = ac
	dq = t
	dr = r
	ds = q
	dt = 0
	goto k
e7:
	nm = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < nm {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = nm + 1
fk:
	ac = m.Env.PyObject_Vectorcall(m, ce, nl, nk, bX)
	a = m.M
	if bW == 0 {
		goto aq
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < nn {
		goto aq
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = no
	if no != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aq:
	np = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < np {
		goto b7
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = nq
	if nq != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
b7:
	nr = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < nr {
		goto b8
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ns
	if ns != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
b8:
	if ac != 0 {
		goto fi
	}
	nt = 0
	nu = nt
	nv = nt
	goto e8
fj:
	hd = 0
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[134])))
	xh = m.Env.PyDict_SetItem(m, s, xg, aa)
	a = m.M
	if xh < hd {
		ht = de
		hu = hd
		goto R
	}
	xi = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[135])))
	xj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(xj)+72))
	if nA == 0 {
		goto fl
	}
	xk = m.T0[nA].(func(*base.Module, int32, int32) int32)(m, d, nz)
	a = m.M
	bY = xk
fm:
	if bY != 0 {
		goto fn
	}
	ht = 205
	hu = hd
	goto R
fl:
	xl = m.Env.PyObject_GetAttr(m, d, nz)
	a = m.M
	bY = xl
	goto fm
fn:
	nB = 0
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[136])))
	xo = m.Env.PyDict_SetItem(m, s, xn, bY)
	a = m.M
	if !(nB <= xo) {
		pP = s
		pQ = bY
		pR = de
		pS = Z
		pT = aa
		pU = ac
		pV = nB
		goto aZ
	}
	nC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nC {
		goto b9
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = nD
	if nD != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
b9:
	xp = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[123])))
	xq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(xq)+72))
	if nF == 0 {
		goto fo
	}
	xr = m.T0[nF].(func(*base.Module, int32, int32) int32)(m, p, nE)
	a = m.M
	aO = xr
fp:
	he = 0
	if aO == he {
		hs = he
		goto S
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nG {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = nG + 1
fq:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nH
	xt = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	ad = m.Env.PyObject_VectorcallMethod(m, xu, b+96, int32(-2147483647), nH)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nI {
		goto ar
	}
	hf = nI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hf
	if hf != 0 {
		nK = hf
		goto fr
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nJ {
		goto ar
	}
	nK = nJ
fr:
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = nL
	if nL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ar:
	if ad == 0 {
		hs = he
		goto S
	}
	xv = m.G26
	if ad == xv {
		goto ca
	}
	xw = m.G14
	if ad == xw {
		goto ca
	}
	xx = m.G5
	if ad != xx {
		goto fs
	}
ca:
	xy = m.G26
	nO = base.B2i32(ad == xy)
ft:
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if nO == 0 {
		goto fu
	}
	if 1073741823 < bZ {
		goto cb
	}
	nP = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = nP
	if nP != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cb:
	if lj|base.B2i32(n == vb) != 0 {
		nS = lj
		goto fv
	}
	nQ = 0
	nR = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if nR < nQ {
		hs = nQ
		goto S
	}
	nS = nR
fv:
	xz = m.G26
	xA = m.G14
	if nS != 0 {
		goto fw
	}
	df = xz
fx:
	nT = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < nT {
		aY = df
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = nT + 1
	aY = df
l:
	nU = 0
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[137])))
	xD = m.Env.PyDict_SetItem(m, s, xC, aY)
	a = m.M
	if nU <= xD {
		goto fy
	}
	y = f
	z = b
	A = s
	B = e
	C = aY
	w = c
	D = o
	E = de
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = ac
	R = t
	S = r
	T = q
	U = 0
	V = h
	W = nU
	goto c
fo:
	xs = m.Env.PyObject_GetAttr(m, p, nE)
	a = m.M
	aO = xs
	goto fp
fs:
	nM = 0
	nN = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if nM <= nN {
		nO = nN
		goto ft
	}
	pG = nM
	pH = ad
	goto a3
fu:
	if 1073741823 < bZ {
		aY = ad
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bZ + 1
	if bZ == 1073741823 {
		aY = ad
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bZ
	if bZ != 0 {
		aY = ad
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aY = ad
	goto l
fw:
	df = xA
	goto fx
fy:
	nV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nV {
		goto cc
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nW
	if nW != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cc:
	nX = 0
	xE = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[138])))
	xG = m.Env.PyDict_SetItem(m, s, xF, ac)
	a = m.M
	if xG < nX {
		ht = de
		hu = nX
		goto R
	}
	if t == 0 {
		goto as
	}
	nY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nY {
		goto as
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nZ
	if nZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	xH = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[139])))
	xI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(xI)+72))
	if n1 == 0 {
		goto fz
	}
	xJ = m.T0[n1].(func(*base.Module, int32, int32) int32)(m, j, n0)
	a = m.M
	aP = xJ
fA:
	n2 = 209
	br = 0
	if aP == br {
		hr = n2
		goto T
	}
	xL = m.G26
	if aP == xL {
		goto cd
	}
	xM = m.G14
	if aP == xM {
		goto cd
	}
	xN = m.G5
	if aP != xN {
		goto fB
	}
cd:
	xO = m.G26
	n6 = base.B2i32(aP == xO)
fC:
	n7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < n7 {
		goto ce
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = n8
	if n8 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ce:
	if n6 == 0 {
		goto s
	}
	xP = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[139])))
	xQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oa = *(*int32)(unsafe.Add(a, uint32(xQ)+72))
	if oa == 0 {
		goto fD
	}
	xR = m.T0[oa].(func(*base.Module, int32, int32) int32)(m, j, n9)
	a = m.M
	b0 = xR
fE:
	ob = 210
	if b0 == 0 {
		hr = ob
		goto T
	}
	oc = 0
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[139])))
	xV = m.Env.PyDict_SetItem(m, s, xU, b0)
	a = m.M
	if oc <= xV {
		goto fF
	}
	od = 0
	y = f
	z = b
	A = b0
	B = e
	C = oc
	w = c
	D = o
	E = ob
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = ac
	R = s
	S = r
	T = q
	U = od
	V = h
	W = od
	goto c
fz:
	xK = m.Env.PyObject_GetAttr(m, j, n0)
	a = m.M
	aP = xK
	goto fA
fB:
	n3 = 0
	n4 = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if n3 <= n4 {
		n6 = n4
		goto fC
	}
	n5 = 0
	y = f
	z = b
	A = aP
	B = e
	C = n3
	w = c
	D = o
	E = n2
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = ac
	R = s
	S = r
	T = q
	U = n5
	V = h
	W = n5
	goto c
s:
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[140])))
	xY = m.Env.PyObject_GetOptionalAttr(m, j, xX, b+96)
	a = m.M
	if xY != 0 {
		goto fG
	}
	xZ = m.G5
	og = *(*int32)(unsafe.Add(a, uint32(xZ)))
	if 1073741823 < og {
		goto fH
	}
	x0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(x0))) = og + 1
fH:
	x1 = m.G5
	aH = x1
fI:
	if r == 0 {
		goto at
	}
	oi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < oi {
		goto at
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = oj
	if oj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	x2 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[141])))
	x4 = m.Env.PyObject_GetOptionalAttr(m, j, x3, b+96)
	a = m.M
	if x4 != 0 {
		goto fJ
	}
	x5 = m.G5
	ok = *(*int32)(unsafe.Add(a, uint32(x5)))
	if 1073741823 < ok {
		goto fK
	}
	x6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(x6))) = ok + 1
fK:
	x7 = m.G5
	aQ = x7
fL:
	if q == 0 {
		goto au
	}
	om = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < om {
		goto au
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = on
	if on != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	x8 = m.G26
	if aH == x8 {
		goto cf
	}
	x9 = m.G14
	if aH == x9 {
		goto cf
	}
	ya = m.G5
	if aH != ya {
		goto fM
	}
cf:
	yb = m.G26
	oq = base.B2i32(aH == yb)
fN:
	yc = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[113])))
	if oq == 0 {
		goto fO
	}
	yd = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[142])))
	ye = *(*int32)(unsafe.Add(a, uint32(hg)+12))
	dg = m.Env.X_PyDict_GetItem_KnownHash(m, or, hg, ye)
	a = m.M
	if dg == 0 {
		goto fP
	}
	os = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < os {
		bl = dg
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = os + 1
	bl = dg
cg:
	yi = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	yj = m.G32
	if yi == yj {
		goto fQ
	}
	dh = bl
	cf = 0
	oz = -2147483647
	oA = cS
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = Fn5718(m, dh, oA, oz)
	a = m.M
	if cf == 0 {
		goto av
	}
	oB = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < oB {
		goto av
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = oC
	if oC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
av:
	oD = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < oD {
		goto ch
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = oE
	if oE != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ch:
	oF = 214
	if cg == 0 {
		pD = oF
		goto a6
	}
	oG = 0
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[143])))
	ym = m.Env.PyDict_SetItem(m, s, yl, cg)
	a = m.M
	if ym < oG {
		pz = oG
		pA = oF
		pB = cg
		goto a7
	}
	oH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < oH {
		goto g
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = oI
	if oI == 0 {
		o5 = cg
		goto ci
	}
g:
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[144])))
	yF = m.Env.PyObject_GetOptionalAttr(m, j, yE, b+96)
	a = m.M
	if yF != 0 {
		goto fS
	}
	yG = m.G5
	o6 = *(*int32)(unsafe.Add(a, uint32(yG)))
	if 1073741823 < o6 {
		goto fT
	}
	yH = m.G5
	*(*int32)(unsafe.Add(a, uint32(yH))) = o6 + 1
fT:
	yI = m.G5
	dm = 0
	b1 = yI
t:
	pc = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pc {
		goto cj
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = pd
	if pd != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cj:
	if dm == 0 {
		goto ck
	}
	pe = 0
	yL = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[144])))
	yN = m.G26
	yO = m.Env.PyDict_SetItem(m, s, yM, yN)
	a = m.M
	if pe <= yO {
		goto ck
	}
	pE = pe
	pF = 218
	goto a4
fD:
	xS = m.Env.PyObject_GetAttr(m, j, n9)
	a = m.M
	b0 = xS
	goto fE
fF:
	oe = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < oe {
		goto s
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = of
	if of != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto s
fG:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if oh != 0 {
		aH = oh
		goto fI
	}
	hr = 211
	goto T
fJ:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ol != 0 {
		aQ = ol
		goto fL
	}
	do = 212
	dp = ac
	dq = s
	dr = aH
	ds = q
	dt = br
	goto k
fM:
	oo = 0
	op = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	if oo <= op {
		oq = op
		goto fN
	}
	pE = oo
	pF = 213
	goto a4
ci:
	m.Env.X_Py_Dealloc(m, o5)
	a = m.M
	goto g
fO:
	yn = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[145])))
	yo = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	di = m.Env.X_PyDict_GetItem_KnownHash(m, or, hj, yo)
	a = m.M
	if di == 0 {
		goto fU
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(di)))
	if oJ < 1073741824 {
		goto fV
	}
	if aQ != di {
		goto aw
	}
	goto g
fP:
	ot = m.Env.PyErr_Occurred(m)
	a = m.M
	if ot == 0 {
		goto fW
	}
	yf = m.G20
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	yh = m.Env.PyErr_GivenExceptionMatches(m, ot, yg)
	a = m.M
	if yh == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fW:
	ou = Fn5723(m, hg)
	a = m.M
	if ou == 0 {
		goto a5
	}
	bl = ou
	goto cg
fQ:
	hh = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ov = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < ov {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = ov + 1
fX:
	ow = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < ow {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = ow + 1
fY:
	ox = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ox {
		goto cl
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oy
	if oy != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cl:
	dh = hh
	cf = hi
	oz = 2
	oA = b + 96
	goto fR
aw:
	oN = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[113])))
	hm = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[142])))
	yu = *(*int32)(unsafe.Add(a, uint32(hm)+12))
	dk = m.Env.X_PyDict_GetItem_KnownHash(m, yt, hm, yu)
	a = m.M
	if dk == 0 {
		goto fZ
	}
	oO = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < oO {
		bm = dk
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = oO + 1
	bm = dk
cm:
	yy = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	yz = m.G32
	if yy == yz {
		goto f0
	}
	dl = bm
	ch = 0
	oV = -2147483647
	oW = cS
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ch
	ci = Fn5718(m, dl, oW, oV)
	a = m.M
	if ch == 0 {
		goto ax
	}
	oX = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < oX {
		goto ax
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = oY
	if oY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ax:
	oZ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < oZ {
		goto cn
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = o0
	if o0 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cn:
	o1 = 216
	if ci == 0 {
		pD = o1
		goto a6
	}
	o2 = 0
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[141])))
	yC = m.Env.PyDict_SetItem(m, s, yB, ci)
	a = m.M
	if yC < o2 {
		pz = o2
		pA = o1
		pB = ci
		goto a7
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < o3 {
		goto g
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = o4
	if o4 != 0 {
		goto g
	}
	o5 = ci
	goto ci
co:
	if 1073741823 < hl {
		goto cp
	}
	oM = hl + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = oM
	if oM != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	if aQ != dj {
		goto aw
	}
	goto g
fU:
	oL = m.Env.PyErr_Occurred(m)
	a = m.M
	if oL == 0 {
		goto f2
	}
	yp = m.G20
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	yr = m.Env.PyErr_GivenExceptionMatches(m, oL, yq)
	a = m.M
	if yr == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f2:
	hk = Fn5723(m, hj)
	a = m.M
	if hk == 0 {
		goto a8
	}
	ys = *(*int32)(unsafe.Add(a, uint32(hk)))
	dj = hk
	hl = ys
	goto co
fV:
	oK = oJ + 1
	*(*int32)(unsafe.Add(a, uint32(di))) = oK
	dj = di
	hl = oK
	goto co
cp:
	if aQ == dj {
		goto g
	}
	goto aw
fZ:
	oP = m.Env.PyErr_Occurred(m)
	a = m.M
	if oP == 0 {
		goto f3
	}
	yv = m.G20
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = m.Env.PyErr_GivenExceptionMatches(m, oP, yw)
	a = m.M
	if yx == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f3:
	oQ = Fn5723(m, hm)
	a = m.M
	if oQ == 0 {
		goto a9
	}
	bm = oQ
	goto cm
f0:
	hn = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	oR = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < oR {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = oR + 1
f4:
	oS = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < oS {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(hn))) = oS + 1
f5:
	oT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oT {
		goto cq
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oU
	if oU != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cq:
	dl = hn
	ch = ho
	oV = 2
	oW = b + 96
	goto f1
fS:
	o7 = 217
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		cj = o7
		ck = br
		goto h
	}
	o8 = m.G26
	hp = base.B2i32(aR == o8)
	if aR == o8 {
		dm = hp
		b1 = aR
		goto t
	}
	yJ = m.G14
	if aR == yJ {
		dm = hp
		b1 = aR
		goto t
	}
	yK = m.G5
	if aR == yK {
		dm = hp
		b1 = aR
		goto t
	}
	o9 = 0
	pa = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if o9 <= pa {
		dm = pa
		b1 = aR
		goto t
	}
	pb = 0
	y = f
	z = b
	A = aR
	B = e
	C = o9
	w = c
	D = o
	E = o7
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = ac
	R = s
	S = aH
	T = aQ
	U = pb
	V = h
	W = pb
	goto c
ck:
	pf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if pf <= fp {
		goto cr
	}
	if fp <= pf>>1 {
		goto cr
	}
	pg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pg {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = pg + 1
f6:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fp + 1
	yP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(yP+fp<<2))) = s
	bo = gM
	at = u
	X = Z
	Y = aa
	v = ac
	t = s
	r = aH
	q = aQ
	aN = j
	aX = p
	goto bI
cr:
	yQ = m.Env.PyList_Append(m, e, s)
	a = m.M
	if yQ != -1 {
		bo = gM
		at = u
		X = Z
		Y = aa
		v = ac
		t = s
		r = aH
		q = aQ
		aN = j
		aX = p
		goto bI
	}
	goto dx
cE:
	pM = 107899
	goto cF
cB:
	qE = 107899
	goto cC
}
func Fn8521(m *base.Module, l0 int32) int32 {
	a := m.M
	var dp, nN, b, e2, e3, nO, nP, bR, e4, e5, e6, e7, e8, e9, fa, nQ int32
	var fb, nR, fc, nS, nT, Y, dq, bh, fd, nU, nV, fe, nW, nX, nY, k int32
	var ff, fg, fh, nZ, fi, n0, n1, n2, dr, n3, n4, fj, fk, n5, ds, aX int32
	var fl, n6, fm, fn, fo, n7, n8, dt, du, fp, fq, n9, ax, bi, bj, fr int32
	var fs, ft, aY, aZ, O, P, fu, oa, ob, dv, fv, fw, fx, ay, fy, fz int32
	var fA, oc, cB, od, bS, fB, fC, oe, of, og, oh, oi, oj, fD, ok, ol int32
	var om, on, oo, fE, fF, fG, fH, fI, fJ, fK, op, fL, bT, oq, fM, or int32
	var os, fN, cC, fO, fP, fQ, ot, dw, ou, bU, fR, fS, ov, ow, ox, fT int32
	var dx, a0, oy, fU, oz, fV, oA, oB, Z, fW, fX, fY, fZ, oC, f0, oD int32
	var f1, oE, oF, aa, dy, f2, oG, oH, f3, oI, oJ, oK, g, f4, f5, f6 int32
	var oL, oM, oN, oO, oP, oQ, oR, bV, f7, f8, cD, oS, dz, f9, ga, bk int32
	var dA, oT, gb, oU, gc, oV, oW, dB, oX, oY, oZ, o0, gd, dC, c, ge int32
	var gf, dD, gg, gh, gi, o1, gj, o2, gk, o3, o4, ab, gl, gm, gn, o5 int32
	var o6, gp, o7, o8, o9, I, gq, gr, gs, pa, pb, gt, gu, dE, pc, gv int32
	var dF, gw, gx, dG, h, f, l, az, pd, pe, gy, cE, pf, dH, gz, dI int32
	var gA, gB, dJ, cF, pg, dK, gC, ph, pi, pj, gD, gE, pk, gF, pl, gG int32
	var pm, pn, ac, bW, bX, gH, po, pp, gI, pq, pr, ps, J, gJ, gK, gL int32
	var pt, pu, gM, gN, dL, pv, gO, dM, gP, gQ, dN, aA, Q, aB, pw, px int32
	var gR, cG, py, dO, gS, dP, gT, gU, dQ, cH, pz, dR, gV, pA, pB, pC int32
	var gW, gX, dS, pD, gY, pE, gZ, pF, pG, ad, dT, bY, g0, pH, pI, g1 int32
	var pJ, pK, pL, aC, g2, g3, dU, pM, g4, pN, pO, pP, pQ, pR, cI, g5 int32
	var g6, bl, bZ, bm, b0, bn, b1, bo, pS, pT, pU, cJ, cK, cL, pV, pW int32
	var bp, i, g7, g8, g9, pX, pY, ha, hb, b2, hc, pZ, hd, dV, he, hf int32
	var b3, p0, p1, p2, p3, dW, hg, hh, p4, p5, p6, b4, hi, dX, hj, hk int32
	var dY, hl, dZ, d0, hm, hn, x, ho, hp, d1, p7, d2, bq, b5, hq, hr int32
	var hs, d3, p8, ht, p9, qa, d4, hu, hv, br, bs, hw, qb, qc, ae, qd int32
	var qe, cM, d5, hx, hy, hz, hA, b6, hB, d6, hC, bt, hD, hE, d7, qf int32
	var qg, b7, hF, hG, hH, b8, hI, hJ, qh, hK, hL, hM, hN, hO, hP, qi int32
	var qj, qk, hQ, cN, hR, hS, hT, hU, hV, hW, hX, cO, hY, hZ, h0, cP int32
	var h1, h2, h3, h4, h5, h6, h7, b9, ca, aD, e, h8, ql, qm, h9, qn int32
	var qo, qp, a1, a2, qq, qr, ia, ib, ic, id, ie, ig, qs, bu, qt, af int32
	var qu, qv, aE, ih, qw, qx, ii, qy, qz, qA, bv, qB, qC, qD, bw, cb int32
	var ij, ik, d8, d9, il, im, a3, cQ, cc, cR, bx, in, io, ip, iq, ea int32
	var qE, qF, eb, ec, ir, is, it, iu, iv, ed, cd, iw, ce, ix, iy, iz int32
	var iA, iB, iC, iD, R, qG, qH, aF, qI, iE, qJ, iF, qK, qL, ag, iG int32
	var iH, qM, iI, qN, iJ, qO, qP, ah, iK, iL, qQ, iM, qR, iN, qS, qT int32
	var a4, iO, iP, cS, qU, qV, qW, iQ, iR, qX, qY, aG, qZ, iS, q0, iT int32
	var q1, q2, ai, iU, iV, q3, iW, q4, iX, q5, q6, aj, iY, iZ, q7, i0 int32
	var q8, i1, q9, ra, a5, i2, i3, ee, rb, rc, rd, i4, i5, ef, re, rf int32
	var aH, rg, i6, rh, i7, ri, rj, ak, i8, i9, rk, ja, rl, jb, rm, rn int32
	var al, jc, jd, ro, je, rp, jf, rq, rr, a6, jg, jh, cT, rs, rt, ru int32
	var ji, jj, rv, rw, aI, rx, jk, ry, jl, rz, rA, am, jm, jn, rB, jo int32
	var rC, jp, rD, rE, an, jq, jr, rF, js, rG, jt, rH, rI, a7, ju, jv int32
	var eg, rJ, rK, rL, jw, jx, jy, rM, rN, jz, rO, rP, rQ, a8, by, a9 int32
	var jA, jB, jC, jD, jE, rR, jF, rS, jG, rT, rU, ao, jH, rV, rW, jI int32
	var rX, rY, rZ, n, r0, r1, r2, r3, r4, r5, r6, cU, jJ, jK, cV, r7 int32
	var cW, jL, jM, jN, ap, r8, r9, sa, bz, cf, jO, jP, eh, ei, jQ, jR int32
	var cX, ba, cg, cY, ch, jS, jT, jU, jV, ej, jW, jX, jY, jZ, j0, j1 int32
	var ek, el, bA, aJ, j2, cZ, c0, ci, em, bB, bC, bD, j3, aK, aL, j4 int32
	var j5, j6, j7, j8, bE, cj, ck, S, d, j9, ka, kb, sb, sc, kc, sd int32
	var se, sf, bb, kd, sg, aq, ke, kf, kg, kh, T, ki, kj, kk, kl, sh int32
	var si, km, kn, ko, sj, U, c1, sk, sl, sm, sn, kp, kq, kr, ks, kt int32
	var ku, kv, kw, so, sp, kx, sq, sr, ss, bF, st, su, bG, ky, kz, kA int32
	var kB, kC, sv, sw, sx, kD, kE, kF, sy, sz, sA, sB, c2, kG, kH, sC int32
	var sD, kI, sE, sF, sG, K, kJ, sH, sI, kK, kL, en, sJ, kM, eo, kN int32
	var kO, ar, aM, sK, sL, kP, c3, sM, ep, kQ, eq, kR, kS, er, es, sN int32
	var kT, kU, sO, sP, sQ, kV, kW, c4, cl, sR, kX, sS, kY, sT, sU, o int32
	var bH, et, kZ, sV, sW, k0, sX, sY, sZ, y, eu, k1, k2, s0, s1, k3 int32
	var s2, s3, s4, bI, k4, s5, s6, ev, k5, k6, z, k7, s7, s8, k8, s9 int32
	var ta, tb, c5, bc, tc, k9, td, te, tf, la, lb, lc, tg, th, ti, ld int32
	var tj, tk, tl, tm, c6, ew, le, lf, lg, lh, cm, li, lj, lk, tn, to int32
	var ll, lm, ex, ln, lo, lp, lq, lr, ls, c7, lt, lu, lv, lw, lx, ey int32
	var ez, eA, eB, eC, ly, cn, bJ, bK, bL, bM, bN, bO, bP, co, aN, lz int32
	var lA, lB, tp, eD, tq, cp, lC, lD, tr, ts, tt, lE, eE, lF, bd, tu int32
	var lG, tv, lH, tw, tx, V, eF, lI, lJ, lK, ty, tz, eG, lL, lM, tA int32
	var tB, eH, eI, lN, lO, lP, lQ, lR, cq, bQ, lS, lT, be, lU, lV, eJ int32
	var lW, lX, lY, lZ, l1, cr, tC, eK, tD, tE, l2, l3, eL, cs, ct, bf int32
	var l4, l5, l6, l7, l8, l9, eM, ma, mb, mc, md, me, mf, eN, c8, c9 int32
	var mg, mh, mi, da, mj, mk, ml, mm, mn, mo, mp, cu, mq, mr, ms, mt int32
	var mu, mv, mw, mx, my, mz, mA, mB, mC, v, bg, db, as, tF, mD, tG int32
	var mE, tH, tI, at, mF, mG, mH, tJ, tK, mI, tL, tM, tN, au, tO, tP int32
	var tQ, mJ, tR, tS, L, mK, mL, mM, mN, mO, tT, tU, mP, tV, tW, tX int32
	var j, tY, tZ, t0, t1, t2, t3, t4, cv, mQ, mR, eO, t5, eP, mS, mT int32
	var av, mU, t6, mV, t7, mW, t8, t9, eQ, ua, ub, uc, ud, eR, cw, mX int32
	var mY, mZ, m0, m1, ue, uf, m2, m3, ug, aO, cx, cy, m4, m5, m6, m7 int32
	var m8, m9, eS, na, W, X, cz, eT, eU, eV, eW, eX, eY, eZ, aw, A int32
	var p, q, r, N, B, s, C, D, E, F, t, G, w, H, u, dc int32
	var nb, nc, nd, ne, dd, nf, ng, de, nh, ni, nj, nk, df, nl, nm, nn int32
	var no, np, nq, nr, ns, nt, nu, nv, uh, dg, dh, e0, di, dj, dk, dl int32
	var dm, dn, e1, do, nw, aP, cA, aQ, aR, aS, aT, aU, aV, aW, nx, ny int32
	var nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM int32
	_, _, _, _, _, _, _ = n2, oj, oo, pP, p3, p6, qk
	dp = 0
	nN = m.G0
	b = nN - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dp
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e2 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e2 + 1
co:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e3
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	bR = m.Env.PyObject_VectorcallMethod(m, nP, b+88, int32(-2147483647), e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e4 {
		goto aq
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e5
	if e5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aq:
	e6 = 0
	if bR != 0 {
		goto cp
	}
	W = e6
	X = 585
b:
	cz = 0
	eT = cz
	eU = cz
	eV = W
	eW = X
	eX = cz
	eY = cz
	eZ = cz
ar:
	aw = 0
	A = aw
	p = eT
	q = eU
	r = eV
	N = eW
	B = aw
	s = eX
	C = aw
	D = aw
	E = aw
	F = aw
	t = eY
	G = aw
	w = aw
	H = aw
	u = eZ
a:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dc == 0 {
		goto A
	}
	nb = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < nb {
		goto A
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = nc
	if nc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
A:
	if p == 0 {
		goto B
	}
	nd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nd {
		goto B
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ne
	if ne != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dd == 0 {
		goto C
	}
	nf = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nf {
		goto C
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ng
	if ng != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
C:
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de == 0 {
		goto D
	}
	nh = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nh {
		goto D
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = ni
	if ni != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
D:
	if t == 0 {
		goto E
	}
	nj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nj {
		goto E
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nk
	if nk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	df = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if df == 0 {
		goto F
	}
	nl = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < nl {
		goto F
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = nm
	if nm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
F:
	if q == 0 {
		goto G
	}
	nn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nn {
		goto G
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = no
	if no != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	np = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < np {
		goto H
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nq
	if nq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if u == 0 {
		goto I
	}
	nr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nr {
		goto I
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ns
	if ns != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	if r == 0 {
		goto J
	}
	nt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nt {
		goto J
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nu
	if nu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	nv = m.G1
	Fn8167(m, nv+76609, N, nv+1010)
	a = m.M
	if w != 0 {
		goto cq
	}
	aP = A
	cA = 0
	aQ = B
	aR = C
	aS = D
	aT = E
	aU = F
	aV = G
	aW = H
o:
	if aQ == 0 {
		goto K
	}
	nx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nx {
		goto K
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ny
	if ny != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
K:
	if aV == 0 {
		goto L
	}
	nz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nz {
		goto L
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nA
	if nA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
L:
	if aW == 0 {
		goto M
	}
	nB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nB {
		goto M
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nC
	if nC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
M:
	if aR == 0 {
		goto N
	}
	nD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nD {
		goto N
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = nE
	if nE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
N:
	if aS == 0 {
		goto O
	}
	nF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nF {
		goto O
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nG
	if nG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
O:
	if aT == 0 {
		goto P
	}
	nH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nH {
		goto P
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nI
	if nI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
P:
	if aP == 0 {
		goto Q
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nJ {
		goto Q
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nK
	if nK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	if aU == 0 {
		goto R
	}
	nL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nL {
		goto R
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nM
	if nM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
R:
	m.G0 = b + 128
	return cA
as:
	if 1073741823 < e0 {
		aP = dg
		cA = dh
		aQ = di
		aR = dj
		aS = dk
		aT = dl
		aU = dm
		aV = dn
		aW = do
		goto o
	}
	nw = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = nw
	if nw != 0 {
		aP = dg
		cA = dh
		aQ = di
		aR = dj
		aS = dk
		aT = dl
		aU = dm
		aV = dn
		aW = do
		goto o
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
	aP = dg
	cA = dh
	aQ = di
	aR = dj
	aS = dk
	aT = dl
	aU = dm
	aV = dn
	aW = do
	goto o
cp:
	e7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < e7 {
		goto at
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = e8
	if e8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
at:
	e9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e9
	if e9 == 0 {
		na = e6
		goto au
	}
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fa
	nQ = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[147])))
	nR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if fc == fa {
		goto cr
	}
	nS = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, l0, fb)
	a = m.M
	Y = nS
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	dq = 0
	bh = 587
	if Y == dq {
		W = dq
		X = bh
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	nU = m.G9
	nV = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[148])))
	if fd == nU {
		goto ct
	}
	nW = m.G10
	if fd != nW {
		goto cu
	}
ct:
	nX = Fn8438(m, Y, fe)
	a = m.M
	k = nX
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	if k == 0 {
		W = dq
		X = bh
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ff {
		goto av
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fg
	if fg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fh
	nZ = m.G5
	if k != nZ {
		goto cw
	}
	fi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fi + 21364
	n0 = m.G4
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_Format(m, n1, fi+107539, b)
	a = m.M
	W = fh
	X = bh
	goto b
au:
	W = na
	X = 586
	goto b
cr:
	nT = m.Env.PyObject_GetAttr(m, l0, fb)
	a = m.M
	Y = nT
	goto cs
cu:
	nY = m.Env.PyObject_GetItem(m, Y, fe)
	a = m.M
	k = nY
	goto cv
cw:
	dr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n3 = m.G9
	n4 = m.G1
	if dr == n3 {
		goto cx
	}
	fj = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[149])))
	fk = m.G10
	n5 = base.B2i32(dr == fk)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n5
	if dr == fk {
		goto aw
	}
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ds
	if fj == ds {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	aX = m.Env.PyObject_VectorcallMethod(m, fj, b+88, int32(-2147483647), int32(0))
	a = m.M
	if aX != 0 {
		goto cz
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fl
	W = fl
	X = bh
	goto b
ax:
	fs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fs {
		goto ay
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ft
	if ft != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	aY = b + 92
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	O = aZ
	P = aZ
	fu = fr
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	oa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ob = Fn8440(m, bj, oa, b+120, b+108, b+104, fu)
	a = m.M
	switch ob + 1 {
	case 0:
		cx = O
		cy = P
		m4 = aZ
		goto cB
	case 1:
		goto cC
	default:
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto S
	}
	fv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fv {
		goto S
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fw
	if fw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fx
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == fx {
		goto T
	}
	fy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fy {
		goto T
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fz
	if fz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	fA = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[150])))
	cB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[151])))
	od = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, oc, cB, od)
	a = m.M
	if bS == 0 {
		goto cD
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fB {
		as = bS
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fB + 1
	as = bS
az:
	tF = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	tG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(tG)+72))
	if mE == 0 {
		goto cE
	}
	tH = m.T0[mE].(func(*base.Module, int32, int32) int32)(m, as, mD)
	a = m.M
	at = tH
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	if at == 0 {
		aO = aZ
		goto c
	}
	mF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < mF {
		goto aA
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = mG
	if mG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	mH = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	tJ = m.G9
	tK = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[153])))
	if mH == tJ {
		goto cG
	}
	tL = m.G10
	if mH != tL {
		goto cH
	}
cG:
	tM = Fn8438(m, ay, mI)
	a = m.M
	au = tM
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	if au == 0 {
		aO = aZ
		goto c
	}
	tO = *(*int32)(unsafe.Add(a, uint32(au)+4))
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(tO)+87)))
	if tP&16 == 0 {
		goto aB
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(tQ)+72))
	if mJ == 0 {
		goto aB
	}
	tR = m.T0[mJ].(func(*base.Module, int32, int32) int32)(m, at, au)
	a = m.M
	L = tR
cJ:
	if L == 0 {
		aO = aZ
		goto c
	}
	mK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mK {
		goto aC
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mL
	if mL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aC:
	mM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mM {
		goto aD
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mN
	if mN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	mO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	tT = m.G9
	tU = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[154])))
	if mO == tT {
		goto cK
	}
	tV = m.G10
	if mO != tV {
		goto cL
	}
cK:
	tW = Fn8438(m, ay, mP)
	a = m.M
	j = tW
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	if j == 0 {
		goto p
	}
	tY = m.G5
	if j != tY {
		goto cN
	}
	tZ = m.G1
	t0 = m.G16
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	m.Env.PyErr_SetString(m, t1, tZ+67955)
	a = m.M
	aO = L
c:
	cx = ay
	cy = dv
	m4 = aO
cB:
	if cy == 0 {
		goto U
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < m5 {
		goto U
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = m6
	if m6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
U:
	m7 = 0
	if cx == m7 {
		goto V
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < m8 {
		goto V
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = m9
	if m9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
V:
	eS = 0
	eT = bj
	eU = eS
	eV = m7
	eW = bh
	eX = eS
	eY = m4
	eZ = eS
	goto ar
aE:
	bj = aX
	fr = 0
	goto ax
e:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	if ax != 0 {
		bj = ax
		fr = bi
		goto ax
	}
	W = 0
	X = bh
	goto b
cy:
	n9 = m.Env.PyObject_GetIter(m, k)
	a = m.M
	ax = n9
	bi = ds
	goto e
cz:
	fo = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	n7 = m.G13
	if fo == n7 {
		goto aE
	}
	n8 = m.G11
	if fo == n8 {
		goto aE
	}
	dt = m.Env.PyObject_GetIter(m, aX)
	a = m.M
	du = 0
	fp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fp {
		ax = dt
		bi = du
		goto e
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fq
	if fq != 0 {
		ax = dt
		bi = du
		goto e
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ax = dt
	bi = du
	goto e
aw:
	n6 = m.Env.PyDict_Size(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n6
	fm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fm {
		ax = k
		bi = 1
		goto e
	}
	fn = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fm + fn
	ax = k
	bi = fn
	goto e
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	goto aw
cO:
	aO = L
	goto c
cC:
	fF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fF {
		goto aF
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fG
	if fG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aF:
	if P == 0 {
		goto W
	}
	fH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fH {
		goto W
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fI
	if fI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	if O == 0 {
		goto X
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fJ {
		goto X
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fK
	if fK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	op = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[148])))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(oq)+76))
	if fM == 0 {
		goto cP
	}
	or = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, l0, fL, bT)
	a = m.M
	fN = or
cQ:
	cC = 0
	if fN < cC {
		na = cC
		goto au
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fO {
		goto aG
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fP
	if fP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aG:
	fQ = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[150])))
	dw = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[151])))
	ou = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, ot, dw, ou)
	a = m.M
	if bU == 0 {
		goto cR
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fR {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fR + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	a0 = bU
cT:
	oy = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[155])))
	oz = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if fV == 0 {
		goto cU
	}
	oA = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, a0, fU)
	a = m.M
	Z = oA
cV:
	fW = 589
	if Z == 0 {
		W = cC
		X = fW
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fX {
		goto aH
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fY
	if fY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aH:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fZ
	oC = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[147])))
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if f1 == fZ {
		goto cW
	}
	oE = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, l0, f0)
	a = m.M
	aa = oE
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	dy = 0
	if aa == dy {
		bg = dy
		goto f
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oG = m.G9
	oH = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[156])))
	if f2 == oG {
		goto cY
	}
	oI = m.G10
	if f2 != oI {
		goto cZ
	}
cY:
	oJ = Fn8438(m, aa, f3)
	a = m.M
	g = oJ
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	if g == 0 {
		bg = dy
		goto f
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f4 {
		goto aI
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f5
	if f5 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f6
	oL = m.G5
	if g != oL {
		goto c1
	}
	oM = m.G1
	oN = m.G16
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	m.Env.PyErr_SetString(m, oO, oM+67955)
	a = m.M
	bg = f6
f:
	db = 0
	eT = Z
	eU = db
	eV = bg
	eW = fW
	eX = db
	eY = db
	eZ = db
	goto ar
cD:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto c2
	}
	oe = m.G20
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = m.Env.PyErr_GivenExceptionMatches(m, fC, of)
	a = m.M
	if og == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[157])))
	oj = m.Env.PyObject_GetOptionalAttr(m, oi, cB, b+88)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fD != 0 {
		as = fD
		goto az
	}
	ok = m.Env.PyErr_Occurred(m)
	a = m.M
	if ok != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	ol = m.G1
	om = m.G17
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, ol+78280, b+16)
	a = m.M
aJ:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fE
	aO = fE
	goto c
cP:
	os = m.Env.PyObject_SetAttr(m, l0, fL, bT)
	a = m.M
	fN = os
	goto cQ
cR:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto aK
	}
	ov = m.G20
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = m.Env.PyErr_GivenExceptionMatches(m, fS, ow)
	a = m.M
	if ox != 0 {
		goto c3
	}
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fT
	W = fT
	X = 589
	goto b
aK:
	dx = Fn8170(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dx
	if dx != 0 {
		a0 = dx
		goto cT
	}
	W = cC
	X = 589
	goto b
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cU:
	oB = m.Env.PyObject_GetAttr(m, a0, fU)
	a = m.M
	Z = oB
	goto cV
cW:
	oF = m.Env.PyObject_GetAttr(m, l0, f0)
	a = m.M
	aa = oF
	goto cX
cZ:
	oK = m.Env.PyObject_GetItem(m, aa, f3)
	a = m.M
	g = oK
	goto c0
c1:
	oP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oQ = m.G9
	if oP != oQ {
		goto c4
	}
	oR = *(*int32)(unsafe.Add(a, uint32(g)))
	if oR != 1 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	bk = g
q:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dA
	oT = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[158])))
	oU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(oU)+64))
	if gc == dA {
		goto c6
	}
	oV = m.G1
	oW = m.Env.Py_EnterRecursiveCall(m, oV+14230)
	a = m.M
	if oW != 0 {
		goto Y
	}
	dB = m.T0[gc].(func(*base.Module, int32, int32, int32) int32)(m, Z, gb, bk)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dB == 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dB
	c = dB
c8:
	ge = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ge {
		goto aL
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gf
	if gf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < gg {
		goto aM
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = gh
	if gh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aM:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gi
	o1 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[147])))
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(o2)+72))
	if gk == gi {
		goto c9
	}
	o3 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, l0, gj)
	a = m.M
	ab = o3
da:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	gl = 0
	gm = 590
	if ab == gl {
		goto r
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	o5 = m.G9
	o6 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[159])))
	if gn == o5 {
		goto db
	}
	o7 = m.G10
	if gn != o7 {
		goto dc
	}
db:
	o8 = Fn8438(m, ab, gp)
	a = m.M
	I = o8
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	if I == 0 {
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gq {
		goto aN
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gr
	if gr != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	gs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	pa = m.G11
	if gs == pa {
		goto de
	}
	pb = m.G13
	if gs != pb {
		goto df
	}
de:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	gt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gt {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = gt + 1
dg:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gu
	dF = gu
dh:
	gw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gw {
		goto aO
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gx
	if gx != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	dG = 0
	h = dG
	f = dG
	l = dG
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dF != 0 {
		goto di
	}
	pd = *(*int32)(unsafe.Add(a, uint32(az)+4))
	pe = m.G11
	gy = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if pd != pe {
		goto dj
	}
	if gy <= cE {
		goto s
	}
	pf = *(*int32)(unsafe.Add(a, uint32(az)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(pf+cE<<2)))
	gz = *(*int32)(unsafe.Add(a, uint32(dH)))
	if gz < 1073741824 {
		gB = gz
		dJ = dH
		goto aP
	}
	cF = dH
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cF
	pg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pg + 1
	d = cF
dk:
	if h == 0 {
		goto aa
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j9 {
		goto aa
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ka
	if ka != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sb = m.G9
	sc = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[160])))
	if kb == sb {
		goto dl
	}
	sd = m.G10
	if kb != sd {
		goto dm
	}
dl:
	se = Fn8438(m, d, kc)
	a = m.M
	bb = se
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	if bb != 0 {
		goto do
	}
	kh = 0
dp:
	T = 0
	A = T
	p = T
	q = T
	r = kh
	N = 591
	B = d
	s = T
	C = T
	D = T
	E = T
	F = T
	t = T
	G = f
	w = c
	H = l
	u = T
	goto a
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	oS = m.G9
	dz = Fn8160(m, oS, b+92, -2147483647, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dz
	if dz == cD {
		bg = cD
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f9 {
		goto aR
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aR:
	bk = dz
	goto q
c5:
	bV = m.Env.PyDict_Copy(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	if bV == 0 {
		bg = 0
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(f7 <= 1073741823) {
		bk = bV
		goto q
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f8
	if f8 != 0 {
		bk = bV
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bk = bV
	goto q
c6:
	dC = m.Env.PyObject_Call(m, Z, gb, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dC
	if dC == 0 {
		bg = dA
		goto f
	}
	c = dC
	goto c8
Y:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gd
	bg = gd
	goto f
c7:
	oX = m.Env.PyErr_Occurred(m)
	a = m.M
	if oX != 0 {
		goto Y
	}
	oY = m.G1
	oZ = m.G24
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	m.Env.PyErr_SetString(m, o0, oY+53532)
	a = m.M
	goto Y
c9:
	o4 = m.Env.PyObject_GetAttr(m, l0, gj)
	a = m.M
	ab = o4
	goto da
r:
	v = 0
	A = v
	p = v
	q = v
	r = gl
	N = gm
	B = v
	s = v
	C = v
	D = v
	E = v
	F = v
	t = v
	G = v
	w = c
	H = v
	u = v
	goto a
dc:
	o9 = m.Env.PyObject_GetItem(m, ab, gp)
	a = m.M
	I = o9
	goto dd
df:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -1
	dE = m.Env.PyObject_GetIter(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dE
	if dE == 0 {
		goto r
	}
	pc = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(pc)+112))
	if gv == 0 {
		goto r
	}
	dF = gv
	goto dh
aS:
	A = mq
	p = mr
	q = ms
	r = mt
	N = mu
	B = d
	s = mv
	C = mw
	D = mx
	E = my
	F = mz
	t = mA
	G = aq
	w = c
	H = mB
	u = mC
	goto a
aT:
	cu = 0
	mq = cu
	mr = mj
	ms = mk
	mt = ml
	mu = mm
	mv = mn
	mw = cu
	mx = cu
	my = cu
	mz = cu
	mA = mo
	mB = l
	mC = mp
	goto aS
aU:
	da = 0
	mj = da
	mk = da
	ml = mg
	mm = mh
	mn = da
	mo = da
	mp = mi
	goto aT
t:
	mg = c8
	mh = c9
	mi = 0
	goto aU
ab:
	c8 = eN
	c9 = 593
	goto t
aV:
	c8 = c2
	c9 = 596
	goto t
aW:
	mj = ma
	mk = mb
	ml = mc
	mm = md
	mn = me
	mo = 0
	mp = mf
	goto aT
aX:
	eM = 0
	ma = l7
	mb = eM
	mc = l8
	md = l9
	me = eM
	mf = eM
	goto aW
aY:
	l7 = K
	l8 = c2
	l9 = 596
	goto aX
j:
	l4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < l4 {
		goto aZ
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = l5
	if l5 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aZ:
	l6 = 0
	ma = cs
	mb = ct
	mc = 0
	md = 596
	me = l6
	mf = l6
	goto aW
dq:
	cs = eL
	ct = 0
	bf = aN
	goto j
k:
	S = 0
	A = S
	p = S
	q = S
	r = cj
	N = ck
	B = h
	s = S
	C = S
	D = S
	E = S
	F = S
	t = S
	G = f
	w = c
	H = l
	u = S
	goto a
s:
	gD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gD {
		goto a0
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gE
	if gE != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a0:
	pk = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[147])))
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(pl)+72))
	if gG == 0 {
		goto dr
	}
	pm = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, l0, gF)
	a = m.M
	ac = pm
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	bW = 0
	bX = 598
	if ac == bW {
		cj = bW
		ck = bX
		goto k
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	po = m.G9
	pp = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[161])))
	if gH == po {
		goto dt
	}
	pq = m.G10
	if gH != pq {
		goto du
	}
dt:
	pr = Fn8438(m, ac, gI)
	a = m.M
	J = pr
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	if J == 0 {
		cj = bW
		ck = bX
		goto k
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gJ {
		goto a1
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gK
	if gK != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a1:
	gL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pt = m.G11
	if gL == pt {
		goto dw
	}
	pu = m.G13
	if gL != pu {
		goto dx
	}
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	gM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gM {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = gM + 1
dy:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gN
	dM = gN
dz:
	gP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gP {
		goto a2
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gQ
	if gQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a2:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dN
	aA = dN
	Q = dN
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dM != 0 {
		goto dA
	}
	pw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	px = m.G11
	gR = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if pw != px {
		goto dB
	}
	if gR <= cG {
		goto u
	}
	py = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(py+cG<<2)))
	gS = *(*int32)(unsafe.Add(a, uint32(dO)))
	if gS < 1073741824 {
		gU = gS
		dQ = dO
		goto a3
	}
	cH = dO
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	pz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pz + 1
	e = cH
dC:
	Fn8127(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ql = m.G9
	qm = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[162])))
	if h8 == ql {
		goto dD
	}
	qn = m.G10
	if h8 != qn {
		goto dE
	}
dD:
	qo = Fn8438(m, e, h9)
	a = m.M
	a1 = qo
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	if a1 != 0 {
		goto dG
	}
	aK = 0
	aL = 599
d:
	j4 = 0
	j5 = aK
	j6 = aL
	j7 = j4
	j8 = j4
dH:
	bE = 0
	A = bE
	p = bE
	q = bE
	r = j5
	N = j6
	B = h
	s = j7
	C = e
	D = aA
	E = bE
	F = bE
	t = bE
	G = f
	w = c
	H = l
	u = j8
	goto a
di:
	dK = m.T0[dF].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dK
	if dK != 0 {
		d = dK
		goto dk
	}
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto s
	}
	ph = m.G15
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = Fn8202(m, gC, pi)
	a = m.M
	if pj != 0 {
		goto dI
	}
	cj = 0
	ck = gm
	goto k
aP:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gB + 1
	cF = dJ
	goto aQ
dj:
	if gy <= cE {
		goto s
	}
	dI = *(*int32)(unsafe.Add(a, uint32(az+cE<<2+16)))
	gA = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < gA {
		cF = dI
		goto aQ
	}
	gB = gA
	dJ = dI
	goto aP
dI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
dr:
	pn = m.Env.PyObject_GetAttr(m, l0, gF)
	a = m.M
	ac = pn
	goto ds
du:
	ps = m.Env.PyObject_GetItem(m, ac, gI)
	a = m.M
	J = ps
	goto dv
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -1
	dL = m.Env.PyObject_GetIter(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dL
	if dL == 0 {
		cj = bW
		ck = bX
		goto k
	}
	pv = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(pv)+112))
	if gO == 0 {
		cj = bW
		ck = bX
		goto k
	}
	dM = gO
	goto dz
a5:
	aK = j3
	aL = 600
	goto d
g:
	j5 = bB
	j6 = bC
	j7 = bD
	j8 = 0
	goto dH
ad:
	bB = em
	bC = 600
	bD = af
	goto g
l:
	aK = ci
	aL = 603
	goto d
v:
	bB = cZ
	bC = 603
	bD = c0
	goto g
ae:
	aK = cS
	aL = 604
	goto d
a6:
	aK = ef
	aL = 605
	goto d
a7:
	bB = ef
	bC = 605
	bD = j2
	goto g
af:
	aK = cT
	aL = 606
	goto d
dJ:
	aJ = 0
	A = aJ
	p = aJ
	q = aJ
	r = bA
	N = 608
	B = h
	s = aJ
	C = e
	D = a9
	E = aJ
	F = aJ
	t = aJ
	G = f
	w = c
	H = l
	u = aJ
	goto a
m:
	aD = 0
	A = aD
	p = aD
	q = aD
	r = b9
	N = ca
	B = h
	s = aD
	C = Q
	D = aA
	E = aD
	F = aD
	t = aD
	G = f
	w = c
	H = l
	u = aD
	goto a
u:
	gW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gW {
		goto a8
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gX
	if gX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a8:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	pD = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[147])))
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(pE)+72))
	if gZ == dS {
		goto dK
	}
	pF = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, l0, gY)
	a = m.M
	ad = pF
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	dT = 0
	bY = 609
	if ad == dT {
		b9 = dT
		ca = bY
		goto m
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	pH = m.G9
	pI = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[163])))
	if g0 == pH {
		goto dM
	}
	pJ = m.G10
	if g0 != pJ {
		goto dN
	}
dM:
	pK = Fn8438(m, ad, g1)
	a = m.M
	aC = pK
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	if aC == 0 {
		b9 = dT
		ca = bY
		goto m
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g2 {
		goto a9
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g3
	if g3 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a9:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dU
	pM = m.G5
	if aC != pM {
		goto dP
	}
	g4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g4 + 21364
	pN = m.G4
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = m.Env.PyErr_Format(m, pO, g4+107539, b+32)
	a = m.M
	b9 = dU
	ca = bY
	goto m
dA:
	dR = m.T0[dM].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dR
	if dR != 0 {
		e = dR
		goto dC
	}
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto u
	}
	pA = m.G15
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = Fn8202(m, gV, pB)
	a = m.M
	if pC != 0 {
		goto dQ
	}
	b9 = 0
	ca = bX
	goto m
a3:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gU + 1
	cH = dQ
	goto a4
dB:
	if gR <= cG {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aB+cG<<2+16)))
	gT = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < gT {
		cH = dP
		goto a4
	}
	gU = gT
	dQ = dP
	goto a3
dQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
dK:
	pG = m.Env.PyObject_GetAttr(m, l0, gY)
	a = m.M
	ad = pG
	goto dL
dN:
	pL = m.Env.PyObject_GetItem(m, ad, g1)
	a = m.M
	aC = pL
	goto dO
dP:
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[149])))
	cI = Fn8441(m, aC, pR, b+120, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cI
	if cI == 0 {
		b9 = dU
		ca = bY
		goto m
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g5 {
		goto ba
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g6
	if g6 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ba:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	Fn8127(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	bZ = bl
	bm = aA
	b0 = bl
	bn = bl
	b1 = cI
dR:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	pS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	pU = Fn8440(m, b1, pS, b+116, b+100, b+124, pT)
	a = m.M
	switch pU + 1 {
	case 0:
		A = bZ
		p = bo
		q = bo
		r = bl
		N = bY
		B = h
		s = bo
		C = Q
		D = bm
		E = b0
		F = bn
		t = bo
		G = f
		w = c
		H = l
		u = bo
		goto a
	case 1:
		goto dS
	default:
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8127(m, b0)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8127(m, bZ)
	a = m.M
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[164])))
	bp = Fn8159(m, pW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	if bp == cK {
		goto w
	}
	i = Fn8500(m, bp, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	if i == 0 {
		goto w
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g7 {
		goto bb
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g8
	if g8 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pX = m.G13
	if g9 == pX {
		goto dT
	}
	pY = m.G11
	if g9 != pY {
		goto dU
	}
	ha = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ha != 2 {
		b3 = ha
		goto bc
	}
	hb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hc {
		hd = hb
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = hc + 1
	pZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hd = pZ
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	dV = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	he = *(*int32)(unsafe.Add(a, uint32(dV)))
	if he <= 1073741823 {
		hk = he
		dY = dV
		hl = b2
		goto bd
	}
	dZ = dV
	d0 = b2
be:
	hm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hm {
		goto bf
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hn
	if hn != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	br = dZ
	bs = d0
ag:
	Fn8127(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Fn8127(m, bn)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hw {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hw + 1
dW:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[165])))
	ae = Fn8159(m, qc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	if ae == 0 {
		hQ = cK
		goto bg
	}
	qd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	qe = m.G32
	if qd == qe {
		goto dX
	}
	b6 = ae
	hB = -2147483646
	d6 = 0
	hC = aY
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d6
	bt = Fn8160(m, b6, hC, hB, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	Fn8127(m, d6)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hD {
		goto bh
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hE
	if hE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bh:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d7
	if bt == d7 {
		hQ = d7
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	b7 = m.Env.PyObject_VectorcallMethod(m, qg, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	Fn8127(m, c)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hF {
		goto bi
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hG
	if hG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bi:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hH
	if b7 != 0 {
		goto dZ
	}
	b8 = 0
	hR = b8
	hS = b8
	hT = b8
	hU = 611
	hV = b8
	hW = b8
	hX = hH
d0:
	A = cL
	p = hR
	q = hS
	r = hT
	N = hU
	B = h
	s = hV
	C = Q
	D = bs
	E = cJ
	F = br
	t = hW
	G = f
	w = c
	H = l
	u = hX
	goto a
bj:
	A = cL
	p = h1
	q = h2
	r = h3
	N = h4
	B = h
	s = h5
	C = Q
	D = bm
	E = cJ
	F = bn
	t = h6
	G = f
	w = c
	H = l
	u = h7
	goto a
bk:
	cP = 0
	h1 = cP
	h2 = cP
	h3 = hY
	h4 = hZ
	h5 = cP
	h6 = cP
	h7 = h0
	goto bj
w:
	hY = 0
	hZ = 610
	h0 = cK
	goto bk
x:
	hY = cO
	hZ = 610
	h0 = 0
	goto bk
bg:
	cN = 0
	hR = c
	hS = cN
	hT = cN
	hU = 611
	hV = cN
	hW = cN
	hX = hQ
	goto d0
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hq
	hO = m.G1
	if bq != 0 {
		goto d2
	}
	hP = 29282
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hO + hP
	qi = m.G34
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = m.Env.PyErr_Format(m, qj, hO+56102, b+80)
	a = m.M
	cO = d3
	goto x
dS:
	hK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hK {
		goto bl
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hL
	if hL != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(c)))
	if hM <= 1073741823 {
		goto d4
	}
	aP = bZ
	cA = c
	aQ = h
	aR = Q
	aS = bm
	aT = b0
	aU = bn
	aV = f
	aW = l
	goto o
dU:
	x = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if x == 0 {
		goto w
	}
	ho = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ho {
		goto bm
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hp
	if hp != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bm:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d1
	p7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(p7)+112))
	bq = m.T0[d2].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	if bq == d1 {
		hq = d1
		goto d5
	}
	b5 = m.T0[d2].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if b5 != 0 {
		goto d6
	}
	hq = 1
d5:
	hr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hr {
		goto bn
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hs
	if hs != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bn:
	d3 = 0
	p8 = Fn8439(m)
	a = m.M
	if p8 == d3 {
		goto d1
	}
	cO = d3
	goto x
bd:
	*(*int32)(unsafe.Add(a, uint32(dY))) = hk + 1
	dZ = dY
	d0 = hl
	goto be
d7:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
	hi = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hi {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = hi + 1
d8:
	dX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	hj = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741824 <= hj {
		dZ = dX
		d0 = b4
		goto be
	}
	hk = hj
	dY = dX
	hl = b4
	goto bd
bc:
	if b3 < 3 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	p0 = m.G1
	p1 = m.G34
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = m.Env.PyErr_Format(m, p2, p0+107363, b+48)
	a = m.M
	goto w
dT:
	hf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hf == 2 {
		goto d7
	}
	b3 = hf
	goto bc
d9:
	dW = 0
	if b3 < dW {
		cO = dW
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	hg = m.G1
	if b3 == 1 {
		goto ea
	}
	hh = 29282
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hg + hh
	p4 = m.G34
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.Env.PyErr_Format(m, p5, hg+56102, b+64)
	a = m.M
	cO = dW
	goto x
ea:
	hh = 107899
	goto eb
d6:
	ht = 0
	p9 = m.T0[d2].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	qa = Fn8436(m, p9, 2)
	a = m.M
	if !(ht <= qa) {
		d4 = 0
		h1 = b5
		h2 = ht
		h3 = d4
		h4 = 610
		h5 = x
		h6 = d4
		h7 = d4
		goto bj
	}
	hu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hu {
		br = b5
		bs = bq
		goto ag
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hv
	if hv != 0 {
		br = b5
		bs = bq
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	br = b5
	bs = bq
	goto ag
dX:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < hx {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = hx + 1
ec:
	hy = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hy {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = hy + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	hz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hz {
		goto bo
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hA
	if hA != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bo:
	b6 = cM
	hB = 3
	d6 = d5
	hC = b + 88
	goto dY
dZ:
	hI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hI {
		goto bp
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hJ
	if hJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bp:
	qh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bZ = cL
	bm = bs
	b0 = cJ
	bn = br
	b1 = qh
	goto dR
d4:
	hN = hM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hN
	dg = bZ
	dh = c
	e0 = hN
	di = h
	dj = Q
	dk = bm
	dl = b0
	dm = bn
	dn = f
	e1 = c
	do = l
	goto as
d2:
	hP = 107899
	goto d3
dE:
	qp = m.Env.PyObject_GetItem(m, e, h9)
	a = m.M
	a1 = qp
	goto dF
dG:
	a2 = 0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[167])))
	ia = Fn8451(m, a1, qr)
	a = m.M
	if !(a2 <= ia) {
		aK = a2
		aL = 599
		goto d
	}
	ib = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ib {
		goto bq
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ic
	if ic != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bq:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = id
	if ia == id {
		goto ee
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ie {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ie + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	ig = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = qs
	bu = 0
	qt = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[161])))
	af = m.Env.PyObject_VectorcallMethod(m, qt, b+88, int32(-2147483646), bu)
	a = m.M
	Fn8127(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	if af == bu {
		j3 = bu
		goto a5
	}
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[168])))
	aE = Fn8159(m, qv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	if aE == 0 {
		em = bu
		goto ad
	}
	ih = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qw = m.G9
	qx = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[169])))
	if ih == qw {
		goto eg
	}
	qy = m.G10
	if ih != qy {
		goto eh
	}
eg:
	qz = Fn8438(m, e, ii)
	a = m.M
	bv = qz
ei:
	if bv == 0 {
		em = bu
		goto ad
	}
	qB = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	qC = m.G32
	if qB == qC {
		goto ej
	}
	qD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a3 = qD
	cQ = aY
	cc = 0
	cR = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	bx = Fn8160(m, a3, cQ, cR, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	Fn8127(m, cc)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < in {
		goto br
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = io
	if io != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
br:
	ip = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ip {
		goto bs
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iq
	if iq != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bs:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ea
	if bx == ea {
		em = ea
		goto ad
	}
	qE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	qF = m.G32
	if qE == qF {
		goto ek
	}
	iv = -2147483647
	ed = 0
	cd = af
	iw = aY
el:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	ce = Fn8160(m, cd, iw, iv, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ce
	Fn8127(m, ed)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ix {
		goto bt
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iy
	if iy != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iz {
		goto bu
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iA
	if iA != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bu:
	if ce != 0 {
		goto em
	}
	j3 = 0
	goto a5
h:
	goto dJ
ai:
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	aA = el
	Q = e
	goto ac
bv:
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
	ek = j0
	el = j1
	goto ai
ee:
	R = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	if R == 0 {
		ci = a2
		goto l
	}
	qG = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[151])))
	aF = Fn8159(m, qH)
	a = m.M
	if aF == 0 {
		ci = a2
		goto l
	}
	qI = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[161])))
	qJ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(qJ)+72))
	if iF == 0 {
		goto en
	}
	qK = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, aF, iE)
	a = m.M
	ag = qK
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	if ag == 0 {
		cZ = a2
		c0 = aF
		goto v
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iG {
		goto bw
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iH
	if iH != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bw:
	qM = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[170])))
	qN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(qN)+72))
	if iJ == 0 {
		goto ep
	}
	qO = m.T0[iJ].(func(*base.Module, int32, int32) int32)(m, ag, iI)
	a = m.M
	ah = qO
eq:
	if ah == 0 {
		ci = a2
		goto l
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iK {
		goto bx
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iL
	if iL != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bx:
	qQ = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[171])))
	qR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(qR)+72))
	if iN == 0 {
		goto er
	}
	qS = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, ah, iM)
	a = m.M
	a4 = qS
es:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	if a4 == 0 {
		cZ = a2
		c0 = ah
		goto v
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iO {
		goto by
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iP
	if iP != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
by:
	cS = 0
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[170])))
	qW = m.Env.PyDict_SetItem(m, R, qV, a4)
	a = m.M
	if qW < cS {
		ci = cS
		goto l
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iQ {
		goto bz
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iR
	if iR != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bz:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[151])))
	aG = Fn8159(m, qY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	if aG == 0 {
		goto ae
	}
	qZ = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[161])))
	q0 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(q0)+72))
	if iT == 0 {
		goto et
	}
	q1 = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, aG, iS)
	a = m.M
	ai = q1
eu:
	if ai == 0 {
		goto ae
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iU {
		goto bA
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iV
	if iV != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bA:
	q3 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[172])))
	q4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(q4)+72))
	if iX == 0 {
		goto ev
	}
	q5 = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, ai, iW)
	a = m.M
	aj = q5
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	if aj != 0 {
		goto ex
	}
	bB = cS
	bC = 604
	bD = ai
	goto g
eh:
	qA = m.Env.PyObject_GetItem(m, e, ii)
	a = m.M
	bv = qA
	goto ei
ej:
	bw = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ij {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ij + 1
ey:
	ik = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ik {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ik + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	d8 = 2
	d9 = b + 88
	il = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < il {
		a3 = bw
		cQ = d9
		cc = cb
		cR = d8
		goto ah
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = im
	if im != 0 {
		a3 = bw
		cQ = d9
		cc = cb
		cR = d8
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	a3 = bw
	cQ = d9
	cc = cb
	cR = d8
	goto ah
ek:
	eb = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ir {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = ir + 1
eA:
	is = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < is {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = is + 1
eB:
	it = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < it {
		goto bB
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iu
	if iu != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bB:
	iv = 2
	ed = ec
	cd = eb
	iw = b + 88
	goto el
em:
	iB = *(*int32)(unsafe.Add(a, uint32(ce)))
	if !(iB <= 1073741823) {
		*(*int32)(unsafe.Add(a, uint32(b+124))) = 0
		Q = e
		goto ac
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iC
	iD = b + 124
	if iC == 0 {
		jZ = ce
		j0 = iD
		j1 = aA
		goto bv
	}
	ek = iD
	el = aA
	goto ai
en:
	qL = m.Env.PyObject_GetAttr(m, aF, iE)
	a = m.M
	ag = qL
	goto eo
ep:
	qP = m.Env.PyObject_GetAttr(m, ag, iI)
	a = m.M
	ah = qP
	goto eq
er:
	qT = m.Env.PyObject_GetAttr(m, ah, iM)
	a = m.M
	a4 = qT
	goto es
et:
	q2 = m.Env.PyObject_GetAttr(m, aG, iS)
	a = m.M
	ai = q2
	goto eu
ev:
	q6 = m.Env.PyObject_GetAttr(m, ai, iW)
	a = m.M
	aj = q6
	goto ew
ex:
	iY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iY {
		goto bC
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iZ
	if iZ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bC:
	q7 = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[173])))
	q8 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(q8)+72))
	if i1 == 0 {
		goto eC
	}
	q9 = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, aj, i0)
	a = m.M
	a5 = q9
eD:
	if a5 == 0 {
		goto ae
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i2 {
		goto bD
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = i3
	if i3 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bD:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ee
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[172])))
	rd = m.Env.PyDict_SetItem(m, R, rc, a5)
	a = m.M
	if rd < ee {
		cZ = ee
		c0 = a5
		goto v
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < i4 {
		goto bE
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = i5
	if i5 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bE:
	ef = 0
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[151])))
	aH = Fn8159(m, rf)
	a = m.M
	if aH == ef {
		goto a6
	}
	rg = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[161])))
	rh = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(rh)+72))
	if i7 == 0 {
		goto eE
	}
	ri = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, aH, i6)
	a = m.M
	ak = ri
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	if ak == 0 {
		j2 = aH
		goto a7
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i8 {
		goto bF
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i9
	if i9 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bF:
	rk = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[174])))
	rl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(rl)+72))
	if jb == 0 {
		goto eG
	}
	rm = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, ak, ja)
	a = m.M
	al = rm
eH:
	if al == 0 {
		goto a6
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jc {
		goto bG
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jd
	if jd != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bG:
	ro = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[175])))
	rp = *(*int32)(unsafe.Add(a, uint32(al)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(rp)+72))
	if jf == 0 {
		goto eI
	}
	rq = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, al, je)
	a = m.M
	a6 = rq
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	if a6 == 0 {
		j2 = al
		goto a7
	}
	jg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jg {
		goto bH
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jh
	if jh != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bH:
	cT = 0
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[174])))
	ru = m.Env.PyDict_SetItem(m, R, rt, a6)
	a = m.M
	if ru < cT {
		ci = cT
		goto l
	}
	ji = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ji {
		goto bI
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jj
	if jj != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bI:
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[151])))
	aI = Fn8159(m, rw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	if aI == 0 {
		goto af
	}
	rx = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[161])))
	ry = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(ry)+72))
	if jl == 0 {
		goto eK
	}
	rz = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, aI, jk)
	a = m.M
	am = rz
eL:
	if am == 0 {
		goto af
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jm {
		goto bJ
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jn
	if jn != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bJ:
	rB = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[176])))
	rC = *(*int32)(unsafe.Add(a, uint32(am)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(rC)+72))
	if jp == 0 {
		goto eM
	}
	rD = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, am, jo)
	a = m.M
	an = rD
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	if an != 0 {
		goto eO
	}
	bB = cT
	bC = 606
	bD = am
	goto g
eC:
	ra = m.Env.PyObject_GetAttr(m, aj, i0)
	a = m.M
	a5 = ra
	goto eD
eE:
	rj = m.Env.PyObject_GetAttr(m, aH, i6)
	a = m.M
	ak = rj
	goto eF
eG:
	rn = m.Env.PyObject_GetAttr(m, ak, ja)
	a = m.M
	al = rn
	goto eH
eI:
	rr = m.Env.PyObject_GetAttr(m, al, je)
	a = m.M
	a6 = rr
	goto eJ
eK:
	rA = m.Env.PyObject_GetAttr(m, aI, jk)
	a = m.M
	am = rA
	goto eL
eM:
	rE = m.Env.PyObject_GetAttr(m, am, jo)
	a = m.M
	an = rE
	goto eN
eO:
	jq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jq {
		goto bK
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jr
	if jr != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bK:
	rF = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[177])))
	rG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(rG)+72))
	if jt == 0 {
		goto eP
	}
	rH = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, an, js)
	a = m.M
	a7 = rH
eQ:
	if a7 == 0 {
		goto af
	}
	ju = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ju {
		goto bL
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jv
	if jv != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bL:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eg
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[176])))
	rL = m.Env.PyDict_SetItem(m, R, rK, a7)
	a = m.M
	if rL < eg {
		cZ = eg
		c0 = a7
		goto v
	}
	jw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jw {
		goto bM
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jx
	if jx != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bM:
	jy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rM = m.G9
	rN = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[162])))
	if jy == rM {
		goto eR
	}
	rO = m.G10
	if jy != rO {
		goto eS
	}
eR:
	rP = Fn8438(m, e, jz)
	a = m.M
	a8 = rP
eT:
	by = 0
	if a8 != 0 {
		goto eU
	}
	aK = by
	aL = 607
	goto d
eP:
	rI = m.Env.PyObject_GetAttr(m, an, js)
	a = m.M
	a7 = rI
	goto eQ
eS:
	rQ = m.Env.PyObject_GetItem(m, e, jz)
	a = m.M
	a8 = rQ
	goto eT
eU:
	a9 = Fn8438(m, R, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	if a9 == 0 {
		bB = by
		bC = 607
		bD = a8
		goto g
	}
	jA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jA {
		goto bN
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jB
	if jB != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	jC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jC {
		goto bO
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jD
	if jD != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bO:
	Fn8127(m, aA)
	a = m.M
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jE
	rR = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[178])))
	rS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if jG == jE {
		goto eV
	}
	rT = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, c, jF)
	a = m.M
	ao = rT
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	if ao == 0 {
		bA = by
		goto h
	}
	jH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rV = m.G9
	rW = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[154])))
	if jH == rV {
		goto eX
	}
	rX = m.G10
	if jH != rX {
		goto eY
	}
eX:
	rY = Fn8438(m, e, jI)
	a = m.M
	n = rY
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n == 0 {
		bA = by
		goto h
	}
	r0 = m.G5
	if n != r0 {
		goto e0
	}
	r1 = m.G1
	r2 = m.G16
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	m.Env.PyErr_SetString(m, r3, r1+67955)
	a = m.M
	bA = by
	goto h
eV:
	rU = m.Env.PyObject_GetAttr(m, c, jF)
	a = m.M
	ao = rU
	goto eW
eY:
	rZ = m.Env.PyObject_GetItem(m, e, jI)
	a = m.M
	n = rZ
	goto eZ
e0:
	r4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	r5 = m.G9
	if r4 != r5 {
		goto e1
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if r6 != 1 {
		goto e2
	}
	ap = n
n:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	r8 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	r9 = m.G32
	if r8 == r9 {
		goto e3
	}
	sa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cX = -2147483647
	ba = sa
	cg = 0
	cY = aY
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = Fn8160(m, ba, cY, cX, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	Fn8127(m, cg)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jS {
		goto bP
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jT
	if jT != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bP:
	jU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jU {
		goto bQ
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jV
	if jV != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bQ:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ej
	if ch == ej {
		bA = ej
		goto h
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if jW <= 1073741823 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(b+100))) = 0
	aA = a9
	Q = e
	goto ac
bR:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ap = jN
	goto n
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cV
	r7 = m.G9
	cW = Fn8160(m, r7, b+92, -2147483647, cV)
	a = m.M
	if cW == cV {
		bA = cV
		goto h
	}
	jL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jL {
		ap = cW
		goto n
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jM
	if jM != 0 {
		ap = cW
		goto n
	}
	jN = cW
	goto bR
e2:
	cU = m.Env.PyDict_Copy(m, n)
	a = m.M
	if cU == 0 {
		bA = by
		goto h
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jJ {
		ap = cU
		goto n
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jK
	if jK == 0 {
		jN = cU
		goto bR
	}
	ap = cU
	goto n
e3:
	bz = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	jO = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jO {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = jO + 1
e5:
	jP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jP {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = jP + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	eh = 2
	ei = b + 88
	jQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jQ {
		cX = eh
		ba = bz
		cg = cf
		cY = ei
		goto aj
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jR
	if jR != 0 {
		cX = eh
		ba = bz
		cg = cf
		cY = ei
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	cX = eh
	ba = bz
	cg = cf
	cY = ei
	goto aj
e4:
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jX
	jY = b + 100
	if jX != 0 {
		ek = jY
		el = a9
		goto ai
	}
	jZ = ch
	j0 = jY
	j1 = a9
	goto bv
dm:
	sf = m.Env.PyObject_GetItem(m, d, kc)
	a = m.M
	bb = sf
	goto dn
e7:
	if f == 0 {
		goto ak
	}
	ki = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ki {
		goto ak
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kj
	if kj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	kk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kk {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kk + 1
e8:
	kl = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sh
	si = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	km = m.Env.PyObject_VectorcallMethod(m, si, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kn {
		U = km
		goto e9
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ko
	if ko != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
fa:
	sj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	U = sj
e9:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	if U != 0 {
		goto fb
	}
	c8 = c1
	c9 = 592
	goto t
do:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kd
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	sg = m.G9
	aq = Fn8160(m, sg, b+92, -2147483647, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	ke = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ke {
		goto bS
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kf
	if kf != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bS:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kg
	if aq != 0 {
		goto e7
	}
	kh = kg
	goto dp
fb:
	sk = m.G26
	if U == sk {
		goto bT
	}
	sl = m.G14
	if U == sl {
		goto bT
	}
	sm = m.G5
	if U != sm {
		goto fc
	}
bT:
	sn = m.G26
	kr = base.B2i32(U == sn)
fd:
	ks = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ks {
		goto bU
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kt
	if kt != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bU:
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ku
	if kr == ku {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	kv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kv {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kv + 1
ff:
	kw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	so = m.G9
	sp = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[179])))
	if kw == so {
		goto fg
	}
	sq = m.G10
	if kw != sq {
		goto fh
	}
fg:
	sr = Fn8438(m, d, kx)
	a = m.M
	bF = sr
fi:
	if bF == 0 {
		eN = c1
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	bG = m.Env.PyObject_VectorcallMethod(m, su, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	ky = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ky {
		goto bV
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kz
	if kz != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	kA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kA {
		goto bW
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kB
	if kB != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bW:
	if bG == 0 {
		eN = c1
		goto ab
	}
	kC = 0
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[182])))
	sx = m.Env.PyDict_SetItem(m, aq, sw, bG)
	a = m.M
	if sx < kC {
		eN = kC
		goto ab
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kD {
		goto al
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = kE
	if kE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
al:
	c2 = 0
	kG = m.Env.PyList_New(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kG
	if kG == c2 {
		goto aV
	}
	kH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sC = m.G9
	sD = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[183])))
	if kH == sC {
		goto fj
	}
	sE = m.G10
	if kH != sE {
		goto fk
	}
fj:
	sF = Fn8438(m, d, kI)
	a = m.M
	K = sF
fl:
	if K == 0 {
		goto aV
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	sH = m.G11
	if kJ == sH {
		goto fm
	}
	sI = m.G13
	if kJ != sI {
		goto fn
	}
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	kK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kK {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = kK + 1
fo:
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kL
	eo = kL
fp:
	kN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kN {
		goto bX
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kO
	if kO != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bX:
	ar = 0
bY:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eo != 0 {
		goto fq
	}
	sK = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	sL = m.G11
	kP = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if sK != sL {
		goto fr
	}
	if kP <= c3 {
		goto y
	}
	sM = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(sM+c3<<2)))
	kQ = *(*int32)(unsafe.Add(a, uint32(ep)))
	if kQ < 1073741824 {
		kS = kQ
		er = ep
		goto bZ
	}
	es = ep
b0:
	sN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = sN + 1
	aN = es
fs:
	if ar == 0 {
		goto am
	}
	lz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lz {
		goto am
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lA
	if lA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
am:
	lB = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[150])))
	eD = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[151])))
	tq = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	cp = m.Env.X_PyDict_GetItem_KnownHash(m, tp, eD, tq)
	a = m.M
	if cp == 0 {
		goto ft
	}
	lC = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lC {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = lC + 1
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cp
	bd = cp
fv:
	tu = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[184])))
	tv = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(tv)+72))
	if lH == 0 {
		goto fw
	}
	tw = m.T0[lH].(func(*base.Module, int32, int32) int32)(m, bd, lG)
	a = m.M
	V = tw
fx:
	eF = 0
	if V == eF {
		eL = eF
		goto an
	}
	lI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lI {
		goto b1
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lJ
	if lJ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b1:
	lK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lK {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lK + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	eG = m.Env.PyObject_VectorcallMethod(m, tz, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eG
	lL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lL {
		goto b2
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lM
	if lM != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b2:
	if eG == 0 {
		cs = eF
		ct = V
		bf = aN
		goto j
	}
	tA = *(*int32)(unsafe.Add(a, uint32(V)+4))
	tB = m.G32
	if tA == tB {
		goto fz
	}
	lR = -2147483647
	cq = V
	bQ = 0
	lS = aY
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	lT = 0
	be = Fn8160(m, cq, lS, lR, lT)
	a = m.M
	if bQ == lT {
		goto ao
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lU {
		goto ao
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lV
	if lV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ao:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	lW = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < lW {
		goto b3
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = lX
	if lX != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lY {
		goto b4
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lZ
	if lZ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
b4:
	l1 = 0
	if be != 0 {
		goto fB
	}
	cs = 0
	ct = l1
	bf = aN
	goto j
fc:
	kp = 0
	kq = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if kp <= kq {
		kr = kq
		goto fd
	}
	mg = 0
	mh = 592
	mi = kp
	goto aU
fe:
	kF = 0
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[182])))
	sA = m.G5
	sB = m.Env.PyDict_SetItem(m, aq, sz, sA)
	a = m.M
	if kF <= sB {
		goto al
	}
	c8 = kF
	c9 = 595
	goto t
fh:
	ss = m.Env.PyObject_GetItem(m, d, kx)
	a = m.M
	bF = ss
	goto fi
fk:
	sG = m.Env.PyObject_GetItem(m, d, kI)
	a = m.M
	K = sG
	goto fl
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -1
	en = m.Env.PyObject_GetIter(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = en
	if en == 0 {
		goto aY
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(en)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(sJ)+112))
	if kM == 0 {
		goto aY
	}
	eo = kM
	goto fp
i:
	co = 0
	mq = co
	mr = bJ
	ms = bK
	mt = bL
	mu = bM
	mv = bN
	mw = co
	mx = co
	my = co
	mz = co
	mA = bO
	mB = cl
	mC = bP
	goto aS
b5:
	cn = 0
	bJ = cn
	bK = cn
	bL = ly
	bM = 597
	bN = cn
	bO = cn
	bP = cn
	goto i
fC:
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sV = m.G9
	sW = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[186])))
	if kZ == sV {
		goto fD
	}
	sX = m.G10
	if kZ != sX {
		goto fE
	}
fD:
	sY = Fn8438(m, d, k0)
	a = m.M
	y = sY
fF:
	if y != 0 {
		goto fG
	}
	eu = 0
	ey = eu
	ez = bH
	eA = 597
	eB = eu
	eC = eu
b6:
	bJ = o
	bK = ey
	bL = ez
	bM = eA
	bN = eB
	bO = 0
	bP = eC
	goto i
fH:
	et = 0
	if ar != 0 {
		cs = et
		ct = et
		bf = ar
		goto j
	}
	l7 = et
	l8 = 0
	l9 = 596
	goto aX
y:
	kV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kV {
		goto b7
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kW
	if kW != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
b7:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c4
	Fn8127(m, ar)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8127(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	sR = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[187])))
	sS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(sS)+72))
	if kY == c4 {
		goto fI
	}
	sT = m.T0[kY].(func(*base.Module, int32, int32) int32)(m, c, kX)
	a = m.M
	o = sT
fJ:
	bH = 0
	if o != 0 {
		goto fC
	}
	ly = bH
	goto b5
fq:
	kT = m.T0[eo].(func(*base.Module, int32) int32)(m, aM)
	a = m.M
	if kT != 0 {
		aN = kT
		goto fs
	}
	kU = m.Env.PyErr_Occurred(m)
	a = m.M
	if kU == 0 {
		goto y
	}
	sO = m.G15
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	sQ = Fn8202(m, kU, sP)
	a = m.M
	if sQ == 0 {
		goto fH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
bZ:
	*(*int32)(unsafe.Add(a, uint32(er))) = kS + 1
	es = er
	goto b0
fr:
	if kP <= c3 {
		goto y
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aM+c3<<2+16)))
	kR = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < kR {
		es = eq
		goto b0
	}
	kS = kR
	er = eq
	goto bZ
fI:
	sU = m.Env.PyObject_GetAttr(m, c, kX)
	a = m.M
	o = sU
	goto fJ
fE:
	sZ = m.Env.PyObject_GetItem(m, d, k0)
	a = m.M
	y = sZ
	goto fF
fG:
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k1 {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k1 + 1
fK:
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s0 = m.G9
	s1 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[169])))
	if k2 == s0 {
		goto fL
	}
	s2 = m.G10
	if k2 != s2 {
		goto fM
	}
fL:
	s3 = Fn8438(m, d, k3)
	a = m.M
	bI = s3
fN:
	if bI != 0 {
		goto fO
	}
	k4 = 0
	bJ = o
	bK = y
	bL = bH
	bM = 597
	bN = k4
	bO = l0
	bP = k4
	goto i
fM:
	s4 = m.Env.PyObject_GetItem(m, d, k3)
	a = m.M
	bI = s4
	goto fN
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	ev = m.Env.PyObject_VectorcallMethod(m, s6, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ev
	Fn8127(m, l0)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < k5 {
		goto b8
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = k6
	if k6 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
b8:
	if ev == 0 {
		goto b9
	}
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto b9
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s7 = m.G9
	s8 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[188])))
	if k7 == s7 {
		goto fP
	}
	s9 = m.G10
	if k7 != s9 {
		goto fQ
	}
fP:
	ta = Fn8438(m, d, k8)
	a = m.M
	c5 = ta
fR:
	if c5 == 0 {
		lv = bH
		goto ca
	}
	bc = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bc != 0 {
		goto fS
	}
	bJ = o
	bK = y
	bL = bH
	bM = 597
	bN = 0
	bO = z
	bP = c5
	goto i
b9:
	lx = 0
	ey = y
	ez = bH
	eA = 597
	eB = lx
	eC = lx
	goto b6
fQ:
	tb = m.Env.PyObject_GetItem(m, d, k8)
	a = m.M
	c5 = tb
	goto fR
ca:
	lw = 0
	bJ = o
	bK = y
	bL = lv
	bM = 597
	bN = lw
	bO = z
	bP = lw
	goto i
fS:
	tc = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(tc))) = c5
	k9 = 0
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[189])))
	tf = m.Env.PyDict_SetItem(m, z, te, bc)
	a = m.M
	if !(k9 <= tf) {
		bJ = o
		bK = y
		bL = bc
		bM = 597
		bN = 0
		bO = z
		bP = k9
		goto i
	}
	la = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < la {
		goto cb
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lb
	if lb != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cb:
	lc = 0
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[183])))
	ti = m.Env.PyDict_SetItem(m, z, th, cl)
	a = m.M
	if ti < lc {
		lv = lc
		goto ca
	}
	ld = 0
	tj = Fn8513(m, z, aq)
	a = m.M
	if !(ld <= tj) {
		ey = y
		ez = ld
		eA = 597
		eB = z
		eC = 0
		goto b6
	}
	tk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	tl = m.G32
	if tk == tl {
		goto fT
	}
	tm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cm = o
	li = tm
	lj = -2147483646
	lk = aY
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = li
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	tn = Fn8160(m, cm, lk, lj, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = tn
	to = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn8127(m, to)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ll = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ll {
		goto cc
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lm
	if lm != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cc:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ln = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < ln {
		goto cd
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = lo
	if lo != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	lp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lp {
		goto ce
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lq
	if lq != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ce:
	lr = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lr {
		goto cf
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ls
	if ls != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cf:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c7 != 0 {
		goto fV
	}
	ly = 0
	goto b5
fT:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c6
	ew = *(*int32)(unsafe.Add(a, uint32(o)+8))
	le = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < le {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = le + 1
fW:
	lf = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < lf {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = lf + 1
fX:
	lg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lg {
		goto cg
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lh
	if lh != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
cg:
	cm = ew
	li = c6
	lj = 3
	lk = b + 88
	goto fU
fV:
	lt = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < lt {
		h = d
		f = aq
		l = cl
		goto Z
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lu
	if lu != 0 {
		h = d
		f = aq
		l = cl
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	h = d
	f = aq
	l = cl
	goto Z
an:
	goto dq
ft:
	lD = m.Env.PyErr_Occurred(m)
	a = m.M
	if lD == 0 {
		goto ch
	}
	tr = m.G20
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = m.Env.PyErr_GivenExceptionMatches(m, lD, ts)
	a = m.M
	if tt != 0 {
		goto fY
	}
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lE
	eL = lE
	goto an
ch:
	eE = Fn8170(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eE
	lF = 0
	if eE == lF {
		eL = lF
		goto an
	}
	bd = eE
	goto fv
fY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ch
fw:
	tx = m.Env.PyObject_GetAttr(m, bd, lG)
	a = m.M
	V = tx
	goto fx
fz:
	eH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(V)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < lN {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = lN + 1
fZ:
	lO = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < lO {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = lO + 1
f0:
	lP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lP {
		goto ci
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lQ
	if lQ != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ci:
	lR = 2
	cq = eH
	bQ = eI
	lS = b + 88
	goto fA
fB:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	tC = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if !(tC <= eK) {
		*(*int32)(unsafe.Add(a, uint32(cr)+8)) = eK + 1
		tD = *(*int32)(unsafe.Add(a, uint32(cr)+12))
		*(*int32)(unsafe.Add(a, uint32(tD+eK<<2))) = be
		ar = aN
		goto bY
	}
	tE = m.Env.PyList_Append(m, cr, be)
	a = m.M
	l2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < l2 {
		goto cj
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = l3
	if l3 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cj:
	if tE == 0 {
		ar = aN
		goto bY
	}
	cs = be
	ct = l1
	bf = aN
	goto j
cE:
	tI = m.Env.PyObject_GetAttr(m, as, mD)
	a = m.M
	at = tI
	goto cF
cH:
	tN = m.Env.PyObject_GetItem(m, ay, mI)
	a = m.M
	au = tN
	goto cI
aB:
	tS = m.Env.PyObject_GetAttr(m, at, au)
	a = m.M
	L = tS
	goto cJ
cL:
	tX = m.Env.PyObject_GetItem(m, ay, mP)
	a = m.M
	j = tX
	goto cM
p:
	goto cO
cN:
	t2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t3 = m.G9
	if t2 != t3 {
		goto f1
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if t4 != 1 {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	av = j
z:
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mU
	t6 = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[158])))
	t7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(t7)+64))
	if mW == mU {
		goto f3
	}
	t8 = m.G1
	t9 = m.Env.Py_EnterRecursiveCall(m, t8+14230)
	a = m.M
	if t9 != 0 {
		goto ap
	}
	eQ = m.T0[mW].(func(*base.Module, int32, int32, int32) int32)(m, L, mV, av)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eQ == 0 {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eQ
	cw = eQ
f5:
	mX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < mX {
		goto ck
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mY
	if mY != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ck:
	mZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < mZ {
		goto cl
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = m0
	if m0 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cl:
	m1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = m1
	ue = *(*int32)(unsafe.Add(a, uint32(b)+124))
	uf = m.Env.PyDict_SetItem(m, ue, dv, cw)
	a = m.M
	if uf == m1 {
		goto f6
	}
	aO = 0
	goto c
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eO
	t5 = m.G9
	eP = Fn8160(m, t5, aY, -2147483647, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eP
	if eP == eO {
		goto p
	}
	mS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mS {
		goto cm
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mT
	if mT != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cm:
	av = eP
	goto z
f2:
	cv = m.Env.PyDict_Copy(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	if cv == 0 {
		goto p
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(mQ <= 1073741823) {
		av = cv
		goto z
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mR
	if mR != 0 {
		av = cv
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	av = cv
	goto z
f3:
	eR = m.Env.PyObject_Call(m, L, mV, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eR
	if eR == 0 {
		goto p
	}
	cw = eR
	goto f5
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aO = L
	goto c
f4:
	ua = m.Env.PyErr_Occurred(m)
	a = m.M
	if ua != 0 {
		goto ap
	}
	ub = m.G1
	uc = m.G24
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	m.Env.PyErr_SetString(m, ud, ub+53532)
	a = m.M
	goto ap
f6:
	m2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < m2 {
		goto cn
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = m3
	if m3 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cn:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+112))
	O = ay
	P = dv
	fu = ug
	goto cA
cq:
	uh = *(*int32)(unsafe.Add(a, uint32(w)))
	dg = A
	dh = 0
	e0 = uh
	di = B
	dj = C
	dk = D
	dl = E
	dm = F
	dn = G
	e1 = w
	do = H
	goto as
}
