//go:build !arm64 && !amd64

package p30

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p29"
	"unsafe"
)

func Fn1326(m *base.Module, l0 int32) int32 {
	a := m.M
	var cw, ov, b, fz, fA, fB, ow, dZ, ox, bq, fC, fD, oy, oz, oA, fE int32
	var d0, ah, oB, oC, cx, cy, fF, fG, fH, fI, br, aV, fJ, fK, fL, c int32
	var fM, fN, fO, fP, fQ, d1, bs, oD, fR, oE, oF, oG, oH, oI, fS, fT int32
	var oJ, fU, oK, bt, aW, oL, cz, fV, oM, d2, oN, bu, fW, fX, oO, oP int32
	var oQ, fY, oR, d3, oS, bv, fZ, f0, oT, f1, f2, f3, f4, oU, f5, f6 int32
	var oV, d4, oW, bw, f7, f8, oX, oY, oZ, f9, o0, d5, o1, ai, o2, o3 int32
	var cA, cB, ga, gb, gc, gd, bx, aX, ge, gf, z, gg, gh, cC, gi, gj int32
	var gk, o4, aj, gl, o5, o6, gm, gn, cD, gp, o7, gq, cE, gr, gs, by int32
	var o8, o9, pa, pb, pc, d6, pd, gt, gu, pe, pf, pg, ph, bz, gv, bA int32
	var gw, bB, bC, gx, J, pi, gy, gz, d7, pj, d8, aY, bD, gA, gB, gC int32
	var cF, pk, pl, d9, gD, pm, pn, po, ea, gE, gF, gG, gH, gI, pp, pq int32
	var pr, ps, gJ, gK, gL, gM, gN, gO, bE, bF, bG, pt, gP, pu, gQ, pv int32
	var gR, gS, e, f, pw, px, py, pz, gT, gU, gV, cG, pA, pB, ak, cH int32
	var pC, gW, pD, gX, pE, pF, T, gY, gZ, pG, cI, g0, cJ, pH, pI, al int32
	var g1, pJ, pK, g2, pL, pM, pN, pO, pP, pQ, cK, cL, g3, g4, g5, g6 int32
	var bH, eb, g7, g8, aZ, g9, ha, hb, hc, hd, he, ec, hf, hg, a0, am int32
	var pR, ed, aA, pS, hh, ee, hi, ef, hj, pT, aB, E, K, hk, hl, pU int32
	var eg, pV, bI, hm, hn, pW, pX, pY, ho, eh, hp, an, pZ, p0, cM, cN int32
	var hq, hr, hs, ht, a1, bJ, hu, hv, A, hw, hx, ei, hy, hz, hA, hB int32
	var p1, p2, hC, hD, cO, hE, p3, hF, cP, hG, hH, bK, p4, p5, p6, p7 int32
	var ej, hI, hJ, p8, p9, qa, bL, hK, bM, hL, bN, bO, hM, L, hN, hO int32
	var ek, qb, el, ab, bP, hP, hQ, hR, qc, hS, hT, qd, qe, qf, qg, qh int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, ao, bQ, ap, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, Q, cQ, id, ie, aq, ig, ih, ii, cR, ij int32
	var ik, cS, il, im, cT, in, io, ar, cU, ip, a2, iq, a3, ir, n, ac int32
	var is, qi, em, qj, bR, it, iu, qk, ql, qm, iv, en, aC, qn, iw, qo int32
	var ix, qp, qq, o, iy, iz, qr, qs, qt, qu, iA, qv, iB, eo, iC, ep int32
	var eq, iD, iE, er, iF, qw, bS, iG, es, et, iH, qx, iI, eu, a4, qy int32
	var qz, qA, cV, ev, iJ, ew, iK, qB, iL, ex, iM, qC, iN, bT, ey, qD int32
	var cW, iO, iP, iQ, qE, qF, cX, iR, iS, iT, iU, iV, iW, cY, iX, as int32
	var qG, ez, aD, qH, iY, eA, iZ, eB, i0, qI, aE, F, N, i1, i2, qJ int32
	var eC, qK, bU, i3, i4, qL, qM, qN, eD, eE, eF, at, qO, qP, cZ, c0 int32
	var i5, i6, i7, i8, a5, bV, i9, ja, B, jb, jc, c1, jd, je, jf, qQ int32
	var qR, jg, jh, c2, ji, qS, jj, c3, jk, jl, bW, qT, qU, qV, qW, eG int32
	var jm, jn, qX, qY, qZ, eH, bX, jo, bY, jp, eI, eJ, jq, jr, js, O int32
	var jt, ju, eK, q0, eL, au, bZ, jv, jw, jx, jy, q1, jz, jA, q2, q3 int32
	var q4, q5, q6, jB, jC, aF, aG, jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	var R, S, c4, jM, jN, jO, jP, jQ, jR, c5, jS, jT, av, eM, jU, a6 int32
	var jV, a7, jW, ad, p, jX, q7, eN, q8, b0, jY, jZ, q9, ra, rb, j0 int32
	var ae, rc, j1, rd, j2, re, rf, v, j3, j4, rg, rh, ri, rj, j5, rk int32
	var j6, eO, j7, eP, eQ, j8, j9, eR, ka, rl, b1, kb, eS, eT, kc, rm int32
	var kd, eU, a8, rn, ro, rp, c6, eV, ke, eW, kf, rq, kg, eX, kh, rr int32
	var ki, b2, eY, rs, c7, kj, kk, rt, ru, c8, kl, km, kn, ko, kp, kq int32
	var c9, kr, da, a9, w, ks, rv, kt, rw, rx, ry, rz, b3, eZ, ku, kv int32
	var rA, kw, rB, rC, rD, rE, rF, kx, rG, ky, rH, b4, kz, rI, kA, db int32
	var kB, kC, b5, aw, kD, rJ, e0, rK, b6, kE, kF, rL, rM, rN, kG, aH int32
	var kH, kI, kJ, kK, kL, rO, rP, rQ, rR, dc, kM, rS, e1, rT, b7, kN int32
	var kO, rU, rV, rW, kP, af, rX, rY, b8, b9, kQ, kR, e2, e3, kS, kT int32
	var ax, dd, aI, de, kU, ca, kV, kW, kX, kY, df, kZ, k0, k1, dg, k2 int32
	var k3, k4, dh, k5, k6, k7, di, k8, k9, la, lb, lc, ld, le, lf, lg int32
	var U, V, dj, lh, li, lj, dk, lk, ll, lm, dl, ln, lo, lp, dm, lq int32
	var lr, ls, lt, lu, lv, lw, cb, cc, W, X, Y, lx, dn, ly, lz, lA int32
	var lB, lC, lD, lE, ba, bb, bc, lF, do, lG, lH, lI, lJ, lK, lL, lM int32
	var lN, lO, d, i, rZ, dp, e4, e5, lP, r0, lQ, lR, lS, r1, r2, r3 int32
	var r4, r5, lT, r6, r7, r8, e6, lU, lV, r9, sa, lW, dq, lX, sb, lY int32
	var sc, sd, se, e7, dr, lZ, l1, sf, sg, sh, si, l2, l3, l4, ds, x int32
	var bd, sj, l5, e8, sk, sl, sm, sn, cd, e9, l6, l7, so, l8, sp, sq int32
	var sr, ss, st, l9, su, ma, sv, ce, mb, sw, mc, be, md, me, fa, fb int32
	var bf, mf, sx, fc, sy, cf, mg, mh, sz, sA, sB, mi, fd, cg, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, sC, fe, sD, dt, mt, mu, sE, sF int32
	var sG, mv, mw, sH, sI, mx, ff, my, bg, ag, fg, mz, mA, aJ, sJ, sK int32
	var sL, du, dv, mB, mC, mD, mE, mF, bh, ch, mG, C, mH, mI, mJ, mK int32
	var mL, mM, ci, mN, sM, sN, mO, mP, dw, mQ, sO, mR, dx, mS, mT, cj int32
	var sP, sQ, sR, sS, fh, mU, mV, sT, sU, sV, ck, mW, cl, mX, cm, cn int32
	var mY, P, mZ, m0, fi, sW, fj, bi, co, m1, m2, m3, fk, sX, m4, m5 int32
	var sY, sZ, s0, m6, s1, s2, m7, m8, m9, na, nb, nc, nd, ne, nf, D int32
	var cp, j, ng, nh, ni, nj, s3, nk, s4, nl, s5, s6, aK, nm, nn, s7 int32
	var s8, no, np, nq, nr, s9, dy, ta, dz, tb, tc, aL, cq, fl, td, te int32
	var ay, tf, ns, tg, nt, th, ti, Z, nu, nv, tj, tk, bj, bk, nw, nx int32
	var fm, fn, ny, nz, dA, aM, dB, cr, tl, tm, bl, nA, nB, fo, tn, nC int32
	var nD, nE, nF, nG, to, tp, aN, cs, fp, tq, tr, az, ts, nH, tt, nI int32
	var tu, tv, aa, nJ, nK, tw, tx, bm, bn, nL, nM, fq, fr, nN, nO, dC int32
	var aO, dD, ct, ty, tz, bo, nP, nQ, fs, tA, nR, nS, nT, nU, nV, nW int32
	var nX, cu, cv, tB, ft, nY, nZ, bp, fu, dE, n0, n1, tC, fv, n2, g int32
	var h, n3, aP, aQ, fw, G, H, I, fx, dF, dG, dH, dI, dJ, dK, dL int32
	var q, r, k, s, t, u, y, l, dM, n4, n5, dN, n6, n7, dO, n8 int32
	var n9, dP, oa, ob, dQ, oc, od, dR, oe, of, og, oh, oi, oj, ok, fy int32
	var dS, dT, dU, dV, dW, dX, ol, om, dY, aR, aS, aT, aU, on, oo, op int32
	var oq, or, os, ot, ou int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pb, pg, pr, pO, p7, qa, qf, qF, qW, qZ, q4, ru, r5, sS, sV, s0
	cw = 0
	ov = m.G0
	b = ov - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cw
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fz {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fz + 1
co:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fA
	fB = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[0])))
	dZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[1])))
	ox = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, ow, dZ, ox)
	a = m.M
	if bq == fA {
		goto cp
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fC {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fC + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bq
	ah = bq
cr:
	oB = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	oC = m.G32
	if oB == oC {
		goto cs
	}
	br = ah
	aV = 0
	fJ = -2147483648
	fK = b + 252
ct:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aV
	c = Fn1001(m, br, fK, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	if aV == fL {
		goto B
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fM {
		goto B
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fN
	if fN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fP {
		goto aP
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fQ
	if fQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	if c != 0 {
		goto cu
	}
	d1 = fO
aQ:
	bs = 0
	dF = bs
	dG = d1
	dH = bs
	dI = bs
	dJ = bs
	dK = 1499
	dL = bs
C:
	q = dF
	r = l0
	k = dG
	s = dH
	t = dI
	u = dJ
	y = dK
	l = dL
b:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dM == 0 {
		goto D
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < n4 {
		goto D
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = n5
	if n5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
D:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dN == 0 {
		goto E
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < n6 {
		goto E
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = n7
	if n7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
E:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dO == 0 {
		goto F
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n8 {
		goto F
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n9
	if n9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
F:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dP == 0 {
		goto G
	}
	oa = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oa {
		goto G
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ob
	if ob != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
G:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dQ == 0 {
		goto H
	}
	oc = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < oc {
		goto H
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = od
	if od != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
H:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dR == 0 {
		goto I
	}
	oe = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oe {
		goto I
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = of
	if of != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	og = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < og {
		goto J
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = oh
	if oh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if k == 0 {
		goto K
	}
	oi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oi {
		goto K
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oj
	if oj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	ok = m.G1
	Fn1009(m, ok+7947, y, ok+2354)
	a = m.M
	fy = 0
	if s == fy {
		dY = fy
		aR = q
		aS = r
		aT = t
		aU = u
		goto L
	}
	dS = fy
	dT = q
	dU = r
	dV = s
	dW = t
	dX = u
cv:
	ol = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ol {
		dY = dS
		aR = dT
		aS = dU
		aT = dW
		aU = dX
		goto L
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = om
	if om != 0 {
		dY = dS
		aR = dT
		aS = dU
		aT = dW
		aU = dX
		goto L
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	dY = dS
	aR = dT
	aS = dU
	aT = dW
	aU = dX
L:
	if aT == 0 {
		goto M
	}
	on = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < on {
		goto M
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oo
	if oo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
M:
	if aR == 0 {
		goto N
	}
	op = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < op {
		goto N
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = oq
	if oq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
N:
	if aU == 0 {
		goto O
	}
	or = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < or {
		goto O
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = os
	if os != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
O:
	if aS == 0 {
		goto P
	}
	ot = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ot {
		goto P
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ou
	if ou != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
P:
	m.G0 = b + 256
	return dY
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	oD = m.G5
	fR = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < fR {
		goto cw
	}
	oE = m.G5
	*(*int32)(unsafe.Add(a, uint32(oE))) = fR + 1
cw:
	oF = m.G33
	if l0 == oF {
		goto aR
	}
	oG = m.G34
	if l0 == oG {
		goto aR
	}
	oH = m.G5
	if l0 != oH {
		goto cx
	}
aR:
	oI = m.G33
	fU = base.B2i32(l0 == oI)
cy:
	oK = m.G5
	if fU != 0 {
		goto cz
	}
	e = l0
	f = oK
aS:
	pw = m.G33
	if e == pw {
		goto aT
	}
	px = m.G34
	if e == px {
		goto aT
	}
	py = m.G5
	if e != py {
		goto cA
	}
aT:
	pz = m.G33
	gV = base.B2i32(e == pz)
cB:
	if gV != 0 {
		goto cC
	}
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cG
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[2])))
	ak = Fn998(m, pB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ak
	cH = 1504
	if ak == cG {
		aP = cG
		aQ = cH
		goto g
	}
	pC = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[3])))
	pD = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if gX == 0 {
		goto cD
	}
	pE = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, ak, gW)
	a = m.M
	T = pE
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = T
	if T == 0 {
		aP = cG
		aQ = cH
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gY {
		goto aU
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gZ
	if gZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aU:
	pG = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[4])))
	g0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < g0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = g0 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cI
	cJ = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[5])))
	al = m.Env.PyObject_VectorcallMethod(m, pI, b+248, int32(-2147483646), cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = al
	Fn975(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cJ
	if al != 0 {
		goto cG
	}
	aP = cJ
	aQ = 1505
g:
	fw = 0
	q = fw
	r = e
	k = aP
	s = c
	t = f
	u = fw
	y = aQ
	l = fw
	goto b
cp:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto aV
	}
	oy = m.G8
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = m.Env.PyErr_GivenExceptionMatches(m, fD, oz)
	a = m.M
	if oA != 0 {
		goto cH
	}
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fE
	d1 = fE
	goto aQ
aV:
	d0 = Fn1012(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d0
	if d0 != 0 {
		ah = d0
		goto cr
	}
	d1 = 0
	goto aQ
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cs:
	cx = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fF {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fF + 1
cI:
	fG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fG {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fG + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cy
	fH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fH {
		goto aW
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fI
	if fI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aW:
	br = cy
	aV = cx
	fJ = 1
	fK = b + 248
	goto ct
c:
	fx = 0
	dF = fx
	dG = G
	dH = c
	dI = H
	dJ = fx
	dK = I
	dL = fx
	goto C
cx:
	fS = 0
	fT = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	oJ = m.G5
	if fS <= fT {
		fU = fT
		goto cy
	}
	G = fS
	H = oJ
	I = 1501
	goto c
cz:
	bt = 0
	aW = Fn1176(m, l0, bt, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aW
	oL = m.G5
	cz = 1501
	if aW == bt {
		G = bt
		H = oL
		I = cz
		goto c
	}
	fV = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[0])))
	d2 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[6])))
	oN = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, oM, d2, oN)
	a = m.M
	if bu == 0 {
		goto cK
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fW {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fW + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bu
	bv = bu
cM:
	fZ = 0
	f0 = m.Env.PySequence_Contains(m, bv, aW)
	a = m.M
	oT = m.G5
	if f0 < fZ {
		G = fZ
		H = oT
		I = cz
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f1 {
		goto aX
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f2
	if f2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f3 {
		goto aY
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f4
	if f4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	oU = m.G5
	if f0 == 1 {
		goto cN
	}
	e = l0
	f = oU
	goto aS
cK:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto aZ
	}
	oO = m.G8
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = m.Env.PyErr_GivenExceptionMatches(m, fX, oP)
	a = m.M
	if oQ != 0 {
		goto cO
	}
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fY
	oR = m.G5
	G = fY
	H = oR
	I = cz
	goto c
aZ:
	d3 = Fn1012(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d3
	oS = m.G5
	if d3 == 0 {
		G = bt
		H = oS
		I = cz
		goto c
	}
	bv = d3
	goto cM
cO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cN:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f5
	f6 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[0])))
	d4 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[7])))
	oW = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, oV, d4, oW)
	a = m.M
	if bw == f5 {
		goto cP
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = f7 + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bw
	ai = bw
cR:
	o2 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	o3 = m.G32
	if o2 == o3 {
		goto cS
	}
	bx = ai
	aX = 0
	ge = b + 252
	gf = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aX
	z = Fn1001(m, bx, ge, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = z
	if aX == 0 {
		goto Q
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gg {
		goto Q
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gh
	if gh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cC
	gi = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gi {
		goto a0
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gj
	if gj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a0:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gk
	o4 = m.G5
	aj = 1502
	if z == gk {
		G = cC
		H = o4
		I = aj
		goto c
	}
	gl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	o5 = m.G16
	if gl == o5 {
		goto cU
	}
	o6 = m.G22
	if gl != o6 {
		goto cV
	}
	gm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if gm != 2 {
		by = gm
		goto a1
	}
	gn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gp {
		gq = gn
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gp + 1
	o7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gq = o7
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gr {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gr + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cE
	bB = cE
	bC = cD
a2:
	gx = *(*int32)(unsafe.Add(a, uint32(z)))
	if gx <= 1073741823 {
		goto cY
	}
	bE = b + 236
	bF = bB
	bG = bC
v:
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	pt = m.G5
	gP = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < gP {
		goto a3
	}
	pu = m.G5
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(pu))) = gQ
	if gQ != 0 {
		goto a3
	}
	pv = m.G5
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gR {
		goto a4
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gS
	if gS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	e = bF
	f = bG
	goto aS
cP:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto a5
	}
	oX = m.G8
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_GivenExceptionMatches(m, f8, oY)
	a = m.M
	if oZ != 0 {
		goto cZ
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f9
	o0 = m.G5
	G = f9
	H = o0
	I = 1502
	goto c
a5:
	d5 = Fn1012(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d5
	o1 = m.G5
	if d5 != 0 {
		ai = d5
		goto cR
	}
	G = 0
	H = o1
	I = 1502
	goto c
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
cS:
	cA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ga {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ga + 1
c0:
	gb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gb {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gb + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cB
	gc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gc {
		goto a6
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gd
	if gd != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a6:
	bx = cB
	aX = cA
	ge = b + 248
	gf = 2
	goto cT
a7:
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	bE = gL
	bF = gM
	bG = gN
	goto v
cY:
	gJ = gx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gJ
	gK = b + 236
	if gJ != 0 {
		bE = gK
		bF = bB
		bG = bC
		goto v
	}
	gL = gK
	gM = bB
	gN = bC
	gO = z
	goto a7
cV:
	J = m.Env.PyObject_GetIter(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = J
	pi = m.G5
	if J == 0 {
		G = cC
		H = pi
		I = aj
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gy {
		goto a8
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gz
	if gz != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a8:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d7
	pj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(pj)+112))
	aY = m.T0[d8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aY
	if aY == d7 {
		gA = d7
		goto c2
	}
	bD = m.T0[d8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bD
	if bD != 0 {
		goto c3
	}
	gA = 1
c2:
	gB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gB {
		goto a9
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gC
	if gC != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a9:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cF
	pk = m.G5
	pl = Fn1263(m)
	a = m.M
	if pl == cF {
		goto c4
	}
	d9 = 0
	dF = d9
	dG = cF
	dH = c
	dI = pk
	dJ = d9
	dK = aj
	dL = d9
	goto C
c5:
	bz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bz
	gv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gv {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gv + 1
c6:
	bA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bA
	gw = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gw {
		bB = bA
		bC = bz
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gw + 1
	bB = bA
	bC = bz
	goto a2
a1:
	if by < 3 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	o8 = m.G1
	o9 = m.G39
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_Format(m, pa, o8+98481, b+176)
	a = m.M
	pc = m.G5
	G = cC
	H = pc
	I = aj
	goto c
cU:
	gs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if gs == 2 {
		goto c5
	}
	by = gs
	goto a1
c7:
	d6 = 0
	pd = m.G5
	if by < d6 {
		G = d6
		H = pd
		I = aj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = by
	gt = m.G1
	if by == 1 {
		goto c8
	}
	gu = 26280
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gt + gu
	pe = m.G39
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_Format(m, pf, gt+49410, b+192)
	a = m.M
	ph = m.G5
	G = d6
	H = ph
	I = aj
	goto c
c8:
	gu = 99017
	goto c9
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gA
	gH = m.G1
	if aY != 0 {
		goto da
	}
	gI = 26280
db:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gH + gI
	pp = m.G39
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_Format(m, pq, gH+49410, b+208)
	a = m.M
	ps = m.G5
	G = cF
	H = ps
	I = aj
	goto c
c3:
	gD = 0
	pm = m.T0[d8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	pn = Fn1266(m, pm, 2)
	a = m.M
	po = m.G5
	if !(gD <= pn) {
		ea = 0
		dF = ea
		dG = gD
		dH = c
		dI = po
		dJ = ea
		dK = aj
		dL = ea
		goto C
	}
	gE = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(gE <= 1073741823) {
		bE = b + 232
		bF = bD
		bG = aY
		goto v
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gF
	gG = b + 232
	if gF == 0 {
		gL = gG
		gM = bD
		gN = aY
		gO = J
		goto a7
	}
	bE = gG
	bF = bD
	bG = aY
	goto v
da:
	gI = 99017
	goto db
cA:
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gT <= gU {
		gV = gU
		goto cB
	}
	aP = gT
	aQ = 1503
	goto g
cC:
	a0 = b + 252
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(am)+92))
	ed = pR
dc:
	aA = *(*int32)(unsafe.Add(a, uint32(ed)))
	if aA == 0 {
		goto dd
	}
	pS = m.G5
	if aA != pS {
		goto de
	}
dd:
	hh = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if hh != 0 {
		ed = hh
		goto dc
	}
	ee = 0
	aB = ee
	E = ee
	K = ee
df:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hk
	hl = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[0])))
	eg = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[8])))
	pV = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, pU, eg, pV)
	a = m.M
	if bI == hk {
		goto dg
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hm {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = hm + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bI
	an = bI
di:
	pZ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	p0 = m.G32
	if pZ == p0 {
		goto dj
	}
	a1 = 0
	bJ = an
	hu = a0
	hv = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a1
	A = Fn1001(m, bJ, hu, hv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
	if a1 == 0 {
		goto R
	}
	hw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hw {
		goto R
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hx
	if hx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
R:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ei
	hy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hy {
		goto ba
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hz
	if hz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ba:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hA
	if A == hA {
		Q = ei
		goto d
	}
	hB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	p1 = m.G16
	if hB == p1 {
		goto dl
	}
	p2 = m.G22
	if hB != p2 {
		goto dm
	}
	hC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if hC != 2 {
		bK = hC
		goto bb
	}
	hD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hE {
		hF = hD
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = hE + 1
	p3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hF = p3
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hG {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hG + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cP
	bN = cO
	bO = cP
bc:
	hM = *(*int32)(unsafe.Add(a, uint32(A)))
	if hM <= 1073741823 {
		goto dp
	}
	ao = bN
	bQ = b + 236
	ap = bO
w:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h3
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h4 {
		goto bd
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h5
	if h5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bd:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = h6
	if E == h6 {
		goto S
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h7 {
		goto S
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h8
	if h8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if aB == 0 {
		goto T
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h9 {
		goto T
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ia
	if ia != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	if K == 0 {
		d = ao
		i = ap
		goto h
	}
	ib = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ib {
		d = ao
		i = ap
		goto h
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ic
	if ic != 0 {
		d = ao
		i = ap
		goto h
	}
	lN = ao
	lO = ap
dq:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	d = lN
	i = lO
h:
	rZ = m.G5
	if f == rZ {
		goto be
	}
	dp = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dp
	e4 = 0
	e5 = 1516
	if dp == e4 {
		g = e4
		h = e5
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lP {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = lP + 1
dr:
	r0 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	*(*int32)(unsafe.Add(a, uint32(r0))) = f
	lQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+56))
	if lR == 0 {
		goto ds
	}
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+8))
	if lS != 0 {
		goto dt
	}
ds:
	r1 = *(*int32)(unsafe.Add(a, uint32(lQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r1
	r2 = m.G1
	r3 = m.G26
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = m.Env.PyErr_Format(m, r4, r2+9702, b+64)
	a = m.M
	g = e4
	h = e5
a:
	n3 = 0
	q = d
	r = i
	k = g
	s = c
	t = f
	u = n3
	y = h
	l = n3
	goto b
cD:
	pF = m.Env.PyObject_GetAttr(m, ak, gW)
	a = m.M
	T = pF
	goto cE
cG:
	g1 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	pJ = m.G15
	if g1 == pJ {
		goto du
	}
	pK = m.G5
	if al != pK {
		g2 = m.G1
		pL = *(*int32)(unsafe.Add(a, uint32(g1)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = g2 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = pL
		pM = m.G26
		pN = *(*int32)(unsafe.Add(a, uint32(pM)))
		pO = m.Env.PyErr_Format(m, pN, g2+26051, b)
		a = m.M
		aP = cJ
		aQ = 1505
		goto g
	}
du:
	pP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pQ = m.G32
	if pP == pQ {
		goto dv
	}
	bH = T
	eb = 0
	g7 = b + 252
	g8 = -2147483647
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = al
	aZ = Fn1001(m, bH, g7, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aZ
	Fn975(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g9 {
		goto bf
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ha
	if ha != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bf:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hc {
		goto bg
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hd
	if hd != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bg:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = he
	if aZ == he {
		aP = hb
		aQ = cH
		goto g
	}
	ec = 0
	Fn1044(m, aZ, ec, ec)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hf {
		goto bh
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hg
	if hg != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	aP = ec
	aQ = cH
	goto g
dv:
	cK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < g3 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = g3 + 1
dx:
	g4 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < g4 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = g4 + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cL
	g5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g5 {
		goto bi
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g6
	if g6 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bi:
	bH = cL
	eb = cK
	g7 = b + 248
	g8 = 2
	goto dw
de:
	hi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hi {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = hi + 1
dz:
	ef = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hj {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = hj + 1
dA:
	pT = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	aB = aA
	E = ef
	K = pT
	goto df
j:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cR == 0 {
		goto U
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ij {
		goto U
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ik
	if ik != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
U:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cS == 0 {
		goto V
	}
	il = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < il {
		goto V
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = im
	if im != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
V:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cT == 0 {
		goto W
	}
	in = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < in {
		goto W
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = io
	if io != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
W:
	ar = *(*int32)(unsafe.Add(a, uint32(am)+88))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ar
	if ar != 0 {
		goto dB
	}
	ip = 0
	n = ip
	ac = ip
X:
	is = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[0])))
	em = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[2])))
	qj = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, qi, em, qj)
	a = m.M
	if bR == 0 {
		goto dC
	}
	it = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < it {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = it + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bR
	aC = bR
dE:
	qn = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[3])))
	qo = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if ix == 0 {
		goto dF
	}
	qp = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, aC, iw)
	a = m.M
	o = qp
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = o
	if o == 0 {
		goto bj
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iy {
		goto bk
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iz
	if iz != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	if n == o {
		cW = 1
		goto Y
	}
	qr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+84))
	if -1 < qs {
		goto Z
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if qt&64 == 0 {
		goto Z
	}
	qu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(qu)+84))
	if -1 < iA {
		goto bl
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if qv&64 == 0 {
		goto bl
	}
	iB = 1
	if n == o {
		bS = iB
		goto k
	}
	eo = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if eo == 0 {
		goto dH
	}
	iC = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if 1 <= iC {
		goto dI
	}
	iG = 0
dJ:
	cW = iG
Y:
	iO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iO {
		goto bm
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iP
	if iP != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bm:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = iQ
	if ar == iQ {
		goto bn
	}
	qE = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if qE == ac {
		goto bn
	}
	qF = m.Env.PyException_SetTraceback(m, ar, ac)
	a = m.M
bn:
	cX = *(*int32)(unsafe.Add(a, uint32(am)+88))
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = ar
	if cX == 0 {
		goto aa
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iR {
		goto aa
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iS
	if iS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aa:
	if n == 0 {
		goto ab
	}
	iT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iT {
		goto ab
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iU
	if iU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	if ac == 0 {
		goto ac
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iV {
		goto ac
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iW
	if iW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cY
	if cW != 0 {
		goto dK
	}
	ba = cY
	bb = 1507
	bc = 0
l:
	lF = *(*int32)(unsafe.Add(a, uint32(am)+92))
	do = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = aB
	if do == 0 {
		goto ad
	}
	lG = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lG {
		goto ad
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lH
	if lH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ad:
	if E == 0 {
		goto ae
	}
	lI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lI {
		goto ae
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lJ
	if lJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	lK = 0
	if K == lK {
		goto af
	}
	lL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lL {
		goto af
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lM
	if lM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	q = 0
	r = e
	k = ba
	s = c
	t = f
	u = lK
	y = bb
	l = bc
	goto b
m:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ig
	if aq == ig {
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ih {
		goto j
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ii
	if ii != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto j
d:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cQ == 0 {
		aq = Q
		goto m
	}
	id = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < id {
		aq = Q
		goto m
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ie
	if ie != 0 {
		aq = Q
		goto m
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aq = Q
	goto m
dg:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto bo
	}
	pW = m.G8
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_GivenExceptionMatches(m, hn, pX)
	a = m.M
	if pY != 0 {
		goto dL
	}
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ho
	Q = ho
	goto d
bo:
	eh = Fn1012(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eh
	hp = 0
	if eh == hp {
		Q = hp
		goto d
	}
	an = eh
	goto di
dL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dj:
	cM = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(an)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hq {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = hq + 1
dM:
	hr = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < hr {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = hr + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cN
	hs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hs {
		goto bp
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ht
	if ht != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bp:
	a1 = cM
	bJ = cN
	hu = b + 248
	hv = 2
	goto dk
bq:
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
	ao = hZ
	bQ = h0
	ap = h2
	goto w
dp:
	hX = hM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hX
	hY = b + 236
	if hX != 0 {
		ao = bN
		bQ = hY
		ap = bO
		goto w
	}
	hZ = bN
	h0 = hY
	h1 = A
	h2 = bO
	goto bq
dm:
	L = m.Env.PyObject_GetIter(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = L
	if L != 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	goto j
dP:
	bL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bL
	hK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hK {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hK + 1
dQ:
	bM = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bM
	hL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hL {
		bN = bL
		bO = bM
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = hL + 1
	bN = bL
	bO = bM
	goto bc
bb:
	if bK < 3 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	p4 = m.G1
	p5 = m.G39
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_Format(m, p6, p4+98481, b+128)
	a = m.M
	Q = ei
	goto d
dl:
	hH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if hH == 2 {
		goto dP
	}
	bK = hH
	goto bb
dR:
	ej = 0
	if bK < ej {
		Q = ej
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bK
	hI = m.G1
	if bK == 1 {
		goto dS
	}
	hJ = 26280
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hI + hJ
	p8 = m.G39
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_Format(m, p9, hI+49410, b+144)
	a = m.M
	Q = ej
	goto d
dS:
	hJ = 99017
	goto dT
dO:
	hN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hN {
		goto br
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hO
	if hO != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
br:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ek
	qb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	el = *(*int32)(unsafe.Add(a, uint32(qb)+112))
	ab = m.T0[el].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ab
	if ab == ek {
		hP = ek
		goto dU
	}
	bP = m.T0[el].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bP
	if bP != 0 {
		goto dV
	}
	hP = 1
dU:
	hQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hQ {
		goto bs
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hR
	if hR != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	qc = Fn1263(m)
	a = m.M
	if qc != 0 {
		aq = ab
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hP
	hS = m.G1
	if ab != 0 {
		goto dW
	}
	hT = 26280
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hS + hT
	qd = m.G39
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_Format(m, qe, hS+49410, b+160)
	a = m.M
	Q = ab
	goto d
dV:
	qg = m.T0[el].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	qh = Fn1266(m, qg, 2)
	a = m.M
	if qh < 0 {
		Q = ab
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(L)))
	if hU <= 1073741823 {
		goto dY
	}
	ao = ab
	bQ = b + 244
	ap = bP
	goto w
dW:
	hT = 99017
	goto dX
dY:
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hV
	hW = b + 244
	if hV == 0 {
		hZ = ab
		h0 = hW
		h1 = L
		h2 = bP
		goto bq
	}
	ao = ab
	bQ = hW
	ap = bP
	goto w
dB:
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a2
	iq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iq {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = iq + 1
dZ:
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a3
	if a3 == 0 {
		n = a2
		ac = 0
		goto X
	}
	ir = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ir {
		n = a2
		ac = a3
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ir + 1
	n = a2
	ac = a3
	goto X
bt:
	ba = lE
	bb = 1508
	bc = 0
	goto l
bj:
	lE = 0
	goto bt
dC:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto bu
	}
	qk = m.G8
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_GivenExceptionMatches(m, iu, ql)
	a = m.M
	if qm != 0 {
		goto d0
	}
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iv
	lE = iv
	goto bt
bu:
	en = Fn1012(m, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = en
	if en == 0 {
		goto bj
	}
	aC = en
	goto dE
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dF:
	qq = m.Env.PyObject_GetAttr(m, aC, iw)
	a = m.M
	o = qq
	goto dG
Z:
	qD = m.Env.PyErr_GivenExceptionMatches(m, n, o)
	a = m.M
	cW = qD
	goto Y
bl:
	if iA&67108864 == 0 {
		goto Z
	}
	es = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= es {
		goto d1
	}
	ey = 0
bv:
	cW = ey
	goto Y
k:
	iG = bS
	goto dJ
dH:
	er = n
d2:
	if er == 0 {
		goto d3
	}
	iF = *(*int32)(unsafe.Add(a, uint32(er)+128))
	if iF != o {
		er = iF
		goto d2
	}
	bS = iB
	goto k
dI:
	ep = eo + 16
	eq = iC + -1
d4:
	iD = *(*int32)(unsafe.Add(a, uint32(ep)))
	iE = base.B2i32(iD == o)
	if iD == o {
		bS = iE
		goto k
	}
	if eq != 0 {
		ep = ep + 4
		eq = eq + -1
		goto d4
	}
	bS = iE
	goto k
d3:
	qw = m.G30
	bS = base.B2i32(o == qw)
	goto k
d1:
	et = o + 16
	iH = es
d5:
	qx = *(*int32)(unsafe.Add(a, uint32(et)))
	if n == qx {
		goto d6
	}
	iI = iH + -1
	if iI != 0 {
		et = et + 4
		iH = iI
		goto d5
	}
	eu = 0
d7:
	a4 = *(*int32)(unsafe.Add(a, uint32(o+16+eu<<2)))
	qy = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+84))
	if -1 < qz {
		goto n
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if qA&64 == 0 {
		goto n
	}
	cV = 1
	if n == a4 {
		bT = cV
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if ev == 0 {
		goto d8
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if iJ < 1 {
		goto n
	}
	ew = ev + 16
	iK = iJ
d9:
	qB = *(*int32)(unsafe.Add(a, uint32(ew)))
	if qB == a4 {
		bT = cV
		goto o
	}
	iL = iK + -1
	if iL == 0 {
		goto n
	}
	ew = ew + 4
	iK = iL
	goto d9
d6:
	ey = 1
	goto bv
o:
	ey = bT
	goto bv
ea:
	bT = 0
	goto o
n:
	iN = eu + 1
	if iN != es {
		eu = iN
		goto d7
	}
	goto ea
d8:
	ex = n
eb:
	if ex == 0 {
		goto ec
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ex)+128))
	if iM != a4 {
		ex = iM
		goto eb
	}
	bT = cV
	goto o
ec:
	qC = m.G30
	if a4 == qC {
		bT = cV
		goto o
	}
	goto n
dK:
	iX = m.G1
	Fn1009(m, iX+7947, 1507, iX+2354)
	a = m.M
	Fn1169(m, am, b+240, b+232, b+236)
	a = m.M
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qG = *(*int32)(unsafe.Add(a, uint32(as)+92))
	ez = qG
ed:
	aD = *(*int32)(unsafe.Add(a, uint32(ez)))
	if aD == 0 {
		goto ee
	}
	qH = m.G5
	if aD != qH {
		goto ef
	}
ee:
	iY = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	if iY != 0 {
		ez = iY
		goto ed
	}
	eA = 0
	aE = eA
	F = eA
	N = eA
eg:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i1
	i2 = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[0])))
	eC = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[9])))
	qK = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, qJ, eC, qK)
	a = m.M
	if bU == i1 {
		goto eh
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < i3 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = i3 + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bU
	at = bU
ej:
	qO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	qP = m.G32
	if qO == qP {
		goto ek
	}
	a5 = 0
	bV = at
	i9 = a0
	ja = -2147483647
el:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a5
	B = Fn1001(m, bV, i9, ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = B
	if a5 == 0 {
		goto ag
	}
	jb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jb {
		goto ag
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jc
	if jc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ag:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c1
	jd = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jd {
		goto bw
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = je
	if je != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bw:
	if B == 0 {
		eH = c1
		goto ah
	}
	jf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qQ = m.G16
	if jf == qQ {
		goto em
	}
	qR = m.G22
	if jf != qR {
		goto en
	}
	jg = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jg != 2 {
		bW = jg
		goto bx
	}
	jh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ji {
		jj = jh
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ji + 1
	qS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	jj = qS
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jk {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = jk + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c3
	eI = c2
	eJ = c3
by:
	jq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jq {
		goto bz
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jr
	if jr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	aF = eI
	aG = eJ
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jD {
		goto bA
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jE
	if jE != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bA:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jF
	if F == jF {
		goto aj
	}
	jG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jG {
		goto aj
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jH
	if jH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	if aE == 0 {
		goto ak
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jI {
		goto ak
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jJ
	if jJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ak:
	if N == 0 {
		U = aF
		V = aG
		goto i
	}
	jK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jK {
		U = aF
		V = aG
		goto i
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jL
	if jL == 0 {
		lf = aF
		lg = aG
		goto bB
	}
	U = aF
	V = aG
i:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dj == 0 {
		goto al
	}
	lh = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lh {
		goto al
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = li
	if li != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
al:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lj
	dk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dk == lj {
		goto am
	}
	lk = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lk {
		goto am
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = ll
	if ll != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
am:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lm
	dl = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dl == lm {
		goto an
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ln {
		goto an
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lo
	if lo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
an:
	lp = *(*int32)(unsafe.Add(a, uint32(am)+92))
	dm = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = aB
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = lq
	if dm == lq {
		goto ao
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lr {
		goto ao
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ls
	if ls != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
ao:
	if E == 0 {
		goto ap
	}
	lt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lt {
		goto ap
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lu
	if lu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	if K == 0 {
		d = U
		i = V
		goto h
	}
	lv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lv {
		d = U
		i = V
		goto h
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lw
	if lw == 0 {
		lN = U
		lO = V
		goto dq
	}
	d = U
	i = V
	goto h
ef:
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iZ {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iZ + 1
eq:
	eB = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < i0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = i0 + 1
er:
	qI = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	aE = aD
	F = eB
	N = qI
	goto eg
f:
	lx = *(*int32)(unsafe.Add(a, uint32(as)+92))
	dn = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = aE
	if dn == 0 {
		goto aq
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ly {
		goto aq
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lz
	if lz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aq:
	if F == 0 {
		goto ar
	}
	lA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lA {
		goto ar
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lB
	if lB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	if N == 0 {
		ba = W
		bb = X
		bc = Y
		goto l
	}
	lC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lC {
		ba = W
		bb = X
		bc = Y
		goto l
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lD
	if lD != 0 {
		ba = W
		bb = X
		bc = Y
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ba = W
	bb = X
	bc = Y
	goto l
p:
	W = cb
	X = cc
	Y = 0
	goto f
bC:
	cb = 0
	cc = 1511
	goto p
as:
	cb = 0
	cc = 1514
	goto p
bB:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	U = lf
	V = lg
	goto i
e:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c4 == 0 {
		goto at
	}
	jM = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jM {
		goto at
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jN
	if jN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
at:
	if R == 0 {
		goto au
	}
	jO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jO {
		goto au
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jP
	if jP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	if S == 0 {
		goto av
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jQ {
		goto av
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jR
	if jR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c5 == 0 {
		goto aw
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jS {
		goto aw
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = jT
	if jT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aw:
	av = *(*int32)(unsafe.Add(a, uint32(as)+88))
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = av
	if av != 0 {
		goto es
	}
	jU = 0
	ad = jU
	p = jU
ax:
	jX = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[0])))
	eN = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[2])))
	q8 = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, q7, eN, q8)
	a = m.M
	if b0 == 0 {
		goto et
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jY {
		ae = b0
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = jY + 1
	ae = b0
bD:
	rc = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[3])))
	rd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if j2 == 0 {
		goto eu
	}
	re = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, ae, j1)
	a = m.M
	v = re
ev:
	if v != 0 {
		goto ew
	}
	W = 0
	X = 1511
	Y = ae
	goto f
eh:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto bE
	}
	qL = m.G8
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = m.Env.PyErr_GivenExceptionMatches(m, i4, qM)
	a = m.M
	if qN != 0 {
		goto ex
	}
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eD
	R = eD
	S = eD
	goto e
bE:
	eE = Fn1012(m, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eE
	eF = 0
	if eE == eF {
		R = eF
		S = eF
		goto e
	}
	at = eE
	goto ej
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
ek:
	cZ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < i5 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = i5 + 1
ey:
	i6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < i6 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = i6 + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c0
	i7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i7 {
		goto bF
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i8
	if i8 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bF:
	a5 = cZ
	bV = c0
	i9 = b + 248
	ja = 2
	goto el
en:
	js = 0
	O = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if O == js {
		R = c1
		S = js
		goto e
	}
	jt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jt {
		goto bG
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ju
	if ju != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bG:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eK
	q0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(q0)+112))
	au = m.T0[eL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if au == eK {
		jv = eK
		goto eA
	}
	bZ = m.T0[eL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bZ
	if bZ != 0 {
		goto eB
	}
	jv = 1
eA:
	jw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jw {
		goto bH
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jx
	if jx != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bH:
	jy = 0
	q1 = Fn1263(m)
	a = m.M
	if q1 != 0 {
		R = au
		S = jy
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jv
	jz = m.G1
	if au != 0 {
		goto eC
	}
	jA = 26280
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jz + jA
	q2 = m.G39
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, jz+49410, b+112)
	a = m.M
	R = au
	S = jy
	goto e
eE:
	bX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bX
	jo = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jo {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = jo + 1
eF:
	bY = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bY
	jp = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jp {
		eI = bX
		eJ = bY
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = jp + 1
	eI = bX
	eJ = bY
	goto by
ah:
	R = eH
	S = 0
	goto e
bx:
	if bW < 3 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	qT = m.G1
	qU = m.G39
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = m.Env.PyErr_Format(m, qV, qT+98481, b+80)
	a = m.M
	R = c1
	S = 0
	goto e
em:
	jl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jl == 2 {
		goto eE
	}
	bW = jl
	goto bx
eG:
	eG = 0
	if bW < eG {
		eH = eG
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	jm = m.G1
	if bW == 1 {
		goto eH
	}
	jn = 26280
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jm + jn
	qX = m.G39
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, jm+49410, b+96)
	a = m.M
	eH = eG
	goto ah
eH:
	jn = 99017
	goto eI
eB:
	q5 = m.T0[eL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	q6 = Fn1266(m, q5, 2)
	a = m.M
	if 0 <= q6 {
		goto eJ
	}
	R = au
	S = O
	goto e
eC:
	jA = 99017
	goto eD
eJ:
	jB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jB {
		aF = au
		aG = bZ
		goto ai
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jC
	if jC != 0 {
		aF = au
		aG = bZ
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aF = au
	aG = bZ
	goto ai
es:
	a6 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a6
	jV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jV {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = jV + 1
eK:
	a7 = *(*int32)(unsafe.Add(a, uint32(av)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a7
	if a7 == 0 {
		ad = 0
		p = a6
		goto ax
	}
	jW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jW {
		ad = a7
		p = a6
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = jW + 1
	ad = a7
	p = a6
	goto ax
et:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto eL
	}
	q9 = m.G8
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	rb = m.Env.PyErr_GivenExceptionMatches(m, jZ, ra)
	a = m.M
	if rb == 0 {
		goto bC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eL:
	j0 = Fn1012(m, eN)
	a = m.M
	if j0 == 0 {
		goto bC
	}
	ae = j0
	goto bD
eu:
	rf = m.Env.PyObject_GetAttr(m, ae, j1)
	a = m.M
	v = rf
	goto ev
ew:
	j3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < j3 {
		goto bI
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = j4
	if j4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bI:
	if p == v {
		c7 = 1
		goto ay
	}
	rg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+84))
	if -1 < rh {
		goto az
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if ri&64 == 0 {
		goto az
	}
	rj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(rj)+84))
	if -1 < j5 {
		goto bJ
	}
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if rk&64 == 0 {
		goto bJ
	}
	j6 = 1
	if p == v {
		b1 = j6
		goto q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if eO == 0 {
		goto eM
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	if 1 <= j7 {
		goto eN
	}
	kb = 0
eO:
	c7 = kb
ay:
	kj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kj {
		goto bK
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kk
	if kk != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bK:
	if av == 0 {
		goto bL
	}
	rt = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if rt == ad {
		goto bL
	}
	ru = m.Env.PyException_SetTraceback(m, av, ad)
	a = m.M
bL:
	c8 = *(*int32)(unsafe.Add(a, uint32(as)+88))
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = av
	if c8 == 0 {
		goto aA
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kl {
		goto aA
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = km
	if km != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aA:
	if p == 0 {
		goto aB
	}
	kn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kn {
		goto aB
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ko
	if ko != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aB:
	if ad == 0 {
		goto aC
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kp {
		goto aC
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kq
	if kq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c9
	if c7 != 0 {
		goto eP
	}
	cb = c9
	cc = 1510
	goto p
az:
	rs = m.Env.PyErr_GivenExceptionMatches(m, p, v)
	a = m.M
	c7 = rs
	goto ay
bJ:
	if j5&67108864 == 0 {
		goto az
	}
	eS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= eS {
		goto eQ
	}
	eY = 0
bM:
	c7 = eY
	goto ay
q:
	kb = b1
	goto eO
eM:
	eR = p
eR:
	if eR == 0 {
		goto eS
	}
	ka = *(*int32)(unsafe.Add(a, uint32(eR)+128))
	if ka != v {
		eR = ka
		goto eR
	}
	b1 = j6
	goto q
eN:
	eP = eO + 16
	eQ = j7 + -1
eT:
	j8 = *(*int32)(unsafe.Add(a, uint32(eP)))
	j9 = base.B2i32(j8 == v)
	if j8 == v {
		b1 = j9
		goto q
	}
	if eQ != 0 {
		eP = eP + 4
		eQ = eQ + -1
		goto eT
	}
	b1 = j9
	goto q
eS:
	rl = m.G30
	b1 = base.B2i32(v == rl)
	goto q
eQ:
	eT = v + 16
	kc = eS
eU:
	rm = *(*int32)(unsafe.Add(a, uint32(eT)))
	if p == rm {
		goto eV
	}
	kd = kc + -1
	if kd != 0 {
		eT = eT + 4
		kc = kd
		goto eU
	}
	eU = 0
eW:
	a8 = *(*int32)(unsafe.Add(a, uint32(v+16+eU<<2)))
	rn = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+84))
	if -1 < ro {
		goto r
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if rp&64 == 0 {
		goto r
	}
	c6 = 1
	if p == a8 {
		b2 = c6
		goto s
	}
	eV = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if eV == 0 {
		goto eX
	}
	ke = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	if ke < 1 {
		goto r
	}
	eW = eV + 16
	kf = ke
eY:
	rq = *(*int32)(unsafe.Add(a, uint32(eW)))
	if rq == a8 {
		b2 = c6
		goto s
	}
	kg = kf + -1
	if kg == 0 {
		goto r
	}
	eW = eW + 4
	kf = kg
	goto eY
eV:
	eY = 1
	goto bM
s:
	eY = b2
	goto bM
eZ:
	b2 = 0
	goto s
r:
	ki = eU + 1
	if ki != eS {
		eU = ki
		goto eW
	}
	goto eZ
eX:
	eX = p
e0:
	if eX == 0 {
		goto e1
	}
	kh = *(*int32)(unsafe.Add(a, uint32(eX)+128))
	if kh != a8 {
		eX = kh
		goto e0
	}
	b2 = c6
	goto s
e1:
	rr = m.G30
	if a8 == rr {
		b2 = c6
		goto s
	}
	goto r
eP:
	kr = m.G1
	Fn1009(m, kr+7947, 1510, kr+2354)
	a = m.M
	Fn1169(m, as, b+224, b+244, b+228)
	a = m.M
	da = 0
	a9 = 1512
	w = Fn1176(m, e, da, da)
	a = m.M
	if w == da {
		cb = da
		cc = a9
		goto p
	}
	ks = 0
	rv = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[10])))
	if w == kt {
		db = ks
		goto aD
	}
	rw = m.G5
	if w == rw {
		goto bN
	}
	rx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ry = m.G15
	if rx != ry {
		goto e2
	}
	rz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if rz != 1 {
		goto bN
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eZ = b3 & 32
	ku = int32(uint32(b3)>>2) & 7
	if ku == 1 {
		goto e3
	}
	if ku != 2 {
		goto e4
	}
	if eZ == 0 {
		goto e5
	}
	if b3&64 != 0 {
		goto e6
	}
	kv = 28
e7:
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(w+kv))))
	b4 = rA
x:
	if b4 == 92 {
		db = ks
		goto aD
	}
bN:
	db = 1
aD:
	kB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kB {
		goto bO
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kC
	if kC != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bO:
	if db == 0 {
		goto bP
	}
	b5 = 0
	aw = Fn1176(m, e, b5, b5)
	a = m.M
	if aw != 0 {
		goto e8
	}
	W = 0
	X = a9
	Y = b5
	goto f
e2:
	kz = 0
	rI = m.Env.PyObject_RichCompare(m, w, kt, int32(3))
	a = m.M
	kA = Fn1191(m, rI)
	a = m.M
	if kz <= kA {
		db = kA
		goto aD
	}
	W = w
	X = a9
	Y = kz
	goto f
e4:
	if eZ == 0 {
		goto e9
	}
	if b3&64 != 0 {
		goto fa
	}
	kx = 28
fb:
	ky = w + kx
fc:
	rH = *(*int32)(unsafe.Add(a, uint32(ky)))
	b4 = rH
	goto x
e5:
	rE = *(*int32)(unsafe.Add(a, uint32(w)+28))
	rF = int32(*(*uint16)(unsafe.Add(a, uint32(rE))))
	b4 = rF
	goto x
e3:
	if eZ == 0 {
		goto fd
	}
	if b3&64 != 0 {
		goto fe
	}
	kw = 28
ff:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(w+kw))))
	b4 = rB
	goto x
e6:
	kv = 20
	goto e7
fd:
	rC = *(*int32)(unsafe.Add(a, uint32(w)+28))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(rC))))
	b4 = rD
	goto x
fe:
	kw = 20
	goto ff
e9:
	rG = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ky = rG
	goto fc
fa:
	kx = 20
	goto fb
bP:
	kM = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[0])))
	e1 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[11])))
	rT = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, rS, e1, rT)
	a = m.M
	if b7 == 0 {
		goto fg
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kN {
		af = b7
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kN + 1
	af = b7
bQ:
	rX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	rY = m.G32
	if rX == rY {
		goto fh
	}
	ax = 0
	dd = -2147483648
	aI = af
	de = a0
aE:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ax
	ca = Fn1001(m, aI, de, dd)
	a = m.M
	if ax == kU {
		goto aF
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kV {
		goto aF
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kW
	if kW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	kX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kX {
		goto bR
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kY
	if kY != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bR:
	if ca == 0 {
		goto as
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if df == 0 {
		goto aG
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kZ {
		goto aG
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = k0
	if k0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aG:
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k1
	dg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dg == k1 {
		goto aH
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < k2 {
		goto aH
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = k3
	if k3 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aH:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k4
	dh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dh == k4 {
		goto aI
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < k5 {
		goto aI
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = k6
	if k6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aI:
	k7 = *(*int32)(unsafe.Add(a, uint32(as)+92))
	di = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = aE
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = k8
	if di == k8 {
		goto aJ
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < k9 {
		goto aJ
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = la
	if la != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aJ:
	if F == 0 {
		goto aK
	}
	lb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lb {
		goto aK
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lc
	if lc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aK:
	if N != 0 {
		goto fi
	}
	U = ca
	V = e
	goto i
e8:
	kD = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[0])))
	e0 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[12])))
	rK = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, rJ, e0, rK)
	a = m.M
	if b6 == 0 {
		goto fj
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kE {
		aH = b6
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = kE + 1
	aH = b6
bS:
	kH = m.Env.PySequence_Contains(m, aH, aw)
	a = m.M
	if 0 <= kH {
		goto fk
	}
	W = aw
	X = a9
	Y = aH
	goto f
fj:
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF == 0 {
		goto fl
	}
	rL = m.G8
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	rN = m.Env.PyErr_GivenExceptionMatches(m, kF, rM)
	a = m.M
	if rN == 0 {
		W = aw
		X = a9
		Y = b5
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fl:
	kG = Fn1012(m, e0)
	a = m.M
	if kG == 0 {
		W = aw
		X = a9
		Y = b5
		goto f
	}
	aH = kG
	goto bS
fk:
	kI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kI {
		goto bT
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kJ
	if kJ != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bT:
	kK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kK {
		goto bU
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kL
	if kL != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bU:
	if kH != 1 {
		goto bP
	}
	rO = m.Env.PyThreadState_Get(m)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, uint32(b)+224))
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rR = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn1034(m, rO, rP, rQ, rR)
	a = m.M
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dc
	cb = dc
	cc = 1513
	goto p
fg:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto fm
	}
	rU = m.G8
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_GivenExceptionMatches(m, kO, rV)
	a = m.M
	if rW == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fm:
	kP = Fn1012(m, e1)
	a = m.M
	if kP == 0 {
		goto as
	}
	af = kP
	goto bQ
fh:
	b8 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kQ {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = kQ + 1
fn:
	kR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kR {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = kR + 1
fo:
	e2 = 1
	e3 = b + 248
	kS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kS {
		ax = b9
		dd = e2
		aI = b8
		de = e3
		goto aE
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kT
	if kT != 0 {
		ax = b9
		dd = e2
		aI = b8
		de = e3
		goto aE
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ax = b9
	dd = e2
	aI = b8
	de = e3
	goto aE
fi:
	ld = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(ld <= 1073741823) {
		U = ca
		V = e
		goto i
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = le
	if le != 0 {
		U = ca
		V = e
		goto i
	}
	lf = ca
	lg = e
	goto bB
be:
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sa = m.G22
	if r9 != sa {
		goto fp
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lW <= dq {
		goto bV
	}
	if dq <= lW>>1 {
		goto bV
	}
	lX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lX {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lX + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq + 1
	sb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sb+dq<<2))) = d
y:
	sf = m.G33
	if i == sf {
		goto bW
	}
	sg = m.G34
	if i == sg {
		goto bW
	}
	sh = m.G5
	if i != sh {
		goto fr
	}
bW:
	si = m.G33
	l4 = base.B2i32(i == si)
fs:
	if l4 != 0 {
		goto ft
	}
	nZ = 0
fu:
	bp = i
	fu = nZ
fv:
	dE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dE
	if dE != 0 {
		goto fw
	}
	q = d
	r = bp
	k = 0
	s = c
	t = f
	u = fu
	y = 1527
	l = 0
	goto b
dt:
	lT = 0
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[13])))
	r8 = m.T0[lS].(func(*base.Module, int32, int32, int32) int32)(m, d, r7, dp)
	a = m.M
	if r8 < lT {
		g = lT
		h = e5
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	lU = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lU {
		goto bX
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lV
	if lV != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	goto be
bY:
	g = n2
	h = 1517
	goto a
fp:
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c
	e7 = 0
	dr = m.Env.PyObject_VectorcallMethod(m, se, b+248, int32(-2147483646), e7)
	a = m.M
	if dr == e7 {
		n2 = e7
		goto bY
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < lZ {
		goto y
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = l1
	if l1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	goto y
bV:
	lY = 0
	sc = m.Env.PyList_Append(m, c, d)
	a = m.M
	if lY <= sc {
		goto y
	}
	n2 = lY
	goto bY
fr:
	l2 = 0
	l3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if l2 <= l3 {
		l4 = l3
		goto fs
	}
	g = l2
	h = 1518
	goto a
ft:
	ds = 0
	x = Fn1176(m, i, ds, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = x
	bd = 1518
	if x == ds {
		g = ds
		h = bd
		goto a
	}
	sj = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[10])))
	if x != l5 {
		goto fx
	}
	be = 1
t:
	md = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < md {
		goto bZ
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = me
	if me != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bZ:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fa
	if be != 0 {
		goto b0
	}
	fb = 0
	bf = Fn1176(m, i, fb, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bf
	if bf == fb {
		g = fa
		h = bd
		goto a
	}
	mf = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[0])))
	fc = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[12])))
	sy = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, sx, fc, sy)
	a = m.M
	if cf == 0 {
		goto fy
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mg {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mg + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cf
	cg = cf
fA:
	mj = 0
	mk = m.Env.PySequence_Contains(m, cg, bf)
	a = m.M
	if mj <= mk {
		goto fB
	}
	ml = 0
	q = d
	r = i
	k = ml
	s = c
	t = f
	u = mj
	y = bd
	l = ml
	goto b
fx:
	e8 = 0
	sk = m.G5
	if x == sk {
		be = e8
		goto t
	}
	sl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sm = m.G15
	if sl != sm {
		goto fC
	}
	sn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if sn != 1 {
		be = e8
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e9 = cd & 32
	l6 = int32(uint32(cd)>>2) & 7
	if l6 == 1 {
		goto fD
	}
	if l6 != 2 {
		goto fE
	}
	if e9 == 0 {
		goto fF
	}
	if cd&64 != 0 {
		goto fG
	}
	l7 = 28
fH:
	so = int32(*(*uint16)(unsafe.Add(a, uint32(x+l7))))
	ce = so
z:
	if ce != 92 {
		be = e8
		goto t
	}
	be = 1
	goto t
fC:
	mb = 0
	sw = m.Env.PyObject_RichCompare(m, x, l5, int32(2))
	a = m.M
	mc = Fn1191(m, sw)
	a = m.M
	if mc < mb {
		g = mb
		h = bd
		goto a
	}
	be = mc
	goto t
fE:
	if e9 == 0 {
		goto fI
	}
	if cd&64 != 0 {
		goto fJ
	}
	l9 = 28
fK:
	ma = x + l9
fL:
	sv = *(*int32)(unsafe.Add(a, uint32(ma)))
	ce = sv
	goto z
fF:
	ss = *(*int32)(unsafe.Add(a, uint32(x)+28))
	st = int32(*(*uint16)(unsafe.Add(a, uint32(ss))))
	ce = st
	goto z
fD:
	if e9 == 0 {
		goto fM
	}
	if cd&64 != 0 {
		goto fN
	}
	l8 = 28
fO:
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(x+l8))))
	ce = sp
	goto z
fG:
	l7 = 20
	goto fH
fM:
	sq = *(*int32)(unsafe.Add(a, uint32(x)+28))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(sq))))
	ce = sr
	goto z
fN:
	l8 = 20
	goto fO
fI:
	su = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ma = su
	goto fL
fJ:
	l9 = 20
	goto fK
b0:
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mr
	ms = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[0])))
	fe = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[15])))
	sD = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, sC, fe, sD)
	a = m.M
	if dt == mr {
		goto fP
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < mt {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = mt + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dt
fR:
	sH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sI = m.G15
	if sH != sI {
		goto fS
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mx {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mx + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	my = c
fU:
	bg = m.Env.PyNumber_Add(m, my, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bg
	ag = 1519
	if bg != 0 {
		goto fV
	}
	g = 0
	h = ag
	goto a
fy:
	mh = m.Env.PyErr_Occurred(m)
	a = m.M
	if mh == 0 {
		goto b1
	}
	sz = m.G8
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_GivenExceptionMatches(m, mh, sA)
	a = m.M
	if sB != 0 {
		goto fW
	}
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mi
	g = mi
	h = bd
	goto a
b1:
	fd = Fn1012(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fd
	if fd == 0 {
		g = fa
		h = bd
		goto a
	}
	cg = fd
	goto fA
fW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b1
fB:
	mm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mm {
		goto b2
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mn
	if mn != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
b2:
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mp {
		goto b3
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = mq
	if mq != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	if mk != 0 {
		nZ = mo
		goto fu
	}
	goto b0
b4:
	g = 0
	h = 1519
	goto a
fP:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto b5
	}
	sE = m.G8
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = m.Env.PyErr_GivenExceptionMatches(m, mu, sF)
	a = m.M
	if sG != 0 {
		goto fX
	}
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mv
	g = mv
	h = 1519
	goto a
b5:
	mw = Fn1012(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mw
	if mw == 0 {
		goto b4
	}
	goto fR
fX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b5
fS:
	ff = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ff
	if ff == 0 {
		goto b4
	}
	my = ff
	goto fU
fV:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+228))
	mz = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < mz {
		goto b6
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = mA
	if mA != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	sJ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	sK = m.G32
	if sJ == sK {
		goto fY
	}
	sL = *(*int32)(unsafe.Add(a, uint32(b)+236))
	mF = -2147483647
	bh = sL
	ch = aJ
	mG = a0
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bh
	C = Fn1001(m, ch, mG, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = C
	if bh == 0 {
		goto aL
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mH {
		goto aL
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mI
	if mI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mJ {
		goto b7
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mK
	if mK != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mL {
		goto b8
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mM
	if mM != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b8:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ci
	if C == ci {
		g = ci
		h = ag
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	sM = m.G16
	if mN == sM {
		goto f0
	}
	sN = m.G22
	if mN != sN {
		goto f1
	}
	mO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if mO != 2 {
		cj = mO
		goto b9
	}
	mP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mQ {
		mR = mP
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = mQ + 1
	sO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	mR = sO
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mS {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = mS + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dx
	cm = dx
	cn = dw
ca:
	mY = *(*int32)(unsafe.Add(a, uint32(C)))
	if mY <= 1073741823 {
		goto f4
	}
	D = cm
	cp = b + 232
	j = cn
A:
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(cp))) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < nh {
		goto cb
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ni
	if ni != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cb:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nj
	s3 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[16])))
	s4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(s4)+72))
	if nl == nj {
		goto f5
	}
	s5 = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, j, nk)
	a = m.M
	aK = s5
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aK
	nm = 1520
	if aK == 0 {
		ft = nm
		goto aM
	}
	nn = 0
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[17])))
	no = Fn1190(m, aK, s8)
	a = m.M
	if nn <= no {
		goto f7
	}
	q = d
	r = D
	k = nn
	s = c
	t = f
	u = j
	y = nm
	l = 0
	goto b
fY:
	du = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < mB {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = mB + 1
f8:
	mC = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < mC {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = mC + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dv
	mD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mD {
		goto cc
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mE
	if mE != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cc:
	mF = 2
	bh = du
	ch = dv
	mG = b + 248
	goto fZ
cd:
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
	D = nd
	cp = ne
	j = nf
	goto A
f4:
	na = mY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = na
	nb = b + 232
	if na != 0 {
		D = cm
		cp = nb
		j = cn
		goto A
	}
	nc = C
	nd = cm
	ne = nb
	nf = cn
	goto cd
f1:
	P = m.Env.PyObject_GetIter(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = P
	if P == 0 {
		g = ci
		h = ag
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mZ {
		goto ce
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = m0
	if m0 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ce:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fi
	sW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(sW)+112))
	bi = m.T0[fj].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bi
	if bi == fi {
		m1 = fi
		goto ga
	}
	co = m.T0[fj].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	if co != 0 {
		goto gb
	}
	m1 = 1
ga:
	m2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < m2 {
		goto cf
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = m3
	if m3 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cf:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fk
	sX = Fn1263(m)
	a = m.M
	if sX != 0 {
		g = fk
		h = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m1
	m4 = m.G1
	if bi != 0 {
		goto gc
	}
	m5 = 26280
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m4 + m5
	sY = m.G39
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = m.Env.PyErr_Format(m, sZ, m4+49410, b+48)
	a = m.M
	g = fk
	h = ag
	goto a
ge:
	ck = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
	mW = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mW {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = mW + 1
gf:
	cl = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cl
	mX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mX {
		cm = cl
		cn = ck
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = mX + 1
	cm = cl
	cn = ck
	goto ca
b9:
	if cj < 3 {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	sP = m.G1
	sQ = m.G39
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = m.Env.PyErr_Format(m, sR, sP+98481, b+16)
	a = m.M
	g = ci
	h = ag
	goto a
f0:
	mT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if mT == 2 {
		goto ge
	}
	cj = mT
	goto b9
gg:
	fh = 0
	if cj < fh {
		g = fh
		h = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj
	mU = m.G1
	if cj == 1 {
		goto gh
	}
	mV = 26280
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mU + mV
	sT = m.G39
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = m.Env.PyErr_Format(m, sU, mU+49410, b+32)
	a = m.M
	g = fh
	h = ag
	goto a
gh:
	mV = 99017
	goto gi
gb:
	m6 = 0
	s1 = m.T0[fj].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	s2 = Fn1266(m, s1, 2)
	a = m.M
	if s2 < m6 {
		g = m6
		h = ag
		goto a
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if m7 <= 1073741823 {
		goto gj
	}
	D = co
	cp = b + 236
	j = bi
	goto A
gc:
	m5 = 99017
	goto gd
gj:
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = m8
	m9 = b + 236
	if m8 == 0 {
		nc = P
		nd = co
		ne = m9
		nf = bi
		goto cd
	}
	D = co
	cp = m9
	j = bi
	goto A
f5:
	s6 = m.Env.PyObject_GetAttr(m, j, nk)
	a = m.M
	aK = s6
	goto f6
aM:
	nY = 0
	q = d
	r = D
	k = nY
	s = c
	t = f
	u = j
	y = ft
	l = nY
	goto b
f7:
	np = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < np {
		goto cg
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nq
	if nq != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cg:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = nr
	s9 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[18])))
	ta = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ta)+72))
	if no == nr {
		goto gk
	}
	if dz == 0 {
		goto gl
	}
	tb = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	aL = tb
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aL
	cq = 1521
	if aL == 0 {
		ft = cq
		goto aM
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fl
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[2])))
	ay = Fn998(m, te)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ay
	if ay != 0 {
		goto gn
	}
	q = d
	r = D
	k = fl
	s = c
	t = f
	u = j
	y = cq
	l = 0
	goto b
u:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	tB = Fn1244(m, c, cv, j, cv)
	a = m.M
	if cv <= tB {
		bp = D
		fu = j
		goto fv
	}
	q = d
	r = D
	k = cv
	s = c
	t = f
	u = j
	y = 1526
	l = 0
	goto b
ch:
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
	cu = nX
	goto u
gk:
	if dz == 0 {
		goto gp
	}
	to = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	aN = to
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aN
	cs = 1524
	if aN == 0 {
		ft = cs
		goto aM
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fp
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[2])))
	az = Fn998(m, tr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = az
	if az != 0 {
		goto gr
	}
	q = d
	r = D
	k = fp
	s = c
	t = f
	u = j
	y = cs
	l = 0
	goto b
gl:
	tc = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	aL = tc
	goto gm
gn:
	tf = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[19])))
	tg = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(tg)+72))
	if nt == 0 {
		goto gs
	}
	th = m.T0[nt].(func(*base.Module, int32, int32) int32)(m, ay, ns)
	a = m.M
	Z = th
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z
	if Z != 0 {
		goto gu
	}
	q = d
	r = D
	k = fl
	s = c
	t = f
	u = j
	y = cq
	l = 0
	goto b
gs:
	ti = m.Env.PyObject_GetAttr(m, ay, ns)
	a = m.M
	Z = ti
	goto gt
gu:
	nu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < nu {
		goto ci
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nv
	if nv != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	tj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	tk = m.G32
	if tj == tk {
		goto gv
	}
	dA = -2147483647
	aM = Z
	dB = a0
	cr = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cr
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tm
	bl = Fn1001(m, aM, dB, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bl
	Fn975(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	nA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nA {
		goto cj
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nB
	if nB != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cj:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fo
	if bl != 0 {
		goto gw
	}
	q = d
	r = D
	k = fo
	s = c
	t = f
	u = j
	y = cq
	l = 0
	goto b
gv:
	bj = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	nw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nw {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = nw + 1
gx:
	nx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < nx {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = nx + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bk
	fm = 2
	fn = b + 248
	ny = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ny {
		dA = fm
		aM = bk
		dB = fn
		cr = bj
		goto aN
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nz
	if nz != 0 {
		dA = fm
		aM = bk
		dB = fn
		cr = bj
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	dA = fm
	aM = bk
	dB = fn
	cr = bj
	goto aN
gw:
	tn = Fn1254(m, aL, bl)
	a = m.M
	if tn == -1 {
		q = d
		r = D
		k = fo
		s = c
		t = f
		u = j
		y = cq
		l = 0
		goto b
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nC {
		goto ck
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nD
	if nD != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	nE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if !(nE <= 1073741823) {
		cu = b + 244
		goto u
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = nF
	nG = b + 244
	if nF == 0 {
		nW = bl
		nX = nG
		goto ch
	}
	cu = nG
	goto u
gp:
	tp = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	aN = tp
	goto gq
gr:
	ts = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[21])))
	tt = *(*int32)(unsafe.Add(a, uint32(az)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(tt)+72))
	if nI == 0 {
		goto gz
	}
	tu = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, az, nH)
	a = m.M
	aa = tu
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aa
	if aa != 0 {
		goto gB
	}
	q = d
	r = D
	k = fp
	s = c
	t = f
	u = j
	y = cs
	l = 0
	goto b
gz:
	tv = m.Env.PyObject_GetAttr(m, az, nH)
	a = m.M
	aa = tv
	goto gA
gB:
	nJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nJ {
		goto cl
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nK
	if nK != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	tw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	tx = m.G32
	if tw == tx {
		goto gC
	}
	dC = -2147483647
	aO = aa
	dD = a0
	ct = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ct
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tz
	bo = Fn1001(m, aO, dD, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bo
	Fn975(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	nP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nP {
		goto cm
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = nQ
	if nQ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cm:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fs
	if bo != 0 {
		goto gD
	}
	q = d
	r = D
	k = fs
	s = c
	t = f
	u = j
	y = cs
	l = 0
	goto b
gC:
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nL {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = nL + 1
gE:
	nM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nM {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = nM + 1
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bn
	fq = 2
	fr = b + 248
	nN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nN {
		dC = fq
		aO = bn
		dD = fr
		ct = bm
		goto aO
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nO
	if nO != 0 {
		dC = fq
		aO = bn
		dD = fr
		ct = bm
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	dC = fq
	aO = bn
	dD = fr
	ct = bm
	goto aO
gD:
	tA = Fn1254(m, aN, bo)
	a = m.M
	if tA == -1 {
		q = d
		r = D
		k = fs
		s = c
		t = f
		u = j
		y = cs
		l = 0
		goto b
	}
	nR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nR {
		goto cn
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nS
	if nS != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	nT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if !(nT <= 1073741823) {
		cu = b + 232
		goto u
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nU
	nV = b + 232
	if nU != 0 {
		cu = nV
		goto u
	}
	nW = bo
	nX = nV
	goto ch
fw:
	n0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n0 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n0 + 1
gG:
	*(*int32)(unsafe.Add(a, uint32(dE)+16)) = c
	n1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < n1 {
		fv = dE
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = n1 + 1
	tC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	fv = tC
gH:
	*(*int32)(unsafe.Add(a, uint32(fv)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dS = fv
	dT = d
	dU = bp
	dV = c
	dW = f
	dX = fu
	goto cv
}
func Fn1373(m *base.Module, l0 int32) int32 {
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
	dD = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[23])))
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
	c = Fn1001(m, bx, fE, fF)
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
	Fn1009(m, ot+17107, aN, ot+2354)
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
	oL = m.G33
	if f == oL {
		goto aS
	}
	oM = m.G34
	if f == oM {
		goto aS
	}
	oN = m.G5
	if f != oN {
		goto cO
	}
aS:
	oO = m.G33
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
	dJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[24])))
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
	t = Fn1001(m, bz, f4, f3)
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
	oZ = m.G16
	if f9 == oZ {
		goto c0
	}
	o0 = m.G22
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
	ph = m.G22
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
	sw = m.G33
	if l == sw {
		goto aZ
	}
	sx = m.G34
	if l == sx {
		goto aZ
	}
	sy = m.G5
	if l != sy {
		goto c7
	}
aZ:
	sz = m.G33
	lY = base.B2i32(l == sz)
c8:
	if lY == 0 {
		goto a0
	}
	dj = 0
	q = Fn1176(m, l, dj, dj)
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
	l2 = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[25])))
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
	e = Fn1176(m, c, -1, 1)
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
	oG = m.G8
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
	dE = Fn1012(m, dD)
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
	dT = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[2])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[3])))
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
	oU = m.G8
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
	dK = Fn1012(m, dJ)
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
	pa = Fn1263(m)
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
	gv = 26280
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gu + gv
	pb = m.G39
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = m.Env.PyErr_Format(m, pc, gu+49410, b+240)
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
	o3 = m.G39
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = m.Env.PyErr_Format(m, o4, o2+98481, b+208)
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
	gh = 26280
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gg + gh
	o6 = m.G39
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = m.Env.PyErr_Format(m, o7, gg+49410, b+224)
	a = m.M
	bE = dM
	goto h
dx:
	gh = 99017
	goto dy
dr:
	pe = m.T0[dQ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	pf = Fn1266(m, pe, 2)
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
	gv = 99017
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
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[14])))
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
	po = m.G8
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_GivenExceptionMatches(m, g1, pp)
	a = m.M
	if pq == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	g2 = Fn1012(m, dT)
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
	sr = Fn1263(m)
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
	qr = m.G33
	if k == qr {
		goto bg
	}
	qs = m.G34
	if k == qs {
		goto bg
	}
	qt = m.G5
	if k != qt {
		goto dD
	}
bg:
	qu = m.G33
	iq = base.B2i32(k == qu)
dE:
	if iq != 0 {
		goto dF
	}
	qv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qw = m.G22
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
	Fn1009(m, ht+17107, aA, ht+2354)
	a = m.M
	Fn1169(m, ah, b+256, b+252, b+260)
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
	aU = Fn1176(m, B, bJ, bJ)
	a = m.M
	if aU == bJ {
		cf = bJ
		cg = d5
		ch = pM
		goto i
	}
	hx = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[0])))
	d6 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[6])))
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
	pA = m.G30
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
	pG = m.G30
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
	pP = m.G8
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
	hA = Fn1012(m, d6)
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
	d7 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[7])))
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
	h = Fn1001(m, bM, hR, hQ)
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
	p6 = m.G16
	if hW == p6 {
		goto d7
	}
	p7 = m.G22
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
	pY = m.G8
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
	hL = Fn1012(m, d7)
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
	qa = m.G39
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = m.Env.PyErr_Format(m, qb, p9+98481, b+160)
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
	h4 = 26280
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h3 + h4
	qf = m.G39
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_Format(m, qg, h3+49410, b+176)
	a = m.M
	qi = m.G5
	bQ = h
	bR = eb
	bS = aC
	bT = qi
	goto u
eg:
	h4 = 99017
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
	qm = Fn1266(m, ql, 2)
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
	p = Fn1176(m, k, bn, bn)
	a = m.M
	if p == bn {
		eP = iL
		goto au
	}
	iM = 1
	qB = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[25])))
	if p == iN {
		cX = iM
		goto av
	}
	qC = m.G5
	if p == qC {
		goto bE
	}
	qD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qE = m.G15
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
	qR = m.G22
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
	i2 = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[18])))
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
	em = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[2])))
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
	i8 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[19])))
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
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[14])))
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
	iU = Fn1191(m, qO)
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
	sl = Fn1263(m)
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
	ep = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[26])))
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
	w = Fn1001(m, b1, jH, jG)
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
	rq = m.G16
	if jM == rq {
		goto eI
	}
	rr = m.G22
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
	rD = m.G33
	if d == rD {
		goto bZ
	}
	rE = m.G34
	if d == rE {
		goto bZ
	}
	rF = m.G5
	if d != rF {
		goto eL
	}
bZ:
	rG = m.G33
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
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[14])))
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
	q2 = m.G8
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_GivenExceptionMatches(m, i6, q3)
	a = m.M
	if q4 == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eO:
	i7 = Fn1012(m, em)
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
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rc
	V = Fn1001(m, bZ, jh, jg)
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
	re = m.G22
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
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[14])))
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
	rl = m.G8
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = m.Env.PyErr_GivenExceptionMatches(m, jA, rm)
	a = m.M
	if rn == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eX:
	jB = Fn1012(m, ep)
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
	ru = m.G39
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = m.Env.PyErr_Format(m, rv, rt+98481, b+112)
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
	jU = 26280
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jT + jU
	rx = m.G39
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.Env.PyErr_Format(m, ry, jT+49410, b+128)
	a = m.M
	c4 = et
	goto D
e5:
	jU = 99017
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
	rC = Fn1266(m, rB, 2)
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
	rR = m.G22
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
	ks = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[18])))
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
	rK = m.G26
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = m.Env.PyErr_Format(m, rL, rJ+9702, b+96)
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
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[14])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[2])))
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
	ky = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[19])))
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
	r2 = m.G8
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
	kx = Fn1012(m, eA)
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
	bq = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[28])))
	kD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kD {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = kD + 1
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[5])))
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
	sc = m.G15
	if kH == sc {
		goto fl
	}
	sd = m.G5
	if aG != sd {
		kI = m.G1
		se = *(*int32)(unsafe.Add(a, uint32(kH)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = kI + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = se
		sf = m.G26
		sg = *(*int32)(unsafe.Add(a, uint32(sf)))
		sh = m.Env.PyErr_Format(m, sg, kI+26051, b+80)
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
	bs = Fn1001(m, b8, kN, kO)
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
	sk = Fn1254(m, L, bs)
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
	lr = 26280
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lq + lr
	sm = m.G39
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, lq+49410, b+144)
	a = m.M
	eQ = aE
	eR = b2
	eS = eJ
	goto at
fr:
	lr = 99017
	goto fs
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lF
	lI = m.G1
	if aD != 0 {
		goto ft
	}
	lJ = 26280
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lI + lJ
	ss = m.G39
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.Env.PyErr_Format(m, st, lI+49410, b+192)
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
	lJ = 99017
	goto fu
cg:
	tM = m.G33
	if i == tM {
		goto ch
	}
	tN = m.G34
	if i == tN {
		goto ch
	}
	tO = m.G5
	if i != tO {
		goto fv
	}
ch:
	tP = m.G33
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
	fl = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[29])))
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
	nT = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[30])))
	tW = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(tW)+64))
	if nU == 0 {
		goto fA
	}
	tX = m.G1
	tY = m.Env.Py_EnterRecursiveCall(m, tX+12836)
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
	t4 = m.G22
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
	ub = m.G26
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	ud = m.Env.PyErr_Format(m, uc, ua+62991, b)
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
	sD = m.G15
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
	l9 = Fn1191(m, sN)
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
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[31])))
	mi = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[16])))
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
	eZ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[26])))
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
	x = Fn1001(m, cm, mv, mu)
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
	sY = m.G16
	if mA == sY {
		goto f3
	}
	sZ = m.G22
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
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[32])))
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
	sT = m.G8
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
	e0 = Fn1012(m, eZ)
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
	s9 = Fn1263(m)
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
	mV = 26280
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mU + mV
	ta = m.G39
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_Format(m, tb, mU+49410, b+64)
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
	s2 = m.G39
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = m.Env.PyErr_Format(m, s3, s1+98481, b+32)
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
	mI = 26280
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mH + mI
	s5 = m.G39
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_Format(m, s6, mH+49410, b+48)
	a = m.M
	X = e2
	Y = aK
	goto b
gj:
	mI = 99017
	goto gk
gd:
	mW = 0
	td = m.T0[e6].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	te = Fn1266(m, td, 2)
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
	mV = 99017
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
	m8 = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[18])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[2])))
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
	nf = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[19])))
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
	tn = m.G8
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
	ne = Fn1012(m, e9)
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
	bv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[33])))
	nj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nj {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = nj + 1
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
	tv = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[5])))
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
	tx = m.G15
	if nn == tx {
		goto gv
	}
	ty = m.G5
	if aM != ty {
		no = m.G1
		tz = *(*int32)(unsafe.Add(a, uint32(nn)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = no + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = tz
		tA = m.G26
		tB = *(*int32)(unsafe.Add(a, uint32(tA)))
		tC = m.Env.PyErr_Format(m, tB, no+26051, b+16)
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
	tF = Fn1001(m, cs, nw, nu)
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
	tH = m.G22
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
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[14])))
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
	tS = m.G8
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
	fm = Fn1012(m, fl)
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
	t1 = m.G28
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	m.Env.PyErr_SetString(m, t2, t0+47128)
	a = m.M
	goto aH
fD:
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[14])))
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
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[34])))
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
func Fn5781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5664(m, ix+17051, 168, ix+1996)
	a = m.M
	eP = b
	eQ = iw
m:
	m.G0 = eP + 128
	return eQ
cs:
	iy = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[35])))
	ga = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[36])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[37])))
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
	Fn5664(m, se+17051, fU, se+1996)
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
	yV = Fn5765(m)
	a = m.M
	if yV != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qA
	qD = m.G1
	if b6 != 0 {
		goto cB
	}
	qE = 26280
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qD + qE
	yW = m.G39
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	yY = m.Env.PyErr_Format(m, yX, qD+49410, b+80)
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
	yR = Fn5765(m)
	a = m.M
	if yR != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pI
	pL = m.G1
	if bV != 0 {
		goto cE
	}
	pM = 26280
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pL + pM
	yS = m.G39
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	yU = m.Env.PyErr_Format(m, yT, pL+49410, b+32)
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
	Fn5664(m, ph+17051, 170, ph+1996)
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
	s5 = m.G8
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_GivenExceptionMatches(m, iA, s6)
	a = m.M
	if s7 == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	iB = Fn5667(m, ga)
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
	iG = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[38])))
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
	tg = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[35])))
	gb = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[36])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[39])))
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
	ti = m.G8
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = m.Env.PyErr_GivenExceptionMatches(m, iK, tj)
	a = m.M
	if tk == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	iL = Fn5667(m, gb)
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
	iQ = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[40])))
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
	tt = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[35])))
	gc = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[36])))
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
	iW = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[41])))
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
	tv = m.G8
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = m.Env.PyErr_GivenExceptionMatches(m, iU, tw)
	a = m.M
	if tx == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	iV = Fn5667(m, gc)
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
	i0 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[42])))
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
	tG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[35])))
	ge = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[36])))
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
	i6 = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[43])))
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
	tI = m.G8
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_GivenExceptionMatches(m, i4, tJ)
	a = m.M
	if tK == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c7:
	i5 = Fn5667(m, ge)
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
	ja = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[44])))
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
	tV = m.G16
	if jg == tV {
		goto dd
	}
	tW = m.G22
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
	t8 = m.G22
	if jJ == t8 {
		goto dg
	}
	t9 = m.G16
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
	uc = m.G22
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
	j2 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[45])))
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
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[46])))
	up = m.Env.PyObject_GetOptionalAttr(m, bQ, uo, b+96)
	a = m.M
	if up != 0 {
		goto do
	}
	uq = m.G33
	j4 = *(*int32)(unsafe.Add(a, uint32(uq)))
	if 1073741823 < j4 {
		goto dp
	}
	ur = m.G33
	*(*int32)(unsafe.Add(a, uint32(ur))) = j4 + 1
dp:
	us = m.G33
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
	ut = m.G33
	if aU == ut {
		goto bs
	}
	uu = m.G34
	if aU == uu {
		goto bs
	}
	uv = m.G5
	if aU != uv {
		goto dr
	}
bs:
	uw = m.G33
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
	ux = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[35])))
	gu = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[47])))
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
	l = Fn5662(m, cZ, kl, km)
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
	tZ = m.G39
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = m.Env.PyErr_Format(m, t0, tY+98481, b+48)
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
	jp = 26280
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jo + jp
	t2 = m.G39
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	t4 = m.Env.PyErr_Format(m, t3, jo+49410, b+64)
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
	jp = 99017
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
	t7 = Fn5762(m, t6, 2)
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
	ue = m.G37
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	ug = Fn5686(m, jX, uf)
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
	uz = m.G8
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	uB = m.Env.PyErr_GivenExceptionMatches(m, kf, uA)
	a = m.M
	if uB == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	kg = Fn5667(m, gu)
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
	gy = m.G34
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
	uZ = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[35])))
	gD = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[48])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[45])))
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
	kx = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[49])))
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
	gz = m.G34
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
	kE = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[45])))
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
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[50])))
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
	uT = m.G33
	if aV == uT {
		goto bD
	}
	uU = m.G34
	if aV == uU {
		goto bD
	}
	uV = m.G5
	if aV != uV {
		goto dV
	}
bD:
	uW = m.G33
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
	uX = m.G33
	uY = m.G34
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
	u1 = m.G8
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = m.Env.PyErr_GivenExceptionMatches(m, kW, u2)
	a = m.M
	if u3 == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	kX = Fn5667(m, gD)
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
	aM = Fn5662(m, c1, k4, k3)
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
	u7 = m.G22
	if lb == u7 {
		goto d6
	}
	u8 = m.G16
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
	vb = m.G34
	vc = m.G33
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
	ve = m.G22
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
	lu = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[45])))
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
	vg = m.G37
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	vi = Fn5686(m, lp, vh)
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
	vn = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[35])))
	gN = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[36])))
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
	lC = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[41])))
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
	vp = m.G8
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	vr = m.Env.PyErr_GivenExceptionMatches(m, lA, vq)
	a = m.M
	if vr == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	lB = Fn5667(m, gN)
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
	vw = m.G12
	if c5 != vw {
		goto eo
	}
	lG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vx = m.G12
	if lG != vx {
		goto ep
	}
	yZ = *(*float64)(unsafe.Add(a, uint32(k)+8))
	y0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	vy = m.G33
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
	wv = m.G33
	if i == wv {
		goto bP
	}
	ww = m.G34
	if i == ww {
		goto bP
	}
	wx = m.G5
	if i != wx {
		goto eq
	}
bP:
	wy = m.G33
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
	ma = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[45])))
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
	wu = m.G34
	cb = wu
	goto ai
ak:
	wt = m.G33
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
	wq = m.G34
	i = wq
	goto b
eo:
	vC = m.G11
	if c5 != vC {
		goto ey
	}
	vD = m.G33
	if d == k {
		i = vD
		goto b
	}
	lI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vE = m.G11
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
	vF = m.G33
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
	vz = m.G11
	if lG != vz {
		goto d
	}
	eR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(gP) {
		goto eD
	}
	vA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	vB = m.G33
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
	vL = m.G15
	if c5 != vL {
		goto eF
	}
	vM = m.G33
	if d == k {
		i = vM
		goto b
	}
	vN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vO = m.G15
	if vN != vO {
		goto d
	}
	vP = m.G34
	vQ = m.G33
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
	vI = m.G12
	if lI != vI {
		goto d
	}
	eS = *(*float64)(unsafe.Add(a, uint32(k)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(gV) {
		goto eI
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	vK = m.G33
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
	vS = m.G17
	if c5 != vS {
		goto eK
	}
	vT = m.G33
	if d == k {
		i = vT
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vU = m.G17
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
	vY = m.G33
	if gW == 1 {
		i = vY
		goto b
	}
	vZ = m.G33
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
	v8 = m.G25
	if c5 != v8 {
		goto d
	}
	v9 = m.G33
	if d == k {
		i = v9
		goto b
	}
	lT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	wa = m.G25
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
	wc = m.G33
	if fl == 0 {
		i = wc
		goto b
	}
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(lV))))
	we = int32(*(*uint8)(unsafe.Add(a, uint32(lU))))
	if wd != we {
		goto a
	}
	wf = m.G33
	if fl == 1 {
		i = wf
		goto b
	}
	wg = m.G33
	wh = m.Env.Memcmp(m, lV, lU, fl)
	a = m.M
	if wh != 0 {
		goto a
	}
	i = wg
	goto b
eL:
	v1 = m.G25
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
	v5 = m.G33
	if gX == 1 {
		i = v5
		goto b
	}
	v6 = m.G33
	v7 = m.Env.Memcmp(m, fa, lS, gX)
	a = m.M
	if v7 != 0 {
		goto a
	}
	i = v6
	goto b
eM:
	wi = m.G17
	if lT != wi {
		goto d
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	wj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fm != wj {
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	wk = m.G33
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
	wn = m.G33
	if fm == 1 {
		i = wn
		goto b
	}
	wo = m.G33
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
	wM = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[35])))
	g0 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[51])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[52])))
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
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[53])))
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
	wE = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[53])))
	wF = m.Env.PyObject_GetOptionalAttr(m, bS, wE, b+96)
	a = m.M
	if wF != 0 {
		goto eW
	}
	wG = m.G33
	mc = *(*int32)(unsafe.Add(a, uint32(wG)))
	if 1073741823 < mc {
		goto eX
	}
	wH = m.G33
	*(*int32)(unsafe.Add(a, uint32(wH))) = mc + 1
eX:
	wI = m.G33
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
	wO = m.G8
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	wQ = m.Env.PyErr_GivenExceptionMatches(m, mq, wP)
	a = m.M
	if wQ == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	mr = Fn5667(m, g0)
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
	au = Fn5782(m, cd, g3, g3)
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
	wU = m.G16
	if mK == wU {
		goto e1
	}
	wV = m.G22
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
	w7 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[35])))
	ha = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[54])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[55])))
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
	wY = m.G39
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	w0 = m.Env.PyErr_Format(m, wZ, wX+98481, b)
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
	mT = 26280
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mS + mT
	w1 = m.G39
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	w3 = m.Env.PyErr_Format(m, w2, mS+49410, b+16)
	a = m.M
	fr = mR
	fs = g5
	goto n
fd:
	mT = 99017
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
	w6 = Fn5762(m, w5, 2)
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
	w9 = m.G8
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_GivenExceptionMatches(m, ne, xa)
	a = m.M
	if xb == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ff:
	nf = Fn5667(m, ha)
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
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[56])))
	xh = m.Env.PyDict_SetItem(m, s, xg, aa)
	a = m.M
	if xh < hd {
		ht = de
		hu = hd
		goto R
	}
	xi = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[57])))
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
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[58])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[45])))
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
	xu = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[50])))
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
	xv = m.G33
	if ad == xv {
		goto ca
	}
	xw = m.G34
	if ad == xw {
		goto ca
	}
	xx = m.G5
	if ad != xx {
		goto fs
	}
ca:
	xy = m.G33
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
	xz = m.G33
	xA = m.G34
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
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[59])))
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
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[60])))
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
	n0 = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[61])))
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
	xL = m.G33
	if aP == xL {
		goto cd
	}
	xM = m.G34
	if aP == xM {
		goto cd
	}
	xN = m.G5
	if aP != xN {
		goto fB
	}
cd:
	xO = m.G33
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
	n9 = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[61])))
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
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[61])))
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
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[62])))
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
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[63])))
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
	x8 = m.G33
	if aH == x8 {
		goto cf
	}
	x9 = m.G34
	if aH == x9 {
		goto cf
	}
	ya = m.G5
	if aH != ya {
		goto fM
	}
cf:
	yb = m.G33
	oq = base.B2i32(aH == yb)
fN:
	yc = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[35])))
	if oq == 0 {
		goto fO
	}
	yd = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[64])))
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
	cg = Fn5662(m, dh, oA, oz)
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
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[65])))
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
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[66])))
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
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[66])))
	yN = m.G33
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
	hj = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[67])))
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
	yf = m.G8
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	yh = m.Env.PyErr_GivenExceptionMatches(m, ot, yg)
	a = m.M
	if yh == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fW:
	ou = Fn5667(m, hg)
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
	yt = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[35])))
	hm = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[64])))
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
	ci = Fn5662(m, dl, oW, oV)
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
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[63])))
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
	yp = m.G8
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	yr = m.Env.PyErr_GivenExceptionMatches(m, oL, yq)
	a = m.M
	if yr == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f2:
	hk = Fn5667(m, hj)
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
	yv = m.G8
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = m.Env.PyErr_GivenExceptionMatches(m, oP, yw)
	a = m.M
	if yx == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f3:
	oQ = Fn5667(m, hm)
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
	o8 = m.G33
	hp = base.B2i32(aR == o8)
	if aR == o8 {
		dm = hp
		b1 = aR
		goto t
	}
	yJ = m.G34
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
	pM = 99017
	goto cF
cB:
	qE = 99017
	goto cC
}
func Fn11500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bV, kt, b, dZ, n, ku, d0, kv, d1, kw, kx, o, d2, ky, kz, d3 int32
	var cD, kA, d4, d5, kB, kC, kD, kE, kF, kG, kH, kI, d6, d7, kJ, l int32
	var ab, cE, bW, kK, kL, kM, d8, aw, i, j, f, S, q, ac, ad, am int32
	var d9, kN, kO, aU, bn, ea, eb, cF, cG, ec, ed, bX, bY, an, ax, e int32
	var ee, ef, eg, eh, ei, ej, ek, kP, kQ, kR, ae, kS, el, kT, kU, bZ int32
	var cH, em, en, eo, ep, cI, bo, eq, er, kV, kW, aV, es, et, cJ, kX int32
	var eu, ev, ew, kY, ex, ey, kZ, k0, c, ez, eA, eB, eC, eD, eE, eF int32
	var k1, k2, F, eG, eH, I, ao, eI, k3, k4, eJ, eK, bp, eL, k5, eM int32
	var cK, eN, eO, bq, k6, k7, k8, k9, cL, eP, eQ, la, lb, lc, br, eR int32
	var cM, eS, cN, eT, eU, bs, bt, eV, J, eW, eX, cO, ld, cP, aW, bu int32
	var eY, eZ, e0, cQ, le, e1, e2, lf, lg, lh, e3, li, lj, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, d, k, bv, fd, fe, ff, fg, fh, fi, lk int32
	var ll, lm, ln, fj, fk, fl, fm, b0, fn, lo, lp, lq, fo, lr, ls, lt int32
	var lu, bw, cR, fp, fq, lv, fr, lw, lx, ly, lz, lA, fs, lB, ft, lC int32
	var bx, fu, lD, fv, lE, fw, lF, lG, lH, by, cS, fx, fy, lI, fz, lJ int32
	var lK, lL, lM, lN, fA, lO, fB, lP, bz, fC, lQ, fD, lR, lS, lT, b1 int32
	var lU, cT, ay, lV, fE, cU, fF, cV, fG, lW, aX, aY, aZ, fH, fI, fJ int32
	var fK, lX, lY, lZ, l5, g, bA, l6, l7, l8, l9, ma, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, mb, fU, mc, md, me, mf, bB, cW, fV, fW, mg int32
	var cX, bC, mh, ap, mi, mj, cY, cZ, fX, fY, fZ, f0, bD, c0, f1, f2 int32
	var mk, ml, bE, f3, f4, mm, f5, f6, a0, f7, mn, mo, mp, mq, mr, f8 int32
	var ms, f9, mt, bF, ga, mu, gb, az, mv, c1, aA, mw, gc, c2, gd, c3 int32
	var ge, mx, af, ag, ah, gf, gg, gh, gi, my, mz, mA, mB, aq, ai, mC int32
	var mD, mE, mF, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, mG, mH, a1 int32
	var c4, gu, c5, b2, gv, c6, mI, mJ, a2, gw, gx, mK, mL, gy, mM, mN int32
	var mO, mP, mQ, mR, ar, mS, mT, c7, c8, gz, gA, gB, gC, bG, c9, gD int32
	var gE, bH, gF, gG, b3, gH, gI, b4, gJ, gK, mU, mV, mW, mX, mY, mZ int32
	var m0, m1, gL, gM, m2, aB, bI, gN, gO, gP, gQ, gR, m3, da, m4, bJ int32
	var gS, gT, m5, m6, m7, gU, db, as, m8, m9, b5, b6, gV, gW, gX, gY int32
	var bK, gZ, g0, a3, r, g1, g2, g3, g4, dc, g5, g6, g7, na, nb, a4 int32
	var dd, g8, g9, ha, nc, nd, ne, nf, ng, nh, ni, nj, hb, hc, nk, aC int32
	var h, hd, he, de, df, nl, nm, hf, aD, nn, no, hg, hh, np, nq, a5 int32
	var dg, hi, hj, hk, nr, ns, nt, nu, nv, nw, nx, ny, hl, hm, nz, aE int32
	var bL, hn, dh, nA, nB, bM, nC, T, ho, hp, hq, hr, nD, bN, nE, nF int32
	var nG, nH, nI, nJ, nK, hs, di, nL, nM, nN, aj, nO, nP, nQ, nR, nS int32
	var dj, ht, hu, nT, bO, hv, hw, hx, hy, hz, nU, dk, nV, bP, hA, hB int32
	var nW, nX, nY, hC, dl, aF, hD, nZ, n0, a6, dm, hE, hF, hG, n1, n2 int32
	var n3, n4, n5, n6, n7, n8, hH, hI, n9, a7, a8, oa, ob, oc, od, a9 int32
	var ba, hJ, hK, dn, do, hL, hM, aG, b7, at, b8, G, hN, hO, hP, hQ int32
	var hR, hS, dp, hT, hU, dq, hV, oe, of, hW, au, og, oh, hX, hY, oi int32
	var oj, hZ, dr, ok, h0, h1, ol, om, on, oo, op, oq, or, os, h2, h3 int32
	var ot, s, bQ, ou, ov, ow, h4, ds, dt, h5, h6, h7, h8, h9, bR, ox int32
	var oy, oz, oA, oB, oC, oD, bb, oE, ia, du, ib, ic, oF, oG, id, dv int32
	var oH, ie, ig, oI, oJ, oK, oL, oM, oN, oO, oP, ih, ii, oQ, av, H int32
	var dw, ij, ik, dx, il, im, in, oR, oS, bc, dy, io, ip, iq, oT, oU int32
	var oV, oW, oX, oY, oZ, o0, ir, is, o1, aH, b9, it, iu, iv, iw, ix int32
	var o2, o3, bd, dz, iy, iz, iA, o4, o5, o6, o7, o8, o9, pa, pb, iB int32
	var iC, pc, aI, iD, iE, iF, be, bf, iG, iH, iI, dA, iJ, iK, U, bg int32
	var bh, pd, pe, iL, pf, pg, ph, ca, pi, bS, iM, iN, iO, iP, iQ, iR int32
	var iS, iT, iU, dB, dC, dD, dE, dF, bi, bj, V, bk, dG, iV, cb, iW int32
	var pj, bT, dH, dI, dJ, iX, iY, iZ, pk, cc, i0, cd, pl, pm, ak, i1 int32
	var i2, pn, po, i3, pp, pq, pr, ps, dK, pt, pu, al, ce, pv, pw, bl int32
	var px, py, cf, dL, i4, i5, i6, i7, dM, i8, bU, i9, bm, ja, jb, jc int32
	var jd, je, jf, jg, jh, ji, cg, jj, jk, dN, jl, jm, jn, jo, jp, jq int32
	var pz, dO, dP, dQ, dR, dS, dT, ch, pA, ci, cj, pB, pC, dU, jr, ck int32
	var js, jt, dV, dW, K, L, N, O, P, Q, R, ju, jv, W, X, Y int32
	var Z, jw, jx, jy, jz, jA, jB, aa, t, p, u, E, v, w, x, y int32
	var z, A, B, C, D, cl, jC, jD, cm, jE, jF, jG, jH, cn, jI, jJ int32
	var jK, dX, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, jL int32
	var jM, aJ, cB, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, cC, jN, jO int32
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var j5, j6, j7, j8 int32
	var pD, pE, j9, ka, pF, pG, kb, kc, pH, pI, kd, ke, pJ, pK, kf, kg int64
	var pL, pM, kh, ki, pN, pO, kj, kk, pP, pQ, kl, km, dY, pR, pS, kn int64
	var ko, pT, pU, kp, kq, pV, pW, kr, ks int64
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5 float64
	_, _, _, _, _, _ = k9, lc, lh, mP, nK, ps
	bV = 0
	kt = m.G0
	b = kt - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bV
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dZ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dZ + 1
bA:
	n = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto bB
	}
	jB = 80
bC:
	aa = 0
	t = l1
	p = bV
	u = aa
	E = jB
	v = aa
	w = aa
	x = aa
	y = aa
	z = aa
	A = aa
	B = aa
	C = aa
	D = aa
a:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cl == 0 {
		goto z
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jC {
		goto z
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jD
	if jD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cm == 0 {
		goto A
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jE {
		goto A
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jF
	if jF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
A:
	if p == 0 {
		goto B
	}
	jG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jG {
		goto B
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jH
	if jH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cn == 0 {
		goto C
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jI {
		goto C
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jJ
	if jJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
C:
	jK = m.G1
	Fn11411(m, jK+51152, E, jK+2493)
	a = m.M
	dX = 0
	if n == dX {
		aJ = t
		cB = b
		aK = u
		aL = v
		aM = w
		aN = x
		aO = y
		aP = z
		aQ = A
		aR = B
		aS = C
		aT = D
		cC = dX
		goto D
	}
	co = t
	cp = b
	cq = u
	cr = v
	cs = w
	ct = x
	cu = y
	cv = z
	cw = A
	cx = B
	cy = C
	cz = D
	cA = dX
bD:
	jL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jL {
		aJ = co
		cB = cp
		aK = cq
		aL = cr
		aM = cs
		aN = ct
		aO = cu
		aP = cv
		aQ = cw
		aR = cx
		aS = cy
		aT = cz
		cC = cA
		goto D
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jM
	if jM != 0 {
		aJ = co
		cB = cp
		aK = cq
		aL = cr
		aM = cs
		aN = ct
		aO = cu
		aP = cv
		aQ = cw
		aR = cx
		aS = cy
		aT = cz
		cC = cA
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aJ = co
	cB = cp
	aK = cq
	aL = cr
	aM = cs
	aN = ct
	aO = cu
	aP = cv
	aQ = cw
	aR = cx
	aS = cy
	aT = cz
	cC = cA
D:
	if aM == 0 {
		goto E
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jN {
		goto E
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jO
	if jO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
E:
	if aO == 0 {
		goto F
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jP {
		goto F
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jQ
	if jQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	if aK == 0 {
		goto G
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jR {
		goto G
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jS
	if jS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
G:
	if aN == 0 {
		goto H
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jT {
		goto H
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jU
	if jU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	if aL == 0 {
		goto I
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jV {
		goto I
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jW
	if jW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	if aT == 0 {
		goto J
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jX {
		goto J
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jY
	if jY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
J:
	if aS == 0 {
		goto K
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jZ {
		goto K
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j0
	if j0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
K:
	if aR == 0 {
		goto L
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < j1 {
		goto L
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = j2
	if j2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	if aQ == 0 {
		goto M
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j3 {
		goto M
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j4
	if j4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
M:
	if aP == 0 {
		goto N
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j5 {
		goto N
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j6
	if j6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
N:
	if aJ == 0 {
		goto O
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < j7 {
		goto O
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j8
	if j8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
O:
	m.G0 = cB + 128
	return cC
bB:
	ku = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[68])))
	kv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if d1 == 0 {
		goto bE
	}
	kw = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, n, d0)
	a = m.M
	o = kw
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	if o != 0 {
		goto bG
	}
	jB = 81
	goto bC
bE:
	kx = m.Env.PyObject_GetAttr(m, n, d0)
	a = m.M
	o = kx
	goto bF
bG:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ky = m.G11
	kz = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[69])))
	if d2 != ky {
		goto bH
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cD&1 == 0 {
		goto bI
	}
	kA = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = kA
e:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if l != 0 {
		goto bJ
	}
	ab = 0
	t = l1
	p = bV
	u = ab
	E = 82
	v = ab
	w = o
	x = ab
	y = ab
	z = ab
	A = ab
	B = ab
	C = ab
	D = ab
	goto a
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d4 != 0 {
		goto bL
	}
	d7 = d6
bM:
	kJ = m.Env.PyLong_FromLong(m, d7+-1)
	a = m.M
	l = kJ
	goto e
bH:
	kG = m.G12
	if d2 != kG {
		goto bN
	}
	pX = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	kH = m.Env.PyFloat_FromDouble(m, base.F64_add(pX, float64(-1)))
	a = m.M
	l = kH
	goto e
bI:
	d4 = cD & 2
	d5 = int32(uint32(cD) >> 3)
	if d5 == 1 {
		goto bK
	}
	if d5 != 2 {
		goto bO
	}
	pD = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	j9 = pD<<30 | pE
	if d4 != 0 {
		goto bP
	}
	ka = j9
bQ:
	kB = m.Env.PyLong_FromLongLong(m, ka+-1)
	a = m.M
	l = kB
	goto e
bO:
	kC = m.G11
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+48))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+4))
	kF = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, l1, d3)
	a = m.M
	l = kF
	goto e
bP:
	ka = 0 - j9
	goto bQ
bN:
	kI = m.Env.PyNumber_Subtract(m, l1, d3)
	a = m.M
	l = kI
	goto e
bL:
	d7 = 0 - d6
	goto bM
bJ:
	cE = b + 100
	bW = b + 96 | 4
	kK = m.G5
	kL = m.G34
	kM = m.G33
	d8 = base.B2i32(l2 == kM)
	aw = 0
	i = aw
	j = aw
	f = aw
	S = l1
	q = aw
	ac = aw
	ad = aw
	am = aw
P:
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < d9 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = d9 + 1
bR:
	kN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	kO = m.G32
	if kN == kO {
		goto bS
	}
	bX = cE
	bY = -2147483646
	an = 0
	ax = l4
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	e = Fn11423(m, ax, bX, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if an == 0 {
		goto R
	}
	ee = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ee {
		goto R
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ef
	if ef != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eg {
		goto av
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eh
	if eh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
av:
	ei = 0
	if e != 0 {
		goto bT
	}
	t = S
	p = ei
	u = am
	E = 84
	v = ac
	w = o
	x = ad
	y = l
	z = i
	A = j
	B = f
	C = q
	D = 0
	goto a
aw:
	t = jw
	p = jx
	u = jy
	E = jz
	v = ac
	w = o
	x = ad
	y = l
	z = i
	A = j
	B = f
	C = q
	D = jA
	goto a
c:
	jw = W
	jx = X
	jy = Y
	jz = Z
	jA = 0
	goto aw
ax:
	W = S
	X = ju
	Y = jv
	Z = el
	goto c
b:
	t = K
	p = L
	u = e
	E = N
	v = d
	w = o
	x = k
	y = l
	z = O
	A = P
	B = Q
	C = R
	D = 0
	goto a
S:
	K = c
	L = dV
	N = dW
	O = i
	P = j
	Q = f
	R = q
	goto b
T:
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[70])))
	dU = m.Env.PyUnicode_Join(m, pC, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dU
	jr = 127
	if dU == 0 {
		dV = I
		dW = jr
		goto S
	}
	ck = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ck == 0 {
		dV = I
		dW = jr
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = dU
	js = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < js {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = js + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(ck)+20)) = c
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jt
	co = c
	cp = b
	cq = e
	cr = d
	cs = o
	ct = k
	cu = l
	cv = i
	cw = j
	cx = f
	cy = q
	cz = jt
	cA = ck
	goto bD
bV:
	t = c
	p = 0
	u = e
	E = ci
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = q
	D = cj
	goto a
bS:
	aU = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	bn = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ea {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ea + 1
bW:
	eb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eb {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eb + 1
bX:
	cF = 3
	cG = b + 96
	ec = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ec {
		bX = cG
		bY = cF
		an = aU
		ax = bn
		goto Q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ed
	if ed != 0 {
		bX = cG
		bY = cF
		an = aU
		ax = bn
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	bX = cG
	bY = cF
	an = aU
	ax = bn
	goto Q
bT:
	if am == 0 {
		goto U
	}
	ej = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ej {
		goto U
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ek
	if ek != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kP = m.G5
	if e != kP {
		goto bY
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[71])))
	ae = Fn11415(m, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	kS = m.G5
	el = 86
	if ae == 0 {
		ju = ei
		jv = kS
		goto ax
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kU = m.G32
	if kT == kU {
		goto bZ
	}
	cI = 0
	bo = ae
	eq = -2147483645
	er = bW
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kW
	aV = Fn11423(m, bo, er, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	Fn11398(m, cI)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ay:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	kX = m.G5
	if aV == cJ {
		ju = cJ
		jv = kX
		goto ax
	}
	eu = 0
	Fn11498(m, aV, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ev {
		goto az
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ew
	if ew != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kY = m.G5
	W = S
	X = eu
	Y = kY
	Z = el
	goto c
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ex + 1
b1:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	c = m.Env.PyObject_VectorcallMethod(m, k0, b+96, int32(-2147483647), ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		goto aA
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eA
	if eA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eB
	if c != 0 {
		goto b2
	}
	W = S
	X = eB
	Y = e
	Z = 87
	goto c
bZ:
	bZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	em = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < em {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = em + 1
b3:
	en = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < en {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = en + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	eo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	cI = cH
	bo = bZ
	eq = 4
	er = b + 96
	goto b0
b2:
	eC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eE + 1
b5:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eF
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	F = m.Env.PyObject_VectorcallMethod(m, k2, b+96, int32(-2147483647), eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eG {
		goto aD
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eH
	if eH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	ao = 88
	if F == I {
		W = c
		X = I
		Y = e
		Z = ao
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k3 = m.G16
	if eI == k3 {
		goto b6
	}
	k4 = m.G22
	if eI != k4 {
		goto b7
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eJ != 2 {
		bq = eJ
		goto aE
	}
	eK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eL {
		eM = eK
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = eL + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eM = k5
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	cK = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if eN <= 1073741823 {
		cN = cK
		eT = bp
		eU = eN
		goto aF
	}
	bs = cK
	bt = bp
aG:
	eV = *(*int32)(unsafe.Add(a, uint32(F)))
	if eV <= 1073741823 {
		goto b9
	}
	d = bs
	k = bt
	bv = b + 124
q:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(bv))) = fd
	if ad == fd {
		goto V
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fe {
		goto V
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ff
	if ff != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fg
	if ac == fg {
		goto W
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fh {
		goto W
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fi
	if fi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
W:
	lk = m.G33
	if k == lk {
		goto aH
	}
	ll = m.G34
	if k == ll {
		goto aH
	}
	lm = m.G5
	if k != lm {
		goto ca
	}
aH:
	ln = m.G33
	fl = base.B2i32(k == ln)
cb:
	if fl == 0 {
		goto aI
	}
	fm = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fm <= b0 {
		goto aJ
	}
	if b0 <= fm>>1 {
		goto aJ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fn {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fn + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b0 + 1
	lo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(lo+b0<<2))) = k
aI:
	lq = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[75])))
	if d == fo {
		goto T
	}
	lr = m.G5
	if d == lr {
		goto cd
	}
	ls = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lt = m.G15
	if ls != lt {
		goto ce
	}
	lu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lu != 1 {
		goto aK
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cR = bw & 32
	fp = int32(uint32(bw)>>2) & 7
	if fp == 1 {
		goto cf
	}
	if fp != 2 {
		goto cg
	}
	if cR == 0 {
		goto ch
	}
	if bw&64 != 0 {
		goto ci
	}
	fq = 28
cj:
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(d+fq))))
	bx = lv
r:
	if bx == 34 {
		goto T
	}
aK:
	lE = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[76])))
	if d == fw {
		goto X
	}
	lF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lG = m.G15
	if lF != lG {
		goto ck
	}
	lH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lH != 1 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cS = by & 32
	fx = int32(uint32(by)>>2) & 7
	if fx == 1 {
		goto cl
	}
	if fx != 2 {
		goto cm
	}
	if cS == 0 {
		goto cn
	}
	if by&64 != 0 {
		goto co
	}
	fy = 28
cp:
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(d+fy))))
	bz = lI
t:
	if bz != 92 {
		goto s
	}
X:
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(b1)+92))
	cT = lU
cq:
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if ay == 0 {
		goto cr
	}
	lV = m.G5
	if ay != lV {
		goto cs
	}
cr:
	fE = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if fE != 0 {
		cT = fE
		goto cq
	}
	cU = 0
	aX = cU
	aY = cU
	aZ = cU
ct:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+52))
	fJ = *(*int32)(unsafe.Add(a, uint32(fH)+56))
	if fJ == 0 {
		goto aL
	}
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	if fK == 0 {
		goto aL
	}
	lX = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	g = lX
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	if g != 0 {
		goto cu
	}
	bA = 0
	Fn11398(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11398(m, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11398(m, l7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	l8 = m.G36
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = Fn11410(m, b1, l9)
	a = m.M
	if ma != 0 {
		goto cv
	}
	a0 = 105
f:
	Fn11413(m, b1, aX, aZ, aY)
	a = m.M
	K = c
	L = bA
	N = a0
	O = i
	P = j
	Q = f
	R = q
	goto b
aN:
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	d = e9
	k = fa
	bv = fc
	goto q
b9:
	e7 = eV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e7
	e8 = b + 124
	if e7 != 0 {
		d = bs
		k = bt
		bv = e8
		goto q
	}
	e9 = bs
	fa = bt
	fb = F
	fc = e8
	goto aN
b7:
	J = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	if J == 0 {
		W = c
		X = I
		Y = e
		Z = ao
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eW {
		goto aO
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eX
	if eX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aO:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	ld = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(ld)+112))
	aW = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	if aW == cO {
		eY = cO
		goto cw
	}
	bu = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bu != 0 {
		goto cx
	}
	eY = 1
cw:
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto aP
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cQ
	le = Fn11501(m)
	a = m.M
	if le != 0 {
		W = c
		X = cQ
		Y = e
		Z = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	e1 = m.G1
	if aW != 0 {
		goto cy
	}
	e2 = 26280
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e1 + e2
	lf = m.G39
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, e1+49410, b+80)
	a = m.M
	W = c
	X = cQ
	Y = e
	Z = ao
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(cN))) = eU + 1
	bs = cN
	bt = eT
	goto aG
cA:
	br = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	eR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eR {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = eR + 1
cB:
	cM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741824 <= eS {
		bs = cM
		bt = br
		goto aG
	}
	cN = cM
	eT = br
	eU = eS
	goto aF
aE:
	if bq < 3 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	k6 = m.G1
	k7 = m.G39
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, k6+98481, b+48)
	a = m.M
	W = c
	X = I
	Y = e
	Z = ao
	goto c
b6:
	eO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eO == 2 {
		goto cA
	}
	bq = eO
	goto aE
cC:
	cL = 0
	if bq < cL {
		W = c
		X = cL
		Y = e
		Z = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	eP = m.G1
	if bq != 0 {
		goto cD
	}
	eQ = 26280
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP + eQ
	la = m.G39
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, eP+49410, b+64)
	a = m.M
	W = c
	X = cL
	Y = e
	Z = ao
	goto c
cD:
	eQ = 99017
	goto cE
cx:
	e3 = 0
	li = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	lj = Fn11502(m, li)
	a = m.M
	if e3 <= lj {
		goto cF
	}
	jw = c
	jx = bu
	jy = e
	jz = ao
	jA = e3
	goto aw
cy:
	e2 = 99017
	goto cz
cF:
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(e4 <= 1073741823) {
		d = bu
		k = aW
		bv = b + 116
		goto q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e5
	e6 = b + 116
	if e5 == 0 {
		e9 = bu
		fa = aW
		fb = J
		fc = e6
		goto aN
	}
	d = bu
	k = aW
	bv = e6
	goto q
u:
	goto bV
ca:
	fj = 0
	fk = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if fj <= fk {
		fl = fk
		goto cb
	}
	ci = 90
	cj = fj
	goto u
aJ:
	lp = m.Env.PyList_Append(m, n, k)
	a = m.M
	if lp != -1 {
		goto aI
	}
	K = c
	L = I
	N = 91
	O = i
	P = j
	Q = f
	R = q
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ch + 1
	pA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(pA+ch<<2))) = dO
	i = dP
	j = dQ
	f = dR
	S = dS
	q = dT
	ac = d
	ad = k
	am = e
	goto P
aQ:
	pz = m.Env.PyList_Append(m, n, d)
	a = m.M
	if pz != -1 {
		S = c
		ac = d
		ad = k
		am = e
		goto P
	}
	K = c
	L = I
	N = 102
	O = i
	P = j
	Q = f
	R = q
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(dN))) = jp + 1
	dO = dN
	dP = jl
	dQ = jm
	dR = jn
	dS = jk
	dT = jo
	ch = jq
	goto Y
s:
	if d8|(base.B2i32(l2 == kL)|base.B2i32(l2 == kK)) != 0 {
		iZ = d8
		goto aS
	}
	iX = 0
	iY = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if iX <= iY {
		iZ = iY
		goto aS
	}
	ci = 97
	cj = iX
	goto u
cd:
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[76])))
	lT = m.G5
	if lS != lT {
		goto s
	}
	goto X
ce:
	fu = 0
	lD = m.Env.PyObject_RichCompare(m, d, fo, int32(2))
	a = m.M
	fv = Fn11503(m, lD)
	a = m.M
	if fu <= fv {
		goto cG
	}
	ci = 94
	cj = fu
	goto u
cg:
	if cR == 0 {
		goto cH
	}
	if bw&64 != 0 {
		goto cI
	}
	fs = 28
cJ:
	ft = d + fs
cK:
	lC = *(*int32)(unsafe.Add(a, uint32(ft)))
	bx = lC
	goto r
ch:
	lz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(lz))))
	bx = lA
	goto r
cf:
	if cR == 0 {
		goto cL
	}
	if bw&64 != 0 {
		goto cM
	}
	fr = 28
cN:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(d+fr))))
	bx = lw
	goto r
ci:
	fq = 20
	goto cj
cL:
	lx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(lx))))
	bx = ly
	goto r
cM:
	fr = 20
	goto cN
cH:
	lB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ft = lB
	goto cK
cI:
	fs = 20
	goto cJ
cG:
	if fv != 0 {
		goto T
	}
	goto aK
ck:
	fC = 0
	lQ = m.Env.PyObject_RichCompare(m, d, fw, int32(3))
	a = m.M
	fD = Fn11503(m, lQ)
	a = m.M
	if fC <= fD {
		goto cO
	}
	ci = 96
	cj = fC
	goto u
cm:
	if cS == 0 {
		goto cP
	}
	if by&64 != 0 {
		goto cQ
	}
	fA = 28
cR:
	fB = d + fA
cS:
	lP = *(*int32)(unsafe.Add(a, uint32(fB)))
	bz = lP
	goto t
cn:
	lM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(lM))))
	bz = lN
	goto t
cl:
	if cS == 0 {
		goto cT
	}
	if by&64 != 0 {
		goto cU
	}
	fz = 28
cV:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+fz))))
	bz = lJ
	goto t
co:
	fy = 20
	goto cp
cT:
	lK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	bz = lL
	goto t
cU:
	fz = 20
	goto cV
cP:
	lO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fB = lO
	goto cS
cQ:
	fA = 20
	goto cR
cO:
	if fD == 0 {
		goto X
	}
	goto s
cs:
	fF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fF {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fF + 1
cW:
	cV = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fG {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fG + 1
cX:
	lW = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	aX = cV
	aY = lW
	aZ = ay
	goto ct
aL:
	if fI == 0 {
		goto cY
	}
	lY = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	if lY != 0 {
		lZ = Fn11504(m, l0, c)
		a = m.M
		g = lZ
		goto aM
	}
cY:
	l5 = Fn11505(m, l0, c)
	a = m.M
	g = l5
	goto aM
Z:
	t = dH
	p = 0
	u = e
	E = dI
	v = d
	w = o
	x = k
	y = l
	z = i
	A = r
	B = f
	C = g
	D = dJ
	goto a
g:
	dH = h
	dI = df
	dJ = bT
	goto Z
aT:
	K = bg
	L = 0
	N = 125
	O = bh
	P = U
	Q = f
	R = g
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	iV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iV <= cb {
		goto aU
	}
	if cb <= iV>>1 {
		goto aU
	}
	iW = *(*int32)(unsafe.Add(a, uint32(V)))
	if iW < 1073741824 {
		jk = bk
		dN = V
		jl = bi
		jm = bj
		jn = V
		jo = g
		jp = iW
		jq = cb
		goto aR
	}
	dO = V
	dP = bi
	dQ = bj
	dR = V
	dS = bk
	dT = g
	ch = cb
	goto Y
ab:
	bi = dB
	bj = dC
	V = dE
	bk = dD
	dG = dF
	goto aa
aV:
	dB = bh
	dC = U
	dD = bg
	dE = bS
	dF = b + 116
	goto ab
aW:
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
	dB = iQ
	dC = iR
	dD = iS
	dE = iT
	dF = iU
	goto ab
ac:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gQ
	gR = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[77])))
	da = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[78])))
	m4 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, m3, da, m4)
	a = m.M
	if bJ == gQ {
		goto cZ
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gS {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gS + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	as = bJ
c1:
	m8 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m9 = m.G32
	if m8 == m9 {
		goto c2
	}
	bK = as
	gZ = -2147483646
	g0 = cE
	a3 = 0
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	r = Fn11423(m, bK, g0, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	if a3 == 0 {
		goto ad
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g1 {
		goto ad
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = g2
	if g2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto aX
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aX:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	if r != 0 {
		goto c4
	}
	t = c
	p = 0
	u = e
	E = 118
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = dc
	goto a
v:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, uint32(az)+92))
	c1 = mv
c5:
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if aA == 0 {
		goto c6
	}
	mw = m.G5
	if aA != mw {
		goto c7
	}
c6:
	gc = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if gc != 0 {
		c1 = gc
		goto c5
	}
	c2 = 0
	af = c2
	ag = c2
	ah = c2
c8:
	gf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+52))
	gh = *(*int32)(unsafe.Add(a, uint32(gf)+56))
	if gh == 0 {
		goto aY
	}
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if gi == 0 {
		goto aY
	}
	my = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, l3, g)
	a = m.M
	aq = my
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	if aq != 0 {
		goto c9
	}
	ai = 0
	Fn11398(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	Fn11398(m, ai)
	a = m.M
	Fn11398(m, ai)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11398(m, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn11398(m, ai)
	a = m.M
	Fn11398(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	mD = m.G38
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = Fn11410(m, az, mE)
	a = m.M
	if mF != 0 {
		goto da
	}
	Fn11413(m, az, af, ah, ag)
	a = m.M
	t = c
	p = ai
	u = e
	E = 112
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = 0
	goto a
db:
	ga = 0
	mu = m.Env.PyObject_RichCompare(m, g, fU, int32(3))
	a = m.M
	gb = Fn11503(m, mu)
	a = m.M
	if ga <= gb {
		goto dc
	}
	t = c
	p = 0
	u = e
	E = 110
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = ga
	goto a
h:
	if bF != 117 {
		goto v
	}
	goto ac
dd:
	if cW == 0 {
		goto de
	}
	if bB&64 != 0 {
		goto df
	}
	f8 = 28
dg:
	f9 = g + f8
dh:
	mt = *(*int32)(unsafe.Add(a, uint32(f9)))
	bF = mt
	goto h
di:
	mq = *(*int32)(unsafe.Add(a, uint32(g)+28))
	mr = int32(*(*uint16)(unsafe.Add(a, uint32(mq))))
	bF = mr
	goto h
dj:
	if cW == 0 {
		goto dk
	}
	if bB&64 != 0 {
		goto dl
	}
	f7 = 28
dm:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(g+f7))))
	bF = mn
	goto h
cv:
	cX = m.G1
	Fn11411(m, cX+51152, 105, cX+2493)
	a = m.M
	Fn11412(m, b1, b+124, b+120, b+116)
	a = m.M
	bC = 107
	mh = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[71])))
	ap = Fn11415(m, mh)
	a = m.M
	if ap == 0 {
		a0 = bC
		goto f
	}
	mi = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	mj = m.G32
	if mi == mj {
		goto dn
	}
	bD = ap
	c0 = 0
	f1 = bW
	f2 = -2147483645
do:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ml
	bE = Fn11423(m, bD, f1, f2)
	a = m.M
	Fn11398(m, c0)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f3 {
		goto a0
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f4
	if f4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
a0:
	if bE == 0 {
		a0 = bC
		goto f
	}
	mm = m.G5
	Fn11498(m, bE, mm)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f5 {
		a0 = bC
		goto f
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f6
	if f6 != 0 {
		a0 = bC
		goto f
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	a0 = bC
	goto f
cu:
	if q == 0 {
		goto ae
	}
	fL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fL {
		goto ae
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fM
	if fM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fN
	if aX == fN {
		goto af
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fO {
		goto af
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fP
	if fP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
af:
	if aZ == 0 {
		goto ag
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto ag
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ag:
	if aY == 0 {
		goto ah
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fS {
		goto ah
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fT
	if fT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ah:
	mb = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[79])))
	if g == fU {
		goto ac
	}
	mc = m.G5
	if g == mc {
		goto v
	}
	md = *(*int32)(unsafe.Add(a, uint32(g)+4))
	me = m.G15
	if md != me {
		goto db
	}
	mf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if mf != 1 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cW = bB & 32
	fV = int32(uint32(bB)>>2) & 7
	if fV == 1 {
		goto dj
	}
	if fV != 2 {
		goto dd
	}
	if cW == 0 {
		goto di
	}
	if bB&64 != 0 {
		goto dp
	}
	fW = 28
dq:
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(g+fW))))
	bF = mg
	goto h
dp:
	fW = 20
	goto dq
dn:
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fX {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fX + 1
dr:
	fY = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fY {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fY + 1
ds:
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fZ {
		goto a1
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f0
	if f0 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a1:
	bD = cY
	c0 = cZ
	f1 = b + 96
	f2 = 4
	goto do
dk:
	mo = *(*int32)(unsafe.Add(a, uint32(g)+28))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(mo))))
	bF = mp
	goto h
dl:
	f7 = 20
	goto dm
de:
	ms = *(*int32)(unsafe.Add(a, uint32(g)+28))
	f9 = ms
	goto dh
df:
	f8 = 20
	goto dg
dc:
	if gb == 0 {
		goto ac
	}
	goto v
c7:
	gd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gd {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gd + 1
dt:
	c3 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ge {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ge + 1
du:
	mx = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	af = c3
	ag = mx
	ah = aA
	goto c8
aY:
	if gg == 0 {
		goto dv
	}
	mz = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	if mz != 0 {
		mA = Fn11504(m, l3, g)
		a = m.M
		aq = mA
		goto aZ
	}
dv:
	mB = Fn11505(m, l3, g)
	a = m.M
	aq = mB
	goto aZ
ai:
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gN {
		dB = i
		dC = j
		dD = bI
		dE = aq
		dF = b + 124
		goto ab
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gO
	gP = b + 124
	if gO == 0 {
		iP = c
		iQ = i
		iR = j
		iS = bI
		iT = aq
		iU = gP
		goto aW
	}
	bi = i
	bj = j
	V = aq
	bk = bI
	dG = gP
	goto aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	if aB != 0 {
		bI = aB
		goto ai
	}
	K = c
	L = I
	N = 116
	O = i
	P = j
	Q = aq
	R = g
	goto b
dw:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gJ != 0 {
		goto dx
	}
	gM = gL
dy:
	m2 = m.Env.PyLong_FromLong(m, gM+1)
	a = m.M
	aB = m2
	goto i
dz:
	mZ = m.G12
	if gt != mZ {
		goto dA
	}
	pY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m0 = m.Env.PyFloat_FromDouble(m, base.F64_add(pY, float64(1)))
	a = m.M
	aB = m0
	goto i
dB:
	gJ = c4 & 2
	gK = int32(uint32(c4) >> 3)
	if gK == 1 {
		goto dw
	}
	if gK != 2 {
		goto dC
	}
	pF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kb = pF<<30 | pG
	if gJ != 0 {
		goto dD
	}
	kc = kb
dE:
	mU = m.Env.PyLong_FromLongLong(m, kc+1)
	a = m.M
	aB = mU
	goto i
da:
	c5 = m.G1
	Fn11411(m, c5+51152, 112, c5+2493)
	a = m.M
	Fn11412(m, az, b+116, b+120, b+124)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[80])))
	gv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gv {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gv + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	c6 = 0
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[81])))
	a2 = m.Env.PyObject_VectorcallMethod(m, mJ, b+96, int32(-2147483646), c6)
	a = m.M
	Fn11398(m, b2)
	a = m.M
	gw = 114
	if a2 != 0 {
		goto dG
	}
	Fn11413(m, az, af, ah, ag)
	a = m.M
	t = c
	p = 0
	u = e
	E = gw
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = c6
	goto a
c9:
	if f == 0 {
		goto aj
	}
	gj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gj {
		goto aj
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gk
	if gk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gl
	if af == gl {
		goto ak
	}
	gm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gm {
		goto ak
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gn
	if gn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	if ah == 0 {
		goto al
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gp {
		goto al
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gq
	if gq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
al:
	if ag == 0 {
		goto am
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gr {
		goto am
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gs
	if gs != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
am:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mG = m.G11
	mH = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[69])))
	if gt != mG {
		goto dz
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c4&1 == 0 {
		goto dB
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gu {
		bI = a1
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu + 1
	bI = a1
	goto ai
dG:
	gx = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	mK = m.G15
	if gx == mK {
		goto dH
	}
	mL = m.G5
	if a2 != mL {
		gy = m.G1
		mM = *(*int32)(unsafe.Add(a, uint32(gx)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = gy + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = mM
		mN = m.G26
		mO = *(*int32)(unsafe.Add(a, uint32(mN)))
		mP = m.Env.PyErr_Format(m, mO, gy+26051, b+16)
		a = m.M
		Fn11413(m, az, af, ah, ag)
		a = m.M
		t = c
		p = a2
		u = e
		E = gw
		v = d
		w = o
		x = k
		y = l
		z = i
		A = j
		B = f
		C = g
		D = c6
		goto a
	}
dH:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[71])))
	ar = Fn11415(m, mR)
	a = m.M
	if ar == 0 {
		goto dI
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	mT = m.G32
	if mS == mT {
		goto dJ
	}
	bG = ar
	c9 = 0
	gD = bW
	gE = -2147483645
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c9
	bH = Fn11423(m, bG, gD, gE)
	a = m.M
	Fn11398(m, c9)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gF {
		goto a2
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gG
	if gG != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
a2:
	if bH != 0 {
		goto dL
	}
dI:
	b4 = 0
an:
	Fn11413(m, az, af, ah, ag)
	a = m.M
	t = c
	p = b4
	u = e
	E = 115
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = a2
	goto a
dL:
	b3 = 0
	Fn11498(m, bH, b3)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gH {
		b4 = b3
		goto an
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gI
	if gI != 0 {
		b4 = b3
		goto an
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	b4 = b3
	goto an
dJ:
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gz {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gz + 1
dM:
	gA = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gA {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gA + 1
dN:
	gB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gB {
		goto a3
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gC
	if gC != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	bG = c7
	c9 = c8
	gD = b + 96
	gE = 4
	goto dK
dC:
	mV = m.G11
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+48))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.T0[mX].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	aB = mY
	goto i
dD:
	kc = 0 - kb
	goto dE
dA:
	m1 = m.Env.PyNumber_InPlaceAdd(m, c, a1)
	a = m.M
	aB = m1
	goto i
dx:
	gM = 0 - gL
	goto dy
cZ:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto a4
	}
	m5 = m.G8
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_GivenExceptionMatches(m, gT, m6)
	a = m.M
	if m7 != 0 {
		goto dO
	}
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gU
	K = c
	L = gU
	N = 118
	O = i
	P = j
	Q = f
	R = g
	goto b
a4:
	db = Fn11433(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = db
	if db != 0 {
		as = db
		goto c1
	}
	K = c
	L = I
	N = 118
	O = i
	P = j
	Q = f
	R = g
	goto b
dO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
c2:
	b5 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gV {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gV + 1
dP:
	gW = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gW {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gW + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	gX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gX {
		goto a5
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gY
	if gY != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a5:
	bK = b6
	gZ = 3
	g0 = b + 96
	a3 = b5
	goto c3
c4:
	if j == 0 {
		goto ao
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g5 {
		goto ao
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g6
	if g6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	na = m.G11
	nb = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[82])))
	if g7 != na {
		goto dR
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dd&1 == 0 {
		goto dS
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g8 {
		h = a4
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = g8 + 1
	h = a4
a6:
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hd {
		goto a7
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = he
	if he != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = de
	df = 120
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[83])))
	hf = Fn11506(m, nm, r)
	a = m.M
	if hf < de {
		bT = de
		goto g
	}
	if hf == 0 {
		goto ap
	}
	aD = 0
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[84])))
	hg = Fn11507(m, r, no)
	a = m.M
	if hg < aD {
		bT = aD
		goto g
	}
	if hg == 0 {
		goto ap
	}
	hh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	np = m.G11
	nq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[85])))
	if hh != np {
		goto dT
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dg&1 == 0 {
		goto dU
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hi {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hi + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	bL = a5
dW:
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hn)+56))
	if dh == 0 {
		goto a8
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if nA == 0 {
		goto a8
	}
	nB = m.G5
	bM = m.Env.PySlice_New(m, h, bL, nB)
	a = m.M
	if bM == 0 {
		goto a9
	}
	nC = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	T = m.T0[nC].(func(*base.Module, int32, int32) int32)(m, l0, bM)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ho {
		goto ba
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hp
	if hp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	if T == 0 {
		bT = aD
		goto g
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hq {
		goto bb
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hr
	if hr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	nD = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[86])))
	nE = m.G5
	if bN != nE {
		goto dX
	}
	nF = m.G5
	if T != nF {
		goto w
	}
	bO = 1
x:
	hv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hv {
		goto bc
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hw
	if hw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bc:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hx
	if bO == hx {
		goto ap
	}
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hy
	hz = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[77])))
	dk = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[78])))
	nV = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, nU, dk, nV)
	a = m.M
	if bP == hy {
		goto dY
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hA {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hA + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	aF = bP
d0:
	hD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nZ = m.G11
	n0 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[69])))
	if hD != nZ {
		goto d1
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dm&1 == 0 {
		goto d2
	}
	hE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hE {
		a8 = a6
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hE + 1
	a8 = a6
bd:
	oa = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ob = m.G32
	if oa == ob {
		goto d3
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	od = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aG = oc
	b7 = cE
	at = od
	b8 = -2147483646
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	G = Fn11423(m, aG, b7, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	if at == 0 {
		goto ar
	}
	hN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hN {
		goto ar
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hO
	if hO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hP {
		goto be
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hQ
	if hQ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
be:
	hR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hR {
		goto bf
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hS
	if hS != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bf:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	if G == dp {
		dA = dp
		goto as
	}
	if i == 0 {
		goto at
	}
	hT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hT {
		goto at
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hU
	if hU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dq
	hV = 122
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[87])))
	hW = Fn11506(m, of, G)
	a = m.M
	if hW < dq {
		be = hV
		bf = dq
		goto d
	}
	if hW == 0 {
		goto bg
	}
	au = 0
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[88])))
	hX = Fn11507(m, G, oh)
	a = m.M
	if hX < au {
		be = hV
		bf = au
		goto d
	}
	if hX == 0 {
		goto bg
	}
	hY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	oi = m.G11
	oj = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[83])))
	if hY != oi {
		goto d4
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dr&1 == 0 {
		goto d5
	}
	ok = m.Env.PyLong_FromLong(m, int32(-55296))
	a = m.M
	s = ok
j:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	bQ = 123
	if s == 0 {
		be = bQ
		bf = au
		goto d
	}
	ou = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ov = m.G11
	ow = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[89])))
	if ou != ov {
		goto au
	}
	ds = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ds&1 == 0 {
		goto d6
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		h6 = dt
		goto d7
	}
	h5 = dt + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = h5
	h6 = h5
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	ia = s
	du = h6
d8:
	if 1073741823 < du {
		goto bh
	}
	ib = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ib
	if ib != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bh:
	ic = *(*int32)(unsafe.Add(a, uint32(G)+4))
	oF = m.G11
	oG = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[87])))
	if ic != oF {
		goto d9
	}
	dv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if dv&1 == 0 {
		goto ea
	}
	oH = m.Env.PyLong_FromLong(m, int32(-56320))
	a = m.M
	av = oH
k:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	if av == 0 {
		be = bQ
		bf = au
		goto d
	}
	H = Fn11416(m, ia, av)
	a = m.M
	if H == 0 {
		be = bQ
		bf = au
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ij = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ij {
		goto bi
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = ik
	if ik != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	il = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < il {
		goto bj
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = im
	if im != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bj:
	in = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oR = m.G11
	oS = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[90])))
	if in != oR {
		goto eb
	}
	dy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if dy&1 == 0 {
		goto ec
	}
	io = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < io {
		b9 = bc
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = io + 1
	b9 = bc
bk:
	it = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < it {
		goto bl
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iu
	if iu != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bl:
	iv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iv {
		goto bm
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iw
	if iw != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o2 = m.G11
	o3 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[91])))
	if ix != o2 {
		goto ed
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dz&1 == 0 {
		goto ee
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iy {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = iy + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	iD = bd
eg:
	iE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iE {
		goto bn
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iF
	if iF != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	U = b9
	bg = iD
	bh = G
bo:
	pd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+87)))
	if pe&1 == 0 {
		goto eh
	}
	iL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if 15 < uint32(iL) {
		goto ei
	}
	pf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ca = pf * (1 - iL&3)
bp:
	if ca != -1 {
		goto ej
	}
	pi = m.Env.PyErr_Occurred(m)
	a = m.M
	if pi != 0 {
		goto aT
	}
ej:
	bS = m.Env.PyUnicode_FromOrdinal(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	if bS == 0 {
		goto aT
	}
	if f == 0 {
		goto aV
	}
	iM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iM {
		goto aV
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iN
	iO = b + 116
	if iN != 0 {
		bi = bh
		bj = U
		V = bS
		bk = bg
		dG = iO
		goto aa
	}
	iP = f
	iQ = bh
	iR = U
	iS = bg
	iT = bS
	iU = iO
	goto aW
l:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	if aC != 0 {
		h = aC
		goto a6
	}
	dH = c
	dI = 119
	dJ = dc
	goto Z
ek:
	hb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g9 != 0 {
		goto el
	}
	hc = hb
em:
	nk = m.Env.PyLong_FromLong(m, hc+5)
	a = m.M
	aC = nk
	goto l
dR:
	nh = m.G12
	if g7 != nh {
		goto en
	}
	pZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ni = m.Env.PyFloat_FromDouble(m, base.F64_add(pZ, float64(5)))
	a = m.M
	aC = ni
	goto l
dS:
	g9 = dd & 2
	ha = int32(uint32(dd) >> 3)
	if ha == 1 {
		goto ek
	}
	if ha != 2 {
		goto eo
	}
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kd = pH<<30 | pI
	if g9 != 0 {
		goto ep
	}
	ke = kd
eq:
	nc = m.Env.PyLong_FromLongLong(m, ke+5)
	a = m.M
	aC = nc
	goto l
eo:
	nd = m.G11
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+48))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.T0[nf].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	aC = ng
	goto l
ep:
	ke = 0 - kd
	goto eq
en:
	nj = m.Env.PyNumber_InPlaceAdd(m, c, a4)
	a = m.M
	aC = nj
	goto l
el:
	hc = 0 - hb
	goto em
ap:
	U = r
	bg = h
	bh = i
	goto bo
m:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	if aE == 0 {
		bT = aD
		goto g
	}
	bL = aE
	goto dW
er:
	hl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hj != 0 {
		goto es
	}
	hm = hl
et:
	nz = m.Env.PyLong_FromLong(m, hm+2)
	a = m.M
	aE = nz
	goto m
dT:
	nw = m.G12
	if hh != nw {
		goto eu
	}
	p0 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	nx = m.Env.PyFloat_FromDouble(m, base.F64_add(p0, float64(2)))
	a = m.M
	aE = nx
	goto m
dU:
	hj = dg & 2
	hk = int32(uint32(dg) >> 3)
	if hk == 1 {
		goto er
	}
	if hk != 2 {
		goto ev
	}
	pJ = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	pK = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	kf = pJ<<30 | pK
	if hj != 0 {
		goto ew
	}
	kg = kf
ex:
	nr = m.Env.PyLong_FromLongLong(m, kg+2)
	a = m.M
	aE = nr
	goto m
ev:
	ns = m.G11
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+48))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	aE = nv
	goto m
ew:
	kg = 0 - kf
	goto ex
eu:
	ny = m.Env.PyNumber_Add(m, h, a5)
	a = m.M
	aE = ny
	goto m
es:
	hm = 0 - hl
	goto et
bq:
	K = h
	L = iJ
	N = iK
	O = i
	P = r
	Q = f
	R = g
	goto b
ey:
	nT = m.Env.PyUnicode_Equal(m, T, bN)
	a = m.M
	bO = base.B2i32(nT != 0)
	goto x
w:
	aj = m.Env.PyObject_RichCompare(m, T, bN, int32(2))
	a = m.M
	if aj == 0 {
		bT = aD
		goto g
	}
	nO = m.G33
	if aj == nO {
		goto br
	}
	nP = m.G34
	if aj == nP {
		goto br
	}
	nQ = m.G5
	if aj != nQ {
		goto ez
	}
br:
	nR = m.G33
	dj = base.B2i32(aj == nR)
eA:
	ht = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ht {
		goto bs
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hu
	if hu != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bs:
	if 0 <= dj {
		bO = dj
		goto x
	}
	K = h
	L = 0
	N = df
	O = i
	P = r
	Q = f
	R = g
	goto b
dX:
	di = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nL = m.G12
	if di == nL {
		goto w
	}
	nM = m.G11
	if di != nM {
		goto eB
	}
	if T != bN {
		goto w
	}
	bO = 1
	goto x
a9:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hs
	iJ = hs
	iK = df
	goto bq
a8:
	nG = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nG
	nH = m.G1
	nI = m.G26
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, nH+62991, b)
	a = m.M
	goto a9
eB:
	nN = m.G15
	if di != nN {
		goto w
	}
	if T != bN {
		goto ey
	}
	bO = 1
	goto x
ez:
	nS = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	dj = nS
	goto eA
as:
	dH = h
	dI = 121
	dJ = dA
	goto Z
dY:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto bt
	}
	nW = m.G8
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_GivenExceptionMatches(m, hB, nX)
	a = m.M
	if nY != 0 {
		goto eC
	}
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hC
	iJ = hC
	iK = 121
	goto bq
bt:
	dl = Fn11433(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dl
	if dl == 0 {
		dA = aD
		goto as
	}
	aF = dl
	goto d0
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
n:
	if a7 == 0 {
		dA = aD
		goto as
	}
	a8 = a7
	goto bd
eD:
	hH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hF != 0 {
		goto eE
	}
	hI = hH
eF:
	n9 = m.Env.PyLong_FromLong(m, hI+1)
	a = m.M
	a7 = n9
	goto n
d1:
	n6 = m.G12
	if hD != n6 {
		goto eG
	}
	p1 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	n7 = m.Env.PyFloat_FromDouble(m, base.F64_add(p1, float64(1)))
	a = m.M
	a7 = n7
	goto n
d2:
	hF = dm & 2
	hG = int32(uint32(dm) >> 3)
	if hG == 1 {
		goto eD
	}
	if hG != 2 {
		goto eH
	}
	pL = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	pM = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	kh = pL<<30 | pM
	if hF != 0 {
		goto eI
	}
	ki = kh
eJ:
	n1 = m.Env.PyLong_FromLongLong(m, ki+1)
	a = m.M
	a7 = n1
	goto n
eH:
	n2 = m.G11
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+48))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, h, a6)
	a = m.M
	a7 = n5
	goto n
eI:
	ki = 0 - kh
	goto eJ
eG:
	n8 = m.Env.PyNumber_Add(m, h, a6)
	a = m.M
	a7 = n8
	goto n
eE:
	hI = 0 - hH
	goto eF
d3:
	a9 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hJ {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hJ + 1
eK:
	hK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hK {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hK + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	dn = 3
	do = b + 96
	hL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hL {
		aG = ba
		b7 = do
		at = a9
		b8 = dn
		goto aq
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hM
	if hM != 0 {
		aG = ba
		b7 = do
		at = a9
		b8 = dn
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aG = ba
	b7 = do
	at = a9
	b8 = dn
	goto aq
bu:
	t = h
	p = iG
	u = e
	E = iH
	v = d
	w = o
	x = k
	y = l
	z = G
	A = r
	B = f
	C = g
	D = iI
	goto a
d:
	iG = 0
	iH = be
	iI = bf
	goto bu
bg:
	U = r
	bg = h
	bh = G
	goto bo
eM:
	h2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if h0 != 0 {
		goto eN
	}
	h3 = h2
eO:
	ot = m.Env.PyLong_FromLong(m, h3+-55296)
	a = m.M
	s = ot
	goto j
d4:
	oq = m.G12
	if hY != oq {
		goto eP
	}
	p2 = *(*float64)(unsafe.Add(a, uint32(r)+8))
	or = m.Env.PyFloat_FromDouble(m, base.F64_add(p2, float64(-55296)))
	a = m.M
	s = or
	goto j
d5:
	h0 = dr & 2
	h1 = int32(uint32(dr) >> 3)
	if h1 == 1 {
		goto eM
	}
	if h1 != 2 {
		goto eQ
	}
	pN = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	pO = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	kj = pN<<30 | pO
	if h0 != 0 {
		goto eR
	}
	kk = kj
eS:
	ol = m.Env.PyLong_FromLongLong(m, kk+-55296)
	a = m.M
	s = ol
	goto j
eQ:
	om = m.G11
	on = *(*int32)(unsafe.Add(a, uint32(om)+48))
	oo = *(*int32)(unsafe.Add(a, uint32(on)+4))
	op = m.T0[oo].(func(*base.Module, int32, int32) int32)(m, r, hZ)
	a = m.M
	s = op
	goto j
eR:
	kk = 0 - kj
	goto eS
eP:
	os = m.Env.PyNumber_Subtract(m, r, hZ)
	a = m.M
	s = os
	goto j
eN:
	h3 = 0 - h2
	goto eO
y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	if bb == 0 {
		be = bQ
		bf = au
		goto d
	}
	oE = *(*int32)(unsafe.Add(a, uint32(s)))
	ia = bb
	du = oE
	goto d8
eT:
	oD = m.Env.PyLong_FromLong(m, bR<<10)
	a = m.M
	bb = oD
	goto y
au:
	oC = m.Env.PyNumber_Lshift(m, s, h4)
	a = m.M
	bb = oC
	goto y
d6:
	h7 = ds & 2
	h8 = int32(uint32(ds) >> 3)
	if h8 == 1 {
		goto eU
	}
	if h8 != 2 {
		goto eV
	}
	pP = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	pQ = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	kl = pP<<30 | pQ
	if h7 != 0 {
		goto eW
	}
	km = kl
eX:
	dY = km
eY:
	if uint64(dY+-9007199254740992) < 18428729675200069632 {
		goto au
	}
	oB = m.Env.PyLong_FromLongLong(m, dY<<10)
	a = m.M
	bb = oB
	goto y
eZ:
	if uint32(bR) < 2097152 {
		goto eT
	}
	dY = base.I64_extend_i32_u(bR)
	goto eY
eV:
	ox = m.G11
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+48))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+44))
	oA = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, s, h4)
	a = m.M
	bb = oA
	goto y
eU:
	h9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if h7 != 0 {
		goto e0
	}
	bR = h9
e1:
	if 0 <= bR {
		goto eZ
	}
	goto au
eW:
	km = 0 - kl
	goto eX
e0:
	bR = 0 - h9
	goto e1
e2:
	ih = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ie != 0 {
		goto e3
	}
	ii = ih
e4:
	oQ = m.Env.PyLong_FromLong(m, ii+-56320)
	a = m.M
	av = oQ
	goto k
d9:
	oN = m.G12
	if ic != oN {
		goto e5
	}
	p3 = *(*float64)(unsafe.Add(a, uint32(G)+8))
	oO = m.Env.PyFloat_FromDouble(m, base.F64_add(p3, float64(-56320)))
	a = m.M
	av = oO
	goto k
ea:
	ie = dv & 2
	ig = int32(uint32(dv) >> 3)
	if ig == 1 {
		goto e2
	}
	if ig != 2 {
		goto e6
	}
	pR = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	pS = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	kn = pR<<30 | pS
	if ie != 0 {
		goto e7
	}
	ko = kn
e8:
	oI = m.Env.PyLong_FromLongLong(m, ko+-56320)
	a = m.M
	av = oI
	goto k
e6:
	oJ = m.G11
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+48))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+4))
	oM = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, G, id)
	a = m.M
	av = oM
	goto k
e7:
	ko = 0 - kn
	goto e8
e5:
	oP = m.Env.PyNumber_Subtract(m, G, id)
	a = m.M
	av = oP
	goto k
e3:
	ii = 0 - ih
	goto e4
o:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	if aH != 0 {
		b9 = aH
		goto bk
	}
	iG = H
	iH = bQ
	iI = au
	goto bu
e9:
	ir = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ip != 0 {
		goto fa
	}
	is = ir
fb:
	o1 = m.Env.PyLong_FromLong(m, is+65536)
	a = m.M
	aH = o1
	goto o
eb:
	oY = m.G12
	if in != oY {
		goto fc
	}
	p4 = *(*float64)(unsafe.Add(a, uint32(H)+8))
	oZ = m.Env.PyFloat_FromDouble(m, base.F64_add(p4, float64(65536)))
	a = m.M
	aH = oZ
	goto o
ec:
	ip = dy & 2
	iq = int32(uint32(dy) >> 3)
	if iq == 1 {
		goto e9
	}
	if iq != 2 {
		goto fd
	}
	pT = int64(*(*uint32)(unsafe.Add(a, uint32(H)+16)))
	pU = int64(*(*uint32)(unsafe.Add(a, uint32(H)+12)))
	kp = pT<<30 | pU
	if ip != 0 {
		goto fe
	}
	kq = kp
ff:
	oT = m.Env.PyLong_FromLongLong(m, kq+65536)
	a = m.M
	aH = oT
	goto o
fd:
	oU = m.G11
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+48))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = m.T0[oW].(func(*base.Module, int32, int32) int32)(m, bc, H)
	a = m.M
	aH = oX
	goto o
fe:
	kq = 0 - kp
	goto ff
fc:
	o0 = m.Env.PyNumber_Add(m, bc, H)
	a = m.M
	aH = o0
	goto o
fa:
	is = 0 - ir
	goto fb
p:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	if aI != 0 {
		iD = aI
		goto eg
	}
	t = h
	p = 0
	u = e
	E = 124
	v = d
	w = o
	x = k
	y = l
	z = G
	A = b9
	B = f
	C = g
	D = au
	goto a
fg:
	iB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if iz != 0 {
		goto fh
	}
	iC = iB
fi:
	pc = m.Env.PyLong_FromLong(m, iC+6)
	a = m.M
	aI = pc
	goto p
ed:
	o9 = m.G12
	if ix != o9 {
		goto fj
	}
	p5 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	pa = m.Env.PyFloat_FromDouble(m, base.F64_add(p5, float64(6)))
	a = m.M
	aI = pa
	goto p
ee:
	iz = dz & 2
	iA = int32(uint32(dz) >> 3)
	if iA == 1 {
		goto fg
	}
	if iA != 2 {
		goto fk
	}
	pV = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	pW = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	kr = pV<<30 | pW
	if iz != 0 {
		goto fl
	}
	ks = kr
fm:
	o4 = m.Env.PyLong_FromLongLong(m, ks+6)
	a = m.M
	aI = o4
	goto p
fk:
	o5 = m.G11
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+48))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = m.T0[o7].(func(*base.Module, int32, int32) int32)(m, h, bd)
	a = m.M
	aI = o8
	goto p
fl:
	ks = 0 - kr
	goto fm
fj:
	pb = m.Env.PyNumber_InPlaceAdd(m, h, bd)
	a = m.M
	aI = pb
	goto p
fh:
	iC = 0 - iB
	goto fi
eh:
	ph = Fn11508(m, U)
	a = m.M
	ca = ph
	goto bp
ei:
	pg = m.Env.PyLong_AsLong(m, U)
	a = m.M
	ca = pg
	goto bp
aU:
	pj = m.Env.PyList_Append(m, n, V)
	a = m.M
	if pj != -1 {
		i = bi
		j = bj
		f = V
		S = bk
		q = g
		ac = d
		ad = k
		am = e
		goto P
	}
	K = bk
	L = I
	N = 126
	O = bi
	P = bj
	Q = V
	R = g
	goto b
aS:
	if iZ == 0 {
		goto fn
	}
	pk = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[92])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < i0 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = i0 + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[81])))
	ak = m.Env.PyObject_VectorcallMethod(m, pm, b+96, int32(-2147483646), cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	Fn11398(m, cc)
	a = m.M
	i1 = 99
	if ak == cd {
		dV = cd
		dW = i1
		goto S
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	pn = m.G15
	if i2 == pn {
		goto bv
	}
	po = m.G5
	if ak == po {
		goto bv
	}
	i3 = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(i2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i3 + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pp
	pq = m.G26
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_Format(m, pr, i3+26051, b+32)
	a = m.M
	K = c
	L = cd
	N = i1
	O = i
	P = j
	Q = f
	R = q
	goto b
fn:
	ji = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ji <= cg {
		goto aQ
	}
	if cg <= ji>>1 {
		goto aQ
	}
	jj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= jj {
		dO = d
		dP = i
		dQ = j
		dR = f
		dS = c
		dT = q
		ch = cg
		goto Y
	}
	jk = c
	dN = d
	jl = i
	jm = j
	jn = f
	jo = q
	jp = jj
	jq = cg
	goto aR
bv:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dK
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[71])))
	al = Fn11415(m, pu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	ce = 100
	if al == 0 {
		t = c
		p = dK
		u = e
		E = ce
		v = d
		w = o
		x = k
		y = l
		z = i
		A = j
		B = f
		C = q
		D = ak
		goto a
	}
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[69])))
	bl = Fn11509(m, c, pw, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	if bl == 0 {
		t = c
		p = dK
		u = e
		E = ce
		v = d
		w = o
		x = k
		y = l
		z = i
		A = j
		B = f
		C = q
		D = ak
		goto a
	}
	px = *(*int32)(unsafe.Add(a, uint32(al)+4))
	py = m.G32
	if px == py {
		goto fp
	}
	dM = 0
	i8 = bW
	bU = al
	i9 = -2147483645
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	bm = Fn11423(m, bU, i8, i9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	Fn11398(m, dM)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ja {
		goto bw
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jb
	if jb != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bw:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jd {
		goto bx
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = je
	if je != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if bm != 0 {
		goto fr
	}
	t = c
	p = jc
	u = e
	E = ce
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = q
	D = ak
	goto a
fp:
	cf = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(al)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < i4 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = i4 + 1
fs:
	i5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < i5 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = i5 + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf
	i6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i6 {
		goto by
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i7
	if i7 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
by:
	dM = dL
	i8 = b + 96
	bU = cf
	i9 = 4
	goto fq
fr:
	jf = 0
	Fn11498(m, bm, jf)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jg {
		goto bz
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jh
	if jh != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	t = c
	p = jf
	u = e
	E = ce
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = q
	D = ak
	goto a
}
